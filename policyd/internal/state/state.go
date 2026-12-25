// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package state keeps khoj-policyd's state in its state directory
// (/var/lib/khoj-policyd): the device id, the state file and the dashboard
// device token. Every file is written atomically and readable by root only.
package state

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/roshanasingh4/khoj-os/policyd/internal/atomicfile"
	"github.com/roshanasingh4/khoj-os/policyd/internal/clock"
	"github.com/roshanasingh4/khoj-os/policyd/internal/pin"
	"github.com/roshanasingh4/khoj-os/policyd/internal/policy"
	"github.com/roshanasingh4/khoj-os/policyd/internal/school"
)

// File names in the state directory.
const (
	StateFile    = "state.json"
	DeviceIDFile = "device-id"
	TokenFile    = "device-token"
	// SchoolFile is the school enrolment. It is kept apart from the state
	// file so that a factory reset, or removing state.json, does not free
	// a school computer: only the school can (docs/contracts.md).
	SchoolFile = "school-enrolment.json"
	Schema     = 1
	filePerm   = 0o600
)

// State is everything khoj-policyd remembers.
type State struct {
	Schema    int  `json:"schema"`
	Onboarded bool `json:"onboarded"`
	// OnboardedAt is when setup finished (for the link reminder).
	OnboardedAt time.Time `json:"onboarded_at"`
	Mode        string    `json:"mode"`
	Language    string    `json:"language"`
	// Ownership is school.Family (also when empty, for state files from
	// before ownership modes), school.Lab or school.Issued.
	Ownership string `json:"ownership,omitempty"`
	// School is set on school computers.
	School *School `json:"school,omitempty"`

	DeviceName string      `json:"device_name"`
	PINHash    string      `json:"pin_hash,omitempty"`
	PINLockout pin.Lockout `json:"pin_lockout"`
	// AdminPINHash is the school admin PIN (pin format), from enrolment; it
	// unlocks school-only settings such as the update channel. It mirrors
	// School.AdminPINHash at the top level, where lab/'s offline PIN check
	// (khoj-lab-pincheck) reads it.
	AdminPINHash string `json:"admin_pin_hash,omitempty"`
	// RecoveryHash is the hash (pin format) of the recovery code shown once
	// at setup, for a forgotten PIN on an unlinked computer.
	RecoveryHash string `json:"recovery_hash,omitempty"`
	// PINReset is the last forgotten-PIN request to the dashboard, if any.
	PINReset *PINReset `json:"pin_reset,omitempty"`

	Linked            bool   `json:"linked"`
	DashboardURL      string `json:"dashboard_url,omitempty"`
	DashboardDeviceID string `json:"dashboard_device_id,omitempty"`
	ServerName        string `json:"server_name,omitempty"`

	Policy          policy.Policy `json:"policy"`
	PolicyETag      string        `json:"policy_etag,omitempty"`
	PolicyFetchedAt time.Time     `json:"policy_fetched_at"`

	// UsageSeconds is the time used on each local date (YYYY-MM-DD).
	// Only daily totals are kept, for at most KeepDays days.
	UsageSeconds   map[string]int64 `json:"usage_seconds"`
	LastReportDate string           `json:"last_report_date,omitempty"`
	LastReportAt   time.Time        `json:"last_report_at"`

	// SafetyEvents (warning screens plus blocked sites opened) and
	// SafetyAlerts (the student asked for help) are counts per local date,
	// nothing else: no site, category or time of day. Kept as usage.
	SafetyEvents map[string]int `json:"safety_events,omitempty"`
	SafetyAlerts map[string]int `json:"safety_alerts,omitempty"`
	// PracticeDays are maths practice totals per local date, summed over
	// everyone on the computer (POST /v1/practice/daily); at most
	// MaxPracticeDays, newest kept.
	PracticeDays map[string]PracticeDay `json:"practice_days,omitempty"`
	// ProfileUsageSeconds is each student profile's time per local date
	// (date, then profile id), kiosk and desktop together; kept KeepDays.
	ProfileUsageSeconds map[string]map[string]int64 `json:"profile_usage_seconds,omitempty"`
	// TimeOver holds the local dates on which a child reached the day's
	// limit (the date only); kept KeepDays.
	TimeOver map[string]bool `json:"time_over,omitempty"`

	// ExtraUntil is the end of extra time given with the guardian PIN;
	// ExtraMinutes is how much was given on ExtraDate.
	ExtraUntil   time.Time `json:"extra_until"`
	ExtraDate    string    `json:"extra_date,omitempty"`
	ExtraMinutes int       `json:"extra_minutes,omitempty"`

	// Clock is khoj-policyd's own time estimate and floor.
	Clock clock.Saved `json:"clock"`
	// Events are generic events for the guardian screen (newest last, at
	// most MaxEvents), such as EventClockChanged. They stay on the
	// computer; the dashboard gets ClockChanges instead.
	Events []Event `json:"events,omitempty"`
	// ClockChanges counts clock changes per local date (at most
	// MaxClockChanges a day, kept KeepDays), sent with the usage report:
	// a count only, never the time (compliance/DATA-MAP.md C14).
	ClockChanges map[string]int `json:"clock_changes,omitempty"`
	// Consent is the guardian's agreement to the setup notice
	// (compliance/CONSENT.md); nil if none was recorded or it was erased.
	Consent *Consent `json:"consent,omitempty"`
	// PendingErase lists dashboards that still have to be told to delete
	// this computer's data (after an unlink or "Delete my child's data"
	// while they could not be reached). Kept until they answer.
	PendingErase []PendingErase `json:"pending_erase,omitempty"`

	// Remote controls from the dashboard (commands.go).
	Locked         bool `json:"locked,omitempty"`
	InternetPaused bool `json:"internet_paused,omitempty"`
	// LockAt is when a lock sent with a warning takes effect; zero if no
	// lock is waiting. The child's screen counts down to it.
	LockAt time.Time `json:"lock_at,omitzero"`
	// AppUsageSeconds is the time each app was in front on each local
	// date: date -> app id -> seconds. Only daily totals per app id.
	AppUsageSeconds map[string]map[string]int64 `json:"app_usage_seconds,omitempty"`
	// DoneCommands are the dashboard commands carried out recently, so a
	// command sent again is acknowledged but not carried out twice.
	DoneCommands []DoneCommand `json:"done_commands,omitempty"`
	// SchoolExtraUntil is extra time given with the school admin PIN. It
	// lifts the school's limits; ExtraUntil lifts only the parent's on a
	// school-issued computer.
	SchoolExtraUntil time.Time `json:"school_extra_until"`
	// HomeUsageSeconds is the time used outside school hours on a
	// school-issued computer, which the parent's daily limit counts.
	HomeUsageSeconds map[string]int64 `json:"home_usage_seconds,omitempty"`
}

