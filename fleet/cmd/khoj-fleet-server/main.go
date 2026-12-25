// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Command khoj-fleet-server is the optional district or NGO server. It
// checks every record it receives and shows each school's lab as working,
// needing attention or not working, with exports for funders.
//
//	khoj-fleet-server serve                 run the web app
//	khoj-fleet-server user NAME             add a user or set a password (read from stdin)
//	khoj-fleet-server school add -code ...  add a school; prints its upload token
//	khoj-fleet-server import FILE...        import .khojfleet or PDF files
package main

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/roshanasingh4/khoj-os/fleet/internal/pdf"
	"github.com/roshanasingh4/khoj-os/fleet/internal/server"
)

var version = "dev"

func main() {
	log.SetFlags(0)
	if len(os.Args) < 2 {
		usage()
	}
	cmd, args := os.Args[1], os.Args[2:]
	var err error
	switch cmd {
	case "serve":
		err = serve(args)
	case "user":
		err = user(args)
	case "school":
		err = school(args)
	case "import":
		err = importCmd(args)
	case "version", "-v", "--version":
		fmt.Println(version)
	default:
		usage()
	}
	if err != nil {
		log.Fatalf("khoj-fleet-server %s: %v", cmd, err)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, `usage: khoj-fleet-server serve|user|school|import [flags]
Run "khoj-fleet-server <command> -h" for a command's flags.`)
	os.Exit(2)
}

func dbFlag(fs *flag.FlagSet) *string {
	return fs.String("db", "/var/lib/khoj-fleet-server/fleet.db", "database file")
}

func serve(args []string) error {
	fs := flag.NewFlagSet("serve", flag.ExitOnError)
	db := dbFlag(fs)
	listen := fs.String("listen", ":8790", "address to listen on")
	name := fs.String("name", "Khoj lab reports", "name shown in the header, such as the district's")
	tz := fs.String("tz", "Asia/Kolkata", "time zone for days")
	secure := fs.Bool("secure", false, "mark cookies Secure and send HSTS (behind HTTPS)")
	apiTokenFile := fs.String("api-token-file", "", "file holding the token the school dashboard uses for /api/fleet/v1/")
	publicURL := fs.String("public-url", "", "address hubs reach this server at, put in join codes (default: the address the officer used)")
	_ = fs.Parse(args)
	st, err := server.Open(*db)
	if err != nil {
		return err
	}
	defer st.Close()
	loc, err := time.LoadLocation(*tz)
	if err != nil {
		return err
	}
	s, err := server.New(st, loc, *name, version)
	if err != nil {
		return err
	}
	s.SecureCookie = *secure
	s.PublicURL = *publicURL
	if *apiTokenFile != "" {
		b, err := os.ReadFile(*apiTokenFile)
		if err != nil {
			return err
		}
		if s.APIToken = strings.TrimSpace(string(b)); len(s.APIToken) < 16 {
			return errors.New("the API token must be at least 16 characters")
		}
	}
	s.Log = log.New(os.Stderr, "", log.LstdFlags)
	srv := &http.Server{Addr: *listen, Handler: s.Handler(), ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout: 2 * time.Minute, WriteTimeout: 2 * time.Minute, IdleTimeout: 2 * time.Minute, MaxHeaderBytes: 32 << 10}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer stop()
	go func() {
		<-ctx.Done()
		sctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = srv.Shutdown(sctx)
	}()
	log.Printf("serving on %s", *listen)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

func user(args []string) error {
	fs := flag.NewFlagSet("user", flag.ExitOnError)
	db := dbFlag(fs)
	_ = fs.Parse(args)
	if fs.NArg() != 1 {
		return errors.New("usage: khoj-fleet-server user [-db FILE] NAME < password")
	}
	fmt.Fprintln(os.Stderr, "password (at least 10 characters), then Enter:")
	line, err := bufio.NewReader(os.Stdin).ReadString('\n')
	if err != nil && line == "" {
		return errors.New("no password given")
	}
	st, err := server.Open(*db)
	if err != nil {
		return err
	}
	defer st.Close()
	if err := st.SetUser(context.Background(), fs.Arg(0), strings.TrimRight(line, "\r\n")); err != nil {
		return err
	}
	fmt.Fprintf(os.Stderr, "saved user %s\n", fs.Arg(0))
	return nil
}

func school(args []string) error {
	if len(args) == 0 || args[0] != "add" {
		return errors.New("usage: khoj-fleet-server school add -code CODE -name NAME [-district D] [-block B] [-no-token]")
	}
	fs := flag.NewFlagSet("school add", flag.ExitOnError)
	db := dbFlag(fs)
	code := fs.String("code", "", "school code, such as the UDISE+ code (required)")
	name := fs.String("name", "", "school name (required)")
	district := fs.String("district", "", "district")
	block := fs.String("block", "", "block")
	noToken := fs.Bool("no-token", false, "keep the current upload token")
	_ = fs.Parse(args[1:])
	if *code == "" || *name == "" {
		return errors.New("-code and -name are required")
	}
	st, err := server.Open(*db)
	if err != nil {
		return err
	}
	defer st.Close()
	tok := ""
	if !*noToken {
		tok = server.NewToken()
	}
	if err := st.AddSchool(context.Background(), server.SchoolRow{Code: *code, Name: *name, District: *district, Block: *block}, tok); err != nil {
		return err
	}
	if tok != "" {
		fmt.Fprintf(os.Stderr, "upload token for %s (put it in /etc/khoj/fleet-token on the school's hub; it is shown only once):\n", *code)
		fmt.Println(tok)
	}
	return nil
}

func importCmd(args []string) error {
	fs := flag.NewFlagSet("import", flag.ExitOnError)
	db := dbFlag(fs)
	_ = fs.Parse(args)
	if fs.NArg() == 0 {
		return errors.New("usage: khoj-fleet-server import [-db FILE] FILE...")
	}
	st, err := server.Open(*db)
	if err != nil {
		return err
	}
	defer st.Close()
	bad := 0
	for _, f := range fs.Args() {
		data, err := os.ReadFile(f)
		if err != nil {
			return err
		}
		source := "usb"
		if strings.HasPrefix(string(data[:min(len(data), 5)]), "%PDF-") {
			source = "pdf"
			if data, err = pdf.Extract(data); err != nil {
				return fmt.Errorf("%s: %w", f, err)
			}
		}
		res, err := st.Import(context.Background(), data, source, "command line", "")
		if err != nil {
			return fmt.Errorf("%s: %w", f, err)
		}
		fmt.Printf("%s: %s, %d new, %d already held, %d problems\n", f, res.School.Code, res.New, res.Known, len(res.Problems))
		for _, p := range res.Problems {
			fmt.Printf("  %s #%d %s: %s %s\n", p.DeviceID, p.Seq, p.Date, p.Kind, p.Detail)
		}
		bad += len(res.Problems)
	}
	if bad > 0 {
		os.Exit(1)
	}
	return nil
}
