// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package daemon

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/roshanasingh4/khoj-os/policyd/internal/clock"
	"github.com/roshanasingh4/khoj-os/policyd/internal/dashboard"
	"github.com/roshanasingh4/khoj-os/policyd/internal/pin"
	"github.com/roshanasingh4/khoj-os/policyd/internal/policy"
	"github.com/roshanasingh4/khoj-os/policyd/internal/school"
	"github.com/roshanasingh4/khoj-os/policyd/internal/state"
)

// MaxBodyBytes is the largest request body accepted.
const MaxBodyBytes = 64 << 10

// Origins allowed to call the API from a page: khoj-web (which also
// proxies /api/policyd/*) and the API itself.
var allowedOrigins = map[string]bool{
	"http://127.0.0.1:8730": true,
	"http://localhost:8730": true,
	"http://127.0.0.1:8731": true,
	"http://localhost:8731": true,
}

type apiError struct {
	status int
	code   string
	// extra fields for the error body, such as retry_after.
	extra map[string]any
}

func (e *apiError) Error() string { return e.code }

func fail(status int, code string) *apiError { return &apiError{status: status, code: code} }

// noContent is returned by handlers that answer 204.
type noContent struct{}

// accepted is returned by handlers that answer 202 with body.
type accepted struct{ body any }

// Handler serves the v1 API on the loopback TCP address. Writes need the
// guardian PIN.
func (d *Daemon) Handler() http.Handler { return d.guard(d.routes(false)) }

// AdminHandler serves the same API on the admin socket, where the PIN is
// not needed (the socket is root-only).
func (d *Daemon) AdminHandler() http.Handler { return d.routes(true) }

type handler func(w http.ResponseWriter, r *http.Request, admin bool) (any, error)

func (d *Daemon) routes(admin bool) http.Handler {
	mux := http.NewServeMux()
	route := func(path, method string, h handler) {
		mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Cache-Control", "no-store")
			w.Header().Set("X-Content-Type-Options", "nosniff")
			if !allowsMethod(method, r.Method) {
				w.Header().Set("Allow", strings.ReplaceAll(method, " ", ", "))
				writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method_not_allowed"})
				return
			}
			if r.Method != http.MethodGet && r.Method != http.MethodHead {
				ct, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
				if ct != "application/json" {
					writeJSON(w, http.StatusUnsupportedMediaType, map[string]string{"error": "unsupported_media_type"})
					return
				}
				r.Body = http.MaxBytesReader(w, r.Body, MaxBodyBytes)
			}
			out, err := h(w, r, admin)
			if err != nil {
				var ae *apiError
				if !errors.As(err, &ae) {
					d.cfg.Log.Error("api", "path", path, "err", err)
					ae = fail(http.StatusInternalServerError, "internal_error")
				}
				body := map[string]any{"error": ae.code}
				for k, v := range ae.extra {
					body[k] = v
				}
				if ra, ok := ae.extra["retry_after"].(int); ok {
					w.Header().Set("Retry-After", strconv.Itoa(ra))
				}
				writeJSON(w, ae.status, body)
				return
			}
			out = redactState(out, admin)
			if _, ok := out.(written); ok {
				return
			}
			if _, ok := out.(noContent); ok {
				w.WriteHeader(http.StatusNoContent)
				return
			}
			if a, ok := out.(accepted); ok {
				writeJSON(w, http.StatusAccepted, a.body)
				return
			}
			writeJSON(w, http.StatusOK, out)
		})
	}
	route("/v1/state", http.MethodGet, d.getState)
	route("/v1/onboarding", http.MethodPost, d.postOnboarding)
	route("/v1/link/start", http.MethodPost, d.postLinkStart)
	route("/v1/link/status", http.MethodGet, d.getLinkStatus)
	route("/v1/link/code", http.MethodPost, d.postLinkCode)
	route("/v1/unlink", http.MethodPost, d.postUnlink)
	route("/v1/erase", http.MethodPost, d.postErase)
	route("/v1/policy", http.MethodPut, d.putPolicy)
	route("/v1/extend", http.MethodPost, d.postExtend)
	route("/v1/pin", http.MethodPost, d.postPIN)
	route("/v1/pin/check", http.MethodPost, d.postPINCheck)
	route("/v1/apps/allowed", http.MethodGet, d.getAppAllowed)
	route("/v1/unlock", http.MethodPost, d.postUnlock)
	route("/v1/focus", http.MethodPost, d.postFocus)
	d.safetyRoutes(route)
	d.practiceRoutes(route)
	d.updateRoutes(route)
	d.usageRoutes(route)
	d.pinResetRoutes(route)
	route("/v1/exam", http.MethodPost, d.postExam)
	if d.cfg.Mixer != nil {
		route("/v1/volume", "GET POST", d.handleVolume)
	}
	route("/v1/clock", http.MethodPost, d.postClock)
	route("/v1/events/clear", http.MethodPost, d.postEventsClear)
	d.modeRoutes(route, admin)
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "not_found"})
	})
	return mux
}

