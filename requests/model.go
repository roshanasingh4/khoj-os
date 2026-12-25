// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package requests is the one Requests system of Khoj OS: a child asks for
// more time, an app, a website or extra hours on a day, and the right adult
// decides. This package holds the request model, the routing by device
// mode, rate limits, expiry, auto-approve rules, authorization and the HTTP
// API. The parent dashboard (dashboard/) and the school dashboard (school/)
// mount the same Service; the device side is package device (khoj-requests).
// The contract is in docs/contracts.md, "Requests".
package requests

import (
	"fmt"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// Kind is what the child asks for.
type Kind string

// Request kinds.
const (
	MoreTime   Kind = "more_time"   // 15, 30 or 60 more minutes now
	AppInstall Kind = "app_install" // an app from the Khoj store
	Site       Kind = "site"        // unblock one website (only its domain is sent)
	ExtraHours Kind = "extra_hours" // extra time on a given day, with an optional reason
)

// Kinds lists every kind, in the order the UI shows them.
var Kinds = []Kind{MoreTime, AppInstall, Site, ExtraHours}

// Valid reports whether k is a known kind.
func (k Kind) Valid() bool { return slices.Contains(Kinds, k) }

// State is where a request is.
type State string

// Request states. Only Pending changes; the others are final.
const (
	Pending   State = "pending"
	Approved  State = "approved"
	Denied    State = "denied"
	Expired   State = "expired"
	Cancelled State = "cancelled"
)

// Final reports whether s can no longer change.
func (s State) Final() bool { return s != Pending }

// Role is who may decide a request.
type Role string

// Approver roles.
const (
	RoleParent      Role = "parent"       // a guardian on the parent dashboard
	RoleTeacher     Role = "teacher"      // a teacher or the lab in-charge
	RoleSchoolAdmin Role = "school_admin" // the school admin (installs on school computers)
)

// Ownership is the device mode (modes' "Device ownership modes").
const (
	Family = "family"
	Lab    = "school_lab"
	Issued = "school_issued"
)

// ValidOwnership reports whether o is a known device mode.
func ValidOwnership(o string) bool { return o == Family || o == Lab || o == Issued }

// Context is the computer's situation when the child asks. The device sends
// it; the server may know better (Options.Ownership, SchoolHours, Exam).
type Context struct {
	Ownership   string `json:"ownership"`
	SchoolHours bool   `json:"school_hours,omitempty"`
	Exam        bool   `json:"exam,omitempty"`
}

// Ask is what the child asks: the body a device sends.
type Ask struct {
	// ID is chosen by the computer, unique on it. A retry with the same ID
	// returns the same request.
	ID   string `json:"id"`
	Kind Kind   `json:"kind"`
	// Minutes: more_time 15, 30 or 60; extra_hours 15 to 240 in steps of 15.
	Minutes int `json:"minutes,omitempty"`
	// App, AppName, AppTags: app_install. Tags come from the store catalog
	// on the computer (for example "learning"), never from the child.
	App     string   `json:"app,omitempty"`
	AppName string   `json:"app_name,omitempty"`
	AppTags []string `json:"app_tags,omitempty"`
	// Domain: site. Only the host name, never a path or query.
	Domain string `json:"domain,omitempty"`
	// Date and Reason: extra_hours. The reason is optional, typed by the child.
	Date   string `json:"date,omitempty"`
	Reason string `json:"reason,omitempty"`
	// Profile is the family profile or lab student who asked (an id only).
	Profile string  `json:"profile,omitempty"`
	Context Context `json:"context"`
}

// Decider says who decided, for the child's "Approved by Mummy".
type Decider struct {
	Role Role `json:"role"`
	// Name is what the child calls the approver ("Mummy"), or empty: the
	// child's screen then says "your parent", "your teacher", "your school".
	Name string `json:"name,omitempty"`
	// Via: "dashboard", "school", "push", "rule" or "computer" (the PIN or
	// school admin credentials on the computer itself, offline).
	Via string `json:"via"`
	// Rule is the label of the auto-approve rule that decided.
	Rule string `json:"rule,omitempty"`
}

// Decision vias.
const (
	ViaDashboard = "dashboard"
	ViaSchool    = "school"
	ViaPush      = "push"
	ViaRule      = "rule"
	ViaComputer  = "computer"
)

// Apply results reported by the computer.
const (
	AppliedDone   = "done"
	AppliedFailed = "failed"
)

// Request is a stored request.
type Request struct {
	Ask
	// Key is the server's own id of the request (128 random bits). Approver
	// URLs use it; the computer uses its ID.
	Key        string    `json:"key"`
	DeviceID   string    `json:"device_id"`
	DeviceName string    `json:"device_name,omitempty"`
	Approver   Role      `json:"approver"`
	State      State     `json:"state"`
	CreatedAt  time.Time `json:"created_at"`
	ExpiresAt  time.Time `json:"expires_at"`
	DecidedAt  time.Time `json:"decided_at,omitzero"`
	DecidedBy  *Decider  `json:"decided_by,omitempty"`
	// DeciderID is the approver's account id, for the audit log only. It is
	// never sent to the computer.
	DeciderID string `json:"-"`
	// Applied: "", "done" or "failed", as the computer reported.
	Applied    string `json:"applied,omitempty"`
	ApplyError string `json:"apply_error,omitempty"`
	Version    int64  `json:"version"`
}

// Subject is what makes two open requests the same: one open request per
// kind and subject per computer.
func (a *Ask) Subject() string {
	switch a.Kind {
	case AppInstall:
		return string(a.Kind) + ":" + a.App
	case Site:
		return string(a.Kind) + ":" + a.Domain
	case ExtraHours:
		return string(a.Kind) + ":" + a.Date
	}
	return string(a.Kind)
}

// ForDevice is the request as the computer sees it.
type ForDevice struct {
	ID        string    `json:"id"`
	Kind      Kind      `json:"kind"`
	Minutes   int       `json:"minutes,omitempty"`
	App       string    `json:"app,omitempty"`
	Domain    string    `json:"domain,omitempty"`
	Date      string    `json:"date,omitempty"`
	State     State     `json:"state"`
	Approver  Role      `json:"approver"`
	CreatedAt time.Time `json:"created_at"`
	ExpiresAt time.Time `json:"expires_at"`
	DecidedAt time.Time `json:"decided_at,omitzero"`
	DecidedBy *Decider  `json:"decided_by,omitempty"`
	Applied   string    `json:"applied,omitempty"`
	Version   int64     `json:"version"`
}

// Device returns the computer's view of r.
func (r Request) Device() ForDevice {
	return ForDevice{ID: r.ID, Kind: r.Kind, Minutes: r.Minutes, App: r.App, Domain: r.Domain, Date: r.Date,
		State: r.State, Approver: r.Approver, CreatedAt: r.CreatedAt, ExpiresAt: r.ExpiresAt,
		DecidedAt: r.DecidedAt, DecidedBy: r.DecidedBy, Applied: r.Applied, Version: r.Version}
}

// Error is an API error: an HTTP status and a code the UI relies on.
type Error struct {
	Status     int    `json:"-"`
	Code       string `json:"error"`
	Field      string `json:"field,omitempty"`
	RetryAfter int    `json:"retry_after,omitempty"`
	// ID is the existing request, for "already" errors.
	ID string `json:"id,omitempty"`
}

func (e *Error) Error() string {
	if e.Field != "" {
		return fmt.Sprintf("%s (%s)", e.Code, e.Field)
	}
	return e.Code
}

func bad(code, field string) *Error {
	return &Error{Status: http.StatusBadRequest, Code: code, Field: field}
}

// Errors the API returns.
var (
	ErrNotFound       = &Error{Status: http.StatusNotFound, Code: "not_found"}
	ErrExamMode       = &Error{Status: http.StatusConflict, Code: "exam_mode"}
	ErrAlreadyDecided = &Error{Status: http.StatusConflict, Code: "already_decided"}
	ErrNotYours       = &Error{Status: http.StatusForbidden, Code: "not_your_decision"}
	ErrForbidden      = &Error{Status: http.StatusForbidden, Code: "forbidden"}
)

// Limits on fields.
const (
	MaxReasonRunes  = 80
	MaxAppNameRunes = 64
	MaxAppTags      = 8
	MaxDateAhead    = 14 // extra_hours: today to two weeks ahead
	MaxExtraMinutes = 240
)

var (
	idRe      = regexp.MustCompile(`^[A-Za-z0-9_-]{8,64}$`)
	appRe     = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{1,127}$`)
	tagRe     = regexp.MustCompile(`^[a-z][a-z0-9-]{0,23}$`)
	profileRe = regexp.MustCompile(`^[a-z0-9_-]{1,32}$`)
	labelRe   = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$`)
	tldRe     = regexp.MustCompile(`^([a-z]{2,63}|xn--[a-z0-9-]{1,59})$`)
)

