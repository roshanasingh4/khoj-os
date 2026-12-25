// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package web

// Khoj OS computers: the /link page a guardian opens by scanning the QR
// code on a computer, the list of computers, the rules (device policy)
// editor with daily computer time, and unlinking.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"maps"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/roshanasingh4/khoj-os/dashboard/internal/api"
	"github.com/roshanasingh4/khoj-os/dashboard/internal/auth"
	"github.com/roshanasingh4/khoj-os/dashboard/internal/policy"
	"github.com/roshanasingh4/khoj-os/dashboard/internal/store"
)

const (
	linkLookupLimit  = 60 // unknown link codes per client address
	linkLookupWindow = 15 * time.Minute
	linkCollectBy    = 10 * time.Minute // as api.ClaimCollectTTL
	osUsageDays      = 14
	osMaxGroupName   = 80
	osMaxNickname    = 64
)

func (w *Web) registerOSDevices(mux *http.ServeMux) {
	mux.HandleFunc("GET /link", w.linkPage)
	mux.HandleFunc("POST /link/signin", w.linkSignin)
	mux.HandleFunc("POST /link/decide", w.withUser(w.linkDecide))
	mux.HandleFunc("GET /computers", w.withUser(w.computersPage))
	mux.HandleFunc("GET /computers/{id}", w.withUser(w.computerPage))
	mux.HandleFunc("POST /computers/{id}/policy", w.withUser(w.computerPolicySave))
	mux.HandleFunc("POST /computers/{id}/unlink", w.withUser(w.computerUnlink))
	mux.HandleFunc("POST /computers/{id}/command", w.withUser(w.computerCommand))
	mux.HandleFunc("POST /computers/{id}/pin", w.withUser(w.computerPin))
	w.registerFamily(mux)
}

// SessionUser returns the signed-in account of r and its CSRF token, for
// the guardian endpoint in the API (PUT /api/devices/{id}/policy).
func (w *Web) SessionUser(r *http.Request) (store.User, string, bool) {
	se, u, _, ok := w.loadSession(r)
	return u, se.CSRF, ok
}

// PublicURL is the dashboard's public URL, for the QR code links.
func (w *Web) PublicURL(r *http.Request) string { return w.baseURL(r) }

// --- the link page ---

// Link page views.
const (
	linkInvalid  = "invalid"  // unknown code
	linkExpired  = "expired"  // shown too long without an answer
	linkSignin   = "signin"   // waiting; the guardian is not signed in
	linkApprove  = "approve"  // waiting; signed in
	linkDone     = "done"     // approved or collected
	linkDenied   = "denied"   // a guardian said it is not theirs
	linkNoGroups = "nogroups" // signed in, but in no family or class group
)

type linkData struct {
	View        string
	Code        string
	Claim       store.DeviceClaim
	Groups      []store.Group
	NewGroup    bool // an admin with no groups yet: a family group is made
	GroupID     int64
	Nickname    string
	Email       string
	MinutesLeft int
	Waiting     bool // approved but not yet collected: the page refreshes
	Error       string
}

// Step reports where the guardian is in the three steps (scan, sign in,
// approve): 1 for done, 0 for current, -1 for to come.
func (d linkData) Step(n int) int {
	cur := map[string]int{linkSignin: 2, linkApprove: 3, linkNoGroups: 3, linkDone: 4}[d.View]
	switch {
	case cur == 0:
		return -1
	case n < cur:
		return 1
	case n == cur:
		return 0
	}
	return -1
}

func validLinkCode(c string) bool {
	if len(c) != 43 {
		return false
	}
	for i := 0; i < len(c); i++ {
		b := c[i]
		if !(b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z' || b >= '0' && b <= '9' || b == '-' || b == '_') {
			return false
		}
	}
	return true
}

// loadLink looks the claim up for the link page. ok is false if the page
// should show linkInvalid.
func (w *Web) loadLink(rw http.ResponseWriter, r *http.Request, code string) (store.DeviceClaim, bool, error) {
	ip := w.opt.ClientIP(r)
	if !validLinkCode(code) || w.osLink.Blocked(ip) {
		w.osLink.Add(ip)
		return store.DeviceClaim{}, false, nil
	}
	c, err := w.st.DeviceClaimByLink(r.Context(), auth.HashToken(code))
	if errors.Is(err, store.ErrNotFound) {
		w.osLink.Add(ip)
		return c, false, nil
	}
	return c, err == nil, err
}

func (w *Web) linkPage(rw http.ResponseWriter, r *http.Request) {
	w.showLink(rw, r, r.URL.Query().Get("c"), http.StatusOK, "", linkData{})
}

// showLink renders the link page for code in whatever state the claim is.
// form carries values to show again after an error.
func (w *Web) showLink(rw http.ResponseWriter, r *http.Request, code string, status int, errKey string, form linkData) {
	c, ok, err := w.loadLink(rw, r, code)
	if err != nil {
		w.internal(rw, r, "link lookup", err)
		return
	}
	d := form
	d.Code, d.Claim = code, c
	se, u, th, signedIn := w.loadSession(r)
	if signedIn {
		r = r.WithContext(withState(r.Context(), &reqState{user: &u, session: se, tokenHash: th, lang: w.lang(r)}))
	}
	now := w.Now()
	switch {
	case !ok:
		d.View = linkInvalid
		if status == http.StatusOK {
			status = http.StatusNotFound
		}
	case c.State == store.ClaimDenied:
		d.View = linkDenied
	case c.State == store.ClaimApproved || c.State == store.ClaimUsed:
		d.View = linkDone
		d.Waiting = c.State == store.ClaimApproved && now.Before(c.ExpiresAt)
	case !now.Before(c.ExpiresAt):
		d.View = linkExpired
	case !signedIn:
		d.View = linkSignin
	default:
		d.View = linkApprove
		d.MinutesLeft = int(c.ExpiresAt.Sub(now).Minutes()) + 1
		var uid int64
		if u.Role != store.RoleAdmin {
			uid = u.ID
		}
		gs, err := w.st.ListGroups(r.Context(), uid)
		if err != nil {
			w.internal(rw, r, "groups", err)
			return
		}
		d.Groups = gs
		switch {
		case len(gs) == 0 && u.Role == store.RoleAdmin:
			d.NewGroup = true
		case len(gs) == 0:
			d.View = linkNoGroups
		}
		if d.Nickname == "" {
			d.Nickname = c.DeviceName
		}
		if d.GroupID == 0 && len(gs) > 0 {
			d.GroupID = gs[0].ID
		}
	}
	d.Error = errKey
	p := &Page{Title: "link.title", Nav: "computers", Data: d}
	if !signedIn {
		p.CSRF = w.anonCSRF(rw, r)
	}
	// The page holds a secret in its address: never let it be cached.
	rw.Header().Set("Referrer-Policy", "no-referrer")
	w.render(rw, r, status, "link", p)
}

