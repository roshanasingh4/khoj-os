// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package requests

import (
	"net/http"
	"regexp"
	"slices"
	"strings"
	"time"
)

// Route says who decides a request of kind k from a computer in ctx:
//
//   - exam mode: nobody, no requests at all (ErrExamMode);
//   - family: the parent;
//   - school lab: the teacher or lab in-charge; installs need the school admin;
//   - take-home (school issued): the school approves installs (the admin) and
//     anything during school hours (the teacher). At home the parent approves
//     more time and extra hours; a website at home is still the school's,
//     since the school sets the sites on its computers.
func Route(k Kind, ctx Context) (Role, error) {
	if ctx.Exam {
		return "", ErrExamMode
	}
	switch ctx.Ownership {
	case Family:
		return RoleParent, nil
	case Lab:
		if k == AppInstall {
			return RoleSchoolAdmin, nil
		}
		return RoleTeacher, nil
	case Issued:
		switch {
		case k == AppInstall:
			return RoleSchoolAdmin, nil
		case ctx.SchoolHours:
			return RoleTeacher, nil
		case k == MoreTime || k == ExtraHours:
			return RoleParent, nil
		}
		return RoleTeacher, nil
	}
	return "", bad("bad_request", "context.ownership")
}

// Limit is the rate limit and expiry of one kind.
type Limit struct {
	PerHour int           // requests a computer may make in an hour
	Expiry  time.Duration // a pending request expires after this
}

// DefaultLimits are a few requests per hour per kind. More time is short
// lived: it is about now. Extra hours also end at the end of their day.
var DefaultLimits = map[Kind]Limit{
	MoreTime:   {PerHour: 3, Expiry: 15 * time.Minute},
	Site:       {PerHour: 5, Expiry: time.Hour},
	AppInstall: {PerHour: 5, Expiry: 24 * time.Hour},
	ExtraHours: {PerHour: 3, Expiry: 24 * time.Hour},
}

// Actor is an approver: a guardian on the parent dashboard, or a teacher or
// admin on the school dashboard. The host fills it from its session.
type Actor struct {
	ID    string // the host's account id ("u12"), kept in the audit log
	Email string // for the audit log only, never sent to the computer
	Roles []Role
	Via   string // ViaDashboard or ViaSchool
}

// Has reports whether a has role r.
func (a Actor) Has(r Role) bool { return slices.Contains(a.Roles, r) }

// MayDecide reports whether a's roles let it decide a request routed to
// approver. The school admin may decide what a teacher may; a teacher
// never decides what needs the admin; parents and school staff never
// decide each other's requests.
func (a Actor) MayDecide(approver Role) bool {
	switch approver {
	case RoleParent:
		return a.Has(RoleParent)
	case RoleTeacher:
		return a.Has(RoleTeacher) || a.Has(RoleSchoolAdmin)
	case RoleSchoolAdmin:
		return a.Has(RoleSchoolAdmin)
	}
	return false
}

// MayEditRules reports whether a may keep auto-approve rules (parents and
// school admins; not teachers).
func (a Actor) MayEditRules() bool { return a.Has(RoleParent) || a.Has(RoleSchoolAdmin) }

// Rule is an auto-approve (or auto-deny) rule, for example "up to 30 min
// on weekends", "apps tagged learning" or "never during exam week".
type Rule struct {
	ID     string `json:"id"`
	Effect string `json:"effect"` // "approve" or "deny"
	// Role is whose decisions the rule makes: RoleParent for a parent's
	// rule; RoleSchoolAdmin for a school's (it covers teacher requests too).
	Role  Role   `json:"role"`
	Kinds []Kind `json:"kinds,omitempty"` // none: every kind
	// MaxMinutes: an approve rule for more_time or extra_hours approves up
	// to this many minutes.
	MaxMinutes int `json:"max_minutes,omitempty"`
	// Days the rule applies on (mon..sun), by the day the request is made
	// (for extra_hours: the day asked for). None: every day.
	Days []string `json:"days,omitempty"`
	// AppTags: installs of apps with any of these tags.
	AppTags []string `json:"app_tags,omitempty"`
	// Domains: sites matching these patterns (example.com or *.example.com).
	Domains []string `json:"domains,omitempty"`
	// From and To (YYYY-MM-DD, inclusive): only between these dates, for
	// example an exam week.
	From  string `json:"from,omitempty"`
	To    string `json:"to,omitempty"`
	Label string `json:"label,omitempty"`
}

