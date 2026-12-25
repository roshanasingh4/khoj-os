// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Command khoj-fleet-agent counts a lab computer's day and signs one record
// a day for the school's lab report.
//
//	khoj-fleet-agent run        the daemon (systemd runs it)
//	khoj-fleet-agent id         print this computer's key fingerprint
//	khoj-fleet-agent push URL   send records to a collector now
//	khoj-fleet-agent simulate   write a simulated history (CI and demos)
package main

import (
	"context"
	"crypto/ed25519"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log"
	"math/rand/v2"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"sync"
	"syscall"
	"time"

	"github.com/roshanasingh4/khoj-os/fleet/internal/agent"
	"github.com/roshanasingh4/khoj-os/fleet/internal/beacon"
	"github.com/roshanasingh4/khoj-os/fleet/internal/keys"
	"github.com/roshanasingh4/khoj-os/fleet/internal/probe"
	"github.com/roshanasingh4/khoj-os/fleet/internal/record"
)

var version = "dev"

const (
	defaultDir    = "/var/lib/khoj-fleet"
	defaultListen = "127.0.0.1:8764"
)

var confFiles = []string{"/usr/lib/khoj-os/fleet/fleet.conf", "/etc/khoj/fleet.conf"}

func usage() {
	fmt.Fprintln(os.Stderr, `usage: khoj-fleet-agent run|id|push|simulate [flags]
Run "khoj-fleet-agent <command> -h" for a command's flags.`)
	os.Exit(2)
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
	case "id":
		err = id(args)
	case "push":
		err = push(args)
	case "simulate":
		err = simulate(args)
	case "version", "-v", "--version":
		fmt.Println(version)
	default:
		usage()
	}
	if err != nil {
		log.Fatalf("khoj-fleet-agent %s: %v", cmd, err)
	}
}

func config(path string) agent.Config {
	files := confFiles
	if path != "" {
		files = []string{path}
	}
	c := agent.LoadConfig(files...)
	if c.Seat == "" {
		c.Seat, _ = os.Hostname()
	}
	return c
}

func location(tz string) *time.Location {
	if loc, err := time.LoadLocation(tz); err == nil {
		return loc
	}
	return time.FixedZone("IST", 5*3600+1800)
}

func run(args []string) error {
	fs := flag.NewFlagSet("run", flag.ExitOnError)
	dir := fs.String("dir", defaultDir, "state directory")
	confPath := fs.String("config", "", "config file (default: the system files)")
	listen := fs.String("listen", defaultListen, "loopback address for the local API")
	probeFile := fs.String("probe-file", "", "read health and input from this JSON file instead of the computer (tests)")
	tick := fs.Duration("tick", time.Minute, "how often a minute is counted (tests may shorten it)")
	pushEvery := fs.Duration("push-every", 15*time.Minute, "how often records are sent to the collector")
	policyd := fs.String("policyd", agent.PolicydURL, "khoj-policyd's local API, for minutes per app (empty: count running Flatpak apps)")
	_ = fs.Parse(args)

	conf := config(*confPath)
	key, created, err := keys.LoadOrCreate(filepath.Join(*dir, "device.key"))
	if err != nil {
		return err
	}
	a := &agent.Agent{Dir: *dir, Key: key, Loc: location(conf.TZ), Conf: conf, Version: version,
		Log: log.New(os.Stderr, "", 0), Persist: true}
	if *policyd != "" {
		a.AppMinutes = agent.PolicydAppMinutes(*policyd)
	}
	if created {
		log.Printf("made this computer's key: %s", record.Fingerprint(a.DeviceID()))
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer stop()
	if *probeFile != "" {
		f := &probe.Fake{File: *probeFile}
		a.Probe, a.Activity = f, f
	} else {
		sys := probe.NewSystem()
		in := probe.NewInputWatcher("/dev/input")
		go in.Run(ctx)
		a.Probe, a.Activity = sys, in
		a.Apps = func() []string { return probe.RunningApps("/") }
	}
	if err := a.Start(ctx); err != nil {
		return err
	}
	log.Printf("counting for %s (%s), %d records so far", conf.Seat, record.Fingerprint(a.DeviceID()), a.Head().Seq)

	ln, err := net.Listen("tcp", *listen)
	if err != nil {
		return err
	}
	srv := &http.Server{Handler: a.Handler(), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second,
		WriteTimeout: 10 * time.Second}
	go func() {
		if err := srv.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Printf("local API: %v", err)
		}
	}()

	var mu sync.Mutex
	collector := conf.Collector
	if collector == "" && conf.CollectorOn {
		collector = "http://127.0.0.1:8762"
	}
	if collector == "" && conf.ListenUDP {
		go func() {
			err := beacon.Listen(ctx, func(u string) {
				mu.Lock()
				if collector != u {
					log.Printf("found the collector at %s", u)
					collector = u
				}
				mu.Unlock()
			})
			if err != nil {
				log.Printf("listening for the collector: %v", err)
			}
		}()
	}
	sendNow := func() {
		mu.Lock()
		u := collector
		mu.Unlock()
		if u == "" {
			return
		}
		pctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
		defer cancel()
		if res, err := a.Push(pctx, u); err != nil {
			log.Printf("sending to %s: %v", u, err)
		} else if res.Sent > 0 {
			log.Printf("sent %d records to %s, %d accepted", res.Sent, u, res.Accepted)
		}
	}

	ticker := time.NewTicker(*tick)
	defer ticker.Stop()
	// Spread the lab's computers over the first minutes.
	first := time.NewTimer(time.Duration(rand.Int64N(int64(min(*pushEvery, 2*time.Minute)) + 1)))
	pusher := time.NewTicker(*pushEvery)
	defer pusher.Stop()
	for {
		select {
		case <-ctx.Done():
			shut, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			_ = srv.Shutdown(shut)
			cancel()
			if err := a.Stop(); err != nil {
				return err
			}
			log.Printf("stopped cleanly")
			return nil
		case <-ticker.C:
			a.Tick(ctx)
		case <-first.C:
			go sendNow()
		case <-pusher.C:
			go sendNow()
		}
	}
}

