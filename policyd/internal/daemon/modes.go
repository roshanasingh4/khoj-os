// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package daemon

import (
	"context"
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/roshanasingh4/khoj-os/policyd/internal/enforce"
	"github.com/roshanasingh4/khoj-os/policyd/internal/pin"
	"github.com/roshanasingh4/khoj-os/policyd/internal/policy"
	"github.com/roshanasingh4/khoj-os/policyd/internal/school"
	"github.com/roshanasingh4/khoj-os/policyd/internal/state"
)

// Policy contexts: which rules apply now (GET /v1/state "policy_context").
const (
	CtxFamily      = "family"
	CtxLab         = "lab"
	CtxSchoolHours = "school_hours"
	CtxHome        = "home"
	CtxExam        = "exam"
)

// Who passed a PIN check.
const (
	RoleRoot        = "root" // the admin socket
	RoleGuardian    = "guardian"
	RoleSchoolAdmin = "school_admin"
)

// AdminPINWindow is how long after enrolment a local school admin PIN may
// be set without a PIN, when the school did not send one.
const AdminPINWindow = 30 * time.Minute

// labSession is the student signed in on a lab computer. It is kept in
// memory only, so a restart of the computer signs the student out.
type labSession struct {
	StudentID string
	Name      string
	Guest     bool
	Started   time.Time
}

// effective is the policy that applies now, and the computer's status.
type effective struct {
	Policy policy.Policy
	// Shown is the policy /v1/state reports: Policy without the active
	// profile's rules and the exam agent's exam (khoj-profiles builds its
	// effective_policy from it, so it must not loop back).
	Shown   policy.Policy
	Status  policy.Status
	Context string
	// SignIn: a lab computer with no student signed in.
	SignIn      bool
	SchoolHours bool
	Exam        bool
}

func (d *Daemon) ownershipLocked() string { return d.st.OwnershipOf() }

func (d *Daemon) schoolConfigLocked() school.Config {
	if d.st.School == nil {
		return school.DefaultConfig()
	}
	return d.st.School.Config
}

func (d *Daemon) examActiveLocked(now time.Time) bool {
	c := d.schoolConfigLocked()
	return c.Policy.ExamMode || (c.Exam.Active && (c.Exam.Until.IsZero() || now.Before(c.Exam.Until)))
}

// schoolPolicyLocked is the school's policy now, with the school's exam
// switch applied.
func (d *Daemon) schoolPolicyLocked(now time.Time) policy.Policy {
	c := d.schoolConfigLocked()
	p := c.Policy
	if d.examActiveLocked(now) {
		p.ExamMode = true
		sites := slices.Clone(p.ExamSites)
		for _, s := range c.Exam.Sites {
			if !slices.Contains(sites, s) {
				sites = append(sites, s)
			}
		}
		p.ExamSites = sites
	}
	return p
}

// parentSetLocked: a parent has a say on this school-issued computer.
func (d *Daemon) parentSetLocked() bool { return d.st.PINHash != "" || d.st.Linked }