// guard refuses requests that did not come from a local page: the Host must
// be a loopback name (against DNS rebinding) and a browser Origin, if sent,
// must be khoj-web's.
func (d *Daemon) guard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host := r.Host
		if h, _, err := net.SplitHostPort(host); err == nil {
			host = h
		}
		host = strings.Trim(host, "[]")
		if !dashboard.IsLoopback(host) {
			writeJSON(w, http.StatusForbidden, map[string]string{"error": "forbidden_host"})
			return
		}
		if o := r.Header.Get("Origin"); o != "" && !allowedOrigins[o] {
			writeJSON(w, http.StatusForbidden, map[string]string{"error": "forbidden_origin"})
			return
		}
		next.ServeHTTP(w, r)
	})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func decode(r *http.Request, v any) error {
	dec := json.NewDecoder(r.Body)
	if err := dec.Decode(v); err != nil {
		var mbe *http.MaxBytesError
		if errors.As(err, &mbe) {
			return fail(http.StatusRequestEntityTooLarge, "too_large")
		}
		return fail(http.StatusBadRequest, "bad_request")
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return fail(http.StatusBadRequest, "bad_request")
	}
	return nil
}

// StateResponse is GET /v1/state.
type StateResponse struct {
	Onboarded        bool            `json:"onboarded"`
	Mode             string          `json:"mode"`
	Language         string          `json:"language"`
	Linked           bool            `json:"linked"`
	DashboardURL     *string         `json:"dashboard_url"`
	ServerName       *string         `json:"server_name"`
	DeviceID         string          `json:"device_id,omitempty"`
	DeviceName       string          `json:"device_name"`
	Policy           policy.Policy   `json:"policy"`
	NowAllowed       bool            `json:"now_allowed"`
	NextChange       *string         `json:"next_change"`
	BlockedReason    *string         `json:"blocked_reason"`
	UsedMinutesToday int             `json:"used_minutes_today"`
	TimeLeftMinutes  *int            `json:"time_left_minutes"`
	ShutdownAt       *string         `json:"shutdown_at"`
	Clock            ClockResponse   `json:"clock"`
	Events           []EventResponse `json:"events"`
	// PINReset is the forgotten-PIN request to the dashboard, if any.
	PINReset *PINResetResponse `json:"pin_reset"`
	// Student is the person using this computer (student.go).
	Student *StudentResponse `json:"student"`
	Consent *ConsentState    `json:"consent"`
	// Dashboard commands and per-app rules (commands.go, apps.go).
	Locked         bool `json:"locked"`
	InternetPaused bool `json:"internet_paused"`
	// LockAt is when a lock sent with a warning takes effect, null if
	// none is waiting; LockInSeconds counts down to it, so the child's
	// screen can show "save your work" without trusting its own clock.
	LockAt        *string                     `json:"lock_at"`
	LockInSeconds *int                        `json:"lock_in_seconds"`
	Focus         *FocusResponse              `json:"focus"`
	Apps          map[string]AppStateResponse `json:"apps"`

	// Device ownership modes (docs/contracts.md).
	Ownership     string       `json:"ownership"`
	PolicyContext string       `json:"policy_context"`
	School        *SchoolState `json:"school"`
	Lab           *LabState    `json:"lab"`
	ParentPINSet  bool         `json:"parent_set"`
	LinkReminder  bool         `json:"link_reminder"`
	// LabMode is lab/'s lab mode as khoj-policyd sets it in lab.conf; nil
	// when it leaves lab.conf alone.
	LabMode *bool `json:"lab_mode"`
}

// ConsentState is the guardian's consent in GET /v1/state.
type ConsentState struct {
	Notice   string `json:"notice"`
	Language string `json:"language"`
	At       string `json:"at"`
}

