// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package daemon

import (
	"context"
	"encoding/base64"
	"errors"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/roshanasingh4/khoj-os/policyd/internal/dashboard"
	"github.com/roshanasingh4/khoj-os/policyd/internal/pin"
	"github.com/roshanasingh4/khoj-os/policyd/internal/policy"
	"github.com/roshanasingh4/khoj-os/policyd/internal/school"
	"github.com/roshanasingh4/khoj-os/policyd/internal/state"
)

// Pairing flow states for GET /v1/school/pair/status.
const (
	PairIdle     = "idle"
	PairWaiting  = "waiting"
	PairEnrolled = "enrolled"
	PairDenied   = "denied"
	PairExpired  = "expired"
	PairError    = "error"
)

// pairFlow is a QR or LAN pairing in progress.
type pairFlow struct {
	base, token string
	// key is the school key a LAN hub announced (empty for QR pairing,
	// where TLS proves the dashboard): the approval must carry it.
	key               string
	ownership, name   string
	schoolName, match string
	lab, qr           string
	lan               bool
	expires           time.Time
	state             string
}

// Hub is a school hub or teacher PC found on the LAN.
type Hub = school.Hub

func (d *Daemon) modeRoutes(route func(string, string, handler), admin bool) {
	route("/v1/school/enrolment-file", http.MethodGet, d.getEnrolmentFile)
	route("/v1/school/enrol", http.MethodPost, d.postEnrol)
	route("/v1/school/pair/start", http.MethodPost, d.postPairStart)
	route("/v1/school/pair/status", http.MethodGet, d.getPairStatus)
	route("/v1/school/discover", http.MethodGet, d.getDiscover)
	route("/v1/school/admin-pin", http.MethodPost, d.postAdminPIN)
	route("/v1/school/release", http.MethodPost, d.postRelease)
	route("/v1/ownership", http.MethodPost, d.postOwnership)
	route("/v1/parent/pin", http.MethodPost, d.postParentPIN)
	route("/v1/lab/roster", http.MethodGet, d.getRoster)
	route("/v1/lab/photo", http.MethodGet, d.getPhoto)
	route("/v1/lab/signin", http.MethodPost, d.postSignIn)
	route("/v1/lab/signout", http.MethodPost, d.postSignOut)
	if admin {
		// Factory reset is only on the root-only admin socket, which the
		// recovery menu uses. The student session cannot reach it.
		route("/v1/factory-reset", http.MethodPost, d.postFactoryReset)
		route("/v1/factory-reset/notify", http.MethodPost, d.postFactoryResetNotify)
	}
}

// authRole checks a PIN like checkPIN and says whose it was. roles limits
// which PINs count (none: any that may write on this computer).
func (d *Daemon) authRole(admin bool, p string, roles ...string) (string, error) {
	if admin {
		return RoleRoot, nil
	}
	if d.broken {
		return "", fail(http.StatusServiceUnavailable, ReasonStateError)
	}
	d.pinMu.Lock()
	defer d.pinMu.Unlock()
	d.mu.Lock()
	hashes := d.pinHashesLocked()
	isSchool := school.IsSchool(d.ownershipLocked())
	wait := d.st.PINLockout.Wait(d.nowLocked())
	d.mu.Unlock()
	usable := 0
	for r := range hashes {
		if len(roles) == 0 || slices.Contains(roles, r) {
			usable++
		}
	}
	if usable == 0 {
		if isSchool {
			return "", fail(http.StatusConflict, "admin_pin_unset")
		}
		return "", fail(http.StatusConflict, "not_onboarded")
	}
	if wait > 0 {
		return "", lockedError(wait)
	}
	if p == "" {
		return "", fail(http.StatusUnauthorized, "pin_required")
	}
	role := verifyAny(p, hashes, roles)
	d.mu.Lock()
	defer d.mu.Unlock()
	if role != "" {
		if d.st.PINLockout.Failures > 0 {
			d.st.PINLockout.Succeed()
			d.saveLocked()
		}
		return role, nil
	}
	now := d.nowLocked()
	d.st.PINLockout.Fail(now)
	d.saveLocked()
	e := fail(http.StatusForbidden, "pin_wrong")
	e.extra = map[string]any{"attempts_left": max(0, pin.FreeTries-d.st.PINLockout.Failures)}
	if wait := d.st.PINLockout.Wait(now); wait > 0 {
		e.extra["retry_after"] = int((wait + time.Second - 1) / time.Second)
	}
	return "", e
}

