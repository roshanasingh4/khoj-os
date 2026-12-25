// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package api

// Khoj OS device-policy endpoints ("Dashboard device-policy endpoints" in
// Khoj OS docs/contracts.md):
//
//	POST /api/devices/claim/start      device, no token yet
//	GET  /api/devices/claim/status     device, with its claim token
//	GET  /api/devices/policy           device, bearer device token, ETag
//	POST /api/devices/usage            device, bearer device token
//	POST /api/devices/update-status    device, bearer device token
//	PUT  /api/devices/{id}/policy      guardian, dashboard session + CSRF

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"mime"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/roshanasingh4/khoj-os/dashboard/internal/auth"
	"github.com/roshanasingh4/khoj-os/dashboard/internal/policy"
	"github.com/roshanasingh4/khoj-os/dashboard/internal/ratelimit"
	"github.com/roshanasingh4/khoj-os/dashboard/internal/store"
)

// Device-policy limits.
const (
	// ClaimTTL is how long a QR code can be scanned and approved.
	ClaimTTL = 10 * time.Minute
	// ClaimCollectTTL is how long, after approval, the computer has to
	// collect its device token.
	ClaimCollectTTL = 10 * time.Minute

	ClaimStartLimit    = 30 // per client address; a school lab may link many computers at once
	ClaimStartWindow   = 15 * time.Minute
	ClaimStatusLimit   = 600 // per claim: one check a second and a half for its lifetime
	ClaimStatusWindow  = 15 * time.Minute
	ClaimUnknownLimit  = 60 // unknown claim tokens, per client address
	ClaimUnknownWindow = 15 * time.Minute
	PolicyFetchLimit   = 120 // per device; it asks every 5 minutes
	PolicyFetchWindow  = time.Hour
	UsageLimit         = 60 // per device
	UsageWindow        = time.Hour
	PolicyPutLimit     = 120 // per guardian
	PolicyPutWindow    = time.Hour

	MaxUsageDays    = 31
	MaxUsageMinutes = 1440
	UsageSchema     = 1

	errInvalidPolicy      = "invalid_policy"
	errCSRF               = "csrf"
	errPreconditionFailed = "precondition_failed"
)

// Claim states sent to the computer.
const (
	StateWaiting = "waiting"
	StateLinked  = "linked"
	StateDenied  = "denied"
	StateExpired = "expired"
)

type devicePolicyLimits struct {
	claimStart   *ratelimit.Limiter
	claimStatus  *ratelimit.Limiter
	claimUnknown *ratelimit.Limiter
	policyFetch  *ratelimit.Limiter
	usage        *ratelimit.Limiter
	policyPut    *ratelimit.Limiter
	poll         *ratelimit.Limiter
	ack          *ratelimit.Limiter
	command      *ratelimit.Limiter
	updates      *ratelimit.Limiter
}

func newDevicePolicyLimits() devicePolicyLimits {
	return devicePolicyLimits{
		claimStart:   ratelimit.New(ClaimStartLimit, ClaimStartWindow),
		claimStatus:  ratelimit.New(ClaimStatusLimit, ClaimStatusWindow),
		claimUnknown: ratelimit.New(ClaimUnknownLimit, ClaimUnknownWindow),
		policyFetch:  ratelimit.New(PolicyFetchLimit, PolicyFetchWindow),
		usage:        ratelimit.New(UsageLimit, UsageWindow),
		policyPut:    ratelimit.New(PolicyPutLimit, PolicyPutWindow),
		poll:         ratelimit.New(PollLimit, PollWindow),
		ack:          ratelimit.New(AckLimit, AckWindow),
		command:      ratelimit.New(CommandLimit, CommandWindow),
		updates:      ratelimit.New(UpdateStatusLimit, UpdateStatusWindow),
	}
}

func (l devicePolicyLimits) setClock(now func() time.Time) {
	for _, x := range []*ratelimit.Limiter{l.claimStart, l.claimStatus, l.claimUnknown, l.policyFetch, l.usage, l.policyPut,
		l.poll, l.ack, l.command, l.updates} {
		x.SetClock(now)
	}
}

