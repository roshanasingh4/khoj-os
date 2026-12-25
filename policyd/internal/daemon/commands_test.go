// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package daemon

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/roshanasingh4/khoj-os/policyd/internal/dashboard"
)

// cmdDashboard is the dashboard's command channel: a command stays queued
// (and is sent again) until it is acknowledged, unless resend is off.
type cmdDashboard struct {
	t      *testing.T
	srv    *httptest.Server
	mu     sync.Mutex
	queue  []dashboard.Command
	acks   []map[string]any
	polls  []map[string]any
	wake   chan struct{}
	status int // answer to polls when not 0
	acked  chan string
	// keep: acknowledged commands are sent again (a lost ack).
	keep bool
}

func newCmdDashboard(t *testing.T) *cmdDashboard {
	c := &cmdDashboard{t: t, wake: make(chan struct{}, 1), acked: make(chan string, 16)}
	c.srv = httptest.NewServer(http.HandlerFunc(c.serve))
	t.Cleanup(c.srv.Close)
	return c
}

func (c *cmdDashboard) add(cmd dashboard.Command) {
	c.mu.Lock()
	c.queue = append(c.queue, cmd)
	c.mu.Unlock()
	select {
	case c.wake <- struct{}{}:
	default:
	}
}

func (c *cmdDashboard) serve(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get("Authorization") != "Bearer "+deviceToken {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"error":"unauthorized"}`))
		return
	}
	var body map[string]any
	_ = json.NewDecoder(r.Body).Decode(&body)
	w.Header().Set("Content-Type", "application/json")
	switch {
	case r.URL.Path == "/api/devices/commands/poll":
		c.mu.Lock()
		c.polls = append(c.polls, body)
		status := c.status
		c.mu.Unlock()
		if status != 0 {
			w.WriteHeader(status)
			_, _ = w.Write([]byte(`{"error":"x"}`))
			return
		}
		deadline := time.After(2 * time.Second) // a short "wait" for tests
		for {
			c.mu.Lock()
			q := append([]dashboard.Command(nil), c.queue...)
			c.mu.Unlock()
			if len(q) > 0 {
				_ = json.NewEncoder(w).Encode(map[string]any{"commands": q})
				return
			}
			select {
			case <-c.wake:
			case <-deadline:
				_, _ = w.Write([]byte(`{"commands":[]}`))
				return
			case <-r.Context().Done():
				return
			}
		}
	case strings.HasPrefix(r.URL.Path, "/api/devices/commands/") && strings.HasSuffix(r.URL.Path, "/ack"):
		id := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/api/devices/commands/"), "/ack")
		c.mu.Lock()
		body["id"] = id
		c.acks = append(c.acks, body)
		if !c.keep {
			for i, q := range c.queue {
				if q.ID == id {
					c.queue = append(c.queue[:i], c.queue[i+1:]...)
					break
				}
			}
		}
		c.mu.Unlock()
		select {
		case c.acked <- id:
		default:
		}
		_, _ = w.Write([]byte(`{"id":"` + id + `","result":"done"}`))
	default:
		w.WriteHeader(http.StatusNotFound)
	}
}

func (c *cmdDashboard) waitAck(t *testing.T, id string) map[string]any {
	t.Helper()
	timeout := time.After(5 * time.Second)
	for {
		select {
		case got := <-c.acked:
			if got != id {
				continue
			}
			c.mu.Lock()
			defer c.mu.Unlock()
			for i := len(c.acks) - 1; i >= 0; i-- {
				if c.acks[i]["id"] == id {
					return c.acks[i]
				}
			}
		case <-timeout:
			t.Fatalf("no ack for %s", id)
		}
	}
}

// linkTo marks the daemon linked to base without a link flow.
func (e *env) linkTo(base string) {
	e.d.mu.Lock()
	defer e.d.mu.Unlock()
	if err := e.d.store.SaveToken(deviceToken); err != nil {
		e.t.Fatal(err)
	}
	e.d.token = deviceToken
	e.d.st.Linked = true
	e.d.st.DashboardURL = base
	e.d.saveLocked()
}

func cmd(id, typ string, minutes int) dashboard.Command {
	return dashboard.Command{ID: id, Type: typ, Minutes: minutes, TTLSeconds: 600,
		IssuedAt: "2026-12-25T04:30:00Z", ExpiresAt: "2026-12-25T04:40:00Z"}
}

// runLoop runs the command loop until stop is called or the test ends.
func (e *env) runLoop() (stop func()) {
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	e.d.rc.retry = 20 * time.Millisecond
	d := e.d
	go func() { d.commandLoop(ctx); close(done) }()
	var once sync.Once
	stop = func() { once.Do(func() { cancel(); <-done }) }
	e.t.Cleanup(stop)
	return stop
}

func TestCommandLockDeliveredAndUnlockedWithPIN(t *testing.T) {
	e := newEnv(t)
	e.onboard()
	c := newCmdDashboard(t)
	e.linkTo(c.srv.URL)
	stop := e.runLoop()

	start := time.Now()
	c.add(cmd("c-lock-1", dashboard.CmdLock, 0))
	ack := c.waitAck(t, "c-lock-1")
	if time.Since(start) > 3*time.Second {
		t.Errorf("lock took %s", time.Since(start))
	}
	if ack["result"] != "done" || ack["state"].(map[string]any)["locked"] != true {
		t.Errorf("ack %v", ack)
	}
	r := e.state()
	if r.body["locked"] != true || r.body["blocked_reason"] != "locked" || r.body["now_allowed"] != false {
		t.Fatalf("state after lock: %s", r.raw)
	}
	// The lock screen stays up: no shutdown countdown, no power off.
	ctx := context.Background()
	e.d.Tick(ctx)
	e.clock.Advance(10 * time.Minute)
	e.d.Tick(ctx)
	if d, _ := e.fake.Last(); !d.Blocked {
		t.Error("lock did not block the kiosk")
	}
	if e.fake.PowerOffs() != 0 {
		t.Error("a locked computer was powered off")
	}
	if r := e.state(); r.body["shutdown_at"] != nil {
		t.Errorf("shutdown_at while locked: %s", r.raw)
	}
	// The poll tells the dashboard the computer is locked.
	c.mu.Lock()
	last := c.polls[len(c.polls)-1]
	c.mu.Unlock()
	if last["wait"] != 25.0 || last["state"].(map[string]any)["locked"] != true {
		t.Errorf("poll body %v", last)
	}

	e.want(e.do("POST", "/v1/unlock", map[string]string{"guardian_pin": "1357"}), 403, "pin_wrong")
	r = e.do("POST", "/v1/unlock", map[string]string{"guardian_pin": testPIN})
	e.want(r, 200, "")
	if r.body["locked"] != false || r.body["now_allowed"] != true {
		t.Errorf("after PIN unlock: %s", r.raw)
	}
	// The lock survives a restart.
	c.add(cmd("c-lock-2", dashboard.CmdLock, 0))
	c.waitAck(t, "c-lock-2")
	stop()
	e.restart()
	if r := e.state(); r.body["locked"] != true {
		t.Errorf("lock lost on restart: %s", r.raw)
	}
}

func TestCommandsUnlockAddTimePause(t *testing.T) {
	e := newEnv(t)
	e.onboard()
	e.want(e.putPolicy(map[string]any{"run_hours": []map[string]any{{"days": []string{"sun"}, "start": "16:00", "end": "18:00"}}}), 200, "")
	c := newCmdDashboard(t)
	e.linkTo(c.srv.URL)
	e.runLoop()
	ctx := context.Background()

	c.add(cmd("l", dashboard.CmdLock, 0))
	c.waitAck(t, "l")
	c.add(cmd("u", dashboard.CmdUnlock, 0))
	c.waitAck(t, "u")
	if r := e.state(); r.body["locked"] != false || r.body["blocked_reason"] != "run_hours" {
		t.Errorf("after unlock: %s", r.raw)
	}
	c.add(cmd("t", dashboard.CmdAddTime, 30))
	if ack := c.waitAck(t, "t"); ack["result"] != "done" || ack["state"].(map[string]any)["now_allowed"] != true {
		t.Errorf("add time ack %v", ack)
	}
	if r := e.state(); r.body["now_allowed"] != true {
		t.Errorf("after add time: %s", r.raw)
	}

	c.add(cmd("p", dashboard.CmdPauseInternet, 0))
	c.waitAck(t, "p")
	e.d.Tick(ctx)
	if d, _ := e.fake.Last(); !d.InternetPaused {
		t.Error("internet not paused")
	}
	if r := e.state(); r.body["internet_paused"] != true {
		t.Errorf("state: %s", r.raw)
	}
	c.add(cmd("r", dashboard.CmdResumeInternet, 0))
	c.waitAck(t, "r")
	e.d.Tick(ctx)
	if d, _ := e.fake.Last(); d.InternetPaused {
		t.Error("internet not resumed")
	}

	// Unlinking resumes the internet: only the dashboard could.
	c.add(cmd("p2", dashboard.CmdPauseInternet, 0))
	c.waitAck(t, "p2")
	e.want(e.do("POST", "/v1/unlink", map[string]string{"guardian_pin": testPIN}), 200, "")
	if r := e.state(); r.body["internet_paused"] != false {
		t.Errorf("paused after unlink: %s", r.raw)
	}
	// Unlinking tells the dashboard to erase in the background; let that
	// finish before the test's directory is removed.
	waitErases(t, e)
}

// waitErases waits until the erase requests queued by an unlink are done.
func waitErases(t *testing.T, e *env) {
	t.Helper()
	for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); time.Sleep(10 * time.Millisecond) {
		e.d.mu.Lock()
		n := len(e.d.st.PendingErase)
		e.d.mu.Unlock()
		if n == 0 {
			break
		}
	}
	e.d.eraseMu.Lock()
	e.d.eraseMu.Unlock() //nolint:staticcheck // waits for a running flushErases
}

func TestCommandCarriedOutOnce(t *testing.T) {
	e := newEnv(t)
	e.onboard()
	c := newCmdDashboard(t)
	c.keep = true // every ack is "lost": the dashboard sends the command again
	e.linkTo(c.srv.URL)
	stop := e.runLoop()
	c.add(cmd("t-once", dashboard.CmdAddTime, 60))
	for range 3 {
		if ack := c.waitAck(t, "t-once"); ack["result"] != "done" {
			t.Fatalf("ack %v", ack)
		}
	}
	e.d.mu.Lock()
	extra := e.d.st.ExtraMinutes
	e.d.mu.Unlock()
	if extra != 60 {
		t.Errorf("extra minutes %d, want 60 (carried out once)", extra)
	}
	// Also after a restart, from state.json.
	stop()
	e.restart()
	e.d.handleCommand(context.Background(), c.srv.URL, deviceToken, cmd("t-once", dashboard.CmdAddTime, 60))
	e.d.mu.Lock()
	extra = e.d.st.ExtraMinutes
	e.d.mu.Unlock()
	if extra != 60 {
		t.Errorf("extra minutes %d after restart", extra)
	}
}

func TestCommandResults(t *testing.T) {
	e := newEnv(t)
	c := newCmdDashboard(t)
	ctx := context.Background()
	handle := func(cm dashboard.Command) map[string]any {
		t.Helper()
		e.d.handleCommand(ctx, c.srv.URL, deviceToken, cm)
		return c.waitAck(t, cm.ID)
	}
	// Before onboarding nothing is carried out.
	if ack := handle(cmd("n", dashboard.CmdLock, 0)); ack["result"] != "failed" || ack["error"] != "not_onboarded" {
		t.Errorf("not onboarded: %v", ack)
	}
	e.onboard()
	expired := cmd("x", dashboard.CmdLock, 0)
	expired.TTLSeconds = 0
	if ack := handle(expired); ack["result"] != "expired" {
		t.Errorf("expired: %v", ack)
	}
	if r := e.state(); r.body["locked"] != false {
		t.Error("an expired lock was carried out")
	}
	if ack := handle(cmd("z", "self_destruct", 0)); ack["result"] != "failed" || ack["error"] != "unsupported" {
		t.Errorf("unknown type: %v", ack)
	}
	if ack := handle(cmd("m", dashboard.CmdAddTime, 0)); ack["result"] != "failed" || ack["error"] != "bad_command" {
		t.Errorf("no minutes: %v", ack)
	}
	for i, want := range []string{"done", "done", "done", "done", "failed"} {
		ack := handle(cmd("a"+string(rune('0'+i)), dashboard.CmdAddTime, 60))
		if ack["result"] != want {
			t.Errorf("add time %d: %v", i, ack)
		}
		if want == "failed" && ack["error"] != "extend_limit" {
			t.Errorf("over 240 minutes: %v", ack)
		}
	}
	// A bad id is never put in a path.
	if err := e.d.cfg.Dashboard.AckCommand(ctx, c.srv.URL, deviceToken, "../policy", "done", "", dashboard.RemoteState{}); err != dashboard.ErrBadCommandID {
		t.Errorf("bad id: %v", err)
	}
}

func TestCommandPollUnauthorizedUnlinks(t *testing.T) {
	e := newEnv(t)
	e.onboard()
	c := newCmdDashboard(t)
	c.status = http.StatusUnauthorized
	e.linkTo(c.srv.URL)
	e.runLoop()
	for range 200 {
		if r := e.state(); r.body["linked"] == false {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("still linked after 401 on the command poll")
}

func TestCommandPollBacksOff(t *testing.T) {
	e := newEnv(t)
	e.onboard()
	c := newCmdDashboard(t)
	c.status = http.StatusNotFound // a dashboard without commands
	e.linkTo(c.srv.URL)
	e.runLoop()
	time.Sleep(300 * time.Millisecond)
	c.mu.Lock()
	n := len(c.polls)
	c.mu.Unlock()
	// 20, 40, 80, 160 ms: about 4 to 5 polls, never a busy loop.
	if n < 2 || n > 8 {
		t.Errorf("%d polls in 300 ms", n)
	}
}

func lockWithWarning(id string, seconds int) dashboard.Command {
	c := cmd(id, dashboard.CmdLock, 0)
	c.WarningSeconds = seconds
	return c
}

func TestCommandLockWarnsFirst(t *testing.T) {
	e := newEnv(t)
	e.onboard()
	c := newCmdDashboard(t)
	e.linkTo(c.srv.URL)
	e.runLoop()
	ctx := context.Background()

	c.add(lockWithWarning("w1", 60))
	ack := c.waitAck(t, "w1")
	st := ack["state"].(map[string]any)
	if ack["result"] != "done" || st["locked"] != false || st["lock_at"] == nil {
		t.Fatalf("warned lock ack %v", ack)
	}
	r := e.state()
	if r.body["locked"] != false || r.body["now_allowed"] != true || r.body["lock_in_seconds"] != 60.0 || r.body["lock_at"] == nil {
		t.Fatalf("state while the lock waits: %s", r.raw)
	}
	// A second warned lock does not push the lock back.
	e.clock.Advance(30 * time.Second)
	c.add(lockWithWarning("w2", 60))
	c.waitAck(t, "w2")
	if r := e.state(); r.body["lock_in_seconds"] != 30.0 {
		t.Errorf("second warning moved the lock: %s", r.raw)
	}
	e.clock.Advance(29 * time.Second)
	e.d.Tick(ctx)
	if r := e.state(); r.body["locked"] != false {
		t.Fatalf("locked before the warning ended: %s", r.raw)
	}
	e.clock.Advance(2 * time.Second)
	e.d.Tick(ctx)
	r = e.state()
	if r.body["locked"] != true || r.body["blocked_reason"] != "locked" || r.body["lock_at"] != nil || r.body["lock_in_seconds"] != nil {
		t.Fatalf("not locked after the warning: %s", r.raw)
	}
	if d, _ := e.fake.Last(); !d.Blocked {
		t.Error("lock did not block the kiosk")
	}
	// The waiting poll is cut short so the dashboard hears of the lock.
	deadline := time.Now().Add(3 * time.Second)
	for {
		c.mu.Lock()
		last := c.polls[len(c.polls)-1]
		c.mu.Unlock()
		if st, _ := last["state"].(map[string]any); st["locked"] == true {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("the dashboard was not told of the lock: %v", last)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func TestCommandLockWarningCancelledOrSkipped(t *testing.T) {
	e := newEnv(t)
	e.onboard()
	c := newCmdDashboard(t)
	e.linkTo(c.srv.URL)
	e.runLoop()
	ctx := context.Background()

	// Unlock cancels a lock that is waiting.
	c.add(lockWithWarning("a", 60))
	c.waitAck(t, "a")
	c.add(cmd("b", dashboard.CmdUnlock, 0))
	c.waitAck(t, "b")
	e.clock.Advance(2 * time.Minute)
	e.d.Tick(ctx)
	if r := e.state(); r.body["locked"] != false || r.body["lock_at"] != nil {
		t.Errorf("unlock did not cancel the waiting lock: %s", r.raw)
	}

	// "Lock now without warning" while a warning runs locks at once.
	c.add(lockWithWarning("c", 60))
	c.waitAck(t, "c")
	c.add(cmd("d", dashboard.CmdLock, 0))
	c.waitAck(t, "d")
	if r := e.state(); r.body["locked"] != true || r.body["lock_at"] != nil {
		t.Errorf("lock without warning: %s", r.raw)
	}

	// The guardian PIN on the computer cancels a waiting lock too.
	e.want(e.do("POST", "/v1/unlock", map[string]string{"guardian_pin": testPIN}), 200, "")
	c.add(lockWithWarning("e", 60))
	c.waitAck(t, "e")
	e.want(e.do("POST", "/v1/unlock", map[string]string{"guardian_pin": testPIN}), 200, "")
	e.clock.Advance(2 * time.Minute)
	e.d.Tick(ctx)
	if r := e.state(); r.body["locked"] != false {
		t.Errorf("PIN did not cancel the waiting lock: %s", r.raw)
	}

	// A warning longer than five minutes is refused.
	c.add(lockWithWarning("g", 301))
	if ack := c.waitAck(t, "g"); ack["result"] != "failed" || ack["error"] != "bad_command" {
		t.Errorf("too long a warning: %v", ack)
	}
}

func TestCommandWarnedLockSurvivesRestart(t *testing.T) {
	e := newEnv(t)
	e.onboard()
	c := newCmdDashboard(t)
	e.linkTo(c.srv.URL)
	stop := e.runLoop()
	c.add(lockWithWarning("r", 60))
	c.waitAck(t, "r")
	stop()
	e.restart()
	if r := e.state(); r.body["lock_in_seconds"] != 60.0 {
		t.Fatalf("waiting lock lost on restart: %s", r.raw)
	}
	e.clock.Advance(61 * time.Second)
	e.d.Tick(context.Background())
	if r := e.state(); r.body["locked"] != true {
		t.Errorf("not locked after restart and warning: %s", r.raw)
	}
}
