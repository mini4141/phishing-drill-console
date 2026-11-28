package campaigns

import (
	"context"
	"math"
	"sort"
	"time"

	"phishdrill/internal/risk"
	"phishdrill/internal/store"
)

type pair struct {
	sent, opened, clicked, submitted, reported bool
	sentAt, firstClick                         time.Time
}

func ts(s string) time.Time {
	t, _ := time.Parse("2006-01-02T15:04:05.000Z", s)
	return t
}

// pairs folds a campaign's events into one record per recipient.
func (s *Service) pairs(ctx context.Context, id string) (map[string]*pair, []store.Event, error) {
	evs, err := s.Store.ListEvents(ctx, id)
	if err != nil {
		return nil, nil, err
	}
	m := map[string]*pair{}
	for _, e := range evs { // events come back sorted by timestamp
		p := m[e.EmployeeID]
		if p == nil {
			p = &pair{}
			m[e.EmployeeID] = p
		}
		switch e.Kind {
		case store.KindSent:
			p.sent, p.sentAt = true, ts(e.TS)
		case store.KindOpened:
			p.opened = true
		case store.KindClicked:
			if !p.clicked {
				p.firstClick = ts(e.TS)
			}
			p.clicked = true
		case store.KindSubmitted:
			p.submitted = true
		case store.KindReported:
			p.reported = true
		}
	}
	return m, evs, nil
}

type Funnel struct {
	Sent      int `json:"sent"`
	Opened    int `json:"opened"`
	Clicked   int `json:"clicked"`
	Submitted int `json:"submitted"`
	Reported  int `json:"reported"`
}

func (f *Funnel) add(p *pair) {
	if p.sent {
		f.Sent++
	}
	if p.opened {
		f.Opened++
	}
	if p.clicked {
		f.Clicked++
	}
	if p.submitted {
		f.Submitted++
	}
	if p.reported {
		f.Reported++
	}
}

func rate(n, d int) float64 {
	if d == 0 {
		return 0
	}
	return math.Round(float64(n)/float64(d)*1000) / 1000
}

type DeptRow struct {
	Department string `json:"department"`
	Employees  int    `json:"employees"`
	Funnel
	ClickRate  float64 `json:"click_rate"`
	ReportRate float64 `json:"report_rate"`
}

type Bucket struct {
	Bucket string `json:"bucket"`
	Count  int    `json:"count"`
}

type Results struct {
	Campaign     store.Campaign `json:"campaign"`
	Funnel       Funnel         `json:"funnel"`
	OpenRate     float64        `json:"open_rate"`
	ClickRate    float64        `json:"click_rate"`
	SubmitRate   float64        `json:"submit_rate"`
	ReportRate   float64        `json:"report_rate"`
	TimeToClick  []Bucket       `json:"time_to_click"`
	ByDepartment []DeptRow      `json:"by_department"`
}

func (s *Service) deptOf(ctx context.Context) (map[string]store.Employee, error) {
	emps, err := s.Store.ListEmployees(ctx)
	m := map[string]store.Employee{}
	for _, e := range emps {
		m[e.ID] = e
	}
	return m, err
}

