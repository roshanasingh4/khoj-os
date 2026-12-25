// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package state

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadMissingGivesNew(t *testing.T) {
	s := Store{Dir: t.TempDir()}
	st, err := s.Load()
	if err != nil {
		t.Fatal(err)
	}
	if st.Onboarded || st.Linked || st.Mode != "home" || st.Language != "en" || st.UsageSeconds == nil {
		t.Errorf("new state: %+v", st)
	}
}

func TestSaveLoad(t *testing.T) {
	s := Store{Dir: t.TempDir()}
	st := New()
	st.Onboarded = true
	st.DeviceName = "Lab PC 4"
	st.PINHash = "pbkdf2-sha256$1000$x$y"
	st.UsageSeconds["2026-12-25"] = 125
	st.Policy.ExamMode = true
	if err := s.Save(st); err != nil {
		t.Fatal(err)
	}
	fi, err := os.Stat(filepath.Join(s.Dir, StateFile))
	if err != nil {
		t.Fatal(err)
	}
	if fi.Mode().Perm() != 0o600 {
		t.Errorf("state file mode %v, want 0600", fi.Mode().Perm())
	}
	got, err := s.Load()
	if err != nil {
		t.Fatal(err)
	}
	if !got.Onboarded || got.DeviceName != "Lab PC 4" || got.UsageSeconds["2026-12-25"] != 125 || !got.Policy.ExamMode {
		t.Errorf("loaded %+v", got)
	}
}

func TestUnreadableStateIsKept(t *testing.T) {
	for name, data := range map[string]string{
		"garbage":    "{not json",
		"bad policy": `{"schema":1,"onboarded":true,"policy":{"version":7}}`,
		"no schema":  `{"onboarded":true}`,
	} {
		s := Store{Dir: t.TempDir()}
		path := filepath.Join(s.Dir, StateFile)
		if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
			t.Fatal(err)
		}
		st, err := s.Load()
		if !errors.Is(err, ErrUnreadable) || st != nil {
			t.Errorf("%s: Load = %+v, %v; want ErrUnreadable", name, st, err)
		}
		if got, _ := os.ReadFile(path); string(got) != data {
			t.Errorf("%s: file changed", name)
		}
	}
}

func TestNewerSchema(t *testing.T) {
	s := Store{Dir: t.TempDir()}
	data := `{"schema":2,"onboarded":true,"pin_hash":"h","policy":{"version":1,"new_field":true},"usage_seconds":{"2026-12-25":60}}`
	if err := os.WriteFile(filepath.Join(s.Dir, StateFile), []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
	st, err := s.Load()
	if !errors.Is(err, ErrNewerSchema) || st == nil || !st.Onboarded || st.PINHash != "h" {
		t.Errorf("Load = %+v, %v", st, err)
	}
}

func TestDeviceIDStable(t *testing.T) {
	s := Store{Dir: t.TempDir()}
	a, err := s.DeviceID()
	if err != nil {
		t.Fatal(err)
	}
	if !uuidRE.MatchString(a) {
		t.Errorf("device id %q is not a v4 UUID", a)
	}
	b, _ := s.DeviceID()
	if a != b {
		t.Errorf("device id changed: %s then %s", a, b)
	}
	// Survives losing the state file.
	_ = os.Remove(filepath.Join(s.Dir, StateFile))
	if c, _ := s.DeviceID(); c != a {
		t.Error("device id changed after state reset")
	}
	fi, _ := os.Stat(filepath.Join(s.Dir, DeviceIDFile))
	if fi.Mode().Perm() != 0o600 {
		t.Errorf("device-id mode %v", fi.Mode().Perm())
	}
}

func TestDeviceIDReplacesGarbage(t *testing.T) {
	s := Store{Dir: t.TempDir()}
	_ = os.WriteFile(filepath.Join(s.Dir, DeviceIDFile), []byte("garbage\n"), 0o600)
	id, err := s.DeviceID()
	if err != nil || !uuidRE.MatchString(id) {
		t.Errorf("DeviceID = %q, %v", id, err)
	}
}

func TestNewUUIDUnique(t *testing.T) {
	seen := map[string]bool{}
	for range 100 {
		id, err := NewUUID()
		if err != nil || !uuidRE.MatchString(id) || seen[id] {
			t.Fatalf("NewUUID = %q, %v", id, err)
		}
		seen[id] = true
	}
}

func TestToken(t *testing.T) {
	s := Store{Dir: t.TempDir()}
	if tok, err := s.Token(); tok != "" || err != nil {
		t.Errorf("no token: %q %v", tok, err)
	}
	tok := strings.Repeat("A", 43)
	if err := s.SaveToken(tok); err != nil {
		t.Fatal(err)
	}
	fi, err := os.Stat(filepath.Join(s.Dir, TokenFile))
	if err != nil {
		t.Fatal(err)
	}
	if fi.Mode().Perm() != 0o600 {
		t.Errorf("token mode %v, want 0600", fi.Mode().Perm())
	}
	if got, _ := s.Token(); got != tok {
		t.Errorf("token %q", got)
	}
	if err := s.DeleteToken(); err != nil {
		t.Fatal(err)
	}
	if got, _ := s.Token(); got != "" {
		t.Error("token not deleted")
	}
	if err := s.DeleteToken(); err != nil {
		t.Errorf("deleting a missing token: %v", err)
	}
}