func id(args []string) error {
	fs := flag.NewFlagSet("id", flag.ExitOnError)
	dir := fs.String("dir", defaultDir, "state directory")
	asJSON := fs.Bool("json", false, "print JSON")
	_ = fs.Parse(args)
	key, err := keys.Load(filepath.Join(*dir, "device.key"))
	if err != nil {
		return err
	}
	devID := record.DeviceID(key.Public().(ed25519.PublicKey))
	if *asJSON {
		return json.NewEncoder(os.Stdout).Encode(map[string]string{"device_id": devID, "fingerprint": record.Fingerprint(devID)})
	}
	fmt.Println(record.Fingerprint(devID))
	return nil
}

func push(args []string) error {
	fs := flag.NewFlagSet("push", flag.ExitOnError)
	dir := fs.String("dir", defaultDir, "state directory")
	confPath := fs.String("config", "", "config file")
	_ = fs.Parse(args)
	if fs.NArg() != 1 {
		return errors.New("usage: khoj-fleet-agent push [-dir DIR] http://collector:8762")
	}
	conf := config(*confPath)
	key, err := keys.Load(filepath.Join(*dir, "device.key"))
	if err != nil {
		return err
	}
	a := &agent.Agent{Dir: *dir, Key: key, Loc: location(conf.TZ), Conf: conf, Version: version, Probe: &probe.Fake{},
		Log: log.New(os.Stderr, "", 0)}
	if err := a.Load(); err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	res, err := a.Push(ctx, fs.Arg(0))
	if err != nil {
		return err
	}
	fmt.Printf("sent %d, accepted %d, the collector now holds %d\n", res.Sent, res.Accepted, res.Head)
	return nil
}

func simulate(args []string) error {
	fs := flag.NewFlagSet("simulate", flag.ExitOnError)
	dir := fs.String("dir", "", "state directory to write (required)")
	seat := fs.String("seat", "Lab PC 1", "computer name")
	profile := fs.String("profile", "healthy", fmt.Sprint("one of ", agent.Profiles))
	days := fs.Int("days", 45, "days of history")
	end := fs.String("end", "", "last day, YYYY-MM-DD (default: yesterday)")
	seed := fs.Uint64("seed", 1, "random seed")
	school := fs.String("school", "", "school code")
	tz := fs.String("tz", "Asia/Kolkata", "time zone")
	_ = fs.Parse(args)
	if *dir == "" {
		return errors.New("-dir is required")
	}
	loc := location(*tz)
	if *end == "" {
		*end = time.Now().In(loc).AddDate(0, 0, -1).Format("2006-01-02")
	}
	conf := agent.Defaults()
	conf.School, conf.TZ = *school, *tz
	a, err := agent.Simulate(context.Background(), agent.SimOptions{Dir: *dir, Seat: *seat, Conf: conf, Profile: *profile,
		Days: *days, End: *end, Seed: *seed, Loc: loc, Version: version})
	if err != nil {
		return err
	}
	fmt.Printf("%s: %s, %d records up to %s\n", *seat, record.Fingerprint(a.DeviceID()), a.Head().Seq, a.Head().Date)
	return nil
}
