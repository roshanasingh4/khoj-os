// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package policy is the device policy of docs/contracts.md: its JSON form,
// validation, and the schedule that decides when the computer may be used.
package policy

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// Limits on a policy.
const (
	Version         = 1
	MaxRunHours     = 50
	MaxApps         = 100
	MaxSites        = 1000
	MaxLimitMinutes = 1440
	MaxBytes        = 64 << 10
)

// RunHours is one stretch of allowed time on some days of the week. Start
// and End are "HH:MM" in the device's time zone. End may be "24:00". An End
// at or before Start means the stretch goes on past midnight into the next
// day.
type RunHours struct {
	Days  []string `json:"days"`
	Start string   `json:"start"`
	End   string   `json:"end"`
}

// Policy is the device policy.
type Policy struct {
	Version           int        `json:"version"`
	InstallAllowed    bool       `json:"install_allowed"`
	RunHours          []RunHours `json:"run_hours"`
	DailyLimitMinutes *int       `json:"daily_limit_minutes"`
	AllowedApps       []string   `json:"allowed_apps"`
	BlockedSites      []string   `json:"blocked_sites"`
	AllowedSitesOnly  bool       `json:"allowed_sites_only"`
	AllowedSites      []string   `json:"allowed_sites"`
	SafeSearch        bool       `json:"safe_search"`
	FamilyFilter      bool       `json:"family_filter"`
	ExamMode          bool       `json:"exam_mode"`
	ExamSites         []string   `json:"exam_sites"`
	// Hub is classroom hub mode: HubOff, HubTeacher (the default) or HubOn.
	// Other values are read as HubTeacher. Exam mode keeps the hub off.
	Hub string `json:"hub"`
	// AppRules are per-app daily limits and hours (apprules.go), keyed by
	// app id. Optional; nil when there are none.
	AppRules map[string]AppRule `json:"app_rules,omitempty"`
	// AllowedAppsVersion is the version of the known-apps list the
	// allowed_apps were chosen from (AppsVersion); missing means 1. Apps
	// that came later are allowed unless BlockedApps names them.
	AllowedAppsVersion int `json:"allowed_apps_version,omitempty"`
	// BlockedApps are apps the guardian turned off on purpose, including
	// apps newer than AllowedAppsVersion.
	BlockedApps []string `json:"blocked_apps,omitempty"`
	// Updates (docs/contracts.md, "Policy fields for updates"): the channel
	// (UpdateStable by default; "dev" is read as UpdateCanary), a pause and
	// night-only downloads, read by khoj-update from /v1/state.
	UpdateChannel   string `json:"update_channel"`
	UpdatesPaused   bool   `json:"updates_paused"`
	UpdateNightOnly bool   `json:"update_night_only"`
	// HealthReports turns on the beta programme's daily health counts
	// (docs/contracts.md, "Beta programme"). Off by default.
	HealthReports bool `json:"health_reports"`
	// LabMode and LabMyWork are lab/'s shared-computer mode and its kept
	// "My work" folder ("off", "usb", "hub"), for /var/lib/khoj-lab/lab.conf
	// (docs/contracts.md, "Lab mode, notices and recovery"). Unset: leave
	// lab.conf as it is.
	LabMode   *bool  `json:"lab_mode,omitempty"`
	LabMyWork string `json:"lab_my_work,omitempty"`
	// Profiles and Rota are the family profiles and their turns
	// (docs/contracts.md, "Family profiles"). khoj-profiles checks and
	// applies them; policyd keeps them as they come (a JSON array and
	// object) and passes them on in /v1/state.
	Profiles json.RawMessage `json:"profiles,omitempty"`
	Rota     json.RawMessage `json:"rota,omitempty"`
	// Exam is the exam agent's exam while it runs (POST /v1/exam), nil
	// otherwise. ExamMode is on with it. Never stored or sent.
	Exam *ExamSession `json:"-"`
}

// Classroom hub settings (docs/contracts.md, "Classroom hub mode").
const (
	HubOff     = "off"
	HubTeacher = "teacher"
	HubOn      = "on"
)

// DefaultApps are the apps allowed by the default policy.
var DefaultApps = []string{"khoj-browser", "khoj-books", "khoj-tutor", "khoj-coding", "khoj-wiki", "khoj-lifeskills", "khoj-skills", "khoj-practice", "khoj-welcome-tour", "khoj-reading"}

// Default is the policy of a new device: any time, no daily limit, no new
// apps, SafeSearch and the family DNS filter on.
func Default() Policy {
	return Policy{
		Version:      Version,
		RunHours:     []RunHours{},
		AllowedApps:  slices.Clone(DefaultApps),
		BlockedSites: []string{},
		AllowedSites: []string{},
		SafeSearch:   true,
		FamilyFilter: true,
		ExamSites:    []string{},
		Hub:          HubTeacher,

		UpdateChannel: UpdateStable,
	}
}

