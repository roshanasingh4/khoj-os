package ctl

import (
	"crypto/ed25519"
	"encoding/base64"
	"testing"
	"time"
)

func TestHubTime(t *testing.T) {
	s, _, _ := setup(t)
	s.now = func() time.Time { return time.Date(2026, 12, 25, 8, 30, 0, 123000000, time.UTC) }
	key, err := base64.StdEncoding.DecodeString(s.TimePublicKey())
	if err != nil || len(key) != ed25519.PublicKeySize {
		t.Fatalf("public key %q", s.TimePublicKey())
	}
	nonce := "00112233445566778899aabbccddeeff"
	w, m := call(s, "GET", "/time/v1?nonce="+nonce, "", nil)
	if w.Code != 200 || m["nonce"] != nonce || m["time"] != "2026-12-25T08:30:00.123Z" {
		t.Fatalf("GET /time/v1: %d %v", w.Code, m)
	}
	sig, _ := base64.StdEncoding.DecodeString(m["sig"].(string))
	// The same message khoj-policyd checks (policyd/internal/clock/hub.go, HubTimeMessage).
	if !ed25519.Verify(key, []byte("khoj-hub-time/1\n"+nonce+"\n"+m["time"].(string)), sig) {
		t.Fatal("signature does not verify")
	}
	for _, bad := range []string{"", "abc", "00112233445566778899AABBCCDDEEFF", nonce + "00"} {
		if w, _ := call(s, "GET", "/time/v1?nonce="+bad, "", nil); w.Code != 400 {
			t.Errorf("nonce %q: %d, want 400", bad, w.Code)
		}
	}
	if _, st := call(s, "GET", "/v1/status", "", nil); st["time_key"] != s.TimePublicKey() {
		t.Errorf("status time_key = %v", st["time_key"])
	}
	// The key survives a restart.
	again, err := New(s.cfg)
	if err != nil || again.TimePublicKey() != s.TimePublicKey() {
		t.Fatalf("key changed after a restart: %v", err)
	}
}
