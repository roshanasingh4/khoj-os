// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package volume

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
)

func TestParse(t *testing.T) {
	for in, want := range map[string]State{
		"Volume: 0.40\n":         {40, false},
		"Volume: 0.40 [MUTED]\n": {40, true},
		"Volume: 1.00":           {100, false},
		"Volume: 1.50":           {100, false},
		"Volume: 0.005":          {1, false},
	} {
		got, err := Parse(in)
		if err != nil || got != want {
			t.Errorf("Parse(%q) = %v, %v; want %v", in, got, err, want)
		}
	}
	for _, in := range []string{"", "Volume:", "Volume: x", "Volume: -1", "Mute"} {
		if _, err := Parse(in); err == nil {
			t.Errorf("Parse(%q) worked", in)
		}
	}
}

type fakeRun struct {
	seat, session string
	vol           string
	calls         [][]string
	as            []*User
}

func (f *fakeRun) run(_ context.Context, as *User, name string, args ...string) ([]byte, error) {
	call := append([]string{name}, args...)
	f.calls = append(f.calls, call)
	f.as = append(f.as, as)
	switch {
	case name == "loginctl" && args[0] == "show-seat":
		return []byte(f.seat), nil
	case name == "loginctl" && args[0] == "show-session":
		return []byte(f.session), nil
	case name == "wpctl" && as != nil && args[0] == "get-volume":
		return []byte(f.vol), nil
	case name == "wpctl" && as != nil:
		return nil, nil
	}
	return nil, errors.New("unexpected " + strings.Join(call, " "))
}

func TestSetRunsInTheSession(t *testing.T) {
	f := &fakeRun{seat: "3\n", session: "Name=student\nUser=1001\nState=active\n", vol: "Volume: 0.55 [MUTED]\n"}
	w := WPCtl{Run: f.run, LookupGID: func(string) (string, error) { return "1001", nil }}
	p, m := 150, true
	st, err := w.Set(context.Background(), &p, &m)
	if err != nil || st != (State{55, true}) {
		t.Fatalf("Set = %v, %v", st, err)
	}
	want := [][]string{
		{"wpctl", "set-volume", "-l", "1.0", Sink, "100%"},
		{"wpctl", "set-mute", Sink, "1"},
		{"wpctl", "get-volume", Sink},
	}
	if got := f.calls[2:]; !slices.EqualFunc(got, want, slices.Equal) {
		t.Errorf("calls %q", got)
	}
	if f.as[0] != nil || f.as[1] != nil {
		t.Error("loginctl ran as the user")
	}
	for _, as := range f.as[2:] {
		if as == nil || as.UID != 1001 || as.GID != 1001 || !slices.Contains(as.Env, "XDG_RUNTIME_DIR=/run/user/1001") {
			t.Errorf("wpctl ran as %+v", as)
		}
	}
}

func TestNoSession(t *testing.T) {
	for _, f := range []*fakeRun{
		{seat: "\n"},
		{seat: "3\n", session: "Name=root\nUser=0\nState=active\n"},
		{seat: "3\n", session: "Name=student\nUser=1001\nState=closing\n"},
		{seat: "3\n", session: "Name=-rf\nUser=1001\n"},
		{seat: "../x\n"},
	} {
		w := WPCtl{Run: f.run, LookupGID: func(string) (string, error) { return "1001", nil }}
		if _, err := w.Get(context.Background()); !errors.Is(err, ErrNoSession) {
			t.Errorf("%+v: %v", f, err)
		}
	}
}
