// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package policy

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestAppRulesParse(t *testing.T) {
	p, err := Parse([]byte(`{"version":1,"app_rules":{
		"khoj-wiki":{"daily_limit_minutes":30,"run_hours":[{"days":["SAT","sun"],"start":"10:00","end":"12:00"}]},
		"org.gnome.Calculator":{},
		"khoj-browser":{"daily_limit_minutes":5}}}`))
	if err != nil {
		t.Fatal(err)
	}
	if len(p.AppRules) != 2 || *p.AppRules["khoj-wiki"].DailyLimitMinutes != 30 ||
		p.AppRules["khoj-wiki"].RunHours[0].Days[0] != "sat" {
		t.Errorf("rules %+v", p.AppRules)
	}
	if _, ok := p.AppRules[BrowserApp]; ok {
		t.Error("the browser kept a rule")
	}
	// No rules: the field is left out, so existing policies keep their JSON.
	b, _ := json.Marshal(Default())
	if strings.Contains(string(b), "app_rules") {
		t.Errorf("empty app_rules marshalled: %s", b)
	}
	for _, bad := range []string{
		`{"version":1,"app_rules":{"bad app":{}}}`,
		`{"version":1,"app_rules":{"khoj-wiki":{"daily_limit_minutes":0}}}`,
		`{"version":1,"app_rules":{"khoj-wiki":{"daily_limit_minutes":1441}}}`,
		`{"version":1,"app_rules":{"khoj-wiki":{"run_hours":[{"days":["mon"],"start":"10:00","end":"10:00"}]}}}`,
		`{"version":1,"app_rules":{"khoj-wiki":{"run_hours":[{"days":[],"start":"10:00","end":"11:00"}]}}}`,
	} {
		if _, err := Parse([]byte(bad)); err == nil {
			t.Errorf("accepted %s", bad)
		}
	}
}

func TestEvaluateApp(t *testing.T) {
	loc, _ := time.LoadLocation("Asia/Kolkata")
	p, err := Parse([]byte(`{"version":1,"app_rules":{
		"khoj-wiki":{"daily_limit_minutes":30},
		"khoj-coding":{"run_hours":[{"days":["fri"],"start":"10:00","end":"11:00"}]},
		"khoj-tutor":{"daily_limit_minutes":120,"run_hours":[{"days":["fri"],"start":"09:00","end":"10:20"}]}}}`))
	if err != nil {
		t.Fatal(err)
	}
	fri1000 := time.Date(2026, 12, 25, 10, 0, 0, 0, loc)
	for _, c := range []struct {
		app    string
		at     time.Time
		used   time.Duration
		ok     bool
		reason string
		left   int
		warn   bool
	}{
		{"khoj-books", fri1000, time.Hour, true, "", -1, false},
		{"khoj-wiki", fri1000, 0, true, "", 30, false},
		{"khoj-wiki", fri1000, 25 * time.Minute, true, "", 5, true},
		{"khoj-wiki", fri1000, 29*time.Minute + 30*time.Second, true, "", 1, true},
		{"khoj-wiki", fri1000, 30 * time.Minute, false, ReasonAppLimit, 0, false},
		{"khoj-coding", fri1000.Add(-time.Minute), 0, false, ReasonAppHours, 0, false},
		{"khoj-coding", fri1000.Add(56 * time.Minute), 0, true, "", 4, true},
		{"khoj-coding", fri1000.Add(time.Hour), 0, false, ReasonAppHours, 0, false},
		{"khoj-tutor", fri1000, 110 * time.Minute, true, "", 10, false}, // the limit, before the hours end
		{"khoj-tutor", fri1000, 0, true, "", 20, false},                 // the end of the hours
	} {
		s := p.EvaluateApp(c.app, c.at, loc, c.used)
		if s.Allowed != c.ok || s.Reason != c.reason || s.MinutesLeft != c.left || s.Warning() != c.warn {
			t.Errorf("%s at %s used %s: %+v warn %v", c.app, c.at.Format("15:04"), c.used, s, s.Warning())
		}
	}
	if got := p.RuledApps(); strings.Join(got, ",") != "khoj-coding,khoj-tutor,khoj-wiki" {
		t.Errorf("RuledApps %v", got)
	}
}
