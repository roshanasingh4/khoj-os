// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package state

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"github.com/roshanasingh4/khoj-os/policyd/internal/atomicfile"
	"github.com/roshanasingh4/khoj-os/policyd/internal/pin"
)

// OfflineResult is the answer of CheckPINOffline.
type OfflineResult int

// Offline PIN check results.
const (
	// PINRight: the PIN matches the hash on disk.
	PINRight OfflineResult = iota
	// PINWrong: it does not; the failure is recorded.
	PINWrong
	// PINLocked: too many wrong PINs; try again after the wait.
	PINLocked
	// NotSetUp: there is no state at all, or setup never finished.
	NotSetUp
	// StateDamaged: the computer was set up, but the hash cannot be read.
	StateDamaged
)

// OfflineCheck is the full answer.
type OfflineCheck struct {
	Result       OfflineResult
	AttemptsLeft int
	Wait         time.Duration
}

// CheckPINOffline checks a guardian PIN against the hash in the state file,
// without the daemon, for recovery when khoj-policyd does not answer (lab
// recovery, security review L1). It uses the same wrong-PIN lockout, kept
// in the same file; only that field is rewritten, so the rest of the file
// (also one from a newer version) is left as it is. The daemon should not
// be running: it would write its own copy of the lockout over this one.
func (s Store) CheckPINOffline(p string, now time.Time) (OfflineCheck, error) {
	path := filepath.Join(s.Dir, StateFile)
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return OfflineCheck{Result: NotSetUp}, nil
	}
	if err != nil {
		return OfflineCheck{Result: StateDamaged}, err
	}
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return OfflineCheck{Result: StateDamaged}, err
	}
	var hash string
	var onboarded bool
	var lock pin.Lockout
	if v, ok := raw["pin_hash"]; ok && json.Unmarshal(v, &hash) != nil {
		return OfflineCheck{Result: StateDamaged}, errors.New("pin_hash unreadable")
	}
	if v, ok := raw["onboarded"]; ok && json.Unmarshal(v, &onboarded) != nil {
		return OfflineCheck{Result: StateDamaged}, errors.New("onboarded unreadable")
	}
	if v, ok := raw["pin_lockout"]; ok && json.Unmarshal(v, &lock) != nil {
		// A damaged lockout must not mean "no lockout".
		return OfflineCheck{Result: StateDamaged}, errors.New("pin_lockout unreadable")
	}
	if hash == "" {
		if onboarded {
			return OfflineCheck{Result: StateDamaged}, errors.New("set up, but no PIN hash")
		}
		return OfflineCheck{Result: NotSetUp}, nil
	}
	if w := lock.Wait(now); w > 0 {
		return OfflineCheck{Result: PINLocked, Wait: w}, nil
	}
	ok := p != "" && pin.Verify(p, hash)
	before := lock
	if ok {
		lock.Succeed()
	} else {
		lock.Fail(now)
	}
	if lock != before {
		b, err := json.Marshal(lock)
		if err != nil {
			return OfflineCheck{Result: StateDamaged}, err
		}
		raw["pin_lockout"] = b
		out, err := json.MarshalIndent(raw, "", "  ")
		if err != nil {
			return OfflineCheck{Result: StateDamaged}, err
		}
		if err := atomicfile.Write(path, append(out, '\n'), filePerm); err != nil {
			// The lockout could not be kept: refuse rather than allow
			// unlimited guesses.
			return OfflineCheck{Result: StateDamaged}, err
		}
	}
	if ok {
		return OfflineCheck{Result: PINRight}, nil
	}
	return OfflineCheck{Result: PINWrong, AttemptsLeft: max(0, pin.FreeTries-lock.Failures), Wait: lock.Wait(now)}, nil
}
