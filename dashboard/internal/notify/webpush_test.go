// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package notify

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdh"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/hkdf"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"math/big"
	"strings"
	"testing"
	"time"
)

func mustB64(t *testing.T, s string) []byte {
	t.Helper()
	b, err := decodeB64(strings.Join(strings.Fields(s), ""))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// TestEncryptRFC8291 checks the example in RFC 8291 section 5 byte for byte.
func TestEncryptRFC8291(t *testing.T) {
	asPriv, err := ecdh.P256().NewPrivateKey(mustB64(t, "yfWPiYE-n46HLnH0KqZOF1fJJU3MYrct3AELtAQ-oRw"))
	if err != nil {
		t.Fatal(err)
	}
	k := Keys{
		P256dh: mustB64(t, "BCVxsr7N_eNgVRqvHtD0zTZsEc6-VV-JvLexhqUzORcx aOzi6-AYWXvTBHm4bjyPjs7Vd8pZGH6SRpkNtoIAiw4"),
		Auth:   mustB64(t, "BTBZMqHH6r4Tts7J_aSIgg"),
	}
	got, err := Encrypt(k, []byte("When I grow up, I want to be a watermelon"), mustB64(t, "DGv6ra1nlYgDCS1FRnbzlw"), asPriv)
	if err != nil {
		t.Fatal(err)
	}
	want := mustB64(t, `DGv6ra1nlYgDCS1FRnbzlwAAEABBBP4z9KsN6nGRTbVYI_c7VJSPQTBtkgcy27ml
		mlMoZIIgDll6e3vCYLocInmYWAmS6TlzAC8wEqKK6PBru3jl7A_yl95bQpu6cVPT
		pK4Mqgkf1CXztLVBSt2Ks3oZwbuwXPXLWyouBWLVWGNWQexSgSxsj_Qulcy4a-fN`)
	if !bytes.Equal(got, want) {
		t.Fatalf("body differs from RFC 8291:\n got %x\nwant %x", got, want)
	}
}

// decrypt is the browser's side, for tests.
func decrypt(t *testing.T, ua *ecdh.PrivateKey, authSecret, body []byte) []byte {
	t.Helper()
	salt, rs, idlen := body[:16], binary.BigEndian.Uint32(body[16:20]), int(body[20])
	if rs != recordSize {
		t.Fatalf("record size %d", rs)
	}
	asPub, ct := body[21:21+idlen], body[21+idlen:]
	pub, err := ecdh.P256().NewPublicKey(asPub)
	if err != nil {
		t.Fatal(err)
	}
	shared, err := ua.ECDH(pub)
	if err != nil {
		t.Fatal(err)
	}
	info := append(append([]byte("WebPush: info\x00"), ua.PublicKey().Bytes()...), asPub...)
	ikm, _ := hkdf.Key(sha256.New, shared, authSecret, string(info), 32)
	cek, _ := hkdf.Key(sha256.New, ikm, salt, "Content-Encoding: aes128gcm\x00", 16)
	nonce, _ := hkdf.Key(sha256.New, ikm, salt, "Content-Encoding: nonce\x00", 12)
	block, _ := aes.NewCipher(cek)
	gcm, _ := cipher.NewGCM(block)
	pt, err := gcm.Open(nil, nonce, ct, nil)
	if err != nil {
		t.Fatalf("decrypt: %v", err)
	}
	if pt[len(pt)-1] != 0x02 {
		t.Fatalf("no last-record delimiter")
	}
	return pt[:len(pt)-1]
}

func TestEncryptRoundTrip(t *testing.T) {
	ua, _ := ecdh.P256().GenerateKey(rand.Reader)
	auth := bytes.Repeat([]byte{7}, 16)
	msg := []byte(`{"v":1,"title":"हिन्दी and English"}`)
	body, err := Encrypt(Keys{P256dh: ua.PublicKey().Bytes(), Auth: auth}, msg, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if got := decrypt(t, ua, auth, body); !bytes.Equal(got, msg) {
		t.Fatalf("got %q", got)
	}
	if _, err := Encrypt(Keys{P256dh: ua.PublicKey().Bytes(), Auth: auth}, make([]byte, MaxPayload+1), nil, nil); err == nil {
		t.Fatal("oversized payload accepted")
	}
}

func TestVAPIDHeader(t *testing.T) {
	v, err := GenerateVAPID("mailto:ops@example.org")
	if err != nil {
		t.Fatal(err)
	}
	again, err := ParseVAPID(v.PrivateKey(), v.Subject)
	if err != nil || again.PublicKey() != v.PublicKey() {
		t.Fatalf("parse back: %v", err)
	}
	now := time.Unix(1_800_000_000, 0)
	h, err := v.header("https://fcm.googleapis.com", now)
	if err != nil {
		t.Fatal(err)
	}
	rest, ok := strings.CutPrefix(h, "vapid t=")
	if !ok {
		t.Fatalf("header %q", h)
	}
	jwt, k, ok := strings.Cut(rest, ", k=")
	if !ok || k != v.PublicKey() {
		t.Fatalf("header %q", h)
	}
	parts := strings.Split(jwt, ".")
	if len(parts) != 3 {
		t.Fatalf("jwt %q", jwt)
	}
	var claims struct {
		Aud string `json:"aud"`
		Exp int64  `json:"exp"`
		Sub string `json:"sub"`
	}
	cb, _ := decodeB64(parts[1])
	if err := json.Unmarshal(cb, &claims); err != nil {
		t.Fatal(err)
	}
	if claims.Aud != "https://fcm.googleapis.com" || claims.Sub != "mailto:ops@example.org" || claims.Exp != now.Add(12*time.Hour).Unix() {
		t.Fatalf("claims %+v", claims)
	}
	sig, _ := decodeB64(parts[2])
	pubBytes, _ := decodeB64(k)
	pub, err := ecdsa.ParseUncompressedPublicKey(elliptic.P256(), pubBytes)
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256([]byte(parts[0] + "." + parts[1]))
	if !ecdsa.Verify(pub, sum[:], new(big.Int).SetBytes(sig[:32]), new(big.Int).SetBytes(sig[32:])) {
		t.Fatal("signature does not verify")
	}
	if _, err := ParseVAPID("short", ""); err == nil {
		t.Fatal("bad key accepted")
	}
	if _, err := GenerateVAPID("ops@example.org"); err == nil {
		t.Fatal("subject without mailto: accepted")
	}
}

func TestHostList(t *testing.T) {
	h := DefaultHosts
	h.Exact = []string{"127.0.0.1:9123"}
	for _, ok := range []string{
		"https://fcm.googleapis.com/fcm/send/abc",
		"https://updates.push.services.mozilla.com/wpush/v2/abc",
		"https://web.push.apple.com/QH",
		"https://db5p.notify.windows.com/w/?token=x",
		"http://127.0.0.1:9123/push/1",
	} {
		if _, err := h.Check(ok); err != nil {
			t.Errorf("%s refused", ok)
		}
	}
	for _, bad := range []string{
		"http://fcm.googleapis.com/fcm/send/abc",
		"https://fcm.googleapis.com:8443/x",
		"https://evilfcm.googleapis.com.example.net/x",
		"https://notfcm.googleapis.com.attacker.example/x",
		"https://169.254.169.254/latest",
		"https://@fcm.googleapis.com/x", // empty user info is still user info
		"http://127.0.0.1:9124/push/1",
		"file:///etc/passwd",
		"",
	} {
		if _, err := h.Check(bad); err == nil {
			t.Errorf("%s accepted", bad)
		}
	}
}

func TestParseKeys(t *testing.T) {
	ua, _ := ecdh.P256().GenerateKey(rand.Reader)
	if _, err := ParseKeys(b64.EncodeToString(ua.PublicKey().Bytes()), b64.EncodeToString(make([]byte, 16))); err != nil {
		t.Fatal(err)
	}
	if _, err := ParseKeys("AAAA", b64.EncodeToString(make([]byte, 16))); err == nil {
		t.Fatal("bad point accepted")
	}
	if _, err := ParseKeys(b64.EncodeToString(ua.PublicKey().Bytes()), "AAAA"); err == nil {
		t.Fatal("short auth accepted")
	}
}