// Results computes the funnel, time-to-click distribution and per-department breakdown of one campaign.
func (s *Service) Results(ctx context.Context, id string) (*Results, error) {
	c, err := s.Store.GetCampaign(ctx, id)
	if err != nil {
		return nil, err
	}
	if c == nil {
		return nil, ErrNotFound
	}
	ps, _, err := s.pairs(ctx, id)
	if err != nil {
		return nil, err
	}
	emps, err := s.deptOf(ctx)
	if err != nil {
		return nil, err
	}
	r := &Results{Campaign: *c}
	buckets := []Bucket{{"lt1m", 0}, {"1to5m", 0}, {"5to30m", 0}, {"gt30m", 0}}
	byDept := map[string]*DeptRow{}
	for empID, p := range ps {
		r.Funnel.add(p)
		d := emps[empID].Department
		row := byDept[d]
		if row == nil {
			row = &DeptRow{Department: d}
			byDept[d] = row
		}
		row.Funnel.add(p)
		if p.clicked && p.sent {
			switch dt := p.firstClick.Sub(p.sentAt); {
			case dt < time.Minute:
				buckets[0].Count++
			case dt < 5*time.Minute:
				buckets[1].Count++
			case dt < 30*time.Minute:
				buckets[2].Count++
			default:
				buckets[3].Count++
			}
		}
	}
	f := r.Funnel
	r.OpenRate, r.ClickRate, r.SubmitRate, r.ReportRate = rate(f.Opened, f.Sent), rate(f.Clicked, f.Sent), rate(f.Submitted, f.Sent), rate(f.Reported, f.Sent)
	r.TimeToClick = buckets
	r.ByDepartment = []DeptRow{}
	for _, row := range byDept {
		row.ClickRate, row.ReportRate = rate(row.Clicked, row.Sent), rate(row.Reported, row.Sent)
		r.ByDepartment = append(r.ByDepartment, *row)
	}
	sort.Slice(r.ByDepartment, func(i, j int) bool { return r.ByDepartment[i].Department < r.ByDepartment[j].Department })
	return r, nil
}

type TrendPoint struct {
	CampaignID string  `json:"campaign_id"`
	Name       string  `json:"name"`
	Date       string  `json:"date"`
	ClickRate  float64 `json:"click_rate"`
	ReportRate float64 `json:"report_rate"`
}

type Behaviour struct {
	Kind  string `json:"kind"`
	Count int    `json:"count"`
}

type RiskyEmployee struct {
	EmployeeID string `json:"employee_id"`
	Name       string `json:"name"`
	Department string `json:"department"`
	Score      int    `json:"score"`
	Level      string `json:"level"`
}

// Insight is a finding plus the action that addresses it.
type Insight struct {
	Kind       string  `json:"kind"` // dept_high_click | low_report_rate
	Department string  `json:"department,omitempty"`
	Ratio      float64 `json:"ratio,omitempty"`
	Rate       float64 `json:"rate"`
	Average    float64 `json:"average"`
}

type Overview struct {
	Employees   int             `json:"employees"`
	Campaigns   int             `json:"campaigns"`
	Total       Funnel          `json:"total"`
	ClickRate   float64         `json:"click_rate"`
	ReportRate  float64         `json:"report_rate"`
	Departments []DeptRow       `json:"departments"`
	Trend       []TrendPoint    `json:"trend"`
	Behaviours  []Behaviour     `json:"behaviours"`
	Risky       []RiskyEmployee `json:"risky_employees"`
	Insights    []Insight       `json:"insights"`
}

