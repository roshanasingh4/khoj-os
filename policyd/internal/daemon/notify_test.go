// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package daemon

import (
	"testing"
	"time"

	"github.com/roshanasingh4/khoj-os/policyd/internal/policy"
	"github.com/roshanasingh4/khoj-os/policyd/internal/state"
)

func TestTimeEvents(t *testing.T) {
	d := &Daemon{st: state.New()}
	d.st.Onboarded, d.st.Linked = true, true
	now := time.Date(2026, 12, 23, 15, 0, 0, 0, time.UTC)
	kinds := func(s policy.Status) string {
		ev := d.timeEventsLocked(now, s)
		if len(ev) == 0 {
			return ""
		}
		if ev[0].At != now.UTC().Truncate(time.Minute).Format(time.RFC3339) {
			t.Errorf("at %s", ev[0].At)
		}
		return ev[0].Kind
	}
	allowed := func(left int) policy.Status { return policy.Status{Allowed: true, MinutesLeft: left} }

	// Started while blocked: no "time is over" for a block that was already there.
	if k := kinds(policy.Status{Reason: policy.ReasonRunHours, MinutesLeft: -1}); k != "" {
		t.Fatalf("first tick blocked: %q", k)
	}
	if k := kinds(allowed(30)); k != "" {
		t.Fatalf("30 minutes left: %q", k)
	}
	now = now.Add(time.Minute)
	if k := kinds(allowed(4)); k != EventTimeWarning {
		t.Fatalf("4 minutes left: %q", k)
	}
	now = now.Add(15 * time.Second)
	if k := kinds(allowed(4)); k != "" {
		t.Fatalf("warned twice: %q", k)
	}
	// The end of the allowed hours counts too, without a daily limit.
	now = now.Add(time.Minute)
	if k := kinds(policy.Status{Allowed: true, MinutesLeft: -1, NextChange: now.Add(3 * time.Minute)}); k != "" {
		t.Fatalf("hours ending soon, already warned: %q", k)
	}
	now = now.Add(4 * time.Minute)
	if k := kinds(policy.Status{Reason: policy.ReasonDailyLimit, MinutesLeft: 0}); k != EventTimeOver {
		t.Fatalf("limit reached: %q", k)
	}
	now = now.Add(15 * time.Second)
	if k := kinds(policy.Status{Reason: policy.ReasonDailyLimit, MinutesLeft: 0}); k != "" {
		t.Fatalf("time over twice: %q", k)
	}
	// Extra time, then over again: a new warning and a new "over".
	now = now.Add(20 * time.Minute)
	if k := kinds(policy.Status{Allowed: true, MinutesLeft: -1, NextChange: now.Add(2 * time.Minute)}); k != EventTimeWarning {
		t.Fatalf("extra time ending: %q", k)
	}
	now = now.Add(3 * time.Minute)
	if k := kinds(policy.Status{Reason: policy.ReasonRunHours}); k != EventTimeOver {
		t.Fatalf("over again: %q", k)
	}
	// A guardian's lock is not "time is over"; an unlinked computer sends nothing.
	now = now.Add(time.Hour)
	_ = kinds(allowed(-1))
	if k := kinds(policy.Status{Reason: "locked"}); k != "" {
		t.Fatalf("locked: %q", k)
	}
	d.st.Linked = false
	_ = kinds(allowed(-1))
	if k := kinds(allowed(2)); k != "" {
		t.Fatalf("unlinked: %q", k)
	}
}
