// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package policy

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// contractExample is the Policy example in Khoj OS docs/contracts.md.
const contractExample = `{
  "version": 1,
  "install_allowed": false,
  "run_hours": [ { "days": ["mon","tue","wed","thu","fri"], "start": "06:00", "end": "21:00" } ],
  "daily_limit_minutes": null,
  "allowed_apps": ["khoj-browser", "khoj-books", "khoj-tutor", "khoj-coding", "khoj-wiki"],
  "blocked_sites": [], "allowed_sites_only": false,
  "safe_search": true,
  "exam_mode": false
}`

func TestParseContractExample(t *testing.T) {
	p, err := Parse([]byte(contractExample))
	if err != nil {
		t.Fatal(err)
	}
	if p.DailyLimitMinutes != nil || !p.SafeSearch || p.InstallAllowed || len(p.RunHours) != 1 {
		t.Fatalf("unexpected policy %+v", p)
	}
	// Round trip: the canonical JSON parses to the same canonical JSON.
	q, err := Parse(p.JSON())
	if err != nil {
		t.Fatal(err)
	}
	if string(q.JSON()) != string(p.JSON()) {
		t.Fatalf("round trip changed the policy:\n%s\n%s", p.JSON(), q.JSON())
	}
}

func TestDefaultIsValid(t *testing.T) {
	d := Default()
	if err := d.Validate(); err != nil {
		t.Fatal(err)
	}
	if _, err := Parse(d.JSON()); err != nil {
		t.Fatal(err)
	}
}

// edit returns the contract example with one field replaced (or removed,
// if value is "").
func edit(t *testing.T, field, value string) []byte {
	t.Helper()
	var m map[string]json.RawMessage
	if err := json.Unmarshal([]byte(contractExample), &m); err != nil {
		t.Fatal(err)
	}
	if value == "" {
		delete(m, field)
	} else {
		m[field] = json.RawMessage(value)
	}
	b, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestParseRejects(t *testing.T) {
	for _, tc := range []struct {
		name, field, value, wantField string
	}{
		{"version 2", "version", `2`, "version"},
		{"missing version", "version", "", "version"},
		{"missing safe_search", "safe_search", "", "safe_search"},
		{"null safe_search", "safe_search", `null`, "safe_search"},
		{"missing limit", "daily_limit_minutes", "", "daily_limit_minutes"},
		{"limit too small", "daily_limit_minutes", `0`, "daily_limit_minutes"},
		{"limit too big", "daily_limit_minutes", `1441`, "daily_limit_minutes"},
		{"limit fraction", "daily_limit_minutes", `30.5`, "daily_limit_minutes"},
		{"limit string", "daily_limit_minutes", `"30"`, "daily_limit_minutes"},
		{"null run_hours", "run_hours", `null`, "run_hours"},
		{"no days", "run_hours", `[{"days":[],"start":"06:00","end":"07:00"}]`, "run_hours[0].days"},
		{"bad day", "run_hours", `[{"days":["monday"],"start":"06:00","end":"07:00"}]`, "run_hours[0].days"},
		{"day twice", "run_hours", `[{"days":["mon","mon"],"start":"06:00","end":"07:00"}]`, "run_hours[0].days"},
		{"bad start", "run_hours", `[{"days":["mon"],"start":"6:00","end":"07:00"}]`, "run_hours[0].start"},
		{"start 24", "run_hours", `[{"days":["mon"],"start":"24:00","end":"24:00"}]`, "run_hours[0].start"},
		{"minute 60", "run_hours", `[{"days":["mon"],"start":"06:60","end":"07:00"}]`, "run_hours[0].start"},
		{"end 24:01", "run_hours", `[{"days":["mon"],"start":"06:00","end":"24:01"}]`, "run_hours[0].end"},
		{"overnight overlaps next day", "run_hours", `[{"days":["mon"],"start":"22:00","end":"07:00"},{"days":["tue"],"start":"06:00","end":"08:00"}]`, "run_hours[1]"},
		{"sunday night overlaps monday", "run_hours", `[{"days":["mon"],"start":"05:00","end":"08:00"},{"days":["sun"],"start":"23:00","end":"06:00"}]`, "run_hours[1]"},
		{"bad allowed site", "allowed_sites", `["NCERT.nic.in"]`, "allowed_sites[0]"},
		{"bad exam site", "exam_sites", `["exam.example.com/test"]`, "exam_sites[0]"},
		{"overlap", "run_hours", `[{"days":["mon","tue"],"start":"06:00","end":"12:00"},{"days":["tue"],"start":"11:00","end":"13:00"}]`, "run_hours[1]"},
		{"no browser", "allowed_apps", `["khoj-books"]`, "allowed_apps"},
		{"bad app", "allowed_apps", `["khoj-browser","rm -rf"]`, "allowed_apps[1]"},
		{"app twice", "allowed_apps", `["khoj-browser","khoj-browser"]`, "allowed_apps[1]"},
		{"site url", "blocked_sites", `["https://youtube.com/"]`, "blocked_sites[0]"},
		{"site upper", "blocked_sites", `["YouTube.com"]`, "blocked_sites[0]"},
		{"site ip", "blocked_sites", `["10.0.0.1"]`, "blocked_sites[0]"},
		{"site one label", "blocked_sites", `["localhost"]`, "blocked_sites[0]"},
		{"site twice", "blocked_sites", `["a.com","a.com"]`, "blocked_sites[1]"},
		{"unknown field", "history", `[]`, ""},
		{"bool as string", "exam_mode", `"true"`, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := Parse(edit(t, tc.field, tc.value))
			if err == nil {
				t.Fatal("accepted")
			}
			var pe *Error
			if !errors.As(err, &pe) {
				t.Fatalf("error %v is not a *policy.Error", err)
			}
			if pe.Field != tc.wantField {
				t.Fatalf("field = %q, want %q (%v)", pe.Field, tc.wantField, err)
			}
		})
	}
}