// School is what a school computer keeps of its school.
type School struct {
	URL  string `json:"url"`
	ID   string `json:"id,omitempty"`
	Name string `json:"name,omitempty"`
	// Pending: the enrolment token from an enrolment file has not been
	// redeemed yet (no network). The computer is school-managed anyway.
	Pending      bool          `json:"pending,omitempty"`
	AdminPINHash string        `json:"admin_pin_hash,omitempty"`
	Config       school.Config `json:"config"`
	ConfigETag   string        `json:"config_etag,omitempty"`
	FetchedAt    time.Time     `json:"fetched_at"`
}

// OwnershipOf returns st's ownership, school.Family when unset.
func (st *State) OwnershipOf() string {
	if school.IsSchool(st.Ownership) {
		return st.Ownership
	}
	return school.Family
}

// Enrolment is the school enrolment file. DeviceToken is empty while an
// enrolment file's token (EnrolmentToken) is still to be redeemed.
type Enrolment struct {
	Schema         int    `json:"schema"`
	Ownership      string `json:"ownership"`
	SchoolURL      string `json:"school_url"`
	SchoolID       string `json:"school_id,omitempty"`
	SchoolName     string `json:"school_name,omitempty"`
	DeviceToken    string `json:"device_token,omitempty"`
	EnrolmentToken string `json:"enrolment_token,omitempty"`
	AdminPINHash   string `json:"admin_pin_hash,omitempty"`
	Language       string `json:"language,omitempty"`
	// SchoolKey is the school's Ed25519 public key, pinned at the first
	// enrolment: files, pairing approvals and LAN configurations must be
	// signed with it.
	SchoolKey string `json:"school_key"`
}

