// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package enforce

import (
	"slices"
	"testing"
)

// The NCERT books download and its fallback need ncert.nic.in open in
// normal and allowed-sites-only mode, even over blocked_sites; exam mode and
// the time-over lock still block it.
func TestBookSourcesOpen(t *testing.T) {
	for name, p := range modes() {
		p.BlockedSites = []string{"ncert.nic.in"}
		for _, locked := range []bool{false, true} {
			al := list(t, ChromiumPolicy(p, locked), "URLAllowlist")
			want := name != "exam" && !locked
			for _, s := range []string{"ncert.nic.in", "www.ncert.nic.in"} {
				if slices.Contains(al, s) != want {
					t.Errorf("%s (locked %v): %s on the allowlist = %v, want %v", name, locked, s, !want, want)
				}
			}
		}
	}
}

// Read-aloud (8738) is open in every mode; khoj-beta (8756) where only
// listed sites open and in normal mode, not in exam mode.
func TestReadAloudAndBetaPages(t *testing.T) {
	for name, p := range modes() {
		al := list(t, ChromiumPolicy(p, false), "URLAllowlist")
		bl := list(t, ChromiumPolicy(p, false), "URLBlocklist")
		if slices.Contains(bl, ReadAloudPages) || slices.Contains(bl, BetaPages) {
			t.Errorf("%s: blocked %v", name, bl)
		}
		if name != "normal" && !slices.Contains(al, ReadAloudPages) {
			t.Errorf("%s: read-aloud not on the allowlist", name)
		}
		// Normal mode closes every local port it does not list (P9), so
		// it lists khoj-beta too.
		if got := slices.Contains(al, BetaPages); got != (name == "allowed only" || name == "normal") {
			t.Errorf("%s: beta pages on the allowlist = %v", name, got)
		}
	}
}
