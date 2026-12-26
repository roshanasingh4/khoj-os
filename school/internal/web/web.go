// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package web is the school dashboard: the staff pages (server-rendered,
// working without JavaScript), the parent view, and the device endpoints
// in docs/contracts.md ("School dashboard").
package web

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"html/template"
	"io/fs"
	"log"
	"net"
	"net/http"
	"net/url"
	"path"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/roshanasingh4/khoj-os/i18n"
	"github.com/roshanasingh4/khoj-os/school/internal/auth"
	"github.com/roshanasingh4/khoj-os/school/internal/integrations"
	"github.com/roshanasingh4/khoj-os/school/internal/ratelimit"
	"github.com/roshanasingh4/khoj-os/school/internal/store"
)

//go:embed templates/*.html
var templateFS embed.FS

//go:embed static
var staticFS embed.FS

// Config is how the server is run.
type Config struct {
	BaseURL      string // public URL, e.g. https://school.example.org or http://khoj-hub.local:8753
	Version      string
	AllowSignup  bool   // online: anyone may make a new school
	Secure       bool   // cookies only over HTTPS
	ClassroomURL string // the classroom console the teacher view opens
	TrustProxy   bool   // take the client address from X-Forwarded-For
	Hub          bool   // runs on a school hub (single school, LAN pairing)
	ImpactURL    string // khoj-impact's read-only API (http://127.0.0.1:8752); "" for none
	ImpactWWW    string // impact's page files, served at /impact/
	ImpactConfig string // where the school's opt-in is written (/etc/khoj/impact.json on a hub); "" for none
}

// Server is the dashboard.
type Server struct {
	Cfg     Config
	St      *store.Store
	Key     *auth.Key
	Fleet   *integrations.Fleet
	Exam    *integrations.Exam
	Updates *integrations.Updates
	Mail    Mailer
	Now     func() time.Time

	pages map[string]*template.Template

	loginIP    *ratelimit.Limiter // password tries per address
	loginEmail *ratelimit.Limiter // password tries per account
	mailLim    *ratelimit.Limiter // sign-in emails per address
	enrolLim   *ratelimit.Limiter // enrolment tries per address
	pairLim    *ratelimit.Limiter // pairing requests per address
	statusLim  *ratelimit.Limiter // pairing status checks per request
	joinLim    *ratelimit.Limiter // invite code tries per address
	signinLim  *ratelimit.Limiter // parent link lookups per address
	deviceLim  *ratelimit.Limiter // device calls per device
	cmdLim     *ratelimit.Limiter // commands per staff member

	waitMu  sync.Mutex
	waiters map[int64][]chan struct{}
}

// New makes the server.
func New(cfg Config, st *store.Store, key *auth.Key) (*Server, error) {
	s := &Server{
		Cfg: cfg, St: st, Key: key, Now: time.Now,
		Fleet: integrations.NewFleet("", ""), Exam: integrations.NewExam("", ""), Updates: integrations.NewUpdates(""),
		loginIP:    ratelimit.New(30, 15*time.Minute),
		loginEmail: ratelimit.New(10, 15*time.Minute),
		mailLim:    ratelimit.New(5, 15*time.Minute),
		enrolLim:   ratelimit.New(20, 15*time.Minute),
		pairLim:    ratelimit.New(30, 15*time.Minute),
		statusLim:  ratelimit.New(600, 15*time.Minute),
		joinLim:    ratelimit.New(20, 15*time.Minute),
		signinLim:  ratelimit.New(60, 15*time.Minute),
		deviceLim:  ratelimit.New(1200, time.Hour),
		cmdLim:     ratelimit.New(120, time.Hour),
		waiters:    map[int64][]chan struct{}{},
	}
	if err := s.parseTemplates(); err != nil {
		return nil, err
	}
	return s, nil
}

// SetClock replaces the clock everywhere (tests).
func (s *Server) SetClock(now func() time.Time) {
	s.Now = now
	s.St.Now = now
	for _, l := range []*ratelimit.Limiter{s.loginIP, s.loginEmail, s.mailLim, s.enrolLim, s.pairLim, s.statusLim, s.joinLim, s.signinLim, s.deviceLim, s.cmdLim} {
		l.SetClock(now)
	}
}