func (w *Web) linkSignin(rw http.ResponseWriter, r *http.Request) {
	if !w.checkAnonCSRF(rw, r) {
		w.errorPage(rw, r, http.StatusForbidden, "err.csrf")
		return
	}
	code := r.PostFormValue("c")
	email := strings.ToLower(strings.TrimSpace(r.PostFormValue("email")))
	pw := r.PostFormValue("password")
	fail := func(status int, key string) {
		w.showLink(rw, r, code, status, key, linkData{Email: email})
	}
	if len(email) > 254 {
		fail(http.StatusUnauthorized, "err.login")
		return
	}
	// The same limits as the sign-in page, sharing its counters.
	ip := w.opt.ClientIP(r)
	if w.loginIP.Blocked(ip) || w.loginUser.Blocked(email) {
		w.log.Warn("login rate limited")
		fail(http.StatusTooManyRequests, "err.toomany")
		return
	}
	u, err := w.st.UserByEmail(r.Context(), email)
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		w.internal(rw, r, "login lookup", err)
		return
	}
	if err != nil {
		auth.BurnTime(pw)
	}
	if err != nil || !auth.VerifyPassword(u.PasswordHash, pw) {
		w.loginIP.Add(ip)
		w.loginUser.Add(email)
		w.log.Info("login failed")
		fail(http.StatusUnauthorized, "err.login")
		return
	}
	w.loginUser.Reset(email)
	if err := w.startSession(rw, r, u); err != nil {
		w.internal(rw, r, "start session", err)
		return
	}
	w.log.Info("login", "user", u.ID)
	http.Redirect(rw, r, "/link?c="+url.QueryEscape(code), http.StatusSeeOther)
}

func (w *Web) linkDecide(rw http.ResponseWriter, r *http.Request, st *reqState) {
	code := r.PostFormValue("c")
	c, ok, err := w.loadLink(rw, r, code)
	if err != nil {
		w.internal(rw, r, "link lookup", err)
		return
	}
	now := w.Now()
	if !ok || c.State != store.ClaimWaiting || !now.Before(c.ExpiresAt) {
		w.showLink(rw, r, code, http.StatusConflict, "", linkData{})
		return
	}
	h := auth.HashToken(code)
	back := "/link?c=" + url.QueryEscape(code)
	if r.PostFormValue("decision") == "deny" {
		if err := w.st.DenyDeviceClaim(r.Context(), h, st.user.Email, now); err != nil && !errors.Is(err, store.ErrNotFound) {
			w.internal(rw, r, "deny claim", err)
			return
		}
		w.audit(r, "device.deny", c.DeviceName)
		redirect(rw, r, back, "")
		return
	}
	if r.PostFormValue("decision") != "approve" {
		w.showLink(rw, r, code, http.StatusBadRequest, "os.err.decision", linkData{})
		return
	}
	nick, ok := cleanName(r.PostFormValue("nickname"), osMaxNickname)
	form := linkData{Nickname: r.PostFormValue("nickname")}
	if !ok {
		w.showLink(rw, r, code, http.StatusBadRequest, "os.err.nickname", form)
		return
	}
	// The guardian's declaration and consent (compliance/CONSENT.md). The
	// approval, with who and when, is the consent record.
	if r.PostFormValue("consent") != "yes" {
		w.showLink(rw, r, code, http.StatusBadRequest, "os.err.consent", form)
		return
	}
	var g store.Group
	if gid, err := strconv.ParseInt(r.PostFormValue("group"), 10, 64); err == nil && gid > 0 {
		form.GroupID = gid
		g, err = w.st.Group(r.Context(), gid)
		if errors.Is(err, store.ErrNotFound) {
			w.showLink(rw, r, code, http.StatusBadRequest, "err.group", form)
			return
		}
		if err != nil {
			w.internal(rw, r, "group", err)
			return
		}
		if st.user.Role != store.RoleAdmin {
			member, err := w.st.IsMember(r.Context(), gid, st.user.ID)
			if err != nil {
				w.internal(rw, r, "membership", err)
				return
			}
			if !member {
				w.showLink(rw, r, code, http.StatusBadRequest, "err.group", form)
				return
			}
		}
	} else {
		// Only an admin with no groups at all gets here from the form: make
		// the family's group, so linking works on a new dashboard.
		gs, err := w.st.ListGroups(r.Context(), 0)
		if err != nil {
			w.internal(rw, r, "groups", err)
			return
		}
		if st.user.Role != store.RoleAdmin || len(gs) > 0 {
			w.showLink(rw, r, code, http.StatusBadRequest, "err.group", form)
			return
		}
		name, ok := cleanName(r.PostFormValue("group_name"), osMaxGroupName)
		if !ok {
			w.showLink(rw, r, code, http.StatusBadRequest, "err.name", form)
			return
		}
		id, err := w.st.CreateGroup(r.Context(), name, now)
		if err != nil {
			w.internal(rw, r, "create group", err)
			return
		}
		if err := w.st.AddMember(r.Context(), id, st.user.ID); err != nil {
			w.internal(rw, r, "add member", err)
			return
		}
		w.audit(r, "group.create", name)
		g = store.Group{ID: id, Name: name}
	}
	if err := w.st.ApproveDeviceClaim(r.Context(), h, g.ID, nick, st.user.Email, now, now.Add(linkCollectBy)); err != nil {
		if errors.Is(err, store.ErrNotFound) { // expired or decided meanwhile
			w.showLink(rw, r, code, http.StatusConflict, "", linkData{})
			return
		}
		w.internal(rw, r, "approve claim", err)
		return
	}
	w.audit(r, "device.approve", fmt.Sprintf("%s (%s)", nick, g.Name))
	redirect(rw, r, back, "")
}

// --- shared helpers for computers ---

// loadComputer returns the Khoj OS computer named in the path if the user
// may see it.
func (w *Web) loadComputer(rw http.ResponseWriter, r *http.Request, st *reqState) (store.OSDevice, bool) {
	id := r.PathValue("id")
	if len(id) != 36 {
		w.notFound(rw, r)
		return store.OSDevice{}, false
	}
	d, err := w.st.OSDevice(r.Context(), id)
	if errors.Is(err, store.ErrNotFound) {
		w.notFound(rw, r)
		return d, false
	}
	if err != nil {
		w.internal(rw, r, "computer", err)
		return d, false
	}
	if st.user.Role != store.RoleAdmin {
		ok, err := w.st.IsMember(r.Context(), d.GroupID, st.user.ID)
		if err != nil {
			w.internal(rw, r, "membership", err)
			return d, false
		}
		if !ok {
			// Same answer as a missing computer, so viewers cannot probe ids.
			w.notFound(rw, r)
			return d, false
		}
	}
	return d, true
}

// localNow is the time on the computers' wall clocks. Khoj OS computers
// and the dashboard are expected to share a time zone (the server's TZ,
// Asia/Kolkata on a typical install).
func (w *Web) localNow() time.Time { return w.Now().Local() }

func dayKey(t time.Time) string { return policy.Days[(int(t.Weekday())+6)%7] }

