// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package policy

import "testing"

func TestUpdateFields(t *testing.T) {
	p := Default()
	if p.UpdateChannel != UpdateStable || p.UpdatesPaused || p.UpdateNightOnly || p.HealthReports {
		t.Errorf("defaults %+v", p)
	}
	for in, want := range map[string]string{`""`: "stable", `"dev"`: "canary", `"beta"`: "beta", `"canary"`: "canary"} {
		p, err := Parse([]byte(`{"version":1,"update_channel":` + in + `}`))
		if err != nil || p.UpdateChannel != want {
			t.Errorf("%s: %q %v", in, p.UpdateChannel, err)
		}
	}
	for _, in := range []string{`"nightly"`, `"Stable"`} {
		if _, err := Parse([]byte(`{"version":1,"update_channel":` + in + `}`)); err == nil {
			t.Errorf("%s accepted", in)
		}
	}
}

func TestFeedbackAlwaysAllowed(t *testing.T) {
	p, err := Parse([]byte(`{"version":1,"allowed_apps_version":2,"allowed_apps":["khoj-browser"]}`))
	if err != nil {
		t.Fatal(err)
	}
	if ok, _ := p.AppAllowed(FeedbackApp); !ok {
		t.Error("feedback refused")
	}
	p.ExamMode = true
	if ok, why := p.AppAllowed(FeedbackApp); ok || why != "exam_mode" {
		t.Errorf("feedback in exam mode: %v %q", ok, why)
	}
	if _, err := Parse([]byte(`{"version":1,"blocked_apps":["khoj-feedback"]}`)); err == nil {
		t.Error("feedback can be blocked")
	}
}