// SchoolState is /v1/state's "school".
type SchoolState struct {
	Name          *string `json:"name"`
	Host          string  `json:"host"`
	Enrolled      bool    `json:"enrolled"`
	Fingerprint   string  `json:"fingerprint"`
	Exam          bool    `json:"exam"`
	InSchoolHours bool    `json:"in_school_hours"`
	AdminPINSet   bool    `json:"admin_set"`
	ConfigAt      *string `json:"config_at"`
}

// LabState is /v1/state's "lab".
type LabState struct {
	Session         *LabSessionState `json:"session"`
	GuestAllowed    bool             `json:"guest_allowed"`
	RestoreOnReboot bool             `json:"restore_on_reboot"`
}

// LabSessionState is the student signed in.
type LabSessionState struct {
	StudentID string  `json:"student_id"`
	Name      *string `json:"name"`
	Guest     bool    `json:"guest"`
	StartedAt string  `json:"started_at"`
}

// LinkReminderDays is how long an unlinked family computer shows the
// gentle "Link to a parent's phone" reminder.
const LinkReminderDays = 7

func strPtr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func timePtr(t time.Time, loc *time.Location) *string {
	if t.IsZero() {
		return nil
	}
	s := t.In(loc).Format(time.RFC3339)
	return &s
}

func (d *Daemon) stateLocked() StateResponse {
	now := d.nowLocked()
	loc := d.loc.Load()
	eff := d.effectiveLocked(now)
	s := eff.Status
	resp := StateResponse{
		PINReset:         d.pinResetLocked(now),
		Student:          d.studentLocked(),
		Onboarded:        d.st.Onboarded,
		Mode:             d.st.Mode,
		Language:         d.st.Language,
		Linked:           d.st.Linked,
		DeviceID:         d.deviceID,
		DeviceName:       d.st.DeviceName,
		Policy:           eff.Shown,
		Ownership:        d.ownershipLocked(),
		PolicyContext:    eff.Context,
		NowAllowed:       s.Allowed,
		NextChange:       timePtr(s.NextChange, loc),
		BlockedReason:    strPtr(s.Reason),
		UsedMinutesToday: int(d.usedSecondsLocked(now) / 60),
		Clock: ClockResponse{
			Now:     now.In(loc).Format(time.RFC3339),
			Trusted: d.st.Clock.Trusted(),
			Source:  d.st.Clock.Source,
		},
		Events: d.eventsLocked(),
	}
	if !d.st.LockAt.IsZero() && !d.st.Locked {
		resp.LockAt = timePtr(d.st.LockAt, loc)
		in := max(0, int((d.st.LockAt.Sub(now)+time.Second-1)/time.Second))
		resp.LockInSeconds = &in
	}
	if c := d.st.Consent; c != nil {
		resp.Consent = &ConsentState{Notice: c.Notice, Language: c.Language, At: c.At.In(loc).Format(time.RFC3339)}
	}
	if d.st.Linked {
		resp.DashboardURL = strPtr(d.st.DashboardURL)
		resp.ServerName = strPtr(d.st.ServerName)
	}
	if d.st.Onboarded && s.MinutesLeft >= 0 {
		m := s.MinutesLeft
		resp.TimeLeftMinutes = &m
	}
	if !s.Allowed && !d.blockedSince.IsZero() {
		resp.ShutdownAt = timePtr(d.blockedSince.Add(d.cfg.Grace), loc)
	}
	d.appStateLocked(&resp, now)
	d.modeStateLocked(&resp, eff, now)
	return resp
}

func (d *Daemon) modeStateLocked(resp *StateResponse, eff effective, now time.Time) {
	own := resp.Ownership
	if c := d.labConfLocked(eff.Policy); c != nil {
		resp.LabMode = &c.Mode
	}
	if own == school.Family {
		resp.LinkReminder = d.st.Onboarded && !d.st.Linked && !d.st.OnboardedAt.IsZero() &&
			now.Before(d.st.OnboardedAt.AddDate(0, 0, LinkReminderDays))
		return
	}
	resp.ParentPINSet = own == school.Issued && d.st.PINHash != ""
	if sc := d.st.School; sc != nil {
		host := sc.URL
		if u, err := url.Parse(sc.URL); err == nil {
			host = u.Host
		}
		key := ""
		if d.enrolment != nil {
			key = d.enrolment.SchoolKey
		}
		resp.School = &SchoolState{Name: strPtr(sc.Name), Host: host, Enrolled: !sc.Pending,
			Fingerprint: school.Fingerprint(key), Exam: eff.Exam, InSchoolHours: eff.SchoolHours,
			AdminPINSet: sc.AdminPINHash != "", ConfigAt: timePtr(sc.FetchedAt, d.loc.Load())}
	}
	if own == school.Lab {
		c := d.schoolConfigLocked()
		resp.Lab = &LabState{GuestAllowed: c.Lab.Guest, RestoreOnReboot: c.Lab.RestoreOnReboot}
		if l := d.lab; l != nil {
			resp.Lab.Session = &LabSessionState{StudentID: l.StudentID, Name: strPtr(l.Name), Guest: l.Guest,
				StartedAt: l.Started.In(d.loc.Load()).Format(time.RFC3339)}
		}
	}
}

