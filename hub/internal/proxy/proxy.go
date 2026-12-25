// Package proxy is the LAN side of Khoj OS hub mode: the only thing phones on the classroom Wi-Fi can talk to.
//
// It serves an allowlist of read-only pages (the phone home, books, Wikipedia, coding and the tutor) and nothing
// else. It never forwards to khoj-policyd, khoj-web's system API, the setup or guardian screens, or the teacher view:
// those addresses are not in its routing table at all, and their paths get 403. Every client gets a rate limit.
// Requests for any other host name (phones checking for internet, or typing another address) are answered as a
// captive portal that leads to the hub's home page.
package proxy

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"mime"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// Config says where everything is. Upstreams must be loopback addresses.
type Config struct {
	Hostname  string   // the name phones use, e.g. "khoj.lan"
	Extra     []string // other names and addresses that count as the hub (its IP address)
	PhoneDir  string   // hub/www/phone
	SharedDir string   // the design system (web/www/shared)
	BooksUI   string   // web/www/books (books.js, search.js, books.css)
	BooksData string   // /usr/share/khoj-os/books
	Tutor     string   // http://127.0.0.1:8733
	Wiki      string   // http://127.0.0.1:8737 (the hub's own kiwix-serve, rooted at /wiki)
	Coding    string   // http://127.0.0.1:8735
	HubTime   string   // http://127.0.0.1:8736 (khoj-hub-ctl, which signs the hub time at /time/v1); "" for none
	Classroom string   // http://127.0.0.1:8744 (khoj-classroom-teacher's phone pages and API, under /classroom/); "" for none

	// Limits (zero means the default).
	PageRate, PageBurst float64 // requests per second per client
	AskEvery            time.Duration
	AskBurst            float64
	AskInFlight         int // questions at once, all phones together
}

// CSP for the hub's own pages: the same rules as khoj-web (no inline scripts, nothing remote).
const csp = "default-src 'self'; script-src 'self' 'wasm-unsafe-eval'; style-src 'self' 'unsafe-inline'; " +
	"img-src 'self' data: blob:; font-src 'self'; connect-src 'self'; worker-src 'self' blob:; object-src 'none'; " +
	"base-uri 'none'; form-action 'self'; frame-ancestors 'none'"

// Paths that belong to the computer itself. Phones get 403 for these, whatever comes after them.
var denied = []string{"/api", "/setup", "/guardian", "/blocked", "/teacher", "/hub", "/v1", "/admin", "/ask/api",
	"/books/data/models", "/system", "/policyd", "/.well-known"}

// Phone pages: path -> file in PhoneDir.
var pages = map[string]string{
	"/":           "index.html",
	"/books/":     "books.html",
	"/books/page": "books.html",
	"/ask/":       "ask.html",
}

// Files of the books UI that phones may load (the rest of web/www is not served).
// getbooks.js and impact.js are imported by books.js; they call /api/books/* and /api/fleet/*, which phones never
// reach (403), so a phone gets nothing from them: no book downloads, and its reading is never counted.
var booksUIFiles = map[string]bool{"books.js": true, "search.js": true, "books.css": true, "getbooks.js": true,
	"impact.js": true}

// booksUIAllowed: those files, and the books UI's string catalogs (i18n/<code>.json), which books.js loads.
func booksUIAllowed(rel string) bool {
	if booksUIFiles[rel] {
		return true
	}
	code, ok := strings.CutSuffix(strings.TrimPrefix(rel, "i18n/"), ".json")
	return ok && strings.HasPrefix(rel, "i18n/") && len(code) == 2 && code[0] >= 'a' && code[0] <= 'z' && code[1] >= 'a' && code[1] <= 'z'
}

// emptyHook answers /classroom/hook.js when the classroom server isn't there: every shared screen imports it,
// and khoj-web answers the same way on the computer.
func emptyHook(w http.ResponseWriter) { emptyModule(w, "the classroom server is not running") }