// Parse reads a policy from JSON. Fields that are missing keep the value of
// Default, unknown fields are ignored, and the result is validated and
// normalised.
func Parse(data []byte) (Policy, error) {
	if len(data) > MaxBytes {
		return Policy{}, errors.New("policy too large")
	}
	data = bytes.TrimSpace(data)
	if len(data) == 0 || data[0] != '{' {
		return Policy{}, errors.New("policy must be a JSON object")
	}
	p := Default()
	if err := json.Unmarshal(data, &p); err != nil {
		return Policy{}, fmt.Errorf("policy: %w", err)
	}
	if err := p.Normalize(); err != nil {
		return Policy{}, err
	}
	return p, nil
}

// rawJSON checks a field kept as it comes: null or missing is nil, and
// anything else must be valid JSON starting with first. It is compacted.
func rawJSON(field string, in json.RawMessage, first byte) (json.RawMessage, error) {
	in = bytes.TrimSpace(in)
	if len(in) == 0 || string(in) == "null" {
		return nil, nil
	}
	if in[0] != first || !json.Valid(in) {
		return nil, fmt.Errorf("policy: bad %s", field)
	}
	var b bytes.Buffer
	if err := json.Compact(&b, in); err != nil {
		return nil, fmt.Errorf("policy: bad %s", field)
	}
	return b.Bytes(), nil
}

// Days of the week in policy form, indexed by time.Weekday.
var dayNames = [7]string{"sun", "mon", "tue", "wed", "thu", "fri", "sat"}

// MaxAppIDLen is the longest app id, as on the dashboard.
const MaxAppIDLen = 128

