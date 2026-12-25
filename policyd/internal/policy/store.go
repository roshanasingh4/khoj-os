// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package policy

import (
	"slices"
	"sync"
)

// Flatpak apps installed with Khoj Apps (store/): only the store may
// install, and only after the guardian's PIN, an approved request or while
// installs are unlocked, so an installed catalog app is one the guardian
// let in. Like a newer Khoj app (allowed_apps_version), it is allowed
// unless blocked_apps names it; exam mode allows only what it lists.
var (
	storeMu   sync.RWMutex
	storeApps = map[string]bool{}
)

// SetStoreApps records the store's installed catalog apps.
func SetStoreApps(ids []string) {
	m := map[string]bool{}
	for _, id := range ids {
		if ValidApp(id) {
			m[id] = true
		}
	}
	storeMu.Lock()
	storeApps = m
	storeMu.Unlock()
}

// StoreApp reports whether app was installed with Khoj Apps.
func StoreApp(app string) bool {
	storeMu.RLock()
	defer storeMu.RUnlock()
	return storeApps[app]
}

// storeAppAllowed: an installed store app the guardian did not block,
// outside exam mode.
func (p *Policy) storeAppAllowed(app string) bool {
	return !p.ExamMode && StoreApp(app) && !slices.Contains(p.BlockedApps, app)
}