func (a *API) registerDevicePolicy(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/devices/claim/start", a.claimStart)
	mux.HandleFunc("GET /api/devices/claim/status", a.claimStatus)
	mux.HandleFunc("GET /api/devices/policy", a.devicePolicy)
	mux.HandleFunc("POST /api/devices/usage", a.deviceUsage)
	mux.HandleFunc("POST /api/devices/erase", a.deviceErase)
	mux.HandleFunc("POST /api/devices/update-status", a.deviceUpdateStatus)
	mux.HandleFunc("PUT /api/devices/{id}/policy", a.putDevicePolicy)
	a.registerCommands(mux)
}

// devicePolicyAllow returns the Allow header for a device-policy path, or
// "" if path is not one.
func devicePolicyAllow(path string) string {
	if allow := commandsAllow(path); allow != "" {
		return allow
	}
	switch path {
	case "/api/devices/claim/start", "/api/devices/usage", "/api/devices/erase", "/api/devices/update-status":
		return http.MethodPost
	case "/api/devices/claim/status", "/api/devices/policy":
		return "GET, HEAD"
	}
	if rest, ok := strings.CutPrefix(path, "/api/devices/"); ok {
		if id, ok := strings.CutSuffix(rest, "/policy"); ok && id != "" && !strings.Contains(id, "/") {
			return http.MethodPut
		}
	}
	return ""
}

// readBody reads a JSON body of at most MaxBodyBytes.
func readBody(w http.ResponseWriter, r *http.Request) ([]byte, error) {
	if ct := r.Header.Get("Content-Type"); ct != "" {
		mt, _, err := mime.ParseMediaType(ct)
		if err != nil || mt != "application/json" {
			return nil, errors.New("content type is not application/json")
		}
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, MaxBodyBytes))
	if err != nil {
		return nil, err
	}
	if !utf8.Valid(body) {
		return nil, errors.New("body is not UTF-8")
	}
	return body, nil
}

// decodeStrict reads a JSON body into v, refusing unknown fields, so a
// device cannot send more than the protocol allows (ADR 0010).
func decodeStrict(w http.ResponseWriter, r *http.Request, v any) error {
	body, err := readBody(w, r)
	if err != nil {
		return err
	}
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		return err
	}
	if dec.More() {
		return errors.New("trailing data after JSON value")
	}
	return nil
}

func rateLimited(w http.ResponseWriter, window time.Duration) {
	w.Header().Set("Retry-After", strconv.Itoa(int(window.Seconds())))
	writeError(w, http.StatusTooManyRequests, errRateLimited)
}

// --- linking with a QR code ---

var osDeviceID = regexp.MustCompile(`^[A-Za-z0-9_-]{8,64}$`)

// ValidOSDeviceID reports whether s is a computer's own id: 8 to 64
// letters, digits, '-' or '_' (a machine id or a UUID).
func ValidOSDeviceID(s string) bool { return osDeviceID.MatchString(s) }

// ValidDeviceName reports whether s is 1 to 64 printable characters.
func ValidDeviceName(s string) bool {
	if strings.TrimSpace(s) != s || s == "" || utf8.RuneCountInString(s) > MaxDeviceNameLen {
		return false
	}
	for _, r := range s {
		if !unicode.IsPrint(r) {
			return false
		}
	}
	return true
}

type claimStartRequest struct {
	DeviceID   string `json:"device_id"`
	DeviceName string `json:"device_name"`
}

type claimStartResponse struct {
	ClaimToken string `json:"claim_token"`
	QRURL      string `json:"qr_url"`
	ExpiresAt  string `json:"expires_at"`
}

