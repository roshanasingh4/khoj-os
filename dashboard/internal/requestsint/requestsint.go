// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package requestsint mounts the shared Requests system (requests/,
// docs/contracts.md "Requests") on the parent dashboard: a child's asks
// from a linked Khoj OS computer, the guardians' inbox, automatic answers
// and the history. Every computer here is a family computer; who may see
// a request is who may see the computer (an admin, or a member of its
// group), as for the computer's policy.
package requestsint

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/roshanasingh4/khoj-os/dashboard/internal/auth"
	"github.com/roshanasingh4/khoj-os/dashboard/internal/policy"
	"github.com/roshanasingh4/khoj-os/dashboard/internal/store"
	"github.com/roshanasingh4/khoj-os/requests"
)

// Options are what the dashboard gives.
type Options struct {
	Store   store.Store
	Log     *slog.Logger
	Session func(*http.Request) (store.User, string, bool)
	Now     func() time.Time
	// Notifier sends pushes with quick actions (the notifications work);
	// nil sends none.
	Notifier requests.Notifier
	// ExtraCSS are the dashboard's stylesheets for the Requests pages
	// (the shared tokens and the Aangan look), loaded before their own.
	ExtraCSS []string
}

// Requests is the mounted system.
type Requests struct {
	S   *requests.Service
	o   Options
	api *requests.API
	ui  *requests.UI
}

// sqlDB is the dashboard's SQLite store (internal/store/sqlite).
type sqlDB interface{ SQL() *sql.DB }

const scopePrefix = "group:"

// New builds the service on the dashboard's database (in memory if the
// store is not SQL, as in some tests).
func New(ctx context.Context, o Options) (*Requests, error) {
	if o.Log == nil {
		o.Log = slog.Default()
	}
	var st requests.Store = requests.NewMemStore()
	if db, ok := o.Store.(sqlDB); ok {
		s := requests.NewSQLStore(db.SQL())
		if err := s.Migrate(ctx); err != nil {
			return nil, err
		}
		st = s
	}
	x := &Requests{o: o}
	x.S = requests.New(requests.Options{
		Store:        st,
		Now:          o.Now,
		Log:          o.Log,
		Ownership:    func(context.Context, string) string { return requests.Family },
		Exam:         x.exam,
		RuleScopes:   x.ruleScopes,
		CanSee:       x.canSee,
		Devices:      x.devices,
		CanEditScope: x.canEditScope,
		ActorByID:    x.actorByID,
		Notifier:     o.Notifier,
		Approvers:    x.approvers,
		OnDecided:    x.onDecided,
		Via:          requests.ViaDashboard,
	})
	x.api = &requests.API{S: x.S, DeviceAuth: x.deviceAuth, Session: x.session}
	x.ui = &requests.UI{S: x.S, Session: x.session, Login: "/login", Home: "/computers", Title: "Khoj dashboard",
		Scopes: x.scopes, DeviceName: x.deviceName, ExtraCSS: o.ExtraCSS}
	return x, nil
}

// Register adds the device API (/api/devices/requests/*), the guardians'
// API (/api/requests/v1/*) and the pages (/requests/*).
func (x *Requests) Register(mux *http.ServeMux) error {
	x.api.Register(mux)
	return x.ui.Register(mux)
}

// Sweep expires old requests; the dashboard runs it every minute.
func (x *Requests) Sweep(ctx context.Context) { x.S.Sweep(ctx) }

func actor(u store.User) requests.Actor {
	return requests.Actor{ID: strconv.FormatInt(u.ID, 10), Email: u.Email, Roles: []requests.Role{requests.RoleParent}, Via: requests.ViaDashboard}
}

func (x *Requests) session(r *http.Request) (requests.Actor, string, bool) {
	u, csrf, ok := x.o.Session(r)
	if !ok {
		return requests.Actor{}, "", false
	}
	return actor(u), csrf, true
}

