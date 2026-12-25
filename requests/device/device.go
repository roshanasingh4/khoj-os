// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package device is khoj-requests, the Requests system on the computer. The
// student's screens ask it (http://127.0.0.1:8748, also under khoj-web's
// /api/requests/); it sends the request to the parent dashboard or the
// school, waits for the answer on a long poll, and carries out what was
// approved through khoj-policyd's admin socket. Offline, a guardian can
// answer on the computer with the PIN, or the school admin with theirs.
package device

import (
	"context"
	"crypto/rand"
	"encoding/base32"
	"encoding/json"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/roshanasingh4/khoj-os/requests"
)

// Relay states of a request on the computer.
const (
	RelayQueued  = "queued"  // not sent yet (offline, or just made)
	RelaySent    = "sent"    // the approver's dashboard has it
	RelayLocal   = "local"   // no dashboard for its approver: decided on this computer
	RelayRefused = "refused" // the dashboard refused it (exam mode, for example)
)

// Apply states.
const (
	ApplyWaiting = "waiting" // extra hours: kept for its day, used when time runs out
	ApplyStore   = "store"   // an app: the store installs it
	ApplyPolicy  = "policy"  // the dashboard changed the policy (a site, an app's place in allowed_apps)
	ApplyUnused  = "unused"  // extra hours whose day passed without being needed
)

// Local is a request as the computer keeps it (/var/lib/khoj-requests/requests.json).
type Local struct {
	requests.Ask
	State      requests.State    `json:"state"`
	Approver   requests.Role     `json:"approver"`
	CreatedAt  time.Time         `json:"created_at"`
	ExpiresAt  time.Time         `json:"expires_at"`
	DecidedAt  time.Time         `json:"decided_at,omitzero"`
	DecidedBy  *requests.Decider `json:"decided_by,omitempty"`
	Version    int64             `json:"version"`
	Relay      string            `json:"relay"`
	RelayError string            `json:"relay_error,omitempty"`
	Target     string            `json:"target,omitempty"` // "dashboard" or "school"
	Applied    string            `json:"applied,omitempty"`
	ApplyError string            `json:"apply_error,omitempty"`
	// Reported: the server knows the apply result or the decision made here.
	AppliedReported bool `json:"applied_reported,omitempty"`
	DecidedReported bool `json:"decided_reported,omitempty"`
	Notified        bool `json:"notified,omitempty"`
}

// Config configures the service.
type Config struct {
	StateDir  string // /var/lib/khoj-requests
	Catalog   string // the store catalog, /usr/share/khoj-os/store/catalog.json
	NotifyDir string // /run/khoj-notify: system notices the shell shows
	// Server and TokenFile override the dashboard link (tests and CI).
	Server    string
	TokenFile string
	Policyd   *Policyd
	Now       func() time.Time
	Location  *time.Location
	Log       *slog.Logger
	Limits    map[requests.Kind]requests.Limit
	// PollWait is the long poll's wait in seconds (default 25).
	PollWait int
}

// Service is khoj-requests.
type Service struct {
	cfg  Config
	cat  *Catalog
	mu   sync.Mutex
	reqs []*Local
	kick chan struct{}
	http *http.Client

	pmu   sync.Mutex
	polls map[string]bool // long polls running, by target
	pwg   sync.WaitGroup  // the long polls, so Run returns after them
}

// New loads the state and the catalog.
func New(cfg Config) (*Service, error) {
	if cfg.Now == nil {
		cfg.Now = time.Now
	}
	if cfg.Location == nil {
		loc, err := time.LoadLocation("Asia/Kolkata")
		if err != nil {
			loc = time.FixedZone("IST", 5*3600+1800)
		}
		cfg.Location = loc
	}
	if cfg.Log == nil {
		cfg.Log = slog.Default()
	}
	if cfg.Limits == nil {
		cfg.Limits = requests.DefaultLimits
	}
	if cfg.PollWait == 0 {
		cfg.PollWait = 25
	}
	if err := os.MkdirAll(cfg.StateDir, 0o700); err != nil {
		return nil, err
	}
	s := &Service{cfg: cfg, kick: make(chan struct{}, 1), polls: map[string]bool{}, http: &http.Client{Timeout: time.Duration(cfg.PollWait+10) * time.Second}}
	s.cat = LoadCatalog(cfg.Catalog)
	b, err := os.ReadFile(s.path())
	if err == nil {
		if err := json.Unmarshal(b, &s.reqs); err != nil {
			cfg.Log.Warn("requests state unreadable; starting empty", "err", err)
			s.reqs = nil
		}
	}
	return s, nil
}