// Rule effects.
const (
	EffectApprove = "approve"
	EffectDeny    = "deny"
)

// MaxRules is how many rules one scope may hold.
const MaxRules = 20

// DayKeys are the day names rules use, Monday first.
var DayKeys = []string{"mon", "tue", "wed", "thu", "fri", "sat", "sun"}

func dayKey(t time.Time) string { return DayKeys[(int(t.Weekday())+6)%7] }

var (
	ruleIDRe      = regexp.MustCompile(`^[a-z0-9]{1,24}$`)
	sitePatternRe = regexp.MustCompile(`^(\*\.)?[a-z0-9.-]{1,253}$`)
)

// Validate checks a rule. An approve rule must be narrow: time rules need
// MaxMinutes, install rules need AppTags, site rules need Domains, so a
// rule can never approve everything.
func (r *Rule) Validate() error {
	if !ruleIDRe.MatchString(r.ID) {
		return bad("bad_rule", "id")
	}
	if r.Effect != EffectApprove && r.Effect != EffectDeny {
		return bad("bad_rule", "effect")
	}
	if r.Role != RoleParent && r.Role != RoleSchoolAdmin {
		return bad("bad_rule", "role")
	}
	for _, k := range r.Kinds {
		if !k.Valid() {
			return bad("bad_rule", "kinds")
		}
	}
	if r.MaxMinutes != 0 && (r.MaxMinutes < 15 || r.MaxMinutes > MaxExtraMinutes) {
		return bad("bad_rule", "max_minutes")
	}
	for _, d := range r.Days {
		if !slices.Contains(DayKeys, d) {
			return bad("bad_rule", "days")
		}
	}
	for _, t := range r.AppTags {
		if !tagRe.MatchString(t) {
			return bad("bad_rule", "app_tags")
		}
	}
	for _, d := range r.Domains {
		if !sitePatternRe.MatchString(d) {
			return bad("bad_rule", "domains")
		}
		if _, ok := NormalizeDomain(strings.TrimPrefix(d, "*.")); !ok {
			return bad("bad_rule", "domains")
		}
	}
	var from, to time.Time
	var err error
	if r.From != "" {
		if from, err = time.Parse(time.DateOnly, r.From); err != nil {
			return bad("bad_rule", "from")
		}
	}
	if r.To != "" {
		if to, err = time.Parse(time.DateOnly, r.To); err != nil {
			return bad("bad_rule", "to")
		}
	}
	if !from.IsZero() && !to.IsZero() && to.Before(from) {
		return bad("bad_rule", "to")
	}
	l, ok := cleanText(r.Label, 60)
	if !ok {
		return bad("bad_rule", "label")
	}
	r.Label = l
	if r.Effect == EffectApprove {
		kinds := r.Kinds
		if len(kinds) == 0 {
			kinds = Kinds
		}
		for _, k := range kinds {
			switch {
			case (k == MoreTime || k == ExtraHours) && r.MaxMinutes == 0:
				return bad("bad_rule", "max_minutes")
			case k == AppInstall && len(r.AppTags) == 0:
				return bad("bad_rule", "app_tags")
			case k == Site && len(r.Domains) == 0:
				return bad("bad_rule", "domains")
			}
		}
	}
	return nil
}

// appliesTo reports whether a rule owned by r.Role makes decisions for a
// request routed to approver.
func (r *Rule) appliesTo(approver Role) bool {
	switch r.Role {
	case RoleParent:
		return approver == RoleParent
	case RoleSchoolAdmin:
		return approver == RoleTeacher || approver == RoleSchoolAdmin
	}
	return false
}

