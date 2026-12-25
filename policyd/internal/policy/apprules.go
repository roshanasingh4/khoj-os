// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package policy

import (
	"fmt"
	"sort"
	"time"
)

// Per-app rules ("app_rules" in docs/contracts.md).
const (
	MaxAppRules = 100
	// BrowserApp is the session itself; it cannot have a rule.
	BrowserApp = "khoj-browser"
	// AppWarnMinutes is how long before an app's limit or the end of its
	// hours the reporter is told to warn.
	AppWarnMinutes = 5

	ReasonAppLimit = "app_limit"
	ReasonAppHours = "app_hours"
)

// AppRule narrows when one app may be in front. Both fields are optional:
// no limit, and any time the computer itself is allowed.
type AppRule struct {
	DailyLimitMinutes *int       `json:"daily_limit_minutes,omitempty"`
	RunHours          []RunHours `json:"run_hours,omitempty"`
}

// normalizeAppRules checks p.AppRules. Rules for the browser are dropped
// (the dashboard refuses them; an older or hand-made policy may have one).
func (p *Policy) normalizeAppRules() error {
	if len(p.AppRules) > MaxAppRules {
		return fmt.Errorf("policy: at most %d app_rules", MaxAppRules)
	}
	for id, r := range p.AppRules {
		if !ValidApp(id) {
			return fmt.Errorf("policy: app_rules: bad app id %q", id)
		}
		if id == BrowserApp {
			delete(p.AppRules, id)
			continue
		}
		if l := r.DailyLimitMinutes; l != nil && (*l < 1 || *l > MaxLimitMinutes) {
			return fmt.Errorf("policy: app_rules[%s]: daily_limit_minutes must be 1 to %d or null", id, MaxLimitMinutes)
		}
		// The rule's hours follow the same rules as the computer's.
		tmp := Policy{Version: Version, RunHours: r.RunHours}
		if err := tmp.Normalize(); err != nil {
			return fmt.Errorf("policy: app_rules[%s]: %w", id, err)
		}
		if len(tmp.RunHours) == 0 {
			tmp.RunHours = nil
		}
		r.RunHours = tmp.RunHours
		p.AppRules[id] = r
	}
	if len(p.AppRules) == 0 {
		p.AppRules = nil
	}
	return nil
}

// RuledApps returns the ids of the apps with a rule, sorted.
func (p *Policy) RuledApps() []string {
	out := make([]string, 0, len(p.AppRules))
	for id := range p.AppRules {
		out = append(out, id)
	}
	sort.Strings(out)
	return out
}

// AppStatus is an app's own rule evaluated now.
type AppStatus struct {
	Allowed bool
	Reason  string // ReasonAppLimit, ReasonAppHours or ""
	// MinutesLeft is the time until the limit or the end of the app's
	// hours, whichever is first; -1 when neither applies.
	MinutesLeft int
}

// Warning reports whether the app is allowed but about to stop.
func (s AppStatus) Warning() bool {
	return s.Allowed && s.MinutesLeft >= 0 && s.MinutesLeft <= AppWarnMinutes
}

// EvaluateApp evaluates app's rule at now, with used the time the app has
// been in front today. An app without a rule is always allowed here (the
// computer's own rules and allowed_apps still apply).
func (p *Policy) EvaluateApp(app string, now time.Time, loc *time.Location, used time.Duration) AppStatus {
	r, ok := p.AppRules[app]
	if !ok {
		return AppStatus{Allowed: true, MinutesLeft: -1}
	}
	left := time.Duration(-1)
	if r.DailyLimitMinutes != nil {
		left = time.Duration(*r.DailyLimitMinutes)*time.Minute - used
		if left <= 0 {
			return AppStatus{Reason: ReasonAppLimit, MinutesLeft: 0}
		}
	}
	if len(r.RunHours) > 0 {
		hp := Policy{RunHours: r.RunHours}
		in, next := hp.hoursAt(now, loc)
		if !in {
			return AppStatus{Reason: ReasonAppHours, MinutesLeft: 0}
		}
		if !next.IsZero() {
			if h := next.Sub(now); left < 0 || h < left {
				left = h
			}
		}
	}
	if left < 0 {
		return AppStatus{Allowed: true, MinutesLeft: -1}
	}
	// Round up, so "1 minute left" is shown until the very end.
	return AppStatus{Allowed: true, MinutesLeft: int((left + time.Minute - 1) / time.Minute)}
}