// computerStatus is the summary shown for a computer.
type computerStatus struct {
	Allowed   bool   // the rules allow the computer now
	Until     string // "HH:MM" when the current allowed range ends
	From      string // "HH:MM" when the next range today starts, if any
	TodayUsed int    // minutes today, -1 if not reported
	Limit     int    // daily limit in minutes, 0 for none
	ExamMode  bool
	Ribbon    template.HTML
	// Meter is today's time against the limit, empty without both.
	Meter      template.HTML
	Waiting    bool // never fetched its rules
	Bad        bool // the stored policy cannot be read
	LastSeenAt time.Time
}

func (w *Web) statusOf(r *http.Request, lang string, d store.OSDevice) (computerStatus, error) {
	now := w.localNow()
	s := computerStatus{TodayUsed: -1, LastSeenAt: d.LastSeenAt, Waiting: d.LastSeenAt.IsZero()}
	// The database keeps only the hour; while the server has seen the
	// computer since it started, show the exact time (never stored).
	if !d.LiveAt.IsZero() {
		s.LastSeenAt = d.LiveAt
	}
	p, err := policy.Parse(d.Policy)
	if err != nil {
		s.Bad = true
		return s, nil
	}
	s.ExamMode = p.ExamMode
	if p.DailyLimitMinutes != nil {
		s.Limit = *p.DailyLimitMinutes
	}
	ranges := p.Ranges()[dayKey(now)]
	m := now.Hour()*60 + now.Minute()
	for _, rg := range ranges {
		if m >= rg[0] && m < rg[1] {
			s.Allowed, s.Until = true, policy.FormatClock(rg[1])
			break
		}
		if rg[0] > m && s.From == "" {
			s.From = policy.FormatClock(rg[0])
		}
	}
	today := now.Format(time.DateOnly)
	days, err := w.st.Usage(r.Context(), d.ID, today, today)
	if err != nil {
		return s, err
	}
	if len(days) == 1 {
		s.TodayUsed = days[0].Minutes
		if s.Limit > 0 && s.TodayUsed >= s.Limit {
			s.Allowed = false
		}
	}
	s.Ribbon = ribbonSVG(ranges, m, ribbonLabel(lang, ranges))
	if s.TodayUsed >= 0 && s.Limit > 0 {
		s.Meter = meterSVG(s.TodayUsed, s.Limit)
	}
	return s, nil
}

// meterSVG draws today's minutes against the daily limit as a thin bar.
// The numbers are next to it in text.
func meterSVG(used, limit int) template.HTML {
	cls := "meter-fill"
	if used >= limit {
		cls += " meter-over"
	}
	w := min(used, limit) * 1000 / limit
	if used > 0 {
		w = max(w, 16)
	}
	return template.HTML(fmt.Sprintf(`<svg class="meter" viewBox="0 0 1000 8" preserveAspectRatio="none" aria-hidden="true" focusable="false">`+
		`<rect class="meter-track" x="0" y="0" width="1000" height="8"/><rect class="%s" x="0" y="0" width="%d" height="8"/></svg>`, cls, w))
}

// ribbonLabel describes a day's allowed ranges in words.
func ribbonLabel(lang string, ranges [][2]int) string {
	if len(ranges) == 0 {
		return T(lang, "os.day.off.long")
	}
	parts := make([]string, len(ranges))
	for i, rg := range ranges {
		parts[i] = T(lang, "os.range", policy.FormatClock(rg[0]), policy.FormatClock(rg[1]))
	}
	return T(lang, "os.allowed", strings.Join(parts, ", "))
}

// ribbonSVG draws one day as a 24-hour band: allowed time filled, the
// rest hatched, ticks every six hours, and now (minutes, -1 for none) as
// a marker. The band stretches to its box; JavaScript in the editor moves
// the rect with class "ribbon-on".
func ribbonSVG(ranges [][2]int, now int, label string) template.HTML {
	var b strings.Builder
	fmt.Fprintf(&b, `<svg class="ribbon" viewBox="0 0 1440 24" preserveAspectRatio="none" role="img" aria-label="%s">`,
		template.HTMLEscapeString(label))
	b.WriteString(`<rect class="ribbon-off" x="0" y="0" width="1440" height="24"/>`)
	if len(ranges) == 0 {
		// One empty rect keeps the editor's script simple.
		b.WriteString(`<rect class="ribbon-on" x="0" y="0" width="0" height="24"/>`)
	}
	for _, rg := range ranges {
		fmt.Fprintf(&b, `<rect class="ribbon-on" x="%d" y="0" width="%d" height="24"/>`, rg[0], rg[1]-rg[0])
	}
	for _, x := range []int{360, 720, 1080} {
		fmt.Fprintf(&b, `<line class="ribbon-tick" x1="%d" y1="0" x2="%d" y2="24" vector-effect="non-scaling-stroke"/>`, x, x)
	}
	if now >= 0 {
		fmt.Fprintf(&b, `<line class="ribbon-now" x1="%d" y1="0" x2="%d" y2="24" vector-effect="non-scaling-stroke"/>`, now, now)
	}
	b.WriteString(`</svg>`)
	return template.HTML(b.String())
}

// --- the list of computers ---

func (w *Web) computersPage(rw http.ResponseWriter, r *http.Request, st *reqState) {
	var uid int64
	if st.user.Role != store.RoleAdmin {
		uid = st.user.ID
	}
	ds, err := w.st.ListOSDevices(r.Context(), uid)
	if err != nil {
		w.internal(rw, r, "computers", err)
		return
	}
	var data homeData
	for _, d := range ds {
		c, err := w.cardOf(r, st.lang, d)
		if err != nil {
			w.internal(rw, r, "computer status", err)
			return
		}
		data.Cards = append(data.Cards, c)
	}
	groups := map[int64]bool{}
	for _, c := range data.Cards {
		groups[c.Device.GroupID] = true
	}
	for i := range data.Cards {
		data.Cards[i].ShowGroup = len(groups) > 1
	}
	if len(data.Cards) > 0 {
		c := data.Cards[0]
		wk, err := w.weekOf(r, st.lang, c.Device, c.Status.Limit)
		if err != nil {
			w.internal(rw, r, "usage", err)
			return
		}
		if wk.Reported > 0 {
			data.Report = &wk
		}
	}
	w.render(rw, r, http.StatusOK, "computers", &Page{Title: "os.list.title", Nav: "computers", Data: data})
}

// --- the rules editor ---

// Day modes in the editor.
const (
	dayOff   = "off"
	dayHours = "hours"
	dayAll   = "all"
)

type dayForm struct {
	Key    string // mon .. sun
	Mode   string
	Start  string // "HH:MM" for the time inputs
	End    string
	Ribbon template.HTML
	Error  string // i18n key
}

var limitPresets = []int{60, 90, 120, 180, 240}

type appChoice struct {
	ID      string
	On      bool
	Locked  bool // the browser cannot be turned off
	NameKey string
}