// Consent records which guardian notice was agreed to, in which language
// and when.
type Consent struct {
	Notice   string    `json:"notice"`
	Language string    `json:"language"`
	At       time.Time `json:"at"`
}

// PendingErase is a dashboard to ask to erase this computer, with the
// device token that identifies it there.
type PendingErase struct {
	DashboardURL string `json:"dashboard_url"`
	Token        string `json:"token"`
}

// ErasedDeviceName is the computer's name after the guardian deletes the
// child's data, since the name often holds the child's name.
const ErasedDeviceName = "Khoj OS computer"

// Event is something the guardian should know about. Only its kind and
// time are kept: no detail about what the student did.
type Event struct {
	Kind string    `json:"kind"`
	At   time.Time `json:"at"`
}

// Event kinds.
const (
	// EventClockChanged: the clock was set back or forward (in the
	// firmware setup screen, or as root).
	EventClockChanged = "clock_changed"
	// EventLinkLost: the dashboard revoked the device token, so the
	// computer unlinked itself (security review D1).
	EventLinkLost = "link_lost"
	// EventPINReset: the guardian PIN was reset (by the dashboard or a
	// recovery code). No PIN or code is kept.
	EventPINReset = "pin_reset"
)

// MaxClockChanges is the most clock changes counted in one day.
const MaxClockChanges = 20

// MaxEvents is how many events are kept.
const MaxEvents = 20

// AddEvent records an event at at, unless the newest event of the same
// kind is less than EventGap older.
func (st *State) AddEvent(kind string, at time.Time) bool {
	for i := len(st.Events) - 1; i >= 0; i-- {
		e := st.Events[i]
		if e.Kind == kind {
			if d := at.Sub(e.At); d < EventGap && d > -EventGap {
				return false
			}
			break
		}
	}
	st.Events = append(st.Events, Event{Kind: kind, At: at.UTC().Truncate(time.Minute)})
	if n := len(st.Events) - MaxEvents; n > 0 {
		st.Events = append([]Event(nil), st.Events[n:]...)
	}
	return true
}

// EventGap is the shortest time between two events of one kind.
const EventGap = 10 * time.Minute

// KeepDays is how many days of usage totals are kept.
const KeepDays = 35

// New returns the state of a device that has not been set up.
func New() *State {
	return &State{
		Schema:       Schema,
		Mode:         "home",
		Language:     "en",
		Policy:       policy.Default(),
		UsageSeconds: map[string]int64{},

		AppUsageSeconds: map[string]map[string]int64{},
	}
}

// Store reads and writes the files in Dir.
type Store struct {
	Dir string
}

// Errors from Load.
var (
	// ErrNewerSchema: the file was written by a newer khoj-policyd (for
	// example after booting an older OSTree deployment). The state is
	// returned and must be used read-only, so the newer file is kept.
	ErrNewerSchema = errors.New("state file is from a newer khoj-policyd")
	// ErrUnreadable: the file exists but cannot be parsed. It is left in
	// place for recovery and no state is returned. The device must fail
	// closed, never fall back to first-boot setup.
	ErrUnreadable = errors.New("state file unreadable")
)

