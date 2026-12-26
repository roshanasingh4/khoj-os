// Package server is khoj-web: the local web server behind the Khoj OS shell.
//
// It serves the shell and other screens from the www folder, the books data (indexes, PDFs, the search model and
// runtimes) from the books folder, proxies /api/policyd/* to khoj-policyd and answers /api/system/*.
package server

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"path"
	"strings"
	"sync"
	"time"

	"github.com/roshanasingh4/khoj-os/web/internal/books"
)

// Config says where things are.
type Config struct {
	WWW        string       // static UI, e.g. /usr/share/khoj-os/www
	Books      string       // shipped book runtime (models, vendor; test images also an index), e.g. /usr/share/khoj-os/books
	BooksState string       // books got on the device (pdf/, index/), e.g. /var/lib/khoj-web/books; served first
	BookStore  *books.Store // /api/books/*; nil answers 503
	Policyd    *url.URL     // e.g. http://127.0.0.1:8731
	LifeSkills *url.URL     // /life-skills/* is proxied here, e.g. http://127.0.0.1:8739; nil: off
	AppsDir    string       // launcher entries (<id>.json), e.g. /usr/share/khoj-os/apps.d
	Proxies    []Proxy      // other local services on the shell's origin (/api/a11y/, /api/classroom/)
	Mounts     []Mount      // other components' static pages (/a11y/, /classroom/); missing folders are skipped
	System     System       // system state and actions; nil answers 503 on /api/system/* (not a11y, notifications)
	A11yState  string       // high contrast and large text, /api/system/a11y (e.g. /var/lib/khoj-web/a11y.json)
	NotifyDir  string       // system notices, /api/system/notifications (e.g. /run/khoj-notify); "": none
	Logger     *log.Logger
}

// Proxy forwards Prefix/* to Target. With Strip, Prefix is removed from the path (/api/a11y/v1/x -> /v1/x).
type Proxy struct {
	Prefix string // e.g. "/api/a11y"
	Target *url.URL
	Strip  bool
	// Only, when set, lists the requests passed on, as "METHOD /path" under the prefix (e.g. "GET /v1/impact");
	// anything else under the prefix is 404 not_found, or 405 for a listed path with another method.
	Only []string
}

// Mount serves the folder Dir at Prefix/ (e.g. "/a11y" -> /usr/share/khoj-os/a11y/www).
type Mount struct {
	Prefix string
	Dir    string
}

type proxyRoute struct {
	prefix string
	rp     *httputil.ReverseProxy
	only   map[string]map[string]bool // path under the prefix -> methods; nil: everything
}

type mountRoute struct {
	prefix string
	root   *os.Root
}

// Server is an http.Handler.
type Server struct {
	cfg    Config
	www    *os.Root
	a11yMu sync.Mutex
	books  *os.Root // nil when the books folder is missing
	state  *os.Root // nil when there is no books state folder
	proxy  *httputil.ReverseProxy
	routes []proxyRoute
	mounts []mountRoute
	client *http.Client
	etags  sync.Map // etagKey -> string
	log    *log.Logger
}

// ShellRoutes are the paths served by the single-page shell (www/index.html). The shell switches views itself.
var ShellRoutes = map[string]bool{
	"/":           true,
	"/books/":     true,
	"/books/page": true,
	"/ask/":       true,
	"/wiki/":      true,
	"/coding/":    true,
}

