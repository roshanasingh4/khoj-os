// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package clock

import (
	"encoding/json"
	"testing"
	"time"
)

var t0 = time.Date(2026, 12, 25, 4, 30, 0, 0, time.UTC) // 10:00 in India

// machine is a computer's clocks across reboots.
type machine struct {
	wall time.Time
	boot time.Duration
	id   string
	rtc  time.Time
}

func (m *machine) read() Reading    { return Reading{Wall: m.wall, Boot: m.boot, BootID: m.id} }
func (m *machine) rtcFn() time.Time { return m.rtc }
func (m *machine) pass(d time.Duration) {
	m.wall = m.wall.Add(d)
	m.boot += d
}
func (m *machine) reboot(id string, wall time.Time) {
	m.id, m.boot, m.wall, m.rtc = id, 10*time.Second, wall, wall
}

// persist round-trips s through JSON, as the state file does at a reboot.
func persist(t *testing.T, s *Saved) *Saved {
	t.Helper()
	data, err := json.Marshal(s)
	if err != nil {
		t.Fatal(err)
	}
	var out Saved
	if err := json.Unmarshal(data, &out); err != nil {
		t.Fatal(err)
	}
	return &out
}

func observe(t *testing.T, s *Saved, m *machine) (time.Time, bool, bool) {
	t.Helper()
	return s.Observe(m.read(), m.rtcFn)
}

func TestFirstBootUsesTheWallClock(t *testing.T) {
	m := &machine{wall: t0, boot: time.Minute, id: "a"}
	var s Saved
	now, back, jumped := observe(t, &s, m)
	if !now.Equal(t0) || back || jumped || s.Source != SourceRTC || s.Trusted() {
		t.Fatalf("first boot: %v %v %v %+v", now, back, jumped, s)
	}
	m.pass(time.Hour)
	now, back, jumped = observe(t, &s, m)
	if !now.Equal(t0.Add(time.Hour)) || back || jumped || !s.Floor.Equal(now) {
		t.Errorf("an hour on: %v %v %v %+v", now, back, jumped, s)
	}
}

func TestJumpsInOneBoot(t *testing.T) {
	for _, jump := range []time.Duration{-2 * time.Hour, 26 * time.Hour, -6 * time.Minute, 6 * time.Minute} {
		m := &machine{wall: t0, boot: time.Minute, id: "a"}
		var s Saved
		observe(t, &s, m)
		m.pass(time.Minute)
		m.wall = m.wall.Add(jump)
		now, back, jumped := observe(t, &s, m)
		if !now.Equal(t0.Add(time.Minute)) || back || !jumped {
			t.Errorf("jump %v: %v %v %v", jump, now, back, jumped)
		}
		// Seen once; the estimate keeps going with the boot clock.
		m.pass(time.Minute)
		now, _, jumped = observe(t, &s, m)
		if !now.Equal(t0.Add(2*time.Minute)) || jumped {
			t.Errorf("jump %v, a minute later: %v %v", jump, now, jumped)
		}
	}
	// Small moves (NTP slewing, drift) are not jumps.
	m := &machine{wall: t0, boot: time.Minute, id: "a"}
	var s Saved
	observe(t, &s, m)
	m.pass(time.Hour)
	m.wall = m.wall.Add(4 * time.Minute)
	if _, _, jumped := observe(t, &s, m); jumped {
		t.Error("4 minutes counted as a jump")
	}
}

func TestSetBackAcrossReboot(t *testing.T) {
	m := &machine{wall: t0, boot: time.Minute, id: "a"}
	s := &Saved{}
	observe(t, s, m)
	m.pass(30 * time.Minute)
	observe(t, s, m)
	s = persist(t, s)

	m.reboot("b", t0.AddDate(0, 0, -1))
	now, back, jumped := observe(t, s, m)
	if !back || jumped || s.Source != SourceFloor || !now.Equal(t0.Add(30*time.Minute+10*time.Second)) {
		t.Fatalf("set back a day: %v %v %v %+v", now, back, jumped, s)
	}
	m.pass(time.Hour)
	if now, back, jumped := observe(t, s, m); !now.Equal(t0.Add(90*time.Minute+10*time.Second)) || back || jumped {
		t.Errorf("an hour later: %v %v %v", now, back, jumped)
	}
	// Set back again at the next boot: the floor still holds.
	s = persist(t, s)
	m.reboot("c", t0.AddDate(-1, 0, 0))
	if now, back, _ := observe(t, s, m); !back || !now.Equal(t0.Add(90*time.Minute+20*time.Second)) {
		t.Errorf("set back twice: %v %v", now, back)
	}
}