func (x *Requests) user(ctx context.Context, a requests.Actor) (store.User, bool) {
	id, err := strconv.ParseInt(a.ID, 10, 64)
	if err != nil {
		return store.User{}, false
	}
	u, err := x.o.Store.UserByID(ctx, id)
	return u, err == nil
}

func (x *Requests) actorByID(ctx context.Context, id string) (requests.Actor, bool) {
	u, ok := x.user(ctx, requests.Actor{ID: id})
	if !ok {
		return requests.Actor{}, false
	}
	return actor(u), true
}

// deviceAuth: the computer's own token, Khoj OS computers only.
func (x *Requests) deviceAuth(r *http.Request) (requests.Device, bool) {
	scheme, tok, ok := strings.Cut(r.Header.Get("Authorization"), " ")
	tok = strings.TrimSpace(tok)
	if !ok || !strings.EqualFold(scheme, "Bearer") || tok == "" || len(tok) > 128 {
		return requests.Device{}, false
	}
	d, err := x.o.Store.DeviceByTokenHash(r.Context(), auth.HashToken(tok))
	if err != nil || d.Platform != store.PlatformKhojOS {
		return requests.Device{}, false
	}
	name := d.Nickname
	if name == "" {
		name = d.DeviceName
	}
	return requests.Device{ID: d.ID, Name: name}, true
}

// canSee is the IDOR check: an admin, or a member of the computer's group.
func (x *Requests) canSee(ctx context.Context, a requests.Actor, deviceID string) bool {
	u, ok := x.user(ctx, a)
	if !ok {
		return false
	}
	d, err := x.o.Store.OSDevice(ctx, deviceID)
	if err != nil {
		return false
	}
	if u.Role == store.RoleAdmin {
		return true
	}
	member, err := x.o.Store.IsMember(ctx, d.GroupID, u.ID)
	return err == nil && member
}

// approvers are the guardians of the computer's group, for pushes with
// answer buttons (docs/contracts.md, "Guardian notifications").
func (x *Requests) approvers(ctx context.Context, deviceID string, _ requests.Role) []requests.Actor {
	d, err := x.o.Store.OSDevice(ctx, deviceID)
	if err != nil {
		return nil
	}
	ids, err := x.o.Store.GroupMemberIDs(ctx, d.GroupID)
	if err != nil {
		return nil
	}
	out := make([]requests.Actor, 0, len(ids))
	for _, id := range ids {
		if u, err := x.o.Store.UserByID(ctx, id); err == nil {
			out = append(out, actor(u))
		}
	}
	return out
}

func (x *Requests) devices(ctx context.Context, a requests.Actor) []string {
	u, ok := x.user(ctx, a)
	if !ok {
		return []string{}
	}
	uid := u.ID
	if u.Role == store.RoleAdmin {
		uid = 0
	}
	list, err := x.o.Store.ListOSDevices(ctx, uid)
	if err != nil {
		return []string{}
	}
	out := make([]string, 0, len(list))
	for _, d := range list {
		out = append(out, d.ID)
	}
	return out
}

func (x *Requests) deviceName(ctx context.Context, id string) string {
	d, err := x.o.Store.OSDevice(ctx, id)
	if err != nil {
		return ""
	}
	if d.Nickname != "" {
		return d.Nickname
	}
	return d.DeviceName
}

// Rules belong to a family or class group: "group:<id>".
func (x *Requests) ruleScopes(ctx context.Context, deviceID string) []string {
	d, err := x.o.Store.OSDevice(ctx, deviceID)
	if err != nil {
		return nil
	}
	return []string{scopePrefix + strconv.FormatInt(d.GroupID, 10)}
}

