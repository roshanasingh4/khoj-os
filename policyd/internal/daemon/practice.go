// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package daemon

import (
	"encoding/json"
	"errors"
	"net/http"
	"sort"
	"time"

	"github.com/roshanasingh4/khoj-os/policyd/internal/policy"
	"github.com/roshanasingh4/khoj-os/policyd/internal/state"
)

// Limits of POST /v1/practice/daily (docs/contracts.md, "Maths practice").
const (
	MaxPracticeMinutes = 1440
	MaxPracticeSkills  = 500
)

func (d *Daemon) practiceRoutes(route func(path, method string, h handler)) {
	route("/v1/practice/daily", http.MethodPost, d.postPracticeDaily)
}

// postPracticeDaily stores the practice app's daily totals. Each day
// replaces what is held for its date; only the newest MaxPracticeDays are
// kept. Every day must have exactly date, minutes and skills_mastered.
func (d *Daemon) postPracticeDaily(_ http.ResponseWriter, r *http.Request, _ bool) (any, error) {
	var req struct {
		Days []struct {
			Date           *string `json:"date"`
			Minutes        *int    `json:"minutes"`
			SkillsMastered *int    `json:"skills_mastered"`
		} `json:"days"`
	}
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil || dec.More() {
		var mbe *http.MaxBytesError
		if errors.As(err, &mbe) {
			return nil, fail(http.StatusRequestEntityTooLarge, "too_large")
		}
		return nil, fail(http.StatusBadRequest, "bad_request")
	}
	if req.Days == nil || len(req.Days) > state.MaxPracticeDays {
		return nil, fail(http.StatusBadRequest, "bad_request")
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	now := d.nowLocked()
	loc := d.loc.Load()
	latest := policy.DateKey(now.Add(24*time.Hour), loc)
	got := map[string]state.PracticeDay{}
	for _, day := range req.Days {
		if day.Date == nil || day.Minutes == nil || day.SkillsMastered == nil {
			return nil, fail(http.StatusBadRequest, "bad_request")
		}
		if _, err := time.Parse("2006-01-02", *day.Date); err != nil || *day.Date > latest {
			return nil, fail(http.StatusBadRequest, "bad_request")
		}
		if *day.Minutes < 0 || *day.Minutes > MaxPracticeMinutes || *day.SkillsMastered < 0 || *day.SkillsMastered > MaxPracticeSkills {
			return nil, fail(http.StatusBadRequest, "bad_request")
		}
		got[*day.Date] = state.PracticeDay{Minutes: *day.Minutes, SkillsMastered: *day.SkillsMastered}
	}
	if d.st.PracticeDays == nil {
		d.st.PracticeDays = map[string]state.PracticeDay{}
	}
	for date, p := range got {
		d.st.PracticeDays[date] = p
	}
	prunePracticeDays(d.st.PracticeDays)
	if err := d.saveLocked(); err != nil {
		return nil, err
	}
	return noContent{}, nil
}

// prunePracticeDays keeps the newest state.MaxPracticeDays dates.
func prunePracticeDays(m map[string]state.PracticeDay) {
	if len(m) <= state.MaxPracticeDays {
		return
	}
	dates := make([]string, 0, len(m))
	for k := range m {
		dates = append(dates, k)
	}
	sort.Strings(dates)
	for _, k := range dates[:len(dates)-state.MaxPracticeDays] {
		delete(m, k)
	}
}
