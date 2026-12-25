// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Command khoj-policyd is the Khoj OS device policy daemon. It serves the
// v1 API on 127.0.0.1:8731 and on a root-only admin socket, and enforces
// the device policy below the browser.
//
//	khoj-policyd [flags]                         run the daemon
//	khoj-policyd ctl METHOD PATH [JSON]          call the admin socket
//	khoj-policyd pin-check [-state-dir dir]      check the guardian PIN on stdin offline (root)
package main

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"maps"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"time"
	_ "time/tzdata" // schedules must work even without /usr/share/zoneinfo

	"github.com/roshanasingh4/khoj-os/policyd/internal/clock"
	"github.com/roshanasingh4/khoj-os/policyd/internal/daemon"
	"github.com/roshanasingh4/khoj-os/policyd/internal/dashboard"
	"github.com/roshanasingh4/khoj-os/policyd/internal/dnsfilter"
	"github.com/roshanasingh4/khoj-os/policyd/internal/enforce"
	"github.com/roshanasingh4/khoj-os/policyd/internal/policy"
	"github.com/roshanasingh4/khoj-os/policyd/internal/safety"
	"github.com/roshanasingh4/khoj-os/policyd/internal/school"
	"github.com/roshanasingh4/khoj-os/policyd/internal/state"
	"github.com/roshanasingh4/khoj-os/policyd/internal/volume"
)

var version = "dev"

const (
	defaultListen = "127.0.0.1:8731"
	defaultSocket = "/run/khoj/policyd.sock"
	defaultState  = "/var/lib/khoj-policyd"
	defaultZone   = "Asia/Kolkata"
	defaultHub    = "/etc/khoj/hub-time.conf"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "ctl" {
		os.Exit(ctl(os.Args[2:]))
	}
	if len(os.Args) > 1 && os.Args[1] == "pin-check" {
		os.Exit(pinCheck(os.Args[2:]))
	}
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "khoj-policyd:", err)
		os.Exit(1)
	}
}

func run() error {
	listen := flag.String("listen", defaultListen, "loopback address for the v1 HTTP API")
	socket := flag.String("socket", defaultSocket, "admin unix socket")
	stateDir := flag.String("state-dir", defaultState, "state directory")
	root := flag.String("root", "/", "root directory for enforcement files")
	tz := flag.String("tz", "", "time zone for run hours (default: the system's, else "+defaultZone+")")
	dryRun := flag.Bool("dry-run", false, "log commands (systemctl, nft) instead of running them")
	hubConf := flag.String("hub-time", defaultHub, "school hub time configuration (url= and key=); used if it exists")
	blocklists := flag.String("blocklists", safety.DefaultDir, "child safety blocklists (safety/)")
	dnsListen := flag.String("dns-listen", dnsfilter.DefaultAddr, "loopback address of the DNS filter (empty: no filter)")
	showVersion := flag.Bool("version", false, "print the version and exit")
	flag.Parse()
	if *showVersion {
		fmt.Println(version)
		return nil
	}
	log := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelInfo}))

	host, _, err := net.SplitHostPort(*listen)
	if err != nil || !dashboard.IsLoopback(host) {
		return fmt.Errorf("-listen must be a loopback address, got %q", *listen)
	}
	loc, err := location(*tz)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(*stateDir, 0o700); err != nil {
		return err
	}

	hub, err := clock.LoadHub(*hubConf)
	if err != nil {
		log.Error("hub time configuration ignored", "err", err)
		hub = nil
	}

	runner := enforce.Runner(enforce.Exec)
	if *dryRun {
		runner = func(_ context.Context, name string, args ...string) error {
			log.Info("dry run", "cmd", name+" "+strings.Join(args, " "))
			return nil
		}
	}
	// Known apps: the built-in list plus every app's launcher entry
	// (security review P9). Set once, before anything reads it.
	installed := enforce.LoadApps(filepath.Join(*root, enforce.AppsDir), log)
	enforce.AppPatterns = enforce.MergeApps(enforce.AppPatterns, installed)
	policy.SetInstalledApps(slices.Collect(maps.Keys(installed)))
	daemon.UpdateStatusPath = filepath.Join(*root, daemon.UpdateStatusPath)
	daemon.ProfilePath = filepath.Join(*root, daemon.ProfilePath)
	daemon.ProfilesSocket = filepath.Join(*root, daemon.ProfilesSocket)
	daemon.StoreCatalogPath = filepath.Join(*root, daemon.StoreCatalogPath)
	daemon.FlatpakAppDir = filepath.Join(*root, daemon.FlatpakAppDir)
	var mixer volume.Mixer = volume.WPCtl{Run: volume.RunOutput}
	if *dryRun {
		mixer = nil
	}
	d, err := daemon.New(daemon.Config{
		StateDir:  *stateDir,
		Location:  loc,
		Enforcer:  &enforce.System{Root: *root, Run: runner, Log: log},
		Dashboard: dashboard.New(version),
		School:    school.New(version),
		Log:       log,
		Clock:     &clock.System{},
		Timedate:  clock.Timedated{Run: clock.ExecOutput},
		Hub:       hub,
		// Lab imaging writes a signed enrolment file into /etc; the image
		// may also carry one for a whole district.
		PreseedFiles: []string{
			filepath.Join(*root, "etc/khoj/school-enrolment.json"),
			filepath.Join(*root, "usr/lib/khoj-os/school-enrolment.json"),
		},
		USBFiles:    usbEnrolmentFiles(*root),
		TrustedKeys: []string{filepath.Join(*root, "usr/share/khoj-os/school/keys/*.pub")},
		Discover:    school.AvahiDiscover,
		Mixer:       mixer,
	})
	if err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer stop()

	tcp, err := net.Listen("tcp", *listen)
	if err != nil {
		return err
	}
	unix, err := listenUnix(*socket)
	if err != nil {
		return err
	}
	startSafety(ctx, d, log, *blocklists, *dnsListen)
	servers := []*http.Server{newServer(d.Handler()), newServer(d.AdminHandler())}
	errc := make(chan error, 2)
	go func() { errc <- servers[0].Serve(tcp) }()
	go func() { errc <- servers[1].Serve(unix) }()

	d.Tick(ctx)
	sdNotify("READY=1")
	log.Info("khoj-policyd started", "version", version, "listen", *listen, "socket", *socket, "zone", loc.String())

	runErr := make(chan error, 1)
	go func() { runErr <- d.Run(ctx) }()
	select {
	case <-ctx.Done():
	case err := <-errc:
		if !errors.Is(err, http.ErrServerClosed) {
			log.Error("server", "err", err)
		}
		stop()
	}
	sdNotify("STOPPING=1")
	sctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	for _, s := range servers {
		_ = s.Shutdown(sctx)
	}
	<-runErr
	_ = os.Remove(*socket)
	return nil
}