func TestParseAccepts(t *testing.T) {
	for name, tc := range map[string][2]string{
		"limit":          {"daily_limit_minutes", `120`},
		"limit 1":        {"daily_limit_minutes", `1`},
		"limit 1440":     {"daily_limit_minutes", `1440`},
		"overnight":      {"run_hours", `[{"days":["fri","sat"],"start":"21:00","end":"02:00"}]`},
		"end midnight":   {"run_hours", `[{"days":["sun"],"start":"06:00","end":"00:00"},{"days":["mon"],"start":"00:00","end":"01:00"}]`},
		"allowed sites":  {"allowed_sites", `["ncert.nic.in","*.khanacademy.org"]`},
		"exam sites":     {"exam_sites", `["exam.example.com"]`},
		"no filter":      {"family_filter", `false`},
		"all day":        {"run_hours", `[{"days":["sat","sun"],"start":"00:00","end":"24:00"}]`},
		"no hours":       {"run_hours", `[]`},
		"touching":       {"run_hours", `[{"days":["mon"],"start":"06:00","end":"12:00"},{"days":["mon"],"start":"12:00","end":"18:00"}]`},
		"flatpak app":    {"allowed_apps", `["khoj-browser","org.gnome.Calculator"]`},
		"wildcard site":  {"blocked_sites", `["*.youtube.com","example.org","xn--h2brj9c.xn--h2brj9c"]`},
		"sites only":     {"allowed_sites_only", `true`},
		"exam mode":      {"exam_mode", `true`},
		"install unlock": {"install_allowed", `true`},
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := Parse(edit(t, tc[0], tc[1])); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestParseRejectsTrailingDataAndHugeBodies(t *testing.T) {
	if _, err := Parse([]byte(contractExample + `{}`)); err == nil {
		t.Fatal("trailing data accepted")
	}
	if _, err := Parse([]byte(`[]`)); err == nil {
		t.Fatal("array accepted")
	}
	huge := `{"version":1,"blocked_sites":["` + strings.Repeat("a", MaxPolicyBytes) + `"]}`
	if _, err := Parse([]byte(huge)); err == nil {
		t.Fatal("huge policy accepted")
	}
}

func TestTooManyRanges(t *testing.T) {
	var b strings.Builder
	b.WriteString("[")
	for i := 0; i < 5; i++ {
		if i > 0 {
			b.WriteString(",")
		}
		b.WriteString(`{"days":["mon"],"start":"` + FormatClock(i*60) + `","end":"` + FormatClock(i*60+30) + `"}`)
	}
	b.WriteString("]")
	if _, err := Parse(edit(t, "run_hours", b.String())); err == nil {
		t.Fatal("five ranges on one day accepted")
	}
}

func TestNormalizeOrdersDays(t *testing.T) {
	p, err := Parse(edit(t, "run_hours", `[{"days":["sun","mon","wed"],"start":"06:00","end":"07:00"}]`))
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(p.RunHours[0].Days, ","); got != "mon,wed,sun" {
		t.Fatalf("days = %s", got)
	}
}

func TestETag(t *testing.T) {
	a := ETag(1, []byte(`{"a":1}`))
	if a != ETag(1, []byte(`{"a":1}`)) {
		t.Fatal("ETag is not stable")
	}
	if a == ETag(2, []byte(`{"a":1}`)) || a == ETag(1, []byte(`{"a":2}`)) {
		t.Fatal("ETag does not change with the revision or body")
	}
	if !strings.HasPrefix(a, `"`) || !strings.HasSuffix(a, `"`) {
		t.Fatalf("ETag %s is not quoted", a)
	}
	for h, want := range map[string]bool{
		a: true, "W/" + a: true, `"x", ` + a: true, "*": true, `"x"`: false, "": false,
	} {
		if MatchETag(h, a) != want {
			t.Errorf("MatchETag(%q) = %v", h, !want)
		}
	}
}

func TestFromDays(t *testing.T) {
	r := FromDays(map[string][2]int{"mon": {360, 1260}, "tue": {360, 1260}, "sat": {480, 1440}})
	if len(r) != 2 || strings.Join(r[0].Days, ",") != "mon,tue" || r[1].End != "24:00" {
		t.Fatalf("FromDays = %+v", r)
	}
	if got := FromDays(nil); got == nil || len(got) != 0 {
		t.Fatalf("FromDays(nil) = %#v", got)
	}
}

func TestSiteFromInput(t *testing.T) {
	for in, want := range map[string]string{
		"youtube.com":                         "*.youtube.com",
		"  https://www.YouTube.com/watch?v=1": "*.youtube.com",
		"http://user@games.example.org:8080/": "*.games.example.org",
		"*.example.com":                       "*.example.com",
		"example.com.":                        "*.example.com",
	} {
		got, err := SiteFromInput(in)
		if err != nil || got != want {
			t.Errorf("SiteFromInput(%q) = %q, %v; want %q", in, got, err, want)
		}
	}
	for _, in := range []string{"", "youtube", "10.1.2.3", "यूट्यूब.com", "exa mple.com", "http://"} {
		if got, err := SiteFromInput(in); err == nil {
			t.Errorf("SiteFromInput(%q) = %q, want an error", in, got)
		}
	}
}

func TestOptionalFieldsDefault(t *testing.T) {
	p, err := Parse([]byte(contractExample))
	if err != nil {
		t.Fatal(err)
	}
	if !p.FamilyFilter || p.AllowedSites == nil || len(p.AllowedSites) != 0 || p.ExamSites == nil {
		t.Fatalf("optional fields did not take their defaults: %+v", p)
	}
	if !strings.Contains(string(p.JSON()), `"family_filter":true`) {
		t.Fatalf("canonical JSON leaves out family_filter: %s", p.JSON())
	}
}

func TestRanges(t *testing.T) {
	p := Default()
	p.RunHours = []Range{}
	for _, d := range Days {
		if r := p.Ranges()[d]; len(r) != 1 || r[0] != [2]int{0, 1440} {
			t.Fatalf("empty run_hours: %s = %v, want all day", d, r)
		}
	}
	p.RunHours = []Range{{Days: []string{"sun"}, Start: "22:00", End: "02:00"}}
	r := p.Ranges()
	if len(r["sun"]) != 1 || r["sun"][0] != [2]int{1320, 1440} || len(r["mon"]) != 1 || r["mon"][0] != [2]int{0, 120} || len(r["tue"]) != 0 {
		t.Fatalf("overnight ranges: %v", r)
	}
	if NextDay("sun") != "mon" || NextDay("mon") != "tue" {
		t.Fatal("NextDay")
	}
}

func TestAppRules(t *testing.T) {
	// No rules: the field is left out, so existing policies keep their JSON.
	p, err := Parse([]byte(contractExample))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(p.JSON()), "app_rules") {
		t.Fatalf("empty app_rules written: %s", p.JSON())
	}
	if q, err := Parse(edit(t, "app_rules", `{}`)); err != nil || string(q.JSON()) != string(p.JSON()) {
		t.Fatalf("empty app_rules changed the policy: %v %s", err, q.JSON())
	}

	rules := `{"khoj-wiki":{"daily_limit_minutes":30,"run_hours":[{"days":["sun","sat"],"start":"10:00","end":"12:00"}]},` +
		`"org.gnome.Calculator":{"daily_limit_minutes":null},"khoj-books":{}}`
	p, err = Parse(edit(t, "app_rules", rules))
	if err != nil {
		t.Fatal(err)
	}
	w := p.AppRules["khoj-wiki"]
	if w.DailyLimitMinutes == nil || *w.DailyLimitMinutes != 30 || len(w.RunHours) != 1 || strings.Join(w.RunHours[0].Days, ",") != "sat,sun" {
		t.Fatalf("khoj-wiki rule %+v", w)
	}
	if len(p.AppRules) != 1 {
		t.Fatalf("rules that set nothing should be dropped: %+v", p.AppRules)
	}
	q, err := Parse(p.JSON())
	if err != nil || string(q.JSON()) != string(p.JSON()) {
		t.Fatalf("round trip: %v\n%s\n%s", err, p.JSON(), q.JSON())
	}
	if !strings.Contains(string(p.JSON()), `"app_rules":{"khoj-wiki":{"daily_limit_minutes":30,"run_hours":[{"days":["sat","sun"],"start":"10:00","end":"12:00"}]}}`) {
		t.Fatalf("canonical form: %s", p.JSON())
	}

	many := make([]string, MaxAppRules+1)
	for i := range many {
		many[i] = fmt.Sprintf(`"app.n%d":{"daily_limit_minutes":10}`, i)
	}
	for _, tc := range []struct{ name, value, field string }{
		{"browser", `{"khoj-browser":{"daily_limit_minutes":10}}`, "app_rules.khoj-browser"},
		{"bad id", `{"no spaces":{"daily_limit_minutes":10}}`, "app_rules.no spaces"},
		{"limit 0", `{"khoj-wiki":{"daily_limit_minutes":0}}`, "app_rules.khoj-wiki.daily_limit_minutes"},
		{"limit 1441", `{"khoj-wiki":{"daily_limit_minutes":1441}}`, "app_rules.khoj-wiki.daily_limit_minutes"},
		{"bad end", `{"khoj-wiki":{"run_hours":[{"days":["mon"],"start":"10:00","end":"25:00"}]}}`, "app_rules.khoj-wiki.run_hours[0].end"},
		{"no days", `{"khoj-wiki":{"run_hours":[{"days":[],"start":"10:00","end":"11:00"}]}}`, "app_rules.khoj-wiki.run_hours[0].days"},
		{"overlap", `{"khoj-wiki":{"run_hours":[{"days":["mon"],"start":"10:00","end":"12:00"},{"days":["mon"],"start":"11:00","end":"13:00"}]}}`, "app_rules.khoj-wiki.run_hours[1]"},
		{"too many", "{" + strings.Join(many, ",") + "}", "app_rules"},
	} {
		_, err := Parse(edit(t, "app_rules", tc.value))
		var pe *Error
		if !errors.As(err, &pe) || pe.Field != tc.field {
			t.Errorf("%s: got %v, want field %s", tc.name, err, tc.field)
		}
	}
	// Unknown fields in a rule are refused like anywhere else.
	if _, err := Parse(edit(t, "app_rules", `{"khoj-wiki":{"limit":5}}`)); err == nil {
		t.Error("unknown field in a rule accepted")
	}
}

// casesDir holds the policies shared with khoj-policyd (docs/contracts.md,
// "Shared validation cases"): valid/ the dashboard may save and the
// computer takes, invalid/ both refuse.
const casesDir = "../../../docs/policy-cases"

// caseBody returns a case as the dashboard would receive it. Cases written
// for the computer may leave out fields the dashboard requires; those come
// from the default policy, so the case tests only what it sets.
func caseBody(t *testing.T, b []byte) []byte {
	t.Helper()
	if len(b) > MaxPolicyBytes {
		return b
	}
	var m map[string]json.RawMessage
	if err := json.Unmarshal(b, &m); err != nil {
		return b
	}
	var def map[string]json.RawMessage
	if err := json.Unmarshal(Default().JSON(), &def); err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"version", "install_allowed", "run_hours", "daily_limit_minutes", "allowed_apps",
		"blocked_sites", "allowed_sites_only", "safe_search", "exam_mode"} {
		if _, ok := m[k]; !ok {
			m[k] = def[k]
		}
	}
	out, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func TestPolicyCases(t *testing.T) {
	if _, err := os.Stat(casesDir); err != nil {
		t.Skip("no docs/policy-cases in this checkout")
	}
	for _, kind := range []string{"valid", "invalid"} {
		files, err := filepath.Glob(filepath.Join(casesDir, kind, "*.json"))
		if err != nil || len(files) == 0 {
			t.Fatalf("no %s cases: %v", kind, err)
		}
		for _, f := range files {
			b, err := os.ReadFile(f)
			if err != nil {
				t.Fatal(err)
			}
			p, err := Parse(caseBody(t, b))
			switch {
			case kind == "valid" && err != nil:
				t.Errorf("%s/%s: refused: %v", kind, filepath.Base(f), err)
			case kind == "invalid" && err == nil:
				t.Errorf("%s/%s: accepted", kind, filepath.Base(f))
			case kind == "valid":
				// What the dashboard saves parses again unchanged.
				if q, err := Parse(p.JSON()); err != nil || string(q.JSON()) != string(p.JSON()) {
					t.Errorf("%s/%s: round trip: %v", kind, filepath.Base(f), err)
				}
			}
		}
	}
}

func TestNewAppsAndHub(t *testing.T) {
	old, err := Parse([]byte(contractExample))
	if err != nil {
		t.Fatal(err)
	}
	// A policy from before the version-2 apps keeps them allowed.
	for id, want := range map[string]bool{"khoj-books": true, "khoj-practice": true, "khoj-welcome-tour": true, "org.gnome.Calculator": false} {
		if got := old.AppAllowed(id); got != want {
			t.Errorf("old policy: %s allowed %v, want %v", id, got, want)
		}
	}
	if strings.Contains(string(old.JSON()), "allowed_apps_version") || strings.Contains(string(old.JSON()), "hub") {
		t.Errorf("optional fields were added: %s", old.JSON())
	}
	two := 2
	old.AllowedAppsVersion = &two
	old.BlockedApps = []string{"khoj-books"}
	if old.AppAllowed("khoj-practice") || old.AppAllowed("khoj-books") {
		t.Error("version 2 or blocked_apps did not block")
	}
	// The reading coach came in version 3: a version-2 policy that does
	// not list it allows it, unless blocked; a version-3 one does not.
	old.BlockedApps = nil
	if !old.AppAllowed("khoj-reading") {
		t.Error("a version-2 policy blocks the reading coach")
	}
	old.BlockedApps = []string{"khoj-reading"}
	if old.AppAllowed("khoj-reading") {
		t.Error("blocked_apps did not block the reading coach")
	}
	three := 3
	old.AllowedAppsVersion, old.BlockedApps = &three, nil
	if old.AppAllowed("khoj-reading") {
		t.Error("a version-3 policy without the reading coach allows it")
	}
	d := Default()
	if !slices.Contains(d.AllowedApps, "khoj-reading") || *d.AllowedAppsVersion != 3 {
		t.Errorf("default policy: %s", d.JSON())
	}
	for _, id := range KnownApps {
		if !d.AppAllowed(id) {
			t.Errorf("the default policy leaves out %s", id)
		}
	}
	for name, tc := range map[string]struct{ field, value, wantField string }{
		"hub other":       {"hub", `"school"`, "hub"},
		"hub number":      {"hub", `1`, ""},
		"apps version":    {"allowed_apps_version", `1001`, "allowed_apps_version"},
		"blocked browser": {"blocked_apps", `["khoj-browser"]`, "blocked_apps[0]"},
		"blocked twice":   {"blocked_apps", `["khoj-books","khoj-books"]`, "blocked_apps[1]"},
		"blocked bad id":  {"blocked_apps", `["a b"]`, "blocked_apps[0]"},
		"start is end":    {"run_hours", `[{"days":["mon"],"start":"09:00","end":"09:00"}]`, "run_hours[0].end"},
		"midnight both":   {"run_hours", `[{"days":["mon"],"start":"00:00","end":"00:00"}]`, "run_hours[0].end"},
		"channel":         {"update_channel", `"nightly"`, "update_channel"},
		"block feedback":  {"blocked_apps", `["khoj-feedback"]`, "blocked_apps[0]"},
	} {
		_, err := Parse(edit(t, tc.field, tc.value))
		var pe *Error
		if !errors.As(err, &pe) || pe.Field != tc.wantField {
			t.Errorf("%s: got %v, want an error on %q", name, err, tc.wantField)
		}
	}
	for _, h := range []string{"off", "teacher", "on"} {
		p, err := Parse(edit(t, "hub", `"`+h+`"`))
		if err != nil || p.Hub != h || !strings.Contains(string(p.JSON()), `"hub":"`+h+`"`) {
			t.Errorf("hub %s: %v %s", h, err, p.JSON())
		}
	}
	up, err := Parse(edit(t, "health_reports", `true`))
	if err != nil || !up.HealthReports || !strings.Contains(string(up.JSON()), `"health_reports":true`) {
		t.Errorf("health_reports: %v %s", err, up.JSON())
	}
	for _, c := range UpdateChannels {
		q, err := Parse(edit(t, "update_channel", `"`+c+`"`))
		if err != nil || q.UpdateChannel != c {
			t.Errorf("update_channel %s: %v", c, err)
		}
	}
	if strings.Contains(string(old.JSON()), "health_reports") || strings.Contains(string(old.JSON()), "update_") {
		t.Errorf("update fields were added: %s", old.JSON())
	}
	big := `{"version":1,"install_allowed":false,"run_hours":[],"daily_limit_minutes":null,"allowed_apps":["khoj-browser"],` +
		`"blocked_sites":[],"allowed_sites_only":false,"safe_search":true,"exam_mode":false,"exam_sites":["` +
		strings.Repeat("a", MaxPolicyBytes) + `.example"]}`
	if _, err := Parse([]byte(big)); err == nil {
		t.Error("a policy over 64 KiB was accepted")
	}
}
