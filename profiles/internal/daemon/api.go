// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package daemon

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/roshanasingh4/khoj-os/profiles/internal/kidpin"
	"github.com/roshanasingh4/khoj-os/profiles/internal/policyd"
	"github.com/roshanasingh4/khoj-os/profiles/internal/sched"
	"github.com/roshanasingh4/khoj-os/profiles/internal/store"
	"github.com/roshanasingh4/khoj-os/profiles/internal/system"
)

// apiError is an error answer.
type apiError struct {
	status int
	code   string
	extra  map[string]any
}

func (e *apiError) Error() string { return e.code }

func fail(status int, code string) *apiError { return &apiError{status: status, code: code} }

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	if v != nil {
		json.NewEncoder(w).Encode(v)
	}
}

func writeErr(w http.ResponseWriter, err error) {
	var ae *apiError
	if !errors.As(err, &ae) {
		ae = fail(http.StatusInternalServerError, "failed")
	}
	body := map[string]any{"error": ae.code}
	for k, v := range ae.extra {
		body[k] = v
	}
	if ra, ok := ae.extra["retry_after"].(int); ok {
		w.Header().Set("Retry-After", strconv.Itoa(ra))
	}
	writeJSON(w, ae.status, body)
}

type ctxKey int

const adminKey ctxKey = 1

func isAdmin(r *http.Request) bool {
	v, _ := r.Context().Value(adminKey).(bool)
	return v
}

// Handler is the v1 API. On the admin socket (admin true) guardian writes
// need no PIN.
func (d *Daemon) Handler(admin bool) http.Handler {
	mux := http.NewServeMux()
	h := func(pattern string, fn func(*http.Request, map[string]json.RawMessage) (int, any, error)) {
		mux.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) {
			r = r.WithContext(context.WithValue(r.Context(), adminKey, admin))
			body := map[string]json.RawMessage{}
			if r.Method != http.MethodGet && r.Method != http.MethodHead {
				if ct := r.Header.Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
					writeErr(w, fail(http.StatusUnsupportedMediaType, "unsupported_media_type"))
					return
				}
				b, err := io.ReadAll(io.LimitReader(r.Body, 64<<10+1))
				if err != nil || len(b) > 64<<10 {
					writeErr(w, fail(http.StatusBadRequest, "bad_request"))
					return
				}
				if len(strings.TrimSpace(string(b))) > 0 && json.Unmarshal(b, &body) != nil {
					writeErr(w, fail(http.StatusBadRequest, "bad_request"))
					return
				}
			}
			status, v, err := fn(r, body)
			if err != nil {
				writeErr(w, err)
				return
			}
			writeJSON(w, status, v)
		})
	}
	h("GET /v1/profiles", d.apiList)
	h("POST /v1/profiles", d.apiCreate)
	h("PUT /v1/profiles/{id}", d.apiUpdate)
	h("DELETE /v1/profiles/{id}", d.apiDelete)
	h("POST /v1/profiles/{id}/extend", d.apiExtend)
	h("POST /v1/session/start", d.apiStart)
	h("POST /v1/session/end", d.apiEnd)
	h("GET /v1/active", d.apiActive)
	h("GET /v1/apps/allowed", d.apiAppAllowed)
	h("GET /v1/usage", d.apiUsage)
	h("GET /v1/rota", d.apiRota)
	h("PUT /v1/rota", d.apiSetRota)
	h("POST /v1/rota/fair", d.apiFair)
	h("POST /v1/guardian/check", d.apiGuardianCheck)
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) { writeErr(w, fail(http.StatusNotFound, "not_found")) })
	return mux
}

func str(m map[string]json.RawMessage, k string) string {
	var s string
	json.Unmarshal(m[k], &s)
	return s
}

// guardian checks the guardian PIN with khoj-policyd (or passes on the
// admin socket).
func (d *Daemon) guardian(r *http.Request, body map[string]json.RawMessage) error {
	if isAdmin(r) {
		return nil
	}
	pin := str(body, "guardian_pin")
	if pin == "" {
		return fail(http.StatusUnauthorized, "pin_required")
	}
	return d.checkGuardianPIN(r.Context(), pin)
}