// Load reads the state file. A missing file gives New().
func (s Store) Load() (*State, error) {
	path := filepath.Join(s.Dir, StateFile)
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return New(), nil
	}
	if err != nil {
		return nil, err
	}
	st := New()
	st.Schema = 0 // a file without a schema is not ours
	if err := json.Unmarshal(data, st); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrUnreadable, err)
	}
	if st.Schema < 1 {
		return nil, fmt.Errorf("%w: schema %d", ErrUnreadable, st.Schema)
	}
	if err := st.Policy.Normalize(); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrUnreadable, err)
	}
	if st.UsageSeconds == nil {
		st.UsageSeconds = map[string]int64{}
	}
	if st.AppUsageSeconds == nil {
		st.AppUsageSeconds = map[string]map[string]int64{}
	}
	if st.School != nil {
		if err := st.School.Config.Policy.Normalize(); err != nil {
			st.School.Config = school.DefaultConfig()
		}
	}
	if st.Schema > Schema {
		return st, ErrNewerSchema
	}
	return st, nil
}

// Save writes st atomically.
func (s Store) Save(st *State) error {
	data, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return err
	}
	return atomicfile.Write(filepath.Join(s.Dir, StateFile), append(data, '\n'), filePerm)
}

var uuidRE = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)

// DeviceID returns the device id, making it the first time. It is a random
// UUID kept in its own file, so it survives a reset of the state file.
func (s Store) DeviceID() (string, error) {
	path := filepath.Join(s.Dir, DeviceIDFile)
	data, err := os.ReadFile(path)
	if err == nil {
		if id := strings.TrimSpace(string(data)); uuidRE.MatchString(id) {
			return id, nil
		}
	} else if !errors.Is(err, fs.ErrNotExist) {
		return "", err
	}
	id, err := NewUUID()
	if err != nil {
		return "", err
	}
	if err := atomicfile.Write(path, []byte(id+"\n"), filePerm); err != nil {
		return "", err
	}
	return id, nil
}

// NewUUID returns a random (version 4) UUID.
func NewUUID() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	b[6] = b[6]&0x0f | 0x40
	b[8] = b[8]&0x3f | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16]), nil
}

// Token returns the dashboard device token, or "" if there is none.
func (s Store) Token() (string, error) {
	data, err := os.ReadFile(filepath.Join(s.Dir, TokenFile))
	if errors.Is(err, fs.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(data)), nil
}

// SaveToken stores the device token with mode 0600.
func (s Store) SaveToken(token string) error {
	return atomicfile.Write(filepath.Join(s.Dir, TokenFile), []byte(token+"\n"), filePerm)
}

// DeleteToken removes the device token.
func (s Store) DeleteToken() error {
	_, err := atomicfile.Remove(filepath.Join(s.Dir, TokenFile))
	return err
}

// Enrolment returns the school enrolment, or nil if there is none. An
// unreadable file is an error: the caller must treat the computer as
// school-managed rather than free it.
func (s Store) Enrolment() (*Enrolment, error) {
	data, err := os.ReadFile(filepath.Join(s.Dir, SchoolFile))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var e Enrolment
	if err := json.Unmarshal(data, &e); err != nil || !school.IsSchool(e.Ownership) || e.SchoolURL == "" ||
		e.SchoolKey == "" {
		return nil, fmt.Errorf("%w: %s", ErrUnreadable, SchoolFile)
	}
	return &e, nil
}

// SaveEnrolment writes the school enrolment atomically, mode 0600.
func (s Store) SaveEnrolment(e *Enrolment) error {
	e.Schema = Schema
	data, err := json.MarshalIndent(e, "", "  ")
	if err != nil {
		return err
	}
	return atomicfile.Write(filepath.Join(s.Dir, SchoolFile), append(data, '\n'), filePerm)
}

// DeleteEnrolment removes the school enrolment. Only a release by the
// school may call it.
func (s Store) DeleteEnrolment() error {
	_, err := atomicfile.Remove(filepath.Join(s.Dir, SchoolFile))
	return err
}
