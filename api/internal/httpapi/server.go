// Package httpapi wires the REST API, tracking endpoints and auth.
package httpapi

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"phishdrill/internal/campaigns"
	"phishdrill/internal/directory"
	"phishdrill/internal/mail"
	"phishdrill/internal/store"
	"phishdrill/internal/templates"
	"phishdrill/internal/tracking"
)

type Config struct {
	AdminEmail, AdminPassword string
	JWTSecret, TokenSecret    []byte
}

type Server struct {
	Cfg     Config
	Store   *store.Store
	Svc     *campaigns.Service
	Mailbox *mail.S3Sender // nil in local SMTP mode
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func fail(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, map[string]string{"error": msg})
}

func serverError(w http.ResponseWriter, err error) {
	slog.Error("request failed", "err", err)
	fail(w, http.StatusInternalServerError, "internal error")
}

func decodeBody(w http.ResponseWriter, r *http.Request, v any) bool {
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(v); err != nil {
		fail(w, http.StatusBadRequest, "invalid json")
		return false
	}
	return true
}

// Router builds the HTTP handler. Public routes: login, health, tracking, drill landing data, lesson completion, reports.
func (s *Server) Router() http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.Recoverer, accessLog, detach)
	health := func(w http.ResponseWriter, _ *http.Request) { writeJSON(w, 200, map[string]string{"status": "ok"}) }
	r.Get("/healthz", health)
	r.Get("/api/healthz", health)

	r.Get("/t/c/{token}", s.click)
	r.Get("/t/o/{file}", s.open)
	r.Get("/t/s/{token}", s.submit)
	r.Post("/t/s/{token}", s.submit)

	r.Post("/api/auth/login", s.login)
	r.Get("/api/drill/{token}", s.drill)
	r.Post("/api/lessons/complete", s.completeLesson)
	r.Post("/api/reports", s.report)

	r.Group(func(r chi.Router) {
		r.Use(s.requireAuth)
		r.Get("/api/employees", s.listEmployees)
		r.Post("/api/employees/import", s.importEmployees)
		r.Get("/api/employees/{id}/timeline", s.timeline)
		r.Get("/api/templates", s.listTemplates)
		r.Post("/api/templates", s.saveTemplate)
		r.Get("/api/templates/{id}", s.getTemplate)
		r.Put("/api/templates/{id}", s.saveTemplate)
		r.Get("/api/campaigns", s.listCampaigns)
		r.Post("/api/campaigns", s.createCampaign)
		r.Get("/api/campaigns/{id}", s.getCampaign)
		r.Post("/api/campaigns/{id}/launch", s.launch)
		r.Get("/api/campaigns/{id}/results", s.results)
		r.Get("/api/dashboard/overview", s.overview)
		r.Post("/api/lessons/assign", s.assignLessons)
		r.Get("/api/mailbox", s.mailboxList)
		r.Get("/api/mailbox/message", s.mailboxMessage)
	})
	return r
}

// detach keeps writes going when the client or a dev proxy drops the connection mid-request.
func detach(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(w, r.WithContext(context.WithoutCancel(r.Context())))
	})
}

type statusWriter struct {
	http.ResponseWriter
	code int
}

func (w *statusWriter) WriteHeader(c int) { w.code = c; w.ResponseWriter.WriteHeader(c) }

func accessLog(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		sw := &statusWriter{ResponseWriter: w, code: 200}
		next.ServeHTTP(sw, r)
		path := r.URL.Path
		if strings.HasPrefix(path, "/t/") { // tokens are not logged
			path = path[:5]
		}
		slog.Info("http", "method", r.Method, "path", path, "status", sw.code, "ms", time.Since(start).Milliseconds())
	})
}

// --- directory ---

func (s *Server) listEmployees(w http.ResponseWriter, r *http.Request) {
	es, err := s.Store.ListEmployees(r.Context())
	if err != nil {
		serverError(w, err)
		return
	}
	if es == nil {
		es = []store.Employee{}
	}
	writeJSON(w, 200, es)
}

