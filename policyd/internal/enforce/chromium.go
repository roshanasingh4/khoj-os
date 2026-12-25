// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package enforce

import (
	"maps"
	"net/url"
	"slices"
	"sort"
	"strings"

	"github.com/roshanasingh4/khoj-os/policyd/internal/policy"
)

// Local pages the browser may always open while it is locked down.
const (
	BlockedPage = "http://127.0.0.1:8730/blocked"
	// SignInPage is the lab sign-in screen; its scripts and styles are
	// under /setup and /shared.
	SignInPage = "http://127.0.0.1:8730/setup/signin/"
	LocalAPI   = "http://127.0.0.1:8730/api/policyd"
	LocalPages = "http://127.0.0.1:8730"
	// HubPages is the classroom hub's teacher view (khoj-hub-ctl, docs/contracts.md), one of Khoj's own pages.
	HubPages = "http://127.0.0.1:8736"
	// ProfilesPages is khoj-profiles: the profile picker, the Parent corner and the manager (docs/contracts.md).
	ProfilesPages = "http://127.0.0.1:8740"
	// ReadAloudPages is lang/'s read-aloud service, needed by every page
	// that reads text out, so it stays open in every mode.
	ReadAloudPages = "http://127.0.0.1:8738"
	// BetaPages is khoj-beta: Send feedback and Software updates. Open
	// where only listed sites open; not in exam mode (feedback is refused
	// there).
	BetaPages = "http://127.0.0.1:8756"
	// StorePages is Khoj Apps (store/), one of Khoj's own pages; not in
	// exam mode.
	StorePages = "http://127.0.0.1:8747"
)

// FleetPages are fleet/'s lab report pages (the collecting computer's
// report on 8763 and the agent's on 8764), Khoj's own pages like the hub's.
var FleetPages = []string{"http://127.0.0.1:8763", "http://127.0.0.1:8764"}

const (
	// ClassroomPages is the classroom teacher screen (classroom/, docs/contracts.md).
	ClassroomPages = "http://127.0.0.1:8745"
)

// LoopbackHosts are the names of this computer. In normal mode every port
// on them is blocked (security review P9), except Khoj's own services
// (OwnPages) and the apps the policy allows, so a program a student starts
// on a local port is closed by default.
var LoopbackHosts = []string{"127.0.0.1", "localhost", "localhost.", "[::1]", "0.0.0.0"}

// OwnPages are Khoj's own local services with pages or APIs that pages
// use (docs/contracts.md, "Local services"); not policyd's 8731, which
// pages reach through khoj-web, and not the apps, which follow the policy.
var OwnPages = []string{
	LocalPages, HubPages, "http://127.0.0.1:8737", ReadAloudPages, ProfilesPages,
	"http://127.0.0.1:8742", ClassroomPages, "http://127.0.0.1:8746", StorePages, "http://127.0.0.1:8748",
	"http://127.0.0.1:8751", "http://127.0.0.1:8752", BetaPages,
	"http://127.0.0.1:8760", "http://127.0.0.1:8761", FleetPages[0], FleetPages[1],
}

// Internal pages stay chrome:// inside the browser; it only shows them as
// khoj:// (khoj-browser ADR 0006). Policy patterns use chrome://.
var (
	// BaseBlocklist is in every mode: local files, internal pages,
	// developer tools and extensions.
	BaseBlocklist = []string{"file://*", "chrome://*", "view-source:*", "devtools://*", "chrome-extension://*", "javascript:*"}
	// InternalAllowed are the internal pages the kiosk still needs: the new
	// tab page and the browser's own block page.
	InternalAllowed = []string{"chrome://newtab", "chrome://new-tab-page", "chrome://blocked"}
	// BookSources are the sites the NCERT books download and its manual
	// fallback use. They stay open in normal and allowed-sites-only mode
	// (over the guardian's blocked_sites too); exam mode and the time-over
	// lock still block them.
	BookSources = []string{"ncert.nic.in", "www.ncert.nic.in"}
)

