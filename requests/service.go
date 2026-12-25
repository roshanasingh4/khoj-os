// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package requests

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Device is the computer making a request, as the host's device token
// names it.
type Device struct {
	ID   string
	Name string
}

// Notification goes to the approvers of a new request (the notifications
// component turns it into a push with Approve and Deny buttons).
type Notification struct {
	Request Request
	// To is each approver with their one-time quick action tokens.
	To []NotifyTarget
}

// NotifyTarget is one approver and their quick actions.
type NotifyTarget struct {
	Actor   Actor
	Approve string // token for POST .../actions
	Deny    string
}

// Notifier sends notifications; the host plugs in its push service.
type Notifier interface {
	RequestCreated(ctx context.Context, n Notification)
	RequestDecided(ctx context.Context, r Request)
}

// Options configure a Service. Store is required; every func is optional.
type Options struct {
	Store    Store
	Now      func() time.Time
	Location *time.Location // the computers' zone, for days and dates (default Asia/Kolkata)
	Limits   map[Kind]Limit // default DefaultLimits
	Log      *slog.Logger

	// Ownership is what the server knows of a device's mode ("" to trust
	// the computer's own Context). The parent dashboard says Family.
	Ownership func(ctx context.Context, deviceID string) string
	// SchoolHours says whether t is in the device's school hours, if the
	// server knows (known false: trust the computer).
	SchoolHours func(ctx context.Context, deviceID string, t time.Time) (in, known bool)
	// Exam reports exam mode on the server's side (a policy with
	// exam_mode, or the school's exam switch). Either side saying exam
	// refuses the request.
	Exam func(ctx context.Context, deviceID string) bool
	// RuleScopes are the rule sets that apply to a device, for example
	// "group:3" on the parent dashboard or "school:7" on the school's.
	RuleScopes func(ctx context.Context, deviceID string) []string
	// CanSee reports whether an approver may see a device and its
	// requests (the IDOR check). Required for every approver call.
	CanSee func(ctx context.Context, a Actor, deviceID string) bool
	// Devices lists the devices an approver may see (nil: all).
	Devices func(ctx context.Context, a Actor) []string
	// CanEditScope reports whether an approver may change a rule scope.
	CanEditScope func(ctx context.Context, a Actor, scope string) bool
	// Approvers lists who should hear about a new request, for pushes.
	Approvers func(ctx context.Context, deviceID string, role Role) []Actor
	// ActorByID finds an approver again when a quick action is used, so a
	// removed account or a changed role no longer works.
	ActorByID func(ctx context.Context, id string) (Actor, bool)
	Notifier  Notifier
	// OnDecided runs after every answer (by a person, a rule or a grown-up
	// at the computer), before the computer hears of it. A host that owns
	// the device's policy uses it to carry out what needs the policy: an
	// approved app joins allowed_apps, an approved site is unblocked.
	OnDecided func(ctx context.Context, r Request)
	// Secret signs quick action tokens (32 random bytes; made at start if
	// empty, so tokens then end with a restart).
	Secret []byte
	// Via is the decision channel this host stands for (ViaDashboard or
	// ViaSchool).
	Via string
}

// Service is the Requests system on a dashboard.
type Service struct {
	o Options

	mu      sync.Mutex
	waiters map[string]chan struct{} // closed when the device's requests change
	used    map[string]time.Time     // quick action tokens used, until they expire
}

// New returns a Service.
func New(o Options) *Service {
	if o.Now == nil {
		o.Now = time.Now
	}
	if o.Location == nil {
		loc, err := time.LoadLocation("Asia/Kolkata")
		if err != nil {
			loc = time.FixedZone("IST", 5*3600+1800)
		}
		o.Location = loc
	}
	if o.Limits == nil {
		o.Limits = DefaultLimits
	}
	if o.Log == nil {
		o.Log = slog.Default()
	}
	if len(o.Secret) == 0 {
		o.Secret = make([]byte, 32)
		_, _ = rand.Read(o.Secret)
	}
	if o.Via == "" {
		o.Via = ViaDashboard
	}
	return &Service{o: o, waiters: map[string]chan struct{}{}, used: map[string]time.Time{}}
}

