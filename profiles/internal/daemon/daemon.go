// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package daemon is khoj-profiles: family profiles on one shared computer.
// It keeps the profiles, counts each profile's time, runs the kiosk as the
// chosen profile's Linux user and returns it to the profile picker when the
// profile's time is over. The API is in docs/contracts.md ("Family profiles").
package daemon

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"time"

	"github.com/roshanasingh4/khoj-os/profiles/internal/policyd"
	"github.com/roshanasingh4/khoj-os/profiles/internal/sched"
	"github.com/roshanasingh4/khoj-os/profiles/internal/store"
	"github.com/roshanasingh4/khoj-os/profiles/internal/system"
)

// Policyd is what the daemon needs from khoj-policyd.
type Policyd interface {
	State(ctx context.Context) (*policyd.State, error)
	CheckPIN(ctx context.Context, pin string) error
}

// AppPorts are the local addresses of the apps a profile can be kept out of.
var AppPorts = map[string]int{"khoj-tutor": 8733, "khoj-wiki": 8734, "khoj-coding": 8735, "khoj-lifeskills": 8739}

// Config configures a Daemon.
type Config struct {
	StatePath   string // /var/lib/khoj-profiles/state.json
	RunDir      string // /run/khoj: profile.json is written here
	Policyd     Policyd
	System      system.System
	Location    *time.Location
	Now         func() time.Time
	Log         *slog.Logger
	TickEvery   time.Duration
	PickerURL   string // the profile picker (khoj-profiles' own UI)
	HomeURL     string // a student's first page (the khoj-web shell)
	ParentURL   string // the Parent corner
	GreeterUser string // the Linux user the picker runs as
	SwitchDelay time.Duration
	PolicydWait time.Duration // how long Start waits for policyd's first answer (default 45 s)
}

// Notice says why the last session ended, for the picker.
type Notice struct {
	Profile string    `json:"profile"`
	Reason  string    `json:"reason"` // run_hours, daily_limit, turn, switched, removed
	At      time.Time `json:"at"`
}

// Daemon is khoj-profiles.
type Daemon struct {
	cfg Config

	mu        sync.Mutex
	st        *store.State
	stErr     error
	dev       *policyd.State
	devErr    error
	active    string // profile id, "" for the picker
	picker    bool   // profiles mode: the kiosk runs the picker between sessions
	lastTick  time.Time
	lastSaved time.Time
	dirty     bool
	notice    *Notice
	lastRules string

	// pickerBlocked: the picker session was last started while khoj-policyd blocked the computer, so its time-over
	// page (its EnvironmentFile wins over our URL) may be showing instead of the picker.
	pickerBlocked bool

	pinMu sync.Mutex // PIN checks run one at a time
	wake  chan struct{}
}

// New loads the state. An unreadable state file is not an error here: the
// daemon starts, refuses every session and says state_error.
func New(cfg Config) *Daemon {
	if cfg.Now == nil {
		cfg.Now = time.Now
	}
	if cfg.Location == nil {
		cfg.Location = time.Local
	}
	if cfg.PolicydWait == 0 {
		cfg.PolicydWait = 45 * time.Second
	}
	if cfg.TickEvery == 0 {
		cfg.TickEvery = 15 * time.Second
	}
	if cfg.PickerURL == "" {
		cfg.PickerURL = "http://127.0.0.1:8740/"
	}
	if cfg.HomeURL == "" {
		cfg.HomeURL = "http://127.0.0.1:8730/"
	}
	if cfg.ParentURL == "" {
		cfg.ParentURL = "http://127.0.0.1:8740/parent/"
	}
	if cfg.GreeterUser == "" {
		cfg.GreeterUser = "khoj-greeter"
	}
	d := &Daemon{cfg: cfg, wake: make(chan struct{}, 1)}
	d.st, d.stErr = store.Load(cfg.StatePath)
	if d.stErr != nil {
		cfg.Log.Error("state file unreadable; no profile can start until it is repaired or removed", "path", cfg.StatePath, "err", d.stErr)
	}
	return d
}

func (d *Daemon) now() time.Time { return d.cfg.Now().In(d.cfg.Location) }

