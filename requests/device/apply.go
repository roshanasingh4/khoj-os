// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package device

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/roshanasingh4/khoj-os/requests"
)

// apply carries out an approved request:
//
//   - more time: khoj-policyd's /v1/extend, at once;
//   - extra hours: kept for its day, and given with /v1/extend when that
//     day's time runs out (so the minutes are not spent while normal time
//     is left); unused if the day ends first;
//   - an app: the store installs it (it reads approved requests from this
//     service); on a computer that is not linked the app is also added to
//     the local policy's allowed_apps;
//   - a site: on a computer that is not linked, the local policy unblocks
//     the domain; on a linked one the dashboard changed its policy.
func (s *Service) apply(ctx context.Context, r Local) {
	set := func(applied, code string) {
		s.update(r.ID, func(x *Local) {
			if x.Applied != applied || x.ApplyError != code {
				x.Applied, x.ApplyError, x.AppliedReported = applied, code, false
			}
		})
		if applied == requests.AppliedDone || applied == requests.AppliedFailed {
			s.cfg.Log.Info("request applied", "kind", r.Kind, "result", applied, "error", code)
		}
	}
	code := func(err error) string {
		var ae *APIError
		if errors.As(err, &ae) && ae.Code() != "" {
			return ae.Code()
		}
		return "unavailable"
	}
	switch r.Kind {
	case requests.MoreTime:
		if err := s.cfg.Policyd.Extend(ctx, r.Minutes); err != nil {
			set(requests.AppliedFailed, code(err))
			return
		}
		set(requests.AppliedDone, "")
	case requests.ExtraHours:
		today := s.cfg.Now().In(s.cfg.Location).Format(time.DateOnly)
		switch {
		case r.Date > today:
			set(ApplyWaiting, "")
		case r.Date < today:
			set(ApplyUnused, "")
		default:
			st, err := s.cfg.Policyd.State(ctx)
			if err != nil {
				set(ApplyWaiting, "")
				return
			}
			reason := ""
			if st.BlockedReason != nil {
				reason = *st.BlockedReason
			}
			if st.NowAllowed || (reason != "daily_limit" && reason != "run_hours") {
				set(ApplyWaiting, "")
				return
			}
			if err := s.cfg.Policyd.Extend(ctx, r.Minutes); err != nil {
				set(requests.AppliedFailed, code(err))
				return
			}
			set(requests.AppliedDone, "")
		}
	case requests.AppInstall:
		err := s.cfg.Policyd.EditPolicy(ctx, func(p map[string]any) bool {
			apps, _ := p["allowed_apps"].([]any)
			if slices.Contains(apps, any(r.App)) {
				return false
			}
			p["allowed_apps"] = append(apps, r.App)
			return true
		})
		if err != nil && code(err) != "linked" {
			s.cfg.Log.Warn("allowing the app failed", "err", err)
		}
		set(ApplyStore, "")
	case requests.Site:
		err := s.cfg.Policyd.EditPolicy(ctx, func(p map[string]any) bool {
			return unblock(p, r.Domain)
		})
		switch {
		case err == nil:
			set(requests.AppliedDone, "")
		case code(err) == "linked":
			set(ApplyPolicy, "")
		default:
			set(requests.AppliedFailed, code(err))
		}
	}
}

// unblock changes a policy (as JSON) so domain opens (requests.Unblock).
func unblock(p map[string]any, domain string) bool {
	strs := func(v any) []string {
		l, _ := v.([]any)
		out := make([]string, 0, len(l))
		for _, x := range l {
			if s, ok := x.(string); ok {
				out = append(out, s)
			}
		}
		return out
	}
	only, _ := p["allowed_sites_only"].(bool)
	b, a, changed := requests.Unblock(strs(p["blocked_sites"]), strs(p["allowed_sites"]), only, domain)
	if changed {
		p["blocked_sites"], p["allowed_sites"] = b, a
	}
	return changed
}

