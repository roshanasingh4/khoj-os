// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package daemon

import (
	"context"
	"testing"

	"github.com/roshanasingh4/khoj-os/policyd/internal/volume"
)

type fakeMixer struct {
	st      volume.State
	session bool
}

func (m *fakeMixer) Get(context.Context) (volume.State, error) {
	if !m.session {
		return volume.State{}, volume.ErrNoSession
	}
	return m.st, nil
}

func (m *fakeMixer) Set(_ context.Context, p *int, mu *bool) (volume.State, error) {
	if !m.session {
		return volume.State{}, volume.ErrNoSession
	}
	if p != nil {
		m.st.Percent = *p
	}
	if mu != nil {
		m.st.Muted = *mu
	}
	return m.st, nil
}

func TestVolume(t *testing.T) {
	e := newEnv(t)
	e.want(e.do("GET", "/v1/volume", nil), 404, "")

	m := &fakeMixer{st: volume.State{Percent: 40}}
	e.d.cfg.Mixer = m
	e.api, e.admin = e.d.Handler(), e.d.AdminHandler()
	e.want(e.do("GET", "/v1/volume", nil), 503, "no_session")
	m.session = true
	r := e.do("GET", "/v1/volume", nil)
	if r.code != 200 || r.body["percent"] != 40.0 || r.body["muted"] != false {
		t.Fatalf("get: %d %s", r.code, r.raw)
	}
	// No PIN needed, even before onboarding.
	r = e.do("POST", "/v1/volume", map[string]any{"muted": true})
	if r.code != 200 || r.body["percent"] != 40.0 || r.body["muted"] != true {
		t.Fatalf("mute: %d %s", r.code, r.raw)
	}
	r = e.do("POST", "/v1/volume", map[string]any{"percent": 70})
	if r.code != 200 || r.body["percent"] != 70.0 || r.body["muted"] != true {
		t.Fatalf("set: %d %s", r.code, r.raw)
	}
	e.want(e.do("POST", "/v1/volume", map[string]any{"percent": 101}), 400, "bad_percent")
	e.want(e.call(e.api, "POST", "/v1/volume", map[string]any{"percent": 0}, "Origin", "https://evil.example"), 403, "forbidden_origin")
	if m.st.Percent != 70 {
		t.Error("a web page set the volume")
	}
}
