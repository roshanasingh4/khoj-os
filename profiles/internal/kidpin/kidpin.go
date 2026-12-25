// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package kidpin hashes and checks the optional 4-digit profile PINs, and
// keeps the wrong-PIN back-off.
//
// A 4-digit PIN only keeps siblings out of each other's profiles: there are
// 10,000 of them, so the hash is not what protects it. The back-off is: after
// 5 wrong tries each further try waits 30 seconds, doubling up to an hour.
package kidpin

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
)

// Iterations is the PBKDF2 cost. Low on purpose: old 2-core PCs check a PIN
// on every switch, and the back-off is the real protection.
const Iterations = 60000

// Valid reports whether s is a 4-digit PIN.
func Valid(s string) bool {
	if len(s) != 4 {
		return false
	}
	for _, c := range s {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}

// Hash returns "pbkdf2-sha256$iter$salt$hash".
func Hash(pin string) (string, error) {
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	return hashWith(pin, salt, Iterations)
}

func hashWith(pin string, salt []byte, iter int) (string, error) {
	k, err := pbkdf2.Key(sha256.New, pin, salt, iter, 32)
	if err != nil {
		return "", err
	}
	e := base64.RawStdEncoding
	return fmt.Sprintf("pbkdf2-sha256$%d$%s$%s", iter, e.EncodeToString(salt), e.EncodeToString(k)), nil
}

// Verify checks pin against a Hash result in constant time.
func Verify(pin, encoded string) bool {
	parts := strings.Split(encoded, "$")
	if len(parts) != 4 || parts[0] != "pbkdf2-sha256" {
		return false
	}
	iter, err := strconv.Atoi(parts[1])
	if err != nil || iter < 1000 || iter > 10_000_000 {
		return false
	}
	e := base64.RawStdEncoding
	salt, err1 := e.DecodeString(parts[2])
	want, err2 := e.DecodeString(parts[3])
	if err1 != nil || err2 != nil {
		return false
	}
	k, err := pbkdf2.Key(sha256.New, pin, salt, iter, len(want))
	if err != nil {
		return false
	}
	return subtle.ConstantTimeCompare(k, want) == 1
}

// Failures is the wrong-PIN record of one profile. It is kept in the state
// file, so the back-off survives restarts.
type Failures struct {
	Count int       `json:"count"`
	Until time.Time `json:"until,omitzero"`
}

// FreeTries are the wrong tries allowed before the back-off starts.
const FreeTries = 5

// ErrWait means the caller must wait before trying again.
var ErrWait = errors.New("rate limited")

// Wait is how long until the next try is allowed (0 if now).
func (f Failures) Wait(now time.Time) time.Duration {
	if f.Until.After(now) {
		return f.Until.Sub(now)
	}
	return 0
}

// Fail records a wrong PIN and returns the tries left before a wait.
func (f *Failures) Fail(now time.Time) int {
	f.Count++
	if f.Count >= FreeTries {
		d := 30 * time.Second << min(f.Count-FreeTries, 7)
		d = min(d, time.Hour)
		f.Until = now.Add(d)
		return 0
	}
	return FreeTries - f.Count
}
