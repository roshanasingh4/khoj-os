// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Command khoj-school is the school dashboard: staff, classes, labs,
// computers, rules, exams, updates and reports for one school or many.
//
// Online (many schools on one server, behind an HTTPS proxy):
//
//	khoj-school -listen 127.0.0.1:8753 -base-url https://school.example.org -trust-proxy -allow-signup
//
// On the school hub (one school, LAN pairing over mDNS):
//
//	khoj-school -hub -listen :8753 -db /var/lib/khoj-school/school.db
//
// With -demo FILE it fills an empty database with a made-up school for
// screenshots and tests (KHOJ_DEMO_EMAIL and KHOJ_DEMO_PASSWORD) and
// writes the addresses the screenshots need to FILE.
package main

import (
	"context"
	"encoding/base64"
	"errors"
	"flag"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
	_ "time/tzdata" // the school's zone, also on images without zoneinfo

	"github.com/roshanasingh4/khoj-os/school/internal/auth"
	"github.com/roshanasingh4/khoj-os/school/internal/integrations"
	"github.com/roshanasingh4/khoj-os/school/internal/mdns"
	"github.com/roshanasingh4/khoj-os/school/internal/store"
	"github.com/roshanasingh4/khoj-os/school/internal/web"
)

var version = "dev"

func env(name, def string) string {
	if v := os.Getenv(name); v != "" {
		return v
	}
	return def
}