func (s *Server) importEmployees(w http.ResponseWriter, r *http.Request) {
	var in struct {
		CSV    string `json:"csv"`
		DryRun bool   `json:"dry_run"`
	}
	if !decodeBody(w, r, &in) {
		return
	}
	rows, err := directory.Parse(in.CSV)
	if err != nil {
		fail(w, 400, "invalid csv")
		return
	}
	imported, errs := 0, 0
	for _, row := range rows {
		if row.Error != "" {
			errs++
			continue
		}
		if !in.DryRun {
			if err := s.Store.PutEmployee(r.Context(), row.Employee); err != nil {
				serverError(w, err)
				return
			}
		}
		imported++
	}
	writeJSON(w, 200, map[string]any{"rows": rows, "imported": imported, "errors": errs, "dry_run": in.DryRun})
}

func (s *Server) timeline(w http.ResponseWriter, r *http.Request) {
	t, err := s.Svc.Timeline(r.Context(), chi.URLParam(r, "id"))
	s.respond(w, t, err)
}

func (s *Server) respond(w http.ResponseWriter, v any, err error) {
	switch {
	case err == campaigns.ErrNotFound:
		fail(w, 404, "not found")
	case err != nil:
		serverError(w, err)
	default:
		writeJSON(w, 200, v)
	}
}

// --- tracking ---

var pixel = []byte{0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a, 0x00, 0x00, 0x00, 0x0d, 0x49, 0x48, 0x44, 0x52, 0x00, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x01, 0x08, 0x06, 0x00, 0x00, 0x00, 0x1f, 0x15, 0xc4, 0x89, 0x00, 0x00, 0x00, 0x0d, 0x49, 0x44, 0x41, 0x54, 0x78, 0x9c, 0x63, 0xf8, 0xff, 0xff, 0x3f, 0x03, 0x00, 0x08, 0xfc, 0x02, 0xfe, 0x85, 0xa2, 0x0c, 0x0c, 0x00, 0x00, 0x00, 0x00, 0x49, 0x45, 0x4e, 0x44, 0xae, 0x42, 0x60, 0x82}

func (s *Server) claims(token, kind string) (tracking.Claims, bool) {
	c, err := tracking.Verify(s.Cfg.TokenSecret, token)
	return c, err == nil && c.Kind == kind
}

func (s *Server) click(w http.ResponseWriter, r *http.Request) {
	tok := chi.URLParam(r, "token")
	c, ok := s.claims(tok, tracking.KindClick)
	if !ok {
		http.NotFound(w, r)
		return
	}
	if err := s.Svc.Record(r.Context(), c.Campaign, c.Recipient, store.KindClicked); err != nil {
		serverError(w, err)
		return
	}
	http.Redirect(w, r, "/drill/"+tok, http.StatusFound)
}

func (s *Server) open(w http.ResponseWriter, r *http.Request) {
	c, ok := s.claims(strings.TrimSuffix(chi.URLParam(r, "file"), ".png"), tracking.KindOpen)
	if !ok {
		http.NotFound(w, r)
		return
	}
	if err := s.Svc.Record(r.Context(), c.Campaign, c.Recipient, store.KindOpened); err != nil {
		slog.Error("record open", "err", err)
	}
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(pixel)
}

// submit records only THAT a fake form was submitted. The request body is never read, so no values can be captured.
func (s *Server) submit(w http.ResponseWriter, r *http.Request) {
	tok := chi.URLParam(r, "token")
	c, ok := s.claims(tok, tracking.KindSubmit)
	if !ok {
		http.NotFound(w, r)
		return
	}
	if err := s.Svc.Record(r.Context(), c.Campaign, c.Recipient, store.KindSubmitted); err != nil {
		serverError(w, err)
		return
	}
	http.Redirect(w, r, "/drill/"+tok, http.StatusSeeOther)
}