// emptyModule answers an optional module the shared runtime imports on every screen when it is not installed.
func emptyModule(w http.ResponseWriter, why string) {
	h := w.Header()
	h.Set("Content-Type", "text/javascript; charset=utf-8")
	h.Set("Cache-Control", "no-cache")
	h.Set("Content-Security-Policy", csp)
	_, _ = io.WriteString(w, "// "+why+"\nexport {};\n")
}

// readerDir is the reading layer's folder: reader-mode/ beside the design system's shared/ ("" without one).
func readerDir(shared string) string {
	if shared == "" {
		return ""
	}
	return filepath.Join(filepath.Dir(filepath.Clean(shared)), "reader-mode")
}

// exists reports whether dir/rel is a regular file.
func exists(dir, rel string) bool {
	if dir == "" {
		return false
	}
	st, err := os.Stat(filepath.Join(dir, filepath.FromSlash(rel)))
	return err == nil && st.Mode().IsRegular()
}

// Book data phones may load. The search model and transformers.js stay on the computer: phones search by words,
// which needs no 30 MB download per phone.
func booksDataAllowed(rel string) bool {
	switch {
	case rel == "index/manifest.json":
		return true
	case strings.HasPrefix(rel, "index/class"):
		return strings.HasSuffix(rel, ".json") || strings.HasSuffix(rel, ".emb")
	case strings.HasPrefix(rel, "pdf/"):
		return strings.HasSuffix(rel, ".pdf")
	case strings.HasPrefix(rel, "vendor/pdfjs/"):
		return true
	}
	return false
}

var staticTypes = map[string]bool{".html": true, ".css": true, ".js": true, ".mjs": true, ".svg": true, ".json": true,
	".woff2": true, ".woff": true, ".ttf": true, ".png": true, ".webp": true, ".pdf": true, ".emb": true,
	".bcmap": true, ".pfb": true, ".wasm": true, ".txt": true}

// Server is the hub proxy.
type Server struct {
	cfg       Config
	hosts     map[string]bool
	pages     *limiter
	asks      *limiter
	askSem    chan struct{}
	askBusy   sync.Map // client -> struct{}: one question at a time per phone
	portal    sync.Map // client -> time.Time: phones that have opened the home page
	wiki      *httputil.ReverseProxy
	coding    *httputil.ReverseProxy
	tutor     *httputil.ReverseProxy
	classroom *httputil.ReverseProxy // nil without a classroom teacher server
	hubTime   *httputil.ReverseProxy // nil without hub time
	idx       *bookIndex
	stats     struct{ requests, limited, captive, asked atomic.Int64 }
	startedAt time.Time
}

// New checks the configuration and builds the server.
func New(cfg Config) (*Server, error) {
	if cfg.Hostname == "" {
		cfg.Hostname = "khoj.lan"
	}
	def := func(v *float64, d float64) {
		if *v <= 0 {
			*v = d
		}
	}
	def(&cfg.PageRate, 40)
	def(&cfg.PageBurst, 200)
	def(&cfg.AskBurst, 3)
	if cfg.AskEvery <= 0 {
		cfg.AskEvery = 20 * time.Second
	}
	if cfg.AskInFlight <= 0 {
		cfg.AskInFlight = 8
	}
	s := &Server{cfg: cfg, hosts: map[string]bool{}, startedAt: time.Now(),
		pages:  newLimiter(cfg.PageRate, cfg.PageBurst),
		asks:   newLimiter(1/cfg.AskEvery.Seconds(), cfg.AskBurst),
		askSem: make(chan struct{}, cfg.AskInFlight),
		idx:    &bookIndex{dir: filepath.Join(cfg.BooksData, "index"), classes: map[int]*classIndex{}}}
	for _, h := range append([]string{cfg.Hostname}, cfg.Extra...) {
		if h = strings.ToLower(strings.TrimSpace(h)); h != "" {
			s.hosts[h] = true
		}
	}
	var err error
	if s.wiki, err = upstream(cfg.Wiki, ""); err != nil {
		return nil, err
	}
	if s.coding, err = upstream(cfg.Coding, "/coding"); err != nil {
		return nil, err
	}
	if s.tutor, err = upstream(cfg.Tutor, "/tutor"); err != nil {
		return nil, err
	}
	s.tutor.FlushInterval = -1 // answers stream as NDJSON
	if cfg.HubTime != "" {
		if s.hubTime, err = upstream(cfg.HubTime, ""); err != nil {
			return nil, err
		}
	}
	if cfg.Classroom != "" {
		if s.classroom, err = upstream(cfg.Classroom, ""); err != nil {
			return nil, err
		}
		// The classroom server counts wrong quiz codes per phone: tell it which phone (docs/contracts.md, Classroom tools).
		rw := s.classroom.Rewrite
		s.classroom.Rewrite = func(pr *httputil.ProxyRequest) {
			rw(pr)
			pr.Out.Header.Set("X-Khoj-Hub-Client", clientOf(pr.In))
		}
		s.classroom.FlushInterval = -1 // server-sent events
		down := s.classroom.ErrorHandler
		s.classroom.ErrorHandler = func(w http.ResponseWriter, r *http.Request, err error) {
			if r.URL.Path == "/classroom/hook.js" && !errors.Is(err, context.Canceled) {
				emptyHook(w)
				return
			}
			down(w, r, err)
		}
	}
	return s, nil
}

