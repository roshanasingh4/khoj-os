// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package store

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"mime"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// Config is the service's configuration (flags in cmd/khoj-store).
type Config struct {
	Listen     string   // 127.0.0.1:8747
	Catalog    string   // /usr/share/khoj-os/store/catalog.json
	Meta       string   // icons/ and shots/ (/usr/share/khoj-os/store/meta)
	WWW        string   // the store pages (/usr/share/khoj-os/store/www)
	Shared     string   // the design system (/usr/share/khoj-os/www/shared)
	Policyd    string   // http://127.0.0.1:8731
	Requests   string   // the requests service (requests/), which carries "Ask guardian" to the right adult
	Web        string   // http://127.0.0.1:8730 (system bar API)
	StateDir   string   // /var/lib/khoj-store (requests)
	CacheDir   string   // /var/cache/khoj-store (hub copies)
	Helper     string   // /usr/lib/khoj-os/store/khoj-store-flatpak
	Ostree     string   // ostree
	Hub        string   // the school hub's apps folder; empty: the enrolled or mDNS hub at :8765/apps/
	MediaGlobs []string // where USB sticks are mounted
	Every      time.Duration
}

// Server is the store backend.
type Server struct {
	cfg     Config
	catalog *Catalog
	client  *http.Client
	web     *httputil.ReverseProxy
	log     *slog.Logger
	queue   chan *Job

	mu          sync.Mutex
	jobs        []*Job
	requests    []*Request
	installed   *Installed
	installedAt time.Time
	flatpakOK   bool
	hubFound    string // the last hub found by mDNS
	hubFoundAt  time.Time
}

const csp = "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; " +
	"connect-src 'self'; object-src 'none'; base-uri 'none'; form-action 'self'; frame-ancestors 'none'"

// New makes a server. Run starts its background work.
func New(cfg Config, log *slog.Logger) (*Server, error) {
	c, err := LoadCatalog(cfg.Catalog)
	if err != nil {
		return nil, err
	}
	if cfg.Every <= 0 {
		cfg.Every = 30 * time.Second
	}
	if cfg.Ostree == "" {
		cfg.Ostree = "ostree"
	}
	s := &Server{cfg: cfg, catalog: c, log: log, queue: make(chan *Job, 32),
		client: &http.Client{Timeout: 8 * time.Second}}
	u, err := url.Parse(cfg.Web)
	if err != nil || u.Host == "" {
		return nil, fmt.Errorf("bad -web %q", cfg.Web)
	}
	s.web = &httputil.ReverseProxy{
		Rewrite: func(pr *httputil.ProxyRequest) {
			pr.SetURL(u)
			pr.Out.Host = u.Host
			pr.Out.Header.Del("Cookie")
			// The request passed this server's same-origin check; khoj-web checks it again as its own page.
			if pr.In.Header.Get("Origin") != "" {
				pr.Out.Header.Set("Origin", "http://"+u.Host)
			}
		},
	}
	if err := os.MkdirAll(cfg.StateDir, 0o700); err != nil {
		return nil, err
	}
	s.loadRequests()
	return s, nil
}

// Run does the background work until ctx ends: the install queue, the list of installed apps, and requests.
func (s *Server) Run(ctx context.Context) {
	go s.worker(ctx)
	s.refreshInstalled(ctx)
	t := time.NewTicker(s.cfg.Every)
	defer t.Stop()
	n := 0
	for {
		s.syncRequests(ctx)
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
		if n++; n%4 == 0 {
			s.refreshInstalled(ctx)
		}
	}
}

// Busy reports work that goes on without a page open: an install or removal queued or running, or a guardian
// request still pending or approved (Run asks the requests service for the answer and installs the app). A
// socket-activated store does not exit for being idle while it is true (cmd/khoj-store).
func (s *Server) Busy() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, j := range s.jobs {
		if !finished(j.State) {
			return true
		}
	}
	for _, r := range s.requests {
		if r.State == "pending" || r.State == "approved" {
			return true
		}
	}
	return false
}

/* ---------- HTTP plumbing ---------- */

func (s *Server) hostOK(r *http.Request) bool {
	h, port, err := net.SplitHostPort(r.Host)
	if err != nil {
		return false
	}
	_, lport, _ := net.SplitHostPort(s.cfg.Listen)
	return (h == "127.0.0.1" || h == "localhost") && port == lport
}