func (d *Daemon) getState(_ http.ResponseWriter, _ *http.Request, _ bool) (any, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.stateLocked(), nil
}

// checkPIN verifies the PIN for a write: the guardian PIN on a family
// computer, the school admin PIN on a lab computer, either on a
// school-issued one. On the admin socket no PIN is needed. Wrong PINs are
// rate limited, and checks run one at a time so parallel guesses cannot get
// around the limit.
func (d *Daemon) checkPIN(admin bool, p string) error {
	_, err := d.authRole(admin, p)
	return err
}

// lockedError is the answer while wrong PINs make the next try wait.
func lockedError(wait time.Duration) error {
	e := fail(http.StatusTooManyRequests, "rate_limited")
	e.extra = map[string]any{"retry_after": int((wait + time.Second - 1) / time.Second)}
	return e
}

func validName(s string) bool {
	n := utf8.RuneCountInString(s)
	if !utf8.ValidString(s) || n < 1 || n > 64 {
		return false
	}
	// Printable characters only, as the dashboard requires
	// (claim/start), so a name the device takes never fails there.
	for _, r := range s {
		if !unicode.IsPrint(r) {
			return false
		}
	}
	return true
}

// languages are the eight Khoj UI languages (docs/i18n.md), as catalog codes.
var languages = map[string]bool{"en": true, "hi": true, "mr": true, "bn": true, "ta": true, "te": true, "gu": true, "kn": true}

func validLanguage(l string) bool { return languages[l] }

// consentRequest is the guardian's consent sent with onboarding.
type consentRequest struct {
	Notice   string `json:"notice"`
	Language string `json:"language"`
}

