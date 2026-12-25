// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package daemon

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/roshanasingh4/khoj-os/policyd/internal/enforce"
	"github.com/roshanasingh4/khoj-os/policyd/internal/policy"
)

// Khoj Apps (docs/contracts.md, "Khoj Apps"): the store's catalog and
// Flatpak's system installation; main sets them under -root.
var (
	StoreCatalogPath = "/usr/share/khoj-os/store/catalog.json"
	FlatpakAppDir    = "/var/lib/flatpak/app"
)

// storeEvery is how often the installed store apps are read again.
const storeEvery = time.Minute

type storeScan struct {
	mu sync.Mutex
	at time.Time
}

// refresh reads the installed catalog apps at most every storeEvery.
func (s *storeScan) refresh(now time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.at.IsZero() && now.Sub(s.at) < storeEvery && !now.Before(s.at) {
		return
	}
	s.at = now
	policy.SetStoreApps(installedStoreApps())
}

// installedStoreApps are the catalog's Flatpak apps installed system-wide
// (a directory read per app, no flatpak process).
func installedStoreApps() []string {
	b, err := os.ReadFile(StoreCatalogPath)
	if err != nil || len(b) > 8<<20 {
		return nil
	}
	var c struct {
		Apps []struct {
			ID string `json:"id"`
		} `json:"apps"`
	}
	if json.Unmarshal(b, &c) != nil {
		return nil
	}
	var out []string
	for _, a := range c.Apps {
		if !policy.ValidApp(a.ID) || !enforce.IsFlatpakID(a.ID) {
			continue
		}
		if _, err := os.Stat(filepath.Join(FlatpakAppDir, a.ID, "current")); err == nil {
			out = append(out, a.ID)
		}
	}
	return out
}
