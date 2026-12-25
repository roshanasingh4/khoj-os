// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package web

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestImpactOptIn(t *testing.T) {
	dir := t.TempDir()
	www := filepath.Join(dir, "www")
	os.Mkdir(www, 0o755)
	os.WriteFile(filepath.Join(www, "index.html"), []byte("<!doctype html><title>impact</title>"), 0o644)
	impact := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/api/impact/v1/reports" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`[]`))
	}))
	defer impact.Close()
	cfgPath := filepath.Join(dir, "impact.json")
	e := newEnv(t, func(c *Config) { c.ImpactConfig, c.ImpactWWW, c.ImpactURL = cfgPath, www, impact.URL })
	f := e.fixture("North School")

	admin := e.browser()
	admin.login(f.emails["admin"])
	// Off by default; the page shows the guardian notice first.
	if _, body := admin.get("/school"); !strings.Contains(body, "Measuring learning at our school") || !strings.Contains(body, "हमारे स्कूल में सीखने का आकलन") {
		t.Fatal("guardian notice missing")
	}
	if _, err := os.Stat(cfgPath); err == nil {
		t.Fatal("opted in by default")
	}
	// Not without the notice ticked.
	if code, _ := admin.post("/school/impact", url.Values{"by": {"head"}}); code != 400 {
		t.Fatalf("without the notice: %d", code)
	}
	if code, _ := admin.post("/school/impact", url.Values{"by": {"head"}, "notice": {ImpactNotice}}); code != 303 {
		t.Fatalf("opt in: %d", code)
	}
	b, err := os.ReadFile(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	var file impactFile
	if err := json.Unmarshal(b, &file); err != nil || file.OptIn.By != "Head teacher" || file.OptIn.Notice != ImpactNotice || file.K != 10 ||
		file.School.Name != "North School" || file.OptIn.At != "2026-12-23" {
		t.Fatalf("impact.json: %v %s", err, b)
	}
	if strings.Contains(string(b), "@") {
		t.Fatal("a person in impact.json")
	}
	// The head teacher sees the page and the proxied API; a teacher does not.
	head := e.browser()
	head.login(f.emails["head"])
	if code, body := head.get("/impact/"); code != 200 || !strings.Contains(body, "<title>impact</title>") {
		t.Fatalf("impact page: %d", code)
	}
	if code, body := head.get("/api/impact/v1/reports"); code != 200 || body != "[]" {
		t.Fatalf("impact API: %d %q", code, body)
	}
	if code, _ := head.get("/impact/../impact.json"); code == 200 {
		t.Fatal("path escape")
	}
	teacher := e.browser()
	teacher.login(f.emails["teacher"])
	if code, _ := teacher.get("/impact/"); code != 404 {
		t.Fatalf("teacher: %d", code)
	}
	// Only the admin decides.
	if code, _ := head.post("/school/impact", url.Values{"action": {"off"}}); code != 404 {
		t.Fatalf("head teacher turned it off: %d", code)
	}
	if code, _ := admin.post("/school/impact", url.Values{"action": {"off"}}); code != 303 {
		t.Fatalf("opt out: %d", code)
	}
	if _, err := os.Stat(cfgPath); err == nil {
		t.Fatal("impact.json still there")
	}
}
