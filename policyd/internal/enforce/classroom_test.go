// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package enforce

import (
	"context"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/roshanasingh4/khoj-os/policyd/internal/policy"
)

func TestClassroomPortsInSchoolModeOnly(t *testing.T) {
	s, rec := newSystem(t)
	ctx := context.Background()
	load := "nft -f " + filepath.Join(s.Root, ClassroomNftPath)
	d := desired(policy.Default(), false)
	_ = s.Apply(ctx, d)
	if got := rec.take(); !slices.Contains(got, load) {
		t.Fatalf("not loaded: %q", got)
	}
	home := readFile(t, s, ClassroomNftPath)
	if !strings.Contains(home, "tcp dport { 8743, 8744 } drop") || strings.Contains(home, "accept\n\t\tip") ||
		strings.Contains(home, "5353") || !strings.Contains(home, "iifname \"lo\" accept") {
		t.Errorf("home rules:\n%s", home)
	}

	d.School = true
	_ = s.Apply(ctx, d)
	if got := rec.take(); !slices.Equal(got, []string{load}) {
		t.Errorf("school: ran %q", got)
	}
	school := readFile(t, s, ClassroomNftPath)
	for _, want := range []string{
		"ip saddr { 10.0.0.0/8, 172.16.0.0/12, 192.168.0.0/16, 169.254.0.0/16 } tcp dport { 8743, 8744 } accept",
		"ip6 saddr { fe80::/10, fc00::/7 } tcp dport { 8743, 8744 } accept",
		"ip saddr { 10.0.0.0/8, 172.16.0.0/12, 192.168.0.0/16, 169.254.0.0/16 } udp dport 5353 accept",
		"tcp dport { 8743, 8744 } drop",
		"udp dport 5353 drop",
		"type filter hook input priority 0; policy accept;",
	} {
		if !strings.Contains(school, want) {
			t.Errorf("school rules lack %q:\n%s", want, school)
		}
	}
	// The accepts come before the drops.
	if strings.Index(school, "accept\n\t\tip6 saddr") > strings.Index(school, "} drop") {
		t.Errorf("order:\n%s", school)
	}
	_ = s.Apply(ctx, d)
	if got := rec.take(); len(got) != 0 {
		t.Errorf("unchanged: ran %q", got)
	}
}
