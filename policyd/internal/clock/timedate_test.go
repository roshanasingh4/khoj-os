// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package clock

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

type recorder struct {
	calls []string
	out   string
	err   map[string]error
}

func (r *recorder) run(_ context.Context, name string, args ...string) (string, error) {
	c := name + " " + strings.Join(args, " ")
	r.calls = append(r.calls, c)
	for k, err := range r.err {
		if strings.Contains(c, k) {
			return "", err
		}
	}
	return r.out, nil
}

func TestTimedated(t *testing.T) {
	ctx := context.Background()
	r := &recorder{out: "b true\n"}
	td := Timedated{Run: r.run}
	if ok, err := td.NTPSynced(ctx); !ok || err != nil {
		t.Errorf("synced: %v %v", ok, err)
	}
	r.out = "b false\n"
	if ok, _ := td.NTPSynced(ctx); ok {
		t.Error("b false read as synced")
	}
	r.calls = nil
	// No NTP service: SetNTP fails, the time is still set.
	r.err = map[string]error{"SetNTP": errors.New("NTP not supported")}
	when := time.Date(2026, 12, 25, 4, 30, 0, 0, time.UTC)
	if err := td.SetTime(ctx, when); err != nil {
		t.Fatal(err)
	}
	want := []string{
		"busctl --timeout=20 call org.freedesktop.timedate1 /org/freedesktop/timedate1 org.freedesktop.timedate1 SetNTP bb false false",
		"busctl --timeout=20 call org.freedesktop.timedate1 /org/freedesktop/timedate1 org.freedesktop.timedate1 SetTime xbb 1798173000000000 false false",
		"busctl --timeout=20 call org.freedesktop.timedate1 /org/freedesktop/timedate1 org.freedesktop.timedate1 SetNTP bb true false",
	}
	if strings.Join(r.calls, "\n") != strings.Join(want, "\n") {
		t.Errorf("calls:\n%s", strings.Join(r.calls, "\n"))
	}
	r.err = map[string]error{"SetTime": errors.New("denied")}
	if err := td.SetTime(ctx, when); err == nil {
		t.Error("SetTime error lost")
	}
	r.err, r.calls = nil, nil
	if err := td.SetTimezone(ctx, "Asia/Kolkata"); err != nil || !strings.HasSuffix(r.calls[0], "SetTimezone sb Asia/Kolkata false") {
		t.Errorf("zone: %v %q", err, r.calls)
	}
	if err := td.SetTimezone(ctx, "../../etc/passwd"); err == nil {
		t.Error("bad zone accepted")
	}
}

func TestValidZone(t *testing.T) {
	for zone, ok := range map[string]bool{
		"Asia/Kolkata": true, "UTC": true, "America/Argentina/Buenos_Aires": true,
		"": false, "Local": false, "Mars/Base": false, "/etc/localtime": false, "Asia/../UTC": false, "Asia/Kolkata;rm": false,
	} {
		if ValidZone(zone) != ok {
			t.Errorf("ValidZone(%q) = %v", zone, !ok)
		}
	}
}
