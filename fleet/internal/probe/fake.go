// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package probe

import (
	"context"
	"encoding/json"
	"os"
	"time"

	"github.com/roshanasingh4/khoj-os/fleet/internal/record"
)

// FakeState is what a stand-in computer reports, for tests and CI.
type FakeState struct {
	BootID    string        `json:"boot_id"`
	OnBattery bool          `json:"on_battery"`
	Active    bool          `json:"active"` // someone is using it right now
	Health    record.Health `json:"health"`
}

// Fake is a Probe and Activity driven by a FakeState, either set directly
// or read from a JSON file on every call (so CI can change it while the
// agent runs).
type Fake struct {
	File  string
	State FakeState
	Now   func() time.Time
}

func (f *Fake) state() FakeState {
	if f.File != "" {
		if b, err := os.ReadFile(f.File); err == nil {
			var s FakeState
			if json.Unmarshal(b, &s) == nil {
				return s
			}
		}
	}
	return f.State
}

func (f *Fake) now() time.Time {
	if f.Now != nil {
		return f.Now()
	}
	return time.Now()
}

// Health implements Probe.
func (f *Fake) Health(context.Context) record.Health {
	h := f.state().Health
	h.SampledAt = f.now()
	return h
}

// OnBattery implements Probe.
func (f *Fake) OnBattery(context.Context) bool { return f.state().OnBattery }

// BootID implements Probe.
func (f *Fake) BootID() string { return f.state().BootID }

// LastInput implements Activity.
func (f *Fake) LastInput() time.Time {
	if f.state().Active {
		return f.now()
	}
	return time.Time{}
}