// effectiveLocked decides which policy applies now (docs/contracts.md,
// "Device ownership modes"):
//   - family: the family's policy;
//   - school lab: the school's policy, and a student must sign in;
//   - school-issued: the school's policy in school hours and during an
//     exam; at home the stricter of the school's and the parent's, with the
//     school's install and exam rules always winning. A school exam
//     overrides everything.
func (d *Daemon) effectiveLocked(now time.Time) effective {
	if d.broken {
		return effective{Policy: d.st.Policy, Shown: d.st.Policy, Context: CtxFamily,
			Status: policy.Status{Reason: ReasonStateError, MinutesLeft: -1}}
	}
	own := d.ownershipLocked()
	if !d.st.Onboarded {
		return effective{Policy: d.st.Policy, Shown: d.st.Policy, Context: CtxFamily, Status: policy.Status{Allowed: true, MinutesLeft: -1}}
	}
	today := policy.DateKey(now, d.loc.Load())
	used := time.Duration(d.usedTodayLocked(today)) * time.Second
	var e effective
	switch own {
	case school.Lab:
		p := d.schoolPolicyLocked(now)
		e = effective{Policy: p, Context: CtxLab, SignIn: d.lab == nil, Exam: p.ExamMode,
			Status: p.Evaluate(now, d.loc.Load(), policy.Usage{Used: used, ExtraUntil: d.st.SchoolExtraUntil})}
		if p.ExamMode {
			e.Context = CtxExam
		}
		e.SchoolHours, _ = policy.InWindows(d.schoolConfigLocked().SchoolHours, now, d.loc.Load())
	case school.Issued:
		sp := d.schoolPolicyLocked(now)
		su := policy.Usage{Used: used, ExtraUntil: d.st.SchoolExtraUntil}
		inHours, hoursNext := policy.InWindows(d.schoolConfigLocked().SchoolHours, now, d.loc.Load())
		e.SchoolHours = inHours
		switch {
		case sp.ExamMode:
			e.Policy, e.Context, e.Exam = sp, CtxExam, true
			e.Status = sp.Evaluate(now, d.loc.Load(), su)
		case inHours:
			e.Policy, e.Context = sp, CtxSchoolHours
			e.Status = sp.Evaluate(now, d.loc.Load(), su)
		case d.parentSetLocked():
			pu := policy.Usage{
				Used:       time.Duration(d.st.HomeUsageSeconds[today]) * time.Second,
				ExtraUntil: d.st.ExtraUntil,
			}
			e.Policy, e.Context = policy.Merge(sp, d.st.Policy), CtxHome
			e.Status = policy.EvaluateMerged(sp, d.st.Policy, now, d.loc.Load(), su, pu)
		default:
			e.Policy, e.Context = sp, CtxHome
			e.Status = sp.Evaluate(now, d.loc.Load(), su)
		}
		if !hoursNext.IsZero() && (e.Status.NextChange.IsZero() || hoursNext.Before(e.Status.NextChange)) {
			e.Status.NextChange = hoursNext
		}
	default:
		// With family profiles, the active profile's own rules
		// (profile_rules.go).
		p := d.profilePolicyLocked()
		e = effective{Policy: p, Shown: d.st.Policy, Context: CtxFamily,
			Status: p.Evaluate(now, d.loc.Load(), policy.Usage{Used: used, ExtraUntil: d.st.ExtraUntil})}
	}
	if own == school.Lab || own == school.Issued {
		e.Shown = e.Policy
	}
	// The lab exam agent's exam (exam.go) goes on top of whatever applies,
	// and no time limit ends it.
	if ex := d.examLocked(); ex != nil {
		e.Policy = examPolicy(e.Policy, ex, d.exam.sites)
		e.Exam, e.Context = true, CtxExam
		if !e.Status.Allowed && (e.Status.Reason == policy.ReasonRunHours || e.Status.Reason == policy.ReasonDailyLimit) {
			e.Status.Allowed, e.Status.Reason = true, ""
		}
	}
	// A lock from the parent's dashboard holds until it is lifted, except
	// during a school exam.
	if d.st.Locked && !e.Exam {
		e.Status = policy.Status{Reason: ReasonLocked, MinutesLeft: -1}
	}
	// The stored hub setting is reported as it is; EffectiveHub keeps the
	// hub off in exam mode.
	return e
}

// restoreSchool makes st a school computer from its enrolment file.
// It runs at start, so neither a factory reset nor removing state.json can
// turn a school computer into a family one.
func restoreSchool(st *state.State, enr *state.Enrolment) {
	st.Onboarded = true
	st.Ownership = enr.Ownership
	st.Mode = "school"
	if st.Language == "" || (enr.Language != "" && st.School == nil) {
		st.Language = enr.Language
	}
	if st.Language != "hi" {
		st.Language = "en"
	}
	if strings.TrimSpace(st.DeviceName) == "" {
		st.DeviceName = "Khoj PC"
	}
	if st.School == nil || st.School.URL != enr.SchoolURL {
		st.School = &state.School{URL: enr.SchoolURL, Config: school.DefaultConfig()}
	}
	st.School.ID, st.School.Name = enr.SchoolID, enr.SchoolName
	st.School.Pending = enr.DeviceToken == ""
	if st.School.AdminPINHash == "" {
		st.School.AdminPINHash = enr.AdminPINHash
	}
	if enr.Ownership == school.Lab {
		// A lab computer has no parent: the school admin PIN replaces
		// the guardian PIN, and there is no parent link.
		st.PINHash = ""
	}
}

