// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package daemon

import (
	"context"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/roshanasingh4/khoj-os/policyd/internal/clock"
	"github.com/roshanasingh4/khoj-os/policyd/internal/enforce"
)

type (
	clockSource   = clock.Source
	timedateIface = clock.Timedate
)

// fakeSource is a computer's clocks: the wall clock (which the student may
// change in the firmware), CLOCK_BOOTTIME and the boot id.
type fakeSource struct {
	mu   sync.Mutex
	wall time.Time
	boot time.Duration
	id   int
	rtc  time.Time
}

func (f *fakeSource) Read() clock.Reading {
	f.mu.Lock()
	defer f.mu.Unlock()
	return clock.Reading{Wall: f.wall, Boot: f.boot, BootID: "boot-" + string(rune('a'+f.id))}
}

func (f *fakeSource) RTC() time.Time {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.rtc
}

// pass lets real time pass.
func (f *fakeSource) pass(d time.Duration) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.wall = f.wall.Add(d)
	f.boot += d
}

// setWall changes the wall clock only (as root would).
func (f *fakeSource) setWall(t time.Time) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.wall = t
}

// reboot starts a new boot whose wall clock (from the hardware clock)
// reads wall, rtc seconds into the boot.
func (f *fakeSource) reboot(wall, rtc time.Time) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.id++
	f.boot = 20 * time.Second
	f.wall, f.rtc = wall, rtc
}

type fakeTimedate struct {
	mu     sync.Mutex
	synced bool
	set    []time.Time
	zones  []string
	src    *fakeSource
}

func (f *fakeTimedate) NTPSynced(context.Context) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.synced, nil
}

func (f *fakeTimedate) SetTime(_ context.Context, t time.Time) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.set = append(f.set, t)
	if f.src != nil {
		f.src.setWall(t)
	}
	return nil
}

func (f *fakeTimedate) SetTimezone(_ context.Context, zone string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.zones = append(f.zones, zone)
	return nil
}

// newClockEnv is an env whose clocks the test moves on its own: Friday 25
// December 2026 at start, in India.
func newClockEnv(t *testing.T, start string) (*env, *fakeSource) {
	t.Helper()
	e := &env{t: t, dir: t.TempDir()}
	e.fake = enforce.NewFake()
	loc, err := time.LoadLocation("Asia/Kolkata")
	if err != nil {
		t.Fatal(err)
	}
	e.loc = loc
	at, err := time.ParseInLocation("2006-01-02 15:04", start, loc)
	if err != nil {
		t.Fatal(err)
	}
	e.clock = &wallClock{t: at}
	src := &fakeSource{wall: at, boot: time.Hour}
	e.src = src
	e.start()
	return e, src
}

// tickFor ticks every 15 seconds for d.
func (e *env) tickFor(src *fakeSource, d time.Duration) {
	e.t.Helper()
	ctx := context.Background()
	e.d.Tick(ctx)
	for range int(d / (15 * time.Second)) {
		src.pass(15 * time.Second)
		e.d.Tick(ctx)
	}
}

// restart is a reboot: a new daemon on the same state directory.
func (e *env) restart() {
	e.t.Helper()
	e.d.mu.Lock()
	e.d.saveLocked()
	e.d.mu.Unlock()
	e.start()
	e.d.Tick(context.Background())
}

func (e *env) state() result {
	e.t.Helper()
	r := e.do("GET", "/v1/state", nil)
	e.want(r, 200, "")
	return r
}

func clockOf(r result) map[string]any { return r.body["clock"].(map[string]any) }

func hasEvent(r result, kind string) bool {
	evs, _ := r.body["events"].([]any)
	for _, ev := range evs {
		if m, _ := ev.(map[string]any); m["kind"] == kind {
			return true
		}
	}
	return false
}