func (d *Daemon) postOnboarding(_ http.ResponseWriter, r *http.Request, _ bool) (any, error) {
	var req struct {
		Mode        string          `json:"mode"`
		Ownership   string          `json:"ownership"`
		Language    string          `json:"language"`
		DeviceName  string          `json:"device_name"`
		GuardianPIN string          `json:"guardian_pin"`
		Consent     *consentRequest `json:"consent"`
	}
	// guardian_phone, sent by older setups, is ignored and not kept: nothing
	// used it (compliance/DATA-MAP.md C17).
	if err := decode(r, &req); err != nil {
		return nil, err
	}
	if c := req.Consent; c != nil && (!validNotice(c.Notice) || !validLanguage(c.Language)) {
		return nil, fail(http.StatusBadRequest, "bad_consent")
	}
	req.DeviceName = strings.TrimSpace(req.DeviceName)
	if req.Ownership != "" && req.Ownership != school.Family {
		// School computers are set up by enrolling (POST /v1/school/enrol).
		return nil, fail(http.StatusBadRequest, "bad_ownership")
	}
	// A computer with a school enrolment marker (an enrolment, a lab
	// imaging file or a signed school file on a USB stick) can never be set
	// up as a family computer.
	if d.schoolMarked() {
		return nil, schoolManaged()
	}
	if req.Mode != "home" && req.Mode != "school" {
		return nil, fail(http.StatusBadRequest, "bad_mode")
	}
	if !validLanguage(req.Language) {
		return nil, fail(http.StatusBadRequest, "bad_language")
	}
	if !validName(req.DeviceName) {
		return nil, fail(http.StatusBadRequest, "bad_device_name")
	}
	if err := pinError(req.GuardianPIN); err != nil {
		return nil, err
	}
	d.mu.Lock()
	done := d.st.Onboarded
	d.mu.Unlock()
	if done {
		return nil, fail(http.StatusConflict, "already_onboarded")
	}
	hash, err := pin.Hash(req.GuardianPIN)
	if err != nil {
		return nil, err
	}
	recovery, recoveryHash, err := newRecoveryCode()
	if err != nil {
		return nil, err
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.st.Onboarded {
		return nil, fail(http.StatusConflict, "already_onboarded")
	}
	if d.enrolment != nil || school.IsSchool(d.st.Ownership) {
		return nil, schoolManaged()
	}
	d.st.RecoveryHash = recoveryHash
	d.st.Onboarded = true
	d.st.OnboardedAt = d.nowLocked()
	d.st.Ownership = school.Family
	d.st.Mode = req.Mode
	d.st.Language = req.Language
	d.st.DeviceName = req.DeviceName
	d.st.PINHash = hash
	if c := req.Consent; c != nil {
		d.st.Consent = &state.Consent{Notice: c.Notice, Language: c.Language, At: d.nowLocked()}
	}
	d.st.PINLockout.Succeed()
	if err := d.saveLocked(); err != nil {
		return nil, err
	}
	signal(d.kick)
	// The recovery code is shown once, here; only its hash is kept.
	return OnboardingResponse{StateResponse: d.stateLocked(), RecoveryCode: recovery}, nil
}

// OnboardingResponse is POST /v1/onboarding: the state and the recovery
// code for a forgotten PIN, shown once.
type OnboardingResponse struct {
	StateResponse
	RecoveryCode string `json:"recovery_code"`
}

// pinError checks a new PIN: 400 bad_pin, or 400 weak_pin for one that is
// easy to guess.
func pinError(p string) error {
	switch pin.Validate(p) {
	case nil:
		return nil
	case pin.ErrWeakPIN:
		return fail(http.StatusBadRequest, "weak_pin")
	}
	return fail(http.StatusBadRequest, "bad_pin")
}

type pinRequest struct {
	GuardianPIN string `json:"guardian_pin"`
}

func (d *Daemon) dashboardURL(raw string) (string, error) {
	base, err := dashboard.NormalizeURL(raw)
	if err != nil {
		return "", fail(http.StatusBadRequest, "bad_dashboard_url")
	}
	return base, nil
}

func dashboardError(err error) error {
	switch {
	case errors.Is(err, dashboard.ErrCodeInvalid):
		return fail(http.StatusNotFound, "code_invalid")
	case errors.Is(err, dashboard.ErrRateLimited):
		return fail(http.StatusTooManyRequests, "rate_limited")
	case errors.Is(err, dashboard.ErrNotFound), errors.Is(err, dashboard.ErrBadQRURL):
		return fail(http.StatusBadGateway, "dashboard_unsupported")
	}
	var he *dashboard.HTTPError
	if errors.As(err, &he) {
		return fail(http.StatusBadGateway, "dashboard_error")
	}
	return fail(http.StatusBadGateway, "dashboard_unreachable")
}

func (d *Daemon) requireUnlinked() error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.ownershipLocked() == school.Lab {
		// A lab computer has no parent link.
		return schoolManaged()
	}
	if d.st.Linked {
		return fail(http.StatusConflict, "linked")
	}
	return nil
}

// LinkStartResponse is POST /v1/link/start.
type LinkStartResponse struct {
	QRPayload   string `json:"qr_payload"`
	PairingHint string `json:"pairing_hint"`
	ExpiresAt   string `json:"expires_at"`
}

func (d *Daemon) postLinkStart(_ http.ResponseWriter, r *http.Request, admin bool) (any, error) {
	var req struct {
		pinRequest
		DashboardURL string `json:"dashboard_url"`
	}
	if err := decode(r, &req); err != nil {
		return nil, err
	}
	if err := d.checkPIN(admin, req.GuardianPIN); err != nil {
		return nil, err
	}
	if err := d.requireUnlinked(); err != nil {
		return nil, err
	}
	base, err := d.dashboardURL(req.DashboardURL)
	if err != nil {
		return nil, err
	}
	d.mu.Lock()
	name := d.st.DeviceName
	d.mu.Unlock()
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	claim, err := d.cfg.Dashboard.ClaimStart(ctx, base, d.deviceID, name)
	if err != nil {
		d.cfg.Log.Warn("claim start", "err", err)
		return nil, dashboardError(err)
	}
	now := d.now()
	expires := claim.ExpiresAt
	if expires.Before(now) || expires.After(now.Add(MaxClaimTime)) {
		expires = now.Add(MaxClaimTime)
	}
	d.mu.Lock()
	d.cancelClaimLocked()
	wctx, wcancel := context.WithCancel(context.Background())
	d.linkCancel = wcancel
	d.linkState = LinkWaiting
	gen := d.linkGen
	d.mu.Unlock()
	go d.watchClaim(wctx, gen, base, claim, expires)

	hint := base
	if u, err := url.Parse(base); err == nil {
		hint = u.Host
	}
	return LinkStartResponse{
		QRPayload:   claim.QRURL,
		PairingHint: hint,
		ExpiresAt:   expires.In(d.loc.Load()).Format(time.RFC3339),
	}, nil
}

