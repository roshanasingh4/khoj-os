// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Command khoj-fleet-collect gathers the lab computers' signed records on
// the school's hub and sends them on to the district.
//
//	khoj-fleet-collect run              the daemon (systemd runs it)
//	khoj-fleet-collect export -o FILE   write the signed bundle (.khojfleet)
//	khoj-fleet-collect pdf -o FILE      write the report PDF, bundle inside
//	khoj-fleet-collect qr -o DIR        write the QR code sequence as PNGs
//	khoj-fleet-collect upload           send new records to the server now
package main

import (
	"context"
	"crypto/ed25519"
	"errors"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/roshanasingh4/khoj-os/fleet/internal/agent"
	"github.com/roshanasingh4/khoj-os/fleet/internal/beacon"
	"github.com/roshanasingh4/khoj-os/fleet/internal/collector"
	"github.com/roshanasingh4/khoj-os/fleet/internal/keys"
	"github.com/roshanasingh4/khoj-os/fleet/internal/qrseq"
	"github.com/roshanasingh4/khoj-os/fleet/internal/record"
	"github.com/roshanasingh4/khoj-os/fleet/internal/report"
)

var version = "dev"

var confFiles = []string{"/usr/lib/khoj-os/fleet/fleet.conf", "/etc/khoj/fleet.conf"}

type common struct {
	dir, conf string
}

func (c *common) flags(fs *flag.FlagSet) {
	fs.StringVar(&c.dir, "dir", "/var/lib/khoj-fleet-collect", "state directory")
	fs.StringVar(&c.conf, "config", "", "config file (default: the system files)")
}

func (c *common) open() (*collector.Collector, agent.Config, error) {
	files := confFiles
	if c.conf != "" {
		files = []string{c.conf}
	}
	conf := agent.LoadConfig(files...)
	if conf.Seat == "" {
		conf.Seat, _ = os.Hostname()
	}
	key, created, err := keys.LoadOrCreate(filepath.Join(c.dir, "collector.key"))
	if err != nil {
		return nil, conf, err
	}
	loc, err := time.LoadLocation(conf.TZ)
	if err != nil {
		loc = time.FixedZone("IST", 5*3600+1800)
	}
	col := &collector.Collector{Dir: c.dir, Key: key, Loc: loc, Seat: conf.Seat, Log: log.New(os.Stderr, "", 0),
		School: record.School{Code: conf.School, Name: conf.SchoolName, District: conf.District, Block: conf.Block}}
	if d, ok := col.District(); ok && col.School.Code == "" {
		col.School.Code, col.School.Name = d.School, d.Name // joined from the hub's page
	}
	if col.School.Name == "" {
		col.School.Name = col.School.Code
	}
	if created {
		log.Printf("made the hub's key: %s", record.Fingerprint(record.DeviceID(key.Public().(ed25519.PublicKey))))
	}
	return col, conf, col.Load()
}

func main() {
	log.SetFlags(0)
	if len(os.Args) < 2 {
		usage()
	}
	cmd, args := os.Args[1], os.Args[2:]
	var err error
	switch cmd {
	case "run":
		err = run(args)
	case "export":
		err = export(args)
	case "pdf":
		err = pdfCmd(args)
	case "qr":
		err = qrCmd(args)
	case "upload":
		err = upload(args)
	case "version", "-v", "--version":
		fmt.Println(version)
	default:
		usage()
	}
	if err != nil {
		log.Fatalf("khoj-fleet-collect %s: %v", cmd, err)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, `usage: khoj-fleet-collect run|export|pdf|qr|upload [flags]
Run "khoj-fleet-collect <command> -h" for a command's flags.`)
	os.Exit(2)
}

func token(conf agent.Config) string {
	b, err := os.ReadFile(conf.TokenFile)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}