func (a *API) claimStart(w http.ResponseWriter, r *http.Request) {
	if !a.dp.claimStart.Allow(a.ClientIP(r)) {
		rateLimited(w, ClaimStartWindow)
		return
	}
	var req claimStartRequest
	if err := decodeStrict(w, r, &req); err != nil || !ValidOSDeviceID(req.DeviceID) || !ValidDeviceName(req.DeviceName) {
		writeError(w, http.StatusBadRequest, errBadRequest)
		return
	}
	// Two secrets: the claim token stays on the computer and is the only
	// way to collect the device token; the link code goes in the QR code.
	// Someone who photographs the QR code can open the approval page but
	// cannot collect the token.
	claim, link := auth.NewToken(), auth.NewToken()
	now := a.Now()
	exp := now.Add(ClaimTTL)
	if err := a.Store.CreateDeviceClaim(r.Context(), auth.HashToken(claim), auth.HashToken(link), req.DeviceID, req.DeviceName, now, exp); err != nil {
		a.internal(w, "create claim", err)
		return
	}
	a.Log.Info("device claim started")
	writeJSON(w, http.StatusCreated, claimStartResponse{
		ClaimToken: claim,
		QRURL:      strings.TrimRight(a.BaseURL(r), "/") + "/link?c=" + link,
		ExpiresAt:  exp.UTC().Format(time.RFC3339),
	})
}

type claimStatusResponse struct {
	State       string `json:"state"`
	DeviceToken string `json:"device_token,omitempty"`
	DeviceID    string `json:"device_id,omitempty"`
}

func (a *API) claimStatus(w http.ResponseWriter, r *http.Request) {
	tok := r.URL.Query().Get("c")
	if len(tok) != deviceTokenLength {
		writeError(w, http.StatusBadRequest, errBadRequest)
		return
	}
	ip := a.ClientIP(r)
	if a.dp.claimUnknown.Blocked(ip) {
		rateLimited(w, ClaimUnknownWindow)
		return
	}
	h := auth.HashToken(tok)
	c, err := a.Store.DeviceClaimByClaim(r.Context(), h)
	if errors.Is(err, store.ErrNotFound) {
		a.dp.claimUnknown.Add(ip)
		writeJSON(w, http.StatusOK, claimStatusResponse{State: StateExpired})
		return
	}
	if err != nil {
		a.internal(w, "claim lookup", err)
		return
	}
	if !a.dp.claimStatus.Allow(fmt.Sprint(c.ID)) {
		rateLimited(w, ClaimStatusWindow)
		return
	}
	now := a.Now()
	switch {
	case c.State == store.ClaimDenied:
		writeJSON(w, http.StatusOK, claimStatusResponse{State: StateDenied})
		return
	case c.State == store.ClaimWaiting && now.Before(c.ExpiresAt):
		writeJSON(w, http.StatusOK, claimStatusResponse{State: StateWaiting})
		return
	case c.State != store.ClaimApproved || !now.Before(c.ExpiresAt):
		// Expired, or the token was already collected: each claim gives
		// out one token only.
		writeJSON(w, http.StatusOK, claimStatusResponse{State: StateExpired})
		return
	}
	token := auth.NewToken()
	d, err := a.Store.CollectDeviceClaim(r.Context(), h, auth.HashToken(token), auth.NewUUID(), policy.Default().JSON(), now)
	if errors.Is(err, store.ErrNotFound) {
		writeJSON(w, http.StatusOK, claimStatusResponse{State: StateExpired})
		return
	}
	if err != nil {
		a.internal(w, "collect claim", err)
		return
	}
	a.Log.Info("khoj os device linked", "device", d.ID, "group", d.GroupID)
	a.audit(r.Context(), "device.link", fmt.Sprintf("%s (%s)", d.Nickname, d.GroupName))
	writeJSON(w, http.StatusOK, claimStatusResponse{State: StateLinked, DeviceToken: token, DeviceID: d.ID})
}

// --- policy and usage, for the computer ---

// authOSDevice is authDevice for Khoj OS computers only. A browser's token
// gets 401 here, as if it were unknown.
func (a *API) authOSDevice(w http.ResponseWriter, r *http.Request) (store.Device, bool) {
	d, ok := a.authDevice(w, r)
	if ok && d.Platform != store.PlatformKhojOS {
		w.Header().Set("WWW-Authenticate", `Bearer realm="khoj", error="invalid_token"`)
		writeError(w, http.StatusUnauthorized, errUnauthorized)
		return d, false
	}
	return d, ok
}