type policyForm struct {
	Days             []dayForm
	MultiRange       bool   // the policy has days with more than one range
	Limit            string // "none", a preset, or "custom"
	LimitCustom      string
	LimitPresets     []int
	Apps             []appChoice
	OtherApps        string
	InstallAllowed   bool
	BlockedSites     string
	AllowedSites     string
	ExamSites        string
	FamilyFilter     bool
	AllowedSitesOnly bool
	SafeSearch       bool
	ExamMode         bool
	AppRules         []appRuleForm
	Hub              string
	BlockedApps      string
	UpdateChannel    string
	UpdatesPaused    bool
	UpdateNightOnly  bool
	HealthReports    bool
	Revision         int64
	Errors           map[string]string   // field -> i18n key
	BadLines         map[string][]string // field -> lines that could not be read
}

func (f policyForm) Err(field string) string { return f.Errors[field] }

// Bad returns the lines of field that could not be read.
func (f policyForm) Bad(field string) []string { return f.BadLines[field] }

func appNameKey(id string) string {
	if slices.Contains(policy.KnownApps, id) {
		return "os.app." + id
	}
	return ""
}

func formFromPolicy(p policy.Policy, rev int64, lang string) policyForm {
	f := policyForm{
		LimitPresets: limitPresets, Limit: "none", InstallAllowed: p.InstallAllowed,
		AllowedSitesOnly: p.AllowedSitesOnly, SafeSearch: p.SafeSearch, ExamMode: p.ExamMode, Revision: rev,
		Errors: map[string]string{},
	}
	starts := p.Starts()
	for _, k := range policy.Days {
		rs := starts[k]
		df := dayForm{Key: k, Mode: dayOff, Start: "06:00", End: "21:00"}
		switch {
		case len(p.RunHours) == 0: // any time
			df.Mode = dayAll
		case len(rs) == 0:
		case len(rs) == 1 && rs[0] == [2]int{0, 1440}:
			df.Mode = dayAll
		default:
			df.Mode = dayHours
			df.Start, df.End = policy.FormatClock(rs[0][0]), endClock(rs[0][1])
			if len(rs) > 1 {
				f.MultiRange = true
			}
		}
		var own [][2]int
		switch {
		case df.Mode == dayAll:
			own = [][2]int{{0, 1440}}
		case df.Mode == dayHours:
			own = ownParts(rs)
		}
		df.Ribbon = ribbonSVG(own, -1, ribbonLabel(lang, own))
		f.Days = append(f.Days, df)
	}
	if p.DailyLimitMinutes != nil {
		m := *p.DailyLimitMinutes
		if slices.Contains(limitPresets, m) {
			f.Limit = strconv.Itoa(m)
		} else {
			f.Limit, f.LimitCustom = "custom", strconv.Itoa(m)
		}
	}
	var other []string
	for _, id := range policy.KnownApps {
		// A Khoj app newer than the policy shows as on: the computer allows it.
		f.Apps = append(f.Apps, appChoice{ID: id, On: p.AppAllowed(id), Locked: id == policy.BrowserApp, NameKey: appNameKey(id)})
	}
	for _, a := range p.AllowedApps {
		if !slices.Contains(policy.KnownApps, a) {
			other = append(other, a)
		}
	}
	f.OtherApps = strings.Join(other, "\n")
	f.BlockedSites = showSites(p.BlockedSites)
	f.AllowedSites = showSites(p.AllowedSites)
	f.ExamSites = showSites(p.ExamSites)
	f.FamilyFilter = p.FamilyFilter
	f.AppRules = appRuleForms(p)
	// Kept through the form as they are (the editor does not show them).
	f.Hub, f.BlockedApps = p.Hub, strings.Join(p.BlockedApps, " ")
	f.UpdateChannel, f.UpdatesPaused, f.UpdateNightOnly, f.HealthReports = p.UpdateChannel, p.UpdatesPaused, p.UpdateNightOnly, p.HealthReports
	return f
}

// endClock shows 24:00 as 00:00, which is how a time field writes midnight.
// ownParts gives the part of each range on its own day: a range past
// midnight is drawn up to the end of the day in the editor, where each day
// shows what it sets.
func ownParts(rs [][2]int) [][2]int {
	out := make([][2]int, 0, len(rs))
	for _, r := range rs {
		if r[1] <= r[0] {
			r[1] = 1440
		}
		out = append(out, r)
	}
	return out
}

func endClock(m int) string {
	if m == 1440 {
		return "00:00"
	}
	return policy.FormatClock(m)
}

func splitLines(s string) []string {
	var out []string
	for _, l := range strings.FieldsFunc(s, func(r rune) bool { return r == '\n' || r == '\r' || r == ',' }) {
		if l = strings.TrimSpace(l); l != "" {
			out = append(out, l)
		}
	}
	return out
}