// ActiveFile is the runtime record of the active profile, for khoj-policyd
// and khoj-web (docs/contracts.md).
type ActiveFile struct {
	Schema          int        `json:"schema"`
	Profile         *string    `json:"profile"`
	User            string     `json:"user"`
	Kind            string     `json:"kind,omitempty"`
	Name            string     `json:"name,omitempty"`
	TimeLeftMinutes *int       `json:"time_left_minutes"`
	NextChange      *time.Time `json:"next_change"`
}

func (d *Daemon) activePath() string { return filepath.Join(d.cfg.RunDir, "profile.json") }

// Start decides the session at boot (or after a restart of the daemon) and
// must run before the kiosk starts: profiles mode when the computer is
// onboarded, otherwise the image's own student session is left alone.
func (d *Daemon) Start(ctx context.Context) {
	var dev *policyd.State
	var err error
	// policyd starts beside us (the unit is not ordered after it): ask every 100 ms until it answers, so the
	// kiosk, which waits for both, starts right after policyd is up.
	deadline := time.Now().Add(d.cfg.PolicydWait) // wall time: tests set a fixed Now
	for {
		if dev, err = d.cfg.Policyd.State(ctx); err == nil || !time.Now().Before(deadline) {
			break
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(100 * time.Millisecond):
		}
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	d.dev, d.devErr = dev, err
	d.lastTick = d.now()
	if err != nil {
		d.cfg.Log.Warn("policyd unreachable at start; leaving the kiosk session as it is", "err", err)
		return
	}
	if !dev.Onboarded {
		d.cfg.Log.Info("not onboarded yet: the kiosk runs the setup as the student user")
		return
	}
	d.enterPickerModeLocked(ctx, false)
}

// enterPickerModeLocked turns profiles mode on. A profile that was active
// before a daemon restart stays active.
func (d *Daemon) enterPickerModeLocked(ctx context.Context, restart bool) {
	d.picker = true
	if d.stErr == nil {
		d.seedLocked()
	}
	var prev ActiveFile
	if b, err := os.ReadFile(d.activePath()); d.cfg.RunDir != "" && err == nil && json.Unmarshal(b, &prev) == nil && prev.Profile != nil {
		if p := d.st.Find(*prev.Profile); p != nil && d.stErr == nil && d.cfg.System.SessionActive() {
			d.active = p.ID
			d.cfg.Log.Info("keeping the active profile", "profile", p.ID)
			d.writeActiveLocked()
			return
		}
	}
	d.active = ""
	d.startPickerLocked(ctx, restart)
	d.writeActiveLocked()
}

func (d *Daemon) startPickerLocked(ctx context.Context, restart bool) {
	d.pickerBlocked = d.dev != nil && !d.dev.NowAllowed
	if err := d.cfg.System.SetSession(ctx, d.pickerSession(), restart); err != nil {
		d.cfg.Log.Error("could not set the picker session", "err", err)
	}
}

// pickerSession is the profile picker: always the kiosk (a full-screen page),
// as the greeter user.
func (d *Daemon) pickerSession() system.Session {
	return system.Session{Unit: system.KioskUnit, User: d.cfg.GreeterUser, URL: d.cfg.PickerURL}
}

// sessionKind is where p works (store.SessionDesktop or store.SessionKiosk).
func (d *Daemon) sessionKind(p *store.Profile) string {
	k := p.Session
	if k == "" {
		k = store.SessionDesktop
		if p.Kind == store.KindParent {
			k = store.SessionKiosk
		}
	}
	if k == store.SessionDesktop && !d.cfg.System.HasDesktop() {
		k = store.SessionKiosk
	}
	return k
}

// sessionFor is the session that p's start runs.
func (d *Daemon) sessionFor(p *store.Profile) system.Session {
	s := system.Session{Unit: system.KioskUnit, User: p.User, URL: d.cfg.HomeURL, Profile: p.ID}
	if p.Kind == store.KindParent {
		s.URL = d.cfg.ParentURL
	}
	if d.sessionKind(p) == store.SessionDesktop {
		s.Unit = system.DesktopUnit
	}
	if uid, ok := d.cfg.System.UserUID(p.User); ok {
		s.UID = uid
	}
	return s
}

// seedLocked makes the first profiles once: the image's student user (so a
// computer that had no profiles keeps its child's home and progress) and the
// Parent corner. Profiles a guardian removes later stay removed.
func (d *Daemon) seedLocked() {
	if d.st.Seeded {
		return
	}
	d.st.Seeded = true
	hasKind := func(k string) bool {
		return slices.ContainsFunc(d.st.Profiles, func(p store.Profile) bool { return p.Kind == k })
	}
	if !hasKind(store.KindStudent) && d.st.Find(store.LegacyID) == nil {
		d.st.Profiles = append([]store.Profile{{
			ID: store.LegacyID, Kind: store.KindStudent, Avatar: "kite", User: store.UserFor(store.LegacyID),
			Source: store.SourceLocal, Created: d.now(),
		}}, d.st.Profiles...)
	}
	if !hasKind(store.KindParent) && d.st.Find(store.ParentID) == nil && len(d.st.Profiles) < store.MaxProfiles {
		d.st.Profiles = append(d.st.Profiles, store.Profile{
			ID: store.ParentID, Kind: store.KindParent, Avatar: "lotus", User: store.UserFor(store.ParentID),
			Source: store.SourceLocal, Created: d.now(),
		})
	}
	d.dirty = true
	d.saveLocked(true)
}

// Run ticks until ctx ends.
func (d *Daemon) Run(ctx context.Context) {
	t := time.NewTicker(d.cfg.TickEvery)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			d.mu.Lock()
			d.saveLocked(true)
			d.mu.Unlock()
			return
		case <-t.C:
		case <-d.wake:
		}
		d.Tick(ctx)
	}
}

