package main

import (
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"log"
	"mime"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/roshanasingh4/khoj-os/installer/internal/disk"
	"github.com/roshanasingh4/khoj-os/installer/internal/job"
)

type server struct {
	job      *job.Job
	list     func(context.Context) ([]disk.Disk, error)
	www      fs.FS
	shared   string
	dryRun   bool
	test     *testConfig
	firmware string
	minBytes int64
	power    func(string) error
	lang     *langStore
}

// The same rules as every khoj-web screen (docs/contracts.md): no inline scripts, nothing remote, same origin only.
const csp = "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; " +
	"font-src 'self'; connect-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'"

func (s *server) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/state", s.state)
	mux.HandleFunc("GET /api/disks", s.disks)
	mux.HandleFunc("POST /api/install", s.install)
	mux.HandleFunc("GET /api/job", s.jobStatus)
	mux.HandleFunc("POST /api/power", s.powerAction)
	mux.HandleFunc("POST /api/test/mark", s.mark)
	mux.HandleFunc("POST /api/lang", s.setLang)
	// khoj-os.js asks every screen's origin for policyd's state. The live installer has no policy: "null" is the
	// design system's answer for "no policyd", so no lock screen and no time warnings.
	mux.HandleFunc("GET /api/policyd/v1/state", func(w http.ResponseWriter, _ *http.Request) { writeJSON(w, 200, nil) })
	// The shared runtime imports optional modules of other components on every screen (the classroom hook, the
	// reading layer's theme). The installer has none of them, so each is an empty module, as khoj-web serves them
	// when the component is missing.
	for _, p := range optionalModules {
		mux.HandleFunc("GET "+p, func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
			_, _ = w.Write([]byte("export {};\n"))
		})
	}
	mux.Handle("GET /shared/", http.StripPrefix("/shared/", http.FileServer(http.Dir(s.shared))))
	mux.Handle("GET /", http.FileServerFS(s.www))
	return guard(mux)
}

// optionalModules are the import() paths in web/www/shared/khoj-os.js (screens.mjs fails on any 404, so a new one
// shows up in CI).
var optionalModules = []string{"/classroom/hook.js", "/reader-mode/theme.js"}

var loopbackHost = regexp.MustCompile(`^(127\.0\.0\.1|localhost|\[::1\])(:\d+)?$`)

// guard: loopback Host only (421 otherwise, so DNS rebinding can't reach it); writes need JSON and, from a browser,
// this origin. Every answer carries the CSP and the cross-origin isolation headers.
func guard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Content-Security-Policy", csp)
		h.Set("Cross-Origin-Opener-Policy", "same-origin")
		h.Set("Cross-Origin-Embedder-Policy", "require-corp")
		h.Set("Cross-Origin-Resource-Policy", "same-origin")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		if !loopbackHost.MatchString(r.Host) {
			http.Error(w, "misdirected", http.StatusMisdirectedRequest)
			return
		}
		if strings.HasPrefix(r.URL.Path, "/api/") {
			h.Set("Cache-Control", "no-store")
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			if o := r.Header.Get("Origin"); o != "" && o != "http://"+r.Host {
				writeErr(w, http.StatusForbidden, "forbidden_origin")
				return
			}
			if mt, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type")); mt != "application/json" {
				writeErr(w, http.StatusUnsupportedMediaType, "json_required")
				return
			}
			r.Body = http.MaxBytesReader(w, r.Body, 16<<10)
		}
		next.ServeHTTP(w, r)
	})
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, code int, e string, kv ...string) {
	m := map[string]string{"error": e}
	for i := 0; i+1 < len(kv); i += 2 {
		m[kv[i]] = kv[i+1]
	}
	writeJSON(w, code, m)
}

func (s *server) state(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, 200, map[string]any{
		"version": version, "dry_run": s.dryRun, "firmware": s.firmware, "test": s.test,
		"min_bytes": s.minBytes, "job": s.job.Status(),
		// The language chosen last time on this stick ("" for none).
		"lang": s.lang.get(),
		// Where "Try Khoj OS" goes: the normal Khoj OS screens, served by khoj-web in this live session.
		"try_url": "http://127.0.0.1:8730/",
	})
}

func (s *server) disks(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()
	ds, err := s.list(ctx)
	if err != nil {
		log.Printf("disks: %v", err)
		writeErr(w, 500, "failed")
		return
	}
	writeJSON(w, 200, map[string]any{"disks": ds, "min_bytes": s.minBytes})
}

func (s *server) install(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Path    string `json:"path"`
		ID      string `json:"id"`
		Confirm string `json:"confirm"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Path == "" || req.ID == "" {
		writeErr(w, 400, "bad_request")
		return
	}
	// The UI sends this only after the person held "Erase and install" down; a stray request without it does nothing.
	if req.Confirm != "erase "+req.Path {
		writeErr(w, 400, "not_confirmed")
		return
	}
	d, err := s.job.Start(req.Path, req.ID)
	switch {
	case err == nil:
		writeJSON(w, 202, s.job.Status())
	case errors.Is(err, job.ErrBusy):
		writeErr(w, 409, "busy")
	case errors.Is(err, job.ErrChanged):
		writeErr(w, 409, "disk_changed")
	case errors.Is(err, job.ErrNotFound):
		writeErr(w, 404, "not_found")
	case errors.Is(err, job.ErrRefused):
		writeErr(w, 409, "refused", "reason", d.Refused)
	default:
		log.Printf("install: %v", err)
		writeErr(w, 500, "failed")
	}
}

func (s *server) jobStatus(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, 200, s.job.Status())
}

func (s *server) powerAction(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Action string `json:"action"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || (req.Action != "reboot" && req.Action != "poweroff") {
		writeErr(w, 400, "bad_request")
		return
	}
	if s.job.Status().State == "running" {
		writeErr(w, 409, "busy") // never cut an install short
		return
	}
	s.job.Marker("power %s", req.Action)
	if s.dryRun {
		log.Printf("dry run: would %s", req.Action)
		writeJSON(w, 202, map[string]string{"state": "dry_run"})
		return
	}
	if err := s.power(req.Action); err != nil {
		log.Print(err)
		writeErr(w, 500, "failed")
		return
	}
	writeJSON(w, 202, map[string]string{"state": "ok"})
}

var markName = regexp.MustCompile(`^[a-z0-9-]{1,32}$`)

// mark: in the unattended test only, the screens say which step is showing, so the CI takes a screenshot of it.
func (s *server) mark(w http.ResponseWriter, r *http.Request) {
	if s.test == nil {
		writeErr(w, 404, "not_found")
		return
	}
	var req struct {
		Screen string `json:"screen"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || !markName.MatchString(req.Screen) {
		writeErr(w, 400, "bad_request")
		return
	}
	s.job.Marker("screen %s", req.Screen)
	w.WriteHeader(204)
}
