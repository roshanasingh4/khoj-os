// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package daemon

import (
	"context"
	"testing"
)

func TestClassroomPortsFollowTheMode(t *testing.T) {
	for _, mode := range []string{"home", "school"} {
		e := newEnv(t)
		e.d.Tick(context.Background())
		if d, _ := e.fake.Last(); d.School {
			t.Errorf("%s: open before onboarding", mode)
		}
		e.want(e.do("POST", "/v1/onboarding", map[string]string{
			"mode": mode, "language": "en", "device_name": "PC", "guardian_pin": testPIN}), 200, "")
		e.d.Tick(context.Background())
		if d, _ := e.fake.Last(); d.School != (mode == "school") {
			t.Errorf("%s: School %v", mode, d.School)
		}
	}
}