// upstream makes a reverse proxy to a loopback service. strip is the path prefix phones use for it.
func upstream(raw, strip string) (*httputil.ReverseProxy, error) {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "http" || u.Host == "" {
		return nil, fmt.Errorf("bad upstream %q", raw)
	}
	if ip := net.ParseIP(u.Hostname()); (ip == nil || !ip.IsLoopback()) && u.Hostname() != "localhost" {
		return nil, fmt.Errorf("upstream %q is not a loopback address", raw)
	}
	rp := &httputil.ReverseProxy{
		Rewrite: func(pr *httputil.ProxyRequest) {
			pr.Out.URL.Scheme, pr.Out.URL.Host, pr.Out.Host = "http", u.Host, u.Host
			p := strings.TrimPrefix(pr.In.URL.Path, strip)
			if p == "" {
				p = "/"
			}
			pr.Out.URL.Path, pr.Out.URL.RawPath = p, ""
			if raw := pr.In.URL.RawPath; raw != "" {
				pr.Out.URL.RawPath = strings.TrimPrefix(raw, strip)
			}
			// Nothing about the phone reaches the service: no cookies, no origin, no forwarding headers.
			for _, h := range []string{"Cookie", "Authorization", "Origin", "Referer", "X-Forwarded-For",
				"X-Forwarded-Host", "X-Forwarded-Proto", "Forwarded", "X-Real-Ip"} {
				pr.Out.Header.Del(h)
			}
		},
		ModifyResponse: func(res *http.Response) error {
			res.Header.Del("Set-Cookie")
			if loc := res.Header.Get("Location"); strip != "" && strings.HasPrefix(loc, "/") && !strings.HasPrefix(loc, "//") {
				res.Header.Set("Location", strip+loc)
			}
			res.Header.Set("X-Content-Type-Options", "nosniff")
			res.Header.Set("Referrer-Policy", "no-referrer")
			return nil
		},
		ErrorHandler: func(w http.ResponseWriter, r *http.Request, err error) {
			if errors.Is(err, context.Canceled) {
				return
			}
			unavailable(w, r)
		},
	}
	return rp, nil
}

func clientOf(r *http.Request) string {
	h, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return h
}

func hostOf(r *http.Request) string {
	h := strings.ToLower(r.Host)
	if hh, _, err := net.SplitHostPort(h); err == nil {
		h = hh
	}
	return strings.TrimSuffix(strings.Trim(h, "[]"), ".")
}

func (s *Server) isHub(r *http.Request) bool {
	return s.hosts[hostOf(r)] || s.hosts[strings.ToLower(r.Host)]
}

