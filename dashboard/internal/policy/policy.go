// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package policy is the Khoj OS device policy: the rules a guardian sets on
// the dashboard and khoj-policyd enforces on the computer (run hours, daily
// limit, install lock, allowed apps, sites, SafeSearch and exam mode). The
// JSON form is the "Policy" object in Khoj OS docs/contracts.md.
package policy

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/roshanasingh4/khoj-os/dashboard/internal/hostname"
)

// Version is the only policy version this server knows.
const Version = 1

// Limits on a policy.
const (
	MaxRanges        = 28 // up to four ranges a day
	MaxApps          = 100
	MaxAppIDLen      = 128
	MaxSites         = 500 // in each of blocked_sites, allowed_sites and exam_sites
	MinDailyLimit    = 1
	MaxDailyLimit    = 1440
	MaxPolicyBytes   = 64 << 10 // as the contract's request bodies
	MaxAppRules      = 100
	MaxBlockedApps   = 100
	MaxAppsVersion   = 1000
	AppsVersion      = 3 // the version of KnownApps (allowed_apps_version)
	BrowserApp       = "khoj-browser"
	minutesInDay     = 24 * 60
	maxRangesPerDays = 4
)

// Days are the day names, Monday first, as they appear in run_hours.
var Days = []string{"mon", "tue", "wed", "thu", "fri", "sat", "sun"}

// KnownApps are Khoj's own apps, offered as checkboxes on the dashboard.
// Other app ids (Flatpak ids) can be added by hand. The list is versioned
// (allowed_apps_version in the contract): version 1 was the first five,
// version 2 added life skills, typing, maths practice and the welcome tour,
// version 3 the reading coach. A policy saved at an older version allows
// the newer apps unless blocked_apps names them.
var KnownApps = []string{
	BrowserApp, "khoj-books", "khoj-tutor", "khoj-coding", "khoj-wiki",
	"khoj-lifeskills", "khoj-skills", "khoj-practice", "khoj-welcome-tour",
	"khoj-reading",
}

// appSince is the KnownApps version that first had each app.
var appSince = map[string]int{
	"khoj-lifeskills": 2, "khoj-skills": 2, "khoj-practice": 2, "khoj-welcome-tour": 2,
	"khoj-reading": 3,
}

// Hub modes (the policy's hub field). Missing means HubTeacher.
const (
	HubOff     = "off"
	HubTeacher = "teacher"
	HubOn      = "on"
)

// Range is one weekly range of allowed computer time, in the device's
// local time. "24:00" as End means the end of the day; an End at or before
// Start runs past midnight into the next day.
type Range struct {
	Days  []string `json:"days"`
	Start string   `json:"start"`
	End   string   `json:"end"`
}

// Policy is a device policy.
type Policy struct {
	Version           int      `json:"version"`
	InstallAllowed    bool     `json:"install_allowed"`
	RunHours          []Range  `json:"run_hours"`
	DailyLimitMinutes *int     `json:"daily_limit_minutes"`
	AllowedApps       []string `json:"allowed_apps"`
	BlockedSites      []string `json:"blocked_sites"`
	AllowedSitesOnly  bool     `json:"allowed_sites_only"`
	SafeSearch        bool     `json:"safe_search"`
	ExamMode          bool     `json:"exam_mode"`
	// Optional in the contract, with these defaults: [], [] and true.
	AllowedSites []string `json:"allowed_sites"` // the only sites that open when AllowedSitesOnly is set
	ExamSites    []string `json:"exam_sites"`    // the sites that open in exam mode
	FamilyFilter bool     `json:"family_filter"` // the family DNS filter
	// AppRules are per-app limits and hours, keyed by app id. Left out of
	// the JSON when empty, so policies without them keep their ETag.
	AppRules map[string]AppRule `json:"app_rules,omitempty"`
	// Hub is the classroom hub mode: off, teacher or on ("" is teacher).
	Hub string `json:"hub,omitempty"`
	// AllowedAppsVersion is the KnownApps version AllowedApps was chosen
	// from (nil is 1). Known apps that came later stay allowed unless
	// BlockedApps names them.
	AllowedAppsVersion *int `json:"allowed_apps_version,omitempty"`
	// BlockedApps are apps turned off on purpose, whatever AllowedApps says.
	BlockedApps []string `json:"blocked_apps,omitempty"`
	// Updates (contract "Policy fields for updates"): the channel ("" is
	// stable), whether every update is paused, and internet downloads only
	// from 22:00 to 06:00. Missing means stable, false and false.
	UpdateChannel   string `json:"update_channel,omitempty"`
	UpdatesPaused   bool   `json:"updates_paused,omitempty"`
	UpdateNightOnly bool   `json:"update_night_only,omitempty"`
	// HealthReports is the beta programme's "Help test Khoj OS: send daily
	// health counts" switch (contract "Beta programme"); false by default.
	HealthReports bool `json:"health_reports,omitempty"`
}

