// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package state

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/roshanasingh4/khoj-os/policyd/internal/pin"
)

func setUpStore(t *testing.T, p string) Store {
	t.Helper()
	pin.Iterations = pin.MinIterations
	s := Store{Dir: t.TempDir()}
	st := New()
	st.Onboarded = true
	h, err := pin.Hash(p)
	if err != nil {
		t.Fatal(err)
	}
	st.PINHash = h
	if err := s.Save(st); err != nil {
		t.Fatal(err)
	}
	return s
}

func TestCheckPINOffline(t *testing.T) {
	s := setUpStore(t, "2468")
	now := time.Date(2026, 12, 25, 10, 0, 0, 0, time.UTC)
	if c, err := s.CheckPINOffline("2468", now); err != nil || c.Result != PINRight {
		t.Fatalf("right PIN: %+v %v", c, err)
	}
	for i := 1; i < pin.FreeTries; i++ {
		c, err := s.CheckPINOffline("1357", now)
		if err != nil || c.Result != PINWrong || c.AttemptsLeft != pin.FreeTries-i {
			t.Fatalf("wrong PIN %d: %+v %v", i, c, err)
		}
	}
	if c, _ := s.CheckPINOffline("1357", now); c.Result != PINWrong || c.Wait != pin.FirstWait {
		t.Fatalf("last free try: %+v", c)
	}
	// Locked, even for the right PIN, and the lockout is in the file the
	// daemon reads.
	if c, _ := s.CheckPINOffline("2468", now.Add(10*time.Second)); c.Result != PINLocked || c.Wait != 20*time.Second {
		t.Fatalf("locked: %+v", c)
	}
	st, err := s.Load()
	if err != nil || st.PINLockout.Failures != pin.FreeTries {
		t.Fatalf("lockout not kept: %+v %v", st.PINLockout, err)
	}
	if c, _ := s.CheckPINOffline("2468", now.Add(31*time.Second)); c.Result != PINRight {
		t.Fatalf("after the wait: %+v", c)
	}
	if st, _ := s.Load(); st.PINLockout.Failures != 0 || !st.Onboarded {
		t.Errorf("after success: %+v", st.PINLockout)
	}
	if c, _ := s.CheckPINOffline("", now.Add(time.Hour)); c.Result != PINWrong {
		t.Errorf("empty PIN: %+v", c)
	}
}

func TestCheckPINOfflineKeepsOtherFields(t *testing.T) {
	s := setUpStore(t, "2468")
	path := filepath.Join(s.Dir, StateFile)
	var raw map[string]any
	data, _ := os.ReadFile(path)
	_ = json.Unmarshal(data, &raw)
	raw["schema"] = 99
	raw["from_the_future"] = "kept"
	data, _ = json.Marshal(raw)
	_ = os.WriteFile(path, data, 0o600)
	if c, _ := s.CheckPINOffline("1357", time.Now()); c.Result != PINWrong {
		t.Fatal(c)
	}
	data, _ = os.ReadFile(path)
	if !strings.Contains(string(data), `"from_the_future": "kept"`) || !strings.Contains(string(data), `"schema": 99`) {
		t.Errorf("file rewritten:\n%s", data)
	}
	if fi, _ := os.Stat(path); fi.Mode().Perm() != 0o600 {
		t.Errorf("mode %v", fi.Mode())
	}
}

func TestCheckPINOfflineSetupStates(t *testing.T) {
	now := time.Now()
	s := Store{Dir: t.TempDir()}
	if c, _ := s.CheckPINOffline("2468", now); c.Result != NotSetUp {
		t.Errorf("no state: %+v", c)
	}
	if err := s.Save(New()); err != nil {
		t.Fatal(err)
	}
	if c, _ := s.CheckPINOffline("2468", now); c.Result != NotSetUp {
		t.Errorf("before onboarding: %+v", c)
	}
	path := filepath.Join(s.Dir, StateFile)
	for name, body := range map[string]string{
		"not json":    `{"onboarded": true, "pin_ha`,
		"no hash":     `{"schema":1,"onboarded":true}`,
		"bad hash":    `{"schema":1,"onboarded":true,"pin_hash":5}`,
		"bad lockout": `{"schema":1,"onboarded":true,"pin_hash":"pbkdf2-sha256$1$aa$bb","pin_lockout":"x"}`,
	} {
		_ = os.WriteFile(path, []byte(body), 0o600)
		if c, _ := s.CheckPINOffline("2468", now); c.Result != StateDamaged {
			t.Errorf("%s: %+v", name, c)
		}
	}
}
