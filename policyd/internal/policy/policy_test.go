// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package policy

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
)

const contractExample = `{
  "version": 1,
  "install_allowed": false,
  "run_hours": [ { "days": ["mon","tue","wed","thu","fri"], "start": "06:00", "end": "21:00" } ],
  "daily_limit_minutes": null,
  "allowed_apps": ["khoj-browser", "khoj-books", "khoj-tutor", "khoj-coding"],
  "blocked_sites": [], "allowed_sites_only": false,
  "safe_search": true,
  "exam_mode": false
}`

func TestParseContractExample(t *testing.T) {
	p, err := Parse([]byte(contractExample))
	if err != nil {
		t.Fatal(err)
	}
	if p.InstallAllowed || p.DailyLimitMinutes != nil || !p.SafeSearch || p.ExamMode {
		t.Errorf("unexpected flags: %+v", p)
	}
	if len(p.RunHours) != 1 || len(p.RunHours[0].Days) != 5 || p.RunHours[0].Start != "06:00" {
		t.Errorf("run hours: %+v", p.RunHours)
	}
	if !p.FamilyFilter {
		t.Error("family_filter should default to true when missing")
	}
	if p.AllowedSites == nil || p.ExamSites == nil {
		t.Error("lists should be empty, not nil")
	}
}

func TestParseKeepsDefaultsAndIgnoresUnknown(t *testing.T) {
	p, err := Parse([]byte(`{"version":1,"future_field":{"x":1}}`))
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(p.AllowedApps, DefaultApps) || !p.SafeSearch || !p.FamilyFilter {
		t.Errorf("defaults lost: %+v", p)
	}
}

func TestParseRoundTrip(t *testing.T) {
	p, err := Parse([]byte(contractExample))
	if err != nil {
		t.Fatal(err)
	}
	data, err := json.Marshal(p)
	if err != nil {
		t.Fatal(err)
	}
	q, err := Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	d2, _ := json.Marshal(q)
	if string(data) != string(d2) {
		t.Errorf("round trip changed policy:\n%s\n%s", data, d2)
	}
	if strings.Contains(strings.ReplaceAll(string(data), `"daily_limit_minutes":null`, ""), "null") {
		t.Errorf("normalised policy has null lists: %s", data)
	}
}

func TestParseRejects(t *testing.T) {
	cases := map[string]string{
		"not object":     `[]`,
		"empty":          ``,
		"bad json":       `{"version":1,`,
		"version 2":      `{"version":2}`,
		"version 0":      `{"version":0}`,
		"no days":        `{"version":1,"run_hours":[{"days":[],"start":"06:00","end":"07:00"}]}`,
		"bad day":        `{"version":1,"run_hours":[{"days":["monday"],"start":"06:00","end":"07:00"}]}`,
		"bad start":      `{"version":1,"run_hours":[{"days":["mon"],"start":"6:00","end":"07:00"}]}`,
		"start 24:00":    `{"version":1,"run_hours":[{"days":["mon"],"start":"24:00","end":"07:00"}]}`,
		"end 24:01":      `{"version":1,"run_hours":[{"days":["mon"],"start":"06:00","end":"24:01"}]}`,
		"minute 60":      `{"version":1,"run_hours":[{"days":["mon"],"start":"06:60","end":"07:00"}]}`,
		"same start/end": `{"version":1,"run_hours":[{"days":["mon"],"start":"06:00","end":"06:00"}]}`,
		"limit 0":        `{"version":1,"daily_limit_minutes":0}`,
		"limit 1441":     `{"version":1,"daily_limit_minutes":1441}`,
		"bad app":        `{"version":1,"allowed_apps":["Khoj Browser"]}`,
		"bad site":       `{"version":1,"blocked_sites":["http://example.com/"]}`,
		"ip site":        `{"version":1,"blocked_sites":["10.0.0.1"]}`,
		"one label":      `{"version":1,"allowed_sites":["localhost"]}`,
		"wildcard mid":   `{"version":1,"exam_sites":["a.*.example.com"]}`,
		"wrong type":     `{"version":1,"safe_search":"yes"}`,
	}
	for name, in := range cases {
		if _, err := Parse([]byte(in)); err == nil {
			t.Errorf("%s: accepted %s", name, in)
		}
	}
}