func run(args []string) error {
	var c common
	fs := flag.NewFlagSet("run", flag.ExitOnError)
	c.flags(fs)
	lan := fs.String("lan", ":8762", "address lab computers send to")
	page := fs.String("page", "127.0.0.1:8763", "loopback address of the teacher's page")
	announce := fs.Bool("announce", true, "announce the collector on the LAN")
	uploadEvery := fs.Duration("upload-every", 6*time.Hour, "how often to try the district server")
	mounts := fs.String("mounts", "/proc/self/mounts", "mount table, to find USB sticks")
	deny := fs.String("deny", "10.42.0.0/24", "comma-separated networks to refuse (hub mode's phone network)")
	impactConf := fs.String("impact-config", "/etc/khoj/impact.json", "impact's config; it exists once the school opts in")
	inbox := fs.String("impact-inbox", "", "impact's inbox folder for impact day records (off if empty or missing)")
	_ = fs.Parse(args)
	col, conf, err := c.open()
	if err != nil {
		return err
	}
	if *inbox != "" {
		if st, err := os.Stat(*inbox); err == nil && st.IsDir() {
			col.ImpactInbox, col.ImpactConfig = *inbox, *impactConf
		} else {
			log.Printf("no impact inbox at %s; impact records are refused", *inbox)
		}
	}
	for _, d := range strings.Split(*deny, ",") {
		if d = strings.TrimSpace(d); d == "" {
			continue
		}
		_, n, err := net.ParseCIDR(d)
		if err != nil {
			return fmt.Errorf("-deny %s: %w", d, err)
		}
		col.Deny = append(col.Deny, n)
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer stop()

	serve := func(addr string, h http.Handler, name string) (*http.Server, error) {
		ln, err := net.Listen("tcp", addr)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		srv := &http.Server{Handler: h, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 30 * time.Second,
			WriteTimeout: 2 * time.Minute, MaxHeaderBytes: 16 << 10}
		go func() {
			if err := srv.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
				log.Printf("%s: %v", name, err)
			}
		}()
		log.Printf("%s on %s", name, ln.Addr())
		return srv, nil
	}
	lanSrv, err := serve(*lan, col.LAN(), "lab API")
	if err != nil {
		return err
	}
	pg := &collector.Page{C: col, Server: conf.Server, Token: func() string { return token(conf) }, Mounts: *mounts, Version: version}
	pageSrv, err := serve(*page, pg.Handler(), "teacher page")
	if err != nil {
		return err
	}
	if *announce {
		_, port, _ := net.SplitHostPort(*lan)
		var p int
		fmt.Sscan(port, &p)
		if p == 0 {
			p = 8762
		}
		go func() {
			if err := beacon.Announce(ctx, p, 30*time.Second); err != nil {
				log.Printf("announcing: %v", err)
			}
		}()
	}
	up := func() {
		server, tok := col.Target(conf.Server, token(conf))
		if server == "" {
			return
		}
		if tok == "" {
			log.Printf("no upload token in %s", conf.TokenFile)
			return
		}
		uctx, cancel := context.WithTimeout(ctx, 5*time.Minute)
		defer cancel()
		if st, err := col.Upload(uctx, server, tok); err != nil {
			log.Printf("upload: %v", err)
		} else {
			log.Printf("uploaded %d new records", st.New)
		}
	}
	first := time.NewTimer(5 * time.Minute)
	t := time.NewTicker(*uploadEvery)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			sctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			_ = lanSrv.Shutdown(sctx)
			_ = pageSrv.Shutdown(sctx)
			cancel()
			return nil
		case <-first.C:
			go up()
		case <-t.C:
			go up()
		}
	}
}

func outFlag(fs *flag.FlagSet) *string { return fs.String("o", "", "output path (required)") }

func export(args []string) error {
	var c common
	fs := flag.NewFlagSet("export", flag.ExitOnError)
	c.flags(fs)
	out := outFlag(fs)
	since := fs.String("since", "", "only day records from this date, YYYY-MM-DD")
	_ = fs.Parse(args)
	if *out == "" {
		return errors.New("-o is required")
	}
	col, _, err := c.open()
	if err != nil {
		return err
	}
	data, _, n, err := col.Bundle(*since, nil)
	if err != nil {
		return err
	}
	if err := os.WriteFile(*out, data, 0o644); err != nil {
		return err
	}
	fmt.Printf("wrote %s: %d records, %d bytes\n", *out, n, len(data))
	return nil
}

func pdfCmd(args []string) error {
	var c common
	fs := flag.NewFlagSet("pdf", flag.ExitOnError)
	c.flags(fs)
	out := outFlag(fs)
	days := fs.Int("days", 30, "days the report covers")
	_ = fs.Parse(args)
	if *out == "" {
		return errors.New("-o is required")
	}
	col, _, err := c.open()
	if err != nil {
		return err
	}
	data, _, err := col.Report(*days)
	if err != nil {
		return err
	}
	if err := os.WriteFile(*out, data, 0o644); err != nil {
		return err
	}
	fmt.Printf("wrote %s: %d bytes\n", *out, len(data))
	return nil
}

func qrCmd(args []string) error {
	var c common
	fs := flag.NewFlagSet("qr", flag.ExitOnError)
	c.flags(fs)
	out := fs.String("o", "", "output directory for PNGs (required)")
	days := fs.Int("days", 7, "days of records to include")
	sheet := fs.String("sheet", "", "also write printable sheets to this PDF")
	_ = fs.Parse(args)
	if *out == "" {
		return errors.New("-o is required")
	}
	col, _, err := c.open()
	if err != nil {
		return err
	}
	frames, err := col.QRFrames(*days)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(*out, 0o755); err != nil {
		return err
	}
	for i, f := range frames {
		png, err := qrseq.PNG(f, 4)
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(*out, fmt.Sprintf("qr-%03d.png", i+1)), png, 0o644); err != nil {
			return err
		}
	}
	if *sheet != "" {
		data, err := report.QRSheets("Khoj lab report QR codes: "+col.School.Name, time.Now(), frames)
		if err != nil {
			return err
		}
		if err := os.WriteFile(*sheet, data, 0o644); err != nil {
			return err
		}
	}
	fmt.Printf("wrote %d QR codes to %s\n", len(frames), *out)
	return nil
}

func upload(args []string) error {
	var c common
	fs := flag.NewFlagSet("upload", flag.ExitOnError)
	c.flags(fs)
	server := fs.String("server", "", "server URL (default: SERVER in the config)")
	tokenFile := fs.String("token-file", "", "token file (default: TOKEN_FILE in the config)")
	_ = fs.Parse(args)
	col, conf, err := c.open()
	if err != nil {
		return err
	}
	if *server != "" {
		conf.Server = strings.TrimRight(*server, "/")
	}
	if *tokenFile != "" {
		conf.TokenFile = *tokenFile
	}
	if conf.Server == "" {
		return errors.New("no server set (SERVER in fleet.conf, or -server)")
	}
	tok := token(conf)
	if tok == "" {
		return fmt.Errorf("no token in %s", conf.TokenFile)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	st, err := col.Upload(ctx, conf.Server, tok)
	if err != nil {
		return err
	}
	fmt.Printf("uploaded %d new records to %s\n", st.New, conf.Server)
	return nil
}
