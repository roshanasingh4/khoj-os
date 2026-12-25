// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package daemon

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"time"

	"github.com/roshanasingh4/khoj-os/policyd/internal/dashboard"
)

// ReadingURL is the reading coach (apps/reading-coach/, docs/contracts.md,
// "Reading coach"); tests change it.
var ReadingURL = "http://127.0.0.1:8749"

// Limits on one day of reading for one profile: anything larger is not
// taken as a reading total.
const (
	maxReadingProfiles = 16
	maxReadingSessions = 500
	maxReadingWords    = 200000
)

var readingIDRe = regexp.MustCompile(`^[a-z][a-z0-9_-]{0,31}$`)

// readingUsage reads the reading coach's daily totals since the given
// date: per profile id, per date, only sessions, minutes and words (its
// wcpm and accuracy stay on the computer). nil without the coach.
func readingUsage(ctx context.Context, since string, dates map[string]bool) map[string]map[string]dashboard.Reading {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, ReadingURL+"/v1/usage?since="+url.QueryEscape(since), nil)
	if err != nil {
		return nil
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil
	}
	return parseReadingUsage(io.LimitReader(res.Body, 1<<20), dates)
}

func parseReadingUsage(r io.Reader, dates map[string]bool) map[string]map[string]dashboard.Reading {
	var a struct {
		Schema   int    `json:"schema"`
		App      string `json:"app"`
		Profiles []struct {
			ID   string `json:"id"`
			Days []struct {
				Date     string `json:"date"`
				Sessions int    `json:"sessions"`
				Minutes  int    `json:"minutes"`
				Words    int    `json:"words"`
			} `json:"days"`
		} `json:"profiles"`
	}
	if json.NewDecoder(r).Decode(&a) != nil || a.Schema != 1 || a.App != "khoj-reading" {
		return nil
	}
	out := map[string]map[string]dashboard.Reading{}
	for _, p := range a.Profiles {
		if !readingIDRe.MatchString(p.ID) || out[p.ID] != nil {
			continue
		}
		days := map[string]dashboard.Reading{}
		for _, d := range p.Days {
			if !dates[d.Date] || d.Sessions <= 0 || d.Sessions > maxReadingSessions || d.Minutes < 0 ||
				d.Minutes > 24*60 || d.Words < 0 || d.Words > maxReadingWords {
				continue
			}
			if _, dup := days[d.Date]; dup {
				continue
			}
			days[d.Date] = dashboard.Reading{Sessions: d.Sessions, Minutes: d.Minutes, Words: d.Words}
		}
		if len(days) > 0 {
			out[p.ID] = days
		}
		if len(out) == maxReadingProfiles {
			break
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// addReading puts the reading totals in the report: each day's sum over
// everyone in days, and each family profile's own in profiles (a day is
// added to a profile that read but had no minutes counted).
func addReading(days []dashboard.UsageDay, profiles []dashboard.ProfileUsage, reading map[string]map[string]dashboard.Reading, perDay, perProfile bool) {
	if perDay {
		for i := range days {
			var sum dashboard.Reading
			for _, byDate := range reading {
				if r, ok := byDate[days[i].Date]; ok {
					sum.Sessions += r.Sessions
					sum.Minutes += r.Minutes
					sum.Words += r.Words
				}
			}
			if sum.Sessions > 0 {
				days[i].Reading = &sum
			}
		}
	}
	if !perProfile {
		return
	}
	for i := range profiles {
		byDate := reading[profiles[i].ID]
		for date, r := range byDate {
			found := false
			for j := range profiles[i].Days {
				if profiles[i].Days[j].Date == date {
					profiles[i].Days[j].Reading = &r
					found = true
				}
			}
			if !found {
				profiles[i].Days = append(profiles[i].Days, dashboard.ProfileDay{Date: date, Reading: &r})
			}
		}
		sortProfileDays(profiles[i].Days)
	}
}
