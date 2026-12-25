// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package enforce

import (
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/roshanasingh4/khoj-os/policyd/internal/policy"
)

func writeEntries(t *testing.T, entries map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, body := range entries {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// Security review P9: an app that installs a launcher entry is blocked when
// the policy does not allow it, without a change to khoj-policyd.
func TestLauncherEntriesBlockNewApps(t *testing.T) {
	dir := writeEntries(t, map[string]string{
		"khoj-chess.json":      `{"id":"khoj-chess","url":"http://127.0.0.1:8790/","shell_path":"/chess/"}`,
		"khoj-atlas.json":      `{"id":"khoj-atlas","url":"http://127.0.0.1:8730/atlas/"}`,
		"khoj-lifeskills.json": `{"id":"khoj-lifeskills","url":"http://127.0.0.1:8739/","shell_path":"/life-skills/"}`,
		"bad-json.json":        `{`,
		"browser.json":         `{"id":"khoj-browser","url":"http://127.0.0.1:8799/"}`,
		"remote.json":          `{"id":"khoj-remote","url":"https://example.com/"}`,
		"shell.json":           `{"id":"khoj-shell-root","url":"http://127.0.0.1:8730/"}`,
		"policyd.json":         `{"id":"khoj-evil","url":"http://127.0.0.1:8731/"}`,
		"setup.json":           `{"id":"khoj-evil2","url":"http://127.0.0.1:8730/set"}`,
		"shared.json":          `{"id":"khoj-evil3","shell_path":"/shared/x"}`,
		"notes.txt":            `{"id":"khoj-notes","url":"http://127.0.0.1:8791/"}`,
	})
	got := LoadApps(dir, slog.New(slog.NewTextHandler(io.Discard, nil)))
	want := map[string][]string{
		"khoj-chess":      {"http://127.0.0.1:8790", "http://127.0.0.1:8730/chess"},
		"khoj-atlas":      {"http://127.0.0.1:8730/atlas"},
		"khoj-lifeskills": {"http://127.0.0.1:8739", "http://127.0.0.1:8730/life-skills"},
	}
	if len(got) != len(want) {
		t.Errorf("entries %v", got)
	}
	for id, pats := range want {
		if !slices.Equal(got[id], pats) {
			t.Errorf("%s: %v, want %v", id, got[id], pats)
		}
	}

	apps := MergeApps(AppPatterns, got)
	if !slices.Equal(apps["khoj-lifeskills"], AppPatterns["khoj-lifeskills"]) {
		t.Errorf("merge changed a built-in app: %v", apps["khoj-lifeskills"])
	}
	for name, p := range modes() {
		bl := list(t, chromiumPolicy(p, false, apps), "URLBlocklist")
		for _, pat := range []string{"http://127.0.0.1:8790", "http://localhost:8790", "http://[::1]:8790",
			"http://127.0.0.1:8730/chess", "http://127.0.0.1:8730/atlas"} {
			if !slices.Contains(bl, pat) {
				t.Errorf("%s: %s not blocked", name, pat)
			}
		}
		p.AllowedApps = append(p.AllowedApps, "khoj-chess")
		m := chromiumPolicy(p, false, apps)
		if bl := list(t, m, "URLBlocklist"); slices.Contains(bl, "http://127.0.0.1:8790") {
			t.Errorf("%s: allowed app blocked", name)
		}
		if al := list(t, m, "URLAllowlist"); name != "normal" && !slices.Contains(al, "http://127.0.0.1:8790") {
			t.Errorf("%s: allowed app not on the allowlist %v", name, al)
		}
	}
	if got := LoadApps(filepath.Join(t.TempDir(), "none"), nil); len(got) != 0 {
		t.Errorf("missing dir: %v", got)
	}
}

// The entries the apps in this repository install all load.
func TestRepositoryLauncherEntries(t *testing.T) {
	files, _ := filepath.Glob("../../../apps/*/launcher/*.json")
	if len(files) == 0 {
		t.Skip("no launcher entries in the checkout")
	}
	dir := t.TempDir()
	for _, f := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, filepath.Base(f)), data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	got := LoadApps(dir, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if len(got) != len(files) {
		t.Errorf("%d of %d entries loaded: %v", len(got), len(files), got)
	}
	def := policy.Default()
	for id := range got {
		if ok, _ := def.AppAllowed(id); !ok {
			t.Errorf("%s is installed but not in the default allowed_apps, so a new computer blocks it", id)
		}
	}
}
