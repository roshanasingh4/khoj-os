// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package daemon

import (
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/roshanasingh4/khoj-os/policyd/internal/dashboard"
	"github.com/roshanasingh4/khoj-os/policyd/internal/pin"
	"github.com/roshanasingh4/khoj-os/policyd/internal/school"
)

// onboardCode onboards and returns the recovery code shown once.
func (e *env) onboardCode() string {
	e.t.Helper()
	r := e.do("POST", "/v1/onboarding", map[string]string{
		"mode": "home", "language": "hi", "device_name": "Ravi's PC", "guardian_pin": testPIN,
	})
	e.want(r, 200, "")
	code, _ := r.body["recovery_code"].(string)
	if !regexp.MustCompile(`^[A-HJKMNP-TV-Z2-9]{4}-[A-HJKMNP-TV-Z2-9]{4}-[A-HJKMNP-TV-Z2-9]{4}$`).MatchString(code) {
		e.t.Fatalf("recovery code %q", code)
	}
	return code
}

func TestRecoveryCodeShownOnceAndKeptAsHash(t *testing.T) {
	e := newEnv(t)
	code := e.onboardCode()
	if r := e.state(); strings.Contains(r.raw, code) || strings.Contains(r.raw, "recovery") {
		t.Errorf("state shows the code: %s", r.raw)
	}
	e.d.mu.Lock()
	h := e.d.st.RecoveryHash
	e.d.mu.Unlock()
	if !pin.Verify(strings.ReplaceAll(code, "-", ""), h) {
		t.Fatal("hash does not match the code")
	}
}

func TestRecoverWithCodeOnUnlinkedComputer(t *testing.T) {
	e := newEnv(t)
	code := e.onboardCode()
	e.want(e.do("POST", "/v1/pin/recover", map[string]string{"new_pin": "8024"}), 400, "bad_request")
	e.want(e.do("POST", "/v1/pin/recover", map[string]string{"recovery_code": "AAAA-BBBB-CCCC", "new_pin": "8024"}), 403, "pin_wrong")
	// Typed in lower case without dashes still works.
	typed := strings.ToLower(strings.ReplaceAll(code, "-", " "))
	e.want(e.do("POST", "/v1/pin/recover", map[string]string{"recovery_code": typed, "new_pin": "8024"}), 204, "")
	e.want(e.do("POST", "/v1/unlock", map[string]string{"guardian_pin": testPIN}), 403, "pin_wrong")
	e.want(e.do("POST", "/v1/unlock", map[string]string{"guardian_pin": "8024"}), 200, "")
	if r := e.state(); !strings.Contains(r.raw, `"kind":"pin_reset"`) {
		t.Errorf("no pin_reset event: %s", r.raw)
	}

	// A new code voids the old one.
	e.want(e.do("POST", "/v1/pin/recovery-code", map[string]string{"guardian_pin": testPIN}), 403, "pin_wrong")
	r := e.do("POST", "/v1/pin/recovery-code", map[string]string{"guardian_pin": "8024"})
	e.want(r, 200, "")
	fresh, _ := r.body["recovery_code"].(string)
	if fresh == "" || fresh == code {
		t.Fatalf("new code %q", fresh)
	}
	e.want(e.do("POST", "/v1/pin/recover", map[string]string{"recovery_code": code, "new_pin": "9135"}), 403, "pin_wrong")
	e.want(e.do("POST", "/v1/pin/recover", map[string]string{"recovery_code": fresh, "new_pin": "9135"}), 204, "")
}

func TestWrongRecoveryCodesLockOut(t *testing.T) {
	e := newEnv(t)
	code := e.onboardCode()
	for range pin.FreeTries {
		e.do("POST", "/v1/pin/recover", map[string]string{"recovery_code": "AAAA-BBBB-CCCC", "new_pin": "8024"})
	}
	// Even the right code waits now, like a wrong PIN.
	e.want(e.do("POST", "/v1/pin/recover", map[string]string{"recovery_code": code, "new_pin": "8024"}), 429, "")
	e.want(e.do("POST", "/v1/unlock", map[string]string{"guardian_pin": testPIN}), 429, "")
}

func TestRecoveryCodeNotOnLinkedComputer(t *testing.T) {
	e := newEnv(t)
	code := e.onboardCode()
	e.linkTo("http://127.0.0.1:1")
	e.want(e.do("POST", "/v1/pin/recover", map[string]string{"recovery_code": code, "new_pin": "8024"}), 409, "no_recovery_code")
}

func TestRecoverWithSchoolAdminCode(t *testing.T) {
	e := newEnv(t)
	code := e.onboardCode()
	e.want(e.do("POST", "/v1/pin/recover", map[string]string{"admin_code": "73519", "new_pin": "8024"}), 409, "no_admin_code")
	h, err := pin.Hash("73519")
	if err != nil {
		t.Fatal(err)
	}
	e.d.mu.Lock()
	e.d.st.AdminPINHash = h
	e.d.mu.Unlock()
	e.want(e.do("POST", "/v1/pin/recover", map[string]string{"admin_code": "11111", "new_pin": "8024"}), 403, "pin_wrong")
	e.want(e.do("POST", "/v1/pin/recover", map[string]string{"admin_code": "73519", "new_pin": "8024"}), 204, "")
	e.want(e.do("POST", "/v1/unlock", map[string]string{"guardian_pin": "8024"}), 200, "")
	// A school's computer takes the school's code, not a family recovery code.
	e.want(e.do("POST", "/v1/pin/recover", map[string]string{"recovery_code": code, "new_pin": "9135"}), 409, "no_recovery_code")
}