// AppPatterns maps app ids to the addresses that serve them, so an app the
// policy does not allow cannot be reached by a link either.
var AppPatterns = map[string][]string{
	"khoj-books":  {"http://127.0.0.1:8730/books"},
	"khoj-tutor":  {"http://127.0.0.1:8733", "http://127.0.0.1:8730/ask", "http://127.0.0.1:8730/api/tutor"},
	"khoj-wiki":   {"http://127.0.0.1:8734", "http://127.0.0.1:8730/wiki"},
	"khoj-coding": {"http://127.0.0.1:8735", "http://127.0.0.1:8730/coding"},
	// Life skills and My Documents (apps/life-skills/), also when khoj-web proxies it.
	"khoj-lifeskills": {"http://127.0.0.1:8739", "http://127.0.0.1:8730/life-skills"},
	// Typing and office skills (apps/skills-typing/).
	"khoj-skills": {"http://127.0.0.1:8741"},
	// Reading coach (apps/reading-coach/).
	"khoj-reading": {"http://127.0.0.1:8749"},
	// Pages khoj-web serves: maths practice (apps/practice/) and the welcome tour (apps/welcome-tour/).
	"khoj-practice":     {"http://127.0.0.1:8730/practice"},
	"khoj-welcome-tour": {"http://127.0.0.1:8730/tour"},
}

// MicrophoneApps are the apps that may use the microphone without a prompt,
// while the policy allows them: the reading coach listens to the child read
// (recognised on this computer, never stored).
var MicrophoneApps = map[string][]string{
	"khoj-reading": {"http://127.0.0.1:8749"},
}

// ChromiumPolicy builds the Chromium policy file for p. When blocked (the
// computer may not be used now) only the "Computer time is over" page and
// the local API it needs are open. The browser is locked down in every mode:
// no developer tools, private or guest windows, new profiles, local files
// or internal pages.
func ChromiumPolicy(p policy.Policy, blocked bool) map[string]any {
	return chromiumPolicy(p, blocked, AppPatterns)
}

func chromiumPolicy(p policy.Policy, blocked bool, apps map[string][]string) map[string]any {
	out := map[string]any{
		"DeveloperToolsAvailability": 2,
		"IncognitoModeAvailability":  1,
		"BrowserGuestModeEnabled":    false,
		"BrowserAddPersonEnabled":    false,
	}
	if p.SafeSearch {
		out["ForceGoogleSafeSearch"] = true
		out["ForceBingSafeSearch"] = 2
		out["ForceYouTubeRestrict"] = 1 // moderate
	}
	if p.FamilyFilter {
		// Use the system resolver, which sends everything to the family
		// filter (and nftables blocks other DNS), so the browser cannot
		// get around it with DNS over HTTPS.
		out["DnsOverHttpsMode"] = "off"
	}
	block := slices.Clone(BaseBlocklist)
	allow := slices.Clone(InternalAllowed)
	allowedApps, blockedApps := appPatterns(p, apps)
	switch {
	case blocked:
		block = append(block, "*")
		allow = []string{BlockedPage, LocalAPI}
	case p.Exam != nil:
		// The exam agent's exam: its page, its sites and its apps' pages
		// only. Everything else, https too, gets the browser's blocked page
		// (the agent answers only plain http).
		block = append(append(block, "*"), blockedApps...)
		allow = append(allow, examPatterns(p, apps)...)
		allow = append(allow, chromiumPatterns(p.ExamSites)...)
		out["DownloadRestrictions"] = 3
		out["PrintingEnabled"] = p.Exam.Printing
		if !p.Exam.Screenshots {
			out["DisableScreenshots"] = true
		}
		if !p.Exam.Clipboard {
			out["DefaultClipboardSetting"] = 2
		}
	case p.ExamMode:
		block = append(append(block, "*"), blockedApps...)
		allow = append(append(append(allow, LocalPages, HubPages, ProfilesPages, ClassroomPages, ReadAloudPages), allowedApps...), chromiumPatterns(p.ExamSites)...)
		allow = append(allow, FleetPages...)
		out["DownloadRestrictions"] = 3
	case p.AllowedSitesOnly:
		block = append(append(block, "*"), blockedApps...)
		allow = append(append(append(allow, LocalPages, HubPages, ProfilesPages, ClassroomPages, ReadAloudPages, BetaPages, StorePages), allowedApps...), chromiumPatterns(p.AllowedSites)...)
		allow = append(allow, FleetPages...)
		allow = append(allow, BookSources...)
	default:
		block = append(append(block, blockedApps...), chromiumPatterns(p.BlockedSites)...)
		block = append(block, LoopbackHosts...)
		for _, pat := range append(slices.Clone(OwnPages), allowedApps...) {
			for _, q := range loopbackNames(pat) {
				if !slices.Contains(allow, q) {
					allow = append(allow, q)
				}
			}
		}
		allow = append(allow, BookSources...)
	}
	out["URLBlocklist"] = block
	out["URLAllowlist"] = allow
	out["AutoLaunchProtocolsFromOrigins"] = []map[string]any{
		{"protocol": "khoj", "allowed_origins": KhojOrigins(apps)},
	}
	if !blocked {
		if mic := microphonePatterns(p); len(mic) > 0 {
			out["AudioCaptureAllowedUrls"] = mic
		}
	}
	return out
}