// New opens the folders and builds the server.
func New(cfg Config) (*Server, error) {
	if cfg.Logger == nil {
		cfg.Logger = log.New(io.Discard, "", 0)
	}
	if cfg.Policyd == nil {
		return nil, errors.New("policyd URL is required")
	}
	www, err := os.OpenRoot(cfg.WWW)
	if err != nil {
		return nil, fmt.Errorf("open www: %w", err)
	}
	s := &Server{cfg: cfg, www: www, log: cfg.Logger,
		client: &http.Client{Timeout: 1500 * time.Millisecond}}
	if cfg.Books != "" {
		if b, err := os.OpenRoot(cfg.Books); err == nil {
			s.books = b
		} else {
			cfg.Logger.Printf("books folder not available: %v", err)
		}
	}
	if cfg.BooksState != "" {
		if b, err := os.OpenRoot(cfg.BooksState); err == nil {
			s.state = b
		} else {
			cfg.Logger.Printf("books state folder not available: %v", err)
		}
	}
	target := cfg.Policyd
	s.proxy = &httputil.ReverseProxy{
		Rewrite: func(r *httputil.ProxyRequest) {
			r.SetURL(target)
			p := strings.TrimPrefix(r.In.URL.Path, "/api/policyd")
			r.Out.URL.Path = singleJoin(target.Path, p)
			r.Out.URL.RawPath = ""
			r.Out.Host = target.Host
			r.Out.Header.Del("Cookie")
		},
		ModifyResponse: func(res *http.Response) error {
			res.Header.Set("Cache-Control", "no-store")
			return nil
		},
		ErrorHandler: func(w http.ResponseWriter, r *http.Request, err error) {
			s.log.Printf("policyd proxy: %v", err)
			writeJSON(w, http.StatusBadGateway, map[string]string{"error": "policyd_unavailable"})
		},
	}
	proxies := cfg.Proxies
	if cfg.LifeSkills != nil {
		proxies = append([]Proxy{{Prefix: "/life-skills", Target: cfg.LifeSkills, Strip: true}}, proxies...)
	}
	for _, p := range proxies {
		pre := strings.TrimSuffix(p.Prefix, "/")
		rt := proxyRoute{prefix: pre, rp: s.prefixProxy(p.Target, pre, p.Strip)}
		for _, o := range p.Only {
			method, path, ok := strings.Cut(o, " ")
			if !ok {
				return nil, fmt.Errorf("proxy %s: bad Only entry %q", pre, o)
			}
			if rt.only == nil {
				rt.only = map[string]map[string]bool{}
			}
			if rt.only[path] == nil {
				rt.only[path] = map[string]bool{}
			}
			rt.only[path][method] = true
		}
		s.routes = append(s.routes, rt)
	}
	for _, m := range cfg.Mounts {
		root, err := os.OpenRoot(m.Dir)
		if err != nil {
			cfg.Logger.Printf("%s not served: %v", m.Prefix, err)
			continue
		}
		s.mounts = append(s.mounts, mountRoute{strings.TrimSuffix(m.Prefix, "/"), root})
	}
	return s, nil
}

// prefixProxy forwards <prefix>/* to the target, without cookies. Server-sent events stream through unbuffered
// (httputil flushes text/event-stream at once).
func (s *Server) prefixProxy(target *url.URL, prefix string, strip bool) *httputil.ReverseProxy {
	unavailable := strings.Trim(strings.NewReplacer("/api/", "", "/", "_", "-", "_").Replace(prefix+"/"), "_") + "_unavailable"
	return &httputil.ReverseProxy{
		Rewrite: func(r *httputil.ProxyRequest) {
			r.SetURL(target)
			p := r.In.URL.Path
			if strip {
				p = strings.TrimPrefix(p, prefix)
			}
			r.Out.URL.Path = singleJoin(target.Path, p)
			r.Out.URL.RawPath = ""
			r.Out.Host = target.Host
			r.Out.Header.Del("Cookie")
		},
		ModifyResponse: func(res *http.Response) error {
			res.Header.Del("Set-Cookie")
			if res.Header.Get("Cache-Control") == "" {
				res.Header.Set("Cache-Control", "no-cache")
			}
			return nil
		},
		ErrorHandler: func(w http.ResponseWriter, r *http.Request, err error) {
			s.log.Printf("%s proxy: %v", prefix, err)
			writeJSON(w, http.StatusBadGateway, map[string]string{"error": unavailable})
		},
	}
}

func singleJoin(a, b string) string {
	if a == "" || a == "/" {
		if b == "" {
			return "/"
		}
		return b
	}
	return strings.TrimSuffix(a, "/") + "/" + strings.TrimPrefix(b, "/")
}

// Close releases the folders.
func (s *Server) Close() error {
	if s.books != nil {
		s.books.Close()
	}
	if s.state != nil {
		s.state.Close()
	}
	for _, m := range s.mounts {
		m.root.Close()
	}
	return s.www.Close()
}

// The security policy for every response. Pages must not use inline scripts (see docs/contracts.md).
const csp = "default-src 'self'; script-src 'self' 'wasm-unsafe-eval'; style-src 'self' 'unsafe-inline'; " +
	"img-src 'self' data: blob:; font-src 'self' data:; connect-src 'self' data: blob:; worker-src 'self' blob:; " +
	"media-src 'self' blob:; frame-src 'self'; object-src 'none'; base-uri 'self'; form-action 'self'; frame-ancestors 'self'"

func securityHeaders(h http.Header) {
	h.Set("Content-Security-Policy", csp)
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Referrer-Policy", "no-referrer")
	h.Set("X-Frame-Options", "SAMEORIGIN")
	// Cross-origin isolation: lets the books search use threaded WebAssembly (SharedArrayBuffer).
	h.Set("Cross-Origin-Opener-Policy", "same-origin")
	h.Set("Cross-Origin-Embedder-Policy", "require-corp")
	h.Set("Cross-Origin-Resource-Policy", "same-origin")
	h.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=(), payment=(), usb=()")
}