// NormalizeDomain checks a site's host name and returns it lower-case,
// without a leading "www.". Only a host name is accepted: no scheme, path,
// port, user or IP address, so nothing but the domain is ever sent.
func NormalizeDomain(s string) (string, bool) {
	s = strings.TrimSuffix(strings.ToLower(strings.TrimSpace(s)), ".")
	if len(s) == 0 || len(s) > 253 {
		return "", false
	}
	labels := strings.Split(s, ".")
	if len(labels) < 2 {
		return "", false
	}
	for _, l := range labels {
		if !labelRe.MatchString(l) {
			return "", false
		}
	}
	if !tldRe.MatchString(labels[len(labels)-1]) {
		return "", false
	}
	if labels[0] == "www" && len(labels) > 2 {
		s = strings.Join(labels[1:], ".")
	}
	return s, true
}

// cleanText trims s and refuses control characters and angle brackets.
func cleanText(s string, max int) (string, bool) {
	s = strings.Join(strings.Fields(s), " ")
	if utf8.RuneCountInString(s) > max || !utf8.ValidString(s) {
		return "", false
	}
	for _, r := range s {
		if unicode.IsControl(r) || r == '<' || r == '>' {
			return "", false
		}
	}
	return s, true
}

// Normalize checks a and fills in the canonical form of its fields. today
// is the computer's local date.
func (a *Ask) Normalize(today time.Time) error {
	if !idRe.MatchString(a.ID) {
		return bad("bad_request", "id")
	}
	if !a.Kind.Valid() {
		return bad("bad_kind", "kind")
	}
	if !ValidOwnership(a.Context.Ownership) {
		return bad("bad_request", "context.ownership")
	}
	if a.Profile != "" && !profileRe.MatchString(a.Profile) {
		return bad("bad_request", "profile")
	}
	// Only the fields of the kind may be sent.
	other := func(set bool, field string) error {
		if set {
			return bad("bad_request", field)
		}
		return nil
	}
	var errs []error
	switch a.Kind {
	case MoreTime:
		if a.Minutes != 15 && a.Minutes != 30 && a.Minutes != 60 {
			return bad("bad_minutes", "minutes")
		}
		errs = append(errs, other(a.App != "" || a.AppName != "" || len(a.AppTags) > 0, "app"),
			other(a.Domain != "", "domain"), other(a.Date != "" || a.Reason != "", "date"))
	case ExtraHours:
		if a.Minutes < 15 || a.Minutes > MaxExtraMinutes || a.Minutes%15 != 0 {
			return bad("bad_minutes", "minutes")
		}
		d, err := time.ParseInLocation(time.DateOnly, a.Date, today.Location())
		day := time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, today.Location())
		if err != nil || d.Before(day) || d.After(day.AddDate(0, 0, MaxDateAhead)) {
			return bad("bad_date", "date")
		}
		r, ok := cleanText(a.Reason, MaxReasonRunes)
		if !ok {
			return bad("bad_reason", "reason")
		}
		a.Reason = r
		errs = append(errs, other(a.App != "" || a.AppName != "" || len(a.AppTags) > 0, "app"), other(a.Domain != "", "domain"))
	case AppInstall:
		if !appRe.MatchString(a.App) {
			return bad("bad_app", "app")
		}
		n, ok := cleanText(a.AppName, MaxAppNameRunes)
		if !ok {
			return bad("bad_app", "app_name")
		}
		a.AppName = n
		if len(a.AppTags) > MaxAppTags {
			return bad("bad_app", "app_tags")
		}
		for _, t := range a.AppTags {
			if !tagRe.MatchString(t) {
				return bad("bad_app", "app_tags")
			}
		}
		errs = append(errs, other(a.Minutes != 0, "minutes"), other(a.Domain != "", "domain"), other(a.Date != "" || a.Reason != "", "date"))
	case Site:
		d, ok := NormalizeDomain(a.Domain)
		if !ok {
			return bad("bad_domain", "domain")
		}
		a.Domain = d
		errs = append(errs, other(a.Minutes != 0, "minutes"), other(a.App != "" || a.AppName != "" || len(a.AppTags) > 0, "app"),
			other(a.Date != "" || a.Reason != "", "date"))
	}
	for _, e := range errs {
		if e != nil {
			return e
		}
	}
	return nil
}