// examPatterns are the exam page's origin (every loopback name for a local
// one) and the pages of the exam's apps that p allows. Khoj's own pages
// (8730) open only when one of the apps lives there; the paths of apps that
// are not allowed stay blocked.
func examPatterns(p policy.Policy, apps map[string][]string) []string {
	var out []string
	if o := originOf(p.Exam.StartURL); o != "" {
		if strings.HasPrefix(o, "http://127.0.0.1:") {
			out = append(out, loopbackNames(o)...)
		} else {
			out = append(out, o)
		}
	}
	ids := slices.Sorted(maps.Keys(apps))
	for _, id := range ids {
		if ok, _ := p.AppAllowed(id); !ok {
			continue
		}
		for _, pat := range apps[id] {
			if strings.HasPrefix(pat, LocalPages+"/") {
				pat = LocalPages
			}
			for _, q := range loopbackNames(pat) {
				if !slices.Contains(out, q) {
					out = append(out, q)
				}
			}
		}
	}
	return out
}

// originOf is the scheme://host[:port] of an http(s) URL, "" if it is not
// one.
func originOf(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || u.User != nil {
		return ""
	}
	return u.Scheme + "://" + u.Host
}

// microphonePatterns lists the addresses of the MicrophoneApps that p allows.
func microphonePatterns(p policy.Policy) []string {
	ids := make([]string, 0, len(MicrophoneApps))
	for id := range MicrophoneApps {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	var out []string
	for _, id := range ids {
		if ok, _ := p.AppAllowed(id); ok {
			for _, pat := range MicrophoneApps[id] {
				out = append(out, loopbackNames(pat)...)
			}
		}
	}
	return out
}

// appPatterns returns the addresses of apps on other ports that p allows
// (needed where everything else is blocked) and of every app it does not
// allow.
func appPatterns(p policy.Policy, apps map[string][]string) (allowed, blocked []string) {
	ids := make([]string, 0, len(apps))
	for id := range apps {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		if ok, _ := p.AppAllowed(id); ok {
			for _, pat := range apps[id] {
				if !strings.HasPrefix(pat, LocalPages+"/") {
					allowed = append(allowed, pat)
				}
			}
		} else {
			for _, pat := range apps[id] {
				blocked = append(blocked, loopbackNames(pat)...)
			}
		}
	}
	return allowed, blocked
}

// loopbackNames writes a 127.0.0.1 pattern for every name the local
// services answer to. Chromium matches host names literally, so
// "localhost" needs its own entry.
func loopbackNames(pat string) []string {
	out := []string{pat}
	for _, name := range []string{"localhost", "localhost.", "[::1]"} {
		out = append(out, strings.Replace(pat, "127.0.0.1", name, 1))
	}
	return out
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

// SignInPolicy locks a browser policy to the lab sign-in screen: only the
// sign-in page, setup's and the design system's files, and the local API.
func SignInPolicy(p map[string]any) map[string]any {
	out := map[string]any{}
	for k, v := range p {
		out[k] = v
	}
	out["URLBlocklist"] = append(slices.Clone(BaseBlocklist), "*")
	out["URLAllowlist"] = []string{SignInPage, LocalPages + "/setup", LocalPages + "/shared", LocalAPI}
	return out
}
