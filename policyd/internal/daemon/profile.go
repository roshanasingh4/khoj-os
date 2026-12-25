// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package daemon

import (
	"encoding/json"
	"os"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/roshanasingh4/khoj-os/policyd/internal/policy"
	"github.com/roshanasingh4/khoj-os/policyd/internal/state"
)

// ProfilePath is khoj-profiles' active profile (docs/contracts.md, "Family
// profiles"); main sets it under -root.
var ProfilePath = "/run/khoj/profile.json"

var profileID = regexp.MustCompile(`^[a-z][a-z0-9]{0,15}$`)

// activeProfile is who is at the computer, from ProfilePath.
type activeProfile struct {
	// known: the file was read. Without it (no profiles, or before
	// onboarding) time counts for the computer as before.
	known bool
	// id is the profile, or "" in the picker.
	id string
	// parent: the Parent corner, whose time never counts.
	parent bool
	// name, class and section are the profile's, for /v1/state's student
	// (student.go); class is nil when the profile has none.
	name    string
	class   any
	section string
	// rules is the profile's effective policy from khoj-profiles, nil
	// when the device policy applies (profile_rules.go).
	rules *policy.Policy
}

// counts reports whether time in a session counts now: always without
// profiles, for a student profile, never in the picker or the Parent
// corner.
func (p activeProfile) counts() bool { return !p.known || (p.id != "" && !p.parent) }

// readActiveProfile reads ProfilePath. A missing or unreadable file means
// no profiles; an unknown kind counts as a student.
func readActiveProfile() activeProfile {
	b, err := os.ReadFile(ProfilePath)
	if err != nil || len(b) > 64<<10 {
		return activeProfile{}
	}
	var f struct {
		Profile *string         `json:"profile"`
		Kind    string          `json:"kind"`
		Name    string          `json:"name"`
		Class   json.RawMessage `json:"class"`
		Section string          `json:"section"`
	}
	if json.Unmarshal(b, &f) != nil {
		return activeProfile{}
	}
	if f.Profile == nil {
		return activeProfile{known: true}
	}
	if !profileID.MatchString(*f.Profile) {
		return activeProfile{}
	}
	p := activeProfile{known: true, id: *f.Profile, parent: f.Kind == "parent"}
	if n := strings.TrimSpace(f.Name); utf8.ValidString(n) && utf8.RuneCountInString(n) <= 64 {
		p.name = n
	}
	if len(f.Class) > 0 {
		p.class = profileClass(f.Class)
	}
	if s := strings.TrimSpace(f.Section); len(s) <= 32 {
		p.section = s
	}
	return p
}

// addProfileSecondsLocked counts secs for the active student profile.
func (d *Daemon) addProfileSecondsLocked(today string, secs int64) {
	p := d.usage.profile
	if !p.known || p.id == "" || p.parent {
		return
	}
	if d.st.ProfileUsageSeconds == nil {
		d.st.ProfileUsageSeconds = map[string]map[string]int64{}
	}
	m := d.st.ProfileUsageSeconds[today]
	if m == nil {
		m = map[string]int64{}
		d.st.ProfileUsageSeconds[today] = m
	}
	m[p.id] += secs
}

// usedTodayLocked is the time used today by whoever is at the computer: the
// active student profile's own time (each child has their own day), none
// in the picker or the Parent corner, and the computer's total without
// profiles.
func (d *Daemon) usedTodayLocked(today string) int64 {
	p := d.usage.profile
	switch {
	case !p.known:
		return d.st.UsageSeconds[today]
	case p.id == "" || p.parent:
		return 0
	}
	return d.st.ProfileUsageSeconds[today][p.id]
}

func (d *Daemon) pruneProfileUsageLocked(now time.Time) {
	cut := policy.DateKey(now.AddDate(0, 0, -state.KeepDays), d.loc.Load())
	for k := range d.st.ProfileUsageSeconds {
		if k < cut {
			delete(d.st.ProfileUsageSeconds, k)
		}
	}
	for k := range d.st.TimeOver {
		if k < cut {
			delete(d.st.TimeOver, k)
		}
	}
}

// noteTimeOverLocked marks today when the day's limit is reached (the date
// only), for the usage report's time_over. A new mark makes the report go
// soon, so the guardian hears about it.
func (d *Daemon) noteTimeOverLocked(now time.Time, status policy.Status) {
	if status.Reason != policy.ReasonDailyLimit {
		return
	}
	today := policy.DateKey(now, d.loc.Load())
	if d.st.TimeOver[today] {
		return
	}
	if d.st.TimeOver == nil {
		d.st.TimeOver = map[string]bool{}
	}
	d.st.TimeOver[today] = true
	d.saveLocked()
	if d.st.Linked {
		d.safety.alertPending = true
		signal(d.pollNow)
	}
}
