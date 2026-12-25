// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package daemon

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/roshanasingh4/khoj-os/policyd/internal/policy"
)

func examBody(active bool) map[string]any {
	return map[string]any{
		"active": active, "exam_id": "maths-7b", "start_url": "http://127.0.0.1:8760/",
		"sites": []string{"exam.example"}, "apps": []string{"khoj-books", "khoj-tutor"},
		"printing": false, "screenshots": false, "clipboard": false, "usb_storage": false, "downloads": false,
	}
}

func strs(v any) []string {
	var out []string
	switch l := v.(type) {
	case []string:
		return l
	case []any:
		for _, x := range l {
			s, _ := x.(string)
			out = append(out, s)
		}
	}
	return out
}

func TestExamFromAgent(t *testing.T) {
	e := newEnv(t)
	e.onboard()
	// Friday 10:00 is outside these hours: the computer is not allowed now.
	e.want(e.putPolicy(map[string]any{"run_hours": []map[string]any{{"days": []string{"mon"}, "start": "06:00", "end": "07:00"}}}), 200, "")
	e.d.Tick(context.Background())
	if r := e.state(); r.body["now_allowed"] != false {
		t.Fatalf("before the exam: %s", r.raw)
	}

	e.want(e.do("POST", "/v1/exam", examBody(true)), 403, "admin_only")
	bad := examBody(true)
	bad["start_url"] = "file:///etc/passwd"
	e.want(e.call(e.admin, "POST", "/v1/exam", bad), 400, "bad_exam")

	r := e.call(e.admin, "POST", "/v1/exam", examBody(true))
	e.want(r, 200, "")
	ex := r.body["exam"].(map[string]any)
	if ex["active"] != true || ex["exam_id"] != "maths-7b" || ex["applied_at"] == "" {
		t.Fatalf("answer: %s", r.raw)
	}
	d, _ := e.fake.Last()
	b := d.Browser
	block, allow := strs(b["URLBlocklist"]), strs(b["URLAllowlist"])
	// Everything, https too, is blocked but the exam page, its sites and its
	// apps' pages; the tutor stays off even when listed.
	for _, want := range []string{"*", "http://127.0.0.1:8730/ask", "http://127.0.0.1:8734"} {
		if !slices.Contains(block, want) {
			t.Errorf("blocklist misses %s: %v", want, block)
		}
	}
	for _, want := range []string{"http://127.0.0.1:8760", "http://localhost:8760", "http://127.0.0.1:8730", ".exam.example"} {
		if !slices.Contains(allow, want) {
			t.Errorf("allowlist misses %s: %v", want, allow)
		}
	}
	for _, not := range []string{"http://127.0.0.1:8736", "http://127.0.0.1:8740", "ncert.nic.in"} {
		if slices.Contains(allow, not) {
			t.Errorf("allowlist has %s during the exam", not)
		}
	}
	if b["DownloadRestrictions"] != 3 || b["PrintingEnabled"] != false || b["DisableScreenshots"] != true || b["DefaultClipboardSetting"] != 2 {
		t.Errorf("exam settings: %v", b)
	}
	if d.Blocked {
		t.Error("a time limit blocked the exam")
	}
	if r := e.state(); r.body["now_allowed"] != true {
		t.Errorf("state during the exam: %s", r.raw)
	}
	for app, want := range map[string]any{"khoj-books": true, "khoj-tutor": false, "khoj-wiki": false} {
		if r := e.do("GET", "/v1/apps/allowed?app="+app, nil); r.body["allowed"] != want {
			t.Errorf("%s: %s", app, r.raw)
		}
	}
	// The device policy itself is unchanged.
	if r := e.state(); r.body["policy"].(map[string]any)["exam_mode"] != false {
		t.Errorf("exam stored in the policy: %s", r.raw)
	}

	// Ended by the agent.
	e.want(e.call(e.admin, "POST", "/v1/exam", examBody(false)), 200, "")
	if d, _ := e.fake.Last(); !d.Blocked {
		t.Error("after the exam the run hours apply again")
	}

	// Not sent again: it ends by itself.
	e.want(e.call(e.admin, "POST", "/v1/exam", examBody(true)), 200, "")
	e.clock.Advance(ExamKeep)
	e.d.Tick(context.Background())
	if d, _ := e.fake.Last(); !d.Blocked || slices.Contains(strs(d.Browser["URLAllowlist"]), "http://127.0.0.1:8760") {
		t.Error("an exam not sent again stayed on")
	}
}

func TestStoreAppsAllowedUnlessBlocked(t *testing.T) {
	dir := t.TempDir()
	oldCat, oldDir := StoreCatalogPath, FlatpakAppDir
	StoreCatalogPath, FlatpakAppDir = filepath.Join(dir, "catalog.json"), filepath.Join(dir, "app")
	t.Cleanup(func() { StoreCatalogPath, FlatpakAppDir = oldCat, oldDir; policy.SetStoreApps(nil) })
	os.WriteFile(StoreCatalogPath, []byte(`{"version":2,"apps":[{"id":"org.kde.kalzium"},{"id":"org.gnome.Chess"}]}`), 0o644)
	os.MkdirAll(filepath.Join(FlatpakAppDir, "org.kde.kalzium", "current"), 0o755)
	// Installed but not from the catalog: not the store's.
	os.MkdirAll(filepath.Join(FlatpakAppDir, "com.example.Game", "current"), 0o755)

	e := newEnv(t)
	e.onboard()
	e.d.Tick(context.Background())
	for app, want := range map[string]any{"org.kde.kalzium": true, "org.gnome.Chess": false, "com.example.Game": false} {
		if r := e.do("GET", "/v1/apps/allowed?app="+app, nil); r.body["allowed"] != want {
			t.Errorf("%s: %s", app, r.raw)
		}
	}
	e.want(e.putPolicy(map[string]any{"blocked_apps": []string{"org.kde.kalzium"}}), 200, "")
	if r := e.do("GET", "/v1/apps/allowed?app=org.kde.kalzium", nil); r.body["allowed"] != false || r.body["reason"] != "not_listed" {
		t.Errorf("blocked by the parent: %s", r.raw)
	}
	e.want(e.putPolicy(map[string]any{"exam_mode": true}), 200, "")
	if r := e.do("GET", "/v1/apps/allowed?app=org.kde.kalzium", nil); r.body["allowed"] != false || r.body["reason"] != "exam_mode" {
		t.Errorf("exam mode: %s", r.raw)
	}

	// Installed later: seen within a minute.
	os.MkdirAll(filepath.Join(FlatpakAppDir, "org.gnome.Chess", "current"), 0o755)
	e.want(e.putPolicy(map[string]any{}), 200, "")
	e.d.storeApps.mu.Lock()
	e.d.storeApps.at = time.Now().Add(-storeEvery)
	e.d.storeApps.mu.Unlock()
	e.d.Tick(context.Background())
	if r := e.do("GET", "/v1/apps/allowed?app=org.gnome.Chess", nil); r.body["allowed"] != true {
		t.Errorf("newly installed: %s", r.raw)
	}
}
