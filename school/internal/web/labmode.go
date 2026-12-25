// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package web

import (
	"encoding/json"
	"net/http"

	"github.com/roshanasingh4/khoj-os/school/internal/policy"
)

// The "Lab mode (reset on restart)" switch on a lab's and a computer's
// page. It edits lab_mode and lab_my_work in that level's always-on rule,
// the same rule the rule editor shows; policyd applies them to lab.conf.

type labModeState struct {
	Mode   string // "" (as the level above), "on", "off"
	MyWork string // "" (as the level above), off, usb, hub
}

// labModeRule reads a level's always-on rule as a JSON object.
func (s *Server) labModeRule(org int64, level string, scope int64) map[string]json.RawMessage {
	out := map[string]json.RawMessage{}
	rules, _ := s.St.Rules(org)
	for _, r := range rules {
		if r.Level == level && r.ScopeID == scope && r.PeriodID == 0 {
			json.Unmarshal([]byte(r.Layer), &out)
		}
	}
	return out
}

func (s *Server) labModeOf(org int64, level string, scope int64) labModeState {
	m := s.labModeRule(org, level, scope)
	var st labModeState
	var on bool
	if json.Unmarshal(m["lab_mode"], &on) == nil && m["lab_mode"] != nil {
		st.Mode = map[bool]string{true: "on", false: "off"}[on]
	}
	json.Unmarshal(m["lab_my_work"], &st.MyWork)
	return st
}

func (s *Server) labModePost(level, perm string) func(http.ResponseWriter, *http.Request, *Ctx) {
	return func(w http.ResponseWriter, r *http.Request, c *Ctx) {
		scope := id(r, "id")
		back := "/labs/"
		if level == "device" {
			back = "/devices/"
			if _, err := s.St.Device(c.Org.ID, scope); s.notFound(w, r, c, err) {
				return
			}
		} else if _, err := s.St.Lab(c.Org.ID, scope); s.notFound(w, r, c, err) {
			return
		}
		m := s.labModeRule(c.Org.ID, level, scope)
		switch r.FormValue("mode") {
		case "on":
			m["lab_mode"] = json.RawMessage("true")
		case "off":
			m["lab_mode"] = json.RawMessage("false")
		case "":
			delete(m, "lab_mode")
		default:
			s.fail(w, r, c, http.StatusBadRequest, "err.required")
			return
		}
		switch mw := r.FormValue("my_work"); mw {
		case "off", "usb", "hub":
			m["lab_my_work"], _ = json.Marshal(mw)
		case "":
			delete(m, "lab_my_work")
		default:
			s.fail(w, r, c, http.StatusBadRequest, "err.required")
			return
		}
		b, _ := json.Marshal(m)
		if l, err := policy.ParseLayer(b); err != nil || l.Validate() != nil {
			s.fail(w, r, c, http.StatusBadRequest, "err.rule")
			return
		}
		if err := s.St.SetRule(c.Org.ID, level, scope, 0, string(b), c.User.ID); err != nil {
			s.fail(w, r, c, http.StatusInternalServerError, "err.internal")
			return
		}
		s.St.Audit(c.Org.ID, c.User.ID, "rule.labmode", "@level."+level, scope, map[string]string{"on": "@on", "off": "@off", "": "@labmode.inherit"}[r.FormValue("mode")])
		done(w, r, back+r.PathValue("id"), "saved")
	}
}