// localHost reports whether the Host header names this machine. This blocks DNS-rebinding pages.
func localHost(host string) bool {
	h, _, err := net.SplitHostPort(host)
	if err != nil {
		h = host
	}
	h = strings.TrimSuffix(strings.Trim(h, "[]"), ".")
	return h == "127.0.0.1" || h == "localhost" || h == "::1"
}

// sameOrigin reports whether a state-changing request comes from our own pages. Browsers always send Origin on
// POST/PUT/DELETE; local tools such as curl send neither header and are allowed.
func sameOrigin(r *http.Request) bool {
	if o := r.Header.Get("Origin"); o != "" {
		u, err := url.Parse(o)
		return err == nil && u.Scheme == "http" && u.Host == r.Host
	}
	if sfs := r.Header.Get("Sec-Fetch-Site"); sfs != "" {
		return sfs == "same-origin" || sfs == "none"
	}
	return true
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	securityHeaders(w.Header())
	if !localHost(r.Host) {
		http.Error(w, "Misdirected request", http.StatusMisdirectedRequest)
		return
	}
	if r.Method != http.MethodGet && r.Method != http.MethodHead && !sameOrigin(r) {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "cross_origin"})
		return
	}
	p := r.URL.Path
	switch {
	case strings.HasPrefix(p, "/api/policyd/"):
		s.proxy.ServeHTTP(w, r)
	case s.route(w, r):
	case p == "/api/apps" && r.Method == http.MethodGet:
		writeJSON(w, http.StatusOK, s.apps())
	case strings.HasPrefix(p, "/api/books/"):
		s.serveBooks(w, r)
	case p == "/api/system/a11y":
		s.serveA11y(w, r)
	case p == "/api/system/notifications":
		s.serveNotifications(w, r)
	case strings.HasPrefix(p, "/api/system/"):
		s.serveSystem(w, r)
	case strings.HasPrefix(p, "/api/"):
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "not_found"})
	case r.Method != http.MethodGet && r.Method != http.MethodHead:
		w.Header().Set("Allow", "GET, HEAD")
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	case p == "/":
		if s.needsSetup(r.Context()) {
			w.Header().Set("Cache-Control", "no-store")
			http.Redirect(w, r, "/setup/", http.StatusFound)
			return
		}
		s.serveFile(w, r, s.www, "/index.html", "/index.html")
	case ShellRoutes[p]:
		s.serveFile(w, r, s.www, "/index.html", "/index.html")
	case strings.HasPrefix(p, "/books/data/"):
		rel := strings.TrimPrefix(p, "/books/data")
		// Books got on the device win over anything shipped (test images ship an index).
		if s.state != nil && (strings.HasPrefix(rel, "/index/") || strings.HasPrefix(rel, "/pdf/")) {
			clean := strings.TrimPrefix(path.Clean(rel), "/")
			if fi, err := s.state.Stat(clean); err == nil && !fi.IsDir() && !strings.HasSuffix(clean, ".part") && !strings.HasSuffix(clean, "verified.json") {
				s.serveFile(w, r, s.state, rel, p)
				return
			}
		}
		if s.books == nil {
			http.NotFound(w, r)
			return
		}
		s.serveFile(w, r, s.books, rel, p)
	default:
		for _, m := range s.mounts {
			if p == m.prefix {
				http.Redirect(w, r, p+"/", http.StatusMovedPermanently)
				return
			}
			if strings.HasPrefix(p, m.prefix+"/") {
				s.serveFile(w, r, m.root, strings.TrimPrefix(p, m.prefix), p)
				return
			}
		}
		if p == "/classroom/hook.js" {
			// Every screen loads the classroom hook; without the classroom component it is an empty module.
			w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
			w.Header().Set("Cache-Control", "no-cache")
			io.WriteString(w, "// classroom is not installed\nexport {};\n")
			return
		}
		if p == "/reader-mode/theme.js" {
			// Every screen loads the reading layer's contrast and text-size module; without it, an empty module.
			if _, err := s.www.Stat("reader-mode/theme.js"); err != nil {
				w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
				w.Header().Set("Cache-Control", "no-cache")
				io.WriteString(w, "// the reading layer is not installed\nexport {};\n")
				return
			}
		}
		s.serveFile(w, r, s.www, p, p)
	}
}

// route sends a request to a proxied service when its path is under one; it reports whether it did.
func (s *Server) route(w http.ResponseWriter, r *http.Request) bool {
	p := r.URL.Path
	for _, rt := range s.routes {
		if p == rt.prefix && !strings.HasPrefix(rt.prefix, "/api/") {
			http.Redirect(w, r, p+"/", http.StatusMovedPermanently)
			return true
		}
		if strings.HasPrefix(p, rt.prefix+"/") {
			if rt.only != nil {
				methods := rt.only[strings.TrimPrefix(p, rt.prefix)]
				if methods == nil {
					writeJSON(w, http.StatusNotFound, map[string]string{"error": "not_found"})
					return true
				}
				if !methods[r.Method] {
					writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method_not_allowed"})
					return true
				}
			}
			rt.rp.ServeHTTP(w, r)
			return true
		}
	}
	return false
}