func TestClockSetBackAcrossRebootKeepsDailyLimit(t *testing.T) {
	e, src := newClockEnv(t, "2026-12-25 10:00")
	e.onboard()
	e.want(e.putPolicy(map[string]any{"daily_limit_minutes": 1}), 200, "")
	e.tickFor(src, time.Minute)
	if r := e.state(); r.body["blocked_reason"] != "daily_limit" || hasEvent(r, "clock_changed") {
		t.Fatalf("after the limit: %s", r.raw)
	}

	// The student sets the firmware clock back a day and restarts.
	day := time.Date(2026, 12, 24, 10, 2, 0, 0, e.loc)
	src.reboot(day, day)
	e.restart()
	r := e.state()
	if r.body["blocked_reason"] != "daily_limit" || r.body["used_minutes_today"] != 1.0 {
		t.Errorf("limit lost after setting the clock back: %s", r.raw)
	}
	if !hasEvent(r, "clock_changed") || clockOf(r)["source"] != "floor" || clockOf(r)["trusted"] != false {
		t.Errorf("tampering not reported: %s", r.raw)
	}
	if now := clockOf(r)["now"].(string); !strings.HasPrefix(now, "2026-12-25T10:01") {
		t.Errorf("estimate %s, want the floor plus time since boot", now)
	}

	// A day's worth of ticks later (the computer stays on), the estimate's
	// midnight comes and the limit starts again.
	src.pass(14 * time.Hour)
	e.d.Tick(context.Background())
	if r := e.state(); r.body["now_allowed"] != true || !strings.HasPrefix(clockOf(r)["now"].(string), "2026-12-26") {
		t.Errorf("next day by the estimate: %s", r.raw)
	}
}

func TestClockSetBackButTimesyncdRaisedIt(t *testing.T) {
	// timesyncd moves the wall clock up to its own saved time at boot, so
	// only the hardware clock shows it was set back.
	e, src := newClockEnv(t, "2026-12-25 10:00")
	e.onboard()
	e.tickFor(src, time.Minute)
	wall := time.Date(2026, 12, 25, 10, 1, 0, 0, e.loc)
	src.reboot(wall, wall.AddDate(-3, 0, 0))
	e.restart()
	if r := e.state(); !hasEvent(r, "clock_changed") || clockOf(r)["source"] != "rtc" {
		t.Errorf("hardware clock set back not seen: %s", r.raw)
	}
}

func TestClockOffOvernightIsNotTampering(t *testing.T) {
	e, src := newClockEnv(t, "2026-12-25 20:00")
	e.onboard()
	e.want(e.putPolicy(map[string]any{"daily_limit_minutes": 1}), 200, "")
	e.tickFor(src, time.Minute)
	next := time.Date(2026, 12, 26, 9, 0, 0, 0, e.loc)
	src.reboot(next, next)
	e.restart()
	r := e.state()
	if hasEvent(r, "clock_changed") || r.body["now_allowed"] != true || r.body["used_minutes_today"] != 0.0 {
		t.Errorf("a night off: %s", r.raw)
	}
	// A small drift of the hardware clock is not tampering either.
	e.tickFor(src, time.Minute)
	src.reboot(next.Add(-time.Minute), next.Add(-time.Minute))
	e.restart()
	if r := e.state(); hasEvent(r, "clock_changed") {
		t.Errorf("drift reported: %s", r.raw)
	}
}

func TestClockJumpsDuringSession(t *testing.T) {
	e, src := newClockEnv(t, "2026-12-25 10:00")
	e.onboard()
	e.want(e.putPolicy(map[string]any{"daily_limit_minutes": 2}), 200, "")
	e.tickFor(src, time.Minute)

	// Forward to tomorrow: the limit does not start again, and the minute
	// of usage is still today's.
	src.setWall(time.Date(2026, 12, 26, 9, 0, 0, 0, e.loc))
	e.tickFor(src, time.Minute)
	r := e.state()
	if r.body["blocked_reason"] != "daily_limit" || r.body["used_minutes_today"] != 2.0 || !hasEvent(r, "clock_changed") {
		t.Fatalf("after a jump forward: %s", r.raw)
	}
	// Back by two hours: no time is given back.
	src.setWall(time.Date(2026, 12, 25, 8, 0, 0, 0, e.loc))
	e.tickFor(src, time.Minute)
	if r := e.state(); r.body["blocked_reason"] != "daily_limit" || r.body["used_minutes_today"] != 2.0 {
		t.Errorf("after a jump back: %s", r.raw)
	}
}

func TestClockSetBackKeepsRunHours(t *testing.T) {
	e, src := newClockEnv(t, "2026-12-25 20:58")
	e.onboard()
	all := []string{"mon", "tue", "wed", "thu", "fri", "sat", "sun"}
	e.want(e.putPolicy(map[string]any{"run_hours": []map[string]any{{"days": all, "start": "06:00", "end": "21:00"}}}), 200, "")
	e.tickFor(src, time.Minute)
	// The student sets the clock to the morning and restarts at once.
	morning := time.Date(2026, 12, 25, 10, 0, 0, 0, e.loc)
	src.reboot(morning, morning)
	e.restart()
	if r := e.state(); r.body["now_allowed"] != true {
		t.Fatalf("before 21:00 by the estimate: %s", r.raw)
	}
	e.tickFor(src, 2*time.Minute)
	if r := e.state(); r.body["blocked_reason"] != "run_hours" {
		t.Errorf("run hours lost after setting the clock back: %s", r.raw)
	}
}