// enrolRequest is the body of POST /v1/school/enrol and pair/start.
type enrolRequest struct {
	pinRequest
	Method     string `json:"method"` // code, qr, file
	Ownership  string `json:"ownership"`
	Language   string `json:"language"`
	DeviceName string `json:"device_name"`
	SchoolURL  string `json:"school_url"`
	Code       string `json:"code"`
	QR         string `json:"qr"`
	LAN        bool   `json:"lan"`
	// AdminPIN is the school admin PIN of an enrolment file whose school
	// key the computer does not trust yet.
	AdminPIN string `json:"admin_pin"`
}

// mayEnrol: before setup anyone at the computer may enrol it (like
// onboarding); a family computer needs the guardian PIN; a school
// computer is already enrolled and may not be moved to another school.
func (d *Daemon) mayEnrol(admin bool, req *enrolRequest) error {
	if req.Language != "" && !validLanguage(req.Language) {
		return fail(http.StatusBadRequest, "bad_language")
	}
	req.DeviceName = strings.TrimSpace(req.DeviceName)
	if req.DeviceName != "" && !validName(req.DeviceName) {
		return fail(http.StatusBadRequest, "bad_device_name")
	}
	if req.Ownership != "" && !school.IsSchool(req.Ownership) {
		return fail(http.StatusBadRequest, "bad_ownership")
	}
	d.mu.Lock()
	onboarded, own, enrolled := d.st.Onboarded, d.ownershipLocked(), d.enrolment != nil
	d.mu.Unlock()
	if school.IsSchool(own) || enrolled {
		return fail(http.StatusConflict, "already_enrolled")
	}
	if onboarded {
		if _, err := d.authRole(admin, req.GuardianPIN, RoleGuardian); err != nil {
			return err
		}
	}
	return nil
}

func (d *Daemon) setupFieldsLocked(req *enrolRequest) {
	if req.Language != "" {
		d.st.Language = req.Language
	}
	if req.DeviceName != "" {
		d.st.DeviceName = req.DeviceName
	}
}

func schoolError(err error) error {
	switch {
	case errors.Is(err, school.ErrCodeInvalid):
		return fail(http.StatusNotFound, "code_invalid")
	case errors.Is(err, school.ErrRateLimited):
		return fail(http.StatusTooManyRequests, "rate_limited")
	case errors.Is(err, school.ErrKeyMismatch):
		return fail(http.StatusForbidden, "school_mismatch")
	case errors.Is(err, school.ErrBadKey), errors.Is(err, school.ErrBadSignature):
		return fail(http.StatusBadGateway, "school_unverified")
	case errors.Is(err, school.ErrNotFound):
		return fail(http.StatusBadGateway, "school_unsupported")
	}
	var he *school.HTTPError
	if errors.As(err, &he) {
		return fail(http.StatusBadGateway, "school_error")
	}
	return fail(http.StatusBadGateway, "school_unreachable")
}

