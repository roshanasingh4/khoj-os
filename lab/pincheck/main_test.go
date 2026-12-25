package main

import (
	"crypto/pbkdf2"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func hashFor(t *testing.T, pin string, iter int) string {
	t.Helper()
	salt := []byte("0123456789abcdef")
	key, err := pbkdf2.Key(sha256.New, pin, salt, iter, keyLen)
	if err != nil {
		t.Fatal(err)
	}
	enc := base64.RawURLEncoding
	return fmt.Sprintf("%s$%d$%s$%s", prefix, iter, enc.EncodeToString(salt), enc.EncodeToString(key))
}

func writeState(t *testing.T, dir string, st map[string]any) string {
	t.Helper()
	b, err := json.Marshal(st)
	if err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(dir, "state.json")
	if err := os.WriteFile(p, b, 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestVerify(t *testing.T) {
	h := hashFor(t, "4826", minIterations)
	if !verify("4826", h) {
		t.Fatal("right PIN refused")
	}
	if verify("4827", h) {
		t.Fatal("wrong PIN accepted")
	}
	for _, bad := range []string{
		"", "4826", strings.Replace(h, prefix, "pbkdf2-sha1", 1),
		strings.Replace(h, "$1000$", "$999$", 1), strings.Replace(h, "$1000$", "$x$", 1),
		h + "$", h[:len(h)-4],
	} {
		if verify("4826", bad) {
			t.Fatalf("accepted a bad hash %q", bad)
		}
	}
}

func TestCheckGuardianAndAdmin(t *testing.T) {
	dir := t.TempDir()
	sp := writeState(t, dir, map[string]any{
		"pin_hash":       hashFor(t, "4826", minIterations),
		"admin_pin_hash": hashFor(t, "school-9137", minIterations),
	})
	lp := filepath.Join(dir, "lock", "lockout.json")
	now := time.Unix(1_800_000_000, 0)
	for pin, want := range map[string]int{"4826": exitOK, "school-9137": exitOK, "0000": exitWrong} {
		if got, msg := check(sp, lp, pin, false, now); got != want {
			t.Fatalf("PIN %q: got %d (%s), want %d", pin, got, msg, want)
		}
	}
}

func TestCheckLockout(t *testing.T) {
	dir := t.TempDir()
	sp := writeState(t, dir, map[string]any{"pin_hash": hashFor(t, "4826", minIterations)})
	lp := filepath.Join(dir, "lockout.json")
	now := time.Unix(1_800_000_000, 0)
	for i := 0; i < freeTries; i++ {
		if got, _ := check(sp, lp, "1111", false, now); got != exitWrong {
			t.Fatalf("try %d: got %d, want wrong", i+1, got)
		}
	}
	// Locked now, even for the right PIN.
	if got, msg := check(sp, lp, "4826", false, now); got != exitLocked || msg != "30" {
		t.Fatalf("got %d %q, want locked 30", got, msg)
	}
	later := now.Add(31 * time.Second)
	if got, _ := check(sp, lp, "4826", false, later); got != exitOK {
		t.Fatalf("after the wait the right PIN got %d", got)
	}
	if l := readLockout(lp); l.Failures != 0 {
		t.Fatalf("count not reset: %+v", l)
	}
}

func TestCheckHonoursPolicydLockout(t *testing.T) {
	dir := t.TempDir()
	now := time.Unix(1_800_000_000, 0)
	sp := writeState(t, dir, map[string]any{
		"pin_hash":    hashFor(t, "4826", minIterations),
		"pin_lockout": map[string]any{"failures": 7, "until": now.Add(2 * time.Minute)},
	})
	if got, _ := check(sp, filepath.Join(dir, "l.json"), "4826", false, now); got != exitLocked {
		t.Fatalf("got %d, want locked", got)
	}
}

func TestCheckNoHash(t *testing.T) {
	dir := t.TempDir()
	lp := filepath.Join(dir, "l.json")
	if got, _ := check(filepath.Join(dir, "missing.json"), lp, "4826", false, time.Now()); got != exitNoHash {
		t.Fatalf("missing state: got %d", got)
	}
	bad := filepath.Join(dir, "bad.json")
	if err := os.WriteFile(bad, []byte("{not json"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got, _ := check(bad, lp, "4826", false, time.Now()); got != exitNoHash {
		t.Fatalf("damaged state: got %d", got)
	}
	empty := writeState(t, dir, map[string]any{"onboarded": true})
	if got, _ := check(empty, lp, "4826", false, time.Now()); got != exitNoHash {
		t.Fatalf("no hash: got %d", got)
	}
}

func TestReadPIN(t *testing.T) {
	if p, err := readPIN(strings.NewReader("4826\r\n")); err != nil || p != "4826" {
		t.Fatalf("got %q %v", p, err)
	}
	if _, err := readPIN(strings.NewReader("\n")); err == nil {
		t.Fatal("empty PIN accepted")
	}
}

func TestCheckAdminOnly(t *testing.T) {
	dir := t.TempDir()
	sp := writeState(t, dir, map[string]any{
		"pin_hash":       hashFor(t, "4826", minIterations),
		"admin_pin_hash": hashFor(t, "school-9137", minIterations),
	})
	lp := filepath.Join(dir, "l.json")
	now := time.Unix(1_800_000_000, 0)
	if got, _ := check(sp, lp, "4826", true, now); got != exitWrong {
		t.Fatalf("guardian PIN with -admin: got %d, want wrong", got)
	}
	if got, _ := check(sp, lp, "school-9137", true, now); got != exitOK {
		t.Fatalf("admin PIN with -admin: got %d", got)
	}
	noAdmin := writeState(t, t.TempDir(), map[string]any{"pin_hash": hashFor(t, "4826", minIterations)})
	if got, _ := check(noAdmin, lp, "4826", true, now); got != exitNoHash {
		t.Fatalf("no admin hash with -admin: got %d, want no hash", got)
	}
}
