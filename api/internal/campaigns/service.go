// Package campaigns launches campaigns, delivers emails and records tracking events.
package campaigns

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"time"

	"phishdrill/internal/jobs"
	"phishdrill/internal/mail"
	"phishdrill/internal/store"
	"phishdrill/internal/templates"
	"phishdrill/internal/tracking"
)

var ErrNotFound = errors.New("not found")

type Service struct {
	Store     *store.Store
	Queue     jobs.Queue
	Scheduler jobs.Scheduler
	Sender    mail.Sender
	Secret    []byte
	BaseURL   string // fallback when a campaign has no base_url
}

// Launch starts a campaign now, or schedules it when scheduled_at is in the future.
func (s *Service) Launch(ctx context.Context, id string) (*store.Campaign, error) {
	c, err := s.Store.GetCampaign(ctx, id)
	if err != nil {
		return nil, err
	}
	if c == nil {
		return nil, ErrNotFound
	}
	if c.Status != store.StatusDraft {
		return nil, fmt.Errorf("campaign is already %s", c.Status)
	}
	if at, err := time.Parse(time.RFC3339, c.ScheduledAt); err == nil && at.After(time.Now().Add(5*time.Second)) {
		if err := s.Scheduler.Schedule(ctx, c.ID, at); err != nil {
			return nil, err
		}
		c.Status = store.StatusScheduled
		slog.Info("campaign scheduled", "campaign", c.ID, "at", at.Format(time.RFC3339))
		return c, s.Store.PutCampaign(ctx, *c)
	}
	c.Status = store.StatusSending
	if err := s.Store.PutCampaign(ctx, *c); err != nil {
		return nil, err
	}
	return c, s.Queue.Send(ctx, jobs.Job{Kind: jobs.KindLaunch, CampaignID: c.ID})
}

// Handle processes one queue job.
func (s *Service) Handle(ctx context.Context, j jobs.Job) error {
	switch j.Kind {
	case jobs.KindLaunch:
		return s.expand(ctx, j.CampaignID)
	case jobs.KindDeliver:
		return s.deliver(ctx, j.CampaignID, j.EmployeeID)
	}
	return fmt.Errorf("unknown job kind %q", j.Kind)
}

