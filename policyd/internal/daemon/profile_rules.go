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
	"slices"
	"sync"
	"time"

	"github.com/roshanasingh4/khoj-os/policyd/internal/policy"
)

// ProfilesSocket is khoj-profiles' admin socket (root only), where policyd
// reads the active profile's rules; main sets it under -root. The socket,
// not port 8740, so a program that took the port cannot hand out rules.
var ProfilesSocket = "/run/khoj/profiles.sock"

// profileRulesKeep is how long the last rules read stay in force while
// khoj-profiles does not answer (it restarts, say).
const profileRulesKeep = 2 * time.Minute

// profileRules caches the active profile's effective_policy. Only Tick
// uses it.
type profileRules struct {
	mu sync.Mutex
	id string
	p  *policy.Policy
	at time.Time
}

// rulesFor returns the effective policy of profile id from khoj-profiles'
// GET /v1/active, or nil when there is none to use: then the device policy
// applies.
func (r *profileRules) rulesFor(ctx context.Context, id string, now time.Time) *policy.Policy {
	r.mu.Lock()
	defer r.mu.Unlock()
	if id == "" {
		r.id, r.p = "", nil
		return nil
	}
	p, err := fetchEffectivePolicy(ctx, id)
	if err == nil {
		r.id, r.p, r.at = id, p, now
		return p
	}
	if r.id == id && r.p != nil && now.Sub(r.at) < profileRulesKeep && !now.Before(r.at) {
		return r.p
	}
	r.id, r.p = "", nil
	return nil
}

func fetchEffectivePolicy(ctx context.Context, id string) (*policy.Policy, error) {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	c := http.Client{Transport: &http.Transport{
		DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
			var d net.Dialer
			return d.DialContext(ctx, "unix", ProfilesSocket)
		},
	}}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://khoj-profiles/v1/active", nil)
	if err != nil {
		return nil, err
	}
	res, err := c.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("profiles: %s", res.Status)
	}
	body, err := io.ReadAll(io.LimitReader(res.Body, policy.MaxBytes+4096))
	if err != nil {
		return nil, err
	}
	var a struct {
		Profile *struct {
			ID string `json:"id"`
		} `json:"profile"`
		EffectivePolicy json.RawMessage `json:"effective_policy"`
	}
	if err := json.Unmarshal(body, &a); err != nil {
		return nil, err
	}
	if a.Profile == nil || a.Profile.ID != id || len(a.EffectivePolicy) == 0 || string(a.EffectivePolicy) == "null" {
		return nil, fmt.Errorf("profiles: no rules for %s", id)
	}
	// khoj-profiles writes 0 for "no limit"; a policy says that with null.
	var m map[string]json.RawMessage
	if err := json.Unmarshal(a.EffectivePolicy, &m); err != nil {
		return nil, err
	}
	if string(m["daily_limit_minutes"]) == "0" {
		m["daily_limit_minutes"] = json.RawMessage("null")
	}
	raw, err := json.Marshal(m)
	if err != nil {
		return nil, err
	}
	p, err := policy.Parse(raw)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

// policyLocked is the policy to enforce now: the device policy with the
// active profile's rules in place (docs/contracts.md, "Family profiles").
// From khoj-profiles' answer it takes the profile's run hours, daily limit
// and apps. For a child, site rules there only add to the device's (more
// blocked sites, a filter turned on), so a copy of the device policy that
// is a little old never undoes a change; the Parent corner takes them as
// they are (no student rules). /v1/state keeps showing the device policy.
// It is a fresh copy each time, from effectiveLocked (which also puts a
// school's rules and the exam agent's exam in place).
func (d *Daemon) policyLocked() *policy.Policy {
	p := d.effectiveLocked(d.nowLocked()).Policy
	return &p
}

func (d *Daemon) profilePolicyLocked() policy.Policy {
	p := d.st.Policy
	e := d.usage.profile.rules
	if e == nil {
		return p
	}
	p.RunHours = e.RunHours
	p.DailyLimitMinutes = e.DailyLimitMinutes
	p.AllowedApps = e.AllowedApps
	if d.usage.profile.parent {
		p.BlockedSites = e.BlockedSites
		p.AllowedSitesOnly = e.AllowedSitesOnly
		p.ExamMode = e.ExamMode
		p.SafeSearch = e.SafeSearch
		p.FamilyFilter = e.FamilyFilter
		return p
	}
	p.BlockedSites = slices.Clone(p.BlockedSites)
	for _, s := range e.BlockedSites {
		if !slices.Contains(p.BlockedSites, s) {
			p.BlockedSites = append(p.BlockedSites, s)
		}
	}
	p.ExamMode = p.ExamMode || e.ExamMode
	p.SafeSearch = p.SafeSearch || e.SafeSearch
	p.FamilyFilter = p.FamilyFilter || e.FamilyFilter
	return p
}
