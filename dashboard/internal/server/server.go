// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package server wires the device API and the dashboard into one HTTP
// server, with security headers, logging, the daily retention job and
// graceful shutdown. It is a trimmed copy of khoj-browser
// server/internal/server for running this module on its own; when merging,
// keep the browser server's file and add the lines marked "Khoj OS" here.
package server

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/roshanasingh4/khoj-os/dashboard/internal/api"
	"github.com/roshanasingh4/khoj-os/dashboard/internal/clientip"
	"github.com/roshanasingh4/khoj-os/dashboard/internal/notify"
	"github.com/roshanasingh4/khoj-os/dashboard/internal/requestsint"
	"github.com/roshanasingh4/khoj-os/dashboard/internal/store"
	"github.com/roshanasingh4/khoj-os/dashboard/internal/web"
)

// App is the assembled server.
type App struct {
	Handler http.Handler
	API     *api.API
	Web     *web.Web
	Store   store.Store
	Log     *slog.Logger
	IP      *clientip.Resolver
	// Khoj OS: the children's requests (requests/).
	Requests *requestsint.Requests
	// Khoj OS: guardian notifications.
	Notify    *notify.Service
	NotifyAPI *api.Notify
}

// New builds the HTTP handler for cfg on st.
func New(cfg Config, st store.Store, log *slog.Logger, version string) (*App, error) {
	ip, err := clientip.New(cfg.TrustedProxies)
	if err != nil {
		return nil, err
	}
	// Khoj OS: guardian notifications. The store is wrapped so linking and
	// unlinking are reported whichever code path does them.
	sender, err := notify.NewSender(cfg.Push)
	if err != nil {
		return nil, err
	}
	svc := notify.New(st, sender, log)
	st = notify.Observe(st, svc)
	a := api.New(st, log, ip.IP)
	w, err := web.New(web.Options{
		Store:         st,
		Log:           log,
		BaseURL:       cfg.BaseURL,
		ClientIP:      ip.IP,
		IsHTTPS:       ip.IsHTTPS,
		SecureCookies: cfg.SecureCookies,
		Version:       version,
	})
	if err != nil {
		return nil, err
	}
	// Khoj OS: the guardian endpoint under /api/ uses the dashboard session.
	a.Session = w.SessionUser
	a.BaseURL = w.PublicURL
	w.Commands = a
	mux := http.NewServeMux()
	a.Register(mux)
	w.Register(mux)
	// Khoj OS: requests from the children's computers (docs/contracts.md "Requests").
	rq, err := requestsint.New(context.Background(), requestsint.Options{Store: st, Log: log, Session: w.SessionUser,
		Notifier: notify.RequestsNotifier{Svc: svc}, ExtraCSS: []string{w.Asset("tokens.css"), w.Asset("requests-aangan.css")}})
	if err != nil {
		return nil, err
	}
	if err := rq.Register(mux); err != nil {
		return nil, err
	}
	na := api.NewNotify(a, svc)
	na.Register(mux)
	web.NewNotify(w, svc).Register(mux)
	app := &App{API: a, Web: w, Store: st, Log: log, IP: ip, Requests: rq, Notify: svc, NotifyAPI: na}
	app.Handler = app.middleware(mux)
	return app, nil
}

// SetClock replaces the clock everywhere; for tests.
func (app *App) SetClock(now func() time.Time) {
	app.API.SetClock(now)
	app.Web.SetClock(now)
	app.Notify.Now = now
	app.NotifyAPI.SetClock(now)
}

// connect-src, manifest-src and worker-src are for the installable
// dashboard: its service worker and the notifications page (same origin).
const csp = "default-src 'none'; script-src 'self'; style-src 'self'; img-src 'self'; " +
	"connect-src 'self'; manifest-src 'self'; worker-src 'self'; " +
	"form-action 'self'; base-uri 'none'; frame-ancestors 'none'"

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (s *statusWriter) WriteHeader(code int) {
	if s.status == 0 {
		s.status = code
	}
	s.ResponseWriter.WriteHeader(code)
}

func (s *statusWriter) Write(b []byte) (int, error) {
	if s.status == 0 {
		s.status = http.StatusOK
	}
	return s.ResponseWriter.Write(b)
}

func (s *statusWriter) Unwrap() http.ResponseWriter { return s.ResponseWriter }

func (app *App) middleware(next http.Handler) http.Handler {
	cop := http.NewCrossOriginProtection()
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		h := w.Header()
		h.Set("Content-Security-Policy", csp)
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Cross-Origin-Opener-Policy", "same-origin")
		h.Set("Cross-Origin-Resource-Policy", "same-origin")
		h.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=(), payment=(), usb=()")
		if app.IP.IsHTTPS(r) {
			h.Set("Strict-Transport-Security", "max-age=31536000")
		}
		sw := &statusWriter{ResponseWriter: w}
		// Browsers' cross-site form posts are refused on dashboard routes
		// (in addition to per-form CSRF tokens). The device API is called
		// by the Khoj browser itself, not by web pages, and uses bearer
		// tokens, so it is exempt.
		if !strings.HasPrefix(r.URL.Path, "/api/") {
			if err := cop.Check(r); err != nil {
				http.Error(sw, "cross-origin request refused", http.StatusForbidden)
				app.logRequest(r, sw.status, start)
				return
			}
		}
		next.ServeHTTP(sw, r)
		app.logRequest(r, sw.status, start)
	})
}

