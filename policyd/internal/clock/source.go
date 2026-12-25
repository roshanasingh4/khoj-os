// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package clock

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

// System reads the real clocks. Root is the root directory for /proc and
// /sys ("" or "/" for the real ones).
type System struct {
	Root string

	once   sync.Once
	bootID string
}

// Read implements Source.
func (s *System) Read() Reading {
	s.once.Do(func() {
		data, err := os.ReadFile(filepath.Join(s.root(), "proc/sys/kernel/random/boot_id"))
		if err == nil {
			s.bootID = strings.TrimSpace(string(data))
		}
		if s.bootID == "" {
			// Without a boot id every start of the daemon counts as a
			// boot: the floor still holds.
			s.bootID = "unknown-" + strconv.FormatInt(time.Now().UnixNano(), 36)
		}
	})
	return Reading{Wall: time.Now().Round(0), Boot: bootTime(), BootID: s.bootID}
}

// RTC implements Source: the first hardware clock, which Linux keeps in UTC.
func (s *System) RTC() time.Time {
	data, err := os.ReadFile(filepath.Join(s.root(), "sys/class/rtc/rtc0/since_epoch"))
	if err != nil {
		return time.Time{}
	}
	sec, err := strconv.ParseInt(strings.TrimSpace(string(data)), 10, 64)
	if err != nil || sec <= 0 {
		return time.Time{}
	}
	return time.Unix(sec, 0)
}

func (s *System) root() string {
	if s.Root == "" {
		return "/"
	}
	return s.Root
}

// Derived is a Source made from a wall clock function alone, with a boot
// clock that moves with it. It never sees a jump, so tests that only move
// time forward behave as before.
type Derived struct {
	Now func() time.Time
}

var derivedEpoch = time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)

// Read implements Source.
func (d Derived) Read() Reading {
	now := d.Now().Round(0)
	return Reading{Wall: now, Boot: now.Sub(derivedEpoch), BootID: "derived"}
}

// RTC implements Source.
func (d Derived) RTC() time.Time { return time.Time{} }