// policyFromForm reads the editor's form. On error the form is returned
// with Errors set, holding what the guardian typed.
func policyFromForm(r *http.Request, lang string) (policy.Policy, policyForm, bool) {
	f := policyForm{LimitPresets: limitPresets, Errors: map[string]string{}, BadLines: map[string][]string{}}
	f.Revision, _ = strconv.ParseInt(r.PostFormValue("revision"), 10, 64)
	p := policy.Policy{Version: policy.Version}

	days := map[string][2]int{}
	for _, k := range policy.Days {
		df := dayForm{Key: k, Mode: r.PostFormValue("day_" + k), Start: r.PostFormValue("start_" + k), End: r.PostFormValue("end_" + k)}
		switch df.Mode {
		case dayOff:
		case dayAll:
			days[k] = [2]int{0, 1440}
		case dayHours:
			s, ok1 := policy.ParseClock(df.Start, false)
			e, ok2 := policy.ParseClock(df.End, true)
			if ok2 && e == 0 {
				e = 1440 // a time field's 00:00 as an end is midnight
			}
			switch {
			case !ok1 || !ok2:
				df.Error = "os.err.time"
			case e == s:
				df.Error = "os.err.order"
			default:
				// An end at or before the start runs past midnight.
				days[k] = [2]int{s, e}
			}
		default:
			df.Mode, df.Error = dayOff, "os.err.time"
		}
		if df.Error != "" {
			f.Errors["day_"+k] = df.Error
		}
		f.Days = append(f.Days, df)
	}
	p.RunHours = policy.FromDays(days)
	if len(days) == 0 && len(f.Errors) == 0 {
		// An empty run_hours would allow any time.
		f.Errors["days"] = "os.err.noday"
	}
	for i := range f.Days {
		var own [][2]int
		if rg, ok := days[f.Days[i].Key]; ok {
			own = ownParts([][2]int{rg})
		}
		f.Days[i].Ribbon = ribbonSVG(own, -1, ribbonLabel(lang, own))
	}

	f.Limit, f.LimitCustom = r.PostFormValue("limit"), strings.TrimSpace(r.PostFormValue("limit_custom"))
	switch {
	case f.Limit == "none" || f.Limit == "":
		f.Limit = "none"
	case f.Limit == "custom":
		m, err := strconv.Atoi(f.LimitCustom)
		if err != nil || m < policy.MinDailyLimit || m > policy.MaxDailyLimit {
			f.Errors["limit"] = "os.err.limit"
		} else {
			p.DailyLimitMinutes = &m
		}
	default:
		m, err := strconv.Atoi(f.Limit)
		if err != nil || !slices.Contains(limitPresets, m) {
			f.Errors["limit"] = "os.err.limit"
		} else {
			p.DailyLimitMinutes = &m
		}
	}

	p.AllowedApps = []string{policy.BrowserApp}
	for _, id := range policy.KnownApps {
		on := id == policy.BrowserApp || r.PostFormValue("app_"+id) == "on"
		if on && id != policy.BrowserApp {
			p.AllowedApps = append(p.AllowedApps, id)
		}
		f.Apps = append(f.Apps, appChoice{ID: id, On: on, Locked: id == policy.BrowserApp, NameKey: appNameKey(id)})
	}
	f.OtherApps = r.PostFormValue("other_apps")
	for _, a := range splitLines(f.OtherApps) {
		switch {
		case !policy.ValidAppID(a):
			f.Errors["other_apps"] = "os.err.app"
			f.BadLines["other_apps"] = append(f.BadLines["other_apps"], a)
		case !slices.Contains(p.AllowedApps, a):
			p.AllowedApps = append(p.AllowedApps, a)
		}
	}

	f.BlockedSites, f.AllowedSites, f.ExamSites = r.PostFormValue("blocked_sites"), r.PostFormValue("allowed_sites"), r.PostFormValue("exam_sites")
	p.BlockedSites = readSites(&f, "blocked_sites", f.BlockedSites)
	p.AllowedSites = readSites(&f, "allowed_sites", f.AllowedSites)
	p.ExamSites = readSites(&f, "exam_sites", f.ExamSites)

	p.InstallAllowed = r.PostFormValue("install_allowed") == "on"
	p.AllowedSitesOnly = r.PostFormValue("allowed_sites_only") == "on"
	p.SafeSearch = r.PostFormValue("safe_search") == "on"
	p.ExamMode = r.PostFormValue("exam_mode") == "on"
	p.FamilyFilter = r.PostFormValue("family_filter") == "on"
	f.InstallAllowed, f.AllowedSitesOnly, f.SafeSearch, f.ExamMode = p.InstallAllowed, p.AllowedSitesOnly, p.SafeSearch, p.ExamMode
	f.FamilyFilter = p.FamilyFilter
	p.AppRules, f.AppRules = readAppRules(r, &f)
	// The checkboxes show every known app, so the policy says so: a known
	// app left unticked is off, and one that ships later stays allowed.
	v := policy.AppsVersion
	p.AllowedAppsVersion = &v
	f.Hub, f.BlockedApps = r.PostFormValue("hub"), r.PostFormValue("blocked_apps")
	p.Hub = f.Hub
	f.UpdateChannel = r.PostFormValue("update_channel")
	f.UpdatesPaused = r.PostFormValue("updates_paused") == "on"
	f.UpdateNightOnly = r.PostFormValue("update_night_only") == "on"
	f.HealthReports = r.PostFormValue("health_reports") == "on"
	p.UpdateChannel, p.UpdatesPaused, p.UpdateNightOnly, p.HealthReports = f.UpdateChannel, f.UpdatesPaused, f.UpdateNightOnly, f.HealthReports
	for _, a := range strings.Fields(f.BlockedApps) {
		// An app ticked or listed now is no longer blocked.
		if !slices.Contains(p.AllowedApps, a) && !slices.Contains(p.BlockedApps, a) {
			p.BlockedApps = append(p.BlockedApps, a)
		}
	}

	if len(f.Errors) > 0 {
		return p, f, false
	}
	if err := p.Validate(); err != nil {
		// The form cannot normally produce an invalid policy; the limits
		// on list lengths are the one way.
		var pe *policy.Error
		key := "os.err.policy"
		if errors.As(err, &pe) && strings.HasSuffix(pe.Field, "_sites") {
			key = "os.err.toomanysites"
			f.Errors[pe.Field] = key
		} else if errors.As(err, &pe) && strings.HasPrefix(pe.Field, "run_hours") {
			// A range past midnight runs into the next day's.
			key = "os.err.overlap"
			f.Errors["days"] = key
		} else if errors.As(err, &pe) && strings.HasPrefix(pe.Field, "allowed_apps") {
			key = "os.err.toomanyapps"
			f.Errors["other_apps"] = key
		} else if errors.As(err, &pe) && strings.HasPrefix(pe.Field, "app_rules") {
			key = "os.err.apprule"
			f.Errors["app_rules"] = key
		}
		f.Errors["policy"] = key
		return p, f, false
	}
	return p.Normalize(), f, true
}

// readSites reads one site per line. Each covers the whole site:
// "youtube.com" or a full address on it becomes "*.youtube.com".
func readSites(f *policyForm, field, text string) []string {
	out := []string{}
	for _, l := range splitLines(text) {
		s, err := policy.SiteFromInput(l)
		if err != nil {
			f.Errors[field] = "os.err.site"
			f.BadLines[field] = append(f.BadLines[field], l)
			continue
		}
		if !slices.Contains(out, s) {
			out = append(out, s)
		}
	}
	return out
}

// showSites writes site patterns one per line as a guardian would type them.
func showSites(list []string) string {
	out := make([]string, len(list))
	for i, s := range list {
		out[i] = strings.TrimPrefix(s, "*.")
	}
	return strings.Join(out, "\n")
}

type usageRow struct {
	Date    string
	Minutes int // -1 if not reported
	Bar     template.HTML
	Over    bool
	Today   bool
}

type computerData struct {
	Device   store.OSDevice
	Status   computerStatus
	Remote   remoteView
	Form     policyForm
	Usage    []usageRow
	Limit    int
	Total    int
	Days     int // days with a report
	AppToday []appUseRow
	AppWeek  []appUseRow
	Notices  []notice
	PinReset *pinResetView // the computer's waiting forgotten-PIN request, if any
	Card     childCard
	Week     weekView
	Routines []routineView
	Updates  updateView

	// Kids is each child's week when more than one child profile uses
	// the computer (Report only).
	Kids []kidWeek
}

// pinResetView is the forgotten-PIN card: the form, or that the new PIN
// is on its way.
type pinResetView struct {
	RequestedAt string
	Sending     bool // a set_pin for it is waiting for the computer
	Failed      bool // the computer refused the last one
}

// notice is one line for the guardian at the top of the computer page: a
// help alert or an event the computer reported.
type notice struct {
	Text  string
	Alert bool // a help alert, shown more strongly
}

// HasAlert reports whether a help alert is among the notices.
func (c computerData) HasAlert() bool {
	for _, n := range c.Notices {
		if n.Alert {
			return true
		}
	}
	return false
}

// noticeDays is how far back help alerts and events are shown.
const noticeDays = 7