func (d *Daemon) checkGuardianPIN(ctx context.Context, pin string) error {
	d.pinMu.Lock()
	defer d.pinMu.Unlock()
	err := d.cfg.Policyd.CheckPIN(ctx, pin)
	if err == nil {
		return nil
	}
	var pe *policyd.Error
	if errors.As(err, &pe) {
		ae := fail(pe.Status, pe.Code)
		ae.extra = map[string]any{}
		if pe.AttemptsLeft != nil {
			ae.extra["attempts_left"] = *pe.AttemptsLeft
		}
		if pe.RetryAfter > 0 {
			ae.extra["retry_after"] = pe.RetryAfter
		}
		return ae
	}
	return fail(http.StatusServiceUnavailable, "policyd_unavailable")
}

func (d *Daemon) stateOK() error {
	if d.stErr != nil {
		return fail(http.StatusServiceUnavailable, "state_error")
	}
	return nil
}

// ---------- reading ----------

// ListBody is GET /v1/profiles.
type ListBody struct {
	Profiles []View      `json:"profiles"`
	Active   *string     `json:"active"`
	Picker   bool        `json:"picker"`
	Turn     *TurnView   `json:"turn"`
	NextTurn *TurnView   `json:"next_turn"`
	Notice   *Notice     `json:"notice"`
	Device   *DeviceView `json:"device"`
	Avatars  []string    `json:"avatars"`
	Desktop  bool        `json:"desktop"` // the image has the desktop session
	Error    *string     `json:"error,omitempty"`
}

// TurnView is a rota slot.
type TurnView struct {
	Profile string    `json:"profile"`
	Start   time.Time `json:"start,omitzero"`
	End     time.Time `json:"end,omitzero"`
}

// DeviceView is what the picker needs from policyd.
type DeviceView struct {
	Onboarded     bool    `json:"onboarded"`
	Linked        bool    `json:"linked"`
	NowAllowed    bool    `json:"now_allowed"`
	BlockedReason *string `json:"blocked_reason"`
	Language      string  `json:"language"`
	ExamMode      bool    `json:"exam_mode"`
}

func (d *Daemon) apiList(r *http.Request, _ map[string]json.RawMessage) (int, any, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	return http.StatusOK, d.listLocked(), nil
}

func (d *Daemon) listLocked() ListBody {
	now := d.now()
	out := ListBody{Profiles: []View{}, Picker: d.picker, Avatars: store.Avatars, Desktop: d.cfg.System.HasDesktop()}
	if d.stErr != nil {
		out.Error = ptr("state_error")
		return out
	}
	for i := range d.st.Profiles {
		out.Profiles = append(out.Profiles, d.viewLocked(&d.st.Profiles[i], now))
	}
	if d.active != "" {
		out.Active = ptr(d.active)
	}
	if p, end, ok := d.turnLocked(now); ok {
		out.Turn = &TurnView{Profile: p, End: end}
	}
	if p, start, ok := d.nextTurnLocked(now); ok {
		out.NextTurn = &TurnView{Profile: p, Start: start}
	}
	if d.notice != nil && now.Sub(d.notice.At) < 3*time.Minute {
		out.Notice = d.notice
	}
	if d.dev != nil {
		out.Device = &DeviceView{Onboarded: d.dev.Onboarded, Linked: d.dev.Linked, NowAllowed: d.dev.NowAllowed,
			BlockedReason: d.dev.BlockedReason, Language: d.dev.Language, ExamMode: d.dev.Policy.ExamMode}
	}
	return out
}

func (d *Daemon) apiActive(r *http.Request, _ map[string]json.RawMessage) (int, any, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	body := map[string]any{"profile": nil, "picker": d.picker, "effective_policy": nil}
	if p := d.st.Find(d.active); p != nil && d.stErr == nil {
		body["profile"] = d.viewLocked(p, d.now())
		body["user"] = p.User
		body["effective_policy"] = d.effectivePolicyLocked(p)
	}
	return http.StatusOK, body, nil
}

