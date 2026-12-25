package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func writeAnswer(t *testing.T, priv ed25519.PrivateKey, a answer, tamper bool) string {
	t.Helper()
	payload, _ := json.Marshal(a)
	sig := ed25519.Sign(priv, payload)
	if tamper {
		payload, _ = json.Marshal(answer{Serial: "WD-REALDISK", Lang: a.Lang, NotAfter: a.NotAfter})
	}
	b, _ := json.Marshal(map[string]string{"answer": base64.StdEncoding.EncodeToString(payload), "sig": base64.StdEncoding.EncodeToString(sig)})
	p := filepath.Join(t.TempDir(), "answer.json")
	if err := os.WriteFile(p, b, 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

// Security review N1: an unattended install needs an answer signed with the build's test key, and not expired.
func TestAnswerFile(t *testing.T) {
	pub, priv, _ := ed25519.GenerateKey(rand.Reader)
	_, other, _ := ed25519.GenerateKey(rand.Reader)
	key := base64.StdEncoding.EncodeToString(pub)
	now := time.Date(2026, 12, 25, 12, 0, 0, 0, time.UTC)
	good := answer{Serial: "KHOJTEST01", Lang: "hi", NotAfter: now.Add(time.Hour)}

	c, err := readAnswer(writeAnswer(t, priv, good, false), key, now)
	if err != nil || c.Serial != "KHOJTEST01" || c.Lang != "hi" {
		t.Fatalf("good answer: %+v %v", c, err)
	}
	cases := map[string]struct {
		path, key string
	}{
		"release build (no key)": {writeAnswer(t, priv, good, false), ""},
		"another key":            {writeAnswer(t, other, good, false), key},
		"changed after signing":  {writeAnswer(t, priv, good, true), key},
		"expired":                {writeAnswer(t, priv, answer{Serial: "KHOJTEST01", NotAfter: now.Add(-time.Minute)}, false), key},
		"no expiry":              {writeAnswer(t, priv, answer{Serial: "KHOJTEST01"}, false), key},
		"no file":                {"/nonexistent/answer.json", key},
	}
	for name, c := range cases {
		if got, err := readAnswer(c.path, c.key, now); err == nil {
			t.Errorf("%s: accepted %+v", name, got)
		}
	}
}

func TestHasArg(t *testing.T) {
	if !hasArg("rw khoj.live khoj.installer.test", "khoj.installer.test") || hasArg("khoj.installer.testing", "khoj.installer.test") {
		t.Error("hasArg")
	}
}
