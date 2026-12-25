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
		"khoj-skills":  {"http://127.0.0.1:8741", "http://localhost:8741", "http://localhost.:8741", "http://[::1]:8741"},
		"khoj-reading": {"http://127.0.0.1:8749", "http://localhost:8749", "http://[::1]:8749"},
	}
	for name, p := range modes() {
		// Chosen from the current list: left out means blocked.
		p.AllowedAppsVersion = policy.AppsVersion
		p.AllowedApps = []string{"khoj-browser", "khoj-books"}
		bl, al := list(t, ChromiumPolicy(p, false), "URLBlocklist"), list(t, ChromiumPolicy(p, false), "URLAllowlist")
		for app, pats := range ports {
			for _, pat := range pats {
				if !slices.Contains(bl, pat) || slices.Contains(al, pat) {
					t.Errorf("%s: %s (%s) not blocked", name, pat, app)
				}
			}
		}
		// Saved before these apps shipped: they stay open, unless the
		// guardian blocked one by name.
		p.AllowedAppsVersion = 0
		p.BlockedApps = []string{"khoj-skills"}
		bl, al = list(t, ChromiumPolicy(p, false), "URLBlocklist"), list(t, ChromiumPolicy(p, false), "URLAllowlist")
		for app, pats := range ports {
			for _, pat := range pats {
				if got := slices.Contains(bl, pat); got != (app == "khoj-skills") {
					t.Errorf("%s, old policy: %s (%s) blocked = %v", name, pat, app, got)
				}
			}
		}
		if name != "normal" && !slices.Contains(al, "http://127.0.0.1:8739") {
			t.Errorf("%s, old policy: life skills not on the allowlist %v", name, al)
		}
		p.BlockedApps = nil
		p.AllowedAppsVersion = policy.AppsVersion
		p.AllowedApps = []string{"khoj-browser", "khoj-lifeskills", "khoj-skills", "khoj-reading"}
		bl, al = list(t, ChromiumPolicy(p, false), "URLBlocklist"), list(t, ChromiumPolicy(p, false), "URLAllowlist")
		for app, pats := range ports {
			for _, pat := range pats {
				if slices.Contains(bl, pat) {
					t.Errorf("%s: allowed %s blocked at %s", name, app, pat)
				}
			}
		}
		if name != "normal" {
			for _, want := range []string{"http://127.0.0.1:8739", "http://127.0.0.1:8741", "http://127.0.0.1:8749"} {
				if !slices.Contains(al, want) {
					t.Errorf("%s: %s not on the allowlist %v", name, want, al)
				}
			}
		}
	}
}

func TestDefaultPolicyAllowsNewApps(t *testing.T) {
	p := policy.Default()
	for _, app := range []string{"khoj-lifeskills", "khoj-skills", "khoj-reading"} {
		if ok, _ := p.AppAllowed(app); !ok {
			t.Errorf("%s not allowed by default", app)
		}
	}
	bl := list(t, ChromiumPolicy(p, false), "URLBlocklist")
	for _, pat := range []string{"http://127.0.0.1:8739", "http://127.0.0.1:8741", "http://127.0.0.1:8749"} {
		if slices.Contains(bl, pat) {
			t.Errorf("default policy blocks %s", pat)
		}
	}
}

// The reading coach gets the microphone without a prompt while it is
// allowed, and not when it is left out or the computer's time is over.
func TestReadingCoachMicrophone(t *testing.T) {
	p := policy.Default()
	if mic := list(t, ChromiumPolicy(p, false), "AudioCaptureAllowedUrls"); !slices.Contains(mic, "http://127.0.0.1:8749") ||
		!slices.Contains(mic, "http://localhost:8749") {
		t.Errorf("default policy: microphone list %v", mic)
	}
	if _, ok := ChromiumPolicy(p, true)["AudioCaptureAllowedUrls"]; ok {
		t.Error("time over: the microphone is still allowed")
	}
	// Left out of a list chosen from the current known apps (an older
	// list keeps the coach allowed).
	p.AllowedAppsVersion = policy.AppsVersion
	p.AllowedApps = []string{"khoj-browser", "khoj-books"}
	if _, ok := ChromiumPolicy(p, false)["AudioCaptureAllowedUrls"]; ok {
		t.Error("coach not allowed: the microphone is still allowed")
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
