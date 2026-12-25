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

// Hub "on": khoj-hub-ctl, which starts on demand, is started so it can
// turn the hub on; not while it runs, at most once a minute while it does
// not, and never for "teacher", "off" or exam mode.
func TestHubCtlStartedWhenPolicySaysOn(t *testing.T) {
	s, rec := newSystem(t)
	ctx := context.Background()
	units := filepath.Join(s.Root, "run/systemd/units")
	if err := os.MkdirAll(units, 0o755); err != nil {
		t.Fatal(err)
	}
	start := "systemctl start --no-block " + HubCtlUnit
	d := desired(policy.Default(), false)
	_ = s.Apply(ctx, d)
	if got := rec.take(); slices.Contains(got, start) {
		t.Fatalf("started for teacher: %q", got)
	}
	d.HubOn = true
	_ = s.Apply(ctx, d)
	if got := rec.take(); !slices.Contains(got, start) {
		t.Fatalf("not started for on: %q", got)
	}
	// Not again within a minute while it starts.
	_ = s.Apply(ctx, d)
	if got := rec.take(); slices.Contains(got, start) {
		t.Errorf("started twice: %q", got)
	}
	// Running: left alone, even after the retry time.
	if err := os.Symlink("0123abcd", filepath.Join(units, "invocation:"+HubCtlUnit)); err != nil {
		t.Fatal(err)
	}
	s.hubCtlStarted = s.hubCtlStarted.Add(-2 * HubCtlRetry)
	_ = s.Apply(ctx, d)
	if got := rec.take(); slices.Contains(got, start) {
		t.Errorf("started while running: %q", got)
	}
	// Stopped again later: started again.
	_ = os.Remove(filepath.Join(units, "invocation:"+HubCtlUnit))
	_ = s.Apply(ctx, d)
	if got := rec.take(); !slices.Contains(got, start) {
		t.Errorf("not restarted: %q", got)
	}
	// Off (exam mode sets HubOff too) wins over on.
	d.HubOff = true
	s.hubCtlStarted = s.hubCtlStarted.Add(-2 * HubCtlRetry)
	_ = s.Apply(ctx, d)
	if got := rec.take(); slices.Contains(got, start) {
		t.Errorf("started while off: %q", got)
	}
	// Back to on after off: started at once.
	d.HubOff = false
	_ = os.Remove(filepath.Join(units, "invocation:"+HubCtlUnit))
	_ = s.Apply(ctx, d)
	if got := rec.take(); !slices.Contains(got, start) {
		t.Errorf("not started after off: %q", got)
	}
}
