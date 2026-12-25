// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package auth

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"os"
	"strings"
)

// Signing domains: a signature made for one use is never valid for another.
const (
	DomainEnrolFile = "khoj-school/enrol-file/v1\n"
	DomainCommand   = "khoj-school/command/v1\n"
	DomainConfig    = "khoj-school/config/v1\n" // X-Khoj-Signature on config replies and 410 released
)

// Key is the school server's ed25519 signing key. It signs USB enrolment
// files and remote commands; computers pin its public key when they enrol.
type Key struct {
	Private ed25519.PrivateKey
	Public  ed25519.PublicKey
}

// LoadKey reads the key file (the 32-byte seed, base64), making it on
// first start.
func LoadKey(path string) (*Key, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		seed := make([]byte, ed25519.SeedSize)
		if _, err := rand.Read(seed); err != nil {
			return nil, err
		}
		if err := os.WriteFile(path, []byte(base64.StdEncoding.EncodeToString(seed)+"\n"), 0o600); err != nil {
			return nil, err
		}
		return KeyFromSeed(seed), nil
	}
	if err != nil {
		return nil, err
	}
	seed, err := base64.StdEncoding.DecodeString(strings.TrimSpace(string(data)))
	if err != nil || len(seed) != ed25519.SeedSize {
		return nil, errors.New("signing key file: not a base64 ed25519 seed")
	}
	return KeyFromSeed(seed), nil
}

// KeyFromSeed makes a key from a seed.
func KeyFromSeed(seed []byte) *Key {
	p := ed25519.NewKeyFromSeed(seed)
	return &Key{Private: p, Public: p.Public().(ed25519.PublicKey)}
}

// PublicB64 is the public key, standard base64.
func (k *Key) PublicB64() string { return base64.StdEncoding.EncodeToString(k.Public) }

// Fingerprint is how staff compare keys by eye: the first 16 hex digits of
// SHA-256(public key), in groups of four.
func Fingerprint(pub []byte) string {
	s := sha256.Sum256(pub)
	h := strings.ToUpper(hex.EncodeToString(s[:8]))
	return h[0:4] + " " + h[4:8] + " " + h[8:12] + " " + h[12:16]
}

// Sign signs payload under a domain and returns the signature, base64.
func (k *Key) Sign(domain string, payload []byte) string {
	return base64.StdEncoding.EncodeToString(ed25519.Sign(k.Private, append([]byte(domain), payload...)))
}

// VerifySig checks a base64 signature.
func VerifySig(pub ed25519.PublicKey, domain string, payload []byte, sig string) bool {
	b, err := base64.StdEncoding.DecodeString(sig)
	if err != nil || len(b) != ed25519.SignatureSize || len(pub) != ed25519.PublicKeySize {
		return false
	}
	return ed25519.Verify(pub, append([]byte(domain), payload...), b)
}
