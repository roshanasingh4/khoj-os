// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package daemon

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

// Reaching the day's limit marks the date, and the usage report carries
// "time_over": true for it, with no time of day.
func TestTimeOverInUsageReport(t *testing.T) {
	var mu sync.Mutex
	var got []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		mu.Lock()
		got = append(got, string(b))
		mu.Unlock()
		w.WriteHeader(204)
	}))
	defer srv.Close()
	e, src := newClockEnv(t, "2026-12-25 10:00")
	useProfile(t, "")
	e.onboard()
	ctx := context.Background()
	if err := e.d.reportUsage(ctx, srv.URL, "tok"); err != nil {
		t.Fatal(err)
	}
	e.want(e.putPolicy(map[string]any{"daily_limit_minutes": 1}), 200, "")
	e.fake.SetActive(true)
	e.tickFor(src, 0)
	e.tickFor(src, 30*time.Second)
	e.d.mu.Lock()
	early := e.d.st.TimeOver["2026-12-25"]
	e.d.mu.Unlock()
	if early {
		t.Fatal("time over before the limit")
	}
	e.tickFor(src, 45*time.Second)
	e.d.mu.Lock()
	over := e.d.st.TimeOver["2026-12-25"]
	e.d.mu.Unlock()
	if !over {
		t.Fatal("limit reached, but no time_over")
	}
	src.pass(2 * time.Hour)
	if err := e.d.reportUsage(ctx, srv.URL, "tok"); err != nil {
		t.Fatal(err)
	}
	mu.Lock()
	defer mu.Unlock()
	if len(got) != 2 || strings.Contains(got[0], "time_over") ||
		!strings.Contains(got[1], `{"date":"2026-12-25","minutes":1,`) || !strings.Contains(got[1], `"time_over":true}`) {
		t.Errorf("reports %q", got)
	}
}

// A dashboard that takes time_over but not practice: only practice goes,
// and time_over still reaches it.
func TestRefusedFieldFoundAlone(t *testing.T) {
	var mu sync.Mutex
	var got []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		mu.Lock()
		defer mu.Unlock()
		got = append(got, string(b))
		if strings.Contains(string(b), `"practice"`) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(400)
			_, _ = io.WriteString(w, `{"error":"bad_request"}`)
			return
		}
		w.WriteHeader(204)
	}))
	defer srv.Close()
	e := newEnv(t)
	useProfile(t, "")
	e.onboard()
	e.d.mu.Lock()
	e.d.st.TimeOver = map[string]bool{"2026-12-25": true}
	e.d.mu.Unlock()
	e.want(e.do("POST", "/v1/practice/daily", map[string]any{"days": []any{practiceDay("2026-12-25", 10, 1)}}), 204, "")
	if err := e.d.reportUsage(context.Background(), srv.URL, "tok"); err != nil {
		t.Fatal(err)
	}
	e.d.mu.Lock()
	noPractice, noTimeOver := e.d.usage.noPractice, e.d.usage.noTimeOver
	e.d.mu.Unlock()
	mu.Lock()
	defer mu.Unlock()
	last := got[len(got)-1]
	if !noPractice || noTimeOver || !strings.Contains(last, `"time_over":true`) || strings.Contains(last, `"practice"`) {
		t.Errorf("practice off %v, time_over off %v, reports %q", noPractice, noTimeOver, got)
	}
}