// Now is the service's clock.
func (s *Service) Now() time.Time { return s.o.Now() }

// Store is the service's store.
func (s *Service) Store() Store { return s.o.Store }

// Location is the computers' time zone.
func (s *Service) Location() *time.Location { return s.o.Location }

func newKey() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func (s *Service) audit(ctx context.Context, r *Request, action, actor, detail string) {
	e := AuditEntry{At: s.o.Now().UTC(), DeviceID: r.DeviceID, RequestKey: r.Key, Kind: r.Kind, Action: action, Actor: actor, Detail: detail}
	if err := s.o.Store.AddAudit(ctx, e); err != nil {
		s.o.Log.Error("requests audit write failed", "action", action, "err", err)
	}
}

// changed wakes the device's long poll.
func (s *Service) changed(deviceID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if ch, ok := s.waiters[deviceID]; ok {
		close(ch)
		delete(s.waiters, deviceID)
	}
}

func (s *Service) waiter(deviceID string) <-chan struct{} {
	s.mu.Lock()
	defer s.mu.Unlock()
	ch, ok := s.waiters[deviceID]
	if !ok {
		ch = make(chan struct{})
		s.waiters[deviceID] = ch
	}
	return ch
}

// context fills in what the server knows better than the computer.
func (s *Service) context(ctx context.Context, deviceID string, c Context, now time.Time) Context {
	if s.o.Ownership != nil {
		if o := s.o.Ownership(ctx, deviceID); o != "" {
			c.Ownership = o
		}
	}
	if s.o.SchoolHours != nil {
		if in, known := s.o.SchoolHours(ctx, deviceID, now); known {
			c.SchoolHours = in
		}
	}
	if s.o.Exam != nil && s.o.Exam(ctx, deviceID) {
		c.Exam = true
	}
	if c.Ownership == Family {
		c.SchoolHours = false
	}
	return c
}

