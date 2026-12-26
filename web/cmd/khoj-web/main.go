// Command khoj-web serves the Khoj OS shell, the offline books and the local APIs on 127.0.0.1:8730.
package main

import (
	"context"
	"errors"
	"flag"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	bookstore "github.com/roshanasingh4/khoj-os/web/internal/books"
	"github.com/roshanasingh4/khoj-os/web/internal/server"
	"github.com/roshanasingh4/khoj-os/web/internal/system"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:8730", "listen address (loopback only)")
	www := flag.String("www", "/usr/share/khoj-os/www", "static UI folder")
	books := flag.String("books", "/usr/share/khoj-os/books", "shipped books runtime folder (models, vendor)")
	booksState := flag.String("books-state", "/var/lib/khoj-web/books", "where books got on the device are kept (empty: none)")
	booksManifest := flag.String("books-manifest", "", "NCERT books manifest (default: <books>/books-manifest.json)")
	policyd := flag.String("policyd", "http://127.0.0.1:8731", "khoj-policyd HTTP API")
	lifeSkills := flag.String("life-skills", "http://127.0.0.1:8739", "life skills app, proxied at /life-skills/ (empty: off)")
	a11y := flag.String("a11y", "http://127.0.0.1:8751", "screen reader switch, proxied at /api/a11y/ (empty: off)")
	fleet := flag.String("fleet", "http://127.0.0.1:8764", "fleet agent: /api/fleet/v1/impact, .../impact/practice and .../impact/day only (empty: off)")
	a11yState := flag.String("a11y-state", "/var/lib/khoj-web/a11y.json", "high contrast and large text setting (/api/system/a11y)")
	notifyDir := flag.String("notify-dir", "/run/khoj-notify", "system notices from root services (/api/system/notifications)")
	tts := flag.String("tts", "http://127.0.0.1:8738", "khoj-tts, proxied at /api/tts/ (empty: off)")
	classroom := flag.String("classroom", "http://127.0.0.1:8742", "classroom agent, proxied at /api/classroom/ (empty: off)")
	requestsAPI := flag.String("requests", "http://127.0.0.1:8748", "children's requests (khoj-requests), proxied at /api/requests/ (empty: off)")
	requestsWWW := flag.String("requests-www", "/usr/share/khoj-os/requests/www", "served at /requests/")
	a11yWWW := flag.String("a11y-www", "/usr/share/khoj-os/a11y/www", "served at /a11y/")
	classroomWWW := flag.String("classroom-www", "/usr/share/khoj-os/classroom/www", "served at /classroom/")
	appsDir := flag.String("apps-dir", "/usr/share/khoj-os/apps.d", "launcher entries for the home")
	noSystem := flag.Bool("no-system", false, "answer /api/system/* with 503 (for tests)")
	alsaCard := flag.String("alsa-card", "0", "ALSA card for the volume control")
	flag.Parse()
	logger := log.New(os.Stderr, "", 0)

	host, _, err := net.SplitHostPort(*addr)
	if err != nil {
		logger.Fatalf("bad -addr: %v", err)
	}
	if ip := net.ParseIP(host); host != "localhost" && (ip == nil || !ip.IsLoopback()) {
		logger.Fatalf("-addr must be a loopback address, got %q", *addr)
	}
	pu, err := url.Parse(*policyd)
	if err != nil || pu.Scheme != "http" || pu.Host == "" {
		logger.Fatalf("bad -policyd URL %q", *policyd)
	}
	cfg := server.Config{WWW: *www, Books: *books, Policyd: pu, AppsDir: *appsDir, Logger: logger, A11yState: *a11yState,
		NotifyDir: *notifyDir}
	for _, p := range []struct {
		prefix, target string
		strip          bool
		only           []string
	}{{"/api/a11y", *a11y, true, nil}, {"/api/classroom", *classroom, false, nil}, {"/api/requests", *requestsAPI, false, nil},
		{"/api/tts", *tts, true, nil},
		{"/api/fleet", *fleet, true, []string{"GET /v1/impact", "POST /v1/impact/practice", "POST /v1/impact/day"}}} {
		if p.target == "" {
			continue
		}
		u, err := url.Parse(p.target)
		if err != nil || u.Scheme != "http" || u.Host == "" {
			logger.Fatalf("bad URL for %s: %q", p.prefix, p.target)
		}
		cfg.Proxies = append(cfg.Proxies, server.Proxy{Prefix: p.prefix, Target: u, Strip: p.strip, Only: p.only})
	}
	cfg.Mounts = []server.Mount{{Prefix: "/a11y", Dir: *a11yWWW}, {Prefix: "/classroom", Dir: *classroomWWW},
		{Prefix: "/requests", Dir: *requestsWWW}}
	if *lifeSkills != "" {
		lu, err := url.Parse(*lifeSkills)
		if err != nil || lu.Scheme != "http" || lu.Host == "" {
			logger.Fatalf("bad -life-skills URL %q", *lifeSkills)
		}
		cfg.LifeSkills = lu
	}
	if *booksState != "" {
		mpath := *booksManifest
		if mpath == "" {
			mpath = filepath.Join(*books, "books-manifest.json")
		}
		if m, err := bookstore.LoadManifest(mpath); err != nil {
			logger.Printf("books: no manifest (%v); getting books is off", err)
		} else if st, err := bookstore.NewStore(m, *booksState); err != nil {
			logger.Printf("books: %v; getting books is off", err)
		} else {
			st.Log = logger
			cfg.BooksState, cfg.BookStore = *booksState, st
		}
	}
	if !*noSystem {
		l := system.NewLinux()
		l.AlsaCard = *alsaCard
		// The student's PipeWire volume through policyd; the card mixer when policyd has no /v1/volume yet.
		l.Session = &system.PolicydVolume{Base: pu}
		cfg.System = l
	}
	h, err := server.New(cfg)
	if err != nil {
		logger.Fatal(err)
	}
	defer h.Close()

	srv := &http.Server{
		Addr:              *addr,
		Handler:           h,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		IdleTimeout:       120 * time.Second,
		MaxHeaderBytes:    64 << 10,
		ErrorLog:          logger,
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	go func() {
		<-ctx.Done()
		sctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = srv.Shutdown(sctx)
	}()
	logger.Printf("khoj-web listening on http://%s", *addr)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		logger.Fatal(err)
	}
}
