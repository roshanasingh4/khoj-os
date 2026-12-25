// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package auth

import (
	"path/filepath"
	"strings"
	"testing"
)

func init() { Fast() }

func TestPassword(t *testing.T) {
	h, err := HashPassword("correct horse battery")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(h, "$argon2id$v=19$") {
		t.Fatalf("hash %q", h)
	}
	if !Verify(h, "correct horse battery") || Verify(h, "correct horse batterY") || Verify("junk", "x") {
		t.Fatal("verify")
	}
	if CheckPassword("short") == nil || CheckPassword(strings.Repeat("a", 300)) == nil || CheckPassword("long enough pw") != nil {
		t.Fatal("policy")
	}
}

func TestPINFormat(t *testing.T) {
	h, err := HashPIN("4826", 1000)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(h, "pbkdf2-sha256$1000$") || strings.Count(h, "$") != 3 {
		t.Fatalf("not the guardian PIN format: %q", h)
	}
	if !VerifyPIN(h, "4826") || VerifyPIN(h, "4827") {
		t.Fatal("verify")
	}
	for _, w := range []string{"1111", "1234", "9876", "1999", "2024", "12", "abcd"} {
		if !WeakPIN(w) {
			t.Errorf("%s should be weak", w)
		}
	}
	for i := 0; i < 50; i++ {
		if p := RandomPIN(4); WeakPIN(p) || len(p) != 4 {
			t.Fatal(p)
		}
	}
}

func TestCodes(t *testing.T) {
	c := Code(8)
	if len(c) != 8 || strings.ContainsAny(c, "01ILOU") {
		t.Fatalf("code %q", c)
	}
	if NormCode(" "+strings.ToLower(GroupCode(c))+" ") != c {
		t.Fatal("normalise")
	}
	if GroupCode("ABCDEFGH") != "ABCD-EFGH" {
		t.Fatal(GroupCode("ABCDEFGH"))
	}
}

func TestKey(t *testing.T) {
	p := filepath.Join(t.TempDir(), "key")
	k, err := LoadKey(p)
	if err != nil {
		t.Fatal(err)
	}
	k2, err := LoadKey(p)
	if err != nil || k2.PublicB64() != k.PublicB64() {
		t.Fatal("key must persist")
	}
	sig := k.Sign(DomainCommand, []byte("x"))
	if !VerifySig(k.Public, DomainCommand, []byte("x"), sig) {
		t.Fatal("verify")
	}
	if VerifySig(k.Public, DomainEnrolFile, []byte("x"), sig) {
		t.Fatal("signature crossed domains")
	}
	if len(Fingerprint(k.Public)) != 19 {
		t.Fatal(Fingerprint(k.Public))
	}
}
