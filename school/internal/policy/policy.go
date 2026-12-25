// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package policy is the school's side of the device policy: rules set for
// the whole school, a lab, a class or one device, each either always or in
// some timetable periods, and the cascade that turns them into the one
// Policy (docs/contracts.md) a computer receives.
//
// The cascade, lowest first: school, lab, class, device. A class's rules
// apply to a lab computer only while the timetable puts that class in the
// computer's lab, and to a take-home computer always (its student's class).
// At each level a rule for the current period wins over the level's
// always-on rule. A later level replaces a field set by an earlier one;
// fields no level sets keep the Khoj OS defaults.
package policy

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"
)

// Policy is the device policy (docs/contracts.md "Policy"), with the
// optional fields the school sets.
type Policy struct {
	Version           int                `json:"version"`
	InstallAllowed    bool               `json:"install_allowed"`
	RunHours          []RunHours         `json:"run_hours"`
	DailyLimitMinutes *int               `json:"daily_limit_minutes"`
	AllowedApps       []string           `json:"allowed_apps"`
	BlockedSites      []string           `json:"blocked_sites"`
	AllowedSitesOnly  bool               `json:"allowed_sites_only"`
	AllowedSites      []string           `json:"allowed_sites"`
	SafeSearch        bool               `json:"safe_search"`
	FamilyFilter      bool               `json:"family_filter"`
	ExamMode          bool               `json:"exam_mode"`
	ExamSites         []string           `json:"exam_sites"`
	Hub               string             `json:"hub"`
	LabMode           bool               `json:"lab_mode"`
	LabMyWork         string             `json:"lab_my_work,omitempty"`
	AppRules          map[string]AppRule `json:"app_rules,omitempty"`
	UpdateChannel     string             `json:"update_channel"`
	UpdatesPaused     bool               `json:"updates_paused"`
	UpdateNightOnly   bool               `json:"update_night_only"`
	HealthReports     bool               `json:"health_reports"` // beta programme: daily health counts, off by default
}

// RunHours is one allowed range.
type RunHours struct {
	Days  []string `json:"days"`
	Start string   `json:"start"`
	End   string   `json:"end"`
}

// AppRule is a per-app rule (docs/contracts.md "app_rules"): a daily
// limit and hours for one app.
type AppRule struct {
	DailyLimitMinutes *int       `json:"daily_limit_minutes,omitempty"`
	RunHours          []RunHours `json:"run_hours,omitempty"`
}

// Channels are the update channels.
var Channels = []string{"stable", "beta", "canary"}

// NormChannel reads the old name "dev" as "canary" (docs/contracts.md, "Beta programme").
func NormChannel(c string) string {
	if c == "dev" {
		return "canary"
	}
	return c
}

// Apps a school can allow.
var KnownApps = []string{"khoj-browser", "khoj-books", "khoj-tutor", "khoj-coding", "khoj-wiki", "khoj-typing", "libreoffice-writer", "libreoffice-calc"}

// DefaultApps are allowed when no rule says otherwise.
var DefaultApps = []string{"khoj-browser", "khoj-books", "khoj-tutor", "khoj-coding", "khoj-wiki"}

// Default is the Khoj OS default policy.
func Default() Policy {
	return Policy{
		Version:       1,
		RunHours:      []RunHours{},
		AllowedApps:   slices.Clone(DefaultApps),
		BlockedSites:  []string{},
		AllowedSites:  []string{},
		SafeSearch:    true,
		FamilyFilter:  true,
		ExamSites:     []string{},
		Hub:           "teacher",
		UpdateChannel: "stable",
	}
}

// Layer is one rule: the fields it sets. A nil field is not set.
type Layer struct {
	InstallAllowed    *bool               `json:"install_allowed,omitempty"`
	RunHours          *[]RunHours         `json:"run_hours,omitempty"`
	DailyLimitMinutes *int                `json:"daily_limit_minutes,omitempty"` // 0 means "no limit"
	AllowedApps       *[]string           `json:"allowed_apps,omitempty"`
	BlockedSites      *[]string           `json:"blocked_sites,omitempty"`
	AllowedSitesOnly  *bool               `json:"allowed_sites_only,omitempty"`
	AllowedSites      *[]string           `json:"allowed_sites,omitempty"`
	SafeSearch        *bool               `json:"safe_search,omitempty"`
	ExamMode          *bool               `json:"exam_mode,omitempty"`
	ExamSites         *[]string           `json:"exam_sites,omitempty"`
	Hub               *string             `json:"hub,omitempty"`
	LabMode           *bool               `json:"lab_mode,omitempty"`
	LabMyWork         *string             `json:"lab_my_work,omitempty"`
	AppRules          *map[string]AppRule `json:"app_rules,omitempty"`
}

