// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package pin hashes and checks the guardian PIN, and slows down guessing.
// The PIN is stored only as a salted PBKDF2-HMAC-SHA256 hash, as in the
// Khoj browser (ADR 0007).
package pin

import (
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// Hash parameters and PIN rules.
const (
	DefaultIterations = 600000
	MinIterations     = 1000
	MaxIterations     = 10000000
	saltLen           = 16
	keyLen            = 32
	prefix            = "pbkdf2-sha256"

	MinLen = 4
	MaxLen = 64
)

// Iterations is used for new hashes. Tests lower it; production code must
// not change it.
var Iterations = DefaultIterations

// Errors returned by Validate.
var (
	ErrBadPIN  = errors.New("the PIN must be 4 to 64 characters, without control characters")
	ErrWeakPIN = errors.New("the PIN is too easy to guess")
)

// Validate checks a new PIN. Besides length, it refuses the PINs that are
// tried first: one digit repeated, a run such as 1234 or 9876, and a
// four-digit year from 1900 to 2099. The setup screen refuses the same.
func Validate(p string) error {
	if !utf8.ValidString(p) {
		return ErrBadPIN
	}
	n := utf8.RuneCountInString(p)
	if n < MinLen || n > MaxLen {
		return ErrBadPIN
	}
	for _, r := range p {
		if unicode.IsControl(r) {
			return ErrBadPIN
		}
	}
	if weak(p) {
		return ErrWeakPIN
	}
	return nil
}

func weak(p string) bool {
	for i := 0; i < len(p); i++ {
		if p[i] < '0' || p[i] > '9' {
			return false
		}
	}
	if len(p) == 4 && (strings.HasPrefix(p, "19") || strings.HasPrefix(p, "20")) {
		return true
	}
	same, up, down := true, true, true
	for i := 1; i < len(p); i++ {
		same = same && p[i] == p[0]
		up = up && p[i] == p[i-1]+1
		down = down && p[i] == p[i-1]-1
	}
	return same || up || down
}

// Hash returns "pbkdf2-sha256$<iterations>$<salt>$<key>" with base64url
// salt and key.
func Hash(p string) (string, error) {
	salt := make([]byte, saltLen)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	key, err := pbkdf2.Key(sha256.New, p, salt, Iterations, keyLen)
	if err != nil {
		return "", err
	}
	enc := base64.RawURLEncoding
	return fmt.Sprintf("%s$%d$%s$%s", prefix, Iterations, enc.EncodeToString(salt), enc.EncodeToString(key)), nil
}

// Verify reports whether p matches encoded, comparing in constant time.
func Verify(p, encoded string) bool {
	iter, salt, want, ok := parseHash(encoded)
	if !ok {
		return false
	}
	got, err := pbkdf2.Key(sha256.New, p, salt, iter, keyLen)
	if err != nil {
		return false
	}
	return subtle.ConstantTimeCompare(got, want) == 1
}

// ValidHash reports whether encoded is a hash Verify can check: the
// prefix, MinIterations to MaxIterations, a salt of at least 8 bytes and a
// 32-byte key. A hash made elsewhere (the dashboard's set_pin) is checked
// with it before it is stored.
func ValidHash(encoded string) bool {
	_, _, _, ok := parseHash(encoded)
	return ok
}

func parseHash(encoded string) (iter int, salt, key []byte, ok bool) {
	parts := strings.Split(encoded, "$")
	if len(parts) != 4 || parts[0] != prefix {
		return 0, nil, nil, false
	}
	iter, err := strconv.Atoi(parts[1])
	if err != nil || iter < MinIterations || iter > MaxIterations {
		return 0, nil, nil, false
	}
	enc := base64.RawURLEncoding
	salt, err1 := enc.DecodeString(parts[2])
	key, err2 := enc.DecodeString(parts[3])
	if err1 != nil || err2 != nil || len(salt) < 8 || len(key) != keyLen {
		return 0, nil, nil, false
	}
	return iter, salt, key, true
}

// Lockout limits wrong PINs: FreeTries wrong PINs in a row, then a wait of
// FirstWait that doubles with each further wrong PIN, up to MaxWait. It is
// kept in the state file so restarting the daemon does not reset it.
type Lockout struct {
	Failures int       `json:"failures"`
	Until    time.Time `json:"until"`
}

// Lockout rules, the same as the browser's guardian PIN.
const (
	FreeTries = 5
	FirstWait = 30 * time.Second
	MaxWait   = time.Hour
)

// Wait is how long until the next PIN may be tried; zero if now.
func (l *Lockout) Wait(now time.Time) time.Duration {
	if now.Before(l.Until) {
		return l.Until.Sub(now)
	}
	return 0
}

// Fail records a wrong PIN.
func (l *Lockout) Fail(now time.Time) {
	l.Failures++
	if l.Failures < FreeTries {
		return
	}
	wait := MaxWait
	if n := l.Failures - FreeTries; n < 8 {
		wait = min(FirstWait<<n, MaxWait)
	}
	l.Until = now.Add(wait)
}

// Succeed records a right PIN.
func (l *Lockout) Succeed() { *l = Lockout{} }