func (s *Service) path() string { return filepath.Join(s.cfg.StateDir, "requests.json") }

// saveLocked writes the state atomically. Requests finished more than 30
// days ago are dropped.
func (s *Service) saveLocked() {
	cut := s.cfg.Now().AddDate(0, 0, -30)
	s.reqs = slices.DeleteFunc(s.reqs, func(r *Local) bool { return r.State.Final() && r.CreatedAt.Before(cut) })
	b, err := json.MarshalIndent(s.reqs, "", " ")
	if err != nil {
		return
	}
	tmp := s.path() + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		s.cfg.Log.Warn("saving requests failed", "err", err)
		return
	}
	if f, err := os.Open(tmp); err == nil {
		_ = f.Sync()
		_ = f.Close()
	}
	if err := os.Rename(tmp, s.path()); err != nil {
		s.cfg.Log.Warn("saving requests failed", "err", err)
	}
}

func (s *Service) wake() {
	select {
	case s.kick <- struct{}{}:
	default:
	}
}

func (s *Service) findLocked(id string) *Local {
	for _, r := range s.reqs {
		if r.ID == id {
			return r
		}
	}
	return nil
}

func newID() string {
	b := make([]byte, 15)
	_, _ = rand.Read(b)
	return "r" + strings.ToLower(base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(b))
}

// apiErr makes an API error.
func apiErr(status int, code string) *requests.Error {
	return &requests.Error{Status: status, Code: code}
}

// AskBody is what a screen sends to ask.
type AskBody struct {
	Kind    requests.Kind `json:"kind"`
	Minutes int           `json:"minutes,omitempty"`
	App     string        `json:"app,omitempty"`
	Domain  string        `json:"domain,omitempty"`
	Date    string        `json:"date,omitempty"`
	Reason  string        `json:"reason,omitempty"`
	// Name and From are what the store sends (docs/contracts.md, "Khoj
	// Apps"); the app's name always comes from the catalog, so both are
	// accepted and not used.
	Name string `json:"name,omitempty"`
	From string `json:"from,omitempty"`
}

