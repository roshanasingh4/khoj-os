// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package period

import (
	"testing"
	"time"
)

func TestOf(t *testing.T) {
	cases := map[string]string{
		"2026-04-01": "2026-27-T1", "2026-07-31": "2026-27-T1", "2026-08-01": "2026-27-T2",
		"2026-11-30": "2026-27-T2", "2026-12-01": "2026-27-T3", "2027-03-31": "2026-27-T3", "2027-01-15": "2026-27-T3",
		"2099-04-01": "2099-00-T1",
	}
	for day, want := range cases {
		p, err := Of(day)
		if err != nil || p.ID != want {
			t.Errorf("%s: %s %v, want %s", day, p.ID, err, want)
		}
		q, err := Parse(p.ID)
		if err != nil || q != p {
			t.Errorf("parse %s: %+v %v", p.ID, q, err)
		}
		if !p.Contains(day) {
			t.Errorf("%s not in %s", day, p.ID)
		}
	}
	for _, bad := range []string{"2026-28-T1", "2026-27-T4", "2026-27", "../x"} {
		if _, err := Parse(bad); err == nil {
			t.Errorf("parsed %q", bad)
		}
	}
	p, _ := Parse("2026-27-T3")
	if p.Days() != 121 || p.Weeks() != 19 {
		t.Errorf("T3: %d days, %d weeks", p.Days(), p.Weeks())
	}
	if p.ClosedBy(time.Date(2027, 4, 14, 0, 0, 0, 0, time.UTC), 14) || !p.ClosedBy(time.Date(2027, 4, 15, 0, 0, 0, 0, time.UTC), 14) {
		t.Error("closing day")
	}
}