// noticesOf lists help alerts, then clock changes (newest day first), of
// the last noticeDays days.
func (w *Web) noticesOf(r *http.Request, lang string, d store.OSDevice) ([]notice, error) {
	now := w.localNow()
	today := now.Format(time.DateOnly)
	days, err := w.st.Usage(r.Context(), d.ID, now.AddDate(0, 0, -(noticeDays-1)).Format(time.DateOnly), today)
	if err != nil {
		return nil, err
	}
	var out, clock []notice
	for i := len(days) - 1; i >= 0; i-- {
		u := days[i]
		if u.ClockChanges > 0 {
			clock = append(clock, notice{Text: T(lang, "os.notice.clock.day", formatDate(lang, u.Date), u.ClockChanges)})
		}
		switch {
		case u.SafetyAlerts == 0:
		case u.Date == today:
			out = append(out, notice{Text: T(lang, "os.notice.help.today"), Alert: true})
		default:
			out = append(out, notice{Text: T(lang, "os.notice.help.day", formatDate(lang, u.Date)), Alert: true})
		}
	}
	return append(out, clock...), nil
}

func (w *Web) usageRows(r *http.Request, d store.OSDevice, limit int) ([]usageRow, int, int, error) {
	now := w.localNow()
	from := now.AddDate(0, 0, -(osUsageDays - 1)).Format(time.DateOnly)
	today := now.Format(time.DateOnly)
	days, err := w.st.Usage(r.Context(), d.ID, from, today)
	if err != nil {
		return nil, 0, 0, err
	}
	got := map[string]int{}
	top := max(limit, 60)
	total := 0
	for _, u := range days {
		got[u.Date] = u.Minutes
		top = max(top, u.Minutes)
		total += u.Minutes
	}
	var rows []usageRow
	for i := 0; i < osUsageDays; i++ {
		date := now.AddDate(0, 0, -i).Format(time.DateOnly)
		m, ok := got[date]
		row := usageRow{Date: date, Minutes: -1, Today: i == 0}
		if ok {
			row.Minutes = m
			row.Over = limit > 0 && m > limit
		}
		row.Bar = usageBar(max(row.Minutes, 0), limit, top)
		rows = append(rows, row)
	}
	return rows, total, len(days), nil
}

// usageBar draws minutes as a bar on a scale of top minutes, with the daily
// limit as a mark. The numbers are next to it in text.
func usageBar(m, limit, top int) template.HTML {
	var b strings.Builder
	b.WriteString(`<svg class="usebar" viewBox="0 0 1000 16" preserveAspectRatio="none" aria-hidden="true" focusable="false">`)
	b.WriteString(`<rect class="usebar-track" x="0" y="0" width="1000" height="16"/>`)
	if m > 0 {
		cls := "usebar-fill"
		if limit > 0 && m > limit {
			cls += " usebar-over"
		}
		fmt.Fprintf(&b, `<rect class="%s" x="0" y="0" width="%d" height="16"/>`, cls, max(m*1000/top, 4))
	}
	if limit > 0 {
		x := limit * 1000 / top
		fmt.Fprintf(&b, `<line class="usebar-limit" x1="%d" y1="0" x2="%d" y2="16" vector-effect="non-scaling-stroke"/>`, x, x)
	}
	b.WriteString(`</svg>`)
	return template.HTML(b.String())
}

// renderComputer renders the computer's own page (its today).
func (w *Web) renderComputer(rw http.ResponseWriter, r *http.Request, st *reqState, d store.OSDevice, f *policyForm, status int, errKey string) {
	w.renderDevice(rw, r, st, d, f, status, errKey, "computer")
}

// renderDevice renders one of the computer's pages: "computer" (today),
// "rules" or "report".
func (w *Web) renderDevice(rw http.ResponseWriter, r *http.Request, st *reqState, d store.OSDevice, f *policyForm, status int, errKey, page string) {
	card, err := w.cardOf(r, st.lang, d)
	if err != nil {
		w.internal(rw, r, "computer status", err)
		return
	}
	s := card.Status
	var routines []routineView
	if f == nil {
		p, err := policy.Parse(d.Policy)
		if err != nil {
			w.log.Error("stored policy is not valid", "device", d.ID, "err", err)
			p = policy.Default()
		}
		ff := formFromPolicy(p, d.Revision, st.lang)
		f = &ff
		routines = routinesOf(p)
	} else if p, err := policy.Parse(d.Policy); err == nil {
		routines = routinesOf(p)
	}
	rows, total, n, err := w.usageRows(r, d, s.Limit)
	if err != nil {
		w.internal(rw, r, "usage", err)
		return
	}
	rv := card.Remote
	wk, err := w.weekOf(r, st.lang, d, s.Limit)
	if err != nil {
		w.internal(rw, r, "usage", err)
		return
	}
	today, week, err := w.appUseRows(r, d)
	if err != nil {
		w.internal(rw, r, "app usage", err)
		return
	}
	notices, err := w.noticesOf(r, st.lang, d)
	if err != nil {
		w.internal(rw, r, "notices", err)
		return
	}
	pin, err := w.pinResetOf(r, d)
	if err != nil {
		w.internal(rw, r, "pin reset", err)
		return
	}
	us, err := w.st.UpdateStatus(r.Context(), d.ID)
	if err != nil {
		w.internal(rw, r, "update status", err)
		return
	}
	var kids []kidWeek
	if page == "report" {
		if kids, err = w.kidsOf(r, st.lang, d); err != nil {
			w.internal(rw, r, "profile usage", err)
			return
		}
	}
	nav := map[string]string{"computer": "computer", "rules": "rules", "report": "report"}[page]
	w.render(rw, r, status, page, &Page{Nav: nav, Error: errKey,
		Data: computerData{Device: d, Status: s, Remote: rv, Form: *f, Usage: rows, Limit: s.Limit, Total: total, Days: n,
			AppToday: today, AppWeek: week, Notices: notices, PinReset: pin, Card: card, Week: wk, Routines: routines,
			Updates: updateViewOf(us, f.UpdatesPaused), Kids: kids}})
}

func (w *Web) computerPage(rw http.ResponseWriter, r *http.Request, st *reqState) {
	d, ok := w.loadComputer(rw, r, st)
	if !ok {
		return
	}
	w.renderComputer(rw, r, st, d, nil, http.StatusOK, "")
}

func (w *Web) computerPolicySave(rw http.ResponseWriter, r *http.Request, st *reqState) {
	d, ok := w.loadComputer(rw, r, st)
	if !ok {
		return
	}
	p, f, ok := policyFromForm(r, st.lang)
	if !ok {
		key := "os.err.form"
		if k := f.Errors["policy"]; k != "" {
			key = k
		}
		w.renderDevice(rw, r, st, d, &f, http.StatusBadRequest, key, "rules")
		return
	}
	_, err := w.st.SaveDevicePolicy(r.Context(), d.ID, p.JSON(), f.Revision, st.user.Email, w.Now())
	switch {
	case errors.Is(err, store.ErrConflict):
		// Someone else saved first: show their rules, and say so.
		fresh, err := w.st.OSDevice(r.Context(), d.ID)
		if err != nil {
			w.internal(rw, r, "computer", err)
			return
		}
		w.renderDevice(rw, r, st, fresh, nil, http.StatusConflict, "os.err.conflict", "rules")
		return
	case errors.Is(err, store.ErrNotFound):
		w.notFound(rw, r)
		return
	case err != nil:
		w.internal(rw, r, "save policy", err)
		return
	}
	w.audit(r, "device.policy", fmt.Sprintf("%s (%s)", d.Nickname, d.GroupName))
	redirect(rw, r, "/computers/"+d.ID+"/rules", "os_saved")
}

