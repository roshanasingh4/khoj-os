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
