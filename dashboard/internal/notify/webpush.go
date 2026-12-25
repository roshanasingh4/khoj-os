// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package notify

// Web Push with the standard library only: message encryption (RFC 8291,
// aes128gcm from RFC 8188) and VAPID (RFC 8292, an ES256 JWT).

import (
	"bytes"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdh"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/hkdf"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// b64 is unpadded base64url, the encoding Web Push uses everywhere.
var b64 = base64.RawURLEncoding

// decodeB64 accepts base64url with or without padding.
func decodeB64(s string) ([]byte, error) {
	return b64.DecodeString(strings.TrimRight(strings.TrimSpace(s), "="))
}

// VAPID is the dashboard's application server key pair.
type VAPID struct {
	priv    *ecdsa.PrivateKey
	pub     []byte // uncompressed P-256 point, 65 bytes
	Subject string // mailto: or https: contact for push services
}

// ParseVAPID reads a private key given as the base64url raw 32-byte P-256
// scalar (the form `web-push generate-vapid-keys` and our docs produce).
func ParseVAPID(privB64, subject string) (*VAPID, error) {
	raw, err := decodeB64(privB64)
	if err != nil || len(raw) != 32 {
		return nil, errors.New("vapid: private key must be 32 bytes, base64url")
	}
	priv, err := ecdsa.ParseRawPrivateKey(elliptic.P256(), raw)
	if err != nil {
		return nil, fmt.Errorf("vapid: %w", err)
	}
	return newVAPID(priv, subject)
}

// GenerateVAPID makes a new key pair (for -demo and tests; production keys
// come from a deploy secret, see MERGING.md).
func GenerateVAPID(subject string) (*VAPID, error) {
	priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, err
	}
	return newVAPID(priv, subject)
}

func newVAPID(priv *ecdsa.PrivateKey, subject string) (*VAPID, error) {
	if subject == "" {
		subject = "mailto:admin@localhost"
	}
	if !strings.HasPrefix(subject, "mailto:") && !strings.HasPrefix(subject, "https://") {
		return nil, errors.New("vapid: subject must start with mailto: or https://")
	}
	pub, err := priv.PublicKey.Bytes()
	if err != nil {
		return nil, err
	}
	return &VAPID{priv: priv, pub: pub, Subject: subject}, nil
}

// PublicKey is the applicationServerKey for pushManager.subscribe.
func (v *VAPID) PublicKey() string { return b64.EncodeToString(v.pub) }

// PrivateKey is the base64url scalar, for -gen-vapid.
func (v *VAPID) PrivateKey() string {
	b, _ := v.priv.Bytes()
	return b64.EncodeToString(b)
}

// header returns the Authorization header for a push service origin.
func (v *VAPID) header(aud string, now time.Time) (string, error) {
	h := b64.EncodeToString([]byte(`{"typ":"JWT","alg":"ES256"}`))
	claims, _ := json.Marshal(map[string]any{"aud": aud, "exp": now.Add(12 * time.Hour).Unix(), "sub": v.Subject})
	signing := h + "." + b64.EncodeToString(claims)
	sum := sha256.Sum256([]byte(signing))
	r, s, err := ecdsa.Sign(rand.Reader, v.priv, sum[:])
	if err != nil {
		return "", err
	}
	sig := make([]byte, 64)
	r.FillBytes(sig[:32])
	s.FillBytes(sig[32:])
	return "vapid t=" + signing + "." + b64.EncodeToString(sig) + ", k=" + v.PublicKey(), nil
}

// Keys are a subscription's keys from PushSubscription.toJSON().
type Keys struct {
	P256dh []byte // the browser's public key, 65 bytes
	Auth   []byte // the auth secret, 16 bytes
}

// ParseKeys checks and decodes a subscription's keys.
func ParseKeys(p256dh, auth string) (Keys, error) {
	p, err := decodeB64(p256dh)
	if err != nil {
		return Keys{}, errors.New("bad p256dh")
	}
	if _, err := ecdh.P256().NewPublicKey(p); err != nil {
		return Keys{}, errors.New("bad p256dh")
	}
	a, err := decodeB64(auth)
	if err != nil || len(a) != 16 {
		return Keys{}, errors.New("bad auth")
	}
	return Keys{P256dh: p, Auth: a}, nil
}

// recordSize is the aes128gcm record size; one record holds a message.
const recordSize = 4096

// MaxPayload is the most plaintext one message may carry (4096 less the
// header, tag and padding delimiter; push services accept 4096 bytes).
const MaxPayload = 3993

// Encrypt encrypts plaintext for k (RFC 8291). salt (16 bytes) and the
// ephemeral key may be nil, to be made at random; tests pass fixed ones.
func Encrypt(k Keys, plaintext, salt []byte, eph *ecdh.PrivateKey) ([]byte, error) {
	if len(plaintext) > MaxPayload {
		return nil, errors.New("webpush: payload too large")
	}
	curve := ecdh.P256()
	ua, err := curve.NewPublicKey(k.P256dh)
	if err != nil {
		return nil, err
	}
	if eph == nil {
		if eph, err = curve.GenerateKey(rand.Reader); err != nil {
			return nil, err
		}
	}
	if salt == nil {
		salt = make([]byte, 16)
		if _, err := rand.Read(salt); err != nil {
			return nil, err
		}
	}
	shared, err := eph.ECDH(ua)
	if err != nil {
		return nil, err
	}
	asPub := eph.PublicKey().Bytes()
	info := append(append([]byte("WebPush: info\x00"), k.P256dh...), asPub...)
	ikm, err := hkdf.Key(sha256.New, shared, k.Auth, string(info), 32)
	if err != nil {
		return nil, err
	}
	cek, err := hkdf.Key(sha256.New, ikm, salt, "Content-Encoding: aes128gcm\x00", 16)
	if err != nil {
		return nil, err
	}
	nonce, err := hkdf.Key(sha256.New, ikm, salt, "Content-Encoding: nonce\x00", 12)
	if err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(cek)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	var out bytes.Buffer
	out.Write(salt)
	_ = binary.Write(&out, binary.BigEndian, uint32(recordSize))
	out.WriteByte(byte(len(asPub)))
	out.Write(asPub)
	padded := append(append([]byte{}, plaintext...), 0x02) // last record, no padding
	out.Write(gcm.Seal(nil, nonce, padded, nil))
	return out.Bytes(), nil
}

