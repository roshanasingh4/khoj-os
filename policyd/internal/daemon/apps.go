// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package daemon

import (
	"net/http"
	"slices"
	"sort"
	"time"

	"github.com/roshanasingh4/khoj-os/policyd/internal/policy"
	"github.com/roshanasingh4/khoj-os/policyd/internal/state"
)

// The app in front and per-app rules ("Foreground app reports" and
// "app_rules" in docs/contracts.md). khoj-policyd is told an app id by the
// shell and by the session's reporter; it never looks at the screen,
// window titles or addresses.

// Foreground reports.
const (
	FocusShell   = "shell"
	FocusSession = "session"
	// FocusTTL is how long a report counts.
	FocusTTL = 45 * time.Second
	// CloseEvery is how often an app over its rule that stays in front is
	// asked to close again.
	CloseEvery = 30 * time.Second
	// MaxReportApps is the most apps sent for one day.
	MaxReportApps = 50
)

type focusReport struct {
	app string // "" for nothing (home, settings)
	at  time.Duration
	set bool
}

// foreground is the last report from each source, on the boot clock.
type foreground struct {
	shell, session focusReport
	lastClose      map[string]time.Duration
}

// bootLocked is the boot clock now; d.mu must be held.
func (d *Daemon) bootLocked() time.Duration { return d.cfg.Clock.Read().Boot }

func (r focusReport) fresh(now time.Duration) bool {
	return r.set && now-r.at >= 0 && now-r.at < FocusTTL
}

// focusAppLocked returns the app in front: the session's app if it is not
// the browser, else the shell's view, else the browser.
func (d *Daemon) focusAppLocked() string {
	now := d.bootLocked()
	if s := d.fg.session; s.fresh(now) && s.app != "" && s.app != policy.BrowserApp {
		return s.app
	}
	if s := d.fg.shell; s.fresh(now) && s.app != "" {
		return s.app
	}
	return policy.BrowserApp
}

// addAppSecondsLocked counts secs for the app in front today.
func (d *Daemon) addAppSecondsLocked(now time.Time, secs int64) {
	if secs <= 0 {
		return
	}
	today := policy.DateKey(now, d.loc.Load())
	m := d.st.AppUsageSeconds[today]
	if m == nil {
		m = map[string]int64{}
		d.st.AppUsageSeconds[today] = m
	}
	m[d.focusAppLocked()] += secs
}

func (d *Daemon) pruneAppUsageLocked(now time.Time) {
	cut := policy.DateKey(now.AddDate(0, 0, -state.KeepDays), d.loc.Load())
	for k := range d.st.AppUsageSeconds {
		if k < cut {
			delete(d.st.AppUsageSeconds, k)
		}
	}
}

// appMinutesLocked is the per-app minutes for date to report: whole
// minutes, at least one, the MaxReportApps largest.
func (d *Daemon) appMinutesLocked(date string) map[string]int {
	type am struct {
		app string
		m   int
	}
	var list []am
	for app, secs := range d.st.AppUsageSeconds[date] {
		if m := min(int(secs/60), 1440); m > 0 && policy.ValidApp(app) {
			list = append(list, am{app, m})
		}
	}
	if len(list) == 0 {
		return nil
	}
	sort.Slice(list, func(i, j int) bool {
		if list[i].m != list[j].m {
			return list[i].m > list[j].m
		}
		return list[i].app < list[j].app
	})
	out := map[string]int{}
	for i, x := range list {
		if i == MaxReportApps {
			break
		}
		out[x.app] = x.m
	}
	return out
}

// appRuleLocked evaluates app's own rule now.
func (d *Daemon) appRuleLocked(app string, now time.Time) policy.AppStatus {
	today := policy.DateKey(now, d.loc.Load())
	used := time.Duration(d.st.AppUsageSeconds[today][app]) * time.Second
	return d.policyLocked().EvaluateApp(app, now, d.loc.Load(), used)
}

// browserPolicyLocked is the policy for the browser file: p (the policy
// in force) with the apps over their rule left out of allowed_apps, so
// their addresses are blocked.
func (d *Daemon) browserPolicyLocked(p policy.Policy, now time.Time) policy.Policy {
	if len(d.st.Policy.AppRules) == 0 {
		return p
	}
	p.AllowedApps = slices.DeleteFunc(slices.Clone(p.AllowedApps), func(app string) bool {
		return !d.appRuleLocked(app, now).Allowed
	})
	// A newer app allowed by default (allowed_apps_version) is not in
	// allowed_apps, so it is blocked by name instead.
	p.BlockedApps = slices.Clone(p.BlockedApps)
	for app := range p.AppRules {
		if !slices.Contains(p.BlockedApps, app) && !d.appRuleLocked(app, now).Allowed {
			p.BlockedApps = append(p.BlockedApps, app)
			slices.Sort(p.BlockedApps)
		}
	}
	return p
}

