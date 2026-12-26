package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// Config is the service's settings.
type Config struct {
	Addr, Root, Shared             string
	Policyd, Web, Profiles         string
	StatusFile, BootLog, HWSummary string
	StateDir, MachineID            string
	OSRelease                      string // /usr/lib/os-release, for IMAGE_VERSION
	FeedbackURL                    string // the feedback receiver, https://... ("" : sending is off, saving to USB works)
	HealthURL                      string // where health counts go (default: FeedbackURL)
}

// Server is the HTTP handler and the state behind it.
type Server struct {
	cfg    Config
	www    *os.Root
	shared *os.Root
	local  *http.Client // policyd, khoj-web, khoj-profiles
	out    *http.Client // the feedback receiver

	mu       sync.Mutex
	prepared map[string]*prepared // reports shown to the person, waiting for Send or Save
	state    *stateFile
	now      func() time.Time
	sending  atomic.Bool // health counts are being sent
}

// Pages may be framed only by the khoj-web shell. Screenshots are drawn into a canvas from blob: and data: URLs.
const csp = "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data: blob:; " +
	"font-src 'self'; connect-src 'self'; media-src 'none'; object-src 'none'; worker-src 'self'; base-uri 'none'; " +
	"form-action 'none'; frame-ancestors 'self' http://127.0.0.1:8730 http://localhost:8730"

// New checks the settings and opens the folders.
func New(cfg Config) (*Server, error) {
	for _, u := range []*string{&cfg.FeedbackURL, &cfg.HealthURL} {
		if *u != "" && !receiverURLOK(*u) {
			log.Printf("ignoring receiver address %q: it must be https:// (or http:// on this computer)", *u)
			*u = ""
		}
	}
	if cfg.HealthURL == "" {
		cfg.HealthURL = cfg.FeedbackURL
	}
	www, err := os.OpenRoot(cfg.Root)
	if err != nil {
		return nil, fmt.Errorf("app files: %w", err)
	}
	s := &Server{cfg: cfg, www: www, prepared: map[string]*prepared{}, now: time.Now,
		local: &http.Client{Timeout: 12 * time.Second},
		out:   &http.Client{Timeout: 90 * time.Second}}
	if cfg.Shared != "" {
		if r, err := os.OpenRoot(cfg.Shared); err == nil {
			s.shared = r
		}
	}
	if s.state, err = openState(cfg.StateDir); err != nil {
		return nil, err
	}
	return s, nil
}

func receiverURLOK(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" || u.User != nil || u.RawQuery != "" {
		return false
	}
	if u.Scheme == "https" {
		return true
	}
	h := u.Hostname()
	return u.Scheme == "http" && (h == "127.0.0.1" || h == "localhost" || h == "::1")
}

func securityHeaders(h http.Header) {
	h.Set("Content-Security-Policy", csp)
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Referrer-Policy", "no-referrer")
	h.Set("Cross-Origin-Opener-Policy", "same-origin")
	h.Set("Cross-Origin-Embedder-Policy", "require-corp")
	h.Set("Cross-Origin-Resource-Policy", "same-site")
	h.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=(), payment=(), usb=(), serial=(), display-capture=(self)")
}

// localHost reports whether a Host header names this machine (blocks DNS rebinding).
func localHost(host string) bool {
	h, _, err := net.SplitHostPort(host)
	if err != nil {
		h = host
	}
	h = strings.TrimSuffix(strings.Trim(h, "[]"), ".")
	return h == "127.0.0.1" || h == "localhost" || h == "::1"
}