// Ask makes a request for the child at the computer.
func (s *Service) Ask(ctx context.Context, b AskBody) (*Local, bool, error) {
	st, err := s.cfg.Policyd.State(ctx)
	if err != nil {
		return nil, false, apiErr(http.StatusServiceUnavailable, "policy_unavailable")
	}
	if !st.Onboarded {
		return nil, false, apiErr(http.StatusConflict, "not_onboarded")
	}
	c := st.Context()
	if c.Exam {
		return nil, false, requests.ErrExamMode
	}
	a := requests.Ask{ID: newID(), Kind: b.Kind, Minutes: b.Minutes, Domain: b.Domain, Date: b.Date, Reason: b.Reason,
		Profile: st.Profile(), Context: c}
	if b.Kind == requests.AppInstall {
		app, ok := s.cat.App(b.App)
		if !ok {
			return nil, false, &requests.Error{Status: http.StatusBadRequest, Code: "bad_app", Field: "app"}
		}
		// The name and tags come from the store catalog in the image, never
		// from the screen, so an auto-approve rule on "learning" can't be fooled.
		a.App, a.AppName, a.AppTags = app.ID, app.Name, app.Tags
	}
	now := s.cfg.Now()
	if err := a.Normalize(now.In(s.cfg.Location)); err != nil {
		return nil, false, err
	}
	role, err := requests.Route(a.Kind, a.Context)
	if err != nil {
		return nil, false, err
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	n, oldest := 0, time.Time{}
	for _, r := range s.reqs {
		s.expireLocked(r, now)
		if r.State == requests.Pending && r.Subject() == a.Subject() && r.Profile == a.Profile {
			return snap(r), false, nil
		}
		if r.Kind == a.Kind && now.Sub(r.CreatedAt) < time.Hour {
			n++
			if oldest.IsZero() || r.CreatedAt.Before(oldest) {
				oldest = r.CreatedAt
			}
		}
	}
	lim := s.cfg.Limits[a.Kind]
	if lim.PerHour > 0 && n >= lim.PerHour {
		wait := int(oldest.Add(time.Hour).Sub(now).Seconds()) + 1
		return nil, false, &requests.Error{Status: http.StatusTooManyRequests, Code: "rate_limited", RetryAfter: max(wait, 1)}
	}
	exp := now.Add(lim.Expiry)
	if a.Kind == requests.ExtraHours {
		if d, err := time.ParseInLocation(time.DateOnly, a.Date, s.cfg.Location); err == nil && d.AddDate(0, 0, 1).Before(exp) {
			exp = d.AddDate(0, 0, 1)
		}
	}
	r := &Local{Ask: a, State: requests.Pending, Approver: role, CreatedAt: now.UTC(), ExpiresAt: exp.UTC(), Relay: RelayQueued}
	s.reqs = append(s.reqs, r)
	s.saveLocked()
	s.wake()
	return snap(r), true, nil
}

func (s *Service) expireLocked(r *Local, now time.Time) bool {
	if r.State == requests.Pending && !now.Before(r.ExpiresAt) {
		r.State = requests.Expired
		return true
	}
	return false
}

// List returns the requests, newest first; profile limits them to one
// student (lab computers), kind to one kind.
func (s *Service) List(profile string, kind requests.Kind) []Local {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.cfg.Now()
	changed := false
	var out []Local
	for i := len(s.reqs) - 1; i >= 0; i-- {
		r := s.reqs[i]
		if s.expireLocked(r, now) {
			changed = true
		}
		if (profile != "" && r.Profile != profile) || (kind != "" && r.Kind != kind) {
			continue
		}
		out = append(out, *r)
	}
	if changed {
		s.saveLocked()
	}
	return out
}

// Get returns one request.
func (s *Service) Get(id string) (Local, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	r := s.findLocked(id)
	if r == nil {
		return Local{}, false
	}
	return *r, true
}

// Cancel takes a pending request back.
func (s *Service) Cancel(id string) (*Local, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	r := s.findLocked(id)
	if r == nil {
		return nil, requests.ErrNotFound
	}
	if r.State != requests.Pending {
		return snap(r), requests.ErrAlreadyDecided
	}
	r.State, r.DecidedAt = requests.Cancelled, s.cfg.Now().UTC()
	if r.Relay == RelaySent {
		r.DecidedReported = false // tells the server below
	}
	s.saveLocked()
	s.wake()
	return snap(r), nil
}

// DecideHere is the offline fallback: a guardian (or the school admin)
// answers on the computer with their PIN, checked by khoj-policyd.
func (s *Service) DecideHere(ctx context.Context, id string, approve bool, pin string) (*Local, error) {
	st, err := s.cfg.Policyd.State(ctx)
	if err != nil {
		return nil, apiErr(http.StatusServiceUnavailable, "policy_unavailable")
	}
	s.mu.Lock()
	r := s.findLocked(id)
	if r == nil {
		s.mu.Unlock()
		return nil, requests.ErrNotFound
	}
	s.expireLocked(r, s.cfg.Now())
	if r.State != requests.Pending {
		c := *r
		s.mu.Unlock()
		return &c, requests.ErrAlreadyDecided
	}
	approver := r.Approver
	s.mu.Unlock()

	role, err := s.cfg.Policyd.CheckPIN(ctx, pin, st.Context().Ownership)
	if err != nil {
		return nil, err
	}
	if !(requests.Actor{Roles: []requests.Role{role}}).MayDecide(approver) {
		return nil, requests.ErrNotYours
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	r = s.findLocked(id)
	if r == nil || r.State != requests.Pending {
		return snap(r), requests.ErrAlreadyDecided
	}
	r.State = requests.Denied
	if approve {
		r.State = requests.Approved
	}
	r.DecidedAt = s.cfg.Now().UTC()
	r.DecidedBy = &requests.Decider{Role: role, Via: requests.ViaComputer}
	r.DecidedReported = r.Relay != RelaySent && r.Relay != RelayQueued
	if r.Relay == RelayQueued {
		r.Relay = RelayLocal
	}
	s.saveLocked()
	s.wake()
	return snap(r), nil
}

// MarkApplied is the store reporting that it installed (or failed to
// install) an approved app.
func (s *Service) MarkApplied(id, result, code string) (*Local, error) {
	if result != requests.AppliedDone && result != requests.AppliedFailed {
		return nil, &requests.Error{Status: http.StatusBadRequest, Code: "bad_request", Field: "result"}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	r := s.findLocked(id)
	if r == nil || r.Kind != requests.AppInstall {
		return nil, requests.ErrNotFound
	}
	if r.State != requests.Approved {
		return snap(r), requests.ErrAlreadyDecided
	}
	if r.Applied != requests.AppliedDone {
		r.Applied, r.ApplyError, r.AppliedReported = result, code, false
		s.saveLocked()
		s.wake()
	}
	return snap(r), nil
}

// Run does the background work until ctx ends: expiry, sending requests,
// the long poll for answers, carrying out approvals and reporting back.
func (s *Service) Run(ctx context.Context) {
	tick := time.NewTicker(2 * time.Second)
	defer tick.Stop()
	defer s.pwg.Wait()
	for {
		s.step(ctx)
		// One long poll per dashboard while it has requests waiting.
		for _, target := range []string{"dashboard", "school"} {
			if !s.waitingOn(target) {
				continue
			}
			s.pmu.Lock()
			running := s.polls[target]
			s.polls[target] = true
			s.pmu.Unlock()
			if running {
				continue
			}
			s.pwg.Add(1)
			go func(t string) {
				defer s.pwg.Done()
				s.poll(ctx, t)
				s.pmu.Lock()
				delete(s.polls, t)
				s.pmu.Unlock()
				s.wake()
			}(target)
		}
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		case <-s.kick:
		}
	}
}

// Busy reports whether a request still has work here that Run does without
// anyone asking: a pending one (sent, long-polled for its answer, expired),
// an approval to carry out or extra hours waiting for their day, a decision
// or result not yet reported, or an answer not yet shown. A socket-activated
// khoj-requests does not exit for being idle while it is true
// (cmd/khoj-requests).
func (s *Service) Busy() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, r := range s.reqs {
		switch {
		case r.State == requests.Pending,
			r.State == requests.Approved && r.Applied == "",
			r.Applied == ApplyWaiting,
			r.Relay == RelaySent && r.State.Final() && !r.DecidedReported,
			r.Relay == RelaySent && !r.AppliedReported && (r.Applied == requests.AppliedDone || r.Applied == requests.AppliedFailed),
			r.State.Final() && !r.Notified && r.State != requests.Cancelled:
			return true
		}
	}
	return false
}

func (s *Service) waitingOn(target string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, r := range s.reqs {
		if r.Target == target && r.Relay == RelaySent && r.State == requests.Pending {
			return true
		}
	}
	return false
}

// step: expire, send what is queued, report what changed here, apply
// approvals and show notices.
func (s *Service) step(ctx context.Context) {
	now := s.cfg.Now()
	s.mu.Lock()
	changed := false
	var todo []Local
	for _, r := range s.reqs {
		if s.expireLocked(r, now) {
			changed = true
		}
		todo = append(todo, *r)
	}
	if changed {
		s.saveLocked()
	}
	s.mu.Unlock()

	var links Links
	needLinks := false
	for _, r := range todo {
		if r.Relay == RelayQueued || !r.DecidedReported && r.State.Final() || !r.AppliedReported && r.Applied != "" {
			needLinks = true
		}
	}
	if needLinks {
		links = s.links(ctx)
	}
	for _, r := range todo {
		switch {
		case r.Relay == RelayQueued && r.State == requests.Pending:
			s.send(ctx, links, r)
		case r.Relay == RelaySent && r.State.Final() && !r.DecidedReported:
			s.reportDecision(ctx, links, r)
		}
		if r.State == requests.Approved && r.Applied == "" || r.Applied == ApplyWaiting {
			s.apply(ctx, r)
		}
		if r.Relay == RelaySent && !r.AppliedReported && (r.Applied == requests.AppliedDone || r.Applied == requests.AppliedFailed) {
			s.reportApplied(ctx, links, r)
		}
		if r.State.Final() && !r.Notified && r.State != requests.Cancelled {
			s.notify(r)
		}
	}
}

func (s *Service) links(ctx context.Context) Links {
	if s.cfg.Server != "" {
		tok, err := os.ReadFile(s.cfg.TokenFile)
		if err != nil {
			return Links{}
		}
		l := &Link{URL: s.cfg.Server, Token: strings.TrimSpace(string(tok))}
		return Links{Dashboard: l, School: l}
	}
	l, _ := s.cfg.Policyd.Links(ctx)
	return l
}

// snap copies r (taken under the lock) so callers read it without the lock.
func snap(r *Local) *Local {
	if r == nil {
		return nil
	}
	c := *r
	if r.DecidedBy != nil {
		d := *r.DecidedBy
		c.DecidedBy = &d
	}
	c.AppTags = append([]string(nil), r.AppTags...)
	return &c
}

// update changes the stored copy of r under the lock.
func (s *Service) update(id string, fn func(*Local)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if r := s.findLocked(id); r != nil {
		fn(r)
		s.saveLocked()
	}
}