func newServer(h http.Handler) *http.Server {
	return &http.Server{
		Handler:           h,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      90 * time.Second,
		IdleTimeout:       2 * time.Minute,
		MaxHeaderBytes:    16 << 10,
	}
}

// location picks the time zone for run hours: -tz, else the system's
// (/etc/localtime or TZ), else Asia/Kolkata.
func location(name string) (*time.Location, error) {
	if name != "" {
		return time.LoadLocation(name)
	}
	if os.Getenv("TZ") != "" {
		return time.Local, nil
	}
	if _, err := os.Stat("/etc/localtime"); err == nil {
		return time.Local, nil
	}
	return time.LoadLocation(defaultZone)
}

// listenUnix makes the admin socket, readable and writable by root only.
func listenUnix(path string) (net.Listener, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	old := syscall.Umask(0o177)
	l, err := net.Listen("unix", path)
	syscall.Umask(old)
	if err != nil {
		return nil, err
	}
	if err := os.Chmod(path, 0o600); err != nil {
		l.Close()
		return nil, err
	}
	return l, nil
}

// sdNotify tells systemd about the daemon's state (Type=notify).
func sdNotify(state string) {
	addr := os.Getenv("NOTIFY_SOCKET")
	if addr == "" {
		return
	}
	conn, err := net.Dial("unixgram", addr)
	if err != nil {
		return
	}
	defer conn.Close()
	_, _ = conn.Write([]byte(state))
}

// ctl calls the admin socket: khoj-policyd ctl METHOD PATH [JSON].
func ctl(args []string) int {
	fs := flag.NewFlagSet("ctl", flag.ExitOnError)
	socket := fs.String("socket", defaultSocket, "admin unix socket")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: khoj-policyd ctl [-socket path] METHOD PATH [JSON]")
		fmt.Fprintln(os.Stderr, "example: khoj-policyd ctl POST /v1/pin '{\"new_pin\":\"2468\"}'")
	}
	_ = fs.Parse(args)
	if fs.NArg() < 2 || fs.NArg() > 3 {
		fs.Usage()
		return 2
	}
	method, path := strings.ToUpper(fs.Arg(0)), fs.Arg(1)
	var body io.Reader
	if fs.NArg() == 3 {
		body = strings.NewReader(fs.Arg(2))
	}
	client := &http.Client{
		Timeout: 2 * time.Minute,
		Transport: &http.Transport{
			DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
				var d net.Dialer
				return d.DialContext(ctx, "unix", *socket)
			},
		},
	}
	req, err := http.NewRequest(method, "http://localhost"+path, body)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 2
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := client.Do(req)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	defer resp.Body.Close()
	_, _ = io.Copy(os.Stdout, resp.Body)
	if resp.StatusCode >= 300 {
		return 1
	}
	return 0
}