func (d *Daemon) getLinkStatus(_ http.ResponseWriter, _ *http.Request, _ bool) (any, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	s := d.linkState
	if d.st.Linked {
		s = LinkLinked
	} else if s == LinkLinked {
		s = LinkIdle
	}
	return map[string]string{"state": s}, nil
}

func (d *Daemon) postLinkCode(_ http.ResponseWriter, r *http.Request, admin bool) (any, error) {
	var req struct {
		pinRequest
		DashboardURL string `json:"dashboard_url"`
		PairingCode  string `json:"pairing_code"`
	}
	if err := decode(r, &req); err != nil {
		return nil, err
	}
	if err := d.checkPIN(admin, req.GuardianPIN); err != nil {
		return nil, err
	}
	if err := d.requireUnlinked(); err != nil {
		return nil, err
	}
	base, err := d.dashboardURL(req.DashboardURL)
	if err != nil {
		return nil, err
	}
	code, err := dashboard.NormalizeCode(req.PairingCode)
	if err != nil {
		return nil, fail(http.StatusBadRequest, "bad_pairing_code")
	}
	d.mu.Lock()
	d.cancelClaimLocked()
	d.linkState = LinkIdle
	name := d.st.DeviceName
	d.mu.Unlock()
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	enr, err := d.cfg.Dashboard.Enroll(ctx, base, code, name)
	if err != nil {
		d.cfg.Log.Warn("enroll", "err", err)
		return nil, dashboardError(err)
	}
	if err := d.completeLink(base, enr.DeviceToken, enr.DeviceID, enr.ServerName); err != nil {
		return nil, err
	}
	return map[string]string{"state": LinkLinked, "server_name": enr.ServerName}, nil
}