// notice is a system notice for the shell (docs/contracts.md, "System
// notices for the shell"), in English and Hindi; the My requests screen
// shows the same outcome in every language.
type notice struct {
	ID        string            `json:"id"`
	Kind      string            `json:"kind"`
	Title     map[string]string `json:"title"`
	Body      map[string]string `json:"body"`
	Created   string            `json:"created"`
	TimeoutMS int               `json:"timeout_ms"`
}

func whoEN(d *requests.Decider) string {
	switch {
	case d == nil:
		return ""
	case d.Via == requests.ViaRule:
		return "a rule your parent set"
	case d.Name != "":
		return d.Name
	case d.Role == requests.RoleTeacher:
		return "your teacher"
	case d.Role == requests.RoleSchoolAdmin:
		return "your school"
	case d.Via == requests.ViaComputer:
		return "a grown-up on this computer"
	}
	return "your parent"
}

func whoHI(d *requests.Decider) string {
	switch {
	case d == nil:
		return ""
	case d.Via == requests.ViaRule:
		return "अभिभावक का बनाया नियम"
	case d.Name != "":
		return d.Name
	case d.Role == requests.RoleTeacher:
		return "आपके शिक्षक"
	case d.Role == requests.RoleSchoolAdmin:
		return "आपका स्कूल"
	case d.Via == requests.ViaComputer:
		return "इस कंप्यूटर पर किसी बड़े"
	}
	return "आपके अभिभावक"
}

// notify writes the outcome as a system notice, once.
func (s *Service) notify(r Local) {
	s.update(r.ID, func(x *Local) { x.Notified = true })
	if s.cfg.NotifyDir == "" {
		return
	}
	n := notice{ID: "request-" + r.ID, Kind: "info", Created: s.cfg.Now().UTC().Format(time.RFC3339), TimeoutMS: 12000}
	switch r.State {
	case requests.Approved:
		n.Title = map[string]string{"en": "Approved by " + whoEN(r.DecidedBy), "hi": whoHI(r.DecidedBy) + " ने हाँ कहा"}
	case requests.Denied:
		n.Title = map[string]string{"en": whoEN(r.DecidedBy) + " said not now", "hi": whoHI(r.DecidedBy) + " ने अभी नहीं कहा"}
		n.Kind = "warn"
	case requests.Expired:
		n.Title = map[string]string{"en": "No answer in time", "hi": "समय पर जवाब नहीं आया"}
	default:
		return
	}
	n.Title["en"] = upperFirst(n.Title["en"])
	n.Body = map[string]string{"en": bodyEN(r), "hi": bodyHI(r)}
	b, err := json.Marshal(n)
	if err != nil {
		return
	}
	path := filepath.Join(s.cfg.NotifyDir, n.ID+".json")
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		s.cfg.Log.Warn("notice not written", "err", err)
		return
	}
	if err := os.Rename(tmp, path); err != nil {
		return
	}
	time.AfterFunc(2*time.Minute, func() { _ = os.Remove(path) })
}

func upperFirst(s string) string {
	if s == "" || s[0] < 'a' || s[0] > 'z' {
		return s
	}
	return string(s[0]-32) + s[1:]
}

func bodyEN(r Local) string {
	switch r.Kind {
	case requests.MoreTime:
		return fmt.Sprintf("%d more minutes", r.Minutes)
	case requests.ExtraHours:
		return fmt.Sprintf("%d extra minutes on %s", r.Minutes, r.Date)
	case requests.AppInstall:
		return r.AppName
	case requests.Site:
		return r.Domain
	}
	return ""
}

func bodyHI(r Local) string {
	switch r.Kind {
	case requests.MoreTime:
		return fmt.Sprintf("%d मिनट और", r.Minutes)
	case requests.ExtraHours:
		return fmt.Sprintf("%s को %d मिनट ज़्यादा", r.Date, r.Minutes)
	case requests.AppInstall:
		return r.AppName
	case requests.Site:
		return r.Domain
	}
	return ""
}