func (x *Requests) canEditScope(ctx context.Context, a requests.Actor, scope string) bool {
	gid, err := strconv.ParseInt(strings.TrimPrefix(scope, scopePrefix), 10, 64)
	if err != nil || !strings.HasPrefix(scope, scopePrefix) {
		return false
	}
	u, ok := x.user(ctx, a)
	if !ok {
		return false
	}
	if _, err := x.o.Store.Group(ctx, gid); err != nil {
		return false
	}
	if u.Role == store.RoleAdmin {
		return true
	}
	member, err := x.o.Store.IsMember(ctx, gid, u.ID)
	return err == nil && member
}

func (x *Requests) scopes(ctx context.Context, a requests.Actor) []requests.Scope {
	u, ok := x.user(ctx, a)
	if !ok {
		return nil
	}
	uid := u.ID
	if u.Role == store.RoleAdmin {
		uid = 0
	}
	groups, err := x.o.Store.ListGroups(ctx, uid)
	if err != nil {
		return nil
	}
	out := make([]requests.Scope, 0, len(groups))
	for _, g := range groups {
		out = append(out, requests.Scope{ID: scopePrefix + strconv.FormatInt(g.ID, 10), Label: g.Name})
	}
	return out
}

// exam: the computer's policy has exam mode on.
func (x *Requests) exam(ctx context.Context, deviceID string) bool {
	d, err := x.o.Store.OSDevice(ctx, deviceID)
	if err != nil {
		return false
	}
	p, err := policy.Parse(d.Policy)
	return err == nil && p.ExamMode
}

// onDecided carries out an approved app or site in the computer's policy,
// which the computer fetches within minutes (and at once when it asks for
// the decision): the app joins allowed_apps, the site leaves blocked_sites
// (and joins allowed_sites when only those open). A conflicting save is
// retried with the fresh policy.
func (x *Requests) onDecided(ctx context.Context, r requests.Request) {
	if r.State != requests.Approved || (r.Kind != requests.AppInstall && r.Kind != requests.Site) {
		return
	}
	by := "requests"
	if r.DecidedBy != nil && r.DecidedBy.Via == requests.ViaRule {
		by = "requests (rule)"
	}
	if u, ok := x.user(ctx, requests.Actor{ID: r.DeciderID}); ok {
		by = u.Email
	}
	now := time.Now
	if x.o.Now != nil {
		now = x.o.Now
	}
	for range 3 {
		d, err := x.o.Store.OSDevice(ctx, r.DeviceID)
		if err != nil {
			x.o.Log.Warn("request: device gone", "err", err)
			return
		}
		p, err := policy.Parse(d.Policy)
		if err != nil {
			x.o.Log.Warn("request: stored policy unreadable", "err", err)
			return
		}
		if !change(&p, r) {
			return
		}
		if err := p.Validate(); err != nil {
			x.o.Log.Warn("request: policy change refused", "err", err)
			return
		}
		_, err = x.o.Store.SaveDevicePolicy(ctx, d.ID, p.Normalize().JSON(), d.Revision, by, now())
		if errors.Is(err, store.ErrConflict) {
			continue
		}
		if err != nil {
			x.o.Log.Warn("request: saving the policy failed", "err", err)
			return
		}
		_ = x.o.Store.AddAudit(ctx, store.AuditEntry{At: now(), Actor: by, Action: "os_request_policy", Detail: string(r.Kind) + " " + subject(r)})
		return
	}
}

func subject(r requests.Request) string {
	if r.Kind == requests.AppInstall {
		return r.App
	}
	return r.Domain
}

// change applies r to p and reports whether anything changed.
func change(p *policy.Policy, r requests.Request) bool {
	switch r.Kind {
	case requests.AppInstall:
		if !policy.ValidAppID(r.App) || slices.Contains(p.AllowedApps, r.App) {
			return false
		}
		p.AllowedApps = append(p.AllowedApps, r.App)
		return true
	case requests.Site:
		var changed bool
		p.BlockedSites, p.AllowedSites, changed = requests.Unblock(p.BlockedSites, p.AllowedSites, p.AllowedSitesOnly, r.Domain)
		return changed
	}
	return false
}