// startSafety loads the safety blocklists and starts the DNS filter. If the
// filter cannot listen, systemd-resolved keeps asking the family servers
// directly, and the error is logged.
func startSafety(ctx context.Context, d *daemon.Daemon, log *slog.Logger, dir, addr string) {
	lists := safety.Open(dir, log)
	if addr != "" {
		host, _, err := net.SplitHostPort(addr)
		if err != nil || !dashboard.IsLoopback(host) {
			log.Error("-dns-listen must be a loopback address; DNS filter off", "addr", addr)
			addr = ""
		}
	}
	if addr != "" {
		var ups []string
		for _, a := range append(append([]string{}, enforce.FamilyDNS4...), enforce.FamilyDNS6...) {
			ups = append(ups, net.JoinHostPort(a, "53"))
		}
		f := &dnsfilter.Filter{Blocked: d.SafetyBlocked, Upstreams: ups, Log: log}
		if err := f.Listen(ctx, addr); err != nil {
			log.Error("DNS filter not started; resolved asks the family servers directly", "addr", addr, "err", err)
			addr = ""
		} else {
			log.Info("DNS filter listening", "addr", addr, "lists", lists.Version())
		}
	}
	d.UseSafety(lists, addr)
}

// pinCheck checks the guardian PIN offline, from the hash in the state
// file, for recovery when the daemon does not answer (lab/, security
// review L1). The PIN is read from the first line of stdin, never the
// command line. It prints one line and exits with:
//
//	0 ok                            the PIN is right
//	1 pin_wrong attempts_left=N     wrong (retry_after=S when the next try must wait)
//	2                               usage, or not root
//	3 state_error                   set up, but the hash cannot be read
//	4 rate_limited retry_after=S    too many wrong PINs
//	5 not_set_up                    no state, or setup never finished
func pinCheck(args []string) int {
	fs := flag.NewFlagSet("pin-check", flag.ExitOnError)
	stateDir := fs.String("state-dir", defaultState, "state directory")
	_ = fs.Parse(args)
	if fs.NArg() != 0 {
		fmt.Fprintln(os.Stderr, "usage: echo PIN | khoj-policyd pin-check [-state-dir dir]")
		return 2
	}
	if os.Geteuid() != 0 {
		fmt.Fprintln(os.Stderr, "khoj-policyd pin-check: must run as root")
		return 2
	}
	line, err := bufio.NewReader(io.LimitReader(os.Stdin, 256)).ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		fmt.Fprintln(os.Stderr, err)
		return 2
	}
	p := strings.TrimRight(line, "\r\n")
	c, err := state.Store{Dir: *stateDir}.CheckPINOffline(p, time.Now())
	if err != nil {
		fmt.Fprintln(os.Stderr, "khoj-policyd pin-check:", err)
	}
	secs := func(d time.Duration) int64 { return int64((d + time.Second - 1) / time.Second) }
	switch c.Result {
	case state.PINRight:
		fmt.Println("ok")
		return 0
	case state.PINWrong:
		if c.Wait > 0 {
			fmt.Printf("pin_wrong attempts_left=%d retry_after=%d\n", c.AttemptsLeft, secs(c.Wait))
		} else {
			fmt.Printf("pin_wrong attempts_left=%d\n", c.AttemptsLeft)
		}
		return 1
	case state.PINLocked:
		fmt.Printf("rate_limited retry_after=%d\n", secs(c.Wait))
		return 4
	case state.NotSetUp:
		fmt.Println("not_set_up")
		return 5
	}
	fmt.Println("state_error")
	return 3
}

// usbEnrolmentFiles are where a signed enrolment file on a USB stick is
// found, in the places udisks and the session mount removable media.
func usbEnrolmentFiles(root string) []string {
	var out []string
	for _, dir := range []string{"media/*", "media/*/*", "run/media/*/*"} {
		for _, name := range []string{"khoj-enrol.json", "KHOJ-ENROL.JSON"} {
			out = append(out, filepath.Join(root, dir, name))
		}
	}
	return out
}
