package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"path"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"
)

// Config is the server's setup.
type Config struct {
	Root     string // the app's pages
	Content  string // the reading content (content/), served at /content/
	Shared   string // the OS design system, served at /shared/
	Reader   string // the reading layer (apps/reader-mode), served at /reader-mode/
	Web      string // khoj-web, for the system bar's state and the on-device NCERT books
	TTS      string // khoj-tts, proxied at /api/tts/
	Engine   Engine // nil: no speech recognition (the coach still reads to the child)
	Store    *Store
	Profile  func(*http.Request) string // which family profile a request comes from
	Langs    []string
	Disabled string // why recognition is off, for the status answer
}

// Server is the khoj-reading HTTP handler.
type Server struct {
	cfg      Config
	www      *os.Root
	content  *os.Root
	shared   *os.Root
	reader   *os.Root
	client   *http.Client
	sessions *Sessions
}

// The pages record from the microphone (only here: Permissions-Policy) and may be framed by the khoj-web shell.
const csp = "default-src 'self'; script-src 'self' 'wasm-unsafe-eval'; style-src 'self' 'unsafe-inline'; " +
	"img-src 'self' data: blob:; font-src 'self'; connect-src 'self'; media-src 'self' blob:; worker-src 'self' blob:; " +
	"object-src 'none'; base-uri 'none'; form-action 'none'; frame-ancestors 'self' http://127.0.0.1:8730 http://localhost:8730"

// New opens the folders and returns a handler.
func New(cfg Config) (*Server, error) {
	www, err := os.OpenRoot(cfg.Root)
	if err != nil {
		return nil, fmt.Errorf("app files: %w", err)
	}
	s := &Server{cfg: cfg, www: www, client: &http.Client{Timeout: 20 * time.Second}}
	open := func(dir string) *os.Root {
		if dir == "" {
			return nil
		}
		r, err := os.OpenRoot(dir)
		if err != nil {
			log.Printf("%s: %v (not served)", dir, err)
			return nil
		}
		return r
	}
	s.content, s.shared, s.reader = open(cfg.Content), open(cfg.Shared), open(cfg.Reader)
	if cfg.Profile == nil {
		s.cfg.Profile = ProfileOf
	}
	s.sessions = NewSessions(cfg.Engine)
	return s, nil
}

// Close ends the readings in progress.
func (s *Server) Close() { s.sessions.Close() }

func securityHeaders(h http.Header) {
	h.Set("Content-Security-Policy", csp)
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Referrer-Policy", "no-referrer")
	h.Set("Cross-Origin-Opener-Policy", "same-origin")
	h.Set("Cross-Origin-Embedder-Policy", "require-corp")
	h.Set("Cross-Origin-Resource-Policy", "same-site")
	h.Set("Permissions-Policy", `microphone=(self "http://127.0.0.1:8730" "http://localhost:8730"), camera=(), geolocation=(), payment=(), usb=(), serial=()`)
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

// writeAllowed: our own pages, the khoj-web shell (which may frame or proxy us), and local tools without Origin.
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

var (
	sessionPath = regexp.MustCompile(`^/api/v1/sessions/([0-9a-f]{24})(/audio|/end)?$`)
	classIndex  = regexp.MustCompile(`^/books/data/index/(manifest|class([1-9]|1[0-2]))\.json$`)
)

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	securityHeaders(w.Header())
	if !localHost(r.Host) {
		http.Error(w, "Misdirected request", http.StatusMisdirectedRequest)
		return
	}
	get := r.Method == http.MethodGet || r.Method == http.MethodHead
	if !get && !writeAllowed(r) {
		fail(w, http.StatusForbidden, "cross_origin")
		return
	}
	p := r.URL.Path
	switch {
	case p == "/healthz":
		w.Header().Set("Content-Type", "text/plain")
		_, _ = io.WriteString(w, "ok\n")
	case p == "/api/v1/status" && get:
		s.status(w)
	case p == "/api/v1/sessions" && r.Method == http.MethodPost:
		s.start(w, r)
	case sessionPath.MatchString(p):
		m := sessionPath.FindStringSubmatch(p)
		s.session(w, r, m[1], m[2])
	case p == "/api/v1/progress":
		s.progress(w, r)
	case p == "/v1/usage" && get:
		s.usage(w, r)
	case p == "/api/tts/v1/status" && get, p == "/api/tts/v1/speak" && r.Method == http.MethodPost:
		s.proxyTTS(w, r, strings.TrimPrefix(p, "/api/tts"))
	case p == "/api/system/notifications" && get:
		s.notices(w, r)
	case p == "/api/policyd/v1/state" && get, p == "/api/system/status" && get, classIndex.MatchString(p) && get:
		s.proxyGet(w, r, p)
	case strings.HasPrefix(p, "/api/") || strings.HasPrefix(p, "/v1/") || strings.HasPrefix(p, "/books/"):
		fail(w, http.StatusNotFound, "not_found")
	case !get:
		w.Header().Set("Allow", "GET, HEAD")
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	case strings.HasPrefix(p, "/shared/"):
		s.serveStatic(w, r, s.shared, strings.TrimPrefix(p, "/shared"), true)
	case strings.HasPrefix(p, "/reader-mode/"):
		s.serveStatic(w, r, s.reader, strings.TrimPrefix(p, "/reader-mode"), true)
	case strings.HasPrefix(p, "/content/"):
		if !strings.HasSuffix(p, ".json") {
			http.NotFound(w, r)
			return
		}
		s.serveStatic(w, r, s.content, strings.TrimPrefix(p, "/content"), false)
	default:
		s.serveStatic(w, r, s.www, p, false)
	}
}

