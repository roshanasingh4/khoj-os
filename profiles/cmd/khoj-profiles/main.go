// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Command khoj-profiles keeps the family profiles of a shared Khoj OS
// computer, serves the profile picker and the Parent corner on
// 127.0.0.1:8740, and runs the kiosk as the chosen profile's Linux user.
//
//	khoj-profiles [flags]                 run the daemon
//	khoj-profiles ctl METHOD PATH [JSON]  call the admin socket (root)
package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"os/signal"
	"path"
	"path/filepath"
	"strings"
	"syscall"
	"time"
	_ "time/tzdata"

	"github.com/roshanasingh4/khoj-os/profiles/internal/daemon"
	"github.com/roshanasingh4/khoj-os/profiles/internal/policyd"
	"github.com/roshanasingh4/khoj-os/profiles/internal/system"
)

var version = "dev"

func main() {
	if len(os.Args) > 1 && os.Args[1] == "ctl" {
		os.Exit(ctl(os.Args[2:]))
	}
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "khoj-profiles:", err)
		os.Exit(1)
	}
}

func run() error {
	listen := flag.String("listen", "127.0.0.1:8740", "loopback address for the API and the UI")
	socket := flag.String("socket", "/run/khoj/profiles.sock", "admin unix socket (root only)")
	stateDir := flag.String("state-dir", "/var/lib/khoj-profiles", "state directory")
	runDir := flag.String("run-dir", "/run/khoj", "runtime directory (profile.json)")
	ui := flag.String("ui", "/usr/share/khoj-os/profiles", "the profiles UI")
	www := flag.String("www", "/usr/share/khoj-os/www", "khoj-web's files (for /shared/)")
	policydURL := flag.String("policyd", "http://127.0.0.1:8731", "khoj-policyd")
	webURL := flag.String("web", "http://127.0.0.1:8730", "khoj-web")
	ttsURL := flag.String("tts", "http://127.0.0.1:8738", "khoj-tts (read-aloud)")
	tz := flag.String("tz", "", "time zone (default: the system's, else Asia/Kolkata)")
	dryRun := flag.Bool("dry-run", false, "do not create users or touch the kiosk; log instead")
	showVersion := flag.Bool("version", false, "print the version and exit")
	flag.Parse()
	if *showVersion {
		fmt.Println(version)
		return nil
	}
	log := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelInfo}))
	host, port, err := net.SplitHostPort(*listen)
	if err != nil || (host != "127.0.0.1" && host != "::1" && host != "localhost") {
		return fmt.Errorf("-listen must be a loopback address, got %q", *listen)
	}
	loc := time.Local
	if *tz != "" {
		if loc, err = time.LoadLocation(*tz); err != nil {
			return err
		}
	} else if os.Getenv("TZ") == "" {
		if _, err := os.Stat("/etc/localtime"); err != nil {
			loc, _ = time.LoadLocation("Asia/Kolkata")
		}
	}
	if err := os.MkdirAll(*stateDir, 0o700); err != nil {
		return err
	}
	var sys system.System = &system.Linux{Root: "/", Log: log}
	if *dryRun {
		dry := system.NewDry(log)
		// KHOJ_DRY_DESKTOP=1 pretends the image has the desktop session (for the UI screenshots).
		dry.Desktop = sys.HasDesktop() || os.Getenv("KHOJ_DRY_DESKTOP") == "1"
		sys = dry
	}
	self := "http://127.0.0.1:" + port
	d := daemon.New(daemon.Config{
		StatePath: filepath.Join(*stateDir, "state.json"), RunDir: *runDir, Policyd: policyd.New(*policydURL),
		System: sys, Location: loc, Log: log, PickerURL: self + "/", ParentURL: self + "/parent/",
		HomeURL: *webURL + "/", SwitchDelay: 300 * time.Millisecond,
	})
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	ln, err := net.Listen("tcp", *listen)
	if err != nil {
		return err
	}
	srv := &http.Server{Handler: newFront(d.Handler(false), *ui, *www, *policydURL, *webURL, *ttsURL, port, log),
		ReadHeaderTimeout: 10 * time.Second, IdleTimeout: 2 * time.Minute}
	go srv.Serve(ln)

	if *socket != "" {
		os.MkdirAll(filepath.Dir(*socket), 0o755)
		os.Remove(*socket)
		old := syscall.Umask(0o077)
		sl, err := net.Listen("unix", *socket)
		syscall.Umask(old)
		if err != nil {
			log.Warn("admin socket not available", "err", err)
		} else {
			os.Chmod(*socket, 0o600)
			go (&http.Server{Handler: d.Handler(true), ReadHeaderTimeout: 10 * time.Second}).Serve(sl)
		}
	}

	d.Start(ctx)
	notify("READY=1")
	log.Info("khoj-profiles ready", "listen", *listen, "version", version, "dry_run", *dryRun)
	d.Run(ctx)
	sctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	srv.Shutdown(sctx)
	return nil
}

