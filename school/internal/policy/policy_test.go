// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package policy

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
	"time"
)

func ptr[T any](v T) *T { return &v }

var ist = time.FixedZone("IST", 5*3600+1800)

// A Wednesday.
func at(h, m int) time.Time { return time.Date(2026, 12, 23, h, m, 0, 0, ist) }

var periods = []Period{
	{ID: 1, Name: "1", Start: "09:00", End: "09:40", Days: []string{"mon", "tue", "wed", "thu", "fri"}},
	{ID: 2, Name: "2", Start: "09:40", End: "10:20", Days: []string{"mon", "tue", "wed", "thu", "fri"}},
	{ID: 3, Name: "3", Start: "10:40", End: "11:20", Days: []string{"sat"}},
}

func TestCascadeOrder(t *testing.T) {
	rules := []Rule{
		{Level: Device, ScopeID: 9, Layer: Layer{DailyLimitMinutes: ptr(30)}},
		{Level: School, Layer: Layer{SafeSearch: ptr(true), AllowedApps: &[]string{"khoj-browser", "khoj-books"}, DailyLimitMinutes: ptr(120)}},
		{Level: Lab, ScopeID: 1, Layer: Layer{LabMode: ptr(true), DailyLimitMinutes: ptr(90)}},
		{Level: Class, ScopeID: 7, Layer: Layer{AllowedApps: &[]string{"khoj-browser", "khoj-coding"}}},
	}
	// Class 7 not in the lab now: its rule does not apply.
	r := Resolve(Input{Now: at(8, 0), Periods: periods, Rules: rules})
	if !slices.Equal(r.Policy.AllowedApps, []string{"khoj-browser", "khoj-books"}) {
		t.Fatalf("apps %v", r.Policy.AllowedApps)
	}
	if *r.Policy.DailyLimitMinutes != 30 || r.Sources["daily_limit_minutes"].Level != Device {
		t.Fatalf("device should win the limit: %v", *r.Policy.DailyLimitMinutes)
	}
	if !r.Policy.LabMode || r.Sources["lab_mode"].Level != Lab {
		t.Fatal("lab mode from the lab")
	}
	if _, ok := r.Sources["install_allowed"]; ok || r.Policy.InstallAllowed {
		t.Fatal("unset field must keep the default")
	}
	// Class 7 active: it replaces the school's apps.
	r = Resolve(Input{Now: at(9, 10), Periods: periods, Rules: rules, ActiveClasses: []int64{7}})
	if !slices.Equal(r.Policy.AllowedApps, []string{"khoj-browser", "khoj-coding"}) || r.Sources["allowed_apps"].Level != Class {
		t.Fatalf("class apps %v", r.Policy.AllowedApps)
	}
}

func TestPeriodRuleWinsAtItsLevel(t *testing.T) {
	rules := []Rule{
		{Level: Lab, ScopeID: 1, PeriodID: 2, Layer: Layer{ExamMode: ptr(true)}},
		{Level: Lab, ScopeID: 1, Layer: Layer{ExamMode: ptr(false), Hub: ptr("on")}},
		{Level: School, PeriodID: 2, Layer: Layer{SafeSearch: ptr(false)}},
	}
	r := Resolve(Input{Now: at(9, 50), Periods: periods, Rules: rules})
	if !r.Policy.ExamMode {
		t.Fatal("period rule should win over the always rule at the same level")
	}
	if r.Policy.Hub != "off" {
		t.Fatal("exam mode keeps the hub off")
	}
	if r.Policy.SafeSearch {
		t.Fatal("school period rule applies")
	}
	if r.Period == nil || r.Period.ID != 2 {
		t.Fatal("period 2 is running")
	}
	r = Resolve(Input{Now: at(10, 30), Periods: periods, Rules: rules})
	if r.Policy.ExamMode || r.Policy.Hub != "on" || !r.Policy.SafeSearch {
		t.Fatalf("after the period: %+v", r.Policy)
	}
}

