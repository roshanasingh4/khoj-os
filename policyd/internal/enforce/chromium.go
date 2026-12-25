// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package enforce

import (
	"strings"

	"github.com/roshanasingh4/khoj-os/policyd/internal/policy"
)

// Local pages the browser may always open while it is locked down.
const (
	BlockedPage = "http://127.0.0.1:8730/blocked"
	LocalAPI    = "http://127.0.0.1:8730/api/policyd"
	LocalPages  = "http://127.0.0.1:8730"
	FamilyDoH   = "https://family.cloudflare-dns.com/dns-query"
)

// ChromiumPolicy builds the Chromium policy file for p. When blocked (the
// computer may not be used now) only the "Computer time is over" page and
// the local API it needs are open.
func ChromiumPolicy(p policy.Policy, blocked bool) map[string]any {
	out := map[string]any{}
	if p.SafeSearch {
		out["ForceGoogleSafeSearch"] = true
		out["ForceBingSafeSearch"] = 2
		out["ForceYouTubeRestrict"] = 1 // moderate
	}
	if p.FamilyFilter {
		// Same filter as the browser's default secure DNS (khoj-browser ADR
		// 0005). "automatic" falls back to the system resolver, which is
		// filtered too, on networks that block DNS over HTTPS.
		out["DnsOverHttpsMode"] = "automatic"
		out["DnsOverHttpsTemplates"] = FamilyDoH
	}
	switch {
	case blocked:
		out["URLBlocklist"] = []string{"*"}
		out["URLAllowlist"] = []string{BlockedPage, LocalAPI}
		lockDown(out)
	case p.ExamMode:
		// Khoj's own pages (home, books) stay open; the tutor is off
		// through the allowed apps.
		allow := []string{LocalPages, "khoj://newtab"}
		allow = append(allow, chromiumPatterns(p.ExamSites)...)
		out["URLBlocklist"] = []string{"*"}
		out["URLAllowlist"] = allow
		lockDown(out)
		out["DownloadRestrictions"] = 3
	case p.AllowedSitesOnly:
		allow := []string{LocalPages, "khoj://*"}
		allow = append(allow, chromiumPatterns(p.AllowedSites)...)
		out["URLBlocklist"] = []string{"*"}
		out["URLAllowlist"] = allow
	default:
		out["URLBlocklist"] = chromiumPatterns(p.BlockedSites)
	}
	return out
}

// lockDown turns off what could be used to get around a lock.
func lockDown(out map[string]any) {
	out["DeveloperToolsAvailability"] = 2
	out["IncognitoModeAvailability"] = 1
	out["BrowserGuestModeEnabled"] = false
	out["BrowserAddPersonEnabled"] = false
}

// chromiumPatterns turns site patterns into Chromium URL filter patterns.
// In Chromium's format "example.com" covers subdomains and ".example.com"
// is the host alone, so "example.com" becomes ".example.com" and
// "*.example.com" becomes "example.com".
func chromiumPatterns(sites []string) []string {
	out := []string{}
	for _, s := range sites {
		if rest, ok := strings.CutPrefix(s, "*."); ok {
			out = append(out, rest)
		} else {
			out = append(out, "."+s)
		}
	}
	return out
}