func sameOrigin(r *http.Request) bool {
	o := r.Header.Get("Origin")
	if o == "" {
		return r.Header.Get("Sec-Fetch-Site") == ""
	}
	return o == "http://"+r.Host
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func errJSON(w http.ResponseWriter, status int, code string) {
	writeJSON(w, status, map[string]string{"error": code})
}

func sendDenial(w http.ResponseWriter, d *denial) {
	if d.body != nil {
		if ra := d.hdr.Get("Retry-After"); ra != "" {
			w.Header().Set("Retry-After", ra)
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		w.WriteHeader(d.status)
		_, _ = w.Write(d.body)
		return
	}
	errJSON(w, d.status, d.code)
}

func decode(r *http.Request, v any) error {
	dec := json.NewDecoder(io.LimitReader(r.Body, 16<<10))
	dec.DisallowUnknownFields()
	return dec.Decode(v)
}

// Pages the single-page store answers with index.html.
func pageRoute(p string) bool {
	switch {
	case p == "/", p == "/installed", p == "/requests", p == "/offline", p == "/search":
		return true
	case strings.HasPrefix(p, "/c/"), strings.HasPrefix(p, "/app/"):
		return !strings.Contains(p[1:], "..")
	}
	return false
}

// ServeHTTP is the store's pages and API.
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h := w.Header()
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Referrer-Policy", "no-referrer")
	if !s.hostOK(r) {
		http.Error(w, "misdirected request", http.StatusMisdirectedRequest)
		return
	}
	write := r.Method != http.MethodGet && r.Method != http.MethodHead
	if write {
		if !sameOrigin(r) {
			errJSON(w, http.StatusForbidden, "forbidden_origin")
			return
		}
		if mt, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type")); mt != "application/json" {
			errJSON(w, http.StatusUnsupportedMediaType, "bad_request")
			return
		}
	}
	p := r.URL.Path
	switch {
	case p == "/v1/apps" && !write:
		writeJSON(w, http.StatusOK, s.apps(r.Context()))
	case p == "/v1/jobs" && !write:
		writeJSON(w, http.StatusOK, map[string]any{"jobs": s.jobsCopy()})
	case p == "/v1/requests" && !write:
		writeJSON(w, http.StatusOK, map[string]any{"requests": s.requestsCopy()})
	case p == "/v1/sources" && !write:
		writeJSON(w, http.StatusOK, map[string]any{"sources": s.usbSources(), "hub": s.hubDefault(r.Context(), true)})
	case p == "/v1/sources/hub" && !write:
		s.hubList(w, r)
	case p == "/v1/install" && r.Method == http.MethodPost:
		s.install(w, r)
	case p == "/v1/remove" && r.Method == http.MethodPost:
		s.remove(w, r)
	case strings.HasPrefix(p, "/v1/jobs/") && strings.HasSuffix(p, "/cancel") && r.Method == http.MethodPost:
		id := strings.TrimSuffix(strings.TrimPrefix(p, "/v1/jobs/"), "/cancel")
		if !s.cancelJob(id) {
			errJSON(w, http.StatusNotFound, "not_found")
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"jobs": s.jobsCopy()})
	case p == "/v1/requests" && r.Method == http.MethodPost:
		s.ask(w, r)
	case strings.HasPrefix(p, "/v1/requests/") && r.Method == http.MethodPost:
		s.answer(w, r, strings.TrimPrefix(p, "/v1/requests/"))
	case p == "/api/policyd/v1/state" && !write:
		s.web.ServeHTTP(w, r) // the shared runtime's lock screen, time warnings and language; read only
	case strings.HasPrefix(p, "/api/system/"):
		s.web.ServeHTTP(w, r) // the system bar
	case write:
		errJSON(w, http.StatusMethodNotAllowed, "method_not_allowed")
	case pageRoute(p):
		s.file(w, r, s.cfg.WWW, "index.html")
	case strings.HasPrefix(p, "/shared/"):
		s.file(w, r, s.cfg.Shared, strings.TrimPrefix(p, "/shared/"))
	case p == "/classroom/hook.js":
		// The shared runtime imports khoj-web's classroom hook on every page; classroom is not on this origin.
		emptyModule(w, "classroom is not on this origin")
	case strings.HasPrefix(p, "/reader-mode/"):
		// The reading layer (contrast and text size for every page), next to the design system as in khoj-web.
		dir, rel := filepath.Join(filepath.Dir(s.cfg.Shared), "reader-mode"), strings.TrimPrefix(p, "/reader-mode/")
		if _, err := os.Stat(filepath.Join(dir, filepath.FromSlash(rel))); err != nil && rel == "theme.js" {
			emptyModule(w, "the reading layer is not installed")
			return
		}
		s.file(w, r, dir, rel)
	case strings.HasPrefix(p, "/meta/"):
		s.file(w, r, s.cfg.Meta, strings.TrimPrefix(p, "/meta/"))
	case len(p) > 1 && !strings.Contains(p[1:], "/"):
		s.file(w, r, s.cfg.WWW, p[1:])
	default:
		http.NotFound(w, r)
	}
}