// ---------- Readings ----------

type langStatus struct {
	Code    string `json:"code"`
	Listen  bool   `json:"listen"`
	Model   string `json:"model,omitempty"`
	Licence string `json:"licence,omitempty"`
	Quality string `json:"quality,omitempty"`
}

func (s *Server) status(w http.ResponseWriter) {
	var models []ModelInfo
	engine := ""
	if s.cfg.Engine != nil {
		models, engine = s.cfg.Engine.Langs(), s.cfg.Engine.Name()
	}
	by := map[string]ModelInfo{}
	for _, m := range models {
		by[m.Lang] = m
	}
	var langs []langStatus
	for _, l := range s.cfg.Langs {
		ls := langStatus{Code: l}
		if m, ok := by[l]; ok {
			ls.Listen, ls.Model, ls.Licence, ls.Quality = true, m.Name, m.Licence, m.Quality
		}
		langs = append(langs, ls)
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"version": 1, "engine": engine, "languages": langs, "levels": Levels,
		"sample_rate": SampleRate, "chunk_max": MaxChunkBytes, "disabled": s.cfg.Disabled,
	})
}

func jsonBody(r *http.Request, v any) bool {
	ct := r.Header.Get("Content-Type")
	if i := strings.IndexByte(ct, ';'); i >= 0 {
		ct = ct[:i]
	}
	if strings.TrimSpace(ct) != "application/json" {
		return false
	}
	dec := json.NewDecoder(io.LimitReader(r.Body, 64<<10))
	dec.DisallowUnknownFields()
	return dec.Decode(v) == nil
}

func (s *Server) start(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Lang  string `json:"lang"`
		Level string `json:"level"`
		Text  string `json:"text"`
	}
	if !jsonBody(r, &req) {
		fail(w, http.StatusBadRequest, "bad_request")
		return
	}
	if !levelOK(req.Level) || req.Text == "" || !utf8.ValidString(req.Text) {
		fail(w, http.StatusBadRequest, "bad_request")
		return
	}
	if utf8.RuneCountInString(req.Text) > MaxTextRunes {
		fail(w, http.StatusRequestEntityTooLarge, "too_long")
		return
	}
	sess, err := s.sessions.Start(req.Lang, req.Level, s.cfg.Profile(r), req.Text)
	switch {
	case errors.Is(err, errNoModel):
		fail(w, http.StatusConflict, "no_model")
		return
	case errors.Is(err, errTooMany):
		w.Header().Set("Retry-After", "5")
		fail(w, http.StatusTooManyRequests, "busy")
		return
	case errors.Is(err, errTooLong):
		fail(w, http.StatusRequestEntityTooLarge, "too_long")
		return
	case err != nil:
		log.Printf("start: %v", err)
		fail(w, http.StatusInternalServerError, "failed")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"id": sess.ID, "tokens": sess.Tokens, "sample_rate": SampleRate})
}

