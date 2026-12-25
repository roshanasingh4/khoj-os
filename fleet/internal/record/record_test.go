// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package record

import (
	"bytes"
	"compress/gzip"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/json"
	"errors"
	"io"
	"strings"
	"testing"
	"time"
)

func key(t *testing.T) ed25519.PrivateKey {
	t.Helper()
	_, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	return priv
}

func day(i int) string {
	return time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC).AddDate(0, 0, i).Format("2006-01-02")
}

// chain makes n chained day records, as the agent does.
func chain(t *testing.T, priv ed25519.PrivateKey, n int) []Envelope {
	t.Helper()
	var out []Envelope
	prev := ""
	for i := 0; i < n; i++ {
		b := &Body{Type: TypeDay, Seq: int64(i + 1), Prev: prev, Date: day(i), TZ: "Asia/Kolkata", School: "UD-0001",
			Seat: "Lab PC 1", Agent: "test", MadeAt: time.Date(2026, 11, 2, 8, 0, 0, 0, time.UTC).AddDate(0, 0, i),
			Usage: Usage{OnMinutes: 300, ActiveMinutes: 200, Sessions: 5, Apps: map[string]int{"books": 120, "coding": 60}}}
		e, err := Sign(priv, b)
		if err != nil {
			t.Fatal(err)
		}
		prev = Hash(e)
		out = append(out, e)
	}
	return out
}

func kinds(ps []Problem) string {
	var s []string
	for _, p := range ps {
		s = append(s, p.Kind)
	}
	return strings.Join(s, ",")
}

func TestSignOpenRoundTrip(t *testing.T) {
	priv := key(t)
	envs := chain(t, priv, 3)
	b, err := Open(envs[1])
	if err != nil {
		t.Fatal(err)
	}
	if b.DeviceID != DeviceID(priv.Public().(ed25519.PublicKey)) || b.Seq != 2 || b.Prev != Hash(envs[0]) {
		t.Fatalf("unexpected body %+v", b)
	}
	line := envs[1].MarshalLine()
	e2, err := ParseLine(line)
	if err != nil || !bytes.Equal(e2.Body, envs[1].Body) {
		t.Fatalf("line round trip: %v", err)
	}
	chains, problems := VerifyChain(envs)
	if len(problems) != 0 || len(chains) != 1 {
		t.Fatalf("clean chain: %v %v", chains, problems)
	}
	for _, c := range chains {
		if c.Starts != 1 || len(c.Records) != 3 || c.Seat != "Lab PC 1" {
			t.Fatalf("chain %+v", c)
		}
	}
}

func TestEditedBodyFailsSignature(t *testing.T) {
	envs := chain(t, key(t), 3)
	envs[1].Body = bytes.Replace(envs[1].Body, []byte(`"active_minutes":200`), []byte(`"active_minutes":290`), 1)
	if _, err := Open(envs[1]); !errors.Is(err, ErrSignature) {
		t.Fatalf("want signature error, got %v", err)
	}
	_, problems := VerifyChain(envs)
	// The edited day fails its signature, which also leaves a hole.
	if kinds(problems) != "bad_signature,gap" {
		t.Fatalf("problems: %v", problems)
	}
}

func TestEditedAndResignedWithAnotherKey(t *testing.T) {
	envs := chain(t, key(t), 3)
	// Someone without the key edits day 2 and signs it with a key of their own.
	b, _ := Open(envs[1])
	b.Usage.ActiveMinutes = 290
	forged, err := Sign(key(t), b)
	if err != nil {
		t.Fatal(err)
	}
	envs[1] = forged
	chains, problems := VerifyChain(envs)
	// The forgery opens, but as a different computer, and the real one has a hole.
	if len(chains) != 2 || kinds(problems) != "gap" {
		t.Fatalf("chains %d, problems %v", len(chains), problems)
	}
}

func TestDeletedDayIsAGap(t *testing.T) {
	envs := chain(t, key(t), 5)
	envs = append(envs[:2], envs[3:]...)
	_, problems := VerifyChain(envs)
	if kinds(problems) != "gap" || problems[0].Seq != 3 || !strings.Contains(problems[0].Detail, "record 3 is missing") {
		t.Fatalf("problems: %v", problems)
	}
}

func TestDeletedDayRenumberedBreaksLinks(t *testing.T) {
	priv := key(t)
	envs := chain(t, priv, 4)
	// Delete day 2 and renumber day 3 as 2, signed with the real key but
	// keeping its prev: the link to day 1 breaks.
	b, _ := Open(envs[2])
	b.Seq = 2
	re, _ := Sign(priv, b)
	envs = []Envelope{envs[0], re, envs[3]}
	_, problems := VerifyChain(envs)
	if !strings.Contains(kinds(problems), BrokenLink) {
		t.Fatalf("problems: %v", problems)
	}
}

func TestForkIsDetected(t *testing.T) {
	priv := key(t)
	envs := chain(t, priv, 3)
	// The key holder signs a second, different day 2.
	b, _ := Open(envs[1])
	b.Usage.ActiveMinutes = 10
	b.Usage.Apps = map[string]int{}
	other, _ := Sign(priv, b)
	envs = append(envs, other)
	_, problems := VerifyChain(envs)
	if !strings.Contains(kinds(problems), Fork) {
		t.Fatalf("problems: %v", problems)
	}
}