func (s *Server) parseTemplates() error {
	funcs := template.FuncMap{
		"asset": func(name string) string { return "/static/" + name + "?v=" + url.QueryEscape(s.Cfg.Version) },
		"join":  strings.Join,
		"add":   func(a, b int) int { return a + b },
		"pct": func(a, b int) int {
			if b <= 0 {
				return 0
			}
			v := a * 100 / b
			if v > 100 {
				v = 100
			}
			return v
		},
		"has": func(list []string, v string) bool {
			for _, x := range list {
				if x == v {
					return true
				}
			}
			return false
		},
		"hasID": func(list []int64, v int64) bool {
			for _, x := range list {
				if x == v {
					return true
				}
			}
			return false
		},
		"langs": func() []i18n.Language { return Languages },
		"langname": func(code string) string {
			return i18n.Lookup(code).Name
		},
		"updkey":  updateKey,
		"updtone": updateTone,
		"dict": func(kv ...any) map[string]any {
			m := map[string]any{}
			for i := 0; i+1 < len(kv); i += 2 {
				m[fmt.Sprint(kv[i])] = kv[i+1]
			}
			return m
		},
		"deref": func(p *int) int {
			if p == nil {
				return 0
			}
			return *p
		},
		"list":  func(v ...string) []string { return v },
		"qr":    qrSVG,
		"group": auth.GroupCode,
		"fp":    auth.Fingerprint,
		"safeURL": func(s string) template.URL {
			if strings.HasPrefix(s, "https://") || strings.HasPrefix(s, "http://") {
				return template.URL(s)
			}
			return "#"
		},
	}
	s.pages = map[string]*template.Template{}
	files, err := fs.Glob(templateFS, "templates/*.html")
	if err != nil {
		return err
	}
	for _, f := range files {
		name := strings.TrimSuffix(path.Base(f), ".html")
		if name == "layout" || strings.HasPrefix(name, "_") {
			continue
		}
		t, err := template.New("layout.html").Funcs(funcs).ParseFS(templateFS, "templates/layout.html", "templates/_*.html", f)
		if err != nil {
			return fmt.Errorf("template %s: %w", name, err)
		}
		s.pages[name] = t
	}
	return nil
}

// Handler returns the whole site.
func (s *Server) Handler() http.Handler {
	m := http.NewServeMux()
	static, _ := fs.Sub(staticFS, "static")
	fsrv := http.FileServer(http.FS(static))
	m.Handle("GET /static/", http.StripPrefix("/static/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "public, max-age=86400")
		fsrv.ServeHTTP(w, r)
	})))
	m.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("ok\n")) })
	s.routesDevice(m)
	s.routesPublic(m)
	s.routesStaff(m)
	return s.secure(m)
}

// secure adds the headers every reply carries, and refuses cross-site
// writes from browsers.
func (s *Server) secure(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Content-Security-Policy", "default-src 'none'; script-src 'self'; style-src 'self'; img-src 'self' data:; form-action 'self'; frame-ancestors 'none'; base-uri 'none'; connect-src 'self'")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "same-origin")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Cross-Origin-Opener-Policy", "same-origin")
		h.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
		if s.Cfg.Secure {
			h.Set("Strict-Transport-Security", "max-age=31536000")
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead && !strings.HasPrefix(r.URL.Path, "/api/school/v1/devices/") {
			// Browser writes must come from this site (Sec-Fetch-Site or
			// Origin), on top of the CSRF token.
			if site := r.Header.Get("Sec-Fetch-Site"); site != "" && site != "same-origin" && site != "none" {
				http.Error(w, "cross-site request refused", http.StatusForbidden)
				return
			}
			if o := r.Header.Get("Origin"); o != "" && o != "null" {
				if u, err := url.Parse(o); err != nil || u.Host != r.Host {
					http.Error(w, "cross-site request refused", http.StatusForbidden)
					return
				}
			}
		}
		next.ServeHTTP(w, r)
	})
}