// effectivePolicyLocked is the device policy with the profile's rules in
// place: what khoj-policyd should enforce while this profile is active
// (docs/contracts.md).
func (d *Daemon) effectivePolicyLocked(p *store.Profile) map[string]any {
	m := map[string]any{}
	if d.dev != nil && len(d.dev.Policy.Raw) > 0 {
		json.Unmarshal(d.dev.Policy.Raw, &m)
	}
	delete(m, "profiles")
	delete(m, "rota")
	r := d.rulesLocked(p)
	m["run_hours"] = r.runHours
	if r.runHours == nil {
		m["run_hours"] = []sched.Range{}
	}
	m["daily_limit_minutes"] = r.limit
	m["allowed_apps"] = r.apps
	if p.Kind == store.KindParent {
		m["blocked_sites"] = []string{}
		m["allowed_sites_only"] = false
		m["exam_mode"] = false
		m["safe_search"] = true
		m["family_filter"] = true
	}
	return m
}

func (d *Daemon) apiAppAllowed(r *http.Request, _ map[string]json.RawMessage) (int, any, error) {
	app := r.URL.Query().Get("app")
	if app == "" || len(app) > 128 {
		return 0, nil, fail(http.StatusBadRequest, "bad_request")
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	body := map[string]any{"app": app, "allowed": true, "reason": nil, "profile": nil}
	p := d.st.Find(d.active)
	if p == nil || d.stErr != nil {
		if d.picker && app != "khoj-browser" {
			body["allowed"], body["reason"] = false, "picker"
		}
		return http.StatusOK, body, nil
	}
	body["profile"] = p.ID
	v := d.viewLocked(p, d.now())
	switch {
	case !slices.Contains(v.AllowedApps, app):
		body["allowed"], body["reason"] = false, "not_listed"
	case d.dev != nil && d.dev.Policy.ExamMode && app == "khoj-tutor" && p.Kind == store.KindStudent:
		body["allowed"], body["reason"] = false, "exam_mode"
	case !v.NowAllowed:
		body["allowed"], body["reason"] = false, "time_over"
	}
	return http.StatusOK, body, nil
}

func (d *Daemon) apiUsage(r *http.Request, _ map[string]json.RawMessage) (int, any, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if err := d.stateOK(); err != nil {
		return 0, nil, err
	}
	since := r.URL.Query().Get("since")
	if since == "" {
		since = sched.DateKey(d.now().AddDate(0, 0, -30))
	}
	if _, err := time.Parse("2006-01-02", since); err != nil {
		return 0, nil, fail(http.StatusBadRequest, "bad_request")
	}
	type day struct {
		Date    string `json:"date"`
		Minutes int    `json:"minutes"`
	}
	type prof struct {
		ID     string `json:"id"`
		Name   string `json:"name"`
		Kind   string `json:"kind"`
		Avatar string `json:"avatar"`
		Days   []day  `json:"days"`
	}
	out := []prof{}
	for _, p := range d.st.Profiles {
		pr := prof{ID: p.ID, Name: p.Name, Kind: p.Kind, Avatar: p.Avatar, Days: []day{}}
		for date, sec := range d.st.Usage[p.ID] {
			if date >= since {
				pr.Days = append(pr.Days, day{date, min(int(sec/60), 1440)})
			}
		}
		slices.SortFunc(pr.Days, func(a, b day) int { return strings.Compare(a.Date, b.Date) })
		out = append(out, pr)
	}
	return http.StatusOK, map[string]any{"schema": 1, "profiles": out}, nil
}

// ---------- sessions ----------

func (d *Daemon) apiStart(r *http.Request, body map[string]json.RawMessage) (int, any, error) {
	id := str(body, "profile")
	pin := str(body, "pin")
	d.mu.Lock()
	if err := d.stateOK(); err != nil {
		d.mu.Unlock()
		return 0, nil, err
	}
	p := d.st.Find(id)
	if p == nil {
		d.mu.Unlock()
		return 0, nil, fail(http.StatusNotFound, "not_found")
	}
	kind, hash := p.Kind, p.PinHash
	if f := d.st.Fails[id]; f.Wait(d.now()) > 0 {
		ra := int(f.Wait(d.now()).Seconds()) + 1
		d.mu.Unlock()
		return 0, nil, &apiError{status: http.StatusTooManyRequests, code: "rate_limited", extra: map[string]any{"retry_after": ra}}
	}
	d.mu.Unlock()

	// PIN: a profile's own PIN; parent profiles also open with the guardian PIN.
	if !isAdmin(r) {
		ownOK := hash != "" && pin != "" && kidpin.Verify(pin, hash)
		switch {
		case ownOK:
		case kind == store.KindParent:
			if pin == "" {
				return 0, nil, fail(http.StatusUnauthorized, "pin_required")
			}
			if err := d.checkGuardianPIN(r.Context(), pin); err != nil {
				return 0, nil, err
			}
		case hash != "":
			if pin == "" {
				return 0, nil, fail(http.StatusUnauthorized, "pin_required")
			}
			d.mu.Lock()
			f := d.st.Fails[id]
			left := f.Fail(d.now())
			d.st.Fails[id] = f
			d.dirty = true
			d.saveLocked(true)
			d.mu.Unlock()
			if left == 0 {
				return 0, nil, &apiError{status: http.StatusTooManyRequests, code: "rate_limited",
					extra: map[string]any{"retry_after": int(f.Wait(d.now()).Seconds()) + 1}}
			}
			return 0, nil, &apiError{status: http.StatusForbidden, code: "pin_wrong", extra: map[string]any{"attempts_left": left}}
		}
	}

	d.mu.Lock()
	defer d.mu.Unlock()
	p = d.st.Find(id)
	if p == nil {
		return 0, nil, fail(http.StatusNotFound, "not_found")
	}
	if _, ok := d.st.Fails[id]; ok {
		delete(d.st.Fails, id)
		d.dirty = true
	}
	v := d.viewLocked(p, d.now())
	if !v.NowAllowed {
		return 0, nil, &apiError{status: http.StatusForbidden, code: "not_allowed", extra: map[string]any{"reason": *v.BlockedReason}}
	}
	if _, err := d.cfg.System.CreateUser(r.Context(), p.User); err != nil {
		d.cfg.Log.Error("could not create the profile's user", "user", p.User, "err", err)
		return 0, nil, fail(http.StatusInternalServerError, "user_failed")
	}
	d.applyRulesLocked(r.Context())
	if d.active != "" && d.active != id {
		d.notice = &Notice{Profile: d.active, Reason: "switched", At: d.now()}
	}
	d.active = id
	d.picker = true
	d.lastTick = d.now()
	d.dirty = true
	d.saveLocked(true)
	s := d.sessionFor(p)
	d.writeActiveLocked()
	d.later(func(ctx context.Context) {
		if err := d.cfg.System.SetSession(ctx, s, true); err != nil {
			d.cfg.Log.Error("could not start the session", "err", err)
		}
	})
	d.cfg.Log.Info("session started", "profile", p.ID)
	return http.StatusAccepted, map[string]any{"active": d.viewLocked(p, d.now())}, nil
}

// later runs fn after the switch delay, so the answer reaches the page
// before the kiosk restarts.
func (d *Daemon) later(fn func(context.Context)) {
	go func() {
		time.Sleep(d.cfg.SwitchDelay)
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		defer cancel()
		fn(ctx)
	}()
}

func (d *Daemon) apiEnd(r *http.Request, body map[string]json.RawMessage) (int, any, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.active != "" {
		d.notice = &Notice{Profile: d.active, Reason: "switched", At: d.now()}
		d.cfg.Log.Info("session ended", "profile", d.active)
	}
	d.active = ""
	d.picker = true
	d.dirty = true
	d.saveLocked(true)
	if d.stErr == nil {
		d.seedLocked()
	}
	d.writeActiveLocked()
	ps := d.pickerSession()
	d.later(func(ctx context.Context) {
		if err := d.cfg.System.SetSession(ctx, ps, true); err != nil {
			d.cfg.Log.Error("could not return to the picker", "err", err)
		}
	})
	return http.StatusAccepted, map[string]any{"active": nil}, nil
}

// ---------- guardian: profiles ----------

func (d *Daemon) apiGuardianCheck(r *http.Request, body map[string]json.RawMessage) (int, any, error) {
	if err := d.guardian(r, body); err != nil {
		return 0, nil, err
	}
	return http.StatusNoContent, nil, nil
}

// input is a profile as written to the API. Fields left out are not changed.
type input struct {
	ID       string
	Name     *string
	Kind     *string
	Avatar   *string
	PIN      *string // "" clears
	Session  *string // "" is automatic
	limitSet bool
	limit    *int // nil: as the device policy; 0: no limit
	runSet   bool
	runHours *[]sched.Range
	appsSet  bool
	apps     *[]string
}

var appRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,127}$`)

func badProfile(field, reason string) error {
	return &apiError{status: http.StatusBadRequest, code: "bad_profile", extra: map[string]any{"field": field, "reason": reason}}
}

func validName(s string) bool {
	if !utf8.ValidString(s) {
		return false
	}
	n := utf8.RuneCountInString(s)
	if n < 1 || n > store.MaxNameRunes {
		return false
	}
	for _, c := range s {
		if unicode.IsControl(c) || c == '<' || c == '>' {
			return false
		}
	}
	return true
}

func parseInput(m map[string]json.RawMessage, create bool) (input, error) {
	var in input
	isNull := func(raw json.RawMessage) bool { return strings.TrimSpace(string(raw)) == "null" }
	if raw, ok := m["id"]; ok && !isNull(raw) {
		if json.Unmarshal(raw, &in.ID) != nil || !store.ValidID(in.ID) {
			return in, badProfile("id", "invalid")
		}
	}
	strField := func(k string, dst **string) error {
		raw, ok := m[k]
		if !ok || isNull(raw) {
			return nil
		}
		var s string
		if json.Unmarshal(raw, &s) != nil {
			return badProfile(k, "invalid")
		}
		*dst = &s
		return nil
	}
	for k, dst := range map[string]**string{"name": &in.Name, "kind": &in.Kind, "avatar": &in.Avatar, "pin": &in.PIN, "session": &in.Session} {
		if err := strField(k, dst); err != nil {
			return in, err
		}
	}
	if in.Name != nil {
		s := strings.TrimSpace(*in.Name)
		in.Name = &s
		if !validName(s) {
			return in, badProfile("name", "invalid")
		}
	} else if create {
		return in, badProfile("name", "required")
	}
	if in.Kind != nil && *in.Kind != store.KindStudent && *in.Kind != store.KindParent {
		return in, badProfile("kind", "invalid")
	}
	if in.Avatar != nil && !slices.Contains(store.Avatars, *in.Avatar) {
		return in, badProfile("avatar", "invalid")
	}
	if in.Session != nil && *in.Session != "" && *in.Session != store.SessionDesktop && *in.Session != store.SessionKiosk {
		return in, badProfile("session", "invalid")
	}
	if in.PIN != nil && *in.PIN != "" && !kidpin.Valid(*in.PIN) {
		return in, badProfile("pin", "four_digits")
	}
	if raw, ok := m["daily_limit_minutes"]; ok {
		in.limitSet = true
		if !isNull(raw) {
			var n int
			if json.Unmarshal(raw, &n) != nil || n < 0 || n > 1440 {
				return in, badProfile("daily_limit_minutes", "range")
			}
			in.limit = &n
		}
	}
	if raw, ok := m["run_hours"]; ok {
		in.runSet = true
		if !isNull(raw) {
			var rs []sched.Range
			if json.Unmarshal(raw, &rs) != nil || len(rs) > store.MaxRanges {
				return in, badProfile("run_hours", "invalid")
			}
			for _, r := range rs {
				if err := r.Validate(); err != nil {
					return in, badProfile("run_hours", err.Error())
				}
			}
			in.runHours = &rs
		}
	}
	if raw, ok := m["allowed_apps"]; ok {
		in.appsSet = true
		if !isNull(raw) {
			var as []string
			if json.Unmarshal(raw, &as) != nil || len(as) > store.MaxApps {
				return in, badProfile("allowed_apps", "invalid")
			}
			seen := map[string]bool{}
			var clean []string
			for _, a := range as {
				if !appRe.MatchString(a) {
					return in, badProfile("allowed_apps", "invalid")
				}
				if !seen[a] {
					seen[a] = true
					clean = append(clean, a)
				}
			}
			if !seen["khoj-browser"] {
				clean = append([]string{"khoj-browser"}, clean...) // the session itself
			}
			in.apps = &clean
		}
	}
	return in, nil
}

// applyTo writes the input into p. remote skips the PIN (a dashboard never
// sets PINs).
func (in input) applyTo(p *store.Profile, remote bool) error {
	if in.Name != nil {
		p.Name = *in.Name
	}
	if in.Kind != nil {
		p.Kind = *in.Kind
	}
	if in.Avatar != nil {
		p.Avatar = *in.Avatar
	}
	if in.Session != nil {
		p.Session = *in.Session
	}
	if in.PIN != nil && !remote {
		if *in.PIN == "" {
			p.PinHash = ""
		} else {
			h, err := kidpin.Hash(*in.PIN)
			if err != nil {
				return err
			}
			p.PinHash = h
		}
	}
	if in.limitSet {
		p.NoLimit = in.limit != nil && *in.limit == 0
		p.DailyLimitMinutes = in.limit
		if p.NoLimit {
			p.DailyLimitMinutes = nil
		}
	}
	if in.runSet {
		p.RunHours = in.runHours
	}
	if in.appsSet {
		p.AllowedApps = in.apps
	}
	if p.Kind == store.KindParent {
		p.DailyLimitMinutes, p.RunHours, p.AllowedApps, p.NoLimit = nil, nil, nil, false
	}
	return nil
}

func profileBody(body map[string]json.RawMessage) (map[string]json.RawMessage, error) {
	m := map[string]json.RawMessage{}
	if raw, ok := body["profile"]; !ok || json.Unmarshal(raw, &m) != nil {
		return nil, fail(http.StatusBadRequest, "bad_request")
	}
	return m, nil
}

func newID(taken func(string) bool) string {
	const alphabet = "abcdefghijkmnpqrstuvwxyz23456789"
	for {
		b := make([]byte, 7)
		rand.Read(b)
		id := []byte{'p'}
		for _, c := range b {
			id = append(id, alphabet[int(c)%len(alphabet)])
		}
		if !taken(string(id)) {
			return string(id)
		}
	}
}

func (d *Daemon) apiCreate(r *http.Request, body map[string]json.RawMessage) (int, any, error) {
	m, err := profileBody(body)
	if err != nil {
		return 0, nil, err
	}
	in, err := parseInput(m, true)
	if err != nil {
		return 0, nil, err
	}
	if err := d.guardian(r, body); err != nil {
		return 0, nil, err
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if err := d.stateOK(); err != nil {
		return 0, nil, err
	}
	if len(d.st.Profiles) >= store.MaxProfiles {
		return 0, nil, fail(http.StatusConflict, "too_many_profiles")
	}
	if in.ID == "" {
		in.ID = newID(func(s string) bool { return d.st.Find(s) != nil })
	} else if d.st.Find(in.ID) != nil {
		return 0, nil, fail(http.StatusConflict, "exists")
	}
	p := store.Profile{ID: in.ID, Kind: store.KindStudent, Avatar: store.Avatars[len(d.st.Profiles)%len(store.Avatars)],
		User: store.UserFor(in.ID), Source: store.SourceLocal, Created: d.now()}
	if err := in.applyTo(&p, false); err != nil {
		return 0, nil, err
	}
	if _, err := d.cfg.System.CreateUser(r.Context(), p.User); err != nil {
		d.cfg.Log.Error("useradd failed", "user", p.User, "err", err)
		return 0, nil, fail(http.StatusInternalServerError, "user_failed")
	}
	d.st.Profiles = append(d.st.Profiles, p)
	d.dirty = true
	d.saveLocked(true)
	d.applyRulesLocked(r.Context())
	d.cfg.Log.Info("profile added", "profile", p.ID, "kind", p.Kind)
	return http.StatusCreated, d.viewLocked(d.st.Find(p.ID), d.now()), nil
}

func (d *Daemon) apiUpdate(r *http.Request, body map[string]json.RawMessage) (int, any, error) {
	m, err := profileBody(body)
	if err != nil {
		return 0, nil, err
	}
	delete(m, "id")
	in, err := parseInput(m, false)
	if err != nil {
		return 0, nil, err
	}
	if err := d.guardian(r, body); err != nil {
		return 0, nil, err
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if err := d.stateOK(); err != nil {
		return 0, nil, err
	}
	p := d.st.Find(r.PathValue("id"))
	if p == nil {
		return 0, nil, fail(http.StatusNotFound, "not_found")
	}
	if p.Source == store.SourceDashboard && (in.limitSet || in.runSet || in.appsSet || in.Kind != nil) {
		return 0, nil, fail(http.StatusConflict, "linked")
	}
	if err := in.applyTo(p, false); err != nil {
		return 0, nil, err
	}
	d.dirty = true
	d.saveLocked(true)
	d.applyRulesLocked(r.Context())
	return http.StatusOK, d.viewLocked(p, d.now()), nil
}

func (d *Daemon) apiDelete(r *http.Request, body map[string]json.RawMessage) (int, any, error) {
	if err := d.guardian(r, body); err != nil {
		return 0, nil, err
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if err := d.stateOK(); err != nil {
		return 0, nil, err
	}
	p := d.st.Find(r.PathValue("id"))
	if p == nil {
		return 0, nil, fail(http.StatusNotFound, "not_found")
	}
	if p.Source == store.SourceDashboard {
		return 0, nil, fail(http.StatusConflict, "linked")
	}
	id, user := p.ID, p.User
	if d.active == id {
		d.endLocked(r.Context(), "removed")
	}
	d.st.Remove(id)
	d.dirty = true
	d.saveLocked(true)
	// The image's own student user stays (sysusers.d makes it again anyway).
	if id != store.LegacyID {
		if err := d.cfg.System.RemoveUser(r.Context(), user); err != nil {
			d.cfg.Log.Error("userdel failed", "user", user, "err", err)
		}
	}
	d.applyRulesLocked(r.Context())
	return http.StatusNoContent, nil, nil
}

// MaxExtraMinutes is the most extra time a profile can get in a day.
const MaxExtraMinutes = 240

func (d *Daemon) apiExtend(r *http.Request, body map[string]json.RawMessage) (int, any, error) {
	var minutes int
	if json.Unmarshal(body["minutes"], &minutes) != nil || minutes < 1 || minutes > MaxExtraMinutes {
		return 0, nil, fail(http.StatusBadRequest, "bad_minutes")
	}
	if err := d.guardian(r, body); err != nil {
		return 0, nil, err
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if err := d.stateOK(); err != nil {
		return 0, nil, err
	}
	p := d.st.Find(r.PathValue("id"))
	if p == nil {
		return 0, nil, fail(http.StatusNotFound, "not_found")
	}
	today := sched.DateKey(d.now())
	if d.st.Extra[p.ID] == nil {
		d.st.Extra[p.ID] = map[string]int{}
	}
	if d.st.Extra[p.ID][today]+minutes > MaxExtraMinutes {
		return 0, nil, fail(http.StatusConflict, "extend_limit")
	}
	d.st.Extra[p.ID][today] += minutes
	d.dirty = true
	d.saveLocked(true)
	return http.StatusOK, d.viewLocked(p, d.now()), nil
}

// ---------- guardian: rota ----------

func validRota(st *store.State, r store.Rota) error {
	if len(r.Slots) > store.MaxSlots {
		return badProfile("slots", "too_many")
	}
	for _, s := range r.Slots {
		p := st.Find(s.Profile)
		if p == nil || p.Kind != store.KindStudent {
			return badProfile("slots", "unknown_profile")
		}
		if err := s.Range.Validate(); err != nil {
			return badProfile("slots", err.Error())
		}
	}
	// No two slots may overlap: one child's turn at a time.
	for i, a := range r.Slots {
		for _, b := range r.Slots[i+1:] {
			if overlaps(a.Range, b.Range) {
				return badProfile("slots", "overlap")
			}
		}
	}
	return nil
}

// overlaps checks two ranges minute by minute over one week. Rotas are small
// (at most 56 slots), so this stays cheap.
func overlaps(a, b sched.Range) bool {
	base := time.Date(2026, 1, 4, 0, 0, 0, 0, time.UTC) // a Sunday
	for m := 0; m < 7*24*60; m += 5 {
		t := base.Add(time.Duration(m) * time.Minute)
		if a.In(t) && b.In(t) {
			return true
		}
	}
	return false
}

func (d *Daemon) apiRota(r *http.Request, _ map[string]json.RawMessage) (int, any, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if err := d.stateOK(); err != nil {
		return 0, nil, err
	}
	now := d.now()
	type todaySlot struct {
		Profile string `json:"profile"`
		Start   string `json:"start"`
		End     string `json:"end"`
	}
	today := []todaySlot{}
	day := sched.DayKeys[now.Weekday()]
	for _, s := range d.st.Rota.Slots {
		if slices.Contains(s.Days, day) {
			today = append(today, todaySlot{s.Profile, s.Start, s.End})
		}
	}
	slices.SortFunc(today, func(a, b todaySlot) int { return strings.Compare(a.Start, b.Start) })
	l := d.listLocked()
	return http.StatusOK, map[string]any{"rota": d.st.Rota, "today": today, "turn": l.Turn, "next_turn": l.NextTurn}, nil
}

func (d *Daemon) apiSetRota(r *http.Request, body map[string]json.RawMessage) (int, any, error) {
	var rota store.Rota
	if json.Unmarshal(body["rota"], &rota) != nil {
		return 0, nil, fail(http.StatusBadRequest, "bad_request")
	}
	if rota.Slots == nil {
		rota.Slots = []store.Slot{}
	}
	if err := d.guardian(r, body); err != nil {
		return 0, nil, err
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if err := d.stateOK(); err != nil {
		return 0, nil, err
	}
	if err := validRota(d.st, rota); err != nil {
		return 0, nil, err
	}
	d.st.Rota = rota
	d.dirty = true
	d.saveLocked(true)
	return http.StatusOK, map[string]any{"rota": d.st.Rota}, nil
}

// FairSplit divides the window start-end equally between the profiles, in
// 5-minute steps, on each of the days. The order turns by one each day, so no
// child always gets the first (or the last) turn of the evening.
func FairSplit(profiles []string, days []string, start, end string) ([]store.Slot, error) {
	s, err := sched.ParseHM(start, false)
	if err != nil {
		return nil, err
	}
	e, err := sched.ParseHM(end, true)
	if err != nil {
		return nil, err
	}
	if e <= s {
		return nil, errors.New("the window must end after it starts, on the same day")
	}
	n := len(profiles)
	if n == 0 {
		return nil, errors.New("no profiles")
	}
	each := (e - s) / n / 5 * 5
	if each < 5 {
		return nil, errors.New("window too short")
	}
	var out []store.Slot
	for _, day := range sched.DayKeys {
		if !slices.Contains(days, day) {
			continue
		}
		turn := slices.Index(sched.DayKeys, day)
		for i := 0; i < n; i++ {
			p := profiles[(i+turn)%n]
			from := s + i*each
			out = append(out, store.Slot{Profile: p, Range: sched.Range{Days: []string{day},
				Start: sched.FormatHM(from), End: sched.FormatHM(from + each)}})
		}
	}
	return out, nil
}

func (d *Daemon) apiFair(r *http.Request, body map[string]json.RawMessage) (int, any, error) {
	var req struct {
		Start    string   `json:"start"`
		End      string   `json:"end"`
		Days     []string `json:"days"`
		Profiles []string `json:"profiles"`
		Strict   bool     `json:"strict"`
	}
	b, _ := json.Marshal(body)
	if json.Unmarshal(b, &req) != nil || len(req.Profiles) == 0 || len(req.Profiles) > store.MaxProfiles {
		return 0, nil, fail(http.StatusBadRequest, "bad_request")
	}
	if len(req.Days) == 0 {
		req.Days = sched.DayKeys
	}
	slots, err := FairSplit(req.Profiles, req.Days, req.Start, req.End)
	if err != nil {
		return 0, nil, badProfile("window", err.Error())
	}
	if err := d.guardian(r, body); err != nil {
		return 0, nil, err
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if err := d.stateOK(); err != nil {
		return 0, nil, err
	}
	rota := store.Rota{Strict: req.Strict, Slots: slots}
	if err := validRota(d.st, rota); err != nil {
		return 0, nil, err
	}
	d.st.Rota = rota
	d.dirty = true
	d.saveLocked(true)
	return http.StatusOK, map[string]any{"rota": d.st.Rota, "minutes_each": minutesOf(slots[0])}, nil
}

func minutesOf(s store.Slot) int {
	a, _ := sched.ParseHM(s.Start, false)
	b, _ := sched.ParseHM(s.End, true)
	return b - a
}
