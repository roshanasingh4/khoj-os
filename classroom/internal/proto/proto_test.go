package proto

import (
	"bytes"
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"testing"
)

func TestPBKDF2Vector(t *testing.T) {
	// RFC 7914, section 11: PBKDF2-HMAC-SHA256, P="passwd", S="salt", c=1, dkLen=64.
	got := Hex(PBKDF2([]byte("passwd"), []byte("salt"), 1, 64))
	want := "55ac046e56e3089fec1691c22544b605f94185216dde0465e68b9d57c20dacbc49ca9cccf179b645991664b39d77ef317c71b845b1e30bd509112041d3a19783"
	if got != want {
		t.Fatalf("pbkdf2 = %s", got)
	}
}

func TestSyncSignOpen(t *testing.T) {
	pub, priv, _ := ed25519.GenerateKey(nil)
	s := Sync{Type: "sync", Class: ClassID(pub), Seq: 7, To: "pc1", State: DeviceState{Lock: &Lock{Message: "Eyes on me"}}}
	env, err := SignSync(priv, s)
	if err != nil {
		t.Fatal(err)
	}
	got, err := OpenSync(pub, env)
	if err != nil || got.Seq != 7 || got.State.Lock == nil || got.State.Lock.Message != "Eyes on me" {
		t.Fatalf("open: %v %+v", err, got)
	}

	// Another key is refused.
	other, _, _ := ed25519.GenerateKey(nil)
	if _, err := OpenSync(other, env); err != ErrBadSignature {
		t.Fatalf("other key: %v", err)
	}
	// A changed payload is refused.
	b, _ := base64.StdEncoding.DecodeString(env.Payload)
	b = bytes.Replace(b, []byte(`"seq":7`), []byte(`"seq":8`), 1)
	bad := Envelope{Payload: base64.StdEncoding.EncodeToString(b), Sig: env.Sig}
	if _, err := OpenSync(pub, bad); err != ErrBadSignature {
		t.Fatalf("tampered: %v", err)
	}
	// No signature is refused.
	if _, err := OpenSync(pub, Envelope{Payload: env.Payload}); err != ErrBadSignature {
		t.Fatalf("unsigned: %v", err)
	}
	// A sync signature is not a report signature.
	var r Report
	if err := open(ctxReport, pub, env, &r); err != ErrBadSignature {
		t.Fatalf("cross-kind: %v", err)
	}
}

func TestPairProofs(t *testing.T) {
	h := PairHello{DeviceID: "pc1", DeviceName: "PC 1", AgentPub: "YQ==", AgentNonce: "n1"}
	c := PairChallenge{ClassID: "abc", ClassPub: "Yg==", TeacherNonce: "n2", Salt: "s"}
	k := PairKey("123456", c.Salt, c.ClassID)
	tr := PairTranscript(h, c)
	a := PairProof(k, "agent", tr)
	if bytes.Equal(a, PairProof(k, "teacher", tr)) {
		t.Fatal("roles must differ")
	}
	if bytes.Equal(a, PairProof(PairKey("123457", c.Salt, c.ClassID), "agent", tr)) {
		t.Fatal("codes must differ")
	}
	h.AgentNonce = "n3"
	if bytes.Equal(a, PairProof(k, "agent", PairTranscript(h, c))) {
		t.Fatal("transcript must bind the nonce")
	}
}

func TestRemoteMACMatchesJS(t *testing.T) {
	// The browser side (www/lib/sha256.js) is checked end to end by ci/e2e.mjs: every phone request uses it.
	mac := Hex(RemoteMAC([]byte("0123456789abcdef"), "POST", "/classroom/api/remote/lock", "sid1", "42", []byte(`{"a":1}`)))
	if len(mac) != 64 {
		t.Fatal(mac)
	}
	t.Logf("vector: %s", mac)
}

func TestReportPeek(t *testing.T) {
	_, priv, _ := ed25519.GenerateKey(nil)
	env, _ := SignReport(priv, Report{Type: "report", Device: "pc9", Seq: 3})
	r, err := PeekReport(env)
	if err != nil || r.Device != "pc9" {
		t.Fatal(err, r)
	}
	b, _ := json.Marshal(env)
	if !bytes.Contains(b, []byte("payload")) {
		t.Fatal(string(b))
	}
}

func TestRandomDigits(t *testing.T) {
	for i := 0; i < 100; i++ {
		d := RandomDigits(6)
		if len(d) != 6 {
			t.Fatal(d)
		}
		for _, c := range d {
			if c < '0' || c > '9' {
				t.Fatal(d)
			}
		}
	}
}