func TestTrustedTimeCatchesClockSetForward(t *testing.T) {
	e, src := newClockEnv(t, "2026-12-25 10:00")
	td := &fakeTimedate{src: src}
	e.td = td
	e.start()
	e.onboard()
	e.tickFor(src, time.Minute)
	// Off for an hour, but the student set the firmware clock two days on:
	// that can't be told from two days off ...
	src.reboot(time.Date(2026, 12, 27, 11, 0, 0, 0, e.loc), time.Time{})
	e.restart()
	if r := e.state(); hasEvent(r, "clock_changed") {
		t.Fatalf("flagged too early: %s", r.raw)
	}
	// ... until a trusted time comes (here the dashboard's Date header).
	trueNow := time.Date(2026, 12, 25, 11, 0, 30, 0, e.loc)
	e.d.trustTime(clock.SourceDashboard, trueNow)
	r := e.state()
	if !hasEvent(r, "clock_changed") || clockOf(r)["source"] != "dashboard" || clockOf(r)["trusted"] != true ||
		!strings.HasPrefix(clockOf(r)["now"].(string), "2026-12-25T11:00") {
		t.Errorf("after the dashboard's time: %s", r.raw)
	}
	// NTP is better than the dashboard; the dashboard does not undo it.
	td.mu.Lock()
	td.synced = true
	td.mu.Unlock()
	src.setWall(trueNow.Add(time.Second))
	e.d.trustTime(clock.SourceNTP, time.Time{})
	e.d.trustTime(clock.SourceDashboard, trueNow.Add(10*time.Minute))
	if r := e.state(); clockOf(r)["source"] != "ntp" {
		t.Errorf("source %v, want ntp", clockOf(r)["source"])
	}
}

func TestGuardianSetsClock(t *testing.T) {
	e, src := newClockEnv(t, "2026-12-25 10:00")
	e.want(e.do("POST", "/v1/clock", map[string]any{"guardian_pin": testPIN, "time": "2026-12-25T11:00:00+05:30"}), 409, "not_onboarded")
	e.onboard()
	e.want(e.do("POST", "/v1/clock", map[string]any{"guardian_pin": testPIN, "timezone": "Asia/Kolkata"}), 503, "clock_unavailable")
	td := &fakeTimedate{src: src}
	e.td = td
	e.start()
	e.want(e.do("POST", "/v1/clock", map[string]any{"time": "2026-12-25T11:00:00+05:30"}), 401, "pin_required")
	e.want(e.do("POST", "/v1/clock", map[string]any{"guardian_pin": "1357", "time": "2026-12-25T11:00:00+05:30"}), 403, "pin_wrong")
	e.want(e.do("POST", "/v1/clock", map[string]any{"guardian_pin": testPIN, "time": "yesterday"}), 400, "bad_time")
	e.want(e.do("POST", "/v1/clock", map[string]any{"guardian_pin": testPIN, "timezone": "Mars/Base"}), 400, "bad_timezone")
	e.want(e.do("POST", "/v1/clock", map[string]any{"guardian_pin": testPIN, "timezone": "Local"}), 400, "bad_timezone")
	e.want(e.do("POST", "/v1/clock", map[string]any{"guardian_pin": testPIN}), 400, "bad_request")

	// The guardian may set the clock back without it counting as tampering.
	r := e.do("POST", "/v1/clock", map[string]any{"guardian_pin": testPIN, "time": "2026-12-25T08:30:00+05:30", "timezone": "Asia/Kolkata"})
	e.want(r, 200, "")
	if clockOf(r)["source"] != "guardian" || !strings.HasPrefix(clockOf(r)["now"].(string), "2026-12-25T08:30") || hasEvent(r, "clock_changed") {
		t.Errorf("after the guardian set the clock: %s", r.raw)
	}
	e.d.Tick(context.Background())
	if r := e.state(); hasEvent(r, "clock_changed") {
		t.Errorf("guardian's change reported as tampering: %s", r.raw)
	}
	td.mu.Lock()
	if len(td.set) != 1 || len(td.zones) != 1 || td.zones[0] != "Asia/Kolkata" {
		t.Errorf("timedated calls: %v %v", td.set, td.zones)
	}
	td.synced = true
	td.mu.Unlock()
	e.want(e.do("POST", "/v1/clock", map[string]any{"guardian_pin": testPIN, "time": "2026-12-25T09:00:00+05:30"}), 409, "clock_synced")
	// The admin socket needs no PIN.
	e.want(e.call(e.admin, "POST", "/v1/clock", map[string]any{"timezone": "Asia/Kolkata"}), 200, "")
}