// Update channels (update_channel).
var UpdateChannels = []string{"stable", "beta", "canary"}

// FeedbackApp is Send feedback and Software updates: always allowed, so it
// can never be blocked.
const FeedbackApp = "khoj-feedback"

// AppAllowed reports whether app id may run under p, as khoj-policyd
// decides it: listed and not blocked, or a known app newer than the
// policy's AllowedAppsVersion and not blocked.
func (p Policy) AppAllowed(id string) bool {
	if slices.Contains(p.BlockedApps, id) {
		return false
	}
	if slices.Contains(p.AllowedApps, id) {
		return true
	}
	v := 1
	if p.AllowedAppsVersion != nil {
		v = *p.AllowedAppsVersion
	}
	since, known := appSince[id]
	return known && since > v
}

// AppRule narrows when one app may be in front: a daily limit in minutes
// and allowed hours in the same form as the computer's own run_hours. An
// empty RunHours means any time the computer itself is allowed.
type AppRule struct {
	DailyLimitMinutes *int    `json:"daily_limit_minutes"`
	RunHours          []Range `json:"run_hours"`
}

// Empty reports whether the rule sets nothing.
func (r AppRule) Empty() bool { return r.DailyLimitMinutes == nil && len(r.RunHours) == 0 }

// Default is the policy a computer gets when it is linked: Khoj's own apps,
// every day from 06:00 to 21:00, no daily limit, no installs, SafeSearch on.
func Default() Policy {
	p := Policy{
		Version:        Version,
		InstallAllowed: false,
		RunHours:       []Range{{Days: slices.Clone(Days), Start: "06:00", End: "21:00"}},
		AllowedApps:    slices.Clone(KnownApps),
		BlockedSites:   []string{},
		SafeSearch:     true,
		AllowedSites:   []string{},
		ExamSites:      []string{},
		FamilyFilter:   true,
	}
	v := AppsVersion
	p.AllowedAppsVersion = &v
	return p
}

// Error is a validation error. Field names the part of the policy that is
// wrong, in JSON path form ("run_hours[1].end").
type Error struct {
	Field  string
	Reason string
}

func (e *Error) Error() string { return e.Field + ": " + e.Reason }

func errf(field, format string, args ...any) error {
	return &Error{Field: field, Reason: fmt.Sprintf(format, args...)}
}

// wire has a pointer for every field, so a missing field can be told from
// a false or empty one. The fields of the contract's example must be sent,
// so that a client that forgets one never turns a protection off by
// accident; the optional ones take the contract's defaults.
type wire struct {
	Version            *int                `json:"version"`
	InstallAllowed     *bool               `json:"install_allowed"`
	RunHours           *[]Range            `json:"run_hours"`
	DailyLimitMinutes  json.RawMessage     `json:"daily_limit_minutes"`
	AllowedApps        *[]string           `json:"allowed_apps"`
	BlockedSites       *[]string           `json:"blocked_sites"`
	AllowedSitesOnly   *bool               `json:"allowed_sites_only"`
	SafeSearch         *bool               `json:"safe_search"`
	ExamMode           *bool               `json:"exam_mode"`
	AllowedSites       *[]string           `json:"allowed_sites"`
	ExamSites          *[]string           `json:"exam_sites"`
	FamilyFilter       *bool               `json:"family_filter"`
	AppRules           *map[string]AppRule `json:"app_rules"`
	Hub                *string             `json:"hub"`
	AllowedAppsVersion *int                `json:"allowed_apps_version"`
	BlockedApps        *[]string           `json:"blocked_apps"`
	UpdateChannel      *string             `json:"update_channel"`
	UpdatesPaused      *bool               `json:"updates_paused"`
	UpdateNightOnly    *bool               `json:"update_night_only"`
	HealthReports      *bool               `json:"health_reports"`
}