// writeAllowed: writes come from our own pages or the khoj-web shell. Local tools without Origin are allowed.
func writeAllowed(r *http.Request) bool {
	if o := r.Header.Get("Origin"); o != "" {
		u, err := url.Parse(o)
		if err != nil || u.Scheme != "http" || u.Path != "" {
			return false
		}
		return u.Host == r.Host || u.Host == "127.0.0.1:8730" || u.Host == "localhost:8730"
	}
	if sfs := r.Header.Get("Sec-Fetch-Site"); sfs != "" {
		return sfs == "same-origin" || sfs == "none"
	}
	return true
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func fail(w http.ResponseWriter, status int, code string) {
	writeJSON(w, status, map[string]string{"error": code})
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	securityHeaders(w.Header())
	if !localHost(r.Host) {
		http.Error(w, "Misdirected request", http.StatusMisdirectedRequest)
		return
	}
	get := r.Method == http.MethodGet || r.Method == http.MethodHead
	if !get {
		if !writeAllowed(r) {
			fail(w, http.StatusForbidden, "forbidden_origin")
			return
		}
		ct := r.Header.Get("Content-Type")
		if !strings.HasPrefix(ct, "application/json") {
			fail(w, http.StatusUnsupportedMediaType, "unsupported_media_type")
			return
		}
	}
	p := r.URL.Path
	switch {
	case p == "/healthz":
		w.Header().Set("Content-Type", "text/plain")
		_, _ = io.WriteString(w, "ok\n")
	case p == "/":
		http.Redirect(w, r, "/feedback/", http.StatusFound)
	case strings.HasPrefix(p, "/api/feedback/v1/"):
		s.serveFeedback(w, r, strings.TrimPrefix(p, "/api/feedback/v1/"))
	case strings.HasPrefix(p, "/api/updates/v1/"):
		s.serveUpdates(w, r, strings.TrimPrefix(p, "/api/updates/v1/"))
	case strings.HasPrefix(p, "/api/health/v1"):
		s.serveHealth(w, r, strings.TrimPrefix(strings.TrimPrefix(p, "/api/health/v1"), "/"))
	case p == "/api/policyd/v1/state":
		if !get {
			fail(w, http.StatusMethodNotAllowed, "invalid")
			return
		}
		s.proxyGet(w, r, s.cfg.Policyd+"/v1/state")
	case p == "/api/system/notifications":
		if !get {
			fail(w, http.StatusMethodNotAllowed, "invalid")
			return
		}
		s.notices(w, r)
	case p == "/api/system/status" || p == "/api/system/wifi":
		if !get {
			fail(w, http.StatusMethodNotAllowed, "invalid")
			return
		}
		s.proxyGet(w, r, s.cfg.Web+p)
	case strings.HasPrefix(p, "/api/"):
		fail(w, http.StatusNotFound, "not_found")
	case !get:
		w.Header().Set("Allow", "GET, HEAD")
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	case strings.HasPrefix(p, "/shared/") && s.shared != nil:
		s.serveStatic(w, r, s.shared, strings.TrimPrefix(p, "/shared"), true)
	default:
		s.serveStatic(w, r, s.www, p, false)
	}
}

// serveStatic serves one file from a root. Folders are served only through their index.html.
func (s *Server) serveStatic(w http.ResponseWriter, r *http.Request, root *os.Root, p string, cache bool) {
	name := strings.TrimPrefix(path.Clean("/"+p), "/")
	if name == "" || strings.HasSuffix(p, "/") {
		name = path.Join(name, "index.html")
	}
	for _, part := range strings.Split(name, "/") {
		if strings.HasPrefix(part, ".") {
			http.NotFound(w, r)
			return
		}
	}
	f, err := root.Open(name)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer f.Close()
	fi, err := f.Stat()
	if err != nil || fi.IsDir() {
		if err == nil && !strings.HasSuffix(p, "/") {
			http.Redirect(w, r, path.Clean("/"+r.URL.Path)+"/", http.StatusMovedPermanently)
			return
		}
		http.NotFound(w, r)
		return
	}
	if cache {
		w.Header().Set("Cache-Control", "public, max-age=3600")
	} else {
		w.Header().Set("Cache-Control", "no-cache")
	}
	if ct := contentType(name); ct != "" {
		w.Header().Set("Content-Type", ct)
	}
	http.ServeContent(w, r, name, fi.ModTime(), f)
}

func contentType(name string) string {
	switch strings.ToLower(path.Ext(name)) {
	case ".html":
		return "text/html; charset=utf-8"
	case ".js", ".mjs":
		return "text/javascript; charset=utf-8"
	case ".css":
		return "text/css; charset=utf-8"
	case ".svg":
		return "image/svg+xml"
	case ".json":
		return "application/json"
	case ".png":
		return "image/png"
	case ".woff2":
		return "font/woff2"
	}
	return ""
}

// proxyGet copies one read-only answer for the system bar. No request headers are forwarded.
// notices passes khoj-web's lab notices through for the shared runtime's toasts (docs/contracts.md). When khoj-web
// does not answer, the list is empty: the notices are best effort, and the page stays quiet.
func (s *Server) notices(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()
	body := []byte(`{"notifications":[]}`)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimSuffix(s.cfg.Web, "/")+"/api/system/notifications", nil)
	if err == nil {
		if res, err := s.local.Do(req); err == nil {
			b, err := io.ReadAll(io.LimitReader(res.Body, 1<<20))
			res.Body.Close()
			if err == nil && res.StatusCode == http.StatusOK && json.Valid(b) {
				body = b
			}
		}
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(body)
}

func (s *Server) proxyGet(w http.ResponseWriter, r *http.Request, target string) {
	body, status, err := s.localGet(r.Context(), target)
	if err != nil || !json.Valid(body) {
		fail(w, http.StatusBadGateway, "unavailable")
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_, _ = w.Write(body)
}

func (s *Server) localGet(ctx context.Context, target string) ([]byte, int, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return nil, 0, err
	}
	res, err := s.local.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer res.Body.Close()
	b, err := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	return b, res.StatusCode, err
}

// localPost sends JSON to a local service and returns the status and body.
func (s *Server) localPost(ctx context.Context, method, target string, v any) (int, []byte, error) {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	b, _ := json.Marshal(v)
	req, err := http.NewRequestWithContext(ctx, method, target, strings.NewReader(string(b)))
	if err != nil {
		return 0, nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	res, err := s.local.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer res.Body.Close()
	body, err := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	return res.StatusCode, body, err
}

// run runs a system command with a timeout and returns its standard output (at most 8 MiB).
func run(ctx context.Context, timeout time.Duration, name string, args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Env = append(os.Environ(), "LC_ALL=C.UTF-8", "SYSTEMD_COLORS=0", "SYSTEMD_PAGER=")
	out, err := cmd.Output()
	if len(out) > 8<<20 {
		out = out[:8<<20]
	}
	return out, err
}

// decodeBody reads a JSON request body into v, refusing unknown fields.
func decodeBody(r *http.Request, max int64, v any) error {
	dec := json.NewDecoder(io.LimitReader(r.Body, max))
	dec.DisallowUnknownFields()
	return dec.Decode(v)
}

// passThrough copies a local service's JSON error (pin_wrong with attempts_left, rate_limited with retry_after,
// ...) to our caller unchanged.
func passThrough(w http.ResponseWriter, status int, body []byte) {
	if !json.Valid(body) {
		fail(w, http.StatusBadGateway, "unavailable")
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_, _ = w.Write(body)
}
