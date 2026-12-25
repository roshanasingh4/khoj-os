// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package policy

import (
	"encoding/json"
	"testing"
)

func TestHubField(t *testing.T) {
	for _, c := range []struct{ in, want string }{
		{`{"version":1}`, HubTeacher},
		{`{"version":1,"hub":"off"}`, HubOff},
		{`{"version":1,"hub":"on"}`, HubOn},
		{`{"version":1,"hub":" ON "}`, HubOn},
		{`{"version":1,"hub":"teacher"}`, HubTeacher},
		{`{"version":1,"hub":"sometimes"}`, HubTeacher},
		{`{"version":1,"hub":""}`, HubTeacher},
	} {
		p, err := Parse([]byte(c.in))
		if err != nil {
			t.Fatalf("%s: %v", c.in, err)
		}
		if p.Hub != c.want || p.EffectiveHub() != c.want {
			t.Errorf("%s: hub %q, effective %q, want %q", c.in, p.Hub, p.EffectiveHub(), c.want)
		}
	}
	if Default().Hub != HubTeacher {
		t.Errorf("default hub %q", Default().Hub)
	}
}

func TestHubKeptAndReturned(t *testing.T) {
	p, err := Parse([]byte(`{"version":1,"hub":"on"}`))
	if err != nil {
		t.Fatal(err)
	}
	data, _ := json.Marshal(p)
	var back map[string]any
	_ = json.Unmarshal(data, &back)
	if back["hub"] != "on" {
		t.Errorf("hub not kept in JSON: %s", data)
	}
}

func TestExamModeKeepsHubOff(t *testing.T) {
	for _, h := range []string{"off", "teacher", "on"} {
		p, err := Parse([]byte(`{"version":1,"exam_mode":true,"hub":"` + h + `"}`))
		if err != nil {
			t.Fatal(err)
		}
		if p.EffectiveHub() != HubOff {
			t.Errorf("exam mode with hub %q: effective %q", h, p.EffectiveHub())
		}
		if p.Hub != h {
			t.Errorf("exam mode changed the stored hub %q to %q", h, p.Hub)
		}
	}
}