func (a *API) devicePolicy(w http.ResponseWriter, r *http.Request) {
	dev, ok := a.authOSDevice(w, r)
	if !ok {
		return
	}
	if !a.dp.policyFetch.Allow(dev.ID) {
		rateLimited(w, PolicyFetchWindow)
		return
	}
	d, err := a.Store.OSDevice(r.Context(), dev.ID)
	if errors.Is(err, store.ErrNotFound) { // unlinked while we were working
		writeError(w, http.StatusUnauthorized, errUnauthorized)
		return
	}
	if err != nil {
		a.internal(w, "policy lookup", err)
		return
	}
	if err := a.Store.TouchOSDevice(r.Context(), d.ID, a.Now()); err != nil && !errors.Is(err, store.ErrNotFound) {
		a.Log.Error("touch device", "err", err)
	}
	etag := policy.ETag(d.Revision, d.Policy)
	h := w.Header()
	h.Set("ETag", etag)
	// The computer may keep the policy, but must ask again before using a
	// copy it has not checked.
	h.Set("Cache-Control", "private, no-cache")
	if inm := r.Header.Get("If-None-Match"); inm != "" && policy.MatchETag(inm, etag) {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	h.Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	if r.Method != http.MethodHead {
		_, _ = w.Write(append(d.Policy, '\n'))
	}
}

type usageDay struct {
	Date         string         `json:"date"`
	Minutes      *int           `json:"minutes"`
	Apps         map[string]int `json:"apps"`
	SafetyAlerts *int           `json:"safety_alerts"`
	ClockChanges *int           `json:"clock_changes"`
	TimeOver     bool           `json:"time_over"`

	// Practice is the day's maths practice totals (optional).
	Practice *usagePractice `json:"practice"`
	// Reading is the day's reading coach totals (optional).
	Reading  *usageReading  `json:"reading"`
}

type usageReading struct {
	Sessions *int `json:"sessions"`
	Minutes  *int `json:"minutes"`
	Words    *int `json:"words"`
}

// Reading limits, as policyd applies them.
const (
	MaxReadingSessions = 500
	MaxReadingWords    = 200000
)

// validReading checks a day's reading totals and returns them as stored.
func validReading(r *usageReading) (*store.Reading, bool) {
	if r == nil {
		return nil, true
	}
	if r.Sessions == nil || *r.Sessions < 1 || *r.Sessions > MaxReadingSessions ||
		r.Minutes == nil || *r.Minutes < 0 || *r.Minutes > MaxUsageMinutes ||
		r.Words == nil || *r.Words < 0 || *r.Words > MaxReadingWords {
		return nil, false
	}
	return &store.Reading{Sessions: *r.Sessions, Minutes: *r.Minutes, Words: *r.Words}, true
}

type usagePractice struct {
	Minutes        *int `json:"minutes"`
	SkillsMastered *int `json:"skills_mastered"`
}

// MaxSkillsMastered is the most skills one day of practice may say were
// learnt.
const MaxSkillsMastered = 500

type usageRequest struct {
	Schema *int       `json:"schema"`
	Days   []usageDay `json:"days"`

	// Profiles is each family profile's minutes on the report's dates
	// (docs/contracts.md, "Family profiles"). Optional.
	Profiles []usageProfile `json:"profiles"`
}

type usageProfileDay struct {
	Date    string        `json:"date"`
	Minutes *int          `json:"minutes"`
	Reading *usageReading `json:"reading"`
}

type usageProfile struct {
	ID   string            `json:"id"`
	Name string            `json:"name"`
	Kind string            `json:"kind"`
	Days []usageProfileDay `json:"days"`
}

// MaxUsageProfiles is the most family profiles one usage report may carry.
const MaxUsageProfiles = 8

// MaxProfileName is the longest profile name, in characters.
const MaxProfileName = 64

// profileIDRe is khoj-profiles' id rule.
var profileIDRe = regexp.MustCompile(`^[a-z][a-z0-9]{0,15}$`)

// ValidateProfileUsage checks the profiles of a usage report whose days
// are dates, and returns one row per profile and date. Only id, name, kind
// and minutes are kept; a profile day on a date the report does not carry
// is refused.
func ValidateProfileUsage(profiles []usageProfile, dates map[string]bool) ([]store.ProfileUsage, error) {
	if len(profiles) > MaxUsageProfiles {
		return nil, fmt.Errorf("more than %d profiles", MaxUsageProfiles)
	}
	seen := map[string]bool{}
	var out []store.ProfileUsage
	for _, p := range profiles {
		if !profileIDRe.MatchString(p.ID) {
			return nil, errors.New("bad profile id")
		}
		if seen[p.ID] {
			return nil, fmt.Errorf("duplicate profile %s", p.ID)
		}
		seen[p.ID] = true
		if !validProfileName(p.Name) {
			return nil, fmt.Errorf("bad name for profile %s", p.ID)
		}
		kind := p.Kind
		if kind == "" {
			kind = "student"
		}
		if kind != "student" && kind != "parent" {
			return nil, fmt.Errorf("bad kind for profile %s", p.ID)
		}
		if len(p.Days) > MaxUsageDays {
			return nil, fmt.Errorf("too many days for profile %s", p.ID)
		}
		days := map[string]bool{}
		for _, d := range p.Days {
			if !dates[d.Date] || days[d.Date] {
				return nil, fmt.Errorf("bad date for profile %s", p.ID)
			}
			days[d.Date] = true
			if d.Minutes == nil || *d.Minutes < 0 || *d.Minutes > MaxUsageMinutes {
				return nil, fmt.Errorf("bad minutes for profile %s", p.ID)
			}
			reading, ok := validReading(d.Reading)
			if !ok {
				return nil, fmt.Errorf("bad reading for profile %s", p.ID)
			}
			out = append(out, store.ProfileUsage{Date: d.Date, ProfileID: p.ID, Name: p.Name, Kind: kind, Minutes: *d.Minutes, Reading: reading})
		}
	}
	return out, nil
}

// validProfileName reports whether name is a profile name the dashboard
// may store and show: at most MaxProfileName characters of printable text.
func validProfileName(name string) bool {
	if !utf8.ValidString(name) || utf8.RuneCountInString(name) > MaxProfileName {
		return false
	}
	for _, r := range name {
		if !unicode.IsPrint(r) && r != ' ' {
			return false
		}
	}
	return true
}

// MaxUsageApps is the most apps one day of a usage report may name.
const MaxUsageApps = 50

// MaxSafetyAlerts is the most help alerts one day may carry. Safety
// warnings (safety_events) never leave the computer, so a report with them
// is refused as an unknown field.
const MaxSafetyAlerts = 100

// MaxClockChanges is the most clock changes one day may carry. Only the
// count leaves the computer, never the times (compliance/DATA-MAP.md C14).
const MaxClockChanges = 20

// ValidateUsage checks a usage report against the protocol limits, relative
// to now, and returns the days to store and, for days that carry apps, the
// minutes per app.
func ValidateUsage(req usageRequest, now time.Time) ([]store.UsageDay, map[string][]store.AppUsage, error) {
	if req.Schema != nil && *req.Schema != UsageSchema {
		return nil, nil, errors.New("unsupported schema")
	}
	if len(req.Days) < 1 || len(req.Days) > MaxUsageDays {
		return nil, nil, fmt.Errorf("days must have 1 to %d entries", MaxUsageDays)
	}
	// Dates are in the computer's time zone, so allow one day either side
	// of the server's UTC date.
	u := now.UTC()
	today := time.Date(u.Year(), u.Month(), u.Day(), 0, 0, 0, 0, time.UTC)
	latest := today.AddDate(0, 0, FutureSlackDays)
	earliest := today.AddDate(0, 0, -MaxPastDays-FutureSlackDays)
	seen := map[string]bool{}
	out := make([]store.UsageDay, 0, len(req.Days))
	var apps map[string][]store.AppUsage
	for _, d := range req.Days {
		t, err := time.Parse(time.DateOnly, d.Date)
		if err != nil || t.Format(time.DateOnly) != d.Date {
			return nil, nil, fmt.Errorf("bad date %q", d.Date)
		}
		if t.After(latest) || t.Before(earliest) {
			return nil, nil, fmt.Errorf("date %s out of range", d.Date)
		}
		if seen[d.Date] {
			return nil, nil, fmt.Errorf("duplicate date %s", d.Date)
		}
		seen[d.Date] = true
		if d.Minutes == nil || *d.Minutes < 0 || *d.Minutes > MaxUsageMinutes {
			return nil, nil, fmt.Errorf("bad minutes for %s", d.Date)
		}
		day := store.UsageDay{Date: d.Date, Minutes: *d.Minutes}
		if a := d.SafetyAlerts; a != nil {
			if *a < 0 || *a > MaxSafetyAlerts {
				return nil, nil, fmt.Errorf("bad safety_alerts for %s", d.Date)
			}
			day.SafetyAlerts = *a
		}
		if c := d.ClockChanges; c != nil {
			if *c < 0 || *c > MaxClockChanges {
				return nil, nil, fmt.Errorf("bad clock_changes for %s", d.Date)
			}
			day.ClockChanges = *c
		}
		day.TimeOver = d.TimeOver
		if p := d.Practice; p != nil {
			if p.Minutes == nil || *p.Minutes < 0 || *p.Minutes > MaxUsageMinutes ||
				p.SkillsMastered == nil || *p.SkillsMastered < 0 || *p.SkillsMastered > MaxSkillsMastered {
				return nil, nil, fmt.Errorf("bad practice for %s", d.Date)
			}
			day.Practice = &store.Practice{Minutes: *p.Minutes, SkillsMastered: *p.SkillsMastered}
		}
		reading, ok := validReading(d.Reading)
		if !ok {
			return nil, nil, fmt.Errorf("bad reading for %s", d.Date)
		}
		day.Reading = reading
		out = append(out, day)
		if d.Apps == nil {
			continue
		}
		if len(d.Apps) > MaxUsageApps {
			return nil, nil, fmt.Errorf("more than %d apps on %s", MaxUsageApps, d.Date)
		}
		list := make([]store.AppUsage, 0, len(d.Apps))
		for _, app := range slices.Sorted(maps.Keys(d.Apps)) {
			m := d.Apps[app]
			if !policy.ValidAppID(app) {
				return nil, nil, fmt.Errorf("bad app id on %s", d.Date)
			}
			if m < 0 || m > MaxUsageMinutes {
				return nil, nil, fmt.Errorf("bad app minutes on %s", d.Date)
			}
			list = append(list, store.AppUsage{Date: d.Date, App: app, Minutes: m})
		}
		if apps == nil {
			apps = map[string][]store.AppUsage{}
		}
		apps[d.Date] = list
	}
	return out, apps, nil
}

func (a *API) deviceUsage(w http.ResponseWriter, r *http.Request) {
	dev, ok := a.authOSDevice(w, r)
	if !ok {
		return
	}
	if !a.dp.usage.Allow(dev.ID) {
		rateLimited(w, UsageWindow)
		return
	}
	var req usageRequest
	if err := decodeStrict(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, errBadRequest)
		return
	}
	days, apps, err := ValidateUsage(req, a.Now())
	var profiles []store.ProfileUsage
	if err == nil && req.Profiles != nil {
		dates := make(map[string]bool, len(days))
		for _, d := range days {
			dates[d.Date] = true
		}
		profiles, err = ValidateProfileUsage(req.Profiles, dates)
	}
	if err != nil {
		a.Log.Debug("usage rejected", "device", dev.ID, "reason", err.Error())
		writeError(w, http.StatusBadRequest, errBadRequest)
		return
	}
	if err := a.Store.ReplaceUsage(r.Context(), dev.ID, days, a.Now()); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusUnauthorized, errUnauthorized)
			return
		}
		a.internal(w, "store usage", err)
		return
	}
	if len(apps) > 0 {
		if err := a.Store.ReplaceAppUsage(r.Context(), dev.ID, apps); err != nil && !errors.Is(err, store.ErrNotFound) {
			a.internal(w, "store app usage", err)
			return
		}
	}
	if req.Profiles != nil {
		dates := make([]string, 0, len(days))
		for _, d := range days {
			dates = append(dates, d.Date)
		}
		if err := a.Store.ReplaceProfileUsage(r.Context(), dev.ID, dates, profiles); err != nil && !errors.Is(err, store.ErrNotFound) {
			a.internal(w, "store profile usage", err)
			return
		}
	}
	writeJSON(w, http.StatusOK, map[string]int{"accepted_days": len(days)})
}