// appToCloseLocked returns the app in front if it may not be used now and
// was not asked to close in the last CloseEvery, else "".
func (d *Daemon) appToCloseLocked(now time.Time) string {
	app := d.focusAppLocked()
	if app == policy.BrowserApp || !d.st.Onboarded {
		return ""
	}
	if ok, _ := d.appAllowedLocked(app, now); ok {
		return ""
	}
	boot := d.bootLocked()
	if d.fg.lastClose == nil {
		d.fg.lastClose = map[string]time.Duration{}
	}
	if last, ok := d.fg.lastClose[app]; ok && boot-last >= 0 && boot-last < CloseEvery {
		return ""
	}
	d.fg.lastClose[app] = boot
	return app
}

// appAllowedLocked is /v1/apps/allowed for app: the list, exam mode, the
// computer's time, then the app's own rule.
func (d *Daemon) appAllowedLocked(app string, now time.Time) (bool, string) {
	// The policy in force: the family's, or the school's (docs/contracts.md,
	// "Device ownership modes").
	eff := d.effectiveLocked(now)
	ok, reason := eff.Policy.AppAllowed(app)
	if ok && !eff.Status.Allowed {
		ok, reason = false, "time_over"
	}
	if ok && eff.SignIn {
		ok, reason = false, "signed_out"
	}
	if ok {
		if s := d.appRuleLocked(app, now); !s.Allowed {
			ok, reason = false, s.Reason
		}
	}
	return ok, reason
}

// FocusResponse is POST /v1/focus, and "focus" in /v1/state.
type FocusResponse struct {
	App         *string `json:"app"`
	Allowed     bool    `json:"allowed"`
	Reason      *string `json:"reason"`
	MinutesLeft *int    `json:"minutes_left"`
	Warning     bool    `json:"warning"`
}

// AppStateResponse is one entry of "apps" in /v1/state.
type AppStateResponse struct {
	UsedMinutesToday int     `json:"used_minutes_today"`
	Allowed          bool    `json:"allowed"`
	Reason           *string `json:"reason"`
	MinutesLeft      *int    `json:"minutes_left"`
}

func intPtr(n int) *int {
	if n < 0 {
		return nil
	}
	return &n
}

// focusLocked describes app (nil for nothing in front).
func (d *Daemon) focusLocked(app string, now time.Time) FocusResponse {
	if app == "" {
		return FocusResponse{Allowed: true}
	}
	ok, reason := d.appAllowedLocked(app, now)
	s := d.appRuleLocked(app, now)
	r := FocusResponse{App: &app, Allowed: ok, Reason: strPtr(reason)}
	if ok {
		r.MinutesLeft = intPtr(s.MinutesLeft)
		r.Warning = s.Warning()
	}
	return r
}

// appStateLocked fills the per-app parts of /v1/state.
func (d *Daemon) appStateLocked(resp *StateResponse, now time.Time) {
	resp.Locked = d.st.Locked
	resp.InternetPaused = d.st.InternetPaused
	resp.Apps = map[string]AppStateResponse{}
	today := policy.DateKey(now, d.loc.Load())
	for _, app := range d.policyLocked().RuledApps() {
		s := d.appRuleLocked(app, now)
		resp.Apps[app] = AppStateResponse{
			UsedMinutesToday: int(d.st.AppUsageSeconds[today][app] / 60),
			Allowed:          s.Allowed,
			Reason:           strPtr(s.Reason),
			MinutesLeft:      intPtr(s.MinutesLeft),
		}
	}
	if d.st.Onboarded {
		app := d.focusAppLocked()
		if app == policy.BrowserApp {
			app = ""
		}
		f := d.focusLocked(app, now)
		resp.Focus = &f
	}
}

// postFocus takes a report of the app in front from the shell or the
// session, and answers whether it may stay.
func (d *Daemon) postFocus(_ http.ResponseWriter, r *http.Request, _ bool) (any, error) {
	var req struct {
		Source string  `json:"source"`
		App    *string `json:"app"`
	}
	if err := decode(r, &req); err != nil {
		return nil, err
	}
	if req.Source != FocusShell && req.Source != FocusSession {
		return nil, fail(http.StatusBadRequest, "bad_source")
	}
	app := ""
	if req.App != nil {
		app = *req.App
		if !policy.ValidApp(app) {
			return nil, fail(http.StatusBadRequest, "bad_app")
		}
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	rep := focusReport{app: app, at: d.bootLocked(), set: true}
	if req.Source == FocusShell {
		d.fg.shell = rep
	} else {
		d.fg.session = rep
	}
	if app == policy.BrowserApp {
		app = ""
	}
	return d.focusLocked(app, d.nowLocked()), nil
}