func TestRebootAfterTimeOff(t *testing.T) {
	m := &machine{wall: t0, boot: time.Minute, id: "a"}
	s := &Saved{}
	observe(t, s, m)
	s = persist(t, s)
	later := t0.Add(60 * 24 * time.Hour) // the summer holidays
	m.reboot("b", later)
	if now, back, jumped := observe(t, s, m); back || jumped || !now.Equal(later) || s.Source != SourceRTC {
		t.Errorf("two months off: %v %v %v %+v", now, back, jumped, s)
	}
	// A hardware clock a few minutes slow is drift, not tampering.
	s = persist(t, s)
	m.reboot("c", later.Add(-3*time.Minute))
	if _, back, _ := observe(t, s, m); back {
		t.Error("3 minutes of drift counted")
	}
}

func TestHardwareClockIsAHint(t *testing.T) {
	m := &machine{wall: t0, boot: time.Minute, id: "a"}
	s := &Saved{}
	observe(t, s, m)
	s = persist(t, s)
	// timesyncd raised the wall clock to its saved time, but the hardware
	// clock says 2020.
	m.reboot("b", t0)
	m.rtc = time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	now, back, _ := observe(t, s, m)
	if !back || !now.Equal(t0) || s.Source != SourceRTC {
		t.Errorf("hardware clock set back: %v %v %+v", now, back, s)
	}
	// It is read once a boot.
	m.rtc = time.Time{}
	called := false
	s.Observe(m.read(), func() time.Time { called = true; return time.Time{} })
	if called {
		t.Error("hardware clock read twice in one boot")
	}
}

func TestTrust(t *testing.T) {
	m := &machine{wall: t0, boot: time.Minute, id: "a"}
	s := &Saved{}
	observe(t, s, m)
	m.pass(time.Minute)
	observe(t, s, m)
	truth := t0.Add(2 * time.Minute)
	if moved, changed := s.Trust(m.read(), truth, SourceDashboard); !moved || changed || !s.Trusted() {
		t.Fatalf("dashboard: %v %v %+v", moved, changed, s)
	}
	if now, _, jumped := observe(t, s, m); !now.Equal(truth) || jumped {
		t.Errorf("after the dashboard: %v %v", now, jumped)
	}
	// The hub is a lesser source than the dashboard for an hour.
	m.pass(10 * time.Minute)
	observe(t, s, m)
	if moved, _ := s.Trust(m.read(), truth, SourceHub); moved {
		t.Error("hub replaced the dashboard")
	}
	m.pass(time.Hour)
	observe(t, s, m)
	if moved, _ := s.Trust(m.read(), m.wall, SourceHub); !moved || s.Source != SourceHub {
		t.Error("hub not used after an hour")
	}
	if moved, _ := s.Trust(m.read(), m.wall, SourceNTP); !moved || s.Source != SourceNTP {
		t.Error("NTP not used")
	}
	// A new boot starts unconfirmed again.
	s = persist(t, s)
	m.reboot("b", m.wall.Add(time.Minute))
	observe(t, s, m)
	if s.Trusted() || s.VerifiedAt.IsZero() {
		t.Errorf("after a reboot: %+v", s)
	}
}

func TestTrustShowsClockWasSetForward(t *testing.T) {
	m := &machine{wall: t0, boot: time.Minute, id: "a"}
	s := &Saved{}
	observe(t, s, m)
	s = persist(t, s)
	// Set two days on in the firmware: looks like two days off ...
	m.reboot("b", t0.Add(48*time.Hour))
	if _, back, _ := observe(t, s, m); back {
		t.Fatal("flagged at boot")
	}
	m.pass(time.Minute)
	observe(t, s, m)
	// ... until NTP gives the real time, an hour after the first boot.
	truth := t0.Add(time.Hour)
	moved, changed := s.Trust(m.read(), truth, SourceNTP)
	if !moved || !changed || !s.Floor.Equal(truth) {
		t.Errorf("NTP after a forward change: %v %v %+v", moved, changed, s)
	}
	if now, _, _ := observe(t, s, m); !now.Equal(truth) {
		t.Errorf("estimate %v, want %v", now, truth)
	}
}

func TestDerivedNeverJumps(t *testing.T) {
	now := t0
	d := Derived{Now: func() time.Time { return now }}
	var s Saved
	s.Observe(d.Read(), d.RTC)
	now = now.Add(14 * time.Hour)
	got, back, jumped := s.Observe(d.Read(), d.RTC)
	if !got.Equal(now) || back || jumped {
		t.Errorf("%v %v %v", got, back, jumped)
	}
}
