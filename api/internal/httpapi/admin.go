package httpapi

import (
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"phishdrill/internal/store"
)

// --- auth (HS256 JWT) ---

var b64 = base64.RawURLEncoding

func signJWT(secret []byte, sub string) string {
	head := b64.EncodeToString([]byte(`{"alg":"HS256","typ":"JWT"}`))
	claims, _ := json.Marshal(map[string]any{"sub": sub, "exp": time.Now().Add(12 * time.Hour).Unix()})
	p := head + "." + b64.EncodeToString(claims)
	h := hmac.New(sha256.New, secret)
	h.Write([]byte(p))
	return p + "." + b64.EncodeToString(h.Sum(nil))
}

func verifyJWT(secret []byte, tok string) bool {
	i := strings.LastIndex(tok, ".")
	if i < 0 {
		return false
	}
	h := hmac.New(sha256.New, secret)
	h.Write([]byte(tok[:i]))
	if !hmac.Equal([]byte(tok[i+1:]), []byte(b64.EncodeToString(h.Sum(nil)))) {
		return false
	}
	parts := strings.Split(tok, ".")
	raw, err := b64.DecodeString(parts[1])
	if err != nil {
		return false
	}
	var c struct {
		Exp int64 `json:"exp"`
	}
	return json.Unmarshal(raw, &c) == nil && c.Exp > time.Now().Unix()
}

func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	var in struct{ Email, Password string }
	if !decodeBody(w, r, &in) {
		return
	}
	okEmail := subtle.ConstantTimeCompare([]byte(in.Email), []byte(s.Cfg.AdminEmail)) == 1
	okPass := subtle.ConstantTimeCompare([]byte(in.Password), []byte(s.Cfg.AdminPassword)) == 1
	if !okEmail || !okPass {
		fail(w, http.StatusUnauthorized, "invalid credentials")
		return
	}
	writeJSON(w, 200, map[string]string{"token": signJWT(s.Cfg.JWTSecret, in.Email)})
}

func (s *Server) requireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tok := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		if !verifyJWT(s.Cfg.JWTSecret, tok) {
			fail(w, http.StatusUnauthorized, "unauthorized")
			return
		}
		next.ServeHTTP(w, r)
	})
}

// --- templates ---

func (s *Server) listTemplates(w http.ResponseWriter, r *http.Request) {
	ts, err := s.Store.ListTemplates(r.Context())
	if err != nil {
		serverError(w, err)
		return
	}
	if ts == nil {
		ts = []store.Template{}
	}
	writeJSON(w, 200, ts)
}

func (s *Server) getTemplate(w http.ResponseWriter, r *http.Request) {
	t, err := s.Store.GetTemplate(r.Context(), chi.URLParam(r, "id"))
	if err != nil {
		serverError(w, err)
		return
	}
	if t == nil {
		fail(w, 404, "not found")
		return
	}
	writeJSON(w, 200, t)
}

func (s *Server) saveTemplate(w http.ResponseWriter, r *http.Request) {
	var t store.Template
	if !decodeBody(w, r, &t) {
		return
	}
	if id := chi.URLParam(r, "id"); id != "" {
		t.ID = id
	}
	if t.Name == "" || t.Subject == "" || t.BodyHTML == "" || t.Difficulty < 1 || t.Difficulty > 3 {
		fail(w, 400, "name, subject, body_html and difficulty 1-3 are required")
		return
	}
	if t.ID == "" {
		t.ID = "t-" + store.Slug(t.Name)
	}
	if t.RedFlags == nil {
		t.RedFlags = []store.RedFlag{}
	}
	if err := s.Store.PutTemplate(r.Context(), t); err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, 200, t)
}

// --- campaigns ---

func (s *Server) listCampaigns(w http.ResponseWriter, r *http.Request) {
	cs, err := s.Store.ListCampaigns(r.Context())
	if err != nil {
		serverError(w, err)
		return
	}
	if cs == nil {
		cs = []store.Campaign{}
	}
	writeJSON(w, 200, cs)
}

func (s *Server) getCampaign(w http.ResponseWriter, r *http.Request) {
	c, err := s.Store.GetCampaign(r.Context(), chi.URLParam(r, "id"))
	if err != nil {
		serverError(w, err)
		return
	}
	if c == nil {
		fail(w, 404, "not found")
		return
	}
	writeJSON(w, 200, c)
}

func (s *Server) createCampaign(w http.ResponseWriter, r *http.Request) {
	var c store.Campaign
	if !decodeBody(w, r, &c) {
		return
	}
	if c.Name == "" || c.TemplateID == "" || len(c.Departments) == 0 {
		fail(w, 400, "name, template_id and departments are required")
		return
	}
	if t, err := s.Store.GetTemplate(r.Context(), c.TemplateID); err != nil || t == nil {
		fail(w, 400, "unknown template")
		return
	}
	c.ID = "c-" + strings.ToLower(store.Slug(c.Name)) + "-" + time.Now().UTC().Format("0102150405")
	c.Status, c.Total, c.Sent, c.CreatedAt = store.StatusDraft, 0, 0, store.Now()
	if err := s.Store.PutCampaign(r.Context(), c); err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, 201, c)
}

func (s *Server) launch(w http.ResponseWriter, r *http.Request) {
	c, err := s.Svc.Launch(r.Context(), chi.URLParam(r, "id"))
	s.respond(w, c, err)
}

func (s *Server) results(w http.ResponseWriter, r *http.Request) {
	res, err := s.Svc.Results(r.Context(), chi.URLParam(r, "id"))
	s.respond(w, res, err)
}

func (s *Server) overview(w http.ResponseWriter, r *http.Request) {
	o, err := s.Svc.Overview(r.Context())
	s.respond(w, o, err)
}

func (s *Server) assignLessons(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Department string `json:"department"`
		Title      string `json:"title"`
	}
	if !decodeBody(w, r, &in) {
		return
	}
	if in.Department == "" {
		fail(w, 400, "department is required")
		return
	}
	if in.Title == "" {
		in.Title = "Phishing refresher"
	}
	n, err := s.Svc.AssignRefresher(r.Context(), in.Department, in.Title)
	s.respond(w, map[string]int{"assigned": n}, err)
}