// Wake asks for a tick now.
func (d *Daemon) Wake() {
	select {
	case d.wake <- struct{}{}:
	default:
	}
}

// Tick refreshes the device state, counts the active profile's time and ends
// its session when its time is over.
func (d *Daemon) Tick(ctx context.Context) {
	dev, err := d.cfg.Policyd.State(ctx)
	d.mu.Lock()
	defer d.mu.Unlock()
	if err == nil {
		d.dev, d.devErr = dev, nil
		d.syncRemoteLocked()
		// The picker started under khoj-policyd's block (a child's time ran out on its count), and the block is
		// lifted: start the picker again so it does not stay on the time-over page. khoj-policyd also restarts the
		// session when the block ends; this covers it being late, or not doing it.
		if d.picker && d.active == "" && d.pickerBlocked && dev.NowAllowed {
			d.cfg.Log.Info("the computer is no longer blocked: starting the picker again")
			d.startPickerLocked(ctx, true)
		}
	} else {
		d.devErr = err
	}
	now := d.now()
	elapsed := now.Sub(d.lastTick)
	d.lastTick = now
	if elapsed < 0 || elapsed > 2*d.cfg.TickEvery+30*time.Second {
		elapsed = 0 // clock change or suspend: do not count the gap
	}
	if d.stErr == nil {
		if p := d.st.Find(d.active); p != nil && d.cfg.System.SessionActive() {
			if d.dev == nil || d.dev.NowAllowed || p.Kind == store.KindParent {
				before := d.st.Usage[p.ID][sched.DateKey(now)] / 60
				d.st.AddUsage(p.ID, sched.DateKey(now), int64(elapsed.Round(time.Second)/time.Second))
				if d.st.Usage[p.ID][sched.DateKey(now)]/60 != before {
					d.dirty = true
				}
			}
			// "device" is khoj-policyd's own time-over screen, which it shows itself.
			if v := d.viewLocked(p, now); !v.NowAllowed && p.Kind == store.KindStudent && *v.BlockedReason != "device" {
				// khoj-policyd's count of this child's time reached the limit before ours (it counts from its own
				// ticks): the day's time is used up, so that the child cannot start again on what our count has left.
				if r := d.rulesLocked(p); *v.BlockedReason == "daily_limit" && r.limit != nil {
					today := sched.DateKey(now)
					if need := int64(*r.limit+d.st.Extra[p.ID][today]) * 60; d.st.Usage[p.ID][today] < need {
						d.st.AddUsage(p.ID, today, need-d.st.Usage[p.ID][today])
						d.dirty = true
					}
				}
				d.endLocked(ctx, *v.BlockedReason)
			}
		}
		d.st.Prune(now, 62)
		d.saveLocked(false)
	}
	d.applyRulesLocked(ctx)
	d.writeActiveLocked()
}