func (d *Daemon) postEnrol(_ http.ResponseWriter, r *http.Request, admin bool) (any, error) {
	var req enrolRequest
	if err := decode(r, &req); err != nil {
		return nil, err
	}
	if err := d.mayEnrol(admin, &req); err != nil {
		return nil, err
	}
	var base, code string
	switch req.Method {
	case "code":
		var err error
		if base, err = school.NormalizeBase(req.SchoolURL, false); err != nil {
			return nil, fail(http.StatusBadRequest, "bad_school_url")
		}
		if code, err = dashboard.NormalizeCode(req.Code); err != nil {
			return nil, fail(http.StatusBadRequest, "bad_code")
		}
	case "qr":
		var err error
		if base, code, err = school.ParseQR(req.QR); err != nil {
			return nil, fail(http.StatusBadRequest, "bad_qr")
		}
	case "file":
		f, err := school.FindSigned(d.cfg.USBFiles, "", d.now())
		if f == nil {
			if err != nil && !errors.Is(err, school.ErrBadFile) {
				return nil, fail(http.StatusForbidden, "file_unverified")
			}
			return nil, fail(http.StatusNotFound, "no_file")
		}
		// A school key the image does not carry: whoever made the file
		// must also know its admin PIN (the screen shows the key's
		// fingerprint to check against the dashboard).
		if fileNeedsPIN(d.cfg.TrustedKeys, f) {
			if req.AdminPIN == "" {
				return nil, fail(http.StatusUnauthorized, "pin_required")
			}
			if err := d.checkFilePIN(req.AdminPIN, f.AdminPINHash); err != nil {
				return nil, err
			}
		}
		d.mu.Lock()
		defer d.mu.Unlock()
		if d.enrolment != nil {
			return nil, fail(http.StatusConflict, "already_enrolled")
		}
		d.setupFieldsLocked(&req)
		if f.Language != "" && req.Language == "" {
			d.st.Language = f.Language
		}
		// The school's signed file decides the mode. Without a network
		// the computer is school-managed now and finishes enrolling when
		// it can reach the school.
		if err := d.becomeSchoolLocked(enrolmentFromFile(f, "")); err != nil {
			return nil, err
		}
		d.cfg.Log.Info("enrolled from a signed enrolment file", "school", f.SchoolURL)
		return d.enrolReplyLocked(), nil
	default:
		return nil, fail(http.StatusBadRequest, "bad_method")
	}
	own := req.Ownership
	if own == "" {
		own = school.Lab
	}
	d.mu.Lock()
	name := d.st.DeviceName
	if req.DeviceName != "" {
		name = req.DeviceName
	}
	d.mu.Unlock()
	if name == "" {
		name = "Khoj PC"
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	rep, err := d.cfg.School.Enrol(ctx, base, school.EnrolRequest{
		Code: code, DeviceID: d.deviceID, DeviceName: name, Ownership: own,
	})
	if err != nil {
		d.cfg.Log.Warn("school enrol", "err", err)
		return nil, schoolError(err)
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.enrolment != nil {
		return nil, fail(http.StatusConflict, "already_enrolled")
	}
	enr := &state.Enrolment{SchoolURL: base, SchoolKey: rep.SchoolKey, Language: req.Language}
	applyEnrolReply(enr, rep)
	d.setupFieldsLocked(&req)
	if rep.DeviceName != "" {
		d.st.DeviceName = rep.DeviceName
	}
	if err := d.becomeSchoolLocked(enr); err != nil {
		return nil, err
	}
	d.cfg.Log.Info("enrolled with a school code", "school", base, "ownership", enr.Ownership)
	return d.enrolReplyLocked(), nil
}

// enrolReplyLocked is the state plus whether a local admin PIN is needed.
func (d *Daemon) enrolReplyLocked() map[string]any {
	return map[string]any{
		"state":            d.stateLocked(),
		"admin_pin_needed": d.st.School != nil && d.st.School.AdminPINHash == "",
	}
}

func (d *Daemon) getEnrolmentFile(_ http.ResponseWriter, _ *http.Request, _ bool) (any, error) {
	d.mu.Lock()
	pinned := ""
	if d.enrolment != nil {
		pinned = d.enrolment.SchoolKey
	}
	d.mu.Unlock()
	f, err := school.FindSigned(d.cfg.USBFiles, pinned, d.now())
	if f == nil {
		out := map[string]any{"found": false, "error": nil}
		if err != nil && !errors.Is(err, school.ErrBadFile) {
			out["error"] = "file_unverified"
		}
		return out, nil
	}
	host := f.SchoolURL
	if u, err := url.Parse(f.SchoolURL); err == nil {
		host = u.Host
	}
	return map[string]any{
		"found": true, "school_name": strPtr(f.SchoolName), "school_host": host, "lab_name": strPtr(f.LabName),
		"ownership": f.Ownership, "fingerprint": school.Fingerprint(f.SchoolKey), "error": nil,
		// trusted: the image carries this school's key, or the computer
		// pinned it before. Otherwise the screen shows the fingerprint to
		// check against the school dashboard.
		"trusted":          pinned != "" || school.KeyTrusted(d.cfg.TrustedKeys, f.SchoolKey),
		"admin_pin_needed": pinned == "" && fileNeedsPIN(d.cfg.TrustedKeys, f),
	}, nil
}

// fileNeedsPIN: an enrolment file from a school key the image does not
// carry needs the file's admin PIN, when it has one.
func fileNeedsPIN(trusted []string, f *school.File) bool {
	return f.AdminPINHash != "" && !school.KeyTrusted(trusted, f.SchoolKey)
}

// checkFilePIN checks an enrolment file's admin PIN, counted with the
// other wrong PINs.
func (d *Daemon) checkFilePIN(p, hash string) error {
	d.pinMu.Lock()
	defer d.pinMu.Unlock()
	d.mu.Lock()
	wait := d.st.PINLockout.Wait(d.nowLocked())
	d.mu.Unlock()
	if wait > 0 {
		return lockedError(wait)
	}
	ok := pin.Verify(p, hash)
	d.mu.Lock()
	defer d.mu.Unlock()
	if ok {
		if d.st.PINLockout.Failures > 0 {
			d.st.PINLockout.Succeed()
			d.saveLocked()
		}
		return nil
	}
	d.st.PINLockout.Fail(d.nowLocked())
	d.saveLocked()
	e := fail(http.StatusForbidden, "pin_wrong")
	e.extra = map[string]any{"attempts_left": max(0, pin.FreeTries-d.st.PINLockout.Failures)}
	return e
}

// postPairStart starts QR pairing with the school dashboard, or pairing
// over the school network with a hub ("lan": true, "school_url" from
// /v1/school/discover). Staff approve on the dashboard. Over the school
// network the hub must be one discovery found, and the approval must carry
// the school key the hub announced, whose fingerprint the screen shows.
func (d *Daemon) postPairStart(_ http.ResponseWriter, r *http.Request, admin bool) (any, error) {
	var req enrolRequest
	if err := decode(r, &req); err != nil {
		return nil, err
	}
	if err := d.mayEnrol(admin, &req); err != nil {
		return nil, err
	}
	base, err := school.NormalizeBase(req.SchoolURL, req.LAN)
	if err != nil {
		return nil, fail(http.StatusBadRequest, "bad_school_url")
	}
	own := req.Ownership
	if own == "" {
		own = school.Lab
	}
	source, key, schoolName := school.SourceQR, "", ""
	d.mu.Lock()
	name := d.st.DeviceName
	if req.LAN {
		source = school.SourceLAN
		for _, h := range d.hubs {
			if h.URL == base {
				key, schoolName = h.SchoolKey, h.SchoolName
			}
		}
	}
	d.mu.Unlock()
	if req.LAN && key == "" {
		return nil, fail(http.StatusBadRequest, "unknown_hub")
	}
	if req.DeviceName != "" {
		name = req.DeviceName
	}
	if name == "" {
		name = "Khoj PC"
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	ps, err := d.cfg.School.StartPair(ctx, base, d.deviceID, name, own, source)
	if err != nil {
		d.cfg.Log.Warn("school pair start", "err", err)
		return nil, schoolError(err)
	}
	now := d.now()
	expires := ps.ExpiresAt
	if expires.Before(now) || expires.After(now.Add(MaxClaimTime)) {
		expires = now.Add(MaxClaimTime)
	}
	flow := &pairFlow{base: base, token: ps.PairToken, key: key, ownership: own, name: name, schoolName: schoolName,
		match: ps.Match, lab: ps.Lab, qr: ps.QRURL, lan: req.LAN, expires: expires, state: PairWaiting}
	d.mu.Lock()
	if d.pairCancel != nil {
		d.pairCancel()
	}
	d.pairGen++
	gen := d.pairGen
	wctx, wcancel := context.WithCancel(context.Background())
	d.pair, d.pairCancel = flow, wcancel
	d.setupFieldsLocked(&req)
	d.mu.Unlock()
	go d.watchPair(wctx, gen, flow)
	return d.pairReply(flow), nil
}

func (d *Daemon) pairReply(f *pairFlow) map[string]any {
	return map[string]any{
		"state":       f.state,
		"qr_payload":  strPtr(f.qr),
		"match":       strPtr(f.match),
		"lab":         strPtr(f.lab),
		"fingerprint": strPtr(school.Fingerprint(f.key)),
		"school_name": strPtr(f.schoolName),
		"expires_at":  f.expires.In(d.loc.Load()).Format(time.RFC3339),
	}
}

func (d *Daemon) watchPair(ctx context.Context, gen int, f *pairFlow) {
	t := time.NewTicker(d.cfg.ClaimPoll)
	defer t.Stop()
	failures := 0
	finish := func(s string) {
		d.mu.Lock()
		if d.pairGen == gen {
			f.state = s
			d.pairCancel = nil
		}
		d.mu.Unlock()
	}
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
		if !d.now().Before(f.expires) {
			finish(PairExpired)
			return
		}
		rctx, cancel := context.WithTimeout(ctx, 20*time.Second)
		ps, err := d.cfg.School.PairState(rctx, f.base, f.token)
		cancel()
		if ctx.Err() != nil {
			return
		}
		if err != nil {
			if errors.Is(err, school.ErrNotFound) {
				finish(PairExpired)
				return
			}
			if failures++; failures >= 20 {
				finish(PairError)
				return
			}
			continue
		}
		failures = 0
		switch ps.State {
		case "waiting":
			continue
		case "approved":
		case "denied":
			finish(PairDenied)
			return
		case "expired":
			finish(PairExpired)
			return
		default:
			finish(PairError)
			return
		}
		rep := ps.Enrolment
		// Over the school network the approval must come from the school
		// whose key the hub announced and the screen showed.
		if f.lan && school.CheckPinned(f.key, rep.SchoolKey) != nil {
			d.cfg.Log.Warn("pairing approval carries another school key than the hub's; refused")
			finish(PairError)
			return
		}
		enr := &state.Enrolment{Ownership: rep.Ownership, SchoolURL: f.base, SchoolKey: rep.SchoolKey, SchoolName: f.schoolName}
		applyEnrolReply(enr, rep)
		d.mu.Lock()
		if d.pairGen != gen || d.enrolment != nil {
			d.mu.Unlock()
			return
		}
		if rep.DeviceName != "" {
			d.st.DeviceName = rep.DeviceName
		}
		err = d.becomeSchoolLocked(enr)
		if err == nil {
			f.state = PairEnrolled
			f.key = rep.SchoolKey
			d.pairCancel = nil
		}
		d.mu.Unlock()
		if err != nil {
			d.cfg.Log.Error("saving enrolment", "err", err)
			finish(PairError)
		} else {
			d.cfg.Log.Info("enrolled by pairing", "school", f.base, "lan", f.lan)
		}
		return
	}
}

func (d *Daemon) getPairStatus(_ http.ResponseWriter, _ *http.Request, _ bool) (any, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.pair == nil {
		s := PairIdle
		if d.enrolment != nil {
			s = PairEnrolled
		}
		return map[string]any{"state": s}, nil
	}
	return d.pairReply(d.pair), nil
}

func (d *Daemon) getDiscover(_ http.ResponseWriter, r *http.Request, _ bool) (any, error) {
	if d.cfg.Discover == nil {
		return map[string]any{"hubs": []any{}}, nil
	}
	ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
	defer cancel()
	hubs, err := d.cfg.Discover(ctx)
	if err != nil {
		d.cfg.Log.Warn("school hub discovery", "err", err)
	}
	d.mu.Lock()
	pinned := ""
	if d.enrolment != nil {
		pinned = d.enrolment.SchoolKey
	}
	d.hubs = hubs
	d.mu.Unlock()
	out := []map[string]any{}
	for _, h := range hubs {
		out = append(out, map[string]any{
			"name": h.Name, "url": h.URL, "school_name": strPtr(h.SchoolName),
			"fingerprint": school.Fingerprint(h.SchoolKey),
			"pinned":      pinned != "" && school.CheckPinned(pinned, h.SchoolKey) == nil,
			"pairing":     h.Pairing,
		})
	}
	return map[string]any{"hubs": out}, nil
}

// postAdminPIN sets this computer's school admin PIN when the school did
// not send one: right after enrolment (setup), with the current admin PIN,
// or on the admin socket.
func (d *Daemon) postAdminPIN(_ http.ResponseWriter, r *http.Request, admin bool) (any, error) {
	var req struct {
		pinRequest
		NewPIN string `json:"new_pin"`
	}
	if err := decode(r, &req); err != nil {
		return nil, err
	}
	d.mu.Lock()
	sch := d.st.School
	open := sch != nil && sch.AdminPINHash == "" && d.nowLocked().Before(d.adminPINUntil)
	d.mu.Unlock()
	if sch == nil {
		return nil, fail(http.StatusConflict, "not_school")
	}
	if !open && !admin {
		if _, err := d.authRole(false, req.GuardianPIN, RoleSchoolAdmin); err != nil {
			return nil, err
		}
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
	if d.st.School == nil {
		return nil, fail(http.StatusConflict, "not_school")
	}
	d.st.School.AdminPINHash = hash
	d.adminPINUntil = time.Time{}
	if d.enrolment != nil {
		enr := *d.enrolment
		enr.AdminPINHash = hash
		if err := d.store.SaveEnrolment(&enr); err == nil {
			d.enrolment = &enr
		}
	}
	if err := d.saveLocked(); err != nil {
		return nil, err
	}
	return d.stateLocked(), nil
}

// postRelease frees a school computer with the school admin PIN: it tells
// the school and goes back to first-boot setup.
func (d *Daemon) postRelease(_ http.ResponseWriter, r *http.Request, admin bool) (any, error) {
	var req pinRequest
	if err := decode(r, &req); err != nil {
		return nil, err
	}
	d.mu.Lock()
	sch := school.IsSchool(d.ownershipLocked())
	d.mu.Unlock()
	if !sch {
		return nil, fail(http.StatusConflict, "not_school")
	}
	if _, err := d.authRole(admin, req.GuardianPIN, RoleSchoolAdmin); err != nil {
		return nil, err
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	base, token := "", d.schoolToken
	if d.st.School != nil {
		base = d.st.School.URL
	}
	d.releaseLocked("released with the school admin PIN")
	if base != "" && token != "" {
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()
			if err := d.cfg.School.Unenrol(ctx, base, token); err != nil {
				d.cfg.Log.Warn("school unenrol", "err", err)
			}
		}()
	}
	return d.stateLocked(), nil
}

// postOwnership moves a school computer between lab and take-home with the
// school admin PIN. Leaving the school is POST /v1/school/release; joining
// one is POST /v1/school/enrol.
func (d *Daemon) postOwnership(_ http.ResponseWriter, r *http.Request, admin bool) (any, error) {
	var req struct {
		pinRequest
		Ownership string `json:"ownership"`
	}
	if err := decode(r, &req); err != nil {
		return nil, err
	}
	if req.Ownership != school.Family && !school.IsSchool(req.Ownership) {
		return nil, fail(http.StatusBadRequest, "bad_ownership")
	}
	d.mu.Lock()
	own := d.ownershipLocked()
	d.mu.Unlock()
	switch {
	case req.Ownership == own:
		d.mu.Lock()
		defer d.mu.Unlock()
		return d.stateLocked(), nil
	case own == school.Family:
		// Family to school needs the school: enrol.
		return nil, fail(http.StatusConflict, "enrol_required")
	case req.Ownership == school.Family:
		// A school computer never becomes a family one without the
		// school: release or factory reset by the school.
		return nil, schoolManaged()
	}
	if _, err := d.authRole(admin, req.GuardianPIN, RoleSchoolAdmin); err != nil {
		return nil, err
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.enrolment == nil {
		return nil, schoolManaged()
	}
	enr := *d.enrolment
	enr.Ownership = req.Ownership
	if err := d.store.SaveEnrolment(&enr); err != nil {
		return nil, err
	}
	d.enrolment = &enr
	d.st.Ownership = req.Ownership
	d.endSession = d.lab != nil
	d.lab = nil
	if req.Ownership == school.Lab {
		d.st.PINHash = ""
		if d.st.Linked {
			d.clearLinkLocked()
		}
	}
	if err := d.saveLocked(); err != nil {
		return nil, err
	}
	signal(d.kick)
	return d.stateLocked(), nil
}

// postParentPIN sets the parent's PIN on a school-issued computer that has
// none yet. Anyone may set it: a parent's policy can only make the school's
// stricter, and the school admin PIN can reset it.
func (d *Daemon) postParentPIN(_ http.ResponseWriter, r *http.Request, admin bool) (any, error) {
	var req struct {
		pinRequest
		NewPIN string `json:"new_pin"`
	}
	if err := decode(r, &req); err != nil {
		return nil, err
	}
	d.mu.Lock()
	own, has := d.ownershipLocked(), d.st.PINHash != ""
	d.mu.Unlock()
	if own != school.Issued {
		return nil, fail(http.StatusConflict, "not_school_issued")
	}
	if has {
		if _, err := d.authRole(admin, req.GuardianPIN); err != nil {
			return nil, err
		}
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
	if !has {
		// Start from the school's apps, so nothing changes until the
		// parent removes some.
		p := policy.Default()
		p.AllowedApps = slices.Clone(d.schoolConfigLocked().Policy.AllowedApps)
		d.st.Policy = p
	}
	d.st.PINHash = hash
	d.st.PINLockout.Succeed()
	if err := d.saveLocked(); err != nil {
		return nil, err
	}
	signal(d.kick)
	return d.stateLocked(), nil
}

func (d *Daemon) postFactoryReset(_ http.ResponseWriter, r *http.Request, _ bool) (any, error) {
	var req struct{}
	if err := decode(r, &req); err != nil {
		return nil, err
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	d.factoryResetLocked()
	d.cfg.Log.Warn("factory reset", "school_kept", d.enrolment != nil)
	return d.stateLocked(), nil
}

// Lab sign-in.

func (d *Daemon) requireLabLocked() (school.Config, error) {
	if !d.st.Onboarded || d.ownershipLocked() != school.Lab {
		return school.Config{}, fail(http.StatusConflict, "not_lab")
	}
	return d.schoolConfigLocked(), nil
}

func initials(name string) string {
	var out []rune
	for _, w := range strings.Fields(name) {
		r := []rune(w)
		out = append(out, r[0])
		if len(out) == 2 {
			break
		}
	}
	return strings.ToUpper(string(out))
}

func (d *Daemon) getRoster(_ http.ResponseWriter, _ *http.Request, _ bool) (any, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	c, err := d.requireLabLocked()
	if err != nil {
		return nil, err
	}
	students := []map[string]any{}
	classes := []string{}
	for _, s := range c.Roster {
		cls := strings.TrimSpace(strings.TrimSpace(s.Class) + " " + strings.TrimSpace(s.Section))
		if cls != "" && !slices.Contains(classes, cls) {
			classes = append(classes, cls)
		}
		students = append(students, map[string]any{
			"id": s.ID, "name": s.Name, "class": cls, "initials": initials(s.Name),
			"has_photo": s.Photo != "", "has_pin": s.PINHash != "",
		})
	}
	name, pending := "", false
	if d.st.School != nil {
		name, pending = d.st.School.Name, d.st.School.Pending
	}
	return map[string]any{
		"school_name": strPtr(name), "classes": classes, "students": students,
		"guest_allowed": c.Lab.Guest, "pending": pending,
	}, nil
}

func (d *Daemon) getPhoto(w http.ResponseWriter, r *http.Request, _ bool) (any, error) {
	id := r.URL.Query().Get("id")
	d.mu.Lock()
	c, err := d.requireLabLocked()
	d.mu.Unlock()
	if err != nil {
		return nil, err
	}
	for _, s := range c.Roster {
		if s.ID == id && s.Photo != "" {
			b, err := base64.StdEncoding.DecodeString(s.Photo)
			if err != nil {
				break
			}
			w.Header().Set("Content-Type", "image/jpeg")
			w.Header().Set("Cross-Origin-Resource-Policy", "same-origin")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write(b)
			return written{}, nil
		}
	}
	return nil, fail(http.StatusNotFound, "not_found")
}

var studentPIN = regexp.MustCompile(`^[0-9]{4,8}$`)

func (d *Daemon) postSignIn(_ http.ResponseWriter, r *http.Request, _ bool) (any, error) {
	var req struct {
		StudentID string `json:"student_id"`
		PIN       string `json:"pin"`
		Card      string `json:"card"`
		Guest     bool   `json:"guest"`
	}
	if err := decode(r, &req); err != nil {
		return nil, err
	}
	now := d.now()
	d.mu.Lock()
	c, err := d.requireLabLocked()
	if err == nil && d.lab != nil {
		err = fail(http.StatusConflict, "signed_in")
	}
	if err == nil && !d.effectiveLocked(now).Status.Allowed {
		err = fail(http.StatusForbidden, "time_over")
	}
	d.mu.Unlock()
	if err != nil {
		return nil, err
	}
	var sess *labSession
	switch {
	case req.Guest:
		if !c.Lab.Guest {
			return nil, fail(http.StatusForbidden, "guest_off")
		}
		sess = &labSession{StudentID: "guest", Guest: true}
	case req.Card != "":
		d.pinMu.Lock()
		if wait := d.cardLock.Wait(now); wait > 0 {
			d.pinMu.Unlock()
			return nil, lockedError(wait)
		}
		id, secret, ok := school.ParseCard(req.Card)
		var st *school.Student
		if ok {
			for i := range c.Roster {
				if c.Roster[i].ID == id && school.CardMatches(secret, c.Roster[i].CardHash) {
					st = &c.Roster[i]
				}
			}
		}
		if st == nil {
			d.cardLock.Fail(now)
			d.pinMu.Unlock()
			return nil, fail(http.StatusForbidden, "card_invalid")
		}
		d.cardLock.Succeed()
		d.pinMu.Unlock()
		sess = &labSession{StudentID: st.ID, Name: st.Name}
	default:
		var st *school.Student
		for i := range c.Roster {
			if c.Roster[i].ID == req.StudentID {
				st = &c.Roster[i]
			}
		}
		if st == nil {
			return nil, fail(http.StatusNotFound, "unknown_student")
		}
		if st.PINHash != "" {
			if err := d.checkStudentPIN(st, req.PIN, now); err != nil {
				return nil, err
			}
		}
		sess = &labSession{StudentID: st.ID, Name: st.Name}
	}
	sess.Started = now
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.lab != nil {
		return nil, fail(http.StatusConflict, "signed_in")
	}
	d.lab = sess
	signal(d.kick)
	return d.stateLocked(), nil
}

// checkStudentPIN checks a student's PIN, with a wrong-PIN limit per
// student (kept in memory).
func (d *Daemon) checkStudentPIN(st *school.Student, p string, now time.Time) error {
	d.pinMu.Lock()
	defer d.pinMu.Unlock()
	l := d.studentLocks[st.ID]
	if l == nil {
		l = &pin.Lockout{}
		d.studentLocks[st.ID] = l
	}
	if wait := l.Wait(now); wait > 0 {
		return lockedError(wait)
	}
	if p == "" {
		return fail(http.StatusUnauthorized, "pin_required")
	}
	if studentPIN.MatchString(p) && pin.Verify(p, st.PINHash) {
		l.Succeed()
		return nil
	}
	l.Fail(now)
	e := fail(http.StatusForbidden, "pin_wrong")
	e.extra = map[string]any{"attempts_left": max(0, pin.FreeTries-l.Failures)}
	if wait := l.Wait(now); wait > 0 {
		e.extra["retry_after"] = int((wait + time.Second - 1) / time.Second)
	}
	return e
}

// postSignOut ends the session. The student's files and browser data are
// wiped (khoj-lab-wipe.service) before the sign-in screen comes back.
func (d *Daemon) postSignOut(_ http.ResponseWriter, r *http.Request, _ bool) (any, error) {
	var req struct{}
	if err := decode(r, &req); err != nil {
		return nil, err
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if _, err := d.requireLabLocked(); err != nil {
		return nil, err
	}
	if d.lab != nil {
		d.lab = nil
		d.endSession = true
		signal(d.kick)
	}
	return d.stateLocked(), nil
}

// written is returned by handlers that wrote their own response.
type written struct{}