// Urgency of a push message (RFC 8030).
const (
	UrgencyNormal = "normal"
	UrgencyHigh   = "high"
)

// Message is one push to one subscription.
type Message struct {
	Endpoint string
	Keys     Keys
	Payload  []byte
	TTL      time.Duration
	Urgency  string
	Topic    string // replaces an undelivered message with the same topic
}

// ErrGone means the subscription no longer exists; delete it.
var ErrGone = errors.New("webpush: subscription gone")

// Sender posts messages to push services.
type Sender struct {
	VAPID *VAPID
	HTTP  *http.Client
	Now   func() time.Time
	// Hosts are the push services messages may go to, so a stored
	// endpoint cannot make the dashboard call anything else.
	Hosts HostList
}

// Send delivers m. It returns ErrGone for 404 and 410.
func (s *Sender) Send(ctx context.Context, m Message) error {
	u, err := s.Hosts.Check(m.Endpoint)
	if err != nil {
		return err
	}
	body, err := Encrypt(m.Keys, m.Payload, nil, nil)
	if err != nil {
		return err
	}
	auth, err := s.VAPID.header(u.Scheme+"://"+u.Host, s.Now())
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, m.Endpoint, bytes.NewReader(body))
	if err != nil {
		return err
	}
	ttl := int(m.TTL / time.Second)
	req.Header.Set("TTL", strconv.Itoa(max(ttl, 0)))
	req.Header.Set("Content-Encoding", "aes128gcm")
	req.Header.Set("Content-Type", "application/octet-stream")
	req.Header.Set("Authorization", auth)
	if m.Urgency != "" {
		req.Header.Set("Urgency", m.Urgency)
	}
	if m.Topic != "" {
		req.Header.Set("Topic", m.Topic)
	}
	resp, err := s.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4<<10))
	switch {
	case resp.StatusCode == http.StatusNotFound || resp.StatusCode == http.StatusGone:
		return ErrGone
	case resp.StatusCode >= 200 && resp.StatusCode < 300:
		return nil
	}
	return fmt.Errorf("webpush: push service answered %d", resp.StatusCode)
}

// HostList is the set of push service hosts endpoints may use.
type HostList struct {
	// Suffixes match a host or any name under it, over https only.
	Suffixes []string
	// Exact are host:port values that may also use http (a test push
	// service on loopback, from KHOJ_PUSH_HOSTS).
	Exact []string
}

// DefaultHosts are the push services of Chrome, Firefox, Edge and Safari.
var DefaultHosts = HostList{Suffixes: []string{
	"fcm.googleapis.com", "push.services.mozilla.com", "notify.windows.com", "push.apple.com",
}}

// Check parses endpoint and refuses anything not on the list.
func (h HostList) Check(endpoint string) (*url.URL, error) {
	bad := errors.New("webpush: endpoint not on a known push service")
	if len(endpoint) > 1024 {
		return nil, bad
	}
	u, err := url.Parse(endpoint)
	if err != nil || u.User != nil || u.Host == "" || u.Fragment != "" {
		return nil, bad
	}
	for _, e := range h.Exact {
		if strings.EqualFold(u.Host, e) && (u.Scheme == "http" || u.Scheme == "https") {
			return u, nil
		}
	}
	if u.Scheme != "https" || (u.Port() != "" && u.Port() != "443") {
		return nil, bad
	}
	host := strings.ToLower(u.Hostname())
	if net.ParseIP(host) != nil {
		return nil, bad
	}
	for _, s := range h.Suffixes {
		if host == s || strings.HasSuffix(host, "."+s) {
			return u, nil
		}
	}
	return nil, bad
}

// Config is how the dashboard sets up push (see MERGING.md, "Web Push").
type Config struct {
	// VAPIDKey is the base64url private key (KHOJ_VAPID_PRIVATE_KEY).
	// Empty: push is off, unless Ephemeral.
	VAPIDKey string
	// Subject is a mailto: or https: contact for push services
	// (KHOJ_VAPID_SUBJECT).
	Subject string
	// ExtraHosts are host:port push services to allow besides the
	// browsers' own (KHOJ_PUSH_HOSTS, for a test push service).
	ExtraHosts []string
	// Ephemeral makes a new key at start-up when VAPIDKey is empty (demo
	// and CI only: every restart then invalidates every subscription).
	Ephemeral bool
}

// NewSender returns the sender for cfg, or nil when push is off.
func NewSender(cfg Config) (*Sender, error) {
	var v *VAPID
	var err error
	switch {
	case cfg.VAPIDKey != "":
		v, err = ParseVAPID(cfg.VAPIDKey, cfg.Subject)
	case cfg.Ephemeral:
		v, err = GenerateVAPID(cfg.Subject)
	default:
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	hosts := DefaultHosts
	hosts.Exact = append([]string(nil), cfg.ExtraHosts...)
	return &Sender{VAPID: v, HTTP: &http.Client{Timeout: 15 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }},
		Now: time.Now, Hosts: hosts}, nil
}
