// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package policy

import (
	"slices"
	"sync"
)

// AppsVersion is the version of the known-apps list. Raise it, and give
// the new apps that version in appSince, when Khoj apps are added.
//
//	1: khoj-browser, khoj-books, khoj-tutor, khoj-coding, khoj-wiki
//	2: khoj-lifeskills, khoj-skills, khoj-practice, khoj-welcome-tour
//	3: khoj-reading (the dashboard's version-2 policies never listed it,
//	   so they keep it allowed)
const AppsVersion = 3

// appSince is the AppsVersion each Khoj app came in, for apps after 1.
var appSince = map[string]int{
	"khoj-lifeskills":   2,
	"khoj-skills":       2,
	"khoj-practice":     2,
	"khoj-welcome-tour": 2,
	"khoj-reading":      3,
}

// Apps the image installs (launcher entries) that appSince does not list
// yet: newer than any policy, so allowed unless blocked by name.
var (
	installedMu sync.RWMutex
	installed   = map[string]bool{}
)

// SetInstalledApps records the ids of the apps the image installs
// (khoj-policyd reads them from the launcher entries at start).
func SetInstalledApps(ids []string) {
	installedMu.Lock()
	defer installedMu.Unlock()
	installed = map[string]bool{}
	for _, id := range ids {
		if ValidApp(id) && id != "khoj-browser" {
			installed[id] = true
		}
	}
}

// AppSince is the known-apps version an app came in: 1 for the first
// apps, AppsVersion+1 for an installed app not yet in the list, and 0 for
// any other id (a Flatpak, or nothing Khoj ships).
func AppSince(app string) int {
	if v, ok := appSince[app]; ok {
		return v
	}
	if slices.Contains(DefaultApps, app) {
		return 1
	}
	installedMu.RLock()
	defer installedMu.RUnlock()
	if installed[app] {
		return AppsVersion + 1
	}
	return 0
}

// newAppAllowed: app is a Khoj app that shipped after this policy's apps
// were chosen, and the guardian has not blocked it, so it is allowed. A
// policy saved before an app existed must not start blocking it.
func (p *Policy) newAppAllowed(app string) bool {
	if slices.Contains(p.BlockedApps, app) {
		return false
	}
	seen := p.AllowedAppsVersion
	if seen < 1 {
		seen = 1
	}
	return AppSince(app) > seen
}