// notify tells systemd (Type=notify) the daemon is ready.
func notify(state string) {
	sock := os.Getenv("NOTIFY_SOCKET")
	if sock == "" {
		return
	}
	if strings.HasPrefix(sock, "@") {
		sock = "\x00" + sock[1:]
	}
	c, err := net.DialUnix("unixgram", nil, &net.UnixAddr{Name: sock, Net: "unixgram"})
	if err != nil {
		return
	}
	defer c.Close()
	c.Write([]byte(state))
}

// The security policy of every page, the same as khoj-web's (docs/contracts.md).
const csp = "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; " +
	"img-src 'self' data: blob:; font-src 'self' data:; connect-src 'self'; worker-src 'self'; " +
	"media-src 'self' blob:; frame-src 'self'; object-src 'none'; base-uri 'self'; form-action 'self'; frame-ancestors 'self'"

type front struct {
	api     http.Handler
	ui, www string
	pol     *httputil.ReverseProxy
	web     *httputil.ReverseProxy
	tts     *httputil.ReverseProxy
	port    string
}

// webShared reports whether p is one of the paths every Khoj page loads from khoj-web through the shared runtime
// (khoj-os.js): the classroom hook (the teacher's lock and pushed pages on lab PCs) and the screen reader, with
// their APIs. They are forwarded to khoj-web, which serves them or proxies them on.
func webShared(p string) bool {
	for _, pre := range []string{"/classroom/", "/api/classroom/", "/a11y/", "/api/a11y/"} {
		if strings.HasPrefix(p, pre) {
			return true
		}
	}
	return false
}

func proxyTo(target, strip string, log *slog.Logger) *httputil.ReverseProxy {
	u, _ := url.Parse(target)
	return &httputil.ReverseProxy{
		FlushInterval: -1, // server-sent events (the classroom's) pass through at once
		Rewrite: func(r *httputil.ProxyRequest) {
			r.SetURL(u)
			r.Out.URL.Path = strings.TrimPrefix(r.In.URL.Path, strip)
			r.Out.URL.RawPath = ""
			r.Out.Host = u.Host
			// The front already checked that writes come from our own pages; the
			// target then sees a local tool, as for khoj-web's own proxy.
			r.Out.Header.Del("Origin")
			r.Out.Header.Del("Referer")
			r.Out.Header.Del("Sec-Fetch-Site")
			r.Out.Header.Del("Cookie")
		},
		ErrorHandler: func(w http.ResponseWriter, r *http.Request, err error) {
			log.Warn("proxy", "path", r.URL.Path, "err", err)
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadGateway)
			io.WriteString(w, `{"error":"unavailable"}`)
		},
	}
}

func newFront(api http.Handler, ui, www, pol, web, tts, port string, log *slog.Logger) http.Handler {
	return &front{api: api, ui: ui, www: www, port: port,
		pol: proxyTo(pol, "/api/policyd", log), web: proxyTo(web, "", log), tts: proxyTo(tts, "/api/tts", log)}
}

func loopbackHost(h string) bool {
	if hh, _, err := net.SplitHostPort(h); err == nil {
		h = hh
	}
	h = strings.TrimSuffix(strings.Trim(h, "[]"), ".")
	return h == "127.0.0.1" || h == "localhost" || h == "::1"
}

// okOrigin: writes must come from our own pages, or from khoj-web's pages
// (when khoj-web proxies /api/profiles/), or from a local tool (no Origin).
func (f *front) okOrigin(r *http.Request) bool {
	o := r.Header.Get("Origin")
	if o == "" {
		sfs := r.Header.Get("Sec-Fetch-Site")
		return sfs == "" || sfs == "same-origin" || sfs == "none"
	}
	u, err := url.Parse(o)
	if err != nil || u.Scheme != "http" || !loopbackHost(u.Host) {
		return false
	}
	_, p, _ := net.SplitHostPort(u.Host)
	return p == f.port || p == "8730"
}

