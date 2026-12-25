// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package daemon

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/roshanasingh4/khoj-os/policyd/internal/pin"
)

func useUpdateStatus(t *testing.T, body string) {
	t.Helper()
	old := UpdateStatusPath
	UpdateStatusPath = filepath.Join(t.TempDir(), "status.json")
	t.Cleanup(func() { UpdateStatusPath = old })
	if body != "" {
		if err := os.WriteFile(UpdateStatusPath, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func TestUpdateSettings(t *testing.T) {
	useUpdateStatus(t, "")
	e := newEnv(t)
	e.onboard()
	r := e.do("GET", "/v1/update", nil)
	e.want(r, 200, "")
	if r.body["channel"] != "stable" || r.body["paused"] != false || r.body["night_only"] != false || r.body["status"] != nil {
		t.Errorf("default %s", r.raw)
	}
	put := func(body map[string]any) result { return e.do("PUT", "/v1/update", body) }
	e.want(put(map[string]any{"channel": "beta"}), 401, "pin_required")
	e.want(put(map[string]any{"guardian_pin": "9999", "channel": "beta"}), 403, "pin_wrong")
	e.want(put(map[string]any{"guardian_pin": testPIN, "channel": "nightly"}), 400, "invalid_update")
	e.want(put(map[string]any{"guardian_pin": testPIN, "channel": ""}), 400, "invalid_update")
	e.want(put(map[string]any{"guardian_pin": testPIN, "paused": "yes"}), 400, "invalid_update")
	e.want(put(map[string]any{"guardian_pin": testPIN, "ring": 2}), 400, "invalid_update")
	r = put(map[string]any{"guardian_pin": testPIN, "channel": "dev", "night_only": true})
	e.want(r, 200, "")
	if r.body["channel"] != "canary" || r.body["night_only"] != true || r.body["paused"] != false {
		t.Errorf("after put %s", r.raw)
	}
	// khoj-update reads them in /v1/state's policy.
	st := e.call(e.admin, "GET", "/v1/state", nil)
	pol, _ := st.body["policy"].(map[string]any)
	if pol["update_channel"] != "canary" || pol["update_night_only"] != true || pol["updates_paused"] != false || pol["health_reports"] != false {
		t.Errorf("state policy %v", pol)
	}
	e.want(e.do("POST", "/v1/update", map[string]any{}), 405, "method_not_allowed")

	useUpdateStatus(t, `{"state":"staged","channel":"canary","checked_at":null}`)
	if r := e.do("GET", "/v1/update", nil); !strings.Contains(r.raw, `"status":{"state":"staged","channel":"canary","checked_at":null}`) {
		t.Errorf("status %s", r.raw)
	}
	useUpdateStatus(t, `not json`)
	if r := e.do("GET", "/v1/update", nil); r.body["status"] != nil {
		t.Errorf("bad status passed on: %s", r.raw)
	}
}

func TestUpdateNeedsAdminPINInSchool(t *testing.T) {
	useUpdateStatus(t, "")
	e := newEnv(t)
	e.onboard()
	h, err := pin.Hash("731946")
	if err != nil {
		t.Fatal(err)
	}
	e.d.mu.Lock()
	e.d.st.Mode = "school"
	e.d.st.AdminPINHash = h
	e.d.mu.Unlock()
	put := func(p string) result {
		return e.do("PUT", "/v1/update", map[string]any{"guardian_pin": p, "channel": "beta"})
	}
	e.want(put(testPIN), 403, "pin_wrong")
	r := put("731946")
	e.want(r, 200, "")
	if r.body["channel"] != "beta" {
		t.Errorf("school %s", r.raw)
	}
	// The admin socket needs no PIN.
	e.want(e.call(e.admin, "PUT", "/v1/update", map[string]any{"channel": "stable"}), 200, "")
}

func TestUpdateLinkedIsTheDashboards(t *testing.T) {
	useUpdateStatus(t, "")
	e := newEnv(t)
	e.onboard()
	e.d.mu.Lock()
	e.d.st.Linked = true
	e.d.mu.Unlock()
	e.want(e.do("PUT", "/v1/update", map[string]any{"guardian_pin": testPIN, "channel": "beta"}), 409, "linked")
}

func TestHealthReportsField(t *testing.T) {
	e := newEnv(t)
	e.onboard()
	e.want(e.putPolicy(map[string]any{"health_reports": true, "update_channel": "beta"}), 200, "")
	st := e.call(e.admin, "GET", "/v1/state", nil)
	pol, _ := st.body["policy"].(map[string]any)
	if pol["health_reports"] != true || pol["update_channel"] != "beta" {
		t.Errorf("policy %v", pol)
	}
	e.want(e.putPolicy(map[string]any{"update_channel": "nightly"}), 400, "bad_policy")
}

func TestUpdateCheck(t *testing.T) {
	e := newEnv(t)
	e.onboard()
	r := e.do("POST", "/v1/update/check", map[string]any{})
	e.want(r, 202, "")
	if r.body["started"] != true || e.fake.Updates() != 1 {
		t.Fatalf("check: %s, %d", r.raw, e.fake.Updates())
	}
	e.want(e.do("POST", "/v1/update/check", map[string]any{}), 429, "rate_limited")
	e.clock.Advance(UpdateCheckGap)
	e.want(e.do("POST", "/v1/update/check", map[string]any{}), 202, "")
	e.want(e.putPolicy(map[string]any{"updates_paused": true}), 200, "")
	e.clock.Advance(UpdateCheckGap)
	e.want(e.do("POST", "/v1/update/check", map[string]any{}), 409, "updates_paused")
	if e.fake.Updates() != 2 {
		t.Errorf("checks %d", e.fake.Updates())
	}
}

// The last check's time and result come from status.json, checked.
func TestUpdateLastCheck(t *testing.T) {
	useUpdateStatus(t, "")
	e := newEnv(t)
	e.onboard()
	if r := e.do("GET", "/v1/update", nil); r.body["checked_at"] != nil || r.body["check_result"] != nil {
		t.Errorf("no status: %s", r.raw)
	}
	useUpdateStatus(t, `{"state":"idle","checked_at":"2026-12-25T15:40:00+05:30","check_result":"up_to_date"}`)
	r := e.do("GET", "/v1/update", nil)
	if r.body["checked_at"] != "2026-12-25T10:10:00Z" || r.body["check_result"] != "up_to_date" {
		t.Errorf("last check %s", r.raw)
	}
	useUpdateStatus(t, `{"state":"idle","checked_at":"yesterday","check_result":"<b>"}`)
	if r := e.do("GET", "/v1/update", nil); r.body["checked_at"] != nil || r.body["check_result"] != nil {
		t.Errorf("bad values passed on: %s", r.raw)
	}
}

// updateDashboard takes update reports; strict refuses checked_at as the
// parent dashboard does today.
type updateDashboard struct {
	mu      sync.Mutex
	strict  bool
	reports []map[string]any
}

func (u *updateDashboard) serve(w http.ResponseWriter, r *http.Request) {
	u.mu.Lock()
	defer u.mu.Unlock()
	switch r.URL.Path {
	case "/api/devices/policy":
		w.Header().Set("ETag", `"p"`)
		_, _ = io.WriteString(w, `{"version":1}`)
	case "/api/devices/update-status", "/api/school/v1/devices/update-status":
		var m map[string]any
		_ = json.NewDecoder(r.Body).Decode(&m)
		u.reports = append(u.reports, m)
		if _, has := m["checked_at"]; has && u.strict {
			w.WriteHeader(400)
			_, _ = io.WriteString(w, `{"error":"bad_request"}`)
			return
		}
		w.WriteHeader(204)
	default:
		w.WriteHeader(404)
	}
}

func (u *updateDashboard) got() []map[string]any {
	u.mu.Lock()
	defer u.mu.Unlock()
	return slices.Clone(u.reports)
}

// The update report carries status.json's checked_at; a dashboard that
// refuses it gets the report without it. It is sent again only when the
// status changes (after 15 minutes) or after a day.
func TestUpdateReportCarriesCheckedAt(t *testing.T) {
	for _, strict := range []bool{false, true} {
		useUpdateStatus(t, `{"state":"idle","message":null,"updated_at":"2026-12-25T10:00:00Z","booted":"ABC123",`+
			`"booted_version":"2026.12.1","staged":null,"staged_version":null,"source":null,"reboot_approved":false,`+
			`"channel":"beta","paused":false,"checked_at":"2026-12-25T15:20:00+05:30","check_result":"up_to_date"}`)
		e := newEnv(t)
		e.onboard()
		u := &updateDashboard{strict: strict}
		srv := httptest.NewServer(http.HandlerFunc(u.serve))
		defer srv.Close()
		e.linkTo(srv.URL)
		if err := e.d.Poll(context.Background()); err != nil {
			t.Fatalf("strict=%v: %v", strict, err)
		}
		reps := u.got()
		if len(reps) != map[bool]int{false: 1, true: 2}[strict] {
			t.Fatalf("strict=%v: reports %v", strict, reps)
		}
		last := reps[len(reps)-1]
		if last["schema"] != 1.0 || last["channel"] != "beta" || last["commit"] != "abc123" || last["version"] != "2026.12.1" ||
			last["state"] != "idle" || last["updated_at"] != "2026-12-25T10:00:00Z" || len(last) > 8 {
			t.Errorf("strict=%v: report %v", strict, last)
		}
		if got, has := last["checked_at"]; strict == has || (!strict && got != "2026-12-25T09:50:00Z") {
			t.Errorf("strict=%v: checked_at %v", strict, last)
		}
		// Not again while nothing changed, nor within 15 minutes of a change.
		_ = e.d.Poll(context.Background())
		useUpdateStatus(t, `{"state":"staged","updated_at":"2026-12-25T10:05:00Z","booted":"abc123","staged_version":"2026.12.2","channel":"beta","checked_at":null}`)
		_ = e.d.Poll(context.Background())
		if n := len(u.got()); n != len(reps) {
			t.Errorf("strict=%v: sent again too soon (%d)", strict, n)
		}
		e.clock.Advance(UpdateReportGap)
		_ = e.d.Poll(context.Background())
		reps2 := u.got()
		if len(reps2) != len(reps)+1 || reps2[len(reps2)-1]["state"] != "staged" || reps2[len(reps2)-1]["staged_version"] != "2026.12.2" {
			t.Errorf("strict=%v: after the change %v", strict, reps2)
		}
		if _, has := reps2[len(reps2)-1]["checked_at"]; has {
			t.Errorf("strict=%v: null checked_at sent", strict)
		}
	}
}