// Fields lists the layer's field names in a fixed order, for the UI.
var Fields = []string{"run_hours", "daily_limit_minutes", "allowed_apps", "app_rules", "allowed_sites_only", "allowed_sites", "blocked_sites", "safe_search", "exam_mode", "exam_sites", "lab_mode", "lab_my_work", "install_allowed", "hub"}

// Set reports which fields the layer sets.
func (l Layer) Set() []string {
	var out []string
	add := func(ok bool, n string) {
		if ok {
			out = append(out, n)
		}
	}
	add(l.RunHours != nil, "run_hours")
	add(l.DailyLimitMinutes != nil, "daily_limit_minutes")
	add(l.AllowedApps != nil, "allowed_apps")
	add(l.AppRules != nil, "app_rules")
	add(l.AllowedSitesOnly != nil, "allowed_sites_only")
	add(l.AllowedSites != nil, "allowed_sites")
	add(l.BlockedSites != nil, "blocked_sites")
	add(l.SafeSearch != nil, "safe_search")
	add(l.ExamMode != nil, "exam_mode")
	add(l.ExamSites != nil, "exam_sites")
	add(l.LabMode != nil, "lab_mode")
	add(l.LabMyWork != nil, "lab_my_work")
	add(l.InstallAllowed != nil, "install_allowed")
	add(l.Hub != nil, "hub")
	return out
}

// Empty reports whether the layer sets nothing.
func (l Layer) Empty() bool { return len(l.Set()) == 0 }

