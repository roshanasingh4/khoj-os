// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package enforce

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/roshanasingh4/khoj-os/policyd/internal/policy"
)

func TestHubStoppedWhilePolicyKeepsItOff(t *testing.T) {
	s, rec := newSystem(t)
	ctx := context.Background()
	units := filepath.Join(s.Root, "run/systemd/units")
	if err := os.MkdirAll(units, 0o755); err != nil {
		t.Fatal(err)
	}
	d := desired(policy.Default(), false)
	_ = s.Apply(ctx, d)
	rec.take()

	// Hub off but not running: nothing to do.
	d.HubOff = true
	_ = s.Apply(ctx, d)
	if got := rec.take(); slices.Contains(got, "systemctl stop "+HubUnit) {
		t.Errorf("stopped a hub that was not running: %q", got)
	}
	// Running while it should be off: stopped, and again if it comes back.
	link := filepath.Join(units, "invocation:"+HubUnit)
	if err := os.Symlink("0123abcd", link); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		_ = s.Apply(ctx, d)
		if got := rec.take(); !slices.Contains(got, "systemctl stop "+HubUnit) {
			t.Fatalf("hub not stopped: %q", got)
		}
	}
	// Allowed again: khoj-policyd leaves the hub to khoj-hub-ctl.
	d.HubOff = false
	_ = s.Apply(ctx, d)
	if got := rec.take(); slices.Contains(got, "systemctl stop "+HubUnit) || slices.Contains(got, "systemctl start "+HubUnit) {
		t.Errorf("touched the hub while allowed: %q", got)
	}
}