func TestReorderedDatesAreDetected(t *testing.T) {
	priv := key(t)
	var envs []Envelope
	prev := ""
	for i, d := range []string{"2026-11-05", "2026-11-04"} {
		e, err := Sign(priv, &Body{Type: TypeDay, Seq: int64(i + 1), Prev: prev, Date: d, MadeAt: time.Now()})
		if err != nil {
			t.Fatal(err)
		}
		prev = Hash(e)
		envs = append(envs, e)
	}
	_, problems := VerifyChain(envs)
	if kinds(problems) != DateOrder {
		t.Fatalf("problems: %v", problems)
	}
}

func TestPartialSetStartingLaterIsNotAProblem(t *testing.T) {
	envs := chain(t, key(t), 6)
	chains, problems := VerifyChain(envs[3:])
	if len(problems) != 0 {
		t.Fatalf("problems: %v", problems)
	}
	for _, c := range chains {
		if c.Starts != 4 {
			t.Fatalf("starts %d", c.Starts)
		}
	}
}

func TestStatusSignatureIsNotADaySignature(t *testing.T) {
	priv := key(t)
	st, err := Sign(priv, &Body{Type: TypeStatus, Date: day(0), MadeAt: time.Now()})
	if err != nil {
		t.Fatal(err)
	}
	// Relabel the status as a day: the signature was made for a status.
	var m map[string]any
	_ = json.Unmarshal(st.Body, &m)
	m["type"] = TypeDay
	m["seq"] = 1
	st.Body, _ = json.Marshal(m)
	if _, err := Open(st); !errors.Is(err, ErrSignature) {
		t.Fatalf("want signature error, got %v", err)
	}
}

func TestSchemaKeepsPersonalDataOut(t *testing.T) {
	priv := key(t)
	base := func() *Body { return &Body{Type: TypeDay, Seq: 1, Date: day(0), MadeAt: time.Now()} }
	b := base()
	b.Usage = Usage{OnMinutes: 60, ActiveMinutes: 30, Apps: map[string]int{"youtube.com": 30}}
	if _, err := Sign(priv, b); err == nil {
		t.Fatal("a site name was accepted as an app category")
	}
	b = base()
	b.Usage = Usage{OnMinutes: 60, ActiveMinutes: 30, Apps: map[string]int{"books": 40}}
	if _, err := Sign(priv, b); err == nil {
		t.Fatal("app minutes over active minutes were accepted")
	}
	// Unknown fields (anything the schema does not define) are refused.
	e, _ := Sign(priv, base())
	var m map[string]any
	_ = json.Unmarshal(e.Body, &m)
	m["visited"] = []string{"example.com"}
	body, _ := json.Marshal(m)
	if _, err := Open(Envelope{Body: body, Sig: ed25519.Sign(priv, append([]byte(domainDay), body...))}); !errors.Is(err, ErrMalformed) {
		t.Fatalf("want malformed, got %v", err)
	}
}

func TestBundleSealOpenAndTamper(t *testing.T) {
	priv, coll := key(t), key(t)
	envs := chain(t, priv, 3)
	b := &Bundle{Kind: KindBundle, MadeAt: time.Now(), School: School{Code: "UD-0001", Name: "Test school"}}
	for _, e := range envs {
		b.Records = append(b.Records, Item{R: e, ReceivedAt: time.Now()})
	}
	data, err := Seal(b, coll)
	if err != nil {
		t.Fatal(err)
	}
	got, info, err := OpenBundle(data)
	if err != nil || !info.Signed || info.SignerID != DeviceID(coll.Public().(ed25519.PublicKey)) || len(got.Records) != 3 {
		t.Fatalf("open: %v %+v", err, info)
	}
	if _, problems := VerifyChain(got.Envelopes()); len(problems) != 0 {
		t.Fatalf("problems: %v", problems)
	}

	// Drop a record from the bundle and keep the old signature: the bundle fails.
	var s sealed
	raw := gunzip(t, data)
	_ = json.Unmarshal(raw, &s)
	var inner Bundle
	_ = json.Unmarshal(s.Body, &inner)
	inner.Records = inner.Records[:2]
	s.Body, _ = json.Marshal(inner)
	tampered, _ := json.Marshal(s)
	if _, _, err := OpenBundle(tampered); !errors.Is(err, ErrBundleSignature) {
		t.Fatalf("want bundle signature error, got %v", err)
	}
	// A school bundle with the signature stripped is refused.
	s.Sig, s.PubKey = nil, nil
	stripped, _ := json.Marshal(s)
	if _, _, err := OpenBundle(stripped); err == nil {
		t.Fatal("unsigned school bundle accepted")
	}
	// An unsigned export opens; its records still carry their own signatures.
	exp := &Bundle{Kind: KindExport, MadeAt: time.Now(), School: b.School, Records: b.Records}
	data, _ = Seal(exp, nil)
	if _, info, err := OpenBundle(data); err != nil || info.Signed {
		t.Fatalf("export: %v %+v", err, info)
	}
}

func TestFingerprint(t *testing.T) {
	if got := Fingerprint("3f9a21c0d4e5f601"); got != "3f9a-21c0-d4e5-f601" {
		t.Fatal(got)
	}
}

func gunzip(t *testing.T, data []byte) []byte {
	t.Helper()
	zr, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	out, err := io.ReadAll(zr)
	if err != nil {
		t.Fatal(err)
	}
	return out
}