// logRequest logs the route pattern, never the raw path or query, so
// invitation and setup tokens do not reach the log.
func (app *App) logRequest(r *http.Request, status int, start time.Time) {
	route := r.Pattern
	if route == "" {
		route = "unmatched"
	}
	// Computers ask for their claim status every few seconds while a QR
	// code is shown; like health checks, those are logged at debug level.
	lvl := slog.LevelDebug
	if status >= 500 {
		lvl = slog.LevelError
	} else if r.URL.Path != "/healthz" && r.URL.Path != "/api/devices/claim/status" && !strings.HasPrefix(r.URL.Path, "/static/") {
		lvl = slog.LevelInfo
	}
	app.Log.Log(r.Context(), lvl, "request", "method", r.Method, "route", route, "status", status,
		"ms", time.Since(start).Milliseconds())
}

// Retention runs the purge once. The browser server's Purge is not part
// of this module; only the Khoj OS purge runs here.
func Retention(ctx context.Context, st store.Store, log *slog.Logger, now time.Time) error {
	s, err := st.Settings(ctx)
	if err != nil {
		return err
	}
	// Khoj OS: claims and usage.
	claims, usage, err := st.PurgeOSDevices(ctx, now, s.RetentionDays)
	if err != nil {
		return err
	}
	// The audit log is kept for one year, whatever the retention setting.
	audit, err := st.PurgeAudit(ctx, now.Add(-store.AuditRetention))
	if err != nil {
		return err
	}
	// Khoj OS: old notification once-keys.
	once, err := st.PurgeNotify(ctx, now)
	if err != nil {
		return err
	}
	log.Info("retention job finished", "retention_days", s.RetentionDays, "claims_deleted", claims, "os_usage_deleted", usage,
		"audit_deleted", audit, "notify_deleted", once)
	return nil
}

func (app *App) retentionLoop(ctx context.Context) {
	timer := time.NewTimer(time.Minute)
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
			if err := Retention(ctx, app.Store, app.Log, time.Now()); err != nil && ctx.Err() == nil {
				app.Log.Error("retention job failed", "err", err)
			}
			timer.Reset(24 * time.Hour)
		}
	}
}

// requestsLoop expires the children's requests nobody answered in time.
func (app *App) requestsLoop(ctx context.Context) {
	t := time.NewTicker(time.Minute)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			app.Requests.Sweep(ctx)
		}
	}
}

// localURL is where an operator on the server machine can reach it.
func localURL(cfg Config) string {
	if cfg.BaseURL != "" {
		return cfg.BaseURL
	}
	host, port, err := net.SplitHostPort(cfg.Listen)
	if err != nil {
		return "http://localhost:8080"
	}
	if host == "" || host == "0.0.0.0" || host == "::" {
		host = "localhost"
	}
	scheme := "http"
	if cfg.TLS() {
		scheme = "https"
	}
	return scheme + "://" + net.JoinHostPort(host, port)
}

// Run serves until ctx is cancelled, then shuts down gracefully.
func Run(ctx context.Context, cfg Config, st store.Store, log *slog.Logger, version string) error {
	app, err := New(cfg, st, log, version)
	if err != nil {
		return err
	}
	srv := &http.Server{
		Addr:              cfg.Listen,
		Handler:           app.Handler,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       120 * time.Second,
		MaxHeaderBytes:    32 << 10,
		ErrorLog:          slog.NewLogLogger(log.Handler(), slog.LevelWarn),
		TLSConfig:         &tls.Config{MinVersion: tls.VersionTLS12},
	}
	// Khoj OS: end the computers' command long-polls so shutdown is quick.
	srv.RegisterOnShutdown(app.API.Shutdown)
	ln, err := net.Listen("tcp", cfg.Listen)
	if err != nil {
		return err
	}
	jobCtx, stopJobs := context.WithCancel(context.Background())
	defer stopJobs()
	go app.retentionLoop(jobCtx)
	go app.requestsLoop(jobCtx)
	app.Notify.Start(jobCtx)

	errc := make(chan error, 1)
	go func() {
		log.Info("khoj-server listening", "addr", ln.Addr().String(), "tls", cfg.TLS(), "version", version)
		if cfg.TLS() {
			errc <- srv.ServeTLS(ln, cfg.TLSCert, cfg.TLSKey)
		} else {
			errc <- srv.Serve(ln)
		}
	}()
	select {
	case err := <-errc:
		if !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("serve: %w", err)
		}
		return nil
	case <-ctx.Done():
	}
	log.Info("shutting down")
	stopJobs()
	shCtx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	if err := srv.Shutdown(shCtx); err != nil {
		return fmt.Errorf("shutdown: %w", err)
	}
	return nil
}

// Config is the standalone server's configuration (the browser server has
// its own config package).
type Config struct {
	Listen         string
	BaseURL        string
	TrustedProxies string
	SecureCookies  string // "auto", "true" or "false"
	TLSCert        string
	TLSKey         string
	// Khoj OS: Web Push for guardian notifications.
	Push notify.Config
}

// TLS reports whether the server terminates TLS itself.
func (c Config) TLS() bool { return c.TLSCert != "" && c.TLSKey != "" }