func (d *Daemon) endLocked(ctx context.Context, reason string) {
	if d.active == "" {
		return
	}
	d.cfg.Log.Info("ending session", "profile", d.active, "reason", reason)
	d.notice = &Notice{Profile: d.active, Reason: reason, At: d.now()}
	d.active = ""
	d.dirty = true
	d.saveLocked(true)
	// profile.json first: khoj-policyd then counts no one's time and lifts a block that was this profile's.
	d.writeActiveLocked()
	d.startPickerLocked(ctx, true)
}

func (d *Daemon) saveLocked(force bool) {
	if d.stErr != nil || !d.dirty {
		return
	}
	if !force && d.now().Sub(d.lastSaved) < time.Minute {
		return
	}
	if err := store.Save(d.cfg.StatePath, d.st); err != nil {
		d.cfg.Log.Error("could not save state", "err", err)
		return
	}
	d.dirty = false
	d.lastSaved = d.now()
}

func (d *Daemon) writeActiveLocked() {
	if d.cfg.RunDir == "" {
		return
	}
	af := ActiveFile{Schema: 1}
	if p := d.st.Find(d.active); p != nil && d.stErr == nil {
		v := d.viewLocked(p, d.now())
		af.Profile, af.User, af.Kind, af.Name = &p.ID, p.User, p.Kind, p.Name
		af.TimeLeftMinutes, af.NextChange = v.TimeLeftMinutes, v.NextChange
	} else if d.picker {
		af.User = d.cfg.GreeterUser
	} else {
		return
	}
	b, _ := json.Marshal(af)
	os.MkdirAll(d.cfg.RunDir, 0o755)
	if old, err := os.ReadFile(d.activePath()); err == nil && string(old) == string(b) {
		return
	}
	if err := store.WriteAtomic(d.activePath(), b, 0o644); err != nil {
		d.cfg.Log.Warn("could not write profile.json", "err", err)
	}
}

// applyRulesLocked loads the per-user rules for apps each student may not
// use. Parents and the picker get none.
func (d *Daemon) applyRulesLocked(ctx context.Context) {
	if d.stErr != nil {
		return
	}
	rules := map[int][]int{}
	for i := range d.st.Profiles {
		p := &d.st.Profiles[i]
		if p.Kind != store.KindStudent {
			continue
		}
		uid, ok := d.cfg.System.UserUID(p.User)
		if !ok {
			continue
		}
		apps := d.rulesLocked(p).apps
		for app, port := range AppPorts {
			if !slices.Contains(apps, app) {
				rules[uid] = append(rules[uid], port)
			}
		}
	}
	key, _ := json.Marshal(rules)
	if string(key) == d.lastRules {
		return
	}
	if err := d.cfg.System.BlockApps(ctx, rules); err != nil {
		if !errors.Is(err, system.ErrNoNft) || d.lastRules == "" {
			d.cfg.Log.Warn("per-profile app rules not loaded", "err", err)
		}
	}
	d.lastRules = string(key)
}

// rules are a profile's effective rules.
type rules struct {
	limit    *int
	runHours []sched.Range
	apps     []string
}

func (d *Daemon) rulesLocked(p *store.Profile) rules {
	var r rules
	var devPol policyd.Policy
	if d.dev != nil {
		devPol = d.dev.Policy
	}
	if p.Kind == store.KindParent {
		return rules{runHours: nil, apps: allApps(devPol.AllowedApps)}
	}
	r.limit = devPol.DailyLimitMinutes
	if p.DailyLimitMinutes != nil {
		r.limit = p.DailyLimitMinutes
	}
	if p.NoLimit {
		r.limit = nil
	}
	r.runHours = devPol.RunHours
	if p.RunHours != nil {
		r.runHours = *p.RunHours
	}
	if devPol.AllowedApps != nil {
		r.apps = devPol.AllowedApps
	} else {
		r.apps = []string{"khoj-browser", "khoj-books", "khoj-tutor", "khoj-coding", "khoj-wiki"}
	}
	if p.AllowedApps != nil {
		r.apps = *p.AllowedApps
	}
	return r
}