func (d *Daemon) postUnlink(_ http.ResponseWriter, r *http.Request, admin bool) (any, error) {
	var req pinRequest
	if err := decode(r, &req); err != nil {
		return nil, err
	}
	if err := d.checkPIN(admin, req.GuardianPIN); err != nil {
		return nil, err
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	d.cancelClaimLocked()
	if !d.st.Linked {
		d.linkState = LinkIdle
		return nil, fail(http.StatusConflict, "not_linked")
	}
	base, token := d.st.DashboardURL, d.token
	d.clearLinkLocked()
	// Unlinking withdraws consent for the dashboard to hold this computer's
	// data: ask it to erase it, without waiting (unlinking works offline).
	d.queueEraseLocked(base, token)
	return d.stateLocked(), nil
}

// postErase is "Delete my child's data" (docs/contracts.md, "Guardian
// consent and erasure"): it deletes the daily totals, extra time and
// consent record, resets the computer's name, unlinks, and asks the
// dashboard to erase its copy. The PIN, mode, language and rules stay, so
// the computer stays set up and protected.
func (d *Daemon) postErase(_ http.ResponseWriter, r *http.Request, admin bool) (any, error) {
	var req pinRequest
	if err := decode(r, &req); err != nil {
		return nil, err
	}
	if err := d.checkPIN(admin, req.GuardianPIN); err != nil {
		return nil, err
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	d.cancelClaimLocked()
	if d.st.Linked {
		base, token := d.st.DashboardURL, d.token
		d.clearLinkLocked()
		d.queueEraseLocked(base, token)
	}
	d.linkState = LinkIdle
	d.st.UsageSeconds = map[string]int64{}
	d.st.AppUsageSeconds = map[string]map[string]int64{}
	d.st.SafetyEvents, d.st.SafetyAlerts, d.st.PracticeDays = nil, nil, nil
	d.st.ProfileUsageSeconds, d.st.TimeOver = nil, nil
	d.savedMinute = 0
	d.st.ExtraUntil = time.Time{}
	d.st.ExtraDate = ""
	d.st.ExtraMinutes = 0
	// Clock-change events say when the computer was in use.
	d.st.Events = nil
	d.st.ClockChanges = nil
	d.st.Consent = nil
	if d.st.Onboarded {
		d.st.DeviceName = state.ErasedDeviceName
	}
	d.saveLocked()
	d.cfg.Log.Info("guardian deleted the child's data")
	signal(d.kick)
	return d.stateLocked(), nil
}

// validNotice accepts a notice version such as "2026-12-v1".
func validNotice(s string) bool {
	if len(s) == 0 || len(s) > 32 {
		return false
	}
	for _, c := range s {
		if !(c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '-' || c == '.') {
			return false
		}
	}
	return true
}

func (d *Daemon) putPolicy(_ http.ResponseWriter, r *http.Request, admin bool) (any, error) {
	var req struct {
		pinRequest
		Policy json.RawMessage `json:"policy"`
	}
	if err := decode(r, &req); err != nil {
		return nil, err
	}
	d.mu.Lock()
	lab := d.ownershipLocked() == school.Lab
	d.mu.Unlock()
	if lab {
		return nil, schoolManaged()
	}
	if err := d.checkPIN(admin, req.GuardianPIN); err != nil {
		return nil, err
	}
	p, err := policy.Parse(req.Policy)
	if err != nil {
		return nil, fail(http.StatusBadRequest, "bad_policy")
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.ownershipLocked() == school.Lab {
		// The school dashboard sets a lab computer's policy. On a
		// school-issued computer this is the parent's policy.
		return nil, schoolManaged()
	}
	if d.st.Linked {
		return nil, fail(http.StatusConflict, "linked")
	}
	d.st.Policy = p
	d.st.PolicyETag = ""
	if err := d.saveLocked(); err != nil {
		return nil, err
	}
	signal(d.kick)
	return d.stateLocked(), nil
}

func (d *Daemon) postExtend(_ http.ResponseWriter, r *http.Request, admin bool) (any, error) {
	var req struct {
		pinRequest
		Minutes int `json:"minutes"`
	}
	if err := decode(r, &req); err != nil {
		return nil, err
	}
	role, err := d.authRole(admin, req.GuardianPIN)
	if err != nil {
		return nil, err
	}
	if req.Minutes < MinExtendMinutes || req.Minutes > MaxExtendMinutes {
		return nil, fail(http.StatusBadRequest, "bad_minutes")
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	// The guardian's extra time lifts the family's (or, on a school-issued
	// computer, the parent's) limits; the school admin's lifts the
	// school's. Root lifts both.
	ok := false
	if role == RoleSchoolAdmin {
		ok = d.addSchoolExtraLocked(req.Minutes)
	} else if ok = d.addExtraLocked(req.Minutes); ok && role != RoleGuardian && school.IsSchool(d.ownershipLocked()) {
		extendFrom(&d.st.SchoolExtraUntil, d.nowLocked(), req.Minutes)
	}
	if !ok {
		return nil, fail(http.StatusConflict, "extend_limit")
	}
	if err := d.saveLocked(); err != nil {
		return nil, err
	}
	d.cfg.Log.Info("extra time given", "minutes", req.Minutes)
	signal(d.kick)
	return d.stateLocked(), nil
}

func (d *Daemon) postPIN(_ http.ResponseWriter, r *http.Request, admin bool) (any, error) {
	var req struct {
		pinRequest
		NewPIN string `json:"new_pin"`
	}
	if err := decode(r, &req); err != nil {
		return nil, err
	}
	if err := d.checkPIN(admin, req.GuardianPIN); err != nil {
		return nil, err
	}
	if err := pinError(req.NewPIN); err != nil {
		return nil, err
	}
	hash, err := pin.Hash(req.NewPIN)
	if err != nil {
		return nil, err
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if !d.st.Onboarded {
		return nil, fail(http.StatusConflict, "not_onboarded")
	}
	if d.ownershipLocked() == school.Lab {
		// A lab computer has only the school admin PIN.
		if d.st.School == nil {
			return nil, schoolManaged()
		}
		d.st.School.AdminPINHash = hash
		d.st.PINLockout.Succeed()
		if err := d.saveLocked(); err != nil {
			return nil, err
		}
		return d.stateLocked(), nil
	}
	d.st.PINHash = hash
	d.st.PINLockout.Succeed()
	if err := d.saveLocked(); err != nil {
		return nil, err
	}
	return d.stateLocked(), nil
}

// postPINCheck answers 204 for the right PIN; the guardian screen uses it
// to unlock. It shares the wrong-PIN limit with every other write.
func (d *Daemon) postPINCheck(_ http.ResponseWriter, r *http.Request, admin bool) (any, error) {
	var req pinRequest
	if err := decode(r, &req); err != nil {
		return nil, err
	}
	if err := d.checkPIN(admin, req.GuardianPIN); err != nil {
		return nil, err
	}
	return noContent{}, nil
}

// AppResponse is GET /v1/apps/allowed.
type AppResponse struct {
	App     string  `json:"app"`
	Allowed bool    `json:"allowed"`
	Reason  *string `json:"reason"`
}

func (d *Daemon) getAppAllowed(_ http.ResponseWriter, r *http.Request, _ bool) (any, error) {
	app := r.URL.Query().Get("app")
	if !policy.ValidApp(app) {
		return nil, fail(http.StatusBadRequest, "bad_app")
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	ok, reason := d.appAllowedLocked(app, d.nowLocked())
	return AppResponse{App: app, Allowed: ok, Reason: strPtr(reason)}, nil
}

// postClock lets the guardian set the clock or the time zone. polkit lets
// nobody else do it (dist/10-khoj-clock.rules); khoj-policyd asks
// timedated as root. A clock that NTP keeps right is not set by hand.
func (d *Daemon) postClock(_ http.ResponseWriter, r *http.Request, admin bool) (any, error) {
	var req struct {
		pinRequest
		Time     *string `json:"time"`
		Timezone *string `json:"timezone"`
	}
	if err := decode(r, &req); err != nil {
		return nil, err
	}
	if err := d.checkPIN(admin, req.GuardianPIN); err != nil {
		return nil, err
	}
	var when time.Time
	if req.Time != nil {
		t, err := time.Parse(time.RFC3339, *req.Time)
		if err != nil || t.Year() < 2024 || t.Year() > 2100 {
			return nil, fail(http.StatusBadRequest, "bad_time")
		}
		when = t
	}
	var loc *time.Location
	if req.Timezone != nil {
		if !clock.ValidZone(*req.Timezone) {
			return nil, fail(http.StatusBadRequest, "bad_timezone")
		}
		loc, _ = time.LoadLocation(*req.Timezone)
	}
	if req.Time == nil && req.Timezone == nil {
		return nil, fail(http.StatusBadRequest, "bad_request")
	}
	td := d.cfg.Timedate
	if td == nil {
		return nil, fail(http.StatusServiceUnavailable, "clock_unavailable")
	}
	ctx, cancel := context.WithTimeout(r.Context(), time.Minute)
	defer cancel()
	if !when.IsZero() {
		if synced, err := td.NTPSynced(ctx); err == nil && synced {
			return nil, fail(http.StatusConflict, "clock_synced")
		}
	}
	if loc != nil {
		if err := td.SetTimezone(ctx, *req.Timezone); err != nil {
			d.cfg.Log.Error("set time zone", "err", err)
			return nil, fail(http.StatusServiceUnavailable, "clock_unavailable")
		}
		d.loc.Store(loc)
		d.cfg.Log.Info("time zone set by the guardian", "zone", *req.Timezone)
	}
	if !when.IsZero() {
		d.mu.Lock()
		d.settingClock = true
		d.mu.Unlock()
		err := td.SetTime(ctx, when)
		if err == nil {
			d.trustTime(clock.SourceGuardian, when)
		}
		d.mu.Lock()
		d.settingClock = false
		d.jumpAt = time.Time{}
		d.mu.Unlock()
		if err != nil {
			d.cfg.Log.Error("set time", "err", err)
			return nil, fail(http.StatusServiceUnavailable, "clock_unavailable")
		}
		d.cfg.Log.Info("clock set by the guardian")
	}
	signal(d.kick)
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.stateLocked(), nil
}

// postEventsClear forgets the guardian events (the guardian has seen them).
func (d *Daemon) postEventsClear(_ http.ResponseWriter, r *http.Request, admin bool) (any, error) {
	var req pinRequest
	if err := decode(r, &req); err != nil {
		return nil, err
	}
	if err := d.checkPIN(admin, req.GuardianPIN); err != nil {
		return nil, err
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	d.st.Events = nil
	if err := d.saveLocked(); err != nil {
		return nil, err
	}
	return d.stateLocked(), nil
}

// schoolMarked: the computer carries a school enrolment marker.
func (d *Daemon) schoolMarked() bool {
	d.mu.Lock()
	marked := d.enrolment != nil || school.IsSchool(d.st.Ownership)
	d.mu.Unlock()
	if marked {
		return true
	}
	if f, _ := school.FindSigned(d.cfg.PreseedFiles, "", d.now()); f != nil {
		return true
	}
	f, _ := school.FindSigned(d.cfg.USBFiles, "", d.now())
	return f != nil
}