func (w *Web) computerUnlink(rw http.ResponseWriter, r *http.Request, st *reqState) {
	d, ok := w.loadComputer(rw, r, st)
	if !ok {
		return
	}
	if r.PostFormValue("confirm") != "yes" {
		w.renderDevice(rw, r, st, d, nil, http.StatusBadRequest, "err.confirm", "rules")
		return
	}
	// "Delete this child's data": unlink and erase everything held about
	// the computer. The audit entry names it by its id only.
	if err := w.st.EraseOSDevice(r.Context(), d.ID); err != nil && !errors.Is(err, store.ErrNotFound) {
		w.internal(rw, r, "erase computer", err)
		return
	}
	w.audit(r, "device.unlink", d.ID)
	redirect(rw, r, "/computers", "os_unlinked")
}

// --- per-app rules in the editor ---

// appLimitPresets are the daily limits offered for one app.
var appLimitPresets = []int{15, 30, 45, 60, 90, 120}

type appRuleForm struct {
	ID        string
	NameKey   string
	Limit     string // "none" or minutes
	Options   []int  // the presets, plus the saved limit if it is not one
	From, To  string // "HH:MM", both empty for any time
	Complex   bool   // hours the form cannot show; kept as they are
	HoursJSON string // the kept hours, for Complex
	Error     string // i18n key
}

// LimitMin is the chosen daily limit in minutes, 0 for none.
func (a appRuleForm) LimitMin() int {
	n, _ := strconv.Atoi(a.Limit)
	return n
}

// appRuleIDs lists the apps the editor offers rules for: Khoj's own apps
// (not the browser), the other allowed apps and any app with a rule.
func appRuleIDs(p policy.Policy) []string {
	var ids []string
	add := func(id string) {
		if id != policy.BrowserApp && !slices.Contains(ids, id) {
			ids = append(ids, id)
		}
	}
	for _, id := range policy.KnownApps {
		add(id)
	}
	for _, id := range p.AllowedApps {
		add(id)
	}
	for _, id := range slices.Sorted(maps.Keys(p.AppRules)) {
		add(id)
	}
	return ids
}

func limitOptions(limit *int) []int {
	opts := slices.Clone(appLimitPresets)
	if limit != nil && !slices.Contains(opts, *limit) {
		opts = append(opts, *limit)
		slices.Sort(opts)
	}
	return opts
}

func appRuleForms(p policy.Policy) []appRuleForm {
	var out []appRuleForm
	for _, id := range appRuleIDs(p) {
		r := p.AppRules[id]
		f := appRuleForm{ID: id, NameKey: appNameKey(id), Limit: "none", Options: limitOptions(r.DailyLimitMinutes)}
		if r.DailyLimitMinutes != nil {
			f.Limit = strconv.Itoa(*r.DailyLimitMinutes)
		}
		switch {
		case len(r.RunHours) == 0:
		case len(r.RunHours) == 1 && len(r.RunHours[0].Days) == len(policy.Days):
			f.From, f.To = r.RunHours[0].Start, r.RunHours[0].End
			if f.To == "24:00" {
				f.To = "00:00"
			}
		default:
			f.Complex = true
			b, _ := json.Marshal(r.RunHours)
			f.HoursJSON = string(b)
		}
		out = append(out, f)
	}
	return out
}

// readAppRules reads the per-app rows of the editor. Errors go into f.
func readAppRules(r *http.Request, f *policyForm) (map[string]policy.AppRule, []appRuleForm) {
	var rules map[string]policy.AppRule
	var forms []appRuleForm
	seen := map[string]bool{}
	for _, id := range r.PostForm["apprule"] {
		if !policy.ValidAppID(id) || id == policy.BrowserApp || seen[id] {
			continue
		}
		seen[id] = true
		af := appRuleForm{ID: id, NameKey: appNameKey(id), Limit: r.PostFormValue("applimit_" + id)}
		var rule policy.AppRule
		switch af.Limit {
		case "", "none":
			af.Limit = "none"
		default:
			m, err := strconv.Atoi(af.Limit)
			if err != nil || m < policy.MinDailyLimit || m > policy.MaxDailyLimit {
				af.Error = "os.err.limit"
			} else {
				rule.DailyLimitMinutes = &m
			}
		}
		af.Options = limitOptions(rule.DailyLimitMinutes)
		if kept := r.PostFormValue("apphours_" + id); kept != "" {
			af.Complex, af.HoursJSON = true, kept
			if err := json.Unmarshal([]byte(kept), &rule.RunHours); err != nil {
				af.Error = "os.err.time"
			}
		} else {
			af.From, af.To = strings.TrimSpace(r.PostFormValue("appfrom_"+id)), strings.TrimSpace(r.PostFormValue("appto_"+id))
			switch {
			case af.From == "" && af.To == "":
			default:
				s, ok1 := policy.ParseClock(af.From, false)
				e, ok2 := policy.ParseClock(af.To, true)
				switch {
				case !ok1 || !ok2:
					af.Error = "os.err.time"
				case e == s || (e == 0 && s == 0):
					af.Error = "os.err.order"
				default:
					end := af.To
					if e == 0 {
						end = "24:00" // a time field's 00:00 as an end is midnight
					}
					rule.RunHours = []policy.Range{{Days: slices.Clone(policy.Days), Start: af.From, End: end}}
				}
			}
		}
		if af.Error != "" {
			f.Errors["app_rules"] = af.Error
			f.Errors["apprule_"+id] = af.Error
		} else if !rule.Empty() {
			if rules == nil {
				rules = map[string]policy.AppRule{}
			}
			rules[id] = rule
		}
		forms = append(forms, af)
	}
	return rules, forms
}

// --- per-app usage ---

const appUseDays = 7

type appUseRow struct {
	ID      string
	NameKey string
	Minutes int
	Limit   int // the app's daily limit, 0 for none (today only)
	Over    bool
	Bar     template.HTML
}