var fileTypes = map[string]string{
	".html": "text/html; charset=utf-8", ".css": "text/css; charset=utf-8", ".js": "text/javascript; charset=utf-8",
	".svg": "image/svg+xml", ".woff2": "font/woff2", ".png": "image/png", ".jpg": "image/jpeg", ".jpeg": "image/jpeg",
	".webp": "image/webp", ".json": "application/json; charset=utf-8",
}

// emptyModule answers a JS module the shared runtime imports when its component is not here.
func emptyModule(w http.ResponseWriter, why string) {
	h := w.Header()
	h.Set("Content-Type", "text/javascript; charset=utf-8")
	h.Set("Cache-Control", "no-cache")
	h.Set("Content-Security-Policy", csp)
	h.Set("Cross-Origin-Resource-Policy", "same-origin")
	_, _ = io.WriteString(w, "// "+why+"\nexport {};\n")
}

func (s *Server) file(w http.ResponseWriter, r *http.Request, dir, rel string) {
	ext := strings.ToLower(path.Ext(rel))
	ct, ok := fileTypes[ext]
	if rel == "" || !ok || strings.Contains(rel, "..") || strings.Contains(rel, "/.") || strings.HasPrefix(rel, ".") {
		http.NotFound(w, r)
		return
	}
	f, err := os.Open(filepath.Join(dir, filepath.FromSlash(rel)))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil || st.IsDir() {
		http.NotFound(w, r)
		return
	}
	h := w.Header()
	h.Set("Content-Type", ct)
	if strings.HasPrefix(ct, "image/") && ext != ".svg" {
		h.Set("Cache-Control", "max-age=86400")
	} else {
		h.Set("Cache-Control", "no-cache")
	}
	h.Set("Content-Security-Policy", csp)
	h.Set("Cross-Origin-Opener-Policy", "same-origin")
	h.Set("Cross-Origin-Embedder-Policy", "require-corp")
	h.Set("Cross-Origin-Resource-Policy", "same-origin")
	http.ServeContent(w, r, rel, st.ModTime(), f)
}

/* ---------- API ---------- */

// AppView is an app as the pages see it: the catalog entry and its state on this computer.
type AppView struct {
	App
	Installed        bool     `json:"installed"`
	InstalledVersion string   `json:"installed_version,omitempty"`
	Approved         bool     `json:"approved"`
	RuntimeName      string   `json:"runtime_name,omitempty"`
	RuntimeInstalled bool     `json:"runtime_installed"`
	RuntimeDownload  int64    `json:"runtime_download_size,omitempty"`
	RuntimeSize      int64    `json:"runtime_installed_size,omitempty"`
	Request          *Request `json:"request,omitempty"`
}

// apps is GET /v1/apps.
func (s *Server) apps(ctx context.Context) map[string]any {
	st, perr := s.policyGet(ctx)
	install, reason := "allowed", ""
	switch {
	case perr != nil:
		install, reason = "unavailable", "policy_unavailable"
	case !st.NowAllowed:
		install, reason = "blocked", "time_over"
	case st.Policy.ExamMode:
		install, reason = "blocked", "exam_mode"
	case !st.Policy.InstallAllowed:
		install, reason = "ask", "install_locked"
	}
	hub := s.hubFrom(ctx, st, false)
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.flatpakOK && install != "blocked" {
		install, reason = "unavailable", "flatpak_unavailable"
	}
	inst := map[string]string{}
	rts := map[string]bool{}
	if s.installed != nil {
		for _, a := range s.installed.Apps {
			inst[a.ID] = a.Version
		}
		for _, r := range s.installed.Runtimes {
			rts[r.Ref] = true
		}
	}
	views := make([]AppView, 0, len(s.catalog.Apps))
	for _, a := range s.catalog.Apps {
		v := AppView{App: a, RuntimeInstalled: a.Runtime == "" || rts[a.Runtime], Request: s.requestForLocked(a.ID)}
		v.LicenceException = "" // for CI and reviewers, not the pages
		v.InstalledVersion, v.Installed = inst[a.ID]
		if v.Installed && v.InstalledVersion == "" {
			v.InstalledVersion = a.Version
		}
		if perr == nil {
			v.Approved = st.Approved(a.ID)
		}
		if rt, ok := s.catalog.Runtimes[a.Runtime]; ok {
			v.RuntimeName, v.RuntimeDownload, v.RuntimeSize = rt.Name, rt.DownloadSize, rt.InstalledSize
		}
		views = append(views, v)
	}
	return map[string]any{
		"install": install, "reason": nilIfEmpty(reason), "categories": s.catalog.Categories, "apps": views,
		"builtin": s.catalog.Builtin, "coming": s.catalog.Coming, "hub": hub,
	}
}

func nilIfEmpty(s string) any {
	if s == "" {
		return nil
	}
	return s
}

type installBody struct {
	App    string `json:"app"`
	PIN    string `json:"guardian_pin,omitempty"`
	Source *struct {
		Kind string `json:"kind"` // usb, hub
		Path string `json:"path,omitempty"`
		URL  string `json:"url,omitempty"`
	} `json:"source,omitempty"`
}