// Parse decodes and validates a policy. Unknown fields, missing required
// fields and trailing data are errors. The result is normalized (see Normalize).
func Parse(b []byte) (Policy, error) {
	if len(b) > MaxPolicyBytes {
		return Policy{}, errf("", "policy is larger than %d bytes", MaxPolicyBytes)
	}
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	var w wire
	if err := dec.Decode(&w); err != nil {
		return Policy{}, errf("", "not a policy object: %v", err)
	}
	if dec.More() {
		return Policy{}, errf("", "trailing data after the policy")
	}
	missing := func(name string) error { return errf(name, "is missing") }
	switch {
	case w.Version == nil:
		return Policy{}, missing("version")
	case w.InstallAllowed == nil:
		return Policy{}, missing("install_allowed")
	case w.RunHours == nil:
		return Policy{}, missing("run_hours")
	case len(w.DailyLimitMinutes) == 0:
		return Policy{}, missing("daily_limit_minutes")
	case w.AllowedApps == nil:
		return Policy{}, missing("allowed_apps")
	case w.BlockedSites == nil:
		return Policy{}, missing("blocked_sites")
	case w.AllowedSitesOnly == nil:
		return Policy{}, missing("allowed_sites_only")
	case w.SafeSearch == nil:
		return Policy{}, missing("safe_search")
	case w.ExamMode == nil:
		return Policy{}, missing("exam_mode")
	}
	p := Policy{
		Version:          *w.Version,
		InstallAllowed:   *w.InstallAllowed,
		RunHours:         *w.RunHours,
		AllowedApps:      *w.AllowedApps,
		BlockedSites:     *w.BlockedSites,
		AllowedSitesOnly: *w.AllowedSitesOnly,
		SafeSearch:       *w.SafeSearch,
		ExamMode:         *w.ExamMode,
		AllowedSites:     []string{},
		ExamSites:        []string{},
		FamilyFilter:     true,
	}
	if w.AllowedSites != nil {
		p.AllowedSites = *w.AllowedSites
	}
	if w.ExamSites != nil {
		p.ExamSites = *w.ExamSites
	}
	if w.FamilyFilter != nil {
		p.FamilyFilter = *w.FamilyFilter
	}
	if w.AppRules != nil && len(*w.AppRules) > 0 {
		p.AppRules = *w.AppRules
	}
	if w.Hub != nil {
		p.Hub = *w.Hub
	}
	p.AllowedAppsVersion = w.AllowedAppsVersion
	if w.BlockedApps != nil && len(*w.BlockedApps) > 0 {
		p.BlockedApps = *w.BlockedApps
	}
	if w.UpdateChannel != nil {
		p.UpdateChannel = *w.UpdateChannel
	}
	p.UpdatesPaused = w.UpdatesPaused != nil && *w.UpdatesPaused
	p.UpdateNightOnly = w.UpdateNightOnly != nil && *w.UpdateNightOnly
	p.HealthReports = w.HealthReports != nil && *w.HealthReports
	if raw := bytes.TrimSpace(w.DailyLimitMinutes); !bytes.Equal(raw, []byte("null")) {
		n, err := strconv.Atoi(string(raw))
		if err != nil {
			return Policy{}, errf("daily_limit_minutes", "must be null or a whole number of minutes")
		}
		p.DailyLimitMinutes = &n
	}
	if err := p.Validate(); err != nil {
		return Policy{}, err
	}
	return p.Normalize(), nil
}

// ParseClock reads "HH:MM" as minutes after midnight. "24:00" is allowed
// only if allow24 is set.
func ParseClock(s string, allow24 bool) (int, bool) {
	if len(s) != 5 || s[2] != ':' {
		return 0, false
	}
	for _, i := range []int{0, 1, 3, 4} {
		if s[i] < '0' || s[i] > '9' {
			return 0, false
		}
	}
	h := int(s[0]-'0')*10 + int(s[1]-'0')
	m := int(s[3]-'0')*10 + int(s[4]-'0')
	if m > 59 {
		return 0, false
	}
	if h == 24 && m == 0 && allow24 {
		return minutesInDay, true
	}
	if h > 23 {
		return 0, false
	}
	return h*60 + m, true
}

// FormatClock writes minutes after midnight as "HH:MM".
func FormatClock(m int) string { return fmt.Sprintf("%02d:%02d", m/60, m%60) }

