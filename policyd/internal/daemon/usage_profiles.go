// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package daemon

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"time"

	"github.com/roshanasingh4/khoj-os/policyd/internal/dashboard"
)

// Limits on what khoj-profiles' usage answer may put in the report.
const (
	maxReportProfiles = 8
	maxProfileName    = 64
)

// profileIDRe is khoj-profiles' id rule (profiles/internal/store), which
// the dashboard checks too.
var profileIDRe = regexp.MustCompile(`^[a-z][a-z0-9]{0,15}$`)

// profilesUsage reads each family profile's minutes per day since the
// given date from khoj-profiles' GET /v1/usage (its admin socket, like the
// rules). Without khoj-profiles, or on any error, the report goes without
// profiles. Only id, name, kind and minutes per date are kept.
func profilesUsage(ctx context.Context, since string, dates map[string]bool) []dashboard.ProfileUsage {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	c := http.Client{Transport: &http.Transport{
		DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
			var d net.Dialer
			return d.DialContext(ctx, "unix", ProfilesSocket)
		},
	}}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://khoj-profiles/v1/usage?since="+url.QueryEscape(since), nil)
	if err != nil {
		return nil
	}
	res, err := c.Do(req)
	if err != nil {
		return nil
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil
	}
	out, err := parseProfilesUsage(io.LimitReader(res.Body, 1<<20), dates)
	if err != nil {
		return nil
	}
	return out
}

func parseProfilesUsage(r io.Reader, dates map[string]bool) ([]dashboard.ProfileUsage, error) {
	var a struct {
		Profiles []struct {
			ID   string `json:"id"`
			Name string `json:"name"`
			Kind string `json:"kind"`
			Days []struct {
				Date    string `json:"date"`
				Minutes int    `json:"minutes"`
			} `json:"days"`
		} `json:"profiles"`
	}
	if err := json.NewDecoder(r).Decode(&a); err != nil {
		return nil, err
	}
	var out []dashboard.ProfileUsage
	for _, p := range a.Profiles {
		if !profileIDRe.MatchString(p.ID) || (p.Kind != "student" && p.Kind != "parent") {
			continue
		}
		if len([]rune(p.Name)) > maxProfileName {
			p.Name = string([]rune(p.Name)[:maxProfileName])
		}
		u := dashboard.ProfileUsage{ID: p.ID, Name: p.Name, Kind: p.Kind, Days: []dashboard.ProfileDay{}}
		seen := map[string]bool{}
		for _, day := range p.Days {
			if !dates[day.Date] || seen[day.Date] || day.Minutes < 0 || day.Minutes > 24*60 {
				continue
			}
			seen[day.Date] = true
			u.Days = append(u.Days, dashboard.ProfileDay{Date: day.Date, Minutes: day.Minutes})
		}
		out = append(out, u)
		if len(out) == maxReportProfiles {
			break
		}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("profiles: no usage")
	}
	return out, nil
}

func sortProfileDays(days []dashboard.ProfileDay) {
	sort.Slice(days, func(i, j int) bool { return days[i].Date < days[j].Date })
}
