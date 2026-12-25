// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package agent is khoj-fleet-agent: it counts a lab computer's day (minutes
// on, minutes in use, sessions, minutes per app category, boots, power
// cuts, minutes on battery), samples its health, and at the end of each day
// signs one record chained to the day before. It never records who used the
// computer or what they looked at.
package agent

import (
	"bufio"
	"bytes"
	"context"
	"crypto/ed25519"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/roshanasingh4/khoj-os/fleet/internal/atomicfile"
	"github.com/roshanasingh4/khoj-os/fleet/internal/probe"
	"github.com/roshanasingh4/khoj-os/fleet/internal/record"
)

// SessionGap is the idle time that ends a session.
const SessionGap = 10 * time.Minute

// healthEvery is how often health is sampled.
const healthEvery = 15 * time.Minute

// day is the running count for one local day, saved every minute so a
// power cut loses at most a minute.
type day struct {
	Date             string         `json:"date"`
	OnMinutes        int            `json:"on_minutes"`
	ActiveMinutes    int            `json:"active_minutes"`
	Sessions         int            `json:"sessions"`
	Apps             map[string]int `json:"apps"`
	Front            map[string]int `json:"front,omitempty"` // policyd's minutes in front, per category
	OnBatteryMinutes int            `json:"on_battery_minutes"`
	Boots            int            `json:"boots"`
	Unclean          int            `json:"unclean_shutdowns"`
	LastActive       time.Time      `json:"last_active"`
	LastTick         time.Time      `json:"last_tick"`
	Health           record.Health  `json:"health"`
	BootID           string         `json:"boot_id"`
	CleanStop        bool           `json:"clean_stop"`
}

// Head is the last day record in the chain.
type Head struct {
	Seq  int64
	Hash string
	Date string
}

// Agent is one computer's counter and signer.
type Agent struct {
	Dir      string // state directory: device.key, state.json, records.jsonl
	Key      ed25519.PrivateKey
	Probe    probe.Probe
	Activity probe.Activity
	Apps     func() []string // running Flatpak apps, newest first
	// AppMinutes returns khoj-policyd's minutes per app id for a date
	// (PolicydAppMinutes), or nil to count from Apps alone.
	AppMinutes func(ctx context.Context, date string) (map[string]int, error)
	Loc        *time.Location
	Conf       Config
	Now        func() time.Time
	Version    string
	Log        *log.Logger
	// Persist saves state every minute. Simulations turn it off and save
	// at the end.
	Persist bool

	mu      sync.Mutex
	ihead   Head                  // the last impact record
	pending map[string]impactPart // impact totals posted for days not yet signed
	optIn   ImpactOptIn
	appsAt  time.Time // when policyd's minutes were last read
	st      day
	head    Head
	fg      struct {
		app string
		at  time.Time
	}
}

func (a *Agent) now() time.Time {
	if a.Now != nil {
		return a.Now()
	}
	return time.Now()
}

func (a *Agent) logf(format string, args ...any) {
	if a.Log != nil {
		a.Log.Printf(format, args...)
	}
}

func (a *Agent) today(t time.Time) string { return t.In(a.Loc).Format("2006-01-02") }

func (a *Agent) statePath() string   { return filepath.Join(a.Dir, "state.json") }
func (a *Agent) recordsPath() string { return filepath.Join(a.Dir, "records.jsonl") }

// DeviceID is this computer's id.
func (a *Agent) DeviceID() string { return record.DeviceID(a.Key.Public().(ed25519.PublicKey)) }

