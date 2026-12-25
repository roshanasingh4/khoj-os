// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Command khoj-requests is the Requests system on a Khoj OS computer: the
// child's "Ask" (more time, an app, a website, extra hours on a day), sent
// to the parent dashboard or the school, and carried out through
// khoj-policyd when approved. It listens on 127.0.0.1:8748 only.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
	_ "time/tzdata"

	"github.com/roshanasingh4/khoj-os/requests/device"
)

var version = "dev"

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "khoj-requests:", err)
		os.Exit(1)
	}
}

func run() error {
	listen := flag.String("listen", "127.0.0.1:8748", "loopback address of the local API")
	stateDir := flag.String("state-dir", "/var/lib/khoj-requests", "state directory")
	policydURL := flag.String("policyd", "http://127.0.0.1:8731", "khoj-policyd HTTP API")
	socket := flag.String("policyd-socket", "/run/khoj/policyd.sock", "khoj-policyd admin socket")
	policydState := flag.String("policyd-state", "/var/lib/khoj-policyd", "khoj-policyd state directory (read only; link fallback)")
	catalog := flag.String("catalog", "/usr/share/khoj-os/store/catalog.json", "the Khoj store catalog")
	notifyDir := flag.String("notify-dir", "/run/khoj-notify", "system notices for the shell (empty: none)")
	www := flag.String("www", "", "serve static pages from this folder too (tests)")
	server := flag.String("server", "", "dashboard URL, instead of khoj-policyd's link (tests)")
	tokenFile := flag.String("token-file", "", "device token for -server (tests)")
	pollWait := flag.Int("poll-wait", 25, "long poll wait in seconds")
	showVersion := flag.Bool("version", false, "print the version and exit")
	flag.Parse()
	if *showVersion {
		fmt.Println(version)
		return nil
	}
	host, _, err := net.SplitHostPort(*listen)
	if err != nil || (host != "127.0.0.1" && host != "::1" && host != "localhost") {
		return fmt.Errorf("-listen must be a loopback address, got %q", *listen)
	}
	log := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelInfo}))
	svc, err := device.New(device.Config{
		StateDir: *stateDir, Catalog: *catalog, NotifyDir: *notifyDir, Server: *server, TokenFile: *tokenFile,
		Policyd: device.NewPolicyd(*policydURL, *socket, *policydState), Log: log, PollWait: *pollWait,
	})
	if err != nil {
		return err
	}
	var files http.Handler
	if *www != "" {
		files = http.FileServer(http.Dir(*www))
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	go svc.Run(ctx)
	srv := &http.Server{Addr: *listen, Handler: svc.Handler(files), ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout: 10 * time.Second, WriteTimeout: 30 * time.Second, IdleTimeout: time.Minute, MaxHeaderBytes: 16 << 10}
	errc := make(chan error, 1)
	go func() {
		log.Info("khoj-requests listening", "addr", *listen, "version", version)
		errc <- srv.ListenAndServe()
	}()
	select {
	case err := <-errc:
		if !errors.Is(err, http.ErrServerClosed) {
			return err
		}
	case <-ctx.Done():
	}
	sh, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return srv.Shutdown(sh)
}
