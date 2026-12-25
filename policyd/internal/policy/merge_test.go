// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package policy

import (
	"reflect"
	"testing"
	"time"
)

func mustParse(t *testing.T, s string) Policy {
	t.Helper()
	p, err := Parse([]byte(s))
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestMergeStrictestWins(t *testing.T) {
	school := mustParse(t, `{"version":1,"install_allowed":true,"allowed_apps":["khoj-browser","khoj-books","khoj-tutor","org.school.app"],
		"blocked_sites":["games.example.com"],"safe_search":true,"family_filter":false,"daily_limit_minutes":300,
		"exam_mode":false,"exam_sites":["exam.example.com"],"hub":"on"}`)
	parent := mustParse(t, `{"version":1,"install_allowed":false,"allowed_apps":["khoj-browser","khoj-books","khoj-wiki"],
		"blocked_sites":["video.example.com","games.example.com"],"safe_search":false,"family_filter":true,
		"daily_limit_minutes":60,"exam_mode":true,"exam_sites":["cheat.example.com"],"hub":"teacher"}`)
	m := Merge(school, parent)
	if !reflect.DeepEqual(m.AllowedApps, []string{"khoj-browser", "khoj-books"}) {
		t.Errorf("apps %v: want the apps both allow", m.AllowedApps)
	}
	if !reflect.DeepEqual(m.BlockedSites, []string{"games.example.com", "video.example.com"}) {
		t.Errorf("blocked sites %v: want both lists", m.BlockedSites)
	}
	if !m.SafeSearch || !m.FamilyFilter {
		t.Error("a filter either side turned on must stay on")
	}
	if m.DailyLimitMinutes == nil || *m.DailyLimitMinutes != 60 {
		t.Errorf("limit %v, want the smaller (60)", m.DailyLimitMinutes)
	}
	if m.Hub != HubTeacher {
		t.Errorf("hub %q, want the stricter (teacher)", m.Hub)
	}
	// The school's install and exam rules always win, either way.
	if !m.InstallAllowed {
		t.Error("the school's install rule must win over the parent's")
	}
	if m.ExamMode || !reflect.DeepEqual(m.ExamSites, []string{"exam.example.com"}) {
		t.Errorf("exam %v %v: want the school's", m.ExamMode, m.ExamSites)
	}
	school.InstallAllowed, parent.InstallAllowed = false, true
	if Merge(school, parent).InstallAllowed {
		t.Error("a parent cannot allow installs the school forbids")
	}
	school.ExamMode = true
	if !Merge(school, parent).ExamMode {
		t.Error("the school's exam mode must stay on")
	}
}

func TestMergeAllowedSitesOnly(t *testing.T) {
	school := mustParse(t, `{"version":1,"allowed_sites_only":true,"allowed_sites":["a.example.com","b.example.com"]}`)
	parent := mustParse(t, `{"version":1,"allowed_sites_only":true,"allowed_sites":["b.example.com","c.example.com"]}`)
	m := Merge(school, parent)
	if !m.AllowedSitesOnly || !reflect.DeepEqual(m.AllowedSites, []string{"b.example.com"}) {
		t.Errorf("both only-lists: %v %v, want the sites on both", m.AllowedSitesOnly, m.AllowedSites)
	}
	free := Default()
	m = Merge(free, parent)
	if !m.AllowedSitesOnly || !reflect.DeepEqual(m.AllowedSites, parent.AllowedSites) {
		t.Errorf("parent only-list: %v %v", m.AllowedSitesOnly, m.AllowedSites)
	}
	if m := Merge(Default(), Default()); m.DailyLimitMinutes != nil || len(m.RunHours) != 0 {
		t.Error("two open policies must stay open")
	}
}

func TestIntersectRunHours(t *testing.T) {
	school := []RunHours{{Days: []string{"mon", "tue", "wed", "thu", "fri", "sat", "sun"}, Start: "06:00", End: "21:00"}}
	parent := []RunHours{
		{Days: []string{"mon", "tue", "wed", "thu", "fri"}, Start: "16:00", End: "20:00"},
		{Days: []string{"sat", "sun"}, Start: "10:00", End: "23:00"},
	}
	got := IntersectRunHours(school, parent)
	want := []RunHours{
		{Days: []string{"mon", "tue", "wed", "thu", "fri"}, Start: "16:00", End: "20:00"},
		{Days: []string{"sat", "sun"}, Start: "10:00", End: "21:00"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v\nwant %+v", got, want)
	}
	// Past midnight: split at midnight.
	late := []RunHours{{Days: []string{"fri"}, Start: "22:00", End: "02:00"}}
	got = IntersectRunHours(late, nil)
	if !reflect.DeepEqual(got, late) {
		t.Errorf("one side open: %+v", got)
	}
	got = IntersectRunHours(late, []RunHours{{Days: []string{"fri", "sat"}, Start: "00:00", End: "24:00"}})
	want = []RunHours{{Days: []string{"fri"}, Start: "22:00", End: "24:00"}, {Days: []string{"sat"}, Start: "00:00", End: "02:00"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("past midnight: %+v", got)
	}
	// No overlap: the parent's hours stay (never "any time").
	none := IntersectRunHours([]RunHours{{Days: []string{"mon"}, Start: "08:00", End: "09:00"}}, parent)
	if len(none) == 0 {
		t.Error("an empty intersection must not read as any time")
	}
	for _, r := range IntersectRunHours(school, parent) {
		p := Default()
		p.RunHours = []RunHours{r}
		if err := p.Normalize(); err != nil {
			t.Errorf("intersection is not a valid policy: %v", err)
		}
	}
}

func TestEvaluateMerged(t *testing.T) {
	loc, _ := time.LoadLocation("Asia/Kolkata")
	fri6pm := time.Date(2026, 12, 25, 18, 0, 0, 0, loc)
	school := mustParse(t, `{"version":1,"daily_limit_minutes":600}`)
	parent := mustParse(t, `{"version":1,"daily_limit_minutes":60,"run_hours":[{"days":["fri"],"start":"16:00","end":"20:00"}]}`)
	// Five hours at school, twenty minutes at home: the parent's limit
	// counts only home time.
	su := Usage{Used: 320 * time.Minute}
	pu := Usage{Used: 20 * time.Minute}
	s := EvaluateMerged(school, parent, fri6pm, loc, su, pu)
	if !s.Allowed || s.MinutesLeft != 40 {
		t.Errorf("status %+v, want allowed with 40 minutes left", s)
	}
	pu.Used = 60 * time.Minute
	if s := EvaluateMerged(school, parent, fri6pm, loc, su, pu); s.Allowed || s.Reason != ReasonDailyLimit {
		t.Errorf("status %+v, want the parent's limit", s)
	}
	// Outside the parent's hours.
	if s := EvaluateMerged(school, parent, fri6pm.Add(3*time.Hour), loc, su, Usage{}); s.Allowed || s.Reason != ReasonRunHours {
		t.Errorf("status %+v, want the parent's hours", s)
	}
	// The school's limit still counts all the time.
	su.Used = 600 * time.Minute
	if s := EvaluateMerged(school, parent, fri6pm, loc, su, Usage{}); s.Allowed {
		t.Errorf("status %+v, want the school's limit", s)
	}
}

func TestInWindowsAndCombine(t *testing.T) {
	loc, _ := time.LoadLocation("Asia/Kolkata")
	t10 := time.Date(2026, 12, 25, 10, 0, 0, 0, loc)
	if in, _ := InWindows(nil, t10, loc); in {
		t.Error("no school hours must never be school hours")
	}
	in, next := InWindows([]RunHours{{Days: []string{"fri"}, Start: "08:00", End: "14:00"}}, t10, loc)
	if !in || !next.Equal(time.Date(2026, 12, 25, 14, 0, 0, 0, loc)) {
		t.Errorf("in %v next %v", in, next)
	}
	c := Combine(Status{Allowed: true, MinutesLeft: -1, NextChange: t10.Add(time.Hour)},
		Status{Allowed: false, Reason: ReasonRunHours, MinutesLeft: 30, NextChange: t10.Add(time.Minute)})
	if c.Allowed || c.Reason != ReasonRunHours || c.MinutesLeft != 30 || !c.NextChange.Equal(t10.Add(time.Minute)) {
		t.Errorf("combine %+v", c)
	}
}

func TestMergeHubField(t *testing.T) {
	if Default().Hub != HubTeacher {
		t.Error("default hub must be teacher")
	}
	for in, want := range map[string]string{`"off"`: HubOff, `"ON"`: HubOn, `"teacher"`: HubTeacher, `"sometimes"`: HubTeacher, `null`: HubTeacher} {
		p := mustParse(t, `{"version":1,"hub":`+in+`}`)
		if p.Hub != want {
			t.Errorf("hub %s: got %q, want %q", in, p.Hub, want)
		}
	}
}