var (
	siteRe = regexp.MustCompile(`^(\*\.)?([a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?\.)+[a-z0-9-]{2,63}$`)
	appRe  = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]{1,127}$`)
	hhmmRe = regexp.MustCompile(`^([01][0-9]|2[0-3]):[0-5][0-9]$`)
)

// Days are the day names, Monday first.
var Days = []string{"mon", "tue", "wed", "thu", "fri", "sat", "sun"}

// FieldError names the field a rule got wrong.
type FieldError struct{ Field, Reason string }

func (e *FieldError) Error() string { return e.Field + ": " + e.Reason }

func ferr(f, r string, a ...any) error { return &FieldError{Field: f, Reason: fmt.Sprintf(r, a...)} }

// ValidHHMM reports whether s is a 24-hour HH:MM time.
func ValidHHMM(s string) bool { return hhmmRe.MatchString(s) }

// Minutes is HH:MM (or 24:00) as minutes after midnight.
func Minutes(s string) int {
	if s == "24:00" {
		return 1440
	}
	var h, m int
	fmt.Sscanf(s, "%d:%d", &h, &m)
	return h*60 + m
}

func cleanSites(field string, in []string) ([]string, error) {
	out := []string{}
	for _, s := range in {
		s = strings.ToLower(strings.TrimSpace(s))
		if s == "" {
			continue
		}
		if !siteRe.MatchString(s) {
			return nil, ferr(field, "%q is not a site like example.org or *.example.org", s)
		}
		out = append(out, s)
	}
	slices.Sort(out)
	out = slices.Compact(out)
	if len(out) > 500 {
		return nil, ferr(field, "at most 500 sites")
	}
	return out, nil
}

// validRunHours checks ranges and sorts their days, in place.
func validRunHours(field string, rh []RunHours) error {
	if len(rh) > 28 {
		return ferr(field, "at most 28 ranges")
	}
	for i := range rh {
		r := &rh[i]
		if len(r.Days) == 0 {
			return ferr(field, "a range needs at least one day")
		}
		for _, d := range r.Days {
			if !slices.Contains(Days, d) {
				return ferr(field, "unknown day %q", d)
			}
		}
		slices.SortFunc(r.Days, func(a, b string) int { return slices.Index(Days, a) - slices.Index(Days, b) })
		r.Days = slices.Compact(r.Days)
		if !ValidHHMM(r.Start) || !(ValidHHMM(r.End) || r.End == "24:00") {
			return ferr(field, "times are HH:MM")
		}
	}
	return nil
}

// Validate checks a layer and normalises its lists.
func (l *Layer) Validate() error {
	if l.RunHours != nil {
		if err := validRunHours("run_hours", *l.RunHours); err != nil {
			return err
		}
	}
	if l.DailyLimitMinutes != nil && (*l.DailyLimitMinutes < 0 || *l.DailyLimitMinutes > 1440) {
		return ferr("daily_limit_minutes", "0 (no limit) to 1440")
	}
	if l.AllowedApps != nil {
		apps := slices.Clone(*l.AllowedApps)
		for _, a := range apps {
			if !appRe.MatchString(a) {
				return ferr("allowed_apps", "%q is not an app id", a)
			}
		}
		if !slices.Contains(apps, "khoj-browser") {
			apps = append(apps, "khoj-browser")
		}
		slices.Sort(apps)
		apps = slices.Compact(apps)
		if len(apps) > 100 {
			return ferr("allowed_apps", "at most 100 apps")
		}
		*l.AllowedApps = apps
	}
	if l.AppRules != nil {
		for a, r := range *l.AppRules {
			if !appRe.MatchString(a) {
				return ferr("app_rules", "%q is not an app id", a)
			}
			if a == "khoj-browser" {
				return ferr("app_rules", "khoj-browser cannot have a rule")
			}
			if r.DailyLimitMinutes != nil && (*r.DailyLimitMinutes < 1 || *r.DailyLimitMinutes > 1440) {
				return ferr("app_rules", "a daily limit is 1 to 1440 minutes")
			}
			if err := validRunHours("app_rules", r.RunHours); err != nil {
				return err
			}
		}
		if len(*l.AppRules) > 100 {
			return ferr("app_rules", "at most 100 rules")
		}
	}
	if l.LabMyWork != nil && !slices.Contains([]string{"off", "usb", "hub"}, *l.LabMyWork) {
		return ferr("lab_my_work", "off, usb or hub")
	}
	for _, f := range []struct {
		name string
		v    **[]string
	}{{"blocked_sites", &l.BlockedSites}, {"allowed_sites", &l.AllowedSites}, {"exam_sites", &l.ExamSites}} {
		if *f.v == nil {
			continue
		}
		s, err := cleanSites(f.name, **f.v)
		if err != nil {
			return err
		}
		*f.v = &s
	}
	if l.Hub != nil && !slices.Contains([]string{"off", "teacher", "on"}, *l.Hub) {
		return ferr("hub", "off, teacher or on")
	}
	return nil
}

// ParseLayer reads a layer, refusing unknown fields.
func ParseLayer(data []byte) (Layer, error) {
	var l Layer
	dec := json.NewDecoder(strings.NewReader(string(data)))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&l); err != nil {
		return l, errors.New("bad rule: " + err.Error())
	}
	return l, l.Validate()
}

// Period is one timetable period.
type Period struct {
	ID    int64
	Name  string
	Start string // HH:MM
	End   string // HH:MM, after Start
	Days  []string
}

// At reports whether the period is running at t (in the school's zone).
func (p Period) At(t time.Time) bool {
	day := Days[(int(t.Weekday())+6)%7]
	if !slices.Contains(p.Days, day) {
		return false
	}
	m := t.Hour()*60 + t.Minute()
	return m >= Minutes(p.Start) && m < Minutes(p.End)
}

// Rule is a layer with where and when it applies.
type Rule struct {
	Level    Level
	ScopeID  int64
	PeriodID int64 // 0: always
	Layer    Layer
	Label    string // what the UI shows as the source, e.g. "Lab 1"
}

// Level is where a rule sits in the cascade.
type Level int

// The levels, lowest first.
const (
	School Level = iota
	Lab
	Class
	Device
)

func (l Level) String() string {
	return [...]string{"school", "lab", "class", "device"}[l]
}

// ParseLevel reads a level name.
func ParseLevel(s string) (Level, bool) {
	for l := School; l <= Device; l++ {
		if l.String() == s {
			return l, true
		}
	}
	return 0, false
}

// Input is what the cascade needs for one computer at one moment.
type Input struct {
	Now     time.Time // in the school's zone
	Periods []Period
	// Rules for this computer's school, lab, class(es) and device. Rules
	// of the class level apply only for classes in ActiveClasses.
	Rules         []Rule
	ActiveClasses []int64 // classes whose rules apply now
}

// Source says which rule set a field.
type Source struct {
	Field string
	Rule  *Rule // nil: the Khoj OS default
}

// Result is the effective policy and where each field came from.
type Result struct {
	Policy     Policy
	Sources    map[string]*Rule
	ValidUntil time.Time // the next moment a period starts or ends; zero if never
	Period     *Period   // the period running now, if any
}

// Resolve runs the cascade.
func Resolve(in Input) Result {
	res := Result{Policy: Default(), Sources: map[string]*Rule{}}
	active := map[int64]bool{}
	for _, p := range in.Periods {
		if p.At(in.Now) {
			active[p.ID] = true
			if res.Period == nil {
				pp := p
				res.Period = &pp
			}
		}
	}
	classOn := map[int64]bool{}
	for _, c := range in.ActiveClasses {
		classOn[c] = true
	}
	// Order: by level, then always-on before period rules.
	rules := slices.Clone(in.Rules)
	slices.SortStableFunc(rules, func(a, b Rule) int {
		if a.Level != b.Level {
			return int(a.Level) - int(b.Level)
		}
		ap, bp := a.PeriodID != 0, b.PeriodID != 0
		switch {
		case ap == bp:
			return 0
		case ap:
			return 1
		}
		return -1
	})
	for i := range rules {
		r := &rules[i]
		if r.PeriodID != 0 && !active[r.PeriodID] {
			continue
		}
		if r.Level == Class && !classOn[r.ScopeID] {
			continue
		}
		apply(&res, r)
	}
	if res.Policy.ExamMode {
		res.Policy.Hub = "off"
	}
	// A rule only narrows (contracts): drop rules for apps not allowed.
	for a := range res.Policy.AppRules {
		if !slices.Contains(res.Policy.AllowedApps, a) {
			delete(res.Policy.AppRules, a)
		}
	}
	if len(res.Policy.AppRules) == 0 {
		res.Policy.AppRules = nil
	}
	res.ValidUntil = nextBoundary(in.Now, in.Periods)
	return res
}

func apply(res *Result, r *Rule) {
	p, l := &res.Policy, r.Layer
	set := func(name string) { res.Sources[name] = r }
	if l.InstallAllowed != nil {
		p.InstallAllowed = *l.InstallAllowed
		set("install_allowed")
	}
	if l.RunHours != nil {
		p.RunHours = slices.Clone(*l.RunHours)
		set("run_hours")
	}
	if l.DailyLimitMinutes != nil {
		if *l.DailyLimitMinutes == 0 {
			p.DailyLimitMinutes = nil
		} else {
			v := *l.DailyLimitMinutes
			p.DailyLimitMinutes = &v
		}
		set("daily_limit_minutes")
	}
	if l.AllowedApps != nil {
		p.AllowedApps = slices.Clone(*l.AllowedApps)
		set("allowed_apps")
	}
	if l.LabMyWork != nil {
		p.LabMyWork = *l.LabMyWork
		set("lab_my_work")
	}
	if l.AppRules != nil {
		p.AppRules = map[string]AppRule{}
		for k, v := range *l.AppRules {
			p.AppRules[k] = v
		}
		set("app_rules")
	}
	if l.AllowedSitesOnly != nil {
		p.AllowedSitesOnly = *l.AllowedSitesOnly
		set("allowed_sites_only")
	}
	if l.AllowedSites != nil {
		p.AllowedSites = slices.Clone(*l.AllowedSites)
		set("allowed_sites")
	}
	if l.BlockedSites != nil {
		p.BlockedSites = slices.Clone(*l.BlockedSites)
		set("blocked_sites")
	}
	if l.SafeSearch != nil {
		p.SafeSearch = *l.SafeSearch
		set("safe_search")
	}
	if l.ExamMode != nil {
		p.ExamMode = *l.ExamMode
		set("exam_mode")
	}
	if l.ExamSites != nil {
		p.ExamSites = slices.Clone(*l.ExamSites)
		set("exam_sites")
	}
	if l.LabMode != nil {
		p.LabMode = *l.LabMode
		set("lab_mode")
	}
	if l.Hub != nil {
		p.Hub = *l.Hub
		set("hub")
	}
}

// nextBoundary is the next start or end of any period after now, within a week.
func nextBoundary(now time.Time, periods []Period) time.Time {
	var best time.Time
	day0 := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	for d := 0; d < 8; d++ {
		day := day0.AddDate(0, 0, d)
		name := Days[(int(day.Weekday())+6)%7]
		for _, p := range periods {
			if !slices.Contains(p.Days, name) {
				continue
			}
			for _, m := range []int{Minutes(p.Start), Minutes(p.End)} {
				t := day.Add(time.Duration(m) * time.Minute)
				if t.After(now) && (best.IsZero() || t.Before(best)) {
					best = t
				}
			}
		}
		if !best.IsZero() {
			return best
		}
	}
	return best
}

// JSON is the policy as a computer receives it, and its strong ETag.
func (p Policy) JSON() ([]byte, string) {
	b, _ := json.Marshal(p)
	s := sha256.Sum256(b)
	return b, `"` + hex.EncodeToString(s[:12]) + `"`
}