var appID = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*$`)

// ValidAppID reports whether s is an app id: a Khoj app name such as
// "khoj-books" or a Flatpak id such as "org.gnome.Calculator".
func ValidAppID(s string) bool { return len(s) <= MaxAppIDLen && appID.MatchString(s) }

// Validate checks every rule of the policy.
func (p Policy) Validate() error {
	if p.Version != Version {
		return errf("version", "must be %d", Version)
	}
	if err := validRunHours("run_hours", p.RunHours); err != nil {
		return err
	}
	if m := p.DailyLimitMinutes; m != nil && (*m < MinDailyLimit || *m > MaxDailyLimit) {
		return errf("daily_limit_minutes", "must be null or %d to %d", MinDailyLimit, MaxDailyLimit)
	}
	if len(p.AllowedApps) > MaxApps {
		return errf("allowed_apps", "has more than %d apps", MaxApps)
	}
	apps := map[string]bool{}
	for i, a := range p.AllowedApps {
		if !ValidAppID(a) {
			return errf(fmt.Sprintf("allowed_apps[%d]", i), "is not an app id")
		}
		if apps[a] {
			return errf(fmt.Sprintf("allowed_apps[%d]", i), "%q is listed twice", a)
		}
		apps[a] = true
	}
	if !apps[BrowserApp] {
		// The kiosk session is the browser: without it the computer shows
		// nothing at all.
		return errf("allowed_apps", "must include %q", BrowserApp)
	}
	switch p.Hub {
	case "", HubOff, HubTeacher, HubOn:
	default:
		return errf("hub", "must be off, teacher or on")
	}
	if c := p.UpdateChannel; c != "" && !slices.Contains(UpdateChannels, c) {
		return errf("update_channel", "must be stable, beta or canary")
	}
	if v := p.AllowedAppsVersion; v != nil && (*v < 0 || *v > MaxAppsVersion) {
		return errf("allowed_apps_version", "must be 0 to %d", MaxAppsVersion)
	}
	if len(p.BlockedApps) > MaxBlockedApps {
		return errf("blocked_apps", "has more than %d apps", MaxBlockedApps)
	}
	blocked := map[string]bool{}
	for i, a := range p.BlockedApps {
		f := fmt.Sprintf("blocked_apps[%d]", i)
		switch {
		case !ValidAppID(a):
			return errf(f, "is not an app id")
		case a == BrowserApp:
			return errf(f, "%q cannot be blocked: it is the session itself", BrowserApp)
		case a == FeedbackApp:
			return errf(f, "%q cannot be blocked: it is always allowed", FeedbackApp)
		case blocked[a]:
			return errf(f, "%q is listed twice", a)
		}
		blocked[a] = true
	}
	if len(p.AppRules) > MaxAppRules {
		return errf("app_rules", "has more than %d rules", MaxAppRules)
	}
	for _, id := range slices.Sorted(maps.Keys(p.AppRules)) {
		r := p.AppRules[id]
		f := "app_rules." + id
		switch {
		case !ValidAppID(id):
			return errf(f, "is not an app id")
		case id == BrowserApp:
			return errf(f, "%q cannot have a rule: it is the session itself", BrowserApp)
		}
		if m := r.DailyLimitMinutes; m != nil && (*m < MinDailyLimit || *m > MaxDailyLimit) {
			return errf(f+".daily_limit_minutes", "must be null or %d to %d", MinDailyLimit, MaxDailyLimit)
		}
		if err := validRunHours(f+".run_hours", r.RunHours); err != nil {
			return err
		}
	}
	for _, l := range []struct {
		name  string
		sites []string
	}{{"blocked_sites", p.BlockedSites}, {"allowed_sites", p.AllowedSites}, {"exam_sites", p.ExamSites}} {
		if err := validSites(l.name, l.sites); err != nil {
			return err
		}
	}
	return nil
}

// validRunHours checks a list of weekly ranges named name: days, times,
// at most four ranges starting on a day, and no overlaps (a range past
// midnight counts on the next day).
func validRunHours(name string, ranges []Range) error {
	if len(ranges) > MaxRanges {
		return errf(name, "has more than %d ranges", MaxRanges)
	}
	// Each range is split into the part on its own day and, if it runs
	// past midnight, the part on the next day; no two parts may overlap.
	type span struct{ start, end, idx int }
	perDay := map[string][]span{}
	starts := map[string]int{}
	add := func(f, d string, sp span) error {
		for _, o := range perDay[d] {
			if sp.start < o.end && o.start < sp.end {
				return errf(f, "overlaps %s[%d] on %s", name, o.idx, d)
			}
		}
		perDay[d] = append(perDay[d], sp)
		return nil
	}
	for i, r := range ranges {
		f := fmt.Sprintf("%s[%d]", name, i)
		if len(r.Days) == 0 {
			return errf(f+".days", "must name at least one day")
		}
		seen := map[string]bool{}
		for _, d := range r.Days {
			if !slices.Contains(Days, d) {
				return errf(f+".days", "%q is not one of mon, tue, wed, thu, fri, sat, sun", d)
			}
			if seen[d] {
				return errf(f+".days", "%q is listed twice", d)
			}
			seen[d] = true
		}
		start, ok := ParseClock(r.Start, false)
		if !ok {
			return errf(f+".start", "must be a time from 00:00 to 23:59")
		}
		end, ok := ParseClock(r.End, true)
		if !ok {
			return errf(f+".end", "must be a time from 00:00 to 24:00")
		}
		if end == start {
			// Not a whole day (that is 00:00 to 24:00) and not nothing:
			// refused, as on the computer.
			return errf(f+".end", "must differ from start")
		}
		for _, d := range r.Days {
			if starts[d]++; starts[d] > maxRangesPerDays {
				return errf(f, "more than %d ranges start on %s", maxRangesPerDays, d)
			}
			if end > start {
				if err := add(f, d, span{start, end, i}); err != nil {
					return err
				}
				continue
			}
			if err := add(f, d, span{start, minutesInDay, i}); err != nil {
				return err
			}
			if end > 0 {
				if err := add(f, NextDay(d), span{0, end, i}); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

func validSites(name string, list []string) error {
	if len(list) > MaxSites {
		return errf(name, "has more than %d sites", MaxSites)
	}
	seen := map[string]bool{}
	for i, s := range list {
		if !hostname.ValidPattern(s) {
			return errf(fmt.Sprintf("%s[%d]", name, i), "must be a host name such as example.com or *.example.com")
		}
		if seen[s] {
			return errf(fmt.Sprintf("%s[%d]", name, i), "%q is listed twice", s)
		}
		seen[s] = true
	}
	return nil
}

// NextDay returns the day after d ("sun" after "sat", "mon" after "sun").
func NextDay(d string) string {
	i := slices.Index(Days, d)
	return Days[(i+1)%len(Days)]
}

// Normalize returns p with days in week order, so equal rules give equal
// JSON (and so an equal ETag).
func (p Policy) Normalize() Policy {
	out := p
	out.RunHours = normalizeRanges(p.RunHours)
	out.AllowedApps = slices.Clone(p.AllowedApps)
	out.BlockedSites = cloneList(p.BlockedSites)
	out.AllowedSites = cloneList(p.AllowedSites)
	out.ExamSites = cloneList(p.ExamSites)
	out.BlockedApps = nil
	if len(p.BlockedApps) > 0 {
		out.BlockedApps = slices.Clone(p.BlockedApps)
	}
	if p.AllowedAppsVersion != nil {
		v := *p.AllowedAppsVersion
		out.AllowedAppsVersion = &v
	}
	if p.DailyLimitMinutes != nil {
		v := *p.DailyLimitMinutes
		out.DailyLimitMinutes = &v
	}
	out.AppRules = nil
	for id, r := range p.AppRules {
		if r.Empty() {
			continue // a rule that sets nothing is left out
		}
		if out.AppRules == nil {
			out.AppRules = map[string]AppRule{}
		}
		n := AppRule{RunHours: normalizeRanges(r.RunHours)}
		if r.DailyLimitMinutes != nil {
			v := *r.DailyLimitMinutes
			n.DailyLimitMinutes = &v
		}
		out.AppRules[id] = n
	}
	return out
}

// normalizeRanges returns ranges with days in week order, never nil.
func normalizeRanges(rs []Range) []Range {
	out := make([]Range, len(rs))
	for i, r := range rs {
		days := make([]string, 0, len(r.Days))
		for _, d := range Days {
			if slices.Contains(r.Days, d) {
				days = append(days, d)
			}
		}
		out[i] = Range{Days: days, Start: r.Start, End: r.End}
	}
	return out
}

func cloneList(l []string) []string {
	if l == nil {
		return []string{}
	}
	return slices.Clone(l)
}

// JSON returns the canonical JSON form of p.
func (p Policy) JSON() []byte {
	b, err := json.Marshal(p)
	if err != nil {
		panic(err) // a Policy always marshals
	}
	return b
}

// ETag returns the strong entity tag for a stored policy revision.
func ETag(revision int64, body []byte) string {
	sum := sha256.Sum256(body)
	return fmt.Sprintf(`"%d-%s"`, revision, hex.EncodeToString(sum[:8]))
}

// MatchETag reports whether an If-None-Match or If-Match header value
// names etag. "*" matches any; weak tags compare by their opaque part.
func MatchETag(header, etag string) bool {
	for _, t := range strings.Split(header, ",") {
		t = strings.TrimPrefix(strings.TrimSpace(t), "W/")
		if t == "*" || t == etag {
			return true
		}
	}
	return false
}

// Ranges returns, for each day, the allowed time on that day as minutes
// after midnight, sorted by start. A range past midnight gives a part on
// its own day and one on the next day. An empty run_hours allows any time.
func (p Policy) Ranges() map[string][][2]int {
	out := map[string][][2]int{}
	if len(p.RunHours) == 0 {
		for _, d := range Days {
			out[d] = [][2]int{{0, minutesInDay}}
		}
		return out
	}
	for _, r := range p.RunHours {
		s, _ := ParseClock(r.Start, false)
		e, _ := ParseClock(r.End, true)
		for _, d := range r.Days {
			if e > s {
				out[d] = append(out[d], [2]int{s, e})
				continue
			}
			out[d] = append(out[d], [2]int{s, minutesInDay})
			if e > 0 {
				out[NextDay(d)] = append(out[NextDay(d)], [2]int{0, e})
			}
		}
	}
	for d := range out {
		slices.SortFunc(out[d], func(a, b [2]int) int { return a[0] - b[0] })
	}
	return out
}

// Starts returns, for each day, the ranges that start on it as written
// (End may be at or before Start), in the order given.
func (p Policy) Starts() map[string][][2]int {
	out := map[string][][2]int{}
	for _, r := range p.RunHours {
		s, _ := ParseClock(r.Start, false)
		e, _ := ParseClock(r.End, true)
		for _, d := range r.Days {
			out[d] = append(out[d], [2]int{s, e})
		}
	}
	return out
}

// FromDays builds run_hours from one range per day (days missing from the
// map are not allowed), merging days that share the same times. A range's
// end may be at or before its start (past midnight). The result must not
// be empty, or it would allow any time: callers check that day has a day.
func FromDays(day map[string][2]int) []Range {
	var out []Range
	index := map[[2]int]int{}
	for _, d := range Days {
		r, ok := day[d]
		if !ok {
			continue
		}
		if i, ok := index[r]; ok {
			out[i].Days = append(out[i].Days, d)
			continue
		}
		index[r] = len(out)
		out = append(out, Range{Days: []string{d}, Start: FormatClock(r[0]), End: FormatClock(r[1])})
	}
	if out == nil {
		out = []Range{}
	}
	return out
}

// ErrSite is returned by SiteFromInput for text that is not a site.
var ErrSite = errors.New("not a website address")

// SiteFromInput turns what a guardian types ("youtube.com",
// "https://www.youtube.com/watch?v=x", "*.example.org") into a site pattern
// that covers the whole site: "*.youtube.com". A leading "www." is dropped,
// since blocking a site should block all of it.
func SiteFromInput(s string) (string, error) {
	s = strings.ToLower(strings.TrimSpace(s))
	if s == "" {
		return "", ErrSite
	}
	if i := strings.Index(s, "://"); i >= 0 {
		s = s[i+3:]
	}
	if i := strings.IndexAny(s, "/?#"); i >= 0 {
		s = s[:i]
	}
	if i := strings.LastIndexByte(s, '@'); i >= 0 {
		s = s[i+1:]
	}
	if i := strings.IndexByte(s, ':'); i >= 0 {
		s = s[:i]
	}
	s = strings.TrimSuffix(s, ".")
	s = strings.TrimPrefix(s, "*.")
	s = strings.TrimPrefix(s, "www.")
	if !hostname.Valid(s) {
		return "", ErrSite
	}
	return "*." + s, nil
}