// --- drill landing, lesson, reports ---

func (s *Server) drill(w http.ResponseWriter, r *http.Request) {
	c, err := tracking.Verify(s.Cfg.TokenSecret, chi.URLParam(r, "token"))
	if err != nil {
		fail(w, 404, "not found")
		return
	}
	cmp, _ := s.Store.GetCampaign(r.Context(), c.Campaign)
	emp, _ := s.Store.GetEmployee(r.Context(), c.Recipient)
	if cmp == nil || emp == nil {
		fail(w, 404, "not found")
		return
	}
	tpl, _ := s.Store.GetTemplate(r.Context(), cmp.TemplateID)
	if tpl == nil {
		fail(w, 404, "not found")
		return
	}
	first, _, _ := strings.Cut(emp.Name, " ")
	writeJSON(w, 200, map[string]any{
		"campaign": cmp.Name, "first_name": first, "brand": tpl.Brand, "subject": templates.Merge(tpl.Subject, map[string]string{"first_name": first}),
		"language": tpl.Language, "red_flags": tpl.RedFlags,
	})
}

func (s *Server) completeLesson(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Token string `json:"token"`
		Score int    `json:"score"`
	}
	if !decodeBody(w, r, &in) {
		return
	}
	c, err := tracking.Verify(s.Cfg.TokenSecret, in.Token)
	if err != nil {
		fail(w, 404, "not found")
		return
	}
	ctx := r.Context()
	if err := s.Svc.Record(ctx, c.Campaign, c.Recipient, store.KindLessonCompleted); err != nil {
		serverError(w, err)
		return
	}
	now := store.Now()
	_ = s.Store.PutLesson(ctx, store.Lesson{EmployeeID: c.Recipient, ID: "drill-" + c.Campaign, Title: "Spot the phish", Source: "drill", Status: "completed", AssignedAt: now, CompletedAt: now})
	writeJSON(w, 200, map[string]any{"completed": true, "score": in.Score})
}

// report is called by the Outlook add-in. The campaign comes from the X-Drill-Campaign message header.
func (s *Server) report(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Campaign  string `json:"campaign"`
		Recipient string `json:"recipient"`
	}
	if !decodeBody(w, r, &in) {
		return
	}
	if h := r.Header.Get("X-Drill-Campaign"); h != "" {
		in.Campaign = h
	}
	cmp, err := s.Store.GetCampaign(r.Context(), in.Campaign)
	if err != nil {
		serverError(w, err)
		return
	}
	rcp, err := s.Store.GetRecipient(r.Context(), in.Campaign, in.Recipient)
	if err != nil {
		serverError(w, err)
		return
	}
	if cmp == nil || rcp == nil { // not one of our drills: just forward to security
		writeJSON(w, 200, map[string]any{"drill": false, "points": 0})
		return
	}
	if err := s.Svc.Record(r.Context(), in.Campaign, in.Recipient, store.KindReported); err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, 200, map[string]any{"drill": true, "points": 1})
}

// --- mailbox (cloud simulated delivery) ---

func (s *Server) mailboxList(w http.ResponseWriter, r *http.Request) {
	if s.Mailbox == nil {
		writeJSON(w, 200, map[string]any{"mode": "smtp", "items": []mail.Entry{}})
		return
	}
	items, err := s.Mailbox.List(r.Context(), r.URL.Query().Get("campaign"))
	if err != nil {
		serverError(w, err)
		return
	}
	if items == nil {
		items = []mail.Entry{}
	}
	writeJSON(w, 200, map[string]any{"mode": "s3", "items": items})
}

func (s *Server) mailboxMessage(w http.ResponseWriter, r *http.Request) {
	if s.Mailbox == nil {
		fail(w, 404, "not found")
		return
	}
	e, err := s.Mailbox.Get(r.Context(), r.URL.Query().Get("key"), true)
	if err != nil {
		fail(w, 404, "not found")
		return
	}
	writeJSON(w, 200, e)
}