// enrolmentFromFile is the enrolment for a file whose token is still to be
// redeemed.
func enrolmentFromFile(f *school.File, ownership string) *state.Enrolment {
	if ownership == "" {
		ownership = f.Ownership
	}
	return &state.Enrolment{
		Ownership:      ownership,
		SchoolURL:      f.SchoolURL,
		SchoolName:     f.SchoolName,
		EnrolmentToken: f.EnrolmentToken,
		AdminPINHash:   validHash(f.AdminPINHash),
		Language:       f.Language,
		SchoolKey:      f.SchoolKey,
	}
}

// validHash keeps h only if it is in the PIN hash format.
func validHash(h string) string {
	if strings.HasPrefix(h, "pbkdf2-sha256$") && strings.Count(h, "$") == 3 && len(h) < 256 {
		return h
	}
	return ""
}

// becomeSchoolLocked saves enr and makes the computer a school computer.
func (d *Daemon) becomeSchoolLocked(enr *state.Enrolment) error {
	if err := d.store.SaveEnrolment(enr); err != nil {
		return err
	}
	if enr.Ownership == school.Lab && d.st.Linked {
		d.clearLinkLocked()
	}
	d.enrolment = enr
	d.schoolToken = enr.DeviceToken
	restoreSchool(d.st, enr)
	d.lab = nil
	d.adminPINUntil = d.nowLocked().Add(AdminPINWindow)
	if err := d.saveLocked(); err != nil {
		return err
	}
	signal(d.kick)
	signal(d.pollNow)
	return nil
}