func main() {
	var cfg web.Config
	listen := flag.String("listen", env("KHOJ_SCHOOL_LISTEN", "127.0.0.1:8753"), "address to listen on")
	dbPath := flag.String("db", env("KHOJ_SCHOOL_DB", "khoj-school.db"), "SQLite database file")
	keyPath := flag.String("key", env("KHOJ_SCHOOL_KEY", ""), "signing key file (default: next to the database)")
	flag.StringVar(&cfg.BaseURL, "base-url", env("KHOJ_SCHOOL_URL", ""), "public URL (default: from each request)")
	flag.BoolVar(&cfg.TrustProxy, "trust-proxy", false, "take the client address from X-Forwarded-For (behind a proxy only)")
	flag.BoolVar(&cfg.AllowSignup, "allow-signup", false, "let anyone add a new school (online servers)")
	flag.BoolVar(&cfg.Hub, "hub", false, "this runs on a school hub: allow LAN pairing")
	noMDNS := flag.Bool("no-mdns", false, "with -hub, do not advertise on the LAN")
	flag.StringVar(&cfg.ClassroomURL, "classroom-url", env("KHOJ_CLASSROOM_URL", "http://127.0.0.1:8745/"), "the classroom console the teacher view opens")
	flag.StringVar(&cfg.ImpactURL, "impact-url", env("KHOJ_IMPACT_URL", ""), "khoj-impact's read-only API, proxied under /api/impact/v1/")
	flag.StringVar(&cfg.ImpactWWW, "impact-www", env("KHOJ_IMPACT_WWW", ""), "impact's report page files, served at /impact/")
	flag.StringVar(&cfg.ImpactConfig, "impact-config", env("KHOJ_IMPACT_CONFIG", ""), "where the school's impact opt-in is written (a hub: see khoj-school.tmpfiles)")
	fleetURL := flag.String("fleet-url", env("KHOJ_FLEET_URL", ""), "fleet/ API base URL")
	examURL := flag.String("exam-url", env("KHOJ_EXAM_URL", ""), "exam/ API base URL")
	updatesURL := flag.String("updates-url", env("KHOJ_UPDATES_URL", ""), "update site base URL (latest.txt)")
	smtpAddr := flag.String("smtp", env("KHOJ_SMTP_ADDR", ""), "mail server host:port for sign-in emails")
	smtpFrom := flag.String("smtp-from", env("KHOJ_SMTP_FROM", ""), "From address for sign-in emails")
	mailDir := flag.String("mail-dir", env("KHOJ_MAIL_DIR", ""), "write sign-in emails to files here instead of sending")
	demo := flag.String("demo", "", "fill an empty database with a demo school and write its addresses here")
	fast := flag.Bool("fast-hash", false, "cheap password hashing (tests only)")
	showVersion := flag.Bool("version", false, "print the version")
	flag.Parse()
	if *showVersion {
		os.Stdout.WriteString(version + "\n")
		return
	}
	cfg.Version = version
	cfg.Secure = strings.HasPrefix(cfg.BaseURL, "https://")
	if *fast {
		auth.Fast()
	}

	st, err := store.Open(*dbPath)
	if err != nil {
		log.Fatalf("open database: %v", err)
	}
	defer st.Close()
	if *keyPath == "" {
		*keyPath = filepath.Join(filepath.Dir(*dbPath), "school-key")
	}
	key, err := auth.LoadKey(*keyPath)
	if err != nil {
		log.Fatalf("signing key: %v", err)
	}
	srv, err := web.New(cfg, st, key)
	if err != nil {
		log.Fatalf("templates: %v", err)
	}
	srv.Fleet = integrations.NewFleet(*fleetURL, os.Getenv("KHOJ_FLEET_TOKEN"))
	srv.Exam = integrations.NewExam(*examURL, os.Getenv("KHOJ_EXAM_TOKEN"))
	srv.Updates = integrations.NewUpdates(*updatesURL)
	switch {
	case *mailDir != "":
		if err := os.MkdirAll(*mailDir, 0o700); err != nil {
			log.Fatalf("mail dir: %v", err)
		}
		srv.Mail = web.Dir{Path: *mailDir}
	case *smtpAddr != "":
		srv.Mail = web.SMTP{Addr: *smtpAddr, User: os.Getenv("KHOJ_SMTP_USER"), Password: os.Getenv("KHOJ_SMTP_PASSWORD"), From: *smtpFrom}
	}

	if *demo != "" {
		base := cfg.BaseURL
		if base == "" {
			base = "http://" + *listen
		}
		if err := seedDemo(st, key, base, *demo); err != nil {
			log.Fatalf("demo: %v", err)
		}
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go purge(ctx, st)
	if cfg.Hub && !*noMDNS {
		go advertise(ctx, st, *listen, base64.StdEncoding.EncodeToString(key.Public))
	}

	hs := &http.Server{Addr: *listen, Handler: srv.Handler(), ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout: 60 * time.Second, WriteTimeout: 60 * time.Second, IdleTimeout: 120 * time.Second, MaxHeaderBytes: 64 << 10}
	go func() {
		<-ctx.Done()
		c, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		hs.Shutdown(c)
	}()
	log.Printf("khoj-school %s listening on %s", version, *listen)
	if err := hs.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}

// purge drops expired sessions and old usage once an hour.
func purge(ctx context.Context, st *store.Store) {
	t := time.NewTicker(time.Hour)
	defer t.Stop()
	for {
		if err := st.Purge(400); err != nil {
			log.Printf("purge: %v", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

// advertise announces the dashboard on the LAN as _khoj-school._tcp, with
// pairing=1 while any lab's pairing window is open.
func advertise(ctx context.Context, st *store.Store, listen, schoolKey string) {
	_, portStr, _ := net.SplitHostPort(listen)
	port, _ := strconv.Atoi(portStr)
	host, _ := os.Hostname()
	host = strings.Split(host, ".")[0]
	inst := func() mdns.Instance {
		name := "Khoj school"
		if n, _ := st.CountUsers(); n > 0 {
			if o, err := st.Org(1); err == nil {
				name = o.Name
			}
		}
		txt := map[string]string{"v": "1", "name": name, "path": "/", "key": schoolKey}
		if open, _ := st.OpenPairingLabs(0); len(open) > 0 {
			txt["pairing"] = "1"
		}
		return mdns.Instance{Name: name + " (" + host + ")", Host: host, IP: outboundIP(), Port: port, TXT: txt}
	}
	r, err := mdns.NewResponder(inst())
	if err != nil {
		log.Printf("mdns: %v (LAN pairing needs multicast)", err)
		return
	}
	go r.Run(ctx)
	t := time.NewTicker(15 * time.Second)
	defer t.Stop()
	last := ""
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			in := inst()
			if k := in.Name + in.TXT["pairing"] + in.IP.String(); k != last {
				last = k
				r.Update(in)
			}
		}
	}
}

// outboundIP is the LAN address (no packet is sent).
func outboundIP() net.IP {
	c, err := net.Dial("udp4", "192.0.2.1:9")
	if err != nil {
		return net.IPv4(127, 0, 0, 1)
	}
	defer c.Close()
	return c.LocalAddr().(*net.UDPAddr).IP
}
