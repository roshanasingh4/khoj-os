// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package daemon

import (
	"encoding/json"
	"strconv"
	"strings"
)

// StudentResponse is /v1/state's student: the person using this computer,
// for the lock screen's name and class line (docs/contracts.md, asked by
// desktop/). Class is a string, a number, or null when unknown.
type StudentResponse struct {
	Name    string  `json:"name"`
	Class   any     `json:"class"`
	Section *string `json:"section"`
}

// studentLocked is the signed-in roster student on a school computer,
// read from the roster each time, so it goes when the roster is deleted
// (compliance K2) even while the session lasts; a guest is nobody. On a
// family computer it is the active student profile. Nil otherwise.
func (d *Daemon) studentLocked() *StudentResponse {
	if d.lab != nil {
		if d.lab.Guest || d.st.School == nil {
			return nil
		}
		for _, s := range d.st.School.Config.Roster {
			if s.ID == d.lab.StudentID {
				out := &StudentResponse{Name: s.Name}
				if s.Class != "" {
					out.Class = s.Class
				}
				if s.Section != "" {
					sec := s.Section
					out.Section = &sec
				}
				return out
			}
		}
		return nil
	}
	p := d.usage.profile
	if !p.known || p.id == "" || p.parent || p.name == "" {
		return nil
	}
	out := &StudentResponse{Name: p.name}
	if p.class != nil {
		out.Class = p.class
	}
	if p.section != "" {
		sec := p.section
		out.Section = &sec
	}
	return out
}

// profileClass reads a profile's class: a short string or a whole number.
func profileClass(raw json.RawMessage) any {
	var s string
	if json.Unmarshal(raw, &s) == nil {
		if s = strings.TrimSpace(s); s != "" && len(s) <= 32 {
			return s
		}
		return nil
	}
	var n json.Number
	if json.Unmarshal(raw, &n) == nil {
		if i, err := strconv.Atoi(n.String()); err == nil && i >= 0 && i <= 99 {
			return i
		}
	}
	return nil
}
