// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package school

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// Key is a test school key pair.
type Key struct {
	Pub  string
	priv ed25519.PrivateKey
}

func newKey(t *testing.T) Key {
	t.Helper()
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	return Key{Pub: base64.StdEncoding.EncodeToString(pub), priv: priv}
}

func (k Key) sign(ctx string, msg []byte) string {
	return base64.StdEncoding.EncodeToString(ed25519.Sign(k.priv, append([]byte(ctx), msg...)))
}

// writeSigned writes an enrolment file as school/ makes it; tamper changes
// the ownership after signing.
func writeSigned(t *testing.T, dir string, k Key, f map[string]any, tamper bool) string {
	t.Helper()
	str := func(k string) string { v, _ := f[k].(string); return v }
	f["khoj_enrolment"] = 1
	f["school_key"] = k.Pub
	f["signature"] = k.sign(CtxEnrolment, FileMessage(str("school_url"), str("enrolment_token"), str("ownership"), str("expires_at"), str("admin_pin_hash")))
	if tamper {
		f["ownership"] = "school_issued"
	}
	data, _ := json.Marshal(f)
	p := filepath.Join(dir, "khoj-enrol.json")
	if err := os.WriteFile(p, data, 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func fileFields() map[string]any {
	return map[string]any{"school_url": "https://school.example.in", "school_name": "Sunrise School", "lab_name": "Lab 2",
		"enrolment_token": "tok-0123456789abcdef", "ownership": "school_lab", "language": "hi"} // gitleaks:allow (made-up enrolment token)
}

func TestSignedEnrolmentFile(t *testing.T) {
	now := time.Date(2026, 12, 25, 10, 0, 0, 0, time.UTC)
	k, other := newKey(t), newKey(t)
	dir := t.TempDir()
	p := writeSigned(t, dir, k, fileFields(), false)
	f, err := ReadSigned(p, "", now)
	if err != nil {
		t.Fatal(err)
	}
	if f.SchoolURL != "https://school.example.in" || f.Ownership != Lab || f.SchoolKey != k.Pub || f.Language != "hi" || f.LabName != "Lab 2" {
		t.Errorf("file %+v", f)
	}
	// Pinned at first use: a file from another school is refused.
	if _, err := ReadSigned(p, other.Pub, now); !errors.Is(err, ErrKeyMismatch) {
		t.Errorf("other pinned key: %v", err)
	}
	if _, err := ReadSigned(p, k.Pub, now); err != nil {
		t.Errorf("same pinned key: %v", err)
	}
	// A changed payload no longer matches the signature.
	writeSigned(t, dir, k, fileFields(), true)
	if _, err := ReadSigned(p, "", now); !errors.Is(err, ErrBadSignature) {
		t.Errorf("tampered: %v", err)
	}
	// Unsigned files are refused.
	raw, _ := json.Marshal(map[string]any{"khoj_enrolment": 1, "school_url": "https://school.example.in",
		"enrolment_token": "tok-0123456789abcdef", "ownership": "school_lab"}) // gitleaks:allow (made-up enrolment token)
	_ = os.WriteFile(p, raw, 0o644)
	if _, err := ReadSigned(p, "", now); !errors.Is(err, ErrUnsigned) {
		t.Errorf("unsigned: %v", err)
	}
	// A signature by another key than the file's is refused.
	ff0 := fileFields()
	writeSigned(t, dir, other, ff0, false)
	data, _ := os.ReadFile(p)
	var m map[string]any
	_ = json.Unmarshal(data, &m)
	m["school_key"] = k.Pub
	data, _ = json.Marshal(m)
	_ = os.WriteFile(p, data, 0o644)
	if _, err := ReadSigned(p, "", now); !errors.Is(err, ErrBadSignature) {
		t.Errorf("wrong key: %v", err)
	}
	// Expired.
	ff := fileFields()
	ff["expires_at"] = now.Add(-time.Hour).Format(time.RFC3339)
	writeSigned(t, dir, k, ff, false)
	if _, err := ReadSigned(p, "", now); !errors.Is(err, ErrExpired) {
		t.Errorf("expired: %v", err)
	}
	// FindSigned looks through the patterns.
	writeSigned(t, dir, k, fileFields(), false)
	if f, _ := FindSigned([]string{filepath.Join(dir, "missing", "*.json"), filepath.Join(dir, "*.json")}, "", now); f == nil {
		t.Error("FindSigned did not find the file")
	}
}

func TestParseQR(t *testing.T) {
	base, code, err := ParseQR("https://school.example.in/khoj/enrol?code=abcd-efgh")
	if err != nil || base != "https://school.example.in/khoj" || code != "ABCDEFGH" {
		t.Errorf("%q %q %v", base, code, err)
	}
	for _, bad := range []string{"https://school.example.in/enrol", "http://school.example.in/enrol?code=ABCDEFGH",
		"https://school.example.in/other?code=ABCDEFGH", "https://school.example.in/enrol?code=ABCDEFGH&x=1", "KHOJ"} {
		if _, _, err := ParseQR(bad); err == nil {
			t.Errorf("%q accepted", bad)
		}
	}
}

func TestCards(t *testing.T) {
	secret := "s3cret-card-0123456789"
	sum := sha256.Sum256([]byte(secret))
	id, sec, ok := ParseCard("KHOJCARD1:stu-7:" + secret)
	if !ok || id != "stu-7" || sec != secret || !CardMatches(sec, hex.EncodeToString(sum[:])) {
		t.Errorf("card %q %q %v", id, sec, ok)
	}
	if CardMatches("wrong-secret-0123456789", hex.EncodeToString(sum[:])) || CardMatches(secret, "") {
		t.Error("wrong card matched")
	}
	for _, bad := range []string{"stu-7:" + secret, "KHOJCARD1:stu-7:short", "KHOJCARD1:bad id:" + secret} {
		if _, _, ok := ParseCard(bad); ok {
			t.Errorf("%q accepted", bad)
		}
	}
}

func TestParseConfig(t *testing.T) {
	c, err := ParseConfig([]byte(`{"school":{"id":"s1","name":"Sunrise"},"policy":{"version":1,"hub":"on"},
		"school_hours":[{"days":["mon"],"start":"08:00","end":"14:00"}],
		"roster":[{"id":"a1","name":"Asha Kumari","class":"7","section":"B","photo":"bm90IGEganBlZw=="}]}`))
	if err != nil {
		t.Fatal(err)
	}
	if !c.Lab.RestoreOnReboot || !c.Lab.Guest {
		t.Error("lab mode and guests must default on")
	}
	if c.Policy.Hub != "on" || len(c.SchoolHours) != 1 || c.Roster[0].Photo != "" {
		t.Errorf("config %+v", c)
	}
	if c, _ := ParseConfig([]byte(`{}`)); c.Policy.Hub != "teacher" {
		t.Error("a lab's hub must default to teacher")
	}
	for _, bad := range []string{`{"ownership":"family"}`, `{"roster":[{"id":"a","name":"A"},{"id":"a","name":"B"}]}`,
		`{"school_hours":[{"days":["xyz"],"start":"08:00","end":"09:00"}]}`, `{"policy":{"version":7}}`} {
		if _, err := ParseConfig([]byte(bad)); err == nil {
			t.Errorf("%s accepted", bad)
		}
	}
}

func TestLANAddressesAndAvahi(t *testing.T) {
	for _, ok := range []string{"http://192.168.1.10:8080", "http://lab-hub.local", "https://school.example.in"} {
		if _, err := NormalizeBase(ok, true); err != nil {
			t.Errorf("%s refused: %v", ok, err)
		}
	}
	for _, bad := range []string{"http://8.8.8.8", "http://school.example.in", "ftp://192.168.1.1"} {
		if _, err := NormalizeBase(bad, true); err == nil {
			t.Errorf("%s accepted", bad)
		}
	}
	if _, err := NormalizeBase("http://192.168.1.10", false); err == nil {
		t.Error("plain http accepted outside LAN pairing")
	}
	if !IsLANBase("http://192.168.1.10:8080") || IsLANBase("https://school.example.in") || IsLANBase("http://127.0.0.1:9") {
		t.Error("IsLANBase")
	}
	k := newKey(t)
	out := "+;eth0;IPv4;Lab\\0322 hub;_khoj-school._tcp;local\n" +
		"=;eth0;IPv4;Lab\\0322 hub;_khoj-school._tcp;local;hub.local;192.168.4.2;8742;\"v=1\" \"name=Sunrise School\" \"path=/\" \"pairing=1\" \"key=" + k.Pub + "\"\n" +
		"=;eth0;IPv4;Future;_khoj-school._tcp;local;f.local;192.168.4.9;8742;\"v=2\" \"key=" + k.Pub + "\"\n" +
		"=;eth0;IPv6;Lab\\0322 hub;_khoj-school._tcp;local;hub.local;fe80::1;8080;\"key=" + k.Pub + "\"\n" +
		"=;eth0;IPv4;No key;_khoj-school._tcp;local;x.local;192.168.4.3;80;\"name=X\"\n"
	hubs := ParseAvahi(out)
	if len(hubs) != 1 || hubs[0].Name != "Lab 2 hub" || hubs[0].URL != "http://192.168.4.2:8742" ||
		hubs[0].SchoolName != "Sunrise School" || hubs[0].SchoolKey != k.Pub || !hubs[0].Pairing {
		t.Errorf("hubs %+v", hubs)
	}
	if fp := Fingerprint(k.Pub); len(fp) != 19 {
		t.Errorf("fingerprint %q", fp)
	}
}

// lanTransport sends every request to srv, whatever its host, so tests can
// use a school-network address.
type lanTransport struct{ srv *httptest.Server }

func (l lanTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	u, _ := url.Parse(l.srv.URL)
	r = r.Clone(r.Context())
	r.URL.Scheme, r.URL.Host = u.Scheme, u.Host
	return http.DefaultTransport.RoundTrip(r)
}

// Over plain http on the school network, the configuration and a release
// must carry the school's signature: a fake hub can neither change the
// rules nor free a lab computer.
func TestLANConfigMustBeSigned(t *testing.T) {
	pub, priv, _ := ed25519.GenerateKey(rand.Reader)
	key := base64.StdEncoding.EncodeToString(pub)
	var status int
	var sign bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body := []byte(`{"school":{"id":"sch-1","name":"Sunrise School"},"policy":{"version":1}}`)
		if status == http.StatusGone {
			body = []byte(`{"error":"released"}`)
		}
		if sign {
			sig := ed25519.Sign(priv, append([]byte(CtxConfig), body...))
			w.Header().Set("X-Khoj-Signature", base64.StdEncoding.EncodeToString(sig))
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write(body)
	}))
	defer srv.Close()
	c := New("test")
	c.HTTP.Transport = lanTransport{srv}
	base := "http://192.168.4.2:8742"
	ctx := context.Background()

	status, sign = 200, false
	if _, err := c.FetchConfig(ctx, base, "tok", "", key); err == nil {
		t.Error("unsigned LAN config accepted")
	}
	sign = true
	if rep, err := c.FetchConfig(ctx, base, "tok", "", key); err != nil || rep.Config.School.Name != "Sunrise School" {
		t.Errorf("signed LAN config: %+v %v", rep, err)
	}
	status, sign = http.StatusGone, false
	if _, err := c.FetchConfig(ctx, base, "tok", "", key); err == nil || errors.Is(err, ErrReleased) {
		t.Errorf("unsigned LAN release: %v", err)
	}
	sign = true
	if _, err := c.FetchConfig(ctx, base, "tok", "", key); !errors.Is(err, ErrReleased) {
		t.Errorf("signed LAN release: %v", err)
	}
}