func allApps(dev []string) []string {
	out := []string{"khoj-browser", "khoj-books", "khoj-tutor", "khoj-coding", "khoj-wiki"}
	for _, a := range dev {
		if !slices.Contains(out, a) {
			out = append(out, a)
		}
	}
	return out
}

// View is a profile as the API shows it.
type View struct {
	ID                string        `json:"id"`
	Name              string        `json:"name"`
	Kind              string        `json:"kind"`
	Avatar            string        `json:"avatar"`
	HasPIN            bool          `json:"has_pin"`
	Source            string        `json:"source"`
	Active            bool          `json:"active"`
	UsedMinutesToday  int           `json:"used_minutes_today"`
	ExtraMinutesToday int           `json:"extra_minutes_today"`
	DailyLimitMinutes *int          `json:"daily_limit_minutes"`
	TimeLeftMinutes   *int          `json:"time_left_minutes"`
	NowAllowed        bool          `json:"now_allowed"`
	BlockedReason     *string       `json:"blocked_reason"`
	NextChange        *time.Time    `json:"next_change"`
	RunHours          []sched.Range `json:"run_hours"`
	AllowedApps       []string      `json:"allowed_apps"`
	Own               OwnRules      `json:"own_rules"`
	Session           string        `json:"session"`     // where it runs now: desktop or kiosk
	SessionSetting    string        `json:"session_set"` // the guardian's choice; "" is automatic
	TurnUntil         *time.Time    `json:"turn_until,omitempty"`
}

// OwnRules are the profile's own settings; null means "as the device policy".
type OwnRules struct {
	DailyLimitMinutes *int           `json:"daily_limit_minutes"` // 0: no limit
	RunHours          *[]sched.Range `json:"run_hours"`
	AllowedApps       *[]string      `json:"allowed_apps"`
}

func ptr[T any](v T) *T { return &v }

func (d *Daemon) viewLocked(p *store.Profile, now time.Time) View {
	r := d.rulesLocked(p)
	today := sched.DateKey(now)
	used := int(d.st.Usage[p.ID][today] / 60)
	extra := d.st.Extra[p.ID][today]
	v := View{ID: p.ID, Name: p.Name, Kind: p.Kind, Avatar: p.Avatar, HasPIN: p.PinHash != "", Source: p.Source,
		Active: d.active == p.ID, UsedMinutesToday: used, ExtraMinutesToday: extra, DailyLimitMinutes: r.limit,
		NowAllowed: true, RunHours: r.runHours, AllowedApps: r.apps,
		Own:     OwnRules{DailyLimitMinutes: p.DailyLimitMinutes, RunHours: p.RunHours, AllowedApps: p.AllowedApps},
		Session: d.sessionKind(p), SessionSetting: p.Session}
	if p.NoLimit {
		v.Own.DailyLimitMinutes = ptr(0)
	}
	if v.RunHours == nil {
		v.RunHours = []sched.Range{}
	}
	if p.Kind == store.KindParent {
		return v
	}
	block := func(reason string) {
		if v.NowAllowed {
			v.NowAllowed = false
			v.BlockedReason = ptr(reason)
		}
	}
	var next []time.Time
	if r.limit != nil {
		left := max(*r.limit+extra-used, 0)
		v.TimeLeftMinutes = &left
		if left == 0 {
			block("daily_limit")
		} else if v.Active {
			next = append(next, now.Add(time.Duration(left)*time.Minute))
		}
	}
	if !sched.Within(r.runHours, now) {
		block("run_hours")
	}
	if c, ok := sched.NextChange(r.runHours, now); ok {
		next = append(next, c)
	}
	if owner, until, ok := d.turnLocked(now); ok {
		if owner == p.ID {
			v.TurnUntil = &until
		} else if d.st.Rota.Strict {
			block("turn")
		}
		next = append(next, until)
	} else if _, start, ok := d.nextTurnLocked(now); ok {
		next = append(next, start)
	}
	if d.dev != nil && !d.dev.NowAllowed {
		// khoj-policyd counts the active child's own time and applies the profile's run hours and daily limit
		// (effective_policy), so its daily_limit and run_hours are this profile's own: end the session as for our own
		// count (it may be a tick ahead of ours). Anything else (a guardian's lock, a state error) is the device's.
		if r := d.dev.BlockedReason; v.Active && r != nil && (*r == "daily_limit" || *r == "run_hours") {
			block(*r)
		} else {
			block("device")
		}
	}
	if r.limit != nil || len(next) > 0 {
		next = append(next, sched.NextMidnight(now))
	}
	if len(next) > 0 {
		m := slices.MinFunc(next, func(a, b time.Time) int { return a.Compare(b) })
		v.NextChange = &m
	}
	return v
}