// Create stores a child's request from dev. It returns the request and
// whether it is new: a retry with the same ID, or an open request for the
// same thing, returns the existing one.
func (s *Service) Create(ctx context.Context, dev Device, a Ask) (Request, bool, error) {
	now := s.o.Now()
	local := now.In(s.o.Location)
	// What the server knows (the computer's mode) comes first, so a computer
	// that sends no context is still checked and routed.
	a.Context = s.context(ctx, dev.ID, a.Context, now)
	if err := a.Normalize(local); err != nil {
		return Request{}, false, err
	}
	if old, err := s.o.Store.ByDeviceID(ctx, dev.ID, a.ID); err == nil {
		return s.expireOne(ctx, old, now), false, nil
	} else if !errors.Is(err, ErrNoRow) {
		return Request{}, false, err
	}
	role, err := Route(a.Kind, a.Context)
	if err != nil {
		if errors.Is(err, ErrExamMode) {
			s.audit(ctx, &Request{DeviceID: dev.ID, Ask: Ask{Kind: a.Kind}}, "refused", "", "exam_mode")
		}
		return Request{}, false, err
	}
	// One open request per thing: asking again shows the same request.
	open, err := s.o.Store.List(ctx, Filter{DeviceIDs: []string{dev.ID}, States: []State{Pending}, Kind: a.Kind})
	if err != nil {
		return Request{}, false, err
	}
	for _, o := range open {
		o = s.expireOne(ctx, o, now)
		if o.State == Pending && o.Subject() == a.Subject() {
			return o, false, nil
		}
	}
	lim := s.o.Limits[a.Kind]
	if lim.PerHour > 0 {
		n, oldest, err := s.o.Store.Created(ctx, dev.ID, a.Kind, now.Add(-time.Hour))
		if err != nil {
			return Request{}, false, err
		}
		if n >= lim.PerHour {
			s.audit(ctx, &Request{DeviceID: dev.ID, Ask: Ask{Kind: a.Kind}}, "refused", "", "rate_limited")
			return Request{}, false, rateLimited(oldest, now)
		}
	}
	exp := now.Add(lim.Expiry)
	if lim.Expiry <= 0 {
		exp = now.Add(time.Hour)
	}
	if a.Kind == ExtraHours {
		// Extra hours for a day are no use once that day is over.
		if d, err := time.ParseInLocation(time.DateOnly, a.Date, s.o.Location); err == nil {
			if end := d.AddDate(0, 0, 1); end.Before(exp) {
				exp = end
			}
		}
	}
	r := Request{Ask: a, Key: newKey(), DeviceID: dev.ID, DeviceName: dev.Name, Approver: role, State: Pending,
		CreatedAt: now.UTC(), ExpiresAt: exp.UTC(), Version: 1}

	// Auto-approve rules.
	if rule, ok := s.rule(ctx, &r, local); ok {
		r.DecidedAt, r.DecidedBy, r.DeciderID = now.UTC(), &Decider{Role: role, Via: ViaRule, Rule: rule.Label}, "rule:"+rule.ID
		if rule.Effect == EffectApprove {
			r.State = Approved
		} else {
			r.State = Denied
		}
	}
	if err := s.o.Store.Insert(ctx, r); err != nil {
		if errors.Is(err, ErrDuplicate) {
			old, gerr := s.o.Store.ByDeviceID(ctx, dev.ID, a.ID)
			return old, false, gerr
		}
		return Request{}, false, err
	}
	s.audit(ctx, &r, "created", "", describe(&r))
	switch r.State {
	case Approved:
		s.audit(ctx, &r, "auto_approved", "rule", r.DecidedBy.Rule)
		s.notifyDecided(ctx, r)
	case Denied:
		s.audit(ctx, &r, "auto_denied", "rule", r.DecidedBy.Rule)
		s.notifyDecided(ctx, r)
	default:
		s.notifyCreated(ctx, r)
	}
	s.changed(dev.ID)
	return r, true, nil
}

// describe is the audit detail of a request: what was asked, never more
// than the request holds.
func describe(r *Request) string {
	switch r.Kind {
	case MoreTime:
		return fmt.Sprintf("%d min", r.Minutes)
	case ExtraHours:
		d := fmt.Sprintf("%d min on %s", r.Minutes, r.Date)
		if r.Reason != "" {
			d += ": " + r.Reason
		}
		return d
	case AppInstall:
		if r.AppName != "" {
			return r.AppName + " (" + r.App + ")"
		}
		return r.App
	case Site:
		return r.Domain
	}
	return ""
}

func (s *Service) rule(ctx context.Context, r *Request, local time.Time) (*Rule, bool) {
	if s.o.RuleScopes == nil {
		return nil, false
	}
	var all []Rule
	for _, scope := range s.o.RuleScopes(ctx, r.DeviceID) {
		rules, err := s.o.Store.Rules(ctx, scope)
		if err != nil {
			s.o.Log.Error("requests rules read failed", "err", err)
			return nil, false // fail closed: a person decides
		}
		all = append(all, rules...)
	}
	return Evaluate(all, r, local)
}

// expireOne moves a pending request past its expiry to Expired.
func (s *Service) expireOne(ctx context.Context, r Request, now time.Time) Request {
	if r.State != Pending || now.Before(r.ExpiresAt) {
		return r
	}
	n := r
	n.State, n.Version = Expired, r.Version+1
	if err := s.o.Store.Update(ctx, n); err != nil {
		if fresh, gerr := s.o.Store.ByKey(ctx, r.Key); gerr == nil {
			return fresh
		}
		return r
	}
	s.audit(ctx, &n, "expired", "", "")
	s.changed(n.DeviceID)
	return n
}

// Sweep expires every pending request past its time. Run it every minute.
func (s *Service) Sweep(ctx context.Context) {
	now := s.o.Now()
	open, err := s.o.Store.List(ctx, Filter{States: []State{Pending}, Limit: 10000})
	if err != nil {
		s.o.Log.Error("requests sweep failed", "err", err)
		return
	}
	for _, r := range open {
		s.expireOne(ctx, r, now)
	}
}

