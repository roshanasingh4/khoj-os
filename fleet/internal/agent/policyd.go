// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package agent

import (
	"context"
	"net/url"
	"sort"
	"time"
)

// Which app is in front is khoj-policyd's to know: the shell and the session
// report it there (docs/contracts.md, "Foreground app reports"). The agent
// reads policyd's per-app minutes for the day every few minutes and uses
// them to split its active minutes across categories. Without policyd (or
// an older one without the endpoint) it counts the newest running Flatpak
// app, as before.

// PolicydURL is khoj-policyd's local API.
const PolicydURL = "http://127.0.0.1:8731"

const appsEvery = 5 * time.Minute

// PolicydAppMinutes returns an AppMinutes that reads
// GET <base>/v1/usage/apps?date=YYYY-MM-DD.
func PolicydAppMinutes(base string) func(ctx context.Context, date string) (map[string]int, error) {
	return func(ctx context.Context, date string) (map[string]int, error) {
		ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
		defer cancel()
		var out struct {
			Date string         `json:"date"`
			Apps map[string]int `json:"apps"`
		}
		if err := getJSON(ctx, base+"/v1/usage/apps?date="+url.QueryEscape(date), &out); err != nil {
			return nil, err
		}
		return out.Apps, nil
	}
}

// refreshApps reads policyd's minutes for today, at most every appsEvery.
// It runs before Tick takes the lock, so a slow policyd delays nothing else.
func (a *Agent) refreshApps(ctx context.Context, now time.Time) {
	if a.AppMinutes == nil {
		return
	}
	a.mu.Lock()
	due := now.Sub(a.appsAt) >= appsEvery
	if due {
		a.appsAt = now
	}
	a.mu.Unlock()
	if !due {
		return
	}
	date := a.today(now)
	m, err := a.AppMinutes(ctx, date)
	if err != nil {
		return // keep the last answer; the agent's own count stands in
	}
	cats := map[string]int{}
	for app, min := range m {
		if min > 0 && min <= 1440 {
			cats[Category(app)] += min
		}
	}
	a.mu.Lock()
	if a.st.Date == date {
		a.st.Front = cats
	}
	a.mu.Unlock()
}

// appsLocked is the day's active minutes per category. With policyd's
// minutes, active minutes are split in proportion to them (largest
// remainder), never adding up to more than the active minutes.
func appsLocked(s day) map[string]int {
	out := map[string]int{}
	if len(s.Front) == 0 {
		for k, v := range s.Apps {
			out[k] = v
		}
		return out
	}
	total := 0
	for _, v := range s.Front {
		total += v
	}
	if total <= s.ActiveMinutes {
		for k, v := range s.Front {
			out[k] = v
		}
		return out
	}
	type part struct {
		cat  string
		rest int
	}
	var parts []part
	given := 0
	for k, v := range s.Front {
		n := v * s.ActiveMinutes / total
		out[k] = n
		given += n
		parts = append(parts, part{k, v * s.ActiveMinutes % total})
	}
	sort.Slice(parts, func(i, j int) bool {
		if parts[i].rest != parts[j].rest {
			return parts[i].rest > parts[j].rest
		}
		return parts[i].cat < parts[j].cat
	})
	for i := 0; given < s.ActiveMinutes && i < len(parts); i++ {
		out[parts[i].cat]++
		given++
	}
	for k, v := range out {
		if v == 0 {
			delete(out, k)
		}
	}
	return out
}
