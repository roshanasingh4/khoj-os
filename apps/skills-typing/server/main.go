// khoj-skills serves the typing tutor and office-skills trainer on 127.0.0.1:8741.
//
// It serves three things:
//   - the app's static files (-root), never listing folders;
//   - the OS design system at /shared/ (-shared, the folder khoj-web installs), so screens load /shared/khoj-os.css
//     same-origin, exactly as on khoj-web, and the reading layer at /reader-mode/ from beside it (theme.js is an
//     empty module when apps/reader-mode is not installed: the shared runtime imports it on every page);
//   - a few read-only JSON endpoints: /api/whoami (the OS account of the browser that is asking, so progress is kept
//     per OS user, and whether LibreOffice is installed) and GET-only proxies of khoj-web's /api/policyd/v1/state, /api/system/status (system bar, lock
//     screen) and /api/system/notifications (lab notices). Writes are never proxied: the bar's Wi-Fi, volume and power actions stay on khoj-web's own pages.
//
// Office files are checked in the browser; they are never uploaded here.
package main

import (
	"encoding/json"
	"flag"
	"io"
	"log"
	"mime"
	"net"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"
)

// Pages may be shown inside the khoj-web shell on port 8730. No inline scripts, no remote resources.
const csp = "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data: blob:; " +
	"font-src 'self'; connect-src 'self'; worker-src 'self'; object-src 'none'; base-uri 'none'; form-action 'none'; " +
	"frame-ancestors 'self' http://127.0.0.1:8730 http://localhost:8730"

// GET paths forwarded to khoj-web. Nothing else is.
var proxied = map[string]bool{
	"/api/policyd/v1/state": true,
	"/api/system/status":    true,
}

type server struct {
	root, shared, khojWeb string
	soffice               string
	files, sharedFiles    http.Handler
	client                *http.Client
	uidOf                 func(r *http.Request) (int, bool)
}

func loopbackHost(host string) bool {
	h := host
	if hh, _, err := net.SplitHostPort(host); err == nil {
		h = hh
	}
	return h == "127.0.0.1" || h == "localhost" || h == "::1"
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func (s *server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h := w.Header()
	h.Set("Content-Security-Policy", csp)
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Referrer-Policy", "no-referrer")
	h.Set("Cross-Origin-Resource-Policy", "same-origin")
	h.Set("Cross-Origin-Opener-Policy", "same-origin")
	h.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=(), usb=(), serial=()")
	if !loopbackHost(r.Host) {
		http.Error(w, "misdirected request", http.StatusMisdirectedRequest)
		return
	}
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "denied"})
		return
	}
	p := path.Clean("/" + r.URL.Path)
	switch {
	case p == "/healthz":
		h.Set("Content-Type", "text/plain")
		_, _ = io.WriteString(w, "ok\n")
	case p == "/api/whoami":
		s.whoami(w, r)
	case p == "/api/system/notifications":
		s.notices(w, r)
	case proxied[p]:
		s.proxy(w, r, p)
	case strings.HasPrefix(p, "/api/"):
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "not_found"})
	case p == "/classroom/hook.js":
		// The shared runtime imports khoj-web's classroom hook on every page. Classroom (lock, pushed pages, quizzes)
		// lives on khoj-web's origin, not this one, so here the hook is an empty module.
		h.Set("Content-Type", "text/javascript; charset=utf-8")
		h.Set("Cache-Control", "no-cache")
		_, _ = io.WriteString(w, "// Classroom is not on this origin (see docs/contracts.md, typing).\nexport {};\n")
	case strings.HasPrefix(p, "/reader-mode/"):
		// The reading layer (contrast and text size), where khoj-web serves it from: reader-mode/ beside -shared.
		dir := filepath.Join(filepath.Dir(filepath.Clean(s.shared)), "reader-mode")
		if st, err := os.Stat(filepath.Join(dir, "theme.js")); p == "/reader-mode/theme.js" && (err != nil || !st.Mode().IsRegular()) {
			h.Set("Content-Type", "text/javascript; charset=utf-8")
			h.Set("Cache-Control", "no-cache")
			_, _ = io.WriteString(w, "// The reading layer is not installed.\nexport {};\n")
			return
		}
		s.static(w, r, dir, strings.TrimPrefix(p, "/reader-mode"), http.FileServer(http.Dir(dir)), true)
	case p == "/shared" || strings.HasPrefix(p, "/shared/"):
		s.static(w, r, s.shared, strings.TrimPrefix(p, "/shared"), s.sharedFiles, true)
	default:
		s.static(w, r, s.root, p, s.files, false)
	}
}