func (s *Server) session(w http.ResponseWriter, r *http.Request, id, action string) {
	profile := s.cfg.Profile(r)
	sess, ok := s.sessions.Get(id, profile)
	if !ok {
		fail(w, http.StatusNotFound, "not_found")
		return
	}
	switch {
	case action == "" && r.Method == http.MethodDelete:
		s.sessions.Drop(id)
		w.WriteHeader(http.StatusNoContent)
	case action == "/audio" && r.Method == http.MethodPost:
		if ct := r.Header.Get("Content-Type"); ct != "application/octet-stream" {
			fail(w, http.StatusUnsupportedMediaType, "unsupported_media_type")
			return
		}
		pcm, err := io.ReadAll(io.LimitReader(r.Body, MaxChunkBytes+1))
		if err != nil || len(pcm) > MaxChunkBytes || len(pcm)%2 != 0 {
			fail(w, http.StatusBadRequest, "bad_audio")
			return
		}
		live, err := sess.Feed(pcm) // the audio goes to the recogniser only; it is never kept
		switch {
		case errors.Is(err, errTooLong):
			fail(w, http.StatusRequestEntityTooLarge, "too_long")
		case err != nil:
			fail(w, http.StatusGone, "ended")
		default:
			writeJSON(w, http.StatusOK, live)
		}
	case action == "/end" && r.Method == http.MethodPost:
		var req struct {
			Save bool `json:"save"`
		}
		if !jsonBody(r, &req) {
			fail(w, http.StatusBadRequest, "bad_request")
			return
		}
		fin := sess.End()
		s.sessions.Drop(id)
		saved := false
		if req.Save && fin.Summary.Read > 0 && s.cfg.Store != nil {
			sum := fin.Summary
			rec := Record{Lang: sess.Lang, Level: sess.Level, Words: sum.Words, Read: sum.Read, Correct: sum.Correct,
				Seconds: sum.Seconds, WCPM: sum.WCPM, Accuracy: sum.Accuracy}
			if err := s.cfg.Store.Add(profile, rec); err != nil {
				log.Printf("saving a record: %v", err)
			} else {
				saved = true
			}
		}
		writeJSON(w, http.StatusOK, map[string]any{"current": fin.Current, "marks": fin.Marks, "summary": fin.Summary, "saved": saved})
	default:
		fail(w, http.StatusMethodNotAllowed, "invalid")
	}
}

// ---------- Progress ----------

func (s *Server) progress(w http.ResponseWriter, r *http.Request) {
	if s.cfg.Store == nil {
		fail(w, http.StatusServiceUnavailable, "unavailable")
		return
	}
	profile := s.cfg.Profile(r)
	switch r.Method {
	case http.MethodGet, http.MethodHead:
		recs, err := s.cfg.Store.Load(profile)
		if err != nil {
			fail(w, http.StatusInternalServerError, "failed")
			return
		}
		since := time.Now().AddDate(0, 0, -90).Format("2006-01-02")
		last := recs
		if len(last) > 60 {
			last = last[len(last)-60:]
		}
		writeJSON(w, http.StatusOK, map[string]any{"profile": profile, "records": last, "days": Days(recs, since), "total": len(recs)})
	case http.MethodDelete:
		if err := s.cfg.Store.Erase(profile); err != nil {
			fail(w, http.StatusInternalServerError, "failed")
			return
		}
		w.WriteHeader(http.StatusNoContent)
	default:
		fail(w, http.StatusMethodNotAllowed, "invalid")
	}
}