func TestClockEventsReportedAndCleared(t *testing.T) {
	e, src := newClockEnv(t, "2026-12-25 10:00")
	f := newFakeDashboard(t)
	ctx := context.Background()
	e.onboard()
	e.want(e.do("POST", "/v1/link/code", map[string]string{"guardian_pin": testPIN, "dashboard_url": f.srv.URL, "pairing_code": "ABCDEFGH"}), 200, "")
	e.tickFor(src, time.Minute)
	src.setWall(src.Read().Wall.Add(-3 * time.Hour))
	e.tickFor(src, time.Minute)
	// One jump is one event, however many ticks see it.
	src.setWall(src.Read().Wall.Add(-time.Minute))
	e.tickFor(src, time.Minute)
	r := e.state()
	if evs := r.body["events"].([]any); len(evs) != 1 {
		t.Fatalf("events %s", r.raw)
	}
	if err := e.d.Poll(ctx); err != nil {
		t.Fatal(err)
	}
	if err := e.d.Poll(ctx); err != nil {
		t.Fatal(err)
	}
	// The dashboard gets a daily count with the usage report, never the
	// time of the change (compliance/DATA-MAP.md C14).
	f.set(func(f *fakeDashboard) {
		if len(f.events) != 0 {
			t.Errorf("events with times sent: %q", f.events)
		}
		found := false
		for _, u := range f.usage {
			found = found || strings.Contains(u, `"date":"2026-12-25","minutes":`) && strings.Contains(u, `"clock_changes":1`)
			if strings.Contains(u, "04:31") || strings.Contains(u, "clock_changed") {
				t.Errorf("usage report has the time or kind of the change: %s", u)
			}
		}
		if !found {
			t.Errorf("no clock_changes count in the usage reports %q", f.usage)
		}
	})
	e.want(e.do("POST", "/v1/events/clear", map[string]any{}), 401, "pin_required")
	r = e.do("POST", "/v1/events/clear", map[string]any{"guardian_pin": testPIN})
	e.want(r, 200, "")
	if evs := r.body["events"].([]any); len(evs) != 0 {
		t.Errorf("events not cleared: %s", r.raw)
	}
}

func TestPINLockoutUsesTrustedTime(t *testing.T) {
	e, src := newClockEnv(t, "2026-12-25 10:00")
	e.onboard()
	for range 5 {
		e.do("POST", "/v1/pin/check", map[string]string{"guardian_pin": "1357"})
	}
	e.want(e.do("POST", "/v1/pin/check", map[string]string{"guardian_pin": testPIN}), 429, "rate_limited")
	// Moving the wall clock on does not end the wait.
	src.setWall(src.Read().Wall.Add(2 * time.Hour))
	e.want(e.do("POST", "/v1/pin/check", map[string]string{"guardian_pin": testPIN}), 429, "rate_limited")
	src.pass(31 * time.Second)
	e.want(e.do("POST", "/v1/pin/check", map[string]string{"guardian_pin": testPIN}), 204, "")
}

func TestNTPStepIsNotTampering(t *testing.T) {
	e, src := newClockEnv(t, "2026-12-25 10:00")
	td := &fakeTimedate{src: src}
	e.td = td
	e.start()
	e.onboard()
	ctx := context.Background()
	e.tickFor(src, time.Minute)
	// The hardware clock was 20 minutes slow; timesyncd steps the clock.
	td.mu.Lock()
	td.synced = true
	td.mu.Unlock()
	src.setWall(src.Read().Wall.Add(20 * time.Minute))
	e.tickFor(src, 30*time.Second)
	e.d.CheckClock(ctx)
	r := e.state()
	if hasEvent(r, "clock_changed") || clockOf(r)["source"] != "ntp" || !strings.HasPrefix(clockOf(r)["now"].(string), "2026-12-25T10:21") {
		t.Errorf("after an NTP step: %s", r.raw)
	}
	// Changed by hand as root: the kernel marks the clock unsynchronised.
	td.mu.Lock()
	td.synced = false
	td.mu.Unlock()
	src.setWall(src.Read().Wall.Add(-2 * time.Hour))
	e.tickFor(src, 15*time.Second)
	e.d.CheckClock(ctx)
	r = e.state()
	if !hasEvent(r, "clock_changed") || !strings.HasPrefix(clockOf(r)["now"].(string), "2026-12-25T10:21") {
		t.Errorf("after a change by hand: %s", r.raw)
	}
}