// ServeHTTP routes one phone request.
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.stats.requests.Add(1)
	client := clientOf(r)
	h := w.Header()
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Referrer-Policy", "no-referrer")
	if ok, wait := s.pages.allow(client); !ok {
		s.stats.limited.Add(1)
		tooMany(w, r, wait)
		return
	}
	if !s.isHub(r) {
		s.stats.captive.Add(1)
		s.captive(w, r, client)
		return
	}
	p := r.URL.Path
	if !strings.HasPrefix(p, "/") || strings.Contains(p, "\\") || strings.Contains(p, "\x00") {
		http.NotFound(w, r)
		return
	}
	if cleaned := path.Clean(p); cleaned != p && cleaned+"/" != p {
		http.NotFound(w, r) // no "..", "//" or "/./" tricks
		return
	}
	lp := strings.ToLower(p)
	for _, d := range denied {
		if lp == d || strings.HasPrefix(lp, d+"/") || strings.HasPrefix(lp, d+".") || strings.HasPrefix(lp, d+"?") {
			forbidden(w, r)
			return
		}
	}

	if p == "/tutor/v1/ask" {
		if r.Method != http.MethodPost {
			methodNotAllowed(w, "POST")
			return
		}
		s.ask(w, r, client)
		return
	}
	if strings.HasPrefix(p, "/classroom/") && s.classroom != nil {
		// The classroom teacher server checks its own requests (one-time remote links, HMAC-signed remote calls,
		// quiz join codes), so POST is passed on. Pairing and the lab PCs' signed messages are not for phones.
		if strings.HasPrefix(lp, "/classroom/api/pair/") || strings.HasPrefix(lp, "/classroom/api/agent/") {
			forbidden(w, r)
			return
		}
		s.classroom.ServeHTTP(w, r)
		return
	}
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		methodNotAllowed(w, "GET, HEAD")
		return
	}

	switch {
	case p == "/time/v1" && s.hubTime != nil:
		// The hub's signed time for lab computers (docs/contracts.md, "Hub time"); only this one path of khoj-hub-ctl.
		s.hubTime.ServeHTTP(w, r)
	case pages[p] != "":
		if p == "/" && r.Method == http.MethodGet {
			s.portal.Store(client, time.Now())
		}
		s.file(w, r, s.cfg.PhoneDir, pages[p], "no-cache")
	case strings.HasPrefix(p, "/phone/"):
		s.file(w, r, s.cfg.PhoneDir, strings.TrimPrefix(p, "/phone/"), "no-cache")
	case strings.HasPrefix(p, "/shared/"):
		s.file(w, r, s.cfg.SharedDir, strings.TrimPrefix(p, "/shared/"), "no-cache")
	case strings.HasPrefix(p, "/books/data/"):
		rel := strings.TrimPrefix(p, "/books/data/")
		if !booksDataAllowed(rel) {
			http.NotFound(w, r)
			return
		}
		cache := "public, max-age=86400"
		if rel == "index/manifest.json" {
			cache = "no-cache"
		} else if strings.HasPrefix(rel, "vendor/") {
			cache = "public, max-age=31536000, immutable"
		}
		s.file(w, r, s.cfg.BooksData, rel, cache)
	case strings.HasPrefix(p, "/books/") && booksUIAllowed(strings.TrimPrefix(p, "/books/")):
		s.file(w, r, s.cfg.BooksUI, strings.TrimPrefix(p, "/books/"), "no-cache")
	case p == "/wiki" || p == "/coding" || p == "/ask" || p == "/books":
		http.Redirect(w, r, p+"/", http.StatusMovedPermanently)
	case strings.HasPrefix(p, "/wiki/"):
		s.wiki.ServeHTTP(w, r)
	case strings.HasPrefix(p, "/coding/"):
		s.coding.ServeHTTP(w, r)
	case p == "/classroom" && s.classroom != nil:
		http.Redirect(w, r, "/classroom/", http.StatusMovedPermanently)
	case p == "/classroom/hook.js":
		emptyHook(w)
	case strings.HasPrefix(p, "/reader-mode/"):
		// The reading layer (contrast and text size on every shared screen), installed beside the design system
		// as khoj-web serves it; without it, theme.js is an empty module so the phone pages load cleanly.
		dir, rel := readerDir(s.cfg.SharedDir), strings.TrimPrefix(p, "/reader-mode/")
		if rel == "theme.js" && !exists(dir, rel) {
			emptyModule(w, "the reading layer is not installed")
			return
		}
		s.file(w, r, dir, rel, "no-cache")
	case p == "/tutor/v1/status":
		s.tutor.ServeHTTP(w, r)
	case p == "/favicon.ico":
		w.WriteHeader(http.StatusNoContent)
	default:
		http.NotFound(w, r)
	}
}