// deviceErase is the computer's "Delete my child's data", and what it asks
// for when it is unlinked on the computer: delete it and everything held
// about it (docs/contracts.md, "Guardian consent and erasure"). The audit
// entry has no name in it. A retry after success gets 401, which the
// computer also takes as done.
func (a *API) deviceErase(w http.ResponseWriter, r *http.Request) {
	dev, ok := a.authOSDevice(w, r)
	if !ok {
		return
	}
	if err := a.Store.EraseOSDevice(r.Context(), dev.ID); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusUnauthorized, errUnauthorized)
			return
		}
		a.internal(w, "erase computer", err)
		return
	}
	a.Log.Info("khoj os device erased its data", "device", dev.ID)
	a.audit(r.Context(), "device.erase", dev.ID)
	w.WriteHeader(http.StatusNoContent)
}

// --- policy, for the guardian ---

var crossOrigin = http.NewCrossOriginProtection()

func (a *API) putDevicePolicy(w http.ResponseWriter, r *http.Request) {
	u, csrf, ok := a.Session(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, errUnauthorized)
		return
	}
	// /api/ is exempt from the server's cross-origin check because devices
	// use it; this endpoint uses the dashboard cookie, so check here, and
	// also ask for the session's CSRF token in a header.
	if err := crossOrigin.Check(r); err != nil || !auth.Equal(r.Header.Get("X-CSRF-Token"), csrf) {
		writeError(w, http.StatusForbidden, errCSRF)
		return
	}
	if !a.dp.policyPut.Allow(fmt.Sprint(u.ID)) {
		rateLimited(w, PolicyPutWindow)
		return
	}
	id := r.PathValue("id")
	if len(id) != 36 {
		writeError(w, http.StatusNotFound, errNotFound)
		return
	}
	d, err := a.Store.OSDevice(r.Context(), id)
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, errNotFound)
		return
	}
	if err != nil {
		a.internal(w, "policy lookup", err)
		return
	}
	if u.Role != store.RoleAdmin {
		member, err := a.Store.IsMember(r.Context(), d.GroupID, u.ID)
		if err != nil {
			a.internal(w, "membership", err)
			return
		}
		if !member {
			// Same answer as a missing device, so ids cannot be probed.
			writeError(w, http.StatusNotFound, errNotFound)
			return
		}
	}
	var ifRev int64
	if im := r.Header.Get("If-Match"); im != "" {
		if !policy.MatchETag(im, policy.ETag(d.Revision, d.Policy)) {
			writeError(w, http.StatusPreconditionFailed, errPreconditionFailed)
			return
		}
		ifRev = d.Revision
	}
	body, err := readBody(w, r)
	if err != nil {
		writeError(w, http.StatusBadRequest, errBadRequest)
		return
	}
	p, err := policy.Parse(body)
	if err != nil {
		resp := map[string]string{"error": errInvalidPolicy}
		var pe *policy.Error
		if errors.As(err, &pe) {
			resp["field"], resp["reason"] = pe.Field, pe.Reason
		}
		writeJSON(w, http.StatusBadRequest, resp)
		return
	}
	pj := p.JSON()
	rev, err := a.Store.SaveDevicePolicy(r.Context(), d.ID, pj, ifRev, u.Email, a.Now())
	switch {
	case errors.Is(err, store.ErrConflict):
		writeError(w, http.StatusPreconditionFailed, errPreconditionFailed)
		return
	case errors.Is(err, store.ErrNotFound):
		writeError(w, http.StatusNotFound, errNotFound)
		return
	case err != nil:
		a.internal(w, "save policy", err)
		return
	}
	if err := a.Store.AddAudit(r.Context(), store.AuditEntry{At: a.Now(), Actor: u.Email, Action: "device.policy",
		Detail: fmt.Sprintf("%s (%s)", d.Nickname, d.GroupName)}); err != nil {
		a.Log.Error("audit log write failed", "action", "device.policy", "err", err)
	}
	w.Header().Set("ETag", policy.ETag(rev, pj))
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(append(pj, '\n'))
}
