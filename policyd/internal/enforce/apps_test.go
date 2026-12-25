// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package enforce

import (
	"slices"
	"testing"

	"github.com/roshanasingh4/khoj-os/policyd/internal/policy"
)

// The life skills and typing apps are known apps: their ports are blocked
// when the policy leaves them out, and open (also where everything else is
// blocked) when it lists them.
func TestNewAppsBlockedUnlessAllowed(t *testing.T) {
	ports := map[string][]string{
		"khoj-lifeskills": {"http://127.0.0.1:8739", "http://localhost:8739", "http://[::1]:8739",
			"http://127.0.0.1:8730/life-skills", "http://localhost:8730/life-skills"},
		"khoj-skills": {"http://127.0.0.1:8741", "http://localhost:8741", "http://localhost.:8741", "http://[::1]:8741"},
	}
	for name, p := range modes() {
		p.AllowedApps = []string{"khoj-browser", "khoj-books"}
		bl, al := list(t, ChromiumPolicy(p, false), "URLBlocklist"), list(t, ChromiumPolicy(p, false), "URLAllowlist")
		for app, pats := range ports {
			for _, pat := range pats {
				if !slices.Contains(bl, pat) || slices.Contains(al, pat) {
					t.Errorf("%s: %s (%s) not blocked", name, pat, app)
				}
			}
		}
		p.AllowedApps = []string{"khoj-browser", "khoj-lifeskills", "khoj-skills"}
		bl, al = list(t, ChromiumPolicy(p, false), "URLBlocklist"), list(t, ChromiumPolicy(p, false), "URLAllowlist")
		for app, pats := range ports {
			for _, pat := range pats {
				if slices.Contains(bl, pat) {
					t.Errorf("%s: allowed %s blocked at %s", name, app, pat)
				}
			}
		}
		if name != "normal" {
			for _, want := range []string{"http://127.0.0.1:8739", "http://127.0.0.1:8741"} {
				if !slices.Contains(al, want) {
					t.Errorf("%s: %s not on the allowlist %v", name, want, al)
				}
			}
		}
	}
}

func TestDefaultPolicyAllowsNewApps(t *testing.T) {
	p := policy.Default()
	for _, app := range []string{"khoj-lifeskills", "khoj-skills"} {
		if ok, _ := p.AppAllowed(app); !ok {
			t.Errorf("%s not allowed by default", app)
		}
	}
	bl := list(t, ChromiumPolicy(p, false), "URLBlocklist")
	for _, pat := range []string{"http://127.0.0.1:8739", "http://127.0.0.1:8741"} {
		if slices.Contains(bl, pat) {
			t.Errorf("default policy blocks %s", pat)
		}
	}
}

// khoj-profiles (the picker and the Parent corner) is one of Khoj's own
// pages, like the hub's teacher view.
func TestProfilesPagesAreKhojPages(t *testing.T) {
	for name, p := range modes() {
		if name == "normal" {
			continue
		}
		if al := list(t, ChromiumPolicy(p, false), "URLAllowlist"); !slices.Contains(al, ProfilesPages) {
			t.Errorf("%s: allowlist %v lacks %s", name, al, ProfilesPages)
		}
	}
	if al := list(t, ChromiumPolicy(policy.Default(), true), "URLAllowlist"); slices.Contains(al, ProfilesPages) {
		t.Errorf("time over: profiles pages open: %v", al)
	}
}