// A school computer (modes' ownership) never takes a family recovery code.
func TestNoRecoveryCodeOnSchoolComputer(t *testing.T) {
	e := newEnv(t)
	code := e.onboardCode()
	e.d.mu.Lock()
	e.d.st.Ownership = school.Issued
	e.d.mu.Unlock()
	if r := e.state(); r.body["ownership"] != school.Issued {
		t.Errorf("ownership: %s", r.raw)
	}
	e.want(e.do("POST", "/v1/pin/recover", map[string]string{"recovery_code": code, "new_pin": "8024"}), 409, "no_recovery_code")
}

func TestPINResetFromDashboard(t *testing.T) {
	e := newEnv(t)
	e.onboard()
	e.want(e.do("POST", "/v1/pin/reset-request", map[string]string{}), 409, "not_linked")
	c := newCmdDashboard(t)
	e.linkTo(c.srv.URL)
	e.runLoop()

	r := e.do("POST", "/v1/pin/reset-request", map[string]string{})
	e.want(r, 202, "")
	at, _ := r.body["requested_at"].(string)
	if r.body["state"] != "waiting" || at != "2026-12-25T04:30:00Z" {
		t.Fatalf("request: %s", r.raw)
	}
	// Asking again while it waits is the same request.
	if r := e.do("POST", "/v1/pin/reset-request", map[string]string{}); r.body["requested_at"] != at {
		t.Errorf("second request: %s", r.raw)
	}
	if r := e.state(); r.body["pin_reset"].(map[string]any)["state"] != "waiting" {
		t.Errorf("state: %s", r.raw)
	}
	// The poll tells the dashboard.
	deadline := time.Now().Add(3 * time.Second)
	for {
		c.mu.Lock()
		var last map[string]any
		if n := len(c.polls); n > 0 {
			last = c.polls[n-1]
		}
		c.mu.Unlock()
		if st, _ := last["state"].(map[string]any); st["pin_reset_requested"] == at {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("the dashboard was not told: %v", last)
		}
		time.Sleep(10 * time.Millisecond)
	}

	h, err := pin.Hash("8024")
	if err != nil {
		t.Fatal(err)
	}
	bad := cmd("c-pin-0", dashboard.CmdSetPIN, 0)
	bad.PINHash, bad.RequestedAt = "pbkdf2-sha256$10$c2FsdA$a2V5", at
	if ack := c.add2(t, bad); ack["result"] != "failed" || ack["error"] != "bad_command" {
		t.Errorf("bad hash: %v", ack)
	}
	stale := cmd("c-pin-1", dashboard.CmdSetPIN, 0)
	stale.PINHash, stale.RequestedAt = h, "2026-12-24T04:30:00Z"
	if ack := c.add2(t, stale); ack["result"] != "failed" || ack["error"] != "bad_command" {
		t.Errorf("other request: %v", ack)
	}
	good := cmd("c-pin-2", dashboard.CmdSetPIN, 0)
	good.PINHash, good.RequestedAt = h, at
	ack := c.add2(t, good)
	if ack["result"] != "done" || ack["state"].(map[string]any)["pin_reset_requested"] != nil {
		t.Errorf("set_pin: %v", ack)
	}
	e.want(e.do("POST", "/v1/unlock", map[string]string{"guardian_pin": "8024"}), 200, "")
	r = e.state()
	if r.body["pin_reset"].(map[string]any)["state"] != "done" || !strings.Contains(r.raw, `"kind":"pin_reset"`) {
		t.Errorf("after set_pin: %s", r.raw)
	}
	// Used once: the same command again does nothing new.
	again := good
	again.ID = "c-pin-3"
	if ack := c.add2(t, again); ack["result"] != "failed" {
		t.Errorf("second set_pin: %v", ack)
	}
	// A new request waits 10 minutes after the last one.
	e.want(e.do("POST", "/v1/pin/reset-request", map[string]string{}), 429, "")
	e.clock.Advance(PINResetGap)
	e.want(e.do("POST", "/v1/pin/reset-request", map[string]string{}), 202, "")
}

func TestPINResetRequestExpires(t *testing.T) {
	e := newEnv(t)
	e.onboard()
	e.linkTo("http://127.0.0.1:1")
	e.want(e.do("POST", "/v1/pin/reset-request", map[string]string{}), 202, "")
	e.clock.Advance(PINResetWait)
	r := e.state()
	if r.body["pin_reset"].(map[string]any)["state"] != "expired" {
		t.Fatalf("state: %s", r.raw)
	}
	e.d.mu.Lock()
	rs := e.d.remoteStateLocked()
	e.d.mu.Unlock()
	if rs.PINResetRequested != nil {
		t.Error("an expired request is still sent")
	}
}

// add2 queues a command and waits for its ack.
func (c *cmdDashboard) add2(t *testing.T, cmd dashboard.Command) map[string]any {
	t.Helper()
	c.add(cmd)
	return c.waitAck(t, cmd.ID)
}