// DeviceRequests returns the device's requests made in the last 30 days,
// newest first (or only ids, if given).
func (s *Service) DeviceRequests(ctx context.Context, deviceID string, ids []string) ([]Request, error) {
	now := s.o.Now()
	var out []Request
	if len(ids) > 0 {
		for _, id := range ids {
			r, err := s.o.Store.ByDeviceID(ctx, deviceID, id)
			if errors.Is(err, ErrNoRow) {
				continue
			}
			if err != nil {
				return nil, err
			}
			out = append(out, s.expireOne(ctx, r, now))
		}
		return out, nil
	}
	list, err := s.o.Store.List(ctx, Filter{DeviceIDs: []string{deviceID}, Since: now.AddDate(0, 0, -30), Limit: 100})
	if err != nil {
		return nil, err
	}
	for _, r := range list {
		out = append(out, s.expireOne(ctx, r, now))
	}
	return out, nil
}

// Wait blocks until one of the device's requests changes, ctx ends or d
// passes. The long poll uses it, so a decision reaches the computer within
// a second or two.
func (s *Service) Wait(ctx context.Context, deviceID string, d time.Duration) {
	if d <= 0 {
		return
	}
	ch := s.waiter(deviceID)
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ch:
	case <-t.C:
	case <-ctx.Done():
	}
}

// update applies fn to the request with the device's id and stores it,
// retrying on a concurrent change.
func (s *Service) update(ctx context.Context, get func() (Request, error), fn func(*Request) error) (Request, error) {
	for range 5 {
		r, err := get()
		if errors.Is(err, ErrNoRow) {
			return Request{}, ErrNotFound
		}
		if err != nil {
			return Request{}, err
		}
		r = s.expireOne(ctx, r, s.o.Now())
		n := r
		if err := fn(&n); err != nil {
			return r, err
		}
		n.Version = r.Version + 1
		err = s.o.Store.Update(ctx, n)
		if errors.Is(err, ErrConflict) {
			continue
		}
		if err != nil {
			return Request{}, err
		}
		s.changed(n.DeviceID)
		return n, nil
	}
	return Request{}, ErrConflict
}

// Cancel is the child taking a pending request back.
func (s *Service) Cancel(ctx context.Context, deviceID, id string) (Request, error) {
	r, err := s.update(ctx, func() (Request, error) { return s.o.Store.ByDeviceID(ctx, deviceID, id) }, func(r *Request) error {
		if r.State != Pending {
			return ErrAlreadyDecided
		}
		r.State, r.DecidedAt = Cancelled, s.o.Now().UTC()
		return nil
	})
	if err == nil {
		s.audit(ctx, &r, "cancelled", "", "")
	}
	return r, err
}

// Applied records that the computer carried out an approved request.
func (s *Service) Applied(ctx context.Context, deviceID, id, result, applyErr string) (Request, error) {
	if result != AppliedDone && result != AppliedFailed {
		return Request{}, bad("bad_request", "result")
	}
	if len(applyErr) > 40 || strings.ContainsFunc(applyErr, func(r rune) bool { return !(r >= 'a' && r <= 'z' || r == '_') }) {
		return Request{}, bad("bad_request", "error")
	}
	var first bool
	r, err := s.update(ctx, func() (Request, error) { return s.o.Store.ByDeviceID(ctx, deviceID, id) }, func(r *Request) error {
		if r.State != Approved {
			return ErrAlreadyDecided
		}
		first = r.Applied == ""
		if !first {
			return nil
		}
		r.Applied, r.ApplyError = result, applyErr
		return nil
	})
	if err == nil && first {
		if result == AppliedDone {
			s.audit(ctx, &r, "applied", "computer", "")
		} else {
			s.audit(ctx, &r, "apply_failed", "computer", applyErr)
		}
	}
	return r, err
}