// Start loads the saved state, closes any day that has ended, and counts
// this boot (and an unclean end of the previous one).
func (a *Agent) Start(ctx context.Context) error {
	if a.Loc == nil {
		a.Loc = time.UTC
	}
	head, err := a.loadHead()
	if err != nil {
		return err
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	a.head = head
	if err := a.loadImpactLocked(); err != nil {
		return err
	}
	if b, err := os.ReadFile(a.statePath()); err == nil {
		if err := json.Unmarshal(b, &a.st); err != nil {
			a.logf("state.json is damaged, starting the day again: %v", err)
			a.st = day{}
		}
	}
	// A crash between writing a record and resetting the state: the day is
	// already in the chain.
	if a.st.Date != "" && a.st.Date <= a.head.Date {
		boot, clean := a.st.BootID, a.st.CleanStop
		a.st = day{BootID: boot, CleanStop: clean}
	}
	now := a.now()
	boot := a.Probe.BootID()
	if a.st.BootID != boot {
		if a.st.BootID != "" && !a.st.CleanStop {
			// The last boot ended without the agent being stopped: a power
			// cut or a hard reset. Count it on the day it happened.
			a.st.Unclean++
		}
		a.st.BootID = boot
		a.st.LastActive = time.Time{}
		a.rollLocked(now)
		a.st.Boots++
	} else {
		a.rollLocked(now)
	}
	a.st.CleanStop = false
	a.sampleLocked(ctx, now)
	return a.saveLocked(true)
}

// Load reads the saved state and chain without counting a boot, for
// one-off commands such as push.
func (a *Agent) Load() error {
	if a.Loc == nil {
		a.Loc = time.UTC
	}
	head, err := a.loadHead()
	if err != nil {
		return err
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	a.head = head
	if err := a.loadImpactLocked(); err != nil {
		return err
	}
	if b, err := os.ReadFile(a.statePath()); err == nil {
		_ = json.Unmarshal(b, &a.st)
	}
	if a.st.Date != "" && a.st.Date <= a.head.Date {
		a.st = day{}
	}
	return nil
}

// rollLocked closes the saved day if it is before today and starts today.
func (a *Agent) rollLocked(now time.Time) {
	today := a.today(now)
	if a.st.Date == "" {
		a.st.Date = today
		return
	}
	if a.st.Date >= today {
		return // the same day, or the clock went back: keep counting
	}
	if err := a.finalizeLocked(now); err != nil {
		a.logf("could not close %s: %v", a.st.Date, err)
	}
	boot, health := a.st.BootID, a.st.Health
	a.st = day{Date: today, BootID: boot, Health: health}
}

// Tick counts one minute.
func (a *Agent) Tick(ctx context.Context) {
	now := a.now()
	a.refreshApps(ctx, now)
	a.mu.Lock()
	defer a.mu.Unlock()
	a.rollLocked(now)
	s := &a.st
	if s.OnMinutes < 1440 {
		s.OnMinutes++
	}
	if in := a.Activity.LastInput(); !in.IsZero() && now.Sub(in) <= time.Minute && s.ActiveMinutes < s.OnMinutes {
		if s.LastActive.IsZero() || now.Sub(s.LastActive) > SessionGap {
			s.Sessions++
		}
		s.LastActive = now
		s.ActiveMinutes++
		if s.Apps == nil {
			s.Apps = map[string]int{}
		}
		s.Apps[a.categoryLocked(now)]++
	}
	if a.Probe.OnBattery(ctx) && s.OnBatteryMinutes < 1440 {
		s.OnBatteryMinutes++
	}
	if now.Sub(s.Health.SampledAt) >= healthEvery {
		a.sampleLocked(ctx, now)
	}
	s.LastTick = now
	if err := a.saveLocked(false); err != nil {
		a.logf("saving state: %v", err)
	}
}

func (a *Agent) sampleLocked(ctx context.Context, now time.Time) {
	h := a.Probe.Health(ctx)
	h.SampledAt = now
	a.st.Health = h
}

// Stop marks a clean shutdown.
func (a *Agent) Stop() error {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.st.CleanStop = true
	return a.saveLocked(true)
}

// Save writes the state now.
func (a *Agent) Save() error {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.saveLocked(true)
}

func (a *Agent) saveLocked(force bool) error {
	if !a.Persist && !force {
		return nil
	}
	b, err := json.Marshal(a.st)
	if err != nil {
		return err
	}
	return atomicfile.Write(a.statePath(), b, 0o600)
}

// Foreground notes the app in front. The simulator uses it; on a computer
// policyd's minutes (AppMinutes) take its place.
func (a *Agent) Foreground(app string) {
	a.mu.Lock()
	a.fg.app, a.fg.at = app, a.now()
	a.mu.Unlock()
}

func (a *Agent) categoryLocked(now time.Time) string {
	// The shell reports the app in front when it changes, and again every
	// 30 minutes while it stays; a report older than an hour is stale.
	if a.fg.app != "" && now.Sub(a.fg.at) <= time.Hour {
		return Category(a.fg.app)
	}
	if a.Apps != nil {
		if apps := a.Apps(); len(apps) > 0 {
			return Category(apps[0])
		}
	}
	return "other"
}

func (a *Agent) bodyLocked(typ string, now time.Time) *record.Body {
	s := a.st
	apps := appsLocked(s)
	h := s.Health
	h.Boots, h.UncleanShutdowns, h.Power.OnBatteryMinutes = s.Boots, s.Unclean, s.OnBatteryMinutes
	b := &record.Body{
		Type: typ, Date: s.Date, TZ: a.Loc.String(), MadeAt: now.In(a.Loc), School: a.Conf.School,
		Seat: a.Conf.Seat, Agent: a.Version,
		Usage:  record.Usage{OnMinutes: s.OnMinutes, ActiveMinutes: s.ActiveMinutes, Sessions: s.Sessions, Apps: apps},
		Health: h,
	}
	if typ == record.TypeDay {
		b.Seq, b.Prev = a.head.Seq+1, a.head.Hash
	} else {
		b.Prev = a.head.Hash
	}
	return b
}

// finalizeLocked signs the saved day and appends it to the chain.
func (a *Agent) finalizeLocked(now time.Time) error {
	s := a.st
	if s.OnMinutes == 0 && s.Boots == 0 && s.Unclean == 0 {
		return nil // nothing happened that day
	}
	if s.Date <= a.head.Date {
		return fmt.Errorf("day %s is not after the last record (%s)", s.Date, a.head.Date)
	}
	env, err := record.Sign(a.Key, a.bodyLocked(record.TypeDay, now))
	if err != nil {
		return err
	}
	if err := atomicfile.Append(a.recordsPath(), env.MarshalLine(), 0o644); err != nil {
		return err
	}
	a.head = Head{Seq: a.head.Seq + 1, Hash: record.Hash(env), Date: s.Date}
	a.logf("signed %s as record %d", s.Date, a.head.Seq)
	a.signImpactLocked(s, now)
	return nil
}

// Close signs the current day now (the simulator uses it for the last day).
func (a *Agent) Close() error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if err := a.finalizeLocked(a.now()); err != nil {
		return err
	}
	a.st = day{BootID: a.st.BootID, CleanStop: a.st.CleanStop}
	return a.saveLocked(true)
}

// Status signs today so far. It is not part of the chain.
func (a *Agent) Status() (record.Envelope, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	return record.Sign(a.Key, a.bodyLocked(record.TypeStatus, a.now()))
}

// Today is today's counts so far, for the local API.
type Today struct {
	Date          string         `json:"date"`
	OnMinutes     int            `json:"on_minutes"`
	ActiveMinutes int            `json:"active_minutes"`
	Sessions      int            `json:"sessions"`
	Apps          map[string]int `json:"apps"`
}

// Today returns today's counts.
func (a *Agent) Today() Today {
	a.mu.Lock()
	defer a.mu.Unlock()
	apps := appsLocked(a.st)
	return Today{Date: a.st.Date, OnMinutes: a.st.OnMinutes, ActiveMinutes: a.st.ActiveMinutes, Sessions: a.st.Sessions, Apps: apps}
}

// Head returns the last record in the chain.
func (a *Agent) Head() Head {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.head
}

func (a *Agent) loadHead() (Head, error) {
	recs, err := a.Records(0)
	if err != nil {
		return Head{}, err
	}
	if len(recs) == 0 {
		return Head{}, nil
	}
	last := recs[len(recs)-1]
	b, err := record.Open(last)
	if err != nil {
		return Head{}, fmt.Errorf("last record does not verify: %w", err)
	}
	if b.DeviceID != a.DeviceID() {
		return Head{}, errors.New("records.jsonl belongs to another key")
	}
	return Head{Seq: b.Seq, Hash: record.Hash(last), Date: b.Date}, nil
}

// Records returns the day records after seq.
func (a *Agent) Records(after int64) ([]record.Envelope, error) {
	f, err := os.Open(a.recordsPath())
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var out []record.Envelope
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 64<<10), 1<<20)
	for sc.Scan() {
		line := bytes.TrimSpace(sc.Bytes())
		if len(line) == 0 {
			continue
		}
		e, err := record.ParseLine(line)
		if err != nil {
			// A torn last line after a power cut: everything before it stands.
			a.logf("skipping a damaged line in records.jsonl: %v", err)
			continue
		}
		_, seq, _ := record.Peek(e)
		if seq > after {
			out = append(out, e)
		}
	}
	return out, sc.Err()
}
