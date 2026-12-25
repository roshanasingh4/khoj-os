// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package enforce

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

// The desktop session counts as the student session like the kiosk, and so
// do per-user instances of either.
func TestDesktopSessionIsASession(t *testing.T) {
	for _, unit := range []string{KioskUnit, DesktopUnit, "khoj-desktop@kp-asha.service", "khoj-kiosk@kp-ravi.service"} {
		s, rec := newSystem(t)
		units := filepath.Join(s.Root, "run/systemd/units")
		if err := os.MkdirAll(units, 0o755); err != nil {
			t.Fatal(err)
		}
		ctx := context.Background()
		if err := os.Symlink("0123abcd", filepath.Join(units, "invocation:khoj-web.service")); err != nil {
			t.Fatal(err)
		}
		if s.SessionActive(ctx) {
			t.Fatalf("%s: active with no session running", unit)
		}
		if err := os.Symlink("0123abcd", filepath.Join(units, "invocation:"+unit)); err != nil {
			t.Fatal(err)
		}
		if !s.SessionActive(ctx) {
			t.Errorf("%s: not counted as the session", unit)
		}
		if got := rec.take(); len(got) != 0 {
			t.Errorf("ran %q", got)
		}
	}
}
