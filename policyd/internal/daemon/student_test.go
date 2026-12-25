// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package daemon

import (
	"context"
	"testing"
	"time"
)

func wantStudent(t *testing.T, st map[string]any, want map[string]any) {
	t.Helper()
	got, _ := st["student"].(map[string]any)
	if want == nil {
		if st["student"] != nil {
			t.Errorf("student = %v, want null", st["student"])
		}
		return
	}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("student = %v, want %v", got, want)
			return
		}
	}
}

// On a lab computer, the signed-in roster student; nobody when signed out
// or a guest, and nobody once the roster is deleted (K2).
func TestStudentOnLabComputer(t *testing.T) {
	m := newModesEnv(t)
	f := newFakeSchool(t)
	until := m.clock.Now().Add(time.Hour).UTC().Format(time.RFC3339)
	f.set(func(f *fakeSchool) { f.config["valid_until"] = until })
	m.want(m.enrolCode(f, "school_lab"), 200, "")
	m.poll()
	wantStudent(t, m.state(), nil)

	m.want(m.do("POST", "/v1/lab/signin", map[string]string{"student_id": "s-asha", "pin": stuPIN}), 200, "")
	wantStudent(t, m.state(), map[string]any{"name": "Asha Kumari", "class": "7", "section": "B"})
	m.want(m.do("POST", "/v1/lab/signout", map[string]any{}), 200, "")
	wantStudent(t, m.state(), nil)

	m.want(m.do("POST", "/v1/lab/signin", map[string]any{"guest": true}), 200, "")
	wantStudent(t, m.state(), nil)
	m.want(m.do("POST", "/v1/lab/signout", map[string]any{}), 200, "")

	// The booking ends while Ravi is signed in: the session goes on, but
	// his name and class are gone with the roster.
	m.want(m.do("POST", "/v1/lab/signin", map[string]string{"student_id": "s-ravi"}), 200, "")
	wantStudent(t, m.state(), map[string]any{"name": "Ravi Verma", "class": "7"})
	f.srv.Close()
	m.clock.Advance(time.Hour + time.Second)
	m.d.Tick(context.Background())
	st := m.state()
	wantStudent(t, st, nil)
	if lab, _ := st["lab"].(map[string]any); lab == nil || lab["session"] == nil {
		t.Errorf("the session ended with the roster: %v", st["lab"])
	}
}

// On a family computer, the active student profile; nobody in the picker
// or the Parent corner, or without profiles.
func TestStudentFromProfile(t *testing.T) {
	e := newEnv(t)
	e.onboard()
	e.d.Tick(context.Background())
	wantStudent(t, e.state().body, nil)

	useProfile(t, `{"schema":1,"profile":"asha","user":"kp-asha","kind":"student","name":"Asha","class":7}`)
	e.d.Tick(context.Background())
	st := e.state().body
	wantStudent(t, st, map[string]any{"name": "Asha", "class": 7.0, "section": nil})

	useProfile(t, `{"schema":1,"profile":"ravi","user":"kp-ravi","kind":"student","name":"Ravi"}`)
	e.d.Tick(context.Background())
	wantStudent(t, e.state().body, map[string]any{"name": "Ravi", "class": nil})

	useProfile(t, `{"schema":1,"profile":"amma","user":"kp-amma","kind":"parent","name":"Amma"}`)
	e.d.Tick(context.Background())
	wantStudent(t, e.state().body, nil)

	useProfile(t, `{"schema":1,"profile":null,"user":"khoj-greeter"}`)
	e.d.Tick(context.Background())
	wantStudent(t, e.state().body, nil)
}
