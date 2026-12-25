// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package enforce

import (
	"net/url"
	"slices"
)

// KhojOrigins are the local Khoj origins whose pages may open khoj:// links
// (docs/contracts.md, "Desktop session", "khoj:// links") without
// Chromium's prompt: khoj-web, the other Khoj services with pages and every
// known app's own port, on 127.0.0.1 only. No internet origin is ever
// listed, so a web page still gets the prompt.
func KhojOrigins(apps map[string][]string) []string {
	out := append([]string{LocalPages, HubPages, ProfilesPages, ClassroomPages, ReadAloudPages, BetaPages, StorePages}, FleetPages...)
	for _, pats := range apps {
		for _, pat := range pats {
			u, err := url.Parse(pat)
			if err != nil || u.Scheme != "http" || u.Hostname() != "127.0.0.1" || u.Port() == "" {
				continue
			}
			if o := "http://127.0.0.1:" + u.Port(); !slices.Contains(out, o) {
				out = append(out, o)
			}
		}
	}
	slices.Sort(out)
	return out
}
