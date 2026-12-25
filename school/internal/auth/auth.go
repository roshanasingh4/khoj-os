// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package auth holds the school dashboard's credential primitives: argon2id
// for passwords and student PINs, random tokens and their hashes, and the
// short codes people type (invite and enrolment codes).
package auth

import (
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"

	"golang.org/x/crypto/argon2"
)

// Params is an argon2id cost.
type Params struct {
	MemoryKiB uint32
	Time      uint32
	Threads   uint8
}

var (
	// PasswordParams: 64 MiB, 2 passes, 2 lanes (above the OWASP minimum).
	PasswordParams = Params{MemoryKiB: 64 * 1024, Time: 2, Threads: 2}
)

// PIN hashes go to the school's computers in the roster, which check them
// offline, so they use khoj-policyd's guardian PIN format:
// pbkdf2-sha256$<iterations>$<salt>$<key> (unpadded URL base64).
var (
	StudentPINIterations = 100000
	AdminPINIterations   = 600000
)

// Fast makes hashing cheap. Tests only.
func Fast() {
	PasswordParams = Params{MemoryKiB: 64, Time: 1, Threads: 1}
	StudentPINIterations, AdminPINIterations = 1000, 1000
}

const (
	keyLen  = 32
	saltLen = 16
	// MinPassword and MaxPassword bound passwords (characters, bytes).
	MinPassword = 10
	MaxPassword = 256
)

var sem = make(chan struct{}, 4)

// ErrWeakPassword is returned for passwords outside the length rules.
var ErrWeakPassword = errors.New("password must be 10 to 256 characters")

// CheckPassword validates a new password.
func CheckPassword(pw string) error {
	if len(pw) > MaxPassword || utf8.RuneCountInString(pw) < MinPassword {
		return ErrWeakPassword
	}
	return nil
}

func derive(secret string, salt []byte, p Params) []byte {
	sem <- struct{}{}
	defer func() { <-sem }()
	return argon2.IDKey([]byte(secret), salt, p.Time, p.MemoryKiB, p.Threads, keyLen)
}

func hash(secret string, p Params) (string, error) {
	salt := make([]byte, saltLen)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	b := base64.RawStdEncoding
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s", argon2.Version, p.MemoryKiB, p.Time, p.Threads,
		b.EncodeToString(salt), b.EncodeToString(derive(secret, salt, p))), nil
}

// HashPassword returns a PHC-format argon2id hash.
func HashPassword(pw string) (string, error) {
	if len(pw) > MaxPassword {
		return "", ErrWeakPassword
	}
	return hash(pw, PasswordParams)
}

// HashPIN hashes a PIN in the guardian PIN format.
func HashPIN(pin string, iterations int) (string, error) {
	salt := make([]byte, saltLen)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	key, err := pbkdf2.Key(sha256.New, pin, salt, iterations, keyLen)
	if err != nil {
		return "", err
	}
	e := base64.RawURLEncoding
	return fmt.Sprintf("pbkdf2-sha256$%d$%s$%s", iterations, e.EncodeToString(salt), e.EncodeToString(key)), nil
}

// VerifyPIN checks a PIN against a guardian-format hash.
func VerifyPIN(encoded, pin string) bool {
	parts := strings.Split(encoded, "$")
	if len(parts) != 4 || parts[0] != "pbkdf2-sha256" {
		return false
	}
	iter, err := strconv.Atoi(parts[1])
	if err != nil || iter < 1000 || iter > 10000000 {
		return false
	}
	e := base64.RawURLEncoding
	salt, err1 := e.DecodeString(parts[2])
	want, err2 := e.DecodeString(parts[3])
	if err1 != nil || err2 != nil {
		return false
	}
	got, err := pbkdf2.Key(sha256.New, pin, salt, iter, len(want))
	return err == nil && subtle.ConstantTimeCompare(got, want) == 1
}

// Verify reports whether secret matches an encoded hash, in constant time.
func Verify(encoded, secret string) bool {
	if len(secret) > MaxPassword {
		return false
	}
	parts := strings.Split(encoded, "$")
	if len(parts) != 6 || parts[1] != "argon2id" {
		return false
	}
	var p Params
	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &p.MemoryKiB, &p.Time, &p.Threads); err != nil {
		return false
	}
	if p.MemoryKiB == 0 || p.MemoryKiB > 1<<21 || p.Time == 0 || p.Time > 16 || p.Threads == 0 {
		return false
	}
	b := base64.RawStdEncoding
	salt, err1 := b.DecodeString(parts[4])
	key, err2 := b.DecodeString(parts[5])
	if err1 != nil || err2 != nil || len(key) != keyLen {
		return false
	}
	return subtle.ConstantTimeCompare(derive(secret, salt, p), key) == 1
}

var dummy string

// BurnTime spends one password check, so unknown accounts take as long.
func BurnTime(pw string) {
	if dummy == "" {
		dummy, _ = HashPassword("khoj-school-timing-dummy")
	}
	Verify(dummy, pw)
}

// Token returns n random bytes as URL-safe base64.
func Token(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return base64.RawURLEncoding.EncodeToString(b)
}

// HashToken is how tokens and codes are stored: SHA-256, hex. They are
// random and long enough that a fast hash is right.
func HashToken(t string) string {
	s := sha256.Sum256([]byte(t))
	return hex.EncodeToString(s[:])
}

// codeAlphabet is Crockford-like: no 0/O, 1/I/L, U.
const codeAlphabet = "23456789ABCDEFGHJKMNPQRSTVWXYZ"

// Code returns a random code of n characters for people to type.
func Code(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	out := make([]byte, n)
	for i := range b {
		out[i] = codeAlphabet[int(b[i])%len(codeAlphabet)]
	}
	return string(out)
}

// NormCode upper-cases a typed code and drops spaces and dashes.
func NormCode(s string) string {
	var b strings.Builder
	for _, r := range strings.ToUpper(strings.TrimSpace(s)) {
		if r == ' ' || r == '-' || r == '\t' {
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

// GroupCode shows a code in groups of 4 for reading out.
func GroupCode(c string) string {
	var parts []string
	for len(c) > 4 {
		parts = append(parts, c[:4])
		c = c[4:]
	}
	parts = append(parts, c)
	return strings.Join(parts, "-")
}

// Equal compares two strings in constant time.
func Equal(a, b string) bool { return subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1 }

// WeakPIN reports PINs that are too easy: not 4 to 8 digits, one digit
// repeated, a run up or down, or a year 19xx or 20xx (as khoj-policyd).
func WeakPIN(pin string) bool {
	if len(pin) < 4 || len(pin) > 8 {
		return true
	}
	for _, r := range pin {
		if r < '0' || r > '9' {
			return true
		}
	}
	same, up, down := true, true, true
	for i := 1; i < len(pin); i++ {
		d := int(pin[i]) - int(pin[i-1])
		same = same && d == 0
		up = up && d == 1
		down = down && d == -1
	}
	year := len(pin) == 4 && (pin[:2] == "19" || pin[:2] == "20")
	return same || up || down || year
}

// RandomPIN returns a PIN of n digits that is not weak.
func RandomPIN(n int) string {
	for {
		b := make([]byte, n)
		if _, err := rand.Read(b); err != nil {
			panic(err)
		}
		for i := range b {
			b[i] = '0' + b[i]%10
		}
		if !WeakPIN(string(b)) {
			return string(b)
		}
	}
}