// needsSetup asks khoj-policyd whether onboarding is finished. Only a clear "onboarded": false sends the kiosk to
// /setup/, and only when the setup screen is installed: if policyd is down, the home is shown (no redirect loop).
func (s *Server) needsSetup(ctx context.Context) bool {
	ctx, cancel := context.WithTimeout(ctx, 1500*time.Millisecond)
	defer cancel()
	u := *s.cfg.Policyd
	u.Path = singleJoin(u.Path, "/v1/state")
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return false
	}
	res, err := s.client.Do(req)
	if err != nil {
		s.log.Printf("policyd state: %v", err)
		return false
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return false
	}
	var st struct {
		Onboarded *bool `json:"onboarded"`
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(&st); err != nil || st.Onboarded == nil || *st.Onboarded {
		return false
	}
	if _, err := s.www.Stat("setup/index.html"); err != nil {
		s.log.Printf("not onboarded, but no setup screen is installed")
		return false
	}
	return true
}

var contentTypes = map[string]string{
	".html":        "text/html; charset=utf-8",
	".css":         "text/css; charset=utf-8",
	".js":          "text/javascript; charset=utf-8",
	".mjs":         "text/javascript; charset=utf-8",
	".json":        "application/json",
	".webmanifest": "application/manifest+json",
	".svg":         "image/svg+xml",
	".png":         "image/png",
	".jpg":         "image/jpeg",
	".webp":        "image/webp",
	".ico":         "image/x-icon",
	".woff2":       "font/woff2",
	".ttf":         "font/ttf",
	".otf":         "font/otf",
	".wasm":        "application/wasm",
	".pdf":         "application/pdf",
	".txt":         "text/plain; charset=utf-8",
	".bcmap":       "application/octet-stream",
	".pfb":         "application/octet-stream",
	".onnx":        "application/octet-stream",
	".emb":         "application/octet-stream",
}

// serveFile serves name from root. Directories serve their index.html (never a listing), dot-files are hidden,
// and os.Root keeps every lookup, symlinks included, inside the folder.
func (s *Server) serveFile(w http.ResponseWriter, r *http.Request, root *os.Root, name, urlPath string) {
	name = path.Clean("/" + name)
	for _, seg := range strings.Split(name, "/") {
		if strings.HasPrefix(seg, ".") {
			http.NotFound(w, r)
			return
		}
	}
	rel := strings.TrimPrefix(name, "/")
	if rel == "" {
		rel = "."
	}
	f, err := root.Open(rel)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer f.Close()
	fi, err := f.Stat()
	if err != nil {
		http.NotFound(w, r)
		return
	}
	if fi.IsDir() {
		if !strings.HasSuffix(urlPath, "/") {
			target := urlPath + "/"
			if r.URL.RawQuery != "" {
				target += "?" + r.URL.RawQuery
			}
			http.Redirect(w, r, target, http.StatusMovedPermanently)
			return
		}
		f.Close()
		rel = path.Join(rel, "index.html")
		if f, err = root.Open(rel); err != nil {
			http.NotFound(w, r)
			return
		}
		defer f.Close()
		if fi, err = f.Stat(); err != nil || fi.IsDir() {
			http.NotFound(w, r)
			return
		}
		name = "/" + rel
	}
	if ct, ok := contentTypes[strings.ToLower(path.Ext(name))]; ok {
		w.Header().Set("Content-Type", ct)
	} else {
		w.Header().Set("Content-Type", "application/octet-stream")
	}
	// OSTree sets every file's mtime to the epoch, so Last-Modified can't tell versions apart. Use a content hash
	// as the ETag and make the browser revalidate (cheap: a 304 from this machine).
	if tag, err := s.etag(root, rel, fi, f); err == nil {
		w.Header().Set("ETag", tag)
	}
	w.Header().Set("Cache-Control", "no-cache")
	http.ServeContent(w, r, name, time.Time{}, f)
}

type etagKey struct {
	root  *os.Root
	name  string
	size  int64
	mtime int64
}

func (s *Server) etag(root *os.Root, name string, fi fs.FileInfo, f *os.File) (string, error) {
	k := etagKey{root, name, fi.Size(), fi.ModTime().UnixNano()}
	if v, ok := s.etags.Load(k); ok {
		return v.(string), nil
	}
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		return "", err
	}
	tag := `"` + hex.EncodeToString(h.Sum(nil)[:12]) + `"`
	s.etags.Store(k, tag)
	return tag, nil
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
