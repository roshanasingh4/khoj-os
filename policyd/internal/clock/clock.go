// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package clock keeps khoj-policyd's own idea of the time, so that changing
// the clock (in the firmware setup screen, or as root) does not give extra
// computer time (docs/security-review.md, I3).
//
// The estimate is an anchor (a trusted time, or the wall clock at boot)
// plus the time since then on CLOCK_BOOTTIME, which nobody can set. The
// latest estimate is saved as a floor: at the next boot, a wall clock
// earlier than the floor means the clock was set back, and the estimate
// starts from the floor instead. Trusted sources move the anchor: NTP (as
// timedated reports it), then the dashboard's HTTPS Date header, then the
// school hub's signed time.
package clock

import (
	"time"
)

// Thresholds.
const (
	// Jump is how far the wall clock may move against CLOCK_BOOTTIME, or
	// start a boot behind the floor, before it counts as changed.
	Jump = 5 * time.Minute
	// Ahead is how far a trusted time may be behind the floor before the
	// clock is taken to have been set forward earlier. It is larger than
	// Jump because a PC clock with no sync drifts by seconds a day.
	Ahead = time.Hour
	// KeepBetter is how long a better source's anchor wins over a lesser
	// source's time.
	KeepBetter = time.Hour
)

// Sources of the anchor. The first four are trusted.
const (
	SourceNTP       = "ntp"
	SourceGuardian  = "guardian"
	SourceDashboard = "dashboard"
	SourceHub       = "hub"
	// SourceRTC: the wall clock as it was at boot (set from the hardware
	// clock), not confirmed by anything.
	SourceRTC = "rtc"
	// SourceFloor: the wall clock started the boot behind the floor, so
	// the estimate is the floor plus the time since boot.
	SourceFloor = "floor"
)

func rank(source string) int {
	switch source {
	case SourceNTP, SourceGuardian:
		return 3
	case SourceDashboard:
		return 2
	case SourceHub:
		return 1
	}
	return 0
}

// IsTrusted reports whether an anchor from source was confirmed.
func IsTrusted(source string) bool { return rank(source) > 0 }

// Reading is one look at the clocks.
type Reading struct {
	// Wall is the system clock (without Go's monotonic reading).
	Wall time.Time
	// Boot is CLOCK_BOOTTIME: time since boot, suspend included.
	Boot time.Duration
	// BootID changes at every boot (/proc/sys/kernel/random/boot_id).
	BootID string
}

// Source reads the clocks.
type Source interface {
	Read() Reading
	// RTC reads the hardware clock, or returns zero if it can't. It is
	// only read once a boot.
	RTC() time.Time
}

// Saved is the clock state kept in the state file.
type Saved struct {
	// BootID is the boot the anchor belongs to.
	BootID string `json:"boot_id,omitempty"`
	// At CLOCK_BOOTTIME AnchorBoot, the time was AnchorTime.
	AnchorBoot time.Duration `json:"anchor_boot_ns,omitempty"`
	AnchorTime time.Time     `json:"anchor_time"`
	Source     string        `json:"source,omitempty"`
	// Offset is the wall clock minus the estimate, as last seen.
	Offset time.Duration `json:"offset_ns,omitempty"`
	// Floor is the latest estimate seen. Only a trusted source moves it
	// back.
	Floor time.Time `json:"floor"`
	// VerifiedAt is when a trusted source last gave the time.
	VerifiedAt time.Time `json:"verified_at"`
}

func (s *Saved) estimate(r Reading) time.Time {
	return s.AnchorTime.Add(r.Boot - s.AnchorBoot)
}

func abs(d time.Duration) time.Duration {
	if d < 0 {
		return -d
	}
	return d
}

// Observe returns the time estimate for r. setBack: this is a new boot and
// the wall clock or the hardware clock is behind the floor, so the clock
// was set back while the computer was off. jumped: the wall clock moved
// against CLOCK_BOOTTIME during this boot (by hand as root, or an NTP
// step). rtc is read only at the first reading of a boot; it may be nil.
func (s *Saved) Observe(r Reading, rtc func() time.Time) (now time.Time, setBack, jumped bool) {
	if s.BootID != r.BootID || s.AnchorTime.IsZero() {
		setBack = s.newBoot(r, rtc)
	}
	est := s.estimate(r)
	off := r.Wall.Sub(est)
	if abs(off-s.Offset) > Jump {
		// Keep the estimate; remember the new offset so that one jump is
		// seen once.
		jumped = true
		s.Offset = off
	}
	if est.After(s.Floor) {
		s.Floor = est
	}
	return est, setBack, jumped
}

func (s *Saved) newBoot(r Reading, rtc func() time.Time) (changed bool) {
	first := s.Floor.IsZero()
	s.BootID = r.BootID
	floor := s.Floor.Add(-Jump)
	if !first {
		hint := r.Wall
		if rtc != nil {
			if t := rtc(); !t.IsZero() && t.Before(hint) {
				hint = t
			}
		}
		// The hardware clock is a hint: timesyncd may already have moved
		// the wall clock up to its own saved time, but a hardware clock
		// behind the floor was still set back.
		changed = hint.Before(floor)
	}
	if !first && r.Wall.Before(floor) {
		// At least the floor plus the time since this boot has passed.
		s.AnchorTime, s.AnchorBoot, s.Source = s.Floor, 0, SourceFloor
	} else {
		s.AnchorTime, s.AnchorBoot, s.Source = r.Wall, r.Boot, SourceRTC
	}
	s.Offset = r.Wall.Sub(s.estimate(r))
	return changed
}

// Trust moves the anchor to t, a time from source, read at r. Observe(r)
// must have been called first. A lesser source does not replace a better
// one from the last KeepBetter. It reports whether the anchor moved, and
// whether t shows that the clock had been set forward earlier (t is well
// behind the floor).
func (s *Saved) Trust(r Reading, t time.Time, source string) (moved, changed bool) {
	if IsTrusted(s.Source) && rank(source) < rank(s.Source) && r.Boot-s.AnchorBoot < KeepBetter {
		return false, false
	}
	changed = !s.Floor.IsZero() && t.Before(s.Floor.Add(-Ahead))
	s.AnchorTime, s.AnchorBoot, s.Source = t, r.Boot, source
	s.Offset = r.Wall.Sub(t)
	// A trusted time is the new floor, even when it is earlier.
	s.Floor = t
	s.VerifiedAt = t
	return true, changed
}

// Trusted reports whether this boot's anchor came from a trusted source.
func (s *Saved) Trusted() bool { return IsTrusted(s.Source) }
