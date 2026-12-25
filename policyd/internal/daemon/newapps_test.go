// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package daemon

import "testing"

// A policy with the old five-app list (from a dashboard that does not
// know the new apps) leaves them allowed; blocked_apps turns one off.
func TestOldAppListKeepsNewAppsAllowed(t *testing.T) {
	e := newEnv(t)
	e.onboard()
	e.want(e.putPolicy(map[string]any{
		"allowed_apps": []string{"khoj-browser", "khoj-books", "khoj-tutor", "khoj-coding", "khoj-wiki"},
		"blocked_apps": []string{"khoj-welcome-tour"},
	}), 200, "")
	for app, want := range map[string]bool{
		"khoj-lifeskills": true, "khoj-skills": true, "khoj-practice": true,
		"khoj-welcome-tour": false, "steam": false,
	} {
		r := e.do("GET", "/v1/apps/allowed?app="+app, nil)
		e.want(r, 200, "")
		if r.body["allowed"] != want {
			t.Errorf("%s: %s", app, r.raw)
		}
	}
	e.want(e.putPolicy(map[string]any{"allowed_apps_version": 2, "allowed_apps": []string{"khoj-browser"}}), 200, "")
	r := e.do("GET", "/v1/apps/allowed?app=khoj-practice", nil)
	if r.body["allowed"] != false {
		t.Errorf("practice left out of a version-2 list: %s", r.raw)
	}
}