// appUseRows returns today's minutes and the last 7 days' total for each
// app the computer reported, most used first.
func (w *Web) appUseRows(r *http.Request, d store.OSDevice) (today, week []appUseRow, err error) {
	now := w.localNow()
	todayKey := now.Format(time.DateOnly)
	list, err := w.st.AppUsage(r.Context(), d.ID, now.AddDate(0, 0, -(appUseDays-1)).Format(time.DateOnly), todayKey)
	if err != nil {
		return nil, nil, err
	}
	p, _ := policy.Parse(d.Policy)
	t, wk := map[string]int{}, map[string]int{}
	for _, a := range list {
		wk[a.App] += a.Minutes
		if a.Date == todayKey {
			t[a.App] += a.Minutes
		}
	}
	rows := func(m map[string]int, withLimit bool) []appUseRow {
		var out []appUseRow
		top := 30
		for id, v := range m {
			if v <= 0 {
				continue
			}
			row := appUseRow{ID: id, NameKey: appNameKey(id), Minutes: v}
			if withLimit {
				if l := p.AppRules[id].DailyLimitMinutes; l != nil {
					row.Limit = *l
					row.Over = v > *l
				}
			}
			top = max(top, v, row.Limit)
			out = append(out, row)
		}
		slices.SortFunc(out, func(a, b appUseRow) int {
			if a.Minutes != b.Minutes {
				return b.Minutes - a.Minutes
			}
			return strings.Compare(a.ID, b.ID)
		})
		for i := range out {
			out[i].Bar = usageBar(out[i].Minutes, out[i].Limit, top)
		}
		return out
	}
	return rows(t, true), rows(wk, false), nil
}

// --- instant commands ---

// Commander sends instant commands to Khoj OS computers; the API
// implements it (IssueCommand wakes the computer's long-poll).
type Commander interface {
	IssueCommand(ctx context.Context, u store.User, d store.OSDevice, typ string, minutes, warning int, requestID string) (store.OSCommand, bool, error)
	AllowCommand(u store.User) bool
	WaitingPinReset(ctx context.Context, deviceID string) (store.PinReset, bool, error)
	IssueSetPIN(ctx context.Context, u store.User, d store.OSDevice, pinHash, requestedAt string) (store.OSCommand, error)
}

// osOnlineWindow is how recent a command poll must be for the computer to
// count as online (as api.OnlineWindow).
const osOnlineWindow = 60 * time.Second

// remoteView is the computer's state as the "Right now" card shows it.
type remoteView struct {
	Online   bool
	Locked   bool
	Paused   bool
	Reported bool // the computer has said what its state is
}

func (w *Web) remoteOf(r *http.Request, d store.OSDevice) (remoteView, error) {
	st, err := w.st.RemoteState(r.Context(), d.ID)
	if err != nil {
		return remoteView{}, err
	}
	return remoteView{
		Online:   !d.LiveAt.IsZero() && w.Now().Sub(d.LiveAt) < osOnlineWindow,
		Locked:   st.Locked,
		Paused:   st.InternetPaused,
		Reported: !st.At.IsZero(),
	}, nil
}

var formCommands = map[string]bool{
	store.CommandLock: true, store.CommandUnlock: true, store.CommandAddTime: true,
	store.CommandPauseInternet: true, store.CommandResumeInternet: true,
}

// computerCommand is the no-script way to send a command: a form post,
// then the computer page with what was sent.
func (w *Web) computerCommand(rw http.ResponseWriter, r *http.Request, st *reqState) {
	d, ok := w.loadComputer(rw, r, st)
	if !ok {
		return
	}
	typ := r.PostFormValue("type")
	minutes := 0
	if typ == store.CommandAddTime {
		minutes, _ = strconv.Atoi(r.PostFormValue("minutes"))
	}
	if !formCommands[typ] || (typ == store.CommandAddTime && minutes != 15 && minutes != 30 && minutes != 60) {
		w.renderComputer(rw, r, st, d, nil, http.StatusBadRequest, "os.err.command")
		return
	}
	// A lock warns the child for a minute unless the guardian chose
	// "Lock now without warning" (warning_seconds=0).
	warning := 0
	if typ == store.CommandLock && r.PostFormValue("warning_seconds") != "0" {
		warning = 60
	}
	if w.Commands == nil {
		w.internal(rw, r, "command", errors.New("no command channel"))
		return
	}
	if !w.Commands.AllowCommand(*st.user) {
		w.renderComputer(rw, r, st, d, nil, http.StatusTooManyRequests, "err.toomany")
		return
	}
	c, _, err := w.Commands.IssueCommand(r.Context(), *st.user, d, typ, minutes, warning, "")
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			w.notFound(rw, r)
			return
		}
		w.internal(rw, r, "command", err)
		return
	}
	// The receipt: what was sent and, as soon as it comes, the computer's
	// own answer.
	redirect(rw, r, "/computers/"+d.ID+"/sent/"+c.ID, "")
}

// pinResetOf returns the forgotten-PIN card, or nil when the computer has
// no waiting request.
func (w *Web) pinResetOf(r *http.Request, d store.OSDevice) (*pinResetView, error) {
	if w.Commands == nil {
		return nil, nil
	}
	p, ok, err := w.Commands.WaitingPinReset(r.Context(), d.ID)
	if err != nil || !ok {
		return nil, err
	}
	v := &pinResetView{RequestedAt: p.RequestedAt}
	if p.CommandID == "" {
		return v, nil
	}
	c, err := w.st.OSCommand(r.Context(), d.ID, p.CommandID)
	if errors.Is(err, store.ErrNotFound) {
		return v, nil
	}
	if err != nil {
		return nil, err
	}
	switch {
	case c.AckedAt.IsZero() && w.Now().Before(c.ExpiresAt):
		v.Sending = true
	case c.Result == store.ResultFailed:
		v.Failed = true
	}
	return v, nil
}

// computerPin sends the new PIN's hash, made in the parent's browser, as
// set_pin. The PIN itself never reaches the dashboard.
func (w *Web) computerPin(rw http.ResponseWriter, r *http.Request, st *reqState) {
	d, ok := w.loadComputer(rw, r, st)
	if !ok {
		return
	}
	if w.Commands == nil {
		w.internal(rw, r, "set pin", errors.New("no command channel"))
		return
	}
	if !w.Commands.AllowCommand(*st.user) {
		w.renderComputer(rw, r, st, d, nil, http.StatusTooManyRequests, "err.toomany")
		return
	}
	hash, at := r.PostFormValue("pin_hash"), r.PostFormValue("requested_at")
	// First the confirm step (what the child will see), then the command.
	if r.PostFormValue("confirm") != "yes" {
		w.pinConfirm(rw, r, st, d, hash, at)
		return
	}
	c, err := w.Commands.IssueSetPIN(r.Context(), *st.user, d, hash, at)
	switch {
	case errors.Is(err, api.ErrBadCommand):
		w.renderPin(rw, r, st, d, http.StatusBadRequest, "os.pin.err.script", "", "")
		return
	case errors.Is(err, api.ErrNoPinReset):
		w.renderPin(rw, r, st, d, http.StatusConflict, "os.pin.err.gone", "", "")
		return
	case errors.Is(err, store.ErrNotFound):
		w.notFound(rw, r)
		return
	case err != nil:
		w.internal(rw, r, "set pin", err)
		return
	}
	redirect(rw, r, "/computers/"+d.ID+"/sent/"+c.ID, "")
}