// turnLocked is the rota slot holding now: its profile and end.
func (d *Daemon) turnLocked(now time.Time) (string, time.Time, bool) {
	ranges := make([]sched.Range, len(d.st.Rota.Slots))
	for i, s := range d.st.Rota.Slots {
		ranges[i] = s.Range
	}
	i, end := sched.Current(ranges, now)
	if i < 0 || d.st.Find(d.st.Rota.Slots[i].Profile) == nil {
		return "", time.Time{}, false
	}
	return d.st.Rota.Slots[i].Profile, end, true
}

func (d *Daemon) nextTurnLocked(now time.Time) (string, time.Time, bool) {
	ranges := make([]sched.Range, len(d.st.Rota.Slots))
	for i, s := range d.st.Rota.Slots {
		ranges[i] = s.Range
	}
	i, start := sched.Next(ranges, now)
	if i < 0 {
		return "", time.Time{}, false
	}
	return d.st.Rota.Slots[i].Profile, start, true
}

// syncRemoteLocked applies profiles set on the dashboard. They arrive in the
// device policy's optional "profiles" and "rota" fields, which khoj-policyd
// passes through (docs/contracts.md). Without them nothing changes.
func (d *Daemon) syncRemoteLocked() {
	if d.stErr != nil || d.dev == nil || len(d.dev.Policy.Profiles) == 0 {
		return
	}
	var remote []map[string]json.RawMessage
	if err := json.Unmarshal(d.dev.Policy.Profiles, &remote); err != nil {
		d.cfg.Log.Warn("dashboard profiles unreadable", "err", err)
		return
	}
	seen := map[string]bool{}
	for _, m := range remote {
		in, err := parseInput(m, false)
		if err != nil || in.ID == "" {
			d.cfg.Log.Warn("dashboard profile skipped", "err", err)
			continue
		}
		seen[in.ID] = true
		p := d.st.Find(in.ID)
		if p == nil {
			if len(d.st.Profiles) >= store.MaxProfiles {
				continue
			}
			d.st.Profiles = append(d.st.Profiles, store.Profile{ID: in.ID, Kind: store.KindStudent, Avatar: "star",
				User: store.UserFor(in.ID), Source: store.SourceDashboard, Created: d.now()})
			p = &d.st.Profiles[len(d.st.Profiles)-1]
		}
		before, _ := json.Marshal(p)
		in.applyTo(p, true)
		p.Source = store.SourceDashboard
		if after, _ := json.Marshal(p); string(after) != string(before) {
			d.dirty = true
		}
	}
	for _, p := range slices.Clone(d.st.Profiles) {
		if p.Source == store.SourceDashboard && !seen[p.ID] && p.ID != d.active {
			d.st.Remove(p.ID)
			d.dirty = true
		}
	}
	if len(d.dev.Policy.Rota) > 0 {
		var r store.Rota
		if json.Unmarshal(d.dev.Policy.Rota, &r) == nil && validRota(d.st, r) == nil {
			if r.Slots == nil {
				r.Slots = []store.Slot{}
			}
			a, _ := json.Marshal(r)
			b, _ := json.Marshal(d.st.Rota)
			if string(a) != string(b) {
				d.st.Rota = r
				d.dirty = true
			}
		}
	}
}