func (s *server) static(w http.ResponseWriter, r *http.Request, root, p string, files http.Handler, stripShared bool) {
	if p == "" {
		p = "/"
	}
	st, err := os.Stat(root + p)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	if st.IsDir() {
		// No folder listings: a folder is only served through its index.html.
		if _, err := os.Stat(root + p + "/index.html"); err != nil {
			http.NotFound(w, r)
			return
		}
		if !strings.HasSuffix(r.URL.Path, "/") {
			http.Redirect(w, r, r.URL.Path+"/", http.StatusMovedPermanently)
			return
		}
	}
	w.Header().Set("Cache-Control", "no-cache")
	if stripShared {
		r2 := r.Clone(r.Context())
		r2.URL.Path = p
		files.ServeHTTP(w, r2)
		return
	}
	files.ServeHTTP(w, r)
}

func (s *server) proxy(w http.ResponseWriter, r *http.Request, p string) {
	req, err := http.NewRequestWithContext(r.Context(), http.MethodGet, s.khojWeb+p, nil)
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": "unavailable"})
		return
	}
	req.Header.Set("Accept", "application/json")
	res, err := s.client.Do(req)
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": "unavailable"})
		return
	}
	defer res.Body.Close()
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(res.StatusCode)
	_, _ = io.Copy(w, io.LimitReader(res.Body, 256<<10))
}

// notices passes khoj-web's lab notices through for the shared runtime's toasts (docs/contracts.md). When khoj-web
// does not answer, the list is empty: the notices are best effort, and the page stays quiet.
func (s *server) notices(w http.ResponseWriter, r *http.Request) {
	body := []byte(`{"notifications":[]}`)
	req, err := http.NewRequestWithContext(r.Context(), http.MethodGet, s.khojWeb+"/api/system/notifications", nil)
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

func (s *server) whoami(w http.ResponseWriter, r *http.Request) {
	uid, ok := s.uidOf(r)
	if !ok {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "unavailable"})
		return
	}
	_, err := os.Stat(s.soffice)
	writeJSON(w, http.StatusOK, map[string]any{"user": userName(uid), "uid": uid, "libreoffice": err == nil})
}

func main() {
	addr := flag.String("addr", "127.0.0.1:8741", "listen address (loopback only)")
	root := flag.String("root", "/usr/share/khoj-os/apps/skills", "folder to serve")
	shared := flag.String("shared", "/usr/share/khoj-os/www/shared", "the OS design system, served at /shared/")
	khojWeb := flag.String("khoj-web", "http://127.0.0.1:8730", "khoj-web, for the read-only system state")
	soffice := flag.String("soffice", "/usr/lib/libreoffice/program/soffice", "LibreOffice, to tell the UI whether it is installed")
	idleExit := flag.Duration("idle-exit", 10*time.Minute, "with socket activation, exit after this long without a request (0: never)")
	flag.Parse()

	if !strings.HasPrefix(*addr, "127.0.0.1:") && !strings.HasPrefix(*addr, "[::1]:") && !strings.HasPrefix(*addr, "localhost:") {
		log.Fatalf("refusing to listen on %s: loopback only", *addr)
	}
	if st, err := os.Stat(*root); err != nil || !st.IsDir() {
		log.Fatalf("root %s is not a folder", *root)
	}
	if st, err := os.Stat(*shared); err != nil || !st.IsDir() {
		log.Printf("warning: shared design system %s is missing; screens will look unstyled", *shared)
	}
	_ = mime.AddExtensionType(".mjs", "text/javascript; charset=utf-8")
	_ = mime.AddExtensionType(".svg", "image/svg+xml")

	s := &server{
		root: *root, shared: *shared, khojWeb: strings.TrimRight(*khojWeb, "/"), soffice: *soffice,
		files: http.FileServer(http.Dir(*root)), sharedFiles: http.FileServer(http.Dir(*shared)),
		client: &http.Client{Timeout: 6 * time.Second},
		uidOf:  peerUID,
	}
	srv := &http.Server{
		Addr:              *addr,
		Handler:           s,
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    16 << 10,
	}
	ln, activated, err := listen(*addr)
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("khoj-skills serving %s on http://%s/ (socket activated: %v)", *root, ln.Addr(), activated)
	if err := serve(srv, ln, activated, *idleExit); err != nil {
		log.Fatal(err)
	}
}
