// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package system

import (
	"context"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// fakeSystemctl puts a systemctl on PATH that logs its arguments.
func fakeSystemctl(t *testing.T) string {
	t.Helper()
	bin := t.TempDir()
	log := filepath.Join(bin, "calls")
	script := "#!/bin/sh\necho \"$*\" >> " + log + "\n"
	if err := os.WriteFile(filepath.Join(bin, "systemctl"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	return log
}

func read(t *testing.T, p string) string {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		return ""
	}
	return string(b)
}

func TestSetSessionKioskOnly(t *testing.T) {
	calls := fakeSystemctl(t)
	root := t.TempDir()
	l := &Linux{Root: root, Log: slog.New(slog.NewTextHandler(io.Discard, nil))}
	ctx := context.Background()
	if err := l.SetSession(ctx, Session{Unit: DesktopUnit, User: "kp-asha", URL: "u", Profile: "asha"}, false); err != nil {
		t.Fatal(err)
	}
	// No desktop in the image: the kiosk runs it, and nothing is written for the desktop.
	if s := read(t, filepath.Join(root, DropInPath(KioskUnit))); !strings.Contains(s, "User=kp-asha") || strings.Contains(s, "[Unit]") {
		t.Fatalf("kiosk drop-in: %q", s)
	}
	if _, err := os.Stat(filepath.Join(root, DropInPath(DesktopUnit))); err == nil {
		t.Fatal("desktop drop-in written without a desktop")
	}
	if c := read(t, calls); c != "daemon-reload\n--no-block restart khoj-kiosk.service\n" {
		t.Fatalf("systemctl calls %q", c)
	}
	// The same session again: nothing happens.
	if err := l.SetSession(ctx, Session{Unit: KioskUnit, User: "kp-asha", URL: "u", Profile: "asha"}, false); err != nil {
		t.Fatal(err)
	}
	if c := read(t, calls); strings.Count(c, "\n") != 2 {
		t.Fatalf("systemctl calls %q", c)
	}
}

func TestSetSessionDesktop(t *testing.T) {
	calls := fakeSystemctl(t)
	root := t.TempDir()
	units := filepath.Join(root, "usr/lib/systemd/system")
	os.MkdirAll(units, 0o755)
	os.WriteFile(filepath.Join(units, DesktopUnit), []byte("[Service]\n"), 0o644)
	l := &Linux{Root: root, Log: slog.New(slog.NewTextHandler(io.Discard, nil))}
	if !l.HasDesktop() {
		t.Fatal("HasDesktop")
	}
	ctx := context.Background()
	if err := l.SetSession(ctx, Session{Unit: DesktopUnit, User: "kp-asha", UID: 1001, URL: "u", Profile: "asha"}, false); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, FlagPath(DesktopUnit))); err != nil {
		t.Fatal("no desktop flag")
	}
	if s := read(t, filepath.Join(root, DropInPath(KioskUnit))); !strings.Contains(s, "ConditionPathExists=/run/khoj/session/khoj-kiosk.service") || strings.Contains(s, "User=") {
		t.Fatalf("idle kiosk drop-in: %q", s)
	}
	// Back to the picker in the kiosk: the desktop flag goes, the kiosk's comes.
	if err := l.SetSession(ctx, Session{Unit: KioskUnit, User: "khoj-greeter", URL: "p"}, false); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, FlagPath(DesktopUnit))); err == nil {
		t.Fatal("desktop flag left")
	}
	if _, err := os.Stat(filepath.Join(root, FlagPath(KioskUnit))); err != nil {
		t.Fatal("no kiosk flag")
	}
	if s := read(t, filepath.Join(root, DropInPath(DesktopUnit))); strings.Contains(s, "User=") {
		t.Fatalf("desktop drop-in still has the user: %q", s)
	}
	want := "daemon-reload\n--no-block restart khoj-desktop.service\ndaemon-reload\n--no-block restart khoj-kiosk.service\n"
	if c := read(t, calls); c != want {
		t.Fatalf("systemctl calls %q", c)
	}
}