func (f *front) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h := w.Header()
	h.Set("Content-Security-Policy", csp)
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Referrer-Policy", "no-referrer")
	h.Set("X-Frame-Options", "SAMEORIGIN")
	h.Set("Cross-Origin-Opener-Policy", "same-origin")
	h.Set("Cross-Origin-Resource-Policy", "same-origin")
	h.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=(), payment=(), usb=()")
	if !loopbackHost(r.Host) {
		http.Error(w, "Misdirected request", http.StatusMisdirectedRequest)
		return
	}
	if r.Method != http.MethodGet && r.Method != http.MethodHead && !f.okOrigin(r) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusForbidden)
		io.WriteString(w, `{"error":"forbidden_origin"}`)
		return
	}
	p := r.URL.Path
	switch {
	case strings.HasPrefix(p, "/v1/"):
		f.api.ServeHTTP(w, r)
	case strings.HasPrefix(p, "/api/profiles/"):
		r2 := r.Clone(r.Context())
		r2.URL.Path = strings.TrimPrefix(p, "/api/profiles")
		f.api.ServeHTTP(w, r2)
	case strings.HasPrefix(p, "/api/policyd/"):
		f.pol.ServeHTTP(w, r)
	case strings.HasPrefix(p, "/api/system/"), webShared(p):
		f.web.ServeHTTP(w, r)
	case strings.HasPrefix(p, "/api/tts/"):
		f.tts.ServeHTTP(w, r)
	case strings.HasPrefix(p, "/api/"):
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		io.WriteString(w, `{"error":"not_found"}`)
	case r.Method != http.MethodGet && r.Method != http.MethodHead:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	case strings.HasPrefix(p, "/reader-mode/"):
		// The reading layer (contrast and text size) from khoj-web's folder, as khoj-web serves it. Every page imports
		// theme.js through the shared runtime: without the reading layer it is an empty module.
		if st, err := os.Stat(filepath.Join(f.www, "reader-mode", "theme.js")); path.Clean(p) == "/reader-mode/theme.js" &&
			(err != nil || !st.Mode().IsRegular()) {
			w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
			w.Header().Set("Cache-Control", "no-cache")
			io.WriteString(w, "// The reading layer is not installed.\nexport {};\n")
			return
		}
		serveFile(w, r, f.www, p)
	case strings.HasPrefix(p, "/shared/"):
		serveFile(w, r, f.www, p)
	default:
		serveFile(w, r, f.ui, p)
	}
}

var types = map[string]string{
	".html": "text/html; charset=utf-8", ".css": "text/css; charset=utf-8", ".js": "text/javascript; charset=utf-8",
	".svg": "image/svg+xml", ".wav": "audio/wav", ".png": "image/png", ".json": "application/json", ".woff2": "font/woff2",
}

func serveFile(w http.ResponseWriter, r *http.Request, root, p string) {
	clean := path.Clean("/" + p)
	if strings.HasSuffix(p, "/") {
		clean += "/index.html"
	}
	if strings.Contains(clean, "/.") {
		http.NotFound(w, r)
		return
	}
	full := filepath.Join(root, filepath.FromSlash(clean))
	fi, err := os.Stat(full)
	if err == nil && fi.IsDir() {
		http.Redirect(w, r, clean+"/", http.StatusFound)
		return
	}
	if err != nil {
		// Extensionless page paths (/switch) map to .html files.
		if path.Ext(clean) == "" {
			if fi2, err2 := os.Stat(full + ".html"); err2 == nil && !fi2.IsDir() {
				full, clean = full+".html", clean+".html"
				err = nil
			}
		}
		if err != nil {
			http.NotFound(w, r)
			return
		}
	}
	f, err := os.Open(full)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer f.Close()
	if ct, ok := types[path.Ext(clean)]; ok {
		w.Header().Set("Content-Type", ct)
	}
	w.Header().Set("Cache-Control", "no-cache")
	st, _ := f.Stat()
	http.ServeContent(w, r, "", st.ModTime(), f)
}

// ctl calls the admin socket: khoj-profiles ctl METHOD PATH [JSON].
func ctl(args []string) int {
	if len(args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: khoj-profiles ctl METHOD PATH [JSON]")
		return 2
	}
	sock := os.Getenv("KHOJ_PROFILES_SOCKET")
	if sock == "" {
		sock = "/run/khoj/profiles.sock"
	}
	c := &http.Client{Timeout: 60 * time.Second, Transport: &http.Transport{
		DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
			return (&net.Dialer{}).DialContext(ctx, "unix", sock)
		}}}
	var body io.Reader
	if len(args) > 2 {
		body = strings.NewReader(args[2])
	}
	req, err := http.NewRequest(strings.ToUpper(args[0]), "http://localhost"+args[1], body)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 2
	}
	req.Header.Set("Content-Type", "application/json")
	res, err := c.Do(req)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	defer res.Body.Close()
	io.Copy(os.Stdout, res.Body)
	fmt.Println()
	if res.StatusCode >= 400 {
		return 1
	}
	return 0
}