func TestParseTooLarge(t *testing.T) {
	big := `{"version":1,"blocked_sites":["` + strings.Repeat("a", MaxBytes) + `.com"]}`
	if _, err := Parse([]byte(big)); err == nil {
		t.Error("accepted a policy over 64 KiB")
	}
}

func TestNormalize(t *testing.T) {
	p, err := Parse([]byte(`{"version":1,
		"run_hours":[{"days":["MON","mon","Sat"],"start":"22:00","end":"02:00"}],
		"allowed_apps":["khoj-books","khoj-books"],
		"blocked_sites":["Example.COM","example.com","*.Games.example.org."]}`))
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(p.RunHours[0].Days, []string{"mon", "sat"}) {
		t.Errorf("days = %v", p.RunHours[0].Days)
	}
	if !slices.Equal(p.AllowedApps, []string{"khoj-books"}) {
		t.Errorf("apps = %v", p.AllowedApps)
	}
	if !slices.Equal(p.BlockedSites, []string{"example.com", "*.games.example.org"}) {
		t.Errorf("sites = %v", p.BlockedSites)
	}
}

func TestNormalizeSite(t *testing.T) {
	good := map[string]string{
		"example.com":        "example.com",
		"*.example.com":      "*.example.com",
		"xn--h2brj9c.in":     "xn--h2brj9c.in",
		"a-b.example.co.in":  "a-b.example.co.in",
		" NCERT.nic.in ":     "ncert.nic.in",
		"forms.example.com.": "forms.example.com",
	}
	for in, want := range good {
		if got, ok := NormalizeSite(in); !ok || got != want {
			t.Errorf("NormalizeSite(%q) = %q, %v; want %q", in, got, ok, want)
		}
	}
	for _, in := range []string{"", "*.", "com", "-a.com", "a-.com", "a..com", "a.com:80", "a.com/x", "1.2.3.4", "*.*.a.com", "ex ample.com", "उदाहरण.भारत"} {
		if got, ok := NormalizeSite(in); ok {
			t.Errorf("NormalizeSite(%q) = %q, accepted", in, got)
		}
	}
}

func TestParseClock(t *testing.T) {
	for in, want := range map[string]int{"00:00": 0, "06:30": 390, "23:59": 1439, "24:00": 1440} {
		if got, err := ParseClock(in); err != nil || got != want {
			t.Errorf("ParseClock(%q) = %d, %v", in, got, err)
		}
	}
	for _, in := range []string{"", "6:00", "06-00", "25:00", "24:30", "-1:00", "ab:cd", "06:00:00"} {
		if _, err := ParseClock(in); err == nil {
			t.Errorf("ParseClock(%q) accepted", in)
		}
	}
}

func TestAppAllowed(t *testing.T) {
	p := Default()
	if ok, _ := p.AppAllowed("khoj-tutor"); !ok {
		t.Error("listed app refused")
	}
	if ok, why := p.AppAllowed("steam"); ok || why != "not_listed" {
		t.Errorf("unlisted app: %v %q", ok, why)
	}
	p.ExamMode = true
	if ok, why := p.AppAllowed("khoj-tutor"); ok || why != "exam_mode" {
		t.Errorf("tutor in exam mode: %v %q", ok, why)
	}
	for _, app := range []string{"khoj-browser", "khoj-books", "khoj-wiki"} {
		if ok, _ := p.AppAllowed(app); !ok {
			t.Errorf("%s refused in exam mode", app)
		}
	}
	p.AllowedApps = []string{}
	if ok, _ := p.AppAllowed("khoj-browser"); ok {
		t.Error("browser allowed though not listed")
	}
}
