// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package keys keeps a computer's ed25519 signing key: made once, at first
// boot, and never leaves the computer.
package keys

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/roshanasingh4/khoj-os/fleet/internal/atomicfile"
)

const header = "khoj-fleet-ed25519-seed-v1 "

// LoadOrCreate reads the key at path, or makes a new one if the file does
// not exist. The file holds only the 32-byte seed, readable by its owner.
func LoadOrCreate(path string) (ed25519.PrivateKey, bool, error) {
	k, err := Load(path)
	if err == nil {
		return k, false, nil
	}
	if !errors.Is(err, os.ErrNotExist) {
		return nil, false, err
	}
	seed := make([]byte, ed25519.SeedSize)
	if _, err := rand.Read(seed); err != nil {
		return nil, false, err
	}
	data := header + base64.StdEncoding.EncodeToString(seed) + "\n"
	if err := atomicfile.Write(path, []byte(data), 0o600); err != nil {
		return nil, false, err
	}
	return ed25519.NewKeyFromSeed(seed), true, nil
}

// Load reads an existing key.
func Load(path string) (ed25519.PrivateKey, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	s := strings.TrimSpace(string(data))
	if !strings.HasPrefix(s, header) {
		return nil, fmt.Errorf("%s: not a khoj fleet key", path)
	}
	seed, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(s, header))
	if err != nil || len(seed) != ed25519.SeedSize {
		return nil, fmt.Errorf("%s: damaged key", path)
	}
	return ed25519.NewKeyFromSeed(seed), nil
}