func TestValidUntil(t *testing.T) {
	r := Resolve(Input{Now: at(9, 10), Periods: periods})
	if want := at(9, 40); !r.ValidUntil.Equal(want) {
		t.Fatalf("valid until %v, want %v", r.ValidUntil, want)
	}
	// Wednesday after school: the next boundary is Thursday 09:00.
	r = Resolve(Input{Now: at(15, 0), Periods: periods})
	if want := at(9, 0).AddDate(0, 0, 1); !r.ValidUntil.Equal(want) {
		t.Fatalf("valid until %v, want %v", r.ValidUntil, want)
	}
	if r := Resolve(Input{Now: at(9, 0)}); !r.ValidUntil.IsZero() {
		t.Fatal("no periods: never")
	}
}

func TestZeroLimitClears(t *testing.T) {
	rules := []Rule{
		{Level: School, Layer: Layer{DailyLimitMinutes: ptr(60)}},
		{Level: Device, Layer: Layer{DailyLimitMinutes: ptr(0)}},
	}
	if r := Resolve(Input{Now: at(9, 0), Rules: rules}); r.Policy.DailyLimitMinutes != nil {
		t.Fatal("0 should clear the limit")
	}
}

func TestParseLayer(t *testing.T) {
	l, err := ParseLayer([]byte(`{"allowed_apps":["khoj-books"],"blocked_sites":["Example.COM"," *.foo.org "],"run_hours":[{"days":["fri","mon","mon"],"start":"08:00","end":"14:00"}]}`))
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(*l.AllowedApps, []string{"khoj-books", "khoj-browser"}) {
		t.Fatalf("browser always allowed: %v", *l.AllowedApps)
	}
	if !slices.Equal(*l.BlockedSites, []string{"*.foo.org", "example.com"}) {
		t.Fatalf("sites %v", *l.BlockedSites)
	}
	if !slices.Equal((*l.RunHours)[0].Days, []string{"mon", "fri"}) {
		t.Fatalf("days %v", (*l.RunHours)[0].Days)
	}
	for _, bad := range []string{
		`{"unknown":1}`,
		`{"blocked_sites":["not a site"]}`,
		`{"run_hours":[{"days":["xyz"],"start":"08:00","end":"09:00"}]}`,
		`{"run_hours":[{"days":["mon"],"start":"8","end":"09:00"}]}`,
		`{"daily_limit_minutes":2000}`,
		`{"hub":"maybe"}`,
		`{"app_rules":{"khoj-tutor":{"daily_limit_minutes":0}}}`,
		`{"app_rules":{"khoj-browser":{"daily_limit_minutes":10}}}`,
		`{"lab_my_work":"cloud"}`,
	} {
		if _, err := ParseLayer([]byte(bad)); err == nil {
			t.Errorf("accepted %s", bad)
		}
	}
}

func TestPolicyJSONMatchesContract(t *testing.T) {
	b, etag := Default().JSON()
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"version", "install_allowed", "run_hours", "daily_limit_minutes", "allowed_apps", "blocked_sites", "allowed_sites_only", "safe_search", "exam_mode"} {
		if _, ok := m[k]; !ok {
			t.Errorf("missing required field %s", k)
		}
	}
	if len(etag) < 10 || etag[0] != '"' {
		t.Fatalf("etag %q", etag)
	}
	_, etag2 := Default().JSON()
	if etag != etag2 {
		t.Fatal("etag must be stable")
	}
}

func TestAppRulesOnlyNarrow(t *testing.T) {
	rules := []Rule{
		{Level: School, Layer: Layer{AppRules: &map[string]AppRule{"khoj-wiki": {DailyLimitMinutes: ptr(30)}, "khoj-tutor": {DailyLimitMinutes: ptr(20)}}}},
		{Level: Lab, Layer: Layer{AllowedApps: &[]string{"khoj-browser", "khoj-wiki"}}},
	}
	r := Resolve(Input{Now: at(9, 0), Rules: rules})
	if _, ok := r.Policy.AppRules["khoj-tutor"]; ok {
		t.Fatal("a rule for an app that is not allowed must go")
	}
	if *r.Policy.AppRules["khoj-wiki"].DailyLimitMinutes != 30 {
		t.Fatal("wiki rule kept")
	}
	b, _ := Default().JSON()
	if strings.Contains(string(b), "app_rules") {
		t.Fatal("empty app_rules is left out (contracts)")
	}
}
