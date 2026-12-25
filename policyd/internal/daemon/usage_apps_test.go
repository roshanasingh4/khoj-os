// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package daemon

import (
	"strings"
	"testing"
)

func TestUsageApps(t *testing.T) {
	e := newEnv(t)
	e.onboard()
	e.d.mu.Lock()
	e.d.st.AppUsageSeconds["2026-12-25"] = map[string]int64{"khoj-wiki": 300, "khoj-browser": 125, "khoj-tutor": 30}
	e.d.mu.Unlock()
	r := e.do("GET", "/v1/usage/apps?date=2026-12-25", nil)
	e.want(r, 200, "")
	if !strings.Contains(r.raw, `{"date":"2026-12-25","apps":{"khoj-browser":2,"khoj-wiki":5}}`) {
		t.Errorf("today %s", r.raw)
	}
	r = e.do("GET", "/v1/usage/apps?date=2026-12-20", nil)
	e.want(r, 200, "")
	if !strings.Contains(r.raw, `{"date":"2026-12-20","apps":{}}`) {
		t.Errorf("a kept day with nothing %s", r.raw)
	}
	e.want(e.do("GET", "/v1/usage/apps?date=2026-10-01", nil), 404, "not_kept")
	e.want(e.do("GET", "/v1/usage/apps?date=2026-12-26", nil), 404, "not_kept")
	e.want(e.do("GET", "/v1/usage/apps?date=25-12-2026", nil), 400, "bad_date")
	e.want(e.do("GET", "/v1/usage/apps", nil), 400, "bad_date")
	e.want(e.call(e.api, "GET", "/v1/usage/apps?date=2026-12-25", nil, "Origin", "http://127.0.0.1:8730"), 403, "forbidden_origin")
}