// DecidedOnComputer records a decision made offline on the computer with
// the guardian PIN or the school admin's credentials. role is whose PIN it
// was, as khoj-policyd reported it.
func (s *Service) DecidedOnComputer(ctx context.Context, deviceID, id string, state State, role Role, at time.Time) (Request, error) {
	if state != Approved && state != Denied {
		return Request{}, bad("bad_request", "state")
	}
	if role != RoleParent && role != RoleTeacher && role != RoleSchoolAdmin {
		return Request{}, bad("bad_request", "role")
	}
	now := s.o.Now()
	if at.IsZero() || at.After(now) {
		at = now
	}
	r, err := s.update(ctx, func() (Request, error) { return s.o.Store.ByDeviceID(ctx, deviceID, id) }, func(r *Request) error {
		// A decision on the computer counts even if the request expired
		// here meanwhile (the computer was offline); not over one made here.
		if r.State != Pending && r.State != Expired {
			return ErrAlreadyDecided
		}
		if !(Actor{Roles: []Role{role}}).MayDecide(r.Approver) {
			return ErrNotYours
		}
		r.State, r.DecidedAt = state, at.UTC()
		r.DecidedBy, r.DeciderID = &Decider{Role: role, Via: ViaComputer}, "computer"
		return nil
	})
	if err == nil {
		s.audit(ctx, &r, "decided_on_computer", "computer", string(state))
		s.notifyDecided(ctx, r)
	}
	return r, err
}

// --- approvers ---

func (s *Service) visible(ctx context.Context, a Actor, deviceID string) bool {
	return s.o.CanSee != nil && s.o.CanSee(ctx, a, deviceID)
}

// Inbox lists the requests an approver may see: pending ones first (with
// those they may decide marked by MayDecide), then recent decisions.
func (s *Service) Inbox(ctx context.Context, a Actor, states []State, limit int) ([]Request, error) {
	var devices []string
	if s.o.Devices != nil {
		devices = s.o.Devices(ctx, a)
		if devices == nil {
			devices = []string{}
		}
	}
	list, err := s.o.Store.List(ctx, Filter{DeviceIDs: devices, States: states, Limit: limit})
	if err != nil {
		return nil, err
	}
	now := s.o.Now()
	out := list[:0]
	for _, r := range list {
		if !s.visible(ctx, a, r.DeviceID) {
			continue
		}
		r = s.expireOne(ctx, r, now)
		if states != nil && r.State == Expired && !containsState(states, Expired) {
			continue
		}
		out = append(out, r)
	}
	return out, nil
}

func containsState(list []State, s State) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

// Get returns one request for an approver (404 for a device they may not see).
func (s *Service) Get(ctx context.Context, a Actor, key string) (Request, error) {
	r, err := s.o.Store.ByKey(ctx, key)
	if errors.Is(err, ErrNoRow) || (err == nil && !s.visible(ctx, a, r.DeviceID)) {
		return Request{}, ErrNotFound
	}
	if err != nil {
		return Request{}, err
	}
	return s.expireOne(ctx, r, s.o.Now()), nil
}

// Decide approves or denies a pending request. The approver must see the
// device (else 404, as for a request that does not exist) and hold the
// role the request was routed to (else 403 not_your_decision).
func (s *Service) Decide(ctx context.Context, a Actor, key string, approve bool, via string) (Request, error) {
	if via == "" {
		via = s.o.Via
	}
	name, err := s.o.Store.ApproverName(ctx, a.ID)
	if err != nil {
		return Request{}, err
	}
	r, err := s.update(ctx, func() (Request, error) {
		r, err := s.o.Store.ByKey(ctx, key)
		if err == nil && !s.visible(ctx, a, r.DeviceID) {
			return Request{}, ErrNoRow
		}
		return r, err
	}, func(r *Request) error {
		if !a.MayDecide(r.Approver) {
			return ErrNotYours
		}
		if r.State == Expired {
			return &Error{Status: http.StatusConflict, Code: "expired"}
		}
		if r.State != Pending {
			return ErrAlreadyDecided
		}
		// The child sees who decided: "your teacher", or "your school" when
		// the admin answered a teacher's request.
		role := r.Approver
		if role == RoleTeacher && !a.Has(RoleTeacher) {
			role = RoleSchoolAdmin
		}
		r.State = Denied
		if approve {
			r.State = Approved
		}
		r.DecidedAt, r.DeciderID = s.o.Now().UTC(), a.ID
		r.DecidedBy = &Decider{Role: role, Name: name, Via: via}
		return nil
	})
	if err != nil {
		return r, err
	}
	s.audit(ctx, &r, string(r.State), a.Email, via)
	s.notifyDecided(ctx, r)
	return r, nil
}

