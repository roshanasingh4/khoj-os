// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package pin

import (
	"strings"
	"testing"
	"time"
)

func TestHashAndVerify(t *testing.T) {
	Iterations = MinIterations
	t.Cleanup(func() { Iterations = DefaultIterations })
	h, err := Hash("2468")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(h, "pbkdf2-sha256$1000$") {
		t.Errorf("hash format: %s", h)
	}
	if strings.Contains(h, "2468") {
		t.Error("hash contains the PIN")
	}
	if !Verify("2468", h) {
		t.Error("right PIN refused")
	}
	for _, wrong := range []string{"2469", "", "24680", "2468 "} {
		if Verify(wrong, h) {
			t.Errorf("wrong PIN %q accepted", wrong)
		}
	}
	h2, _ := Hash("2468")
	if h == h2 {
		t.Error("two hashes of one PIN are equal: no salt")
	}
}

func TestDefaultIterationsVerify(t *testing.T) {
	if testing.Short() {
		t.Skip("slow")
	}
	start := time.Now()
	h, err := Hash("135790")
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("one PBKDF2-SHA256 hash with %d iterations took %v", DefaultIterations, time.Since(start))
	if !strings.HasPrefix(h, "pbkdf2-sha256$600000$") {
		t.Errorf("default iterations not used: %s", h)
	}
	if !Verify("135790", h) {
		t.Error("right PIN refused")
	}
}

func TestVerifyRejectsMalformed(t *testing.T) {
	Iterations = MinIterations
	t.Cleanup(func() { Iterations = DefaultIterations })
	h, _ := Hash("2468")
	parts := strings.Split(h, "$")
	bad := []string{
		"",
		"2468",
		"sha1$1000$" + parts[2] + "$" + parts[3],
		"pbkdf2-sha256$10$" + parts[2] + "$" + parts[3],
		"pbkdf2-sha256$99999999$" + parts[2] + "$" + parts[3],
		"pbkdf2-sha256$x$" + parts[2] + "$" + parts[3],
		"pbkdf2-sha256$1000$!!$" + parts[3],
		"pbkdf2-sha256$1000$" + parts[2] + "$" + parts[3][:10],
		h + "$extra",
	}
	for _, b := range bad {
		if Verify("2468", b) {
			t.Errorf("accepted malformed hash %q", b)
		}
	}
}

func TestValidate(t *testing.T) {
	for _, ok := range []string{"2468", "246813", "1357", "8642", "my secret pin", "पिन१२३४", "1111a", strings.Repeat("ab", 32)} {
		if err := Validate(ok); err != nil {
			t.Errorf("Validate(%q) = %v", ok, err)
		}
	}
	for _, bad := range []string{"", "123", strings.Repeat("a", 65), "12\n34", "12\x0034", string([]byte{0xff, 0xfe, 0xfd, 0xfc})} {
		if err := Validate(bad); err != ErrBadPIN {
			t.Errorf("Validate(%q) = %v, want ErrBadPIN", bad, err)
		}
	}
	for _, weak := range []string{"0000", "999999", "1234", "0123", "123456", "4321", "9876", "1987", "2011", "2099", "1900"} {
		if err := Validate(weak); err != ErrWeakPIN {
			t.Errorf("Validate(%q) = %v, want ErrWeakPIN", weak, err)
		}
	}
}

func TestLockout(t *testing.T) {
	now := time.Date(2026, 12, 25, 10, 0, 0, 0, time.UTC)
	var l Lockout
	for i := 1; i < FreeTries; i++ {
		l.Fail(now)
		if w := l.Wait(now); w != 0 {
			t.Fatalf("wait after %d wrong PINs: %v", i, w)
		}
	}
	waits := []time.Duration{30 * time.Second, time.Minute, 2 * time.Minute, 4 * time.Minute, 8 * time.Minute,
		16 * time.Minute, 32 * time.Minute, time.Hour, time.Hour, time.Hour}
	for i, want := range waits {
		l.Fail(now)
		if got := l.Wait(now); got != want {
			t.Errorf("wrong PIN %d: wait %v, want %v", FreeTries+i, got, want)
		}
		if l.Wait(now.Add(want)) != 0 {
			t.Errorf("still waiting after %v", want)
		}
	}
	l.Succeed()
	if l.Failures != 0 || l.Wait(now) != 0 {
		t.Errorf("not reset: %+v", l)
	}
}