// file serves one file from dir. rel has already been checked for "..".
func (s *Server) file(w http.ResponseWriter, r *http.Request, dir, rel, cache string) {
	if dir == "" || rel == "" || strings.HasPrefix(rel, ".") || strings.Contains(rel, "/.") || !staticTypes[path.Ext(rel)] {
		http.NotFound(w, r)
		return
	}
	full := filepath.Join(dir, filepath.FromSlash(rel))
	if !strings.HasPrefix(full, filepath.Clean(dir)+string(os.PathSeparator)) {
		http.NotFound(w, r)
		return
	}
	f, err := os.Open(full)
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
	ct := mime.TypeByExtension(path.Ext(rel))
	switch path.Ext(rel) {
	case ".js", ".mjs":
		ct = "text/javascript; charset=utf-8"
	case ".wasm":
		ct = "application/wasm"
	case ".emb", ".bcmap", ".pfb":
		ct = "application/octet-stream"
	}
	if ct != "" {
		h.Set("Content-Type", ct)
	}
	h.Set("Cache-Control", cache)
	h.Set("Content-Security-Policy", csp)
	// No COOP or COEP: browsers ignore them on plain http from a LAN address (not a secure context), and say so.
	h.Set("Cross-Origin-Resource-Policy", "same-origin")
	h.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=(), usb=(), serial=()")
	http.ServeContent(w, r, "", st.ModTime(), f)
}

/* ---------- Captive portal ---------- */

const portalTTL = 3 * time.Hour

// captive answers requests for host names other than the hub's. Phones check for internet with well-known URLs.
// Until a phone has opened the hub's home page, those checks are sent to it, so the phone shows "Sign in to
// network" with the Khoj home. Afterwards they get the answer that means "online", so the phone keeps using the
// classroom Wi-Fi (and its DNS) instead of switching to mobile data. Anything else goes to the home page.
func (s *Server) captive(w http.ResponseWriter, r *http.Request, client string) {
	home := "http://" + s.cfg.Hostname + "/"
	seen := false
	if v, ok := s.portal.Load(client); ok && time.Since(v.(time.Time)) < portalTTL {
		seen = true
	}
	h := w.Header()
	h.Set("Cache-Control", "no-store")
	p := strings.ToLower(r.URL.Path)
	if seen {
		switch p {
		case "/generate_204", "/gen_204":
			w.WriteHeader(http.StatusNoContent)
			return
		case "/hotspot-detect.html", "/library/test/success.html":
			h.Set("Content-Type", "text/html")
			_, _ = io.WriteString(w, "<HTML><HEAD><TITLE>Success</TITLE></HEAD><BODY>Success</BODY></HTML>")
			return
		case "/connecttest.txt":
			h.Set("Content-Type", "text/plain")
			_, _ = io.WriteString(w, "Microsoft Connect Test")
			return
		case "/ncsi.txt":
			h.Set("Content-Type", "text/plain")
			_, _ = io.WriteString(w, "Microsoft NCSI")
			return
		case "/success.txt":
			h.Set("Content-Type", "text/plain")
			_, _ = io.WriteString(w, "success\n")
			return
		}
	}
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		forbidden(w, r)
		return
	}
	http.Redirect(w, r, home, http.StatusFound)
}

/* ---------- Tutor ---------- */

type askIn struct {
	Class    int    `json:"class"`
	Question string `json:"question"`
	Language string `json:"language"`
	Passages []struct {
		ID json.RawMessage `json:"id"`
	} `json:"passages"`
}

