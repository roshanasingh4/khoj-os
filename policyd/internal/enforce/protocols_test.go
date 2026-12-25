// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package enforce

import (
	"slices"
	"strings"
	"testing"
)

// khoj:// links open without a prompt from local Khoj pages only.
func TestKhojProtocolFromLocalOriginsOnly(t *testing.T) {
	apps := MergeApps(AppPatterns, map[string][]string{
		"khoj-chess": {"http://127.0.0.1:8790"},
		"evil":       {"https://example.com", "http://localhost:8791", "http://10.0.0.5:8750"},
	})
	for name, p := range modes() {
		for _, locked := range []bool{false, true} {
			m := chromiumPolicy(p, locked, apps)
			rules, ok := m["AutoLaunchProtocolsFromOrigins"].([]map[string]any)
			if !ok || len(rules) != 1 || rules[0]["protocol"] != "khoj" {
				t.Fatalf("%s: %#v", name, m["AutoLaunchProtocolsFromOrigins"])
			}
			origins, _ := rules[0]["allowed_origins"].([]string)
			for _, want := range []string{"http://127.0.0.1:8730", "http://127.0.0.1:8733", "http://127.0.0.1:8739",
				"http://127.0.0.1:8741", "http://127.0.0.1:8749", "http://127.0.0.1:8790"} {
				if !slices.Contains(origins, want) {
					t.Errorf("%s: %s missing from %v", name, want, origins)
				}
			}
			for _, o := range origins {
				if !strings.HasPrefix(o, "http://127.0.0.1:") || strings.Count(o, "/") != 2 || o == "http://127.0.0.1:" {
					t.Errorf("%s: origin %q is not a local Khoj origin", name, o)
				}
			}
		}
	}
}

// fleet/'s report pages are Khoj's own pages, and may open khoj:// links.
func TestFleetPages(t *testing.T) {
	for name, p := range modes() {
		m := ChromiumPolicy(p, false)
		al := list(t, m, "URLAllowlist")
		origins := m["AutoLaunchProtocolsFromOrigins"].([]map[string]any)[0]["allowed_origins"].([]string)
		for _, f := range FleetPages {
			if name != "normal" && !slices.Contains(al, f) {
				t.Errorf("%s: %s not on the allowlist", name, f)
			}
			if !slices.Contains(origins, f) {
				t.Errorf("%s: %s may not open khoj:// links", name, f)
			}
		}
	}
}
