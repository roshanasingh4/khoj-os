// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Command khoj-school-simdevice runs simulated Khoj OS computers against a
// school dashboard, for CI and demos. Each one enrols (by code, from an
// enrolment file, or by asking over the LAN), then fetches its rules,
// reports its version and use, and acts on commands until -for ends. It
// writes what each computer saw to -out.
//
//	khoj-school-simdevice -url http://127.0.0.1:8753 -code ABCD-EFGH -n 3 -for 60s -out sim.json
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/roshanasingh4/khoj-os/school/internal/auth"
	"github.com/roshanasingh4/khoj-os/school/internal/sim"
)

func main() {
	base := flag.String("url", "http://127.0.0.1:8753", "dashboard URL")
	code := flag.String("code", "", "enrolment code")
	file := flag.String("file", "", "enrolment file (USB or disk image)")
	lan := flag.Bool("lan", false, "ask to join over the LAN and wait for approval")
	n := flag.Int("n", 3, "number of computers")
	prefix := flag.String("name", "Sim PC", "computer name prefix")
	dur := flag.Duration("for", time.Minute, "how long to run")
	out := flag.String("out", "", "write what each computer saw to this JSON file")
	reset := flag.Int("factory-reset", 0, "computer number (from 1) that sends the factory-reset notice once it has joined")
	flag.Parse()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	ctx, cancel := context.WithTimeout(ctx, *dur)
	defer cancel()

	var fileData []byte
	if *file != "" {
		var err error
		if fileData, err = os.ReadFile(*file); err != nil {
			log.Fatal(err)
		}
	}
	devs := make([]*sim.Device, *n)
	var wg sync.WaitGroup
	for i := range devs {
		d := &sim.Device{Base: *base, ID: "sim-" + auth.Token(9), Name: fmt.Sprintf("%s %02d", *prefix, i+1)}
		devs[i] = d
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := run(ctx, d, *code, fileData, *lan, *reset == i+1); err != nil && ctx.Err() == nil {
				log.Printf("%s: %v", d.Name, err)
			}
		}()
	}
	wg.Wait()
	if *out != "" {
		var snaps []sim.Snapshot
		for _, d := range devs {
			snaps = append(snaps, d.Snapshot())
		}
		b, _ := json.MarshalIndent(snaps, "", "  ")
		if err := os.WriteFile(*out, append(b, '\n'), 0o644); err != nil {
			log.Fatal(err)
		}
	}
}

func run(ctx context.Context, d *sim.Device, code string, file []byte, lan, reset bool) error {
	switch {
	case code != "":
		if err := d.EnrolCode(ctx, code); err != nil {
			return fmt.Errorf("enrol: %w", err)
		}
	case file != nil:
		if err := d.EnrolFile(ctx, file); err != nil {
			return fmt.Errorf("enrol file: %w", err)
		}
	case lan:
		p, err := d.PairStart(ctx, "lan")
		if err != nil {
			return fmt.Errorf("pair: %w", err)
		}
		log.Printf("%s waiting to join %s, match %s", d.Name, p.Lab, p.Match)
		st, err := d.PairWait(ctx, p)
		if err != nil || st != "approved" {
			return fmt.Errorf("pair: %s %v", st, err)
		}
	default:
		return fmt.Errorf("give -code, -file or -lan")
	}
	log.Printf("%s enrolled", d.Name)
	if _, err := d.FetchConfig(ctx); err != nil {
		return err
	}
	if err := d.Report(ctx, "2026.12.2"); err != nil {
		return err
	}
	if reset {
		if err := d.FactoryReset(ctx); err != nil {
			return err
		}
		log.Printf("%s sent the factory-reset notice", d.Name)
	}
	last := time.Now()
	for ctx.Err() == nil {
		if _, err := d.Poll(ctx, 5); err != nil && ctx.Err() == nil {
			log.Printf("%s poll: %v", d.Name, err)
			time.Sleep(time.Second)
		}
		if time.Since(last) > 5*time.Second {
			d.FetchConfig(ctx)
			last = time.Now()
		}
	}
	return nil
}
