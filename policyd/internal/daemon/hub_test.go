// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package daemon

import (
	"context"
	"testing"
)

func TestHubPolicyField(t *testing.T) {
	e := newEnv(t)
	e.onboard()
	policyHub := func() any {
		r := e.do("GET", "/v1/state", nil)
		return r.body["policy"].(map[string]any)["hub"]
	}
	hubOff := func() bool {
		e.d.Tick(context.Background())
		d, _ := e.fake.Last()
		return d.HubOff
	}
	if h := policyHub(); h != "teacher" || hubOff() {
		t.Fatalf("default hub %v, off %v", h, hubOff())
	}
	e.want(e.putPolicy(map[string]any{"hub": "on"}), 200, "")
	if h := policyHub(); h != "on" || hubOff() {
		t.Fatalf("hub %v", h)
	}
	e.want(e.putPolicy(map[string]any{"hub": "off"}), 200, "")
	if h := policyHub(); h != "off" || !hubOff() {
		t.Fatalf("hub %v", h)
	}
	// Exam mode keeps the hub off; the stored setting is returned unchanged.
	e.want(e.putPolicy(map[string]any{"hub": "on", "exam_mode": true}), 200, "")
	if h := policyHub(); h != "on" || !hubOff() {
		t.Fatalf("exam mode: hub %v, off %v", h, hubOff())
	}
	e.want(e.putPolicy(map[string]any{"hub": "nonsense"}), 200, "")
	if h := policyHub(); h != "teacher" {
		t.Fatalf("unknown value read as %v", h)
	}
}