// Overview aggregates every campaign into the org-level dashboard.
func (s *Service) Overview(ctx context.Context) (*Overview, error) {
	cs, err := s.Store.ListCampaigns(ctx)
	if err != nil {
		return nil, err
	}
	emps, err := s.deptOf(ctx)
	if err != nil {
		return nil, err
	}
	o := &Overview{Employees: len(emps), Campaigns: len(cs), Trend: []TrendPoint{}, Departments: []DeptRow{}, Insights: []Insight{}, Risky: []RiskyEmployee{}}
	byDept := map[string]*DeptRow{}
	for _, e := range emps {
		row := byDept[e.Department]
		if row == nil {
			row = &DeptRow{Department: e.Department}
			byDept[e.Department] = row
		}
		row.Employees++
	}
	stats := map[string]*risk.Stats{}
	for _, c := range cs {
		ps, evs, err := s.pairs(ctx, c.ID)
		if err != nil {
			return nil, err
		}
		var f Funnel
		for empID, p := range ps {
			f.add(p)
			o.Total.add(p)
			if row := byDept[emps[empID].Department]; row != nil {
				row.Funnel.add(p)
			}
		}
		o.Trend = append(o.Trend, TrendPoint{CampaignID: c.ID, Name: c.Name, Date: c.CreatedAt, ClickRate: rate(f.Clicked, f.Sent), ReportRate: rate(f.Reported, f.Sent)})
		for _, e := range evs {
			st := stats[e.EmployeeID]
			if st == nil {
				st = &risk.Stats{}
				stats[e.EmployeeID] = st
			}
			switch e.Kind {
			case store.KindClicked:
				st.Clicks++
			case store.KindSubmitted:
				st.Submits++
			case store.KindReported:
				st.Reports++
			case store.KindLessonCompleted:
				st.Lessons++
			}
		}
	}
	o.ClickRate, o.ReportRate = rate(o.Total.Clicked, o.Total.Sent), rate(o.Total.Reported, o.Total.Sent)
	for _, row := range byDept {
		row.ClickRate, row.ReportRate = rate(row.Clicked, row.Sent), rate(row.Reported, row.Sent)
		o.Departments = append(o.Departments, *row)
		if o.ClickRate > 0 && row.Sent > 0 && row.ClickRate >= 1.3*o.ClickRate {
			o.Insights = append(o.Insights, Insight{Kind: "dept_high_click", Department: row.Department, Ratio: math.Round(row.ClickRate/o.ClickRate*10) / 10, Rate: row.ClickRate, Average: o.ClickRate})
		}
	}
	sort.Slice(o.Departments, func(i, j int) bool { return o.Departments[i].Department < o.Departments[j].Department })
	sort.Slice(o.Insights, func(i, j int) bool { return o.Insights[i].Ratio > o.Insights[j].Ratio })
	if o.Total.Sent > 0 && o.ReportRate < 0.25 {
		o.Insights = append(o.Insights, Insight{Kind: "low_report_rate", Rate: o.ReportRate, Average: 0.25})
	}
	o.Behaviours = []Behaviour{{"clicked", o.Total.Clicked}, {"submitted", o.Total.Submitted}, {"opened", o.Total.Opened}, {"reported", o.Total.Reported}}
	sort.Slice(o.Behaviours, func(i, j int) bool { return o.Behaviours[i].Count > o.Behaviours[j].Count })
	for id, st := range stats {
		sc := risk.Score(*st)
		e := emps[id]
		o.Risky = append(o.Risky, RiskyEmployee{EmployeeID: id, Name: e.Name, Department: e.Department, Score: sc, Level: risk.Level(sc)})
	}
	sort.Slice(o.Risky, func(i, j int) bool {
		if o.Risky[i].Score != o.Risky[j].Score {
			return o.Risky[i].Score > o.Risky[j].Score
		}
		return o.Risky[i].Name < o.Risky[j].Name
	})
	if len(o.Risky) > 10 {
		o.Risky = o.Risky[:10]
	}
	return o, nil
}

type Timeline struct {
	Employee store.Employee `json:"employee"`
	Score    int            `json:"score"`
	Level    string         `json:"level"`
	Events   []store.Event  `json:"events"`
	Lessons  []store.Lesson `json:"lessons"`
}

// Timeline lists one employee's events and lessons with their risk score.
func (s *Service) Timeline(ctx context.Context, empID string) (*Timeline, error) {
	e, err := s.Store.GetEmployee(ctx, empID)
	if err != nil {
		return nil, err
	}
	if e == nil {
		return nil, ErrNotFound
	}
	evs, err := s.Store.ListEmployeeEvents(ctx, empID)
	if err != nil {
		return nil, err
	}
	lessons, err := s.Store.ListLessons(ctx, empID)
	if err != nil {
		return nil, err
	}
	var st risk.Stats
	for _, ev := range evs {
		switch ev.Kind {
		case store.KindClicked:
			st.Clicks++
		case store.KindSubmitted:
			st.Submits++
		case store.KindReported:
			st.Reports++
		case store.KindLessonCompleted:
			st.Lessons++
		}
	}
	sc := risk.Score(st)
	if evs == nil {
		evs = []store.Event{}
	}
	if lessons == nil {
		lessons = []store.Lesson{}
	}
	return &Timeline{Employee: *e, Score: sc, Level: risk.Level(sc), Events: evs, Lessons: lessons}, nil
}