// usage is the daily aggregate for khoj-policyd's usage report: per profile, per day, numbers only.
func (s *Server) usage(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get("Origin") != "" {
		fail(w, http.StatusForbidden, "cross_origin") // for local services, not pages
		return
	}
	since := r.URL.Query().Get("since")
	if _, err := time.Parse("2006-01-02", since); err != nil {
		fail(w, http.StatusBadRequest, "bad_request")
		return
	}
	type prof struct {
		ID   string `json:"id"`
		Days []Day  `json:"days"`
	}
	out := []prof{}
	if s.cfg.Store != nil {
		for _, p := range s.cfg.Store.Profiles() {
			recs, err := s.cfg.Store.Load(p)
			if err != nil {
				continue
			}
			if d := Days(recs, since); len(d) > 0 {
				out = append(out, prof{ID: p, Days: d})
			}
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"schema": 1, "app": "khoj-reading", "profiles": out})
}

// ---------- Proxies (read-only, no request headers forwarded) ----------

// notices passes khoj-web's lab notices through for the shared runtime's toasts (docs/contracts.md). When khoj-web
// does not answer, the list is empty: the notices are best effort, and the page stays quiet.
func (s *Server) notices(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()
	body := []byte(`{"notifications":[]}`)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimSuffix(s.cfg.Web, "/")+"/api/system/notifications", nil)
	if err == nil {
		if res, err := s.client.Do(req); err == nil {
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

func (s *Server) proxyGet(w http.ResponseWriter, r *http.Request, p string) {
	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimSuffix(s.cfg.Web, "/")+p, nil)
	if err != nil {
		fail(w, http.StatusBadGateway, "unavailable")
		return
	}
	res, err := s.client.Do(req)
	if err != nil {
		fail(w, http.StatusBadGateway, "unavailable")
		return
	}
	defer res.Body.Close()
	body, err := io.ReadAll(io.LimitReader(res.Body, 64<<20))
	if err != nil || !json.Valid(body) {
		fail(w, http.StatusBadGateway, "unavailable")
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(res.StatusCode)
	_, _ = w.Write(body)
}

// proxyTTS passes read-aloud requests to khoj-tts on this computer, without the page's Origin (khoj-tts only takes
// the shell's origin from browsers). Text is never logged.
func (s *Server) proxyTTS(w http.ResponseWriter, r *http.Request, p string) {
	if s.cfg.TTS == "" {
		fail(w, http.StatusServiceUnavailable, "no_voice")
		return
	}
	var body io.Reader
	if r.Method == http.MethodPost {
		if !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
			fail(w, http.StatusUnsupportedMediaType, "unsupported_media_type")
			return
		}
		b, err := io.ReadAll(io.LimitReader(r.Body, 64<<10+1))
		if err != nil || len(b) > 64<<10 {
			fail(w, http.StatusRequestEntityTooLarge, "text_too_long")
			return
		}
		body = bytes.NewReader(b)
	}
	ctx, cancel := context.WithTimeout(r.Context(), 60*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, r.Method, strings.TrimSuffix(s.cfg.TTS, "/")+p, body)
	if err != nil {
		fail(w, http.StatusBadGateway, "unavailable")
		return
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	res, err := s.client.Do(req)
	if err != nil {
		fail(w, http.StatusServiceUnavailable, "no_voice")
		return
	}
	defer res.Body.Close()
	for _, h := range []string{"Content-Type", "X-Khoj-Voice", "X-Khoj-Audio-Seconds", "Retry-After"} {
		if v := res.Header.Get(h); v != "" {
			w.Header().Set(h, v)
		}
	}
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(res.StatusCode)
	_, _ = io.Copy(w, io.LimitReader(res.Body, 64<<20))
}

// ---------- Static files ----------

func (s *Server) serveStatic(w http.ResponseWriter, r *http.Request, root *os.Root, p string, cache bool) {
	if root == nil {
		http.NotFound(w, r)
		return
	}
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
	case ".wasm":
		return "application/wasm"
	case ".woff2":
		return "font/woff2"
	case ".wav":
		return "audio/wav"
	}
	return ""
}