// ask forwards a phone's question to khoj-tutor. The phone sends only passage ids from the books index; the
// passage text is taken from the index on this computer, so a phone can't make the tutor work on its own text.
func (s *Server) ask(w http.ResponseWriter, r *http.Request, client string) {
	if ok, wait := s.asks.allow(client); !ok {
		s.stats.limited.Add(1)
		tooMany(w, r, wait)
		return
	}
	if mt, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type")); mt != "application/json" {
		jsonError(w, http.StatusUnsupportedMediaType, "bad_request", nil)
		return
	}
	var in askIn
	dec := json.NewDecoder(io.LimitReader(r.Body, 8<<10))
	if err := dec.Decode(&in); err != nil || in.Class < 1 || in.Class > 12 || len(in.Passages) == 0 || len(in.Passages) > 8 ||
		(in.Language != "en" && in.Language != "hi") {
		jsonError(w, http.StatusBadRequest, "bad_request", nil)
		return
	}
	in.Question = strings.TrimSpace(in.Question)
	if n := len([]rune(in.Question)); n == 0 || n > 500 {
		jsonError(w, http.StatusBadRequest, "bad_request", nil)
		return
	}
	ids := make([]string, 0, len(in.Passages))
	for _, p := range in.Passages {
		ids = append(ids, idString(p.ID))
	}
	passages, err := s.idx.passages(in.Class, ids)
	if err != nil {
		jsonError(w, http.StatusBadRequest, "bad_request", nil)
		return
	}
	if _, busy := s.askBusy.LoadOrStore(client, struct{}{}); busy {
		jsonError(w, http.StatusTooManyRequests, "busy", map[string]any{"retry_after": 5})
		return
	}
	defer s.askBusy.Delete(client)
	select {
	case s.askSem <- struct{}{}:
		defer func() { <-s.askSem }()
	default:
		w.Header().Set("Retry-After", "10")
		jsonError(w, http.StatusTooManyRequests, "busy", map[string]any{"retry_after": 10})
		return
	}
	s.stats.asked.Add(1)
	body, _ := json.Marshal(map[string]any{"class": in.Class, "question": in.Question, "language": in.Language, "passages": passages})
	out := r.Clone(r.Context())
	out.Body = io.NopCloser(bytes.NewReader(body))
	out.ContentLength = int64(len(body))
	out.Header = http.Header{"Content-Type": {"application/json"}, "Accept": {"application/x-ndjson"}}
	w.Header().Set("Cache-Control", "no-store")
	s.tutor.ServeHTTP(w, out)
}

func idString(raw json.RawMessage) string {
	var s string
	if json.Unmarshal(raw, &s) == nil {
		return s
	}
	return strings.TrimSpace(string(raw))
}

type chunk struct {
	ID           json.RawMessage `json:"id"`
	Title        string          `json:"title"`
	Chapter      json.RawMessage `json:"chapter"`
	ChapterTitle string          `json:"chapter_title"`
	Page         json.RawMessage `json:"page"`
	Text         string          `json:"text"`
}

type classIndex struct {
	mod  time.Time
	byID map[string]*chunk
}

type bookIndex struct {
	dir     string
	mu      sync.Mutex
	classes map[int]*classIndex
}

const maxPassageBytes = 16000 // = khoj-tutor's limit

func (b *bookIndex) passages(cls int, ids []string) ([]map[string]any, error) {
	ci, err := b.load(cls)
	if err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	out := []map[string]any{}
	total := 0
	for _, id := range ids {
		c := ci.byID[id]
		if c == nil || seen[id] {
			return nil, errors.New("unknown passage")
		}
		seen[id] = true
		if total+len(c.Text) > maxPassageBytes {
			break
		}
		total += len(c.Text)
		var chapter any = ""
		switch {
		case c.ChapterTitle != "":
			chapter = c.ChapterTitle
		case len(c.Chapter) > 0 && string(c.Chapter) != "null":
			chapter = json.RawMessage(c.Chapter)
		}
		page := any(json.RawMessage(c.Page))
		if len(c.Page) == 0 || string(c.Page) == "null" {
			page = ""
		}
		out = append(out, map[string]any{"id": id, "text": c.Text, "book": c.Title, "chapter": chapter, "page": page})
	}
	if len(out) == 0 {
		return nil, errors.New("no passages")
	}
	return out, nil
}