// redeem turns an enrolment file's token into a device token. Without
// network it does nothing: the computer stays pending, school-managed.
func (d *Daemon) redeem(ctx context.Context) error {
	d.mu.Lock()
	enr := d.enrolment
	name := d.st.DeviceName
	d.mu.Unlock()
	if enr == nil || enr.DeviceToken != "" || enr.EnrolmentToken == "" {
		return nil
	}
	rep, err := d.cfg.School.Enrol(ctx, enr.SchoolURL, school.EnrolRequest{
		Token: enr.EnrolmentToken, DeviceID: d.deviceID, DeviceName: name, Ownership: enr.Ownership,
	})
	if err != nil {
		return err
	}
	// The school that answers must be the one that signed the file.
	if err := school.CheckPinned(enr.SchoolKey, rep.SchoolKey); err != nil {
		_ = d.cfg.School.Unenrol(ctx, enr.SchoolURL, rep.DeviceToken)
		d.cfg.Log.Error("enrolment file refused: the school's key is not the file's", "school", enr.SchoolURL)
		return err
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.enrolment != enr {
		return nil
	}
	next := *enr
	applyEnrolReply(&next, rep)
	if rep.DeviceName != "" {
		d.st.DeviceName = rep.DeviceName
	}
	d.cfg.Log.Info("enrolment token redeemed", "school", enr.SchoolURL)
	return d.becomeSchoolLocked(&next)
}

func applyEnrolReply(enr *state.Enrolment, rep *school.Enrolment) {
	enr.DeviceToken = rep.DeviceToken
	enr.EnrolmentToken = ""
	enr.Ownership = rep.Ownership
	if rep.School.ID != "" && school.ValidID(rep.School.ID) {
		enr.SchoolID = rep.School.ID
	}
	if rep.School.Name != "" {
		enr.SchoolName = rep.School.Name
	}
	if h := validHash(rep.AdminPINHash); h != "" {
		enr.AdminPINHash = h
	}
}

// pollSchool redeems a pending enrolment and fetches the school's
// configuration. A 410 "released" frees the computer; a 401 does not (the
// computer stays school-managed on its last configuration).
func (d *Daemon) pollSchool(ctx context.Context) error {
	if err := d.redeem(ctx); err != nil {
		return err
	}
	d.mu.Lock()
	if !school.IsSchool(d.ownershipLocked()) || d.st.School == nil || d.schoolToken == "" {
		d.mu.Unlock()
		return nil
	}
	base, token, etag := d.st.School.URL, d.schoolToken, d.st.School.ConfigETag
	key := ""
	if d.enrolment != nil {
		key = d.enrolment.SchoolKey
	}
	d.mu.Unlock()
	ctx, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()
	rep, err := d.cfg.School.FetchConfig(ctx, base, token, etag, key)
	switch {
	case errors.Is(err, school.ErrReleased):
		d.mu.Lock()
		defer d.mu.Unlock()
		if d.schoolToken == token {
			d.releaseLocked("the school released this computer")
		}
		return nil
	case err != nil:
		return err
	case rep.NotModified:
		return nil
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.schoolToken != token || d.st.School == nil {
		return nil
	}
	d.applySchoolConfigLocked(rep.Config, rep.ETag)
	return nil
}

func (d *Daemon) applySchoolConfigLocked(c school.Config, etag string) {
	sc := d.st.School
	sc.Config = c
	sc.ConfigETag = etag
	sc.FetchedAt = d.nowLocked()
	changed := false
	if d.enrolment == nil {
		d.saveLocked()
		signal(d.kick)
		return
	}
	enr := *d.enrolment
	if c.School.Name != "" && school.ValidName(c.School.Name) && c.School.Name != sc.Name {
		sc.Name, enr.SchoolName, changed = c.School.Name, c.School.Name, true
	}
	if h := validHash(c.AdminPINHash); h != "" && h != sc.AdminPINHash {
		sc.AdminPINHash, enr.AdminPINHash, changed = h, h, true
	}
	// The school may move the computer between its two modes.
	if school.IsSchool(c.Ownership) && c.Ownership != d.st.Ownership {
		d.cfg.Log.Info("the school changed the ownership mode", "from", d.st.Ownership, "to", c.Ownership)
		enr.Ownership, changed = c.Ownership, true
		d.st.Ownership = c.Ownership
		d.endSession = d.lab != nil
		d.lab = nil
		if c.Ownership == school.Lab {
			d.st.PINHash = ""
			if d.st.Linked {
				d.clearLinkLocked()
			}
		}
	}
	if changed {
		if err := d.store.SaveEnrolment(&enr); err != nil {
			d.cfg.Log.Error("saving enrolment", "err", err)
		} else {
			d.enrolment = &enr
		}
	}
	d.saveLocked()
	d.cfg.Log.Info("new configuration from the school", "etag", etag)
	signal(d.kick)
}

// releaseLocked frees a school computer: only the school may (a 410 from
// its dashboard, or the school admin PIN). The computer goes back to
// first-boot setup.
func (d *Daemon) releaseLocked(why string) {
	d.cfg.Log.Warn("released by the school", "why", why)
	if err := d.store.DeleteEnrolment(); err != nil {
		d.cfg.Log.Error("deleting enrolment", "err", err)
	}
	if d.st.Linked {
		d.queueEraseLocked(d.st.DashboardURL, d.token)
		d.clearLinkLocked()
	}
	lang, erase := d.st.Language, d.st.PendingErase
	d.st = state.New()
	d.st.Language, d.st.PendingErase = lang, erase
	d.endSession = d.lab != nil
	d.enrolment, d.schoolToken, d.lab = nil, "", nil
	d.saveLocked()
	signal(d.kick)
}

// factoryResetLocked erases the device's settings. A school computer
// stays enrolled with its school: only parent data, usage and the session
// go.
func (d *Daemon) factoryResetLocked() {
	if d.st.Linked {
		// As an unlink: the dashboard is asked to delete its copy.
		d.queueEraseLocked(d.st.DashboardURL, d.token)
		d.clearLinkLocked()
	}
	d.cancelClaimLocked()
	old := d.st
	d.st = state.New()
	d.st.Language, d.st.PendingErase = old.Language, old.PendingErase
	d.endSession = d.lab != nil
	d.lab = nil
	if d.enrolment != nil {
		d.st.School = old.School
		d.st.DeviceName = old.DeviceName
		restoreSchool(d.st, d.enrolment)
	} else if school.IsSchool(old.Ownership) {
		// The enrolment file is gone but the state says school: stay a
		// school computer on the last configuration.
		d.st.Onboarded, d.st.Ownership, d.st.Mode = true, old.Ownership, "school"
		d.st.School, d.st.DeviceName = old.School, old.DeviceName
	}
	d.saveLocked()
	signal(d.kick)
}

// pinHashesLocked lists the PINs that may authorise ordinary writes now.
func (d *Daemon) pinHashesLocked() map[string]string {
	out := map[string]string{}
	switch d.ownershipLocked() {
	case school.Lab:
		if d.st.School != nil && d.st.School.AdminPINHash != "" {
			out[RoleSchoolAdmin] = d.st.School.AdminPINHash
		}
	case school.Issued:
		if d.st.PINHash != "" {
			out[RoleGuardian] = d.st.PINHash
		}
		if d.st.School != nil && d.st.School.AdminPINHash != "" {
			out[RoleSchoolAdmin] = d.st.School.AdminPINHash
		}
	default:
		if d.st.PINHash != "" {
			out[RoleGuardian] = d.st.PINHash
		}
	}
	return out
}

// verifyAny checks p against the hashes, the school admin's first.
func verifyAny(p string, hashes map[string]string, roles []string) string {
	for _, role := range []string{RoleSchoolAdmin, RoleGuardian} {
		h, ok := hashes[role]
		if !ok || (len(roles) > 0 && !slices.Contains(roles, role)) {
			continue
		}
		if pin.Verify(p, h) {
			return role
		}
	}
	return ""
}

// schoolManaged is the error for things a school computer does not allow.
func schoolManaged() error { return fail(409, "school_managed") }

// labConfLocked is lab/'s lab mode setting: the policy's lab_mode and
// lab_my_work when set; on a school lab computer the school's
// "restore on reboot" (on unless the school turns it off).
func (d *Daemon) labConfLocked(p policy.Policy) *enforce.LabConf {
	isLab := d.st.Onboarded && d.ownershipLocked() == school.Lab
	if p.LabMode == nil && !isLab {
		return nil
	}
	c := &enforce.LabConf{MyWork: p.LabMyWork}
	// The school's dashboard over the school network is the hub "My work"
	// goes to (MY_WORK=hub).
	if school.IsSchool(d.ownershipLocked()) && d.st.School != nil && school.IsLANBase(d.st.School.URL) {
		c.HubURL = d.st.School.URL
	}
	if p.LabMode != nil {
		c.Mode = *p.LabMode
	} else {
		c.Mode = d.schoolConfigLocked().Lab.RestoreOnReboot
	}
	return c
}

// addSchoolExtraLocked gives extra time with the school admin PIN: it
// lifts the school's limits, counted in the same daily allowance as the
// guardian's.
func (d *Daemon) addSchoolExtraLocked(minutes int) bool {
	now := d.nowLocked()
	today := policy.DateKey(now, d.loc.Load())
	if d.st.ExtraDate != today {
		d.st.ExtraDate, d.st.ExtraMinutes = today, 0
	}
	if d.st.ExtraMinutes+minutes > MaxExtraMinutesPerDay {
		return false
	}
	extendFrom(&d.st.SchoolExtraUntil, now, minutes)
	d.st.ExtraMinutes += minutes
	return true
}

// extendFrom moves *t to minutes after now, or after *t if that is later.
func extendFrom(t *time.Time, now time.Time, minutes int) {
	if t.After(now) {
		now = *t
	}
	*t = now.Add(time.Duration(minutes) * time.Minute)
}

// expireRosterLocked drops the class roster (names, PIN and card hashes,
// photos) once the school's config passes its valid_until, the end of the
// lab booking it was sent for (compliance K2), and asks the school for the
// next config. A new config replaces the roster entirely, so students it
// no longer lists are deleted as soon as it arrives.
func (d *Daemon) expireRosterLocked(now time.Time) {
	sc := d.st.School
	if sc == nil || sc.Config.ValidUntil == nil || now.Before(*sc.Config.ValidUntil) {
		return
	}
	sc.Config.ValidUntil = nil
	sc.ConfigETag = "" // the next fetch is a full one
	if len(sc.Config.Roster) > 0 {
		sc.Config.Roster = nil
		d.cfg.Log.Info("lab booking over: class roster deleted")
	}
	d.saveLocked()
	signal(d.pollNow)
}
