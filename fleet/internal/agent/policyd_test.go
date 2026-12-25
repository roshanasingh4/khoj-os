// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package agent

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/roshanasingh4/khoj-os/fleet/internal/record"
)

func TestPolicydMinutesSplitActiveTime(t *testing.T) {
	r := newRig(t)
	a := r.agent()
	calls := 0
	answer := map[string]int{"khoj-books": 40, "org.kde.gcompris": 20, "khoj-browser": 20}
	var fail error
	a.AppMinutes = func(ctx context.Context, date string) (map[string]int, error) {
		calls++
		if date != "2026-12-21" {
			t.Errorf("date %s", date)
		}
		return answer, fail
	}
	a.Foreground("khoj-coding") // the agent's own guess, replaced by policyd's
	r.run(a, 60, true)
	if calls != 12 {
		t.Fatalf("policyd read %d times in an hour, want every 5 minutes", calls)
	}
	// policyd's 80 minutes in front split the 60 active minutes 30/15/15.
	got := a.Today().Apps
	if got["books"] != 30 || got["learning"] != 15 || got["web"] != 15 || got["coding"] != 0 {
		t.Fatalf("apps %v", got)
	}
	// policyd going away keeps the last answer.
	fail = errors.New("connection refused")
	r.run(a, 10, true)
	if err := a.Stop(); err != nil {
		t.Fatal(err)
	}
	r.clock = time.Date(2026, 12, 22, 9, 0, 0, 0, ist)
	r.fake.State.BootID = "b2"
	a = r.agent()
	b, err := record.Open(a.Envelopes()[0])
	if err != nil {
		t.Fatal(err)
	}
	sum := 0
	for _, v := range b.Usage.Apps {
		sum += v
	}
	if b.Usage.ActiveMinutes != 70 || sum != 70 || b.Usage.Apps["books"] != 35 {
		t.Fatalf("usage %+v", b.Usage)
	}
}

func TestAppsWithoutPolicydCountTheAgentsOwn(t *testing.T) {
	s := day{ActiveMinutes: 10, Apps: map[string]int{"coding": 10}}
	if got := appsLocked(s); got["coding"] != 10 || len(got) != 1 {
		t.Fatalf("%v", got)
	}
	// Less time in front than active time: policyd's minutes as they are.
	s.Front = map[string]int{"books": 4}
	if got := appsLocked(s); got["books"] != 4 || len(got) != 1 {
		t.Fatalf("%v", got)
	}
}

func TestPolicydAppMinutesReadsTheEndpoint(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/usage/apps" || r.URL.Query().Get("date") != "2026-12-21" || r.Header.Get("Origin") != "" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"date":"2026-12-21","apps":{"khoj-books":12}}`))
	}))
	defer srv.Close()
	m, err := PolicydAppMinutes(srv.URL)(context.Background(), "2026-12-21")
	if err != nil || m["khoj-books"] != 12 {
		t.Fatalf("%v %v", m, err)
	}
	if _, err := PolicydAppMinutes(srv.URL)(context.Background(), "2026-12-20"); err == nil {
		t.Fatal("a 404 was taken as an answer")
	}
}