// SiteMatches reports whether domain matches pattern (example.com, or
// *.example.com for the domain and its subdomains).
func SiteMatches(pattern, domain string) bool {
	if base, ok := strings.CutPrefix(pattern, "*."); ok {
		return domain == base || strings.HasSuffix(domain, "."+base)
	}
	return domain == pattern
}

// Matches reports whether rule r covers request q made at now (local time).
func (r *Rule) Matches(q *Request, now time.Time) bool {
	if !r.appliesTo(q.Approver) {
		return false
	}
	if len(r.Kinds) > 0 && !slices.Contains(r.Kinds, q.Kind) {
		return false
	}
	day := now
	if q.Kind == ExtraHours {
		if d, err := time.ParseInLocation(time.DateOnly, q.Date, now.Location()); err == nil {
			day = d
		}
	}
	date := day.Format(time.DateOnly)
	if (r.From != "" && date < r.From) || (r.To != "" && date > r.To) {
		return false
	}
	if len(r.Days) > 0 && !slices.Contains(r.Days, dayKey(day)) {
		return false
	}
	if r.Effect == EffectDeny {
		// A deny rule's other fields narrow it only if set.
		if len(r.AppTags) > 0 && (q.Kind != AppInstall || !anyOf(r.AppTags, q.AppTags)) {
			return false
		}
		if len(r.Domains) > 0 && (q.Kind != Site || !anySite(r.Domains, q.Domain)) {
			return false
		}
		return true
	}
	switch q.Kind {
	case MoreTime, ExtraHours:
		return r.MaxMinutes > 0 && q.Minutes <= r.MaxMinutes
	case AppInstall:
		return anyOf(r.AppTags, q.AppTags)
	case Site:
		return anySite(r.Domains, q.Domain)
	}
	return false
}

func anyOf(want, have []string) bool {
	for _, w := range want {
		if slices.Contains(have, w) {
			return true
		}
	}
	return false
}

func anySite(patterns []string, domain string) bool {
	for _, p := range patterns {
		if SiteMatches(p, domain) {
			return true
		}
	}
	return false
}

// Evaluate returns the rule that decides q, if any. Deny rules win over
// approve rules, so "never during exam week" beats "up to 30 minutes on
// weekends".
func Evaluate(rules []Rule, q *Request, now time.Time) (*Rule, bool) {
	var approve *Rule
	for i := range rules {
		r := &rules[i]
		if !r.Matches(q, now) {
			continue
		}
		if r.Effect == EffectDeny {
			return r, true
		}
		if approve == nil {
			approve = r
		}
	}
	return approve, approve != nil
}

// rateLimited is a 429 with the seconds until the oldest request in the
// window leaves it.
func rateLimited(oldest, now time.Time) *Error {
	wait := int(oldest.Add(time.Hour).Sub(now).Seconds()) + 1
	return &Error{Status: http.StatusTooManyRequests, Code: "rate_limited", RetryAfter: max(wait, 1)}
}

// Unblock changes a policy's site lists so an approved domain opens: the
// patterns in blocked that cover the domain (or its www. host) are taken
// out, and when only allowed sites open, the domain and its www. host
// join allowed. It reports whether anything changed. The safety
// blocklists (adult, malware, phishing, gambling) are not policy lists and
// are never changed by a request.
func Unblock(blocked, allowed []string, allowedOnly bool, domain string) (newBlocked, newAllowed []string, changed bool) {
	hosts := []string{domain, "www." + domain}
	covers := func(pat string) bool {
		return slices.ContainsFunc(hosts, func(h string) bool { return SiteMatches(pat, h) })
	}
	newBlocked = make([]string, 0, len(blocked))
	for _, p := range blocked {
		if covers(p) {
			changed = true
			continue
		}
		newBlocked = append(newBlocked, p)
	}
	newAllowed = append([]string(nil), allowed...)
	if allowedOnly {
		for _, h := range hosts {
			if !slices.ContainsFunc(newAllowed, func(p string) bool { return SiteMatches(p, h) }) {
				newAllowed = append(newAllowed, h)
				changed = true
			}
		}
	}
	return newBlocked, newAllowed, changed
}