// SetApproverName sets what the children call a (for "Approved by Mummy").
func (s *Service) SetApproverName(ctx context.Context, a Actor, name string) error {
	n, ok := cleanText(name, 24)
	if !ok {
		return bad("bad_name", "name")
	}
	return s.o.Store.SetApproverName(ctx, a.ID, n)
}

// ApproverName is what the children call a.
func (s *Service) ApproverName(ctx context.Context, a Actor) (string, error) {
	return s.o.Store.ApproverName(ctx, a.ID)
}

// Rules returns a scope's rules, if the approver may edit them.
func (s *Service) Rules(ctx context.Context, a Actor, scope string) ([]Rule, error) {
	if !a.MayEditRules() || s.o.CanEditScope == nil || !s.o.CanEditScope(ctx, a, scope) {
		return nil, ErrNotFound
	}
	return s.o.Store.Rules(ctx, scope)
}

// SaveRules replaces a scope's rules. Every rule takes the approver's role.
func (s *Service) SaveRules(ctx context.Context, a Actor, scope string, rules []Rule) ([]Rule, error) {
	if !a.MayEditRules() || s.o.CanEditScope == nil || !s.o.CanEditScope(ctx, a, scope) {
		return nil, ErrNotFound
	}
	if len(rules) > MaxRules {
		return nil, bad("too_many_rules", "rules")
	}
	role := RoleParent
	if a.Has(RoleSchoolAdmin) {
		role = RoleSchoolAdmin
	}
	seen := map[string]bool{}
	for i := range rules {
		rules[i].Role = role
		if rules[i].ID == "" {
			rules[i].ID = newKey()[:12]
		}
		if err := rules[i].Validate(); err != nil {
			e := *err.(*Error)
			e.Field = "rules." + strconv.Itoa(i) + "." + e.Field
			return nil, &e
		}
		if seen[rules[i].ID] {
			return nil, bad("bad_rule", "rules."+strconv.Itoa(i)+".id")
		}
		seen[rules[i].ID] = true
	}
	if err := s.o.Store.SetRules(ctx, scope, rules); err != nil {
		return nil, err
	}
	if err := s.o.Store.AddAudit(ctx, AuditEntry{At: s.o.Now().UTC(), DeviceID: "scope:" + scope, Action: "rules_changed",
		Actor: a.Email, Detail: strconv.Itoa(len(rules)) + " rules"}); err != nil {
		s.o.Log.Error("requests audit write failed", "err", err)
	}
	return rules, nil
}

// Audit returns the audit log for the devices an approver may see (or one
// of them), plus rule changes in scopes they may edit.
func (s *Service) Audit(ctx context.Context, a Actor, deviceID string, scopes []string, limit int) ([]AuditEntry, error) {
	var ids []string
	if deviceID != "" {
		if !s.visible(ctx, a, deviceID) {
			return nil, ErrNotFound
		}
		ids = []string{deviceID}
	} else if s.o.Devices != nil {
		ids = append([]string{}, s.o.Devices(ctx, a)...)
		for _, sc := range scopes {
			if s.o.CanEditScope != nil && s.o.CanEditScope(ctx, a, sc) {
				ids = append(ids, "scope:"+sc)
			}
		}
	}
	list, err := s.o.Store.Audit(ctx, ids, limit)
	if err != nil {
		return nil, err
	}
	out := list[:0]
	for _, e := range list {
		if sc, ok := strings.CutPrefix(e.DeviceID, "scope:"); ok {
			if s.o.CanEditScope != nil && s.o.CanEditScope(ctx, a, sc) {
				out = append(out, e)
			}
			continue
		}
		if s.visible(ctx, a, e.DeviceID) {
			out = append(out, e)
		}
	}
	return out, nil
}