func (b *bookIndex) load(cls int) (*classIndex, error) {
	name := filepath.Join(b.dir, "class"+strconv.Itoa(cls)+".json")
	st, err := os.Stat(name)
	if err != nil {
		return nil, err
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if ci := b.classes[cls]; ci != nil && ci.mod.Equal(st.ModTime()) {
		return ci, nil
	}
	data, err := os.ReadFile(name)
	if err != nil {
		return nil, err
	}
	var chunks []*chunk
	if err := json.Unmarshal(data, &chunks); err != nil {
		return nil, err
	}
	ci := &classIndex{mod: st.ModTime(), byID: make(map[string]*chunk, len(chunks))}
	for _, c := range chunks {
		ci.byID[idString(c.ID)] = c
	}
	b.classes[cls] = ci
	return ci, nil
}

/* ---------- Answers ---------- */

func jsonError(w http.ResponseWriter, status int, code string, extra map[string]any) {
	m := map[string]any{"error": code}
	for k, v := range extra {
		m[k] = v
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(m)
}

func wantsJSON(r *http.Request) bool {
	return r.Method == http.MethodPost || strings.Contains(r.Header.Get("Accept"), "json") ||
		strings.HasPrefix(r.URL.Path, "/api/") || strings.HasPrefix(r.URL.Path, "/tutor/")
}

func tooMany(w http.ResponseWriter, r *http.Request, wait time.Duration) {
	secs := int(wait.Seconds() + 0.999)
	if secs < 1 {
		secs = 1
	}
	w.Header().Set("Retry-After", strconv.Itoa(secs))
	if wantsJSON(r) {
		jsonError(w, http.StatusTooManyRequests, "rate_limited", map[string]any{"retry_after": secs})
		return
	}
	plainPage(w, http.StatusTooManyRequests, "Slow down a little", "धीरे-धीरे",
		"Too many requests from this phone. Wait a few seconds, then try again.",
		"इस फ़ोन से बहुत जल्दी-जल्दी पेज खोले गए। कुछ सेकंड रुककर फिर कोशिश करें।")
}

func forbidden(w http.ResponseWriter, r *http.Request) {
	if wantsJSON(r) {
		jsonError(w, http.StatusForbidden, "forbidden", nil)
		return
	}
	plainPage(w, http.StatusForbidden, "Only on the classroom computer", "सिर्फ़ कक्षा के कंप्यूटर पर",
		"Settings for parents and teachers open only on the classroom computer. Ask your teacher.",
		"माता-पिता और शिक्षकों की सेटिंग्स सिर्फ़ कक्षा के कंप्यूटर पर खुलती हैं। अपने शिक्षक से पूछें।")
}

func unavailable(w http.ResponseWriter, r *http.Request) {
	if wantsJSON(r) {
		jsonError(w, http.StatusServiceUnavailable, "unavailable", nil)
		return
	}
	plainPage(w, http.StatusServiceUnavailable, "Not ready on this computer", "इस कंप्यूटर पर अभी तैयार नहीं",
		"This app isn't running on the classroom computer right now. Ask your teacher, or try again in a minute.",
		"यह ऐप अभी कक्षा के कंप्यूटर पर नहीं चल रहा। अपने शिक्षक से पूछें, या एक मिनट बाद फिर कोशिश करें।")
}

func methodNotAllowed(w http.ResponseWriter, allow string) {
	w.Header().Set("Allow", allow)
	jsonError(w, http.StatusMethodNotAllowed, "method_not_allowed", nil)
}

// plainPage is a small bilingual page in the hub's style, with no scripts.
func plainPage(w http.ResponseWriter, status int, titleEn, titleHi, bodyEn, bodyHi string) {
	h := w.Header()
	h.Set("Content-Type", "text/html; charset=utf-8")
	h.Set("Cache-Control", "no-store")
	h.Set("Content-Security-Policy", csp)
	w.WriteHeader(status)
	fmt.Fprintf(w, `<!doctype html><html lang="en"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1"><title>Khoj</title>
<link rel="stylesheet" href="/shared/khoj-os.css"><link rel="stylesheet" href="/phone/phone.css"></head>
<body class="ph"><main class="ph-note"><h1>%s</h1><p>%s</p><h1 lang="hi">%s</h1><p lang="hi">%s</p>
<p><a class="k-btn k-btn--primary" href="/">Khoj home / होम</a></p></main></body></html>`, titleEn, bodyEn, titleHi, bodyHi)
}

// Stats returns aggregate counters (never per phone).
func (s *Server) Stats() string {
	return fmt.Sprintf("requests=%d rate_limited=%d captive=%d questions=%d clients=%d",
		s.stats.requests.Load(), s.stats.limited.Load(), s.stats.captive.Load(), s.stats.asked.Load(), s.pages.size())
}

// Sweep forgets idle clients. Call it now and then.
func (s *Server) Sweep() {
	s.pages.sweep(10 * time.Minute)
	s.asks.sweep(30 * time.Minute)
	s.portal.Range(func(k, v any) bool {
		if time.Since(v.(time.Time)) > portalTTL {
			s.portal.Delete(k)
		}
		return true
	})
}

/* ---------- Rate limits: a token bucket per client address ---------- */

type bucket struct {
	tokens float64
	last   time.Time
}

type limiter struct {
	rate, burst float64
	mu          sync.Mutex
	m           map[string]*bucket
}

func newLimiter(rate, burst float64) *limiter {
	return &limiter{rate: rate, burst: burst, m: map[string]*bucket{}}
}

func (l *limiter) allow(key string) (bool, time.Duration) {
	now := time.Now()
	l.mu.Lock()
	defer l.mu.Unlock()
	b := l.m[key]
	if b == nil {
		b = &bucket{tokens: l.burst, last: now}
		l.m[key] = b
	}
	b.tokens = min(l.burst, b.tokens+now.Sub(b.last).Seconds()*l.rate)
	b.last = now
	if b.tokens >= 1 {
		b.tokens--
		return true, 0
	}
	return false, time.Duration((1 - b.tokens) / l.rate * float64(time.Second))
}

func (l *limiter) sweep(idle time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()
	for k, b := range l.m {
		if time.Since(b.last) > idle {
			delete(l.m, k)
		}
	}
}

func (l *limiter) size() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return len(l.m)
}

/* ---------- Connection limits ---------- */

// LimitListener caps open connections: total, and per client address.
func LimitListener(l net.Listener, total, perClient int) net.Listener {
	return &limitListener{Listener: l, sem: make(chan struct{}, total), per: perClient, open: map[string]int{}}
}

type limitListener struct {
	net.Listener
	sem  chan struct{}
	per  int
	mu   sync.Mutex
	open map[string]int
}

func (l *limitListener) Accept() (net.Conn, error) {
	for {
		l.sem <- struct{}{}
		c, err := l.Listener.Accept()
		if err != nil {
			<-l.sem
			return nil, err
		}
		host, _, _ := net.SplitHostPort(c.RemoteAddr().String())
		l.mu.Lock()
		if l.open[host] >= l.per {
			l.mu.Unlock()
			_ = c.Close()
			<-l.sem
			continue
		}
		l.open[host]++
		l.mu.Unlock()
		return &limitConn{Conn: c, l: l, host: host}, nil
	}
}

type limitConn struct {
	net.Conn
	l    *limitListener
	host string
	once sync.Once
}

func (c *limitConn) Close() error {
	err := c.Conn.Close()
	c.once.Do(func() {
		c.l.mu.Lock()
		if c.l.open[c.host]--; c.l.open[c.host] <= 0 {
			delete(c.l.open, c.host)
		}
		c.l.mu.Unlock()
		<-c.l.sem
	})
	return err
}

// Logf logs without anything that identifies a phone.
func Logf(format string, args ...any) { log.Printf(format, args...) }
