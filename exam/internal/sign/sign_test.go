package sign

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSealOpen(t *testing.T) {
	p := filepath.Join(t.TempDir(), "device.key")
	k, err := LoadOrCreate(p)
	if err != nil {
		t.Fatal(err)
	}
	k2, err := LoadOrCreate(p)
	if err != nil || PublicKey(k) != PublicKey(k2) {
		t.Fatal("key not kept")
	}
	if fi, _ := os.Stat(p); fi.Mode().Perm() != 0o600 {
		t.Errorf("key mode %v", fi.Mode())
	}
	env, err := Seal(k, map[string]int{"seq": 7})
	if err != nil {
		t.Fatal(err)
	}
	var v map[string]int
	if _, err := Open(env, &v); err != nil || v["seq"] != 7 {
		t.Fatalf("open: %v %v", err, v)
	}
	if !Verify(env.Key, env.Payload, env.Sig) {
		t.Fatal("verify")
	}
	bad := env
	bad.Payload = "eyJzZXEiOjh9" // {"seq":8}
	if _, err := Open(bad, &v); err == nil || Verify(bad.Key, bad.Payload, bad.Sig) {
		t.Fatal("tampered payload accepted")
	}
	if len(Fingerprint(env.Key)) != 12 {
		t.Error("fingerprint length")
	}
}

func TestChain(t *testing.T) {
	a := Chain("", []byte("one"))
	b := Chain(a, []byte("two"))
	if a == b || Chain(a, []byte("two")) != b || Chain("", []byte("two")) == b {
		t.Fatal("chain")
	}
}
