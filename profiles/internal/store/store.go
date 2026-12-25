// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package store is the khoj-profiles state file: the profiles, the rota,
// minutes used per profile per day, extra time and wrong-PIN records.
package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"time"

	"github.com/roshanasingh4/khoj-os/profiles/internal/kidpin"
	"github.com/roshanasingh4/khoj-os/profiles/internal/sched"
)

// Schema is the state file version.
const Schema = 1

// Kinds of profile.
const (
	KindStudent = "student"
	// Sessions a profile can run in.
	SessionDesktop = "desktop"
	SessionKiosk   = "kiosk"
	KindParent     = "parent"
)

// Sources of a profile.
const (
	SourceLocal     = "local"
	SourceDashboard = "dashboard"
)

// Limits.
const (
	MaxProfiles  = 8
	MaxNameRunes = 24
	MaxRanges    = 28
	MaxApps      = 100
	MaxSlots     = 56
)

// LegacyID is the profile that owns the image's built-in "student" user, so a
// computer that had no profiles keeps its home, browser data and progress.
const LegacyID = "student"

// ParentID is the Parent corner profile made with the first profiles.
const ParentID = "parent"

// Avatars are the avatar names the UI can draw.
var Avatars = []string{"kite", "lotus", "star", "sun", "moon", "leaf", "peacock", "drum", "mango", "boat"}

var idRe = regexp.MustCompile(`^[a-z][a-z0-9]{0,15}$`)

// ValidID reports whether s can be a profile id. The Linux user is "kp-"+id
// (or "student" for LegacyID).
func ValidID(s string) bool { return idRe.MatchString(s) }

// UserFor is the Linux user of a profile id.
func UserFor(id string) string {
	if id == LegacyID {
		return "student"
	}
	return "kp-" + id
}

// Profile is one family member.
type Profile struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Kind   string `json:"kind"`
	Avatar string `json:"avatar"`
	User   string `json:"user"`
	// PinHash is the optional 4-digit PIN (kidpin.Hash). Parent profiles also
	// open with the guardian PIN.
	PinHash string `json:"pin_hash,omitempty"`
	// Rules for students. nil means "as the device policy".
	DailyLimitMinutes *int           `json:"daily_limit_minutes"`
	RunHours          *[]sched.Range `json:"run_hours"`
	AllowedApps       *[]string      `json:"allowed_apps"`
	// NoLimit set means the profile has no daily limit even if the device
	// policy has one (daily_limit_minutes: 0 in the API).
	NoLimit bool `json:"no_limit,omitempty"`
	// Session is where the profile works: SessionDesktop, SessionKiosk, or ""
	// (the desktop for children when the image has it, else the kiosk; the
	// kiosk for the Parent corner, whose home is one full-screen page).
	Session string    `json:"session,omitempty"`
	Source  string    `json:"source"`
	Created time.Time `json:"created"`
}

// Slot is one rota slot: the time is this profile's turn.
type Slot struct {
	Profile string `json:"profile"`
	sched.Range
}

// Rota is the fair-share rota. When Strict is set, during a slot only its
// profile (and parents) may start a session, and another student's session
// ends when the slot starts.
type Rota struct {
	Strict bool   `json:"strict"`
	Slots  []Slot `json:"slots"`
}

// State is the whole state file.
type State struct {
	Schema   int                         `json:"schema"`
	Profiles []Profile                   `json:"profiles"`
	Rota     Rota                        `json:"rota"`
	Usage    map[string]map[string]int64 `json:"usage_seconds"` // profile -> date -> seconds
	Extra    map[string]map[string]int   `json:"extra_minutes"` // profile -> date -> minutes
	Fails    map[string]kidpin.Failures  `json:"pin_failures"`
	// Seeded is set once the first profiles (the image's student and the
	// Parent corner) were made, so removing them later sticks.
	Seeded bool `json:"seeded"`
}

// New is an empty state.
func New() *State {
	return &State{Schema: Schema, Profiles: []Profile{}, Rota: Rota{Slots: []Slot{}},
		Usage: map[string]map[string]int64{}, Extra: map[string]map[string]int{}, Fails: map[string]kidpin.Failures{}}
}

// Find returns the profile with the id, or nil.
func (s *State) Find(id string) *Profile {
	for i := range s.Profiles {
		if s.Profiles[i].ID == id {
			return &s.Profiles[i]
		}
	}
	return nil
}

// Remove drops a profile and its records.
func (s *State) Remove(id string) {
	s.Profiles = slices.DeleteFunc(s.Profiles, func(p Profile) bool { return p.ID == id })
	s.Rota.Slots = slices.DeleteFunc(s.Rota.Slots, func(sl Slot) bool { return sl.Profile == id })
	delete(s.Usage, id)
	delete(s.Extra, id)
	delete(s.Fails, id)
}

// AddUsage adds seconds to a profile's day.
func (s *State) AddUsage(id, date string, sec int64) {
	if s.Usage[id] == nil {
		s.Usage[id] = map[string]int64{}
	}
	s.Usage[id][date] += sec
}

// Prune drops usage and extra time older than keep days before today.
func (s *State) Prune(today time.Time, keep int) {
	cut := sched.DateKey(today.AddDate(0, 0, -keep))
	for _, m := range s.Usage {
		for d := range m {
			if d < cut {
				delete(m, d)
			}
		}
	}
	for _, m := range s.Extra {
		for d := range m {
			if d < sched.DateKey(today) {
				delete(m, d)
			}
		}
	}
}

// Load reads the state file. A missing file is an empty state. A file that
// cannot be read is an error: the caller fails closed.
func Load(path string) (*State, error) {
	b, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return New(), nil
	}
	if err != nil {
		return nil, err
	}
	s := New()
	if err := json.Unmarshal(b, s); err != nil {
		return nil, fmt.Errorf("state file: %w", err)
	}
	if s.Schema != Schema {
		return nil, fmt.Errorf("state file schema %d, want %d", s.Schema, Schema)
	}
	if s.Usage == nil {
		s.Usage = map[string]map[string]int64{}
	}
	if s.Extra == nil {
		s.Extra = map[string]map[string]int{}
	}
	if s.Fails == nil {
		s.Fails = map[string]kidpin.Failures{}
	}
	if s.Rota.Slots == nil {
		s.Rota.Slots = []Slot{}
	}
	return s, nil
}

// Save writes the state file atomically (temporary file, fsync, rename,
// fsync of the directory), mode 0600.
func Save(path string, s *State) error {
	b, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	return WriteAtomic(path, b, 0o600)
}

// WriteAtomic replaces path with data.
func WriteAtomic(path string, data []byte, mode os.FileMode) error {
	dir := filepath.Dir(path)
	f, err := os.CreateTemp(dir, ".tmp-*")
	if err != nil {
		return err
	}
	tmp := f.Name()
	defer os.Remove(tmp)
	if err := f.Chmod(mode); err != nil {
		f.Close()
		return err
	}
	if _, err := f.Write(data); err != nil {
		f.Close()
		return err
	}
	if err := f.Sync(); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		return err
	}
	if d, err := os.Open(dir); err == nil {
		d.Sync()
		d.Close()
	}
	return nil
}
