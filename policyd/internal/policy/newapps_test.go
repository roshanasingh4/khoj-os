// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package policy

import (
	"slices"
	"testing"
)

// oldList is a policy as a dashboard that knew only the first five apps
// (or an older khoj-policyd) saved it: no allowed_apps_version.
const oldList = `{"version":1,"allowed_apps":["khoj-browser","khoj-books","khoj-tutor","khoj-coding","khoj-wiki"]}`

var newApps = []string{"khoj-lifeskills", "khoj-skills", "khoj-practice", "khoj-welcome-tour", "khoj-reading"}

func TestOldPolicyAllowsNewApps(t *testing.T) {
	p, err := Parse([]byte(oldList))
	if err != nil {
		t.Fatal(err)
	}
	if p.AllowedAppsVersion != 0 {
		t.Errorf("allowed_apps_version = %d, want it left unset", p.AllowedAppsVersion)
	}
	for _, app := range newApps {
		if ok, why := p.AppAllowed(app); !ok {
			t.Errorf("%s blocked by a policy saved before it shipped (%s)", app, why)
		}
	}
	// What the guardian did choose still holds.
	p, err = Parse([]byte(`{"version":1,"allowed_apps":["khoj-browser","khoj-books"]}`))
	if err != nil {
		t.Fatal(err)
	}
	for _, app := range []string{"khoj-tutor", "khoj-coding", "khoj-wiki", "steam", "org.gnome.Calculator"} {
		if ok, _ := p.AppAllowed(app); ok {
			t.Errorf("%s allowed though left out", app)
		}
	}
	for _, app := range newApps {
		if ok, _ := p.AppAllowed(app); !ok {
			t.Errorf("%s blocked", app)
		}
	}
}

func TestBlockedAppsWin(t *testing.T) {
	p, err := Parse([]byte(`{"version":1,"allowed_apps":["khoj-browser","khoj-books"],
		"blocked_apps":["khoj-practice","khoj-practice","khoj-chess"]}`))
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(p.BlockedApps, []string{"khoj-practice", "khoj-chess"}) {
		t.Errorf("blocked_apps = %v", p.BlockedApps)
	}
	if ok, why := p.AppAllowed("khoj-practice"); ok || why != "not_listed" {
		t.Errorf("blocked practice: %v %q", ok, why)
	}
	if ok, _ := p.AppAllowed("khoj-lifeskills"); !ok {
		t.Error("lifeskills blocked though not named")
	}
}

func TestCurrentVersionFollowsTheList(t *testing.T) {
	p, err := Parse([]byte(`{"version":1,"allowed_apps_version":2,
		"allowed_apps":["khoj-browser","khoj-books","khoj-lifeskills"]}`))
	if err != nil {
		t.Fatal(err)
	}
	for app, want := range map[string]bool{
		"khoj-lifeskills": true, "khoj-skills": false, "khoj-practice": false,
		"khoj-welcome-tour": false, "khoj-tutor": false,
	} {
		if ok, _ := p.AppAllowed(app); ok != want {
			t.Errorf("%s allowed = %v, want %v", app, ok, want)
		}
	}
}

func TestInstalledAppsAfterTheList(t *testing.T) {
	t.Cleanup(func() { SetInstalledApps(nil) })
	SetInstalledApps([]string{"khoj-chess", "khoj-browser", "Bad App"})
	if AppSince("khoj-chess") != AppsVersion+1 || AppSince("khoj-browser") != 1 || AppSince("Bad App") != 0 {
		t.Errorf("since: chess %d browser %d bad %d", AppSince("khoj-chess"), AppSince("khoj-browser"), AppSince("Bad App"))
	}
	p, err := Parse([]byte(`{"version":1,"allowed_apps_version":2,"allowed_apps":["khoj-browser"]}`))
	if err != nil {
		t.Fatal(err)
	}
	if ok, _ := p.AppAllowed("khoj-chess"); !ok {
		t.Error("an app newer than the list is blocked")
	}
	if ok, _ := p.AppAllowed("org.gnome.Calculator"); ok {
		t.Error("an unlisted Flatpak is allowed")
	}
	p.BlockedApps = []string{"khoj-chess"}
	if ok, _ := p.AppAllowed("khoj-chess"); ok {
		t.Error("a blocked app is allowed")
	}
}

func TestBadNewAppsFields(t *testing.T) {
	for name, in := range map[string]string{
		"negative version": `{"version":1,"allowed_apps_version":-1}`,
		"huge version":     `{"version":1,"allowed_apps_version":1001}`,
		"block browser":    `{"version":1,"blocked_apps":["khoj-browser"]}`,
		"bad blocked id":   `{"version":1,"blocked_apps":["Khoj Books"]}`,
	} {
		if _, err := Parse([]byte(in)); err == nil {
			t.Errorf("%s accepted", name)
		}
	}
}

func TestEveryNewAppHasAVersion(t *testing.T) {
	for _, app := range DefaultApps {
		if v := AppSince(app); v < 1 || v > AppsVersion {
			t.Errorf("%s: since %d, want 1..%d", app, v, AppsVersion)
		}
	}
	for app := range appSince {
		if !slices.Contains(DefaultApps, app) {
			t.Errorf("%s has a version but is not in DefaultApps", app)
		}
	}
}

// khoj-reading came in version 3: the dashboard's version-2 policies
// never listed it, so they keep it allowed unless blocked by name.
func TestReadingIsVersion3(t *testing.T) {
	for _, c := range []struct {
		in   string
		want bool
	}{
		{`{"version":1,"allowed_apps_version":2,"allowed_apps":["khoj-browser","khoj-books"]}`, true},
		{`{"version":1,"allowed_apps_version":2,"allowed_apps":["khoj-browser"],"blocked_apps":["khoj-reading"]}`, false},
		{`{"version":1,"allowed_apps_version":3,"allowed_apps":["khoj-browser","khoj-books"]}`, false},
		{`{"version":1,"allowed_apps_version":3,"allowed_apps":["khoj-browser","khoj-reading"]}`, true},
	} {
		p, err := Parse([]byte(c.in))
		if err != nil {
			t.Fatal(err)
		}
		if ok, _ := p.AppAllowed("khoj-reading"); ok != c.want {
			t.Errorf("%s: reading allowed = %v", c.in, ok)
		}
	}
}