// appID is the dashboard's rule: khoj-* names and Flatpak ids, which are
// case-sensitive (org.gnome.Calculator).
var appID = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,127}$`)

// ValidApp reports whether id is a well-formed app id: a Khoj app name
// such as "khoj-books" or a Flatpak id such as "org.gnome.Calculator".
func ValidApp(id string) bool { return appID.MatchString(id) }

// Normalize checks p and puts it in canonical form: lower-case sites, no
// duplicates, empty lists instead of null.
func (p *Policy) Normalize() error {
	if p.Version != Version {
		return fmt.Errorf("policy: version must be %d", Version)
	}
	var err error
	if p.Profiles, err = rawJSON("profiles", p.Profiles, '['); err != nil {
		return err
	}
	if p.Rota, err = rawJSON("rota", p.Rota, '{'); err != nil {
		return err
	}
	if len(p.RunHours) > MaxRunHours {
		return fmt.Errorf("policy: at most %d run_hours", MaxRunHours)
	}
	if p.RunHours == nil {
		p.RunHours = []RunHours{}
	}
	for i := range p.RunHours {
		r := &p.RunHours[i]
		if len(r.Days) == 0 {
			return fmt.Errorf("policy: run_hours[%d]: days is empty", i)
		}
		var days []string
		for _, d := range r.Days {
			d = strings.ToLower(strings.TrimSpace(d))
			if !slices.Contains(dayNames[:], d) {
				return fmt.Errorf("policy: run_hours[%d]: unknown day %q", i, d)
			}
			if !slices.Contains(days, d) {
				days = append(days, d)
			}
		}
		r.Days = days
		s, err := ParseClock(r.Start)
		if err != nil || s == 24*60 {
			return fmt.Errorf("policy: run_hours[%d]: bad start %q", i, r.Start)
		}
		e, err := ParseClock(r.End)
		if err != nil {
			return fmt.Errorf("policy: run_hours[%d]: bad end %q", i, r.End)
		}
		if s == e {
			return fmt.Errorf("policy: run_hours[%d]: start and end are the same", i)
		}
	}
	if l := p.DailyLimitMinutes; l != nil && (*l < 1 || *l > MaxLimitMinutes) {
		return fmt.Errorf("policy: daily_limit_minutes must be 1 to %d or null", MaxLimitMinutes)
	}
	if len(p.AllowedApps) > MaxApps {
		return fmt.Errorf("policy: at most %d allowed_apps", MaxApps)
	}
	apps := []string{}
	for _, a := range p.AllowedApps {
		if !ValidApp(a) {
			return fmt.Errorf("policy: bad app id %q", a)
		}
		if !slices.Contains(apps, a) {
			apps = append(apps, a)
		}
	}
	p.AllowedApps = apps
	if p.AllowedAppsVersion < 0 || p.AllowedAppsVersion > 1000 {
		return errors.New("policy: bad allowed_apps_version")
	}
	if len(p.BlockedApps) > MaxApps {
		return fmt.Errorf("policy: at most %d blocked_apps", MaxApps)
	}
	var blocked []string
	for _, a := range p.BlockedApps {
		if !ValidApp(a) || a == "khoj-browser" || a == FeedbackApp {
			return fmt.Errorf("policy: bad blocked app id %q", a)
		}
		if !slices.Contains(blocked, a) {
			blocked = append(blocked, a)
		}
	}
	p.BlockedApps = blocked
	ch, ok := NormalizeChannel(p.UpdateChannel)
	if !ok {
		return errors.New("policy: bad update_channel")
	}
	p.UpdateChannel = ch
	if p.BlockedSites, err = normalizeSites("blocked_sites", p.BlockedSites); err != nil {
		return err
	}
	if p.AllowedSites, err = normalizeSites("allowed_sites", p.AllowedSites); err != nil {
		return err
	}
	if p.ExamSites, err = normalizeSites("exam_sites", p.ExamSites); err != nil {
		return err
	}
	if err := p.normalizeAppRules(); err != nil {
		return err
	}
	switch h := strings.ToLower(strings.TrimSpace(p.Hub)); h {
	case HubOff, HubOn:
		p.Hub = h
	default:
		p.Hub = HubTeacher
	}
	switch w := strings.ToLower(strings.TrimSpace(p.LabMyWork)); w {
	case "off", "usb", "hub":
		p.LabMyWork = w
	default:
		p.LabMyWork = ""
	}
	return nil
}

func normalizeSites(field string, in []string) ([]string, error) {
	if len(in) > MaxSites {
		return nil, fmt.Errorf("policy: at most %d %s", MaxSites, field)
	}
	out := []string{}
	for _, s := range in {
		n, ok := NormalizeSite(s)
		if !ok {
			return nil, fmt.Errorf("policy: %s: bad site %q", field, s)
		}
		if !slices.Contains(out, n) {
			out = append(out, n)
		}
	}
	return out, nil
}

// NormalizeSite checks a site pattern and returns it in lower case. A
// pattern is a host name ("example.com", that host only) or "*." and a host
// name ("*.example.com", the host and every subdomain), as in the browser's
// exam files. Host names need at least two labels and are ASCII (punycode
// for other scripts).
func NormalizeSite(s string) (string, bool) {
	s = strings.ToLower(strings.TrimSpace(s))
	host := strings.TrimPrefix(s, "*.")
	host = strings.TrimSuffix(host, ".")
	if len(host) < 3 || len(host) > 253 {
		return "", false
	}
	labels := strings.Split(host, ".")
	if len(labels) < 2 {
		return "", false
	}
	allDigits := true
	for _, l := range labels {
		if len(l) == 0 || len(l) > 63 || l[0] == '-' || l[len(l)-1] == '-' {
			return "", false
		}
		for i := 0; i < len(l); i++ {
			c := l[i]
			switch {
			case c >= 'a' && c <= 'z', c == '-':
				allDigits = false
			case c >= '0' && c <= '9':
			default:
				return "", false
			}
		}
	}
	if allDigits {
		return "", false // an IPv4 address
	}
	if strings.HasPrefix(s, "*.") {
		return "*." + host, true
	}
	return host, true
}

// ParseClock reads "HH:MM" (00:00 to 24:00) as minutes after midnight.
func ParseClock(s string) (int, error) {
	if len(s) != 5 || s[2] != ':' {
		return 0, errors.New("want HH:MM")
	}
	h, err1 := strconv.Atoi(s[:2])
	m, err2 := strconv.Atoi(s[3:])
	if err1 != nil || err2 != nil || h < 0 || m < 0 || m > 59 || h > 24 || (h == 24 && m != 0) {
		return 0, errors.New("want HH:MM")
	}
	return h*60 + m, nil
}

// AppAllowed reports whether app may start under p. Exam mode turns the
// tutor off (PLAN.md, M5); other apps follow the list.
func (p *Policy) AppAllowed(app string) (bool, string) {
	if e := p.Exam; e != nil {
		// The exam's apps only (the browser, for its page).
		if app != BrowserApp && !slices.Contains(e.Apps, app) {
			return false, "exam_mode"
		}
	}
	if app == FeedbackApp {
		if p.ExamMode {
			return false, "exam_mode"
		}
		return true, ""
	}
	if !slices.Contains(p.AllowedApps, app) && !p.newAppAllowed(app) && !p.storeAppAllowed(app) {
		if p.ExamMode && StoreApp(app) {
			return false, "exam_mode"
		}
		return false, "not_listed"
	}
	if p.ExamMode && app == "khoj-tutor" {
		return false, "exam_mode"
	}
	return true, ""
}

// EffectiveHub is the hub setting in force now: exam mode keeps the
// classroom hub off whatever Hub says.
func (p *Policy) EffectiveHub() string {
	if p.ExamMode {
		return HubOff
	}
	switch p.Hub {
	case HubOff, HubOn:
		return p.Hub
	}
	return HubTeacher
}