// clientIP is the caller's address (no port).
func (s *Server) clientIP(r *http.Request) string {
	if s.Cfg.TrustProxy {
		if f := r.Header.Get("X-Forwarded-For"); f != "" {
			parts := strings.Split(f, ",")
			return strings.TrimSpace(parts[len(parts)-1])
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

// privateIP reports a loopback, link-local or RFC 1918 / ULA address.
func privateIP(ip string) bool {
	a := net.ParseIP(ip)
	return a != nil && (a.IsLoopback() || a.IsPrivate() || a.IsLinkLocalUnicast())
}

// baseURL is the public URL of the dashboard.
func (s *Server) baseURL(r *http.Request) string {
	if s.Cfg.BaseURL != "" {
		return strings.TrimRight(s.Cfg.BaseURL, "/")
	}
	scheme := "http"
	if r.TLS != nil || s.Cfg.Secure {
		scheme = "https"
	}
	return scheme + "://" + r.Host
}

// ---------- Sessions ----------

const (
	cookieSession = "khoj_school"
	cookieLang    = "khoj_lang"
	cookieTheme   = "khoj_theme"
	cookieMagic   = "khoj_school_magic"
	sessionTTL    = 12 * time.Hour
)

// Ctx is the signed-in staff member for one request.
type Ctx struct {
	User     store.User
	Member   store.Membership // zero OrgID: no school chosen
	Org      store.Org
	CSRF     string
	tokenH   string
	Schools  []store.Membership
	Teaching []store.Class // a teacher's classes
}

// Role is the member's role in the current school.
func (c *Ctx) Role() string { return c.Member.Role }

func (s *Server) setCookie(w http.ResponseWriter, name, value string, maxAge int, httpOnly bool) {
	http.SetCookie(w, &http.Cookie{Name: name, Value: value, Path: "/", MaxAge: maxAge, HttpOnly: httpOnly,
		Secure: s.Cfg.Secure, SameSite: http.SameSiteLaxMode})
}

func (s *Server) startSession(w http.ResponseWriter, userID int64) error {
	ms, err := s.St.Memberships(userID)
	if err != nil {
		return err
	}
	var org int64
	if len(ms) == 1 {
		org = ms[0].OrgID
	}
	tok := auth.Token(32)
	if err := s.St.CreateSession(auth.HashToken(tok), userID, org, auth.Token(24), sessionTTL); err != nil {
		return err
	}
	s.setCookie(w, cookieSession, tok, int(sessionTTL.Seconds()), true)
	return nil
}

func (s *Server) session(r *http.Request) (*Ctx, bool) {
	c, err := r.Cookie(cookieSession)
	if err != nil || len(c.Value) < 20 || len(c.Value) > 100 {
		return nil, false
	}
	h := auth.HashToken(c.Value)
	sess, err := s.St.Session(h)
	if err != nil {
		return nil, false
	}
	u, err := s.St.UserByID(sess.UserID)
	if err != nil {
		return nil, false
	}
	x := &Ctx{User: u, CSRF: sess.CSRF, tokenH: h}
	x.Schools, _ = s.St.Memberships(u.ID)
	if sess.OrgID != 0 {
		if m, err := s.St.Member(sess.OrgID, u.ID); err == nil {
			x.Member = m
			x.Org, _ = s.St.Org(m.OrgID)
			if m.Role == store.RoleTeacher {
				x.Teaching, _ = s.St.Classes(m.OrgID, u.ID)
			}
		}
	}
	return x, true
}

// staff wraps a handler that needs a signed-in member of a school with a
// permission. Writes need the session's CSRF token.
func (s *Server) staff(perm string, h func(http.ResponseWriter, *http.Request, *Ctx)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		c, ok := s.session(r)
		if !ok {
			http.Redirect(w, r, "/login?next="+url.QueryEscape(r.URL.RequestURI()), http.StatusSeeOther)
			return
		}
		if c.Member.OrgID == 0 {
			http.Redirect(w, r, "/switch?next="+url.QueryEscape(r.URL.RequestURI()), http.StatusSeeOther)
			return
		}
		if r.Method == http.MethodPost {
			r.Body = http.MaxBytesReader(w, r.Body, 4<<20)
			tok := r.Header.Get("X-CSRF-Token")
			if tok == "" {
				tok = r.FormValue("csrf")
			}
			if !auth.Equal(tok, c.CSRF) {
				s.fail(w, r, c, http.StatusForbidden, "err.csrf")
				return
			}
		}
		if perm != "" && !Can(c.Role(), perm) {
			s.fail(w, r, c, http.StatusNotFound, "err.notfound")
			return
		}
		h(w, r, c)
	}
}

// signedIn wraps a handler that needs only a signed-in user.
func (s *Server) signedIn(h func(http.ResponseWriter, *http.Request, *Ctx)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		c, ok := s.session(r)
		if !ok {
			http.Redirect(w, r, "/login?next="+url.QueryEscape(r.URL.RequestURI()), http.StatusSeeOther)
			return
		}
		if r.Method == http.MethodPost {
			if !auth.Equal(r.FormValue("csrf"), c.CSRF) {
				s.fail(w, r, c, http.StatusForbidden, "err.csrf")
				return
			}
		}
		h(w, r, c)
	}
}

// ---------- Rendering ----------

// Page is what every template gets.
type Page struct {
	Lang    string
	Theme   string
	Title   string
	Nav     string
	Path    string
	Flash   string
	Error   string
	Ctx     *Ctx
	Version string
	Hub     bool
	Mail    bool
	Signup  bool
	Data    any
	Now     time.Time
}

// T translates a key.
func (p *Page) T(key string, args ...any) string { return tr(p.Lang, key, args...) }

// AuditLine is an audit log line in the page's language.
func (p *Page) AuditLine(e store.AuditEntry) string { return auditText(p.Lang, e) }

// Can reports whether the viewer has a permission.
func (p *Page) Can(perm string) bool { return p.Ctx != nil && Can(p.Ctx.Role(), perm) }

// Date formats a time in the school's zone.
func (p *Page) Date(t time.Time) string {
	if t.IsZero() {
		return p.T("never")
	}
	return t.In(p.loc()).Format("2 Jan 2006")
}

// When formats a time and date in the school's zone.
func (p *Page) When(t time.Time) string {
	if t.IsZero() {
		return p.T("never")
	}
	return t.In(p.loc()).Format("2 Jan 15:04")
}

// Ago says how long ago, in words.
func (p *Page) Ago(t time.Time) string {
	if t.IsZero() {
		return p.T("never")
	}
	d := p.Now.Sub(t)
	switch {
	case d < 2*time.Minute:
		return p.T("ago.now")
	case d < time.Hour:
		return p.T("ago.min", int(d.Minutes()))
	case d < 48*time.Hour:
		return p.T("ago.hour", int(d.Hours()))
	}
	return p.T("ago.day", int(d.Hours()/24))
}

func (p *Page) loc() *time.Location {
	if p.Ctx != nil && p.Ctx.Org.ID != 0 {
		return p.Ctx.Org.Location()
	}
	return time.FixedZone("IST", 5*3600+1800)
}

func (s *Server) lang(r *http.Request) string {
	saved := ""
	if c, err := r.Cookie(cookieLang); err == nil && langOK(c.Value) {
		saved = c.Value
	}
	return i18n.Negotiate(r.Header.Get("Accept-Language"), saved)
}

func (s *Server) page(r *http.Request, c *Ctx, title, nav string, data any) *Page {
	p := &Page{Lang: s.lang(r), Title: title, Nav: nav, Path: r.URL.RequestURI(), Ctx: c, Version: s.Cfg.Version,
		Hub: s.Cfg.Hub, Mail: s.Mail != nil, Signup: s.Cfg.AllowSignup, Data: data, Now: s.Now()}
	if t, err := r.Cookie(cookieTheme); err == nil && (t.Value == "light" || t.Value == "dark") {
		p.Theme = t.Value
	}
	if f := r.URL.Query().Get("ok"); f != "" && isFlash(f) {
		p.Flash = "ok." + f
	}
	return p
}

func (s *Server) render(w http.ResponseWriter, status int, name string, p *Page) {
	t, ok := s.pages[name]
	if !ok {
		log.Printf("no template %s", name)
		http.Error(w, "internal error", 500)
		return
	}
	var b strings.Builder
	if err := t.ExecuteTemplate(&b, "layout.html", p); err != nil {
		log.Printf("template %s: %v", name, err)
		http.Error(w, "internal error", 500)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	w.Write([]byte(b.String()))
}

// fail shows an error page.
func (s *Server) fail(w http.ResponseWriter, r *http.Request, c *Ctx, status int, msg string) {
	p := s.page(r, c, "err.title", "", nil)
	p.Error = msg
	s.render(w, status, "error", p)
}

// done redirects after a write, with a flash key.
func done(w http.ResponseWriter, r *http.Request, to, flash string) {
	if flash != "" {
		sep := "?"
		if strings.Contains(to, "?") {
			sep = "&"
		}
		to += sep + "ok=" + flash
	}
	http.Redirect(w, r, to, http.StatusSeeOther)
}

// id reads a numeric path value.
func id(r *http.Request, name string) int64 {
	v, err := strconv.ParseInt(r.PathValue(name), 10, 64)
	if err != nil || v < 1 {
		return 0
	}
	return v
}

func formID(r *http.Request, name string) int64 {
	v, _ := strconv.ParseInt(r.FormValue(name), 10, 64)
	return v
}

// notFound answers for a missing row or one of another school.
func (s *Server) notFound(w http.ResponseWriter, r *http.Request, c *Ctx, err error) bool {
	if errors.Is(err, store.ErrNotFound) {
		s.fail(w, r, c, http.StatusNotFound, "err.notfound")
		return true
	}
	if err != nil {
		log.Printf("%s: %v", r.Pattern, err) // the pattern, never the path: some paths hold tokens
		s.fail(w, r, c, http.StatusInternalServerError, "err.internal")
		return true
	}
	return false
}

// ctx is the context for calls to other services (their clients have
// their own timeouts).
func (s *Server) ctx(r *http.Request) context.Context { return r.Context() }

// clean trims a form value and caps its length in characters.
func clean(s string, max int) string {
	s = strings.TrimSpace(strings.ReplaceAll(s, "\x00", ""))
	r := []rune(s)
	if len(r) > max {
		r = r[:max]
	}
	return string(r)
}