// expand turns a campaign into one queued recipient and deliver job per targeted employee.
func (s *Service) expand(ctx context.Context, id string) error {
	c, err := s.Store.GetCampaign(ctx, id)
	if err != nil || c == nil {
		return fmt.Errorf("campaign %s: %w", id, errors.Join(err, ErrNotFound))
	}
	if c.Total > 0 { // duplicate launch message
		return nil
	}
	emps, err := s.Store.ListEmployees(ctx)
	if err != nil {
		return err
	}
	var targets []store.Employee
	for _, e := range emps {
		if slices.Contains(c.Departments, e.Department) {
			targets = append(targets, e)
		}
	}
	c.Total, c.Status = len(targets), store.StatusSending
	if err := s.Store.PutCampaign(ctx, *c); err != nil {
		return err
	}
	slog.Info("campaign launch", "campaign", c.ID, "recipients", len(targets))
	for _, e := range targets {
		if err := s.Store.PutRecipient(ctx, store.Recipient{CampaignID: c.ID, EmployeeID: e.ID, Status: "queued"}); err != nil {
			return err
		}
		if err := s.Queue.Send(ctx, jobs.Job{Kind: jobs.KindDeliver, CampaignID: c.ID, EmployeeID: e.ID}); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) link(base, kind, path string, c store.Campaign, empID string) string {
	tok := tracking.Sign(s.Secret, tracking.Claims{Campaign: c.ID, Recipient: empID, Kind: kind})
	return base + path + tok
}

func (s *Service) baseURL(c store.Campaign) string {
	b := c.BaseURL
	if b == "" {
		b = s.BaseURL
	}
	return strings.TrimRight(b, "/")
}

// deliver renders and sends one email, records "sent" and flips the campaign to running when all are sent.
func (s *Service) deliver(ctx context.Context, campaignID, empID string) error {
	c, err := s.Store.GetCampaign(ctx, campaignID)
	if err != nil || c == nil {
		return fmt.Errorf("campaign %s: %w", campaignID, errors.Join(err, ErrNotFound))
	}
	rcp, err := s.Store.GetRecipient(ctx, campaignID, empID)
	if err != nil {
		return err
	}
	if rcp != nil && rcp.Status == "sent" { // duplicate delivery message
		return nil
	}
	emp, err := s.Store.GetEmployee(ctx, empID)
	if err != nil || emp == nil {
		return fmt.Errorf("employee %s: %w", empID, errors.Join(err, ErrNotFound))
	}
	tpl, err := s.Store.GetTemplate(ctx, c.TemplateID)
	if err != nil || tpl == nil {
		return fmt.Errorf("template %s: %w", c.TemplateID, errors.Join(err, ErrNotFound))
	}
	base := s.baseURL(*c)
	first, last, _ := strings.Cut(emp.Name, " ")
	body := templates.Merge(tpl.BodyHTML, map[string]string{
		"first_name":    first,
		"last_name":     last,
		"department":    emp.Department,
		"tracking_link": s.link(base, tracking.KindClick, "/t/c/", *c, empID),
		"submit_link":   s.link(base, tracking.KindSubmit, "/t/s/", *c, empID),
	})
	body += fmt.Sprintf(`<img src="%s.png" width="1" height="1" alt="" />`, s.link(base, tracking.KindOpen, "/t/o/", *c, empID))
	msg := mail.Message{
		From: tpl.Brand + " <no-reply@" + store.Slug(tpl.Brand) + ".example>", To: emp.Email,
		Subject: templates.Merge(tpl.Subject, map[string]string{"first_name": first}), HTML: body,
		Headers: map[string]string{"X-Drill-Campaign": c.ID, "X-Drill-Recipient": empID},
	}
	if err := s.Sender.Send(ctx, c.ID+"/"+empID, msg); err != nil {
		return err
	}
	ts := store.Now()
	if err := s.Store.PutRecipient(ctx, store.Recipient{CampaignID: c.ID, EmployeeID: empID, Status: "sent", SentAt: ts}); err != nil {
		return err
	}
	if err := s.Store.PutEvent(ctx, store.Event{CampaignID: c.ID, EmployeeID: empID, Kind: store.KindSent, TS: ts}); err != nil {
		return err
	}
	slog.Info("email delivered", "campaign", c.ID, "recipient", empID, "to", emp.Email)
	return s.markRunningIfDone(ctx, c)
}

func (s *Service) markRunningIfDone(ctx context.Context, c *store.Campaign) error {
	rcps, err := s.Store.ListRecipients(ctx, c.ID)
	if err != nil {
		return err
	}
	for _, r := range rcps {
		if r.Status != "sent" {
			return nil
		}
	}
	cur, err := s.Store.GetCampaign(ctx, c.ID)
	if err != nil || cur == nil || cur.Status != store.StatusSending {
		return err
	}
	cur.Status, cur.Sent = store.StatusRunning, len(rcps)
	slog.Info("campaign running", "campaign", c.ID, "sent", cur.Sent)
	return s.Store.PutCampaign(ctx, *cur)
}

// Record stores a tracking event for a recipient.
func (s *Service) Record(ctx context.Context, campaignID, empID, kind string) error {
	slog.Info("tracking event", "campaign", campaignID, "recipient", empID, "kind", kind)
	return s.Store.PutEvent(ctx, store.Event{CampaignID: campaignID, EmployeeID: empID, Kind: kind})
}

// AssignRefresher creates a refresher lesson assignment for every employee in a department.
func (s *Service) AssignRefresher(ctx context.Context, department, title string) (int, error) {
	emps, err := s.Store.ListEmployees(ctx)
	if err != nil {
		return 0, err
	}
	n := 0
	id := "refresher-" + time.Now().UTC().Format("20060102")
	for _, e := range emps {
		if e.Department != department {
			continue
		}
		if err := s.Store.PutLesson(ctx, store.Lesson{EmployeeID: e.ID, ID: id, Title: title, Source: "assigned", Status: "assigned", AssignedAt: store.Now()}); err != nil {
			return n, err
		}
		n++
	}
	return n, nil
}