// --- notifications and quick actions ---

func (s *Service) notifyCreated(ctx context.Context, r Request) {
	if s.o.Notifier == nil || s.o.Approvers == nil {
		return
	}
	n := Notification{Request: r}
	for _, a := range s.o.Approvers(ctx, r.DeviceID, r.Approver) {
		if !a.MayDecide(r.Approver) {
			continue
		}
		n.To = append(n.To, NotifyTarget{Actor: a,
			Approve: s.ActionToken(r.Key, a.ID, true, r.ExpiresAt),
			Deny:    s.ActionToken(r.Key, a.ID, false, r.ExpiresAt)})
	}
	if len(n.To) > 0 {
		s.o.Notifier.RequestCreated(ctx, n)
	}
}

func (s *Service) notifyDecided(ctx context.Context, r Request) {
	if s.o.OnDecided != nil {
		s.o.OnDecided(ctx, r)
	}
	s.changed(r.DeviceID)
	if s.o.Notifier != nil {
		s.o.Notifier.RequestDecided(ctx, r)
	}
}

// ActionToken is a one-time token that approves (or denies) one request as
// one approver, until exp. Push notifications carry it for their buttons.
//
//	khojrq1.<key>.<actor id, base64url>.<a|d>.<exp unix>.<hmac>
func (s *Service) ActionToken(key, actorID string, approve bool, exp time.Time) string {
	d := "d"
	if approve {
		d = "a"
	}
	body := strings.Join([]string{"khojrq1", key, base64.RawURLEncoding.EncodeToString([]byte(actorID)), d, strconv.FormatInt(exp.Unix(), 10)}, ".")
	m := hmac.New(sha256.New, s.o.Secret)
	m.Write([]byte(body))
	return body + "." + base64.RawURLEncoding.EncodeToString(m.Sum(nil))
}

// UseAction carries out a quick action from a push notification. The
// token is checked, used once, and the approver is looked up again, so the
// usual role and device checks apply at the moment of use.
func (s *Service) UseAction(ctx context.Context, token string) (Request, error) {
	parts := strings.Split(token, ".")
	invalid := &Error{Status: http.StatusUnauthorized, Code: "bad_token"}
	if len(parts) != 6 || parts[0] != "khojrq1" || (parts[3] != "a" && parts[3] != "d") {
		return Request{}, invalid
	}
	body := strings.Join(parts[:5], ".")
	m := hmac.New(sha256.New, s.o.Secret)
	m.Write([]byte(body))
	sig, err := base64.RawURLEncoding.DecodeString(parts[5])
	if err != nil || !hmac.Equal(sig, m.Sum(nil)) {
		return Request{}, invalid
	}
	exp, err := strconv.ParseInt(parts[4], 10, 64)
	now := s.o.Now()
	if err != nil || now.Unix() > exp {
		return Request{}, &Error{Status: http.StatusGone, Code: "expired"}
	}
	actorID, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil || s.o.ActorByID == nil {
		return Request{}, invalid
	}
	a, ok := s.o.ActorByID(ctx, string(actorID))
	if !ok {
		return Request{}, invalid
	}
	s.mu.Lock()
	for t, until := range s.used {
		if now.After(until) {
			delete(s.used, t)
		}
	}
	if _, done := s.used[parts[5]]; done {
		s.mu.Unlock()
		return Request{}, &Error{Status: http.StatusConflict, Code: "token_used"}
	}
	s.used[parts[5]] = time.Unix(exp, 0)
	s.mu.Unlock()
	return s.Decide(ctx, a, parts[1], parts[3] == "a", ViaPush)
}