// install is POST /v1/install { app, guardian_pin?, source? }.
func (s *Server) install(w http.ResponseWriter, r *http.Request) {
	var in installBody
	if err := decode(r, &in); err != nil || !ValidAppID(in.App) {
		errJSON(w, http.StatusBadRequest, "bad_request")
		return
	}
	if d := s.authorize(r.Context(), in.App, "install", in.PIN); d != nil {
		sendDenial(w, d)
		return
	}
	j := &Job{App: in.App, Action: "install", Source: "internet"}
	if in.Source != nil {
		switch in.Source.Kind {
		case "usb":
			repo, ok := s.usbRepo(in.Source.Path, in.App)
			if !ok {
				errJSON(w, http.StatusNotFound, "not_on_source")
				return
			}
			j.Source, j.sideload = "usb", repo
		case "hub":
			u, err := hubURL(in.Source.URL)
			if err != nil {
				errJSON(w, http.StatusBadRequest, "bad_url")
				return
			}
			j.Source, j.hubURL = "hub", u
		default:
			errJSON(w, http.StatusBadRequest, "bad_request")
			return
		}
	}
	job, _ := s.enqueue(j)
	writeJSON(w, http.StatusAccepted, map[string]any{"job": job})
}

// remove is POST /v1/remove { app, guardian_pin? }.
func (s *Server) remove(w http.ResponseWriter, r *http.Request) {
	var in struct {
		App string `json:"app"`
		PIN string `json:"guardian_pin,omitempty"`
	}
	if err := decode(r, &in); err != nil || !ValidAppID(in.App) {
		errJSON(w, http.StatusBadRequest, "bad_request")
		return
	}
	if d := s.authorize(r.Context(), in.App, "remove", in.PIN); d != nil {
		sendDenial(w, d)
		return
	}
	job, _ := s.enqueue(&Job{App: in.App, Action: "remove"})
	writeJSON(w, http.StatusAccepted, map[string]any{"job": job})
}

// ask is POST /v1/requests { app }: the student's "Ask guardian".
func (s *Server) ask(w http.ResponseWriter, r *http.Request) {
	var in struct {
		App string `json:"app"`
	}
	if err := decode(r, &in); err != nil || !ValidAppID(in.App) {
		errJSON(w, http.StatusBadRequest, "bad_request")
		return
	}
	a := s.catalog.App(in.App)
	if a == nil {
		errJSON(w, http.StatusForbidden, "not_allowlisted")
		return
	}
	s.mu.Lock()
	installed := s.isInstalledLocked(in.App)
	s.mu.Unlock()
	if installed {
		errJSON(w, http.StatusConflict, "already_installed")
		return
	}
	req, d := s.newRequest(r.Context(), a)
	if d != nil {
		sendDenial(w, d)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"request": req})
}

// answer is POST /v1/requests/{id}/cancel {}: the student takes a request back. Approving and denying belong
// to the requests service and the adults it asks; the guardian at this computer uses the PIN on the app instead.
func (s *Server) answer(w http.ResponseWriter, r *http.Request, rest string) {
	id, verb, _ := strings.Cut(rest, "/")
	if verb != "cancel" {
		http.NotFound(w, r)
		return
	}
	req, d := s.cancelRequest(r.Context(), id)
	if d != nil {
		sendDenial(w, d)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"request": req})
}

func (s *Server) isInstalledLocked(app string) bool {
	if s.installed == nil {
		return false
	}
	for _, a := range s.installed.Apps {
		if a.ID == app {
			return true
		}
	}
	return false
}

// hubList is GET /v1/sources/hub?url=: the catalog apps a school hub offers.
func (s *Server) hubList(w http.ResponseWriter, r *http.Request) {
	raw := r.URL.Query().Get("url")
	if raw == "" {
		raw = s.hubDefault(r.Context(), true)
	}
	u, err := hubURL(raw)
	if err != nil {
		errJSON(w, http.StatusBadRequest, "bad_url")
		return
	}
	apps, err := s.hubApps(r.Context(), u)
	if err != nil {
		errJSON(w, http.StatusBadGateway, "hub_unreachable")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"source": Source{Kind: "hub", URL: u, Label: u, Apps: apps}})
}

// ErrLoopback is returned for a listen address that isn't loopback.
var ErrLoopback = errors.New("khoj-store listens on loopback only")

// CheckListen refuses non-loopback listen addresses.
func CheckListen(addr string) error {
	h, _, err := net.SplitHostPort(addr)
	if err != nil {
		return err
	}
	if ip := net.ParseIP(h); h != "localhost" && (ip == nil || !ip.IsLoopback()) {
		return ErrLoopback
	}
	return nil
}
