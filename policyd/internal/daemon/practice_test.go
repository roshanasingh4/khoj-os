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
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/roshanasingh4/khoj-os/policyd/internal/state"
)

func practiceDay(date string, minutes, skills int) map[string]any {
	return map[string]any{"date": date, "minutes": minutes, "skills_mastered": skills}
}

func TestPracticeDaily(t *testing.T) {
	e := newEnv(t)
	e.onboard()
	post := func(body any) result { return e.do("POST", "/v1/practice/daily", body) }
	e.want(post(map[string]any{"days": []any{practiceDay("2026-12-24", 20, 2), practiceDay("2026-12-25", 15, 1)}}), 204, "")
	// A day replaces what is held for its date.
	e.want(post(map[string]any{"days": []any{practiceDay("2026-12-25", 25, 3)}}), 204, "")
	e.want(post(map[string]any{"days": []any{}}), 204, "")
	for name, body := range map[string]any{
		"no days":         map[string]any{},
		"unknown top":     map[string]any{"days": []any{}, "student": "Ravi"},
		"unknown in day":  map[string]any{"days": []any{map[string]any{"date": "2026-12-25", "minutes": 1, "skills_mastered": 0, "skill": "add"}}},
		"missing skills":  map[string]any{"days": []any{map[string]any{"date": "2026-12-25", "minutes": 1}}},
		"missing minutes": map[string]any{"days": []any{map[string]any{"date": "2026-12-25", "skills_mastered": 1}}},
		"bad date":        map[string]any{"days": []any{practiceDay("25-12-2026", 1, 0)}},
		"far future":      map[string]any{"days": []any{practiceDay("2026-12-28", 1, 0)}},
		"minutes over":    map[string]any{"days": []any{practiceDay("2026-12-25", 1441, 0)}},
		"negative":        map[string]any{"days": []any{practiceDay("2026-12-25", -1, 0)}},
		"skills over":     map[string]any{"days": []any{practiceDay("2026-12-25", 1, 501)}},
	} {
		if r := post(body); r.code != 400 {
			t.Errorf("%s: %d %s", name, r.code, r.raw)
		}
	}
	e.want(e.call(e.api, "POST", "/v1/practice/daily", map[string]any{"days": []any{}}, "Origin", "https://evil.example"), 403, "forbidden_origin")
	e.want(e.do("GET", "/v1/practice/daily", nil), 405, "method_not_allowed")

	e.d.mu.Lock()
	got := e.d.st.PracticeDays
	e.d.mu.Unlock()
	if len(got) != 2 || got["2026-12-24"] != (state.PracticeDay{Minutes: 20, SkillsMastered: 2}) ||
		got["2026-12-25"] != (state.PracticeDay{Minutes: 25, SkillsMastered: 3}) {
		t.Errorf("stored %v", got)
	}
	// Only the newest days are kept.
	var days []any
	for i := range state.MaxPracticeDays {
		days = append(days, practiceDay(time.Date(2026, 11, 1+i, 0, 0, 0, 0, time.UTC).Format("2006-01-02"), 5, 0))
	}
	e.want(post(map[string]any{"days": days}), 204, "")
	e.d.mu.Lock()
	n, oldest := len(e.d.st.PracticeDays), "9999"
	for k := range e.d.st.PracticeDays {
		oldest = min(oldest, k)
	}
	e.d.mu.Unlock()
	if n != state.MaxPracticeDays || oldest != "2026-11-03" {
		t.Errorf("kept %d days, oldest %s", n, oldest)
	}
}

// The usage report's practice field carries only minutes and
// skills_mastered for each date, nothing else.
func TestPracticeInUsageReport(t *testing.T) {
	var mu sync.Mutex
	var got []string
	refuse := false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		mu.Lock()
		defer mu.Unlock()
		got = append(got, string(b))
		if refuse && strings.Contains(string(b), `"practice"`) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(400)
			_, _ = io.WriteString(w, `{"error":"bad_request"}`)
			return
		}
		w.WriteHeader(204)
	}))
	defer srv.Close()
	e := newEnv(t)
	e.onboard()
	e.want(e.do("POST", "/v1/practice/daily", map[string]any{"days": []any{practiceDay("2026-12-25", 25, 3)}}), 204, "")
	ctx := context.Background()
	if err := e.d.reportUsage(ctx, srv.URL, "tok"); err != nil {
		t.Fatal(err)
	}
	mu.Lock()
	var report struct {
		Days []map[string]json.RawMessage `json:"days"`
	}
	if len(got) != 1 || json.Unmarshal([]byte(got[0]), &report) != nil || len(report.Days) != 1 {
		t.Fatalf("reports %q", got)
	}
	var practice map[string]any
	if err := json.Unmarshal(report.Days[0]["practice"], &practice); err != nil {
		t.Fatalf("no practice: %s", got[0])
	}
	keys := make([]string, 0, len(practice))
	for k := range practice {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	if !slices.Equal(keys, []string{"minutes", "skills_mastered"}) || practice["minutes"] != 25.0 || practice["skills_mastered"] != 3.0 {
		t.Errorf("practice %v", practice)
	}
	if string(report.Days[0]["date"]) != `"2026-12-25"` {
		t.Errorf("date %s", report.Days[0]["date"])
	}
	refuse = true
	mu.Unlock()

	// A dashboard from before practice: sent again without it, and not
	// sent again.
	e.clock.Advance(2 * time.Hour)
	if err := e.d.reportUsage(ctx, srv.URL, "tok"); err != nil {
		t.Fatal(err)
	}
	e.clock.Advance(2 * time.Hour)
	if err := e.d.reportUsage(ctx, srv.URL, "tok"); err != nil {
		t.Fatal(err)
	}
	mu.Lock()
	defer mu.Unlock()
	if len(got) != 4 || !strings.Contains(got[1], `"practice"`) || strings.Contains(got[2], `"practice"`) || strings.Contains(got[3], `"practice"`) {
		t.Errorf("reports %q", got)
	}
}
