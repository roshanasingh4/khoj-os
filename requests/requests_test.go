// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package requests

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"sync"
	"testing"
	"time"
)

var ist = time.FixedZone("IST", 5*3600+1800)

// Friday 25 December 2026, 18:00 IST.
var friday = time.Date(2026, 12, 25, 18, 0, 0, 0, ist)

type clock struct {
	mu sync.Mutex
	t  time.Time
}

func (c *clock) Now() time.Time { c.mu.Lock(); defer c.mu.Unlock(); return c.t }
func (c *clock) Add(d time.Duration) {
	c.mu.Lock()
	c.t = c.t.Add(d)
	c.mu.Unlock()
}

type env struct {
	s     *Service
	clk   *clock
	st    *MemStore
	exam  map[string]bool
	owner map[string]string
	notes []Notification
	mu    sync.Mutex
	// Accounts.
	mum, dad, otherParent, teacher, admin Actor
}

func (e *env) RequestCreated(_ context.Context, n Notification) {
	e.mu.Lock()
	e.notes = append(e.notes, n)
	e.mu.Unlock()
}
func (e *env) RequestDecided(context.Context, Request) {}

// newEnv: two families (home-pc is Mum and Dad's, far-pc is another
// parent's) and a school with a lab computer and a take-home one.
func newEnv(t *testing.T) *env {
	t.Helper()
	e := &env{clk: &clock{t: friday}, st: NewMemStore(), exam: map[string]bool{},
		owner: map[string]string{"home-pc": Family, "far-pc": Family, "lab-pc": Lab, "take-pc": Issued}}
	e.mum = Actor{ID: "mum", Email: "mum@example.com", Roles: []Role{RoleParent}}
	e.dad = Actor{ID: "dad", Email: "dad@example.com", Roles: []Role{RoleParent}}
	e.otherParent = Actor{ID: "op", Email: "op@example.com", Roles: []Role{RoleParent}}
	e.teacher = Actor{ID: "t1", Email: "t1@example.com", Roles: []Role{RoleTeacher}, Via: ViaSchool}
	e.admin = Actor{ID: "a1", Email: "a1@example.com", Roles: []Role{RoleSchoolAdmin}, Via: ViaSchool}
	sees := map[string][]string{"mum": {"home-pc"}, "dad": {"home-pc"}, "op": {"far-pc"}, "t1": {"lab-pc", "take-pc"}, "a1": {"lab-pc", "take-pc"}}
	scopes := map[string]string{"mum": "fam:1", "dad": "fam:1", "op": "fam:2", "a1": "school:1"}
	all := map[string]Actor{"mum": e.mum, "dad": e.dad, "op": e.otherParent, "t1": e.teacher, "a1": e.admin}
	e.s = New(Options{
		Store: e.st, Now: e.clk.Now, Location: ist, Notifier: e,
		Ownership: func(_ context.Context, id string) string { return e.owner[id] },
		Exam:      func(_ context.Context, id string) bool { return e.exam[id] },
		RuleScopes: func(_ context.Context, id string) []string {
			switch id {
			case "home-pc":
				return []string{"fam:1"}
			case "far-pc":
				return []string{"fam:2"}
			}
			return []string{"school:1"}
		},
		CanSee:       func(_ context.Context, a Actor, id string) bool { return slices.Contains(sees[a.ID], id) },
		Devices:      func(_ context.Context, a Actor) []string { return sees[a.ID] },
		CanEditScope: func(_ context.Context, a Actor, scope string) bool { return scopes[a.ID] == scope },
		Approvers: func(_ context.Context, id string, role Role) []Actor {
			var out []Actor
			for k, a := range all {
				if slices.Contains(sees[k], id) {
					out = append(out, a)
				}
			}
			return out
		},
		ActorByID: func(_ context.Context, id string) (Actor, bool) { a, ok := all[id]; return a, ok },
	})
	return e
}

var seq int

func ask(kind Kind, ownership string) Ask {
	seq++
	a := Ask{ID: fmt.Sprintf("req%08d", seq), Kind: kind, Context: Context{Ownership: ownership}}
	switch kind {
	case MoreTime:
		a.Minutes = 30
	case ExtraHours:
		a.Minutes, a.Date = 60, "2026-12-26"
	case AppInstall:
		a.App, a.AppName, a.AppTags = "org.kde.kbruch", "KBruch", []string{"maths", "learning"}
	case Site:
		a.Domain = "www.KhanAcademy.org"
	}
	return a
}

func (e *env) create(t *testing.T, dev string, a Ask) Request {
	t.Helper()
	r, created, err := e.s.Create(context.Background(), Device{ID: dev}, a)
	if err != nil {
		t.Fatalf("create %s on %s: %v", a.Kind, dev, err)
	}
	if !created {
		t.Fatalf("create %s on %s: not new", a.Kind, dev)
	}
	return r
}

func code(err error) string {
	var e *Error
	if errors.As(err, &e) {
		return e.Code
	}
	if err == nil {
		return ""
	}
	return err.Error()
}

func TestRoutingPerMode(t *testing.T) {
	cases := []struct {
		kind Kind
		ctx  Context
		want Role
	}{
		{MoreTime, Context{Ownership: Family}, RoleParent},
		{AppInstall, Context{Ownership: Family}, RoleParent},
		{Site, Context{Ownership: Family}, RoleParent},
		{ExtraHours, Context{Ownership: Family, SchoolHours: true}, RoleParent},
		{MoreTime, Context{Ownership: Lab}, RoleTeacher},
		{Site, Context{Ownership: Lab}, RoleTeacher},
		{ExtraHours, Context{Ownership: Lab}, RoleTeacher},
		{AppInstall, Context{Ownership: Lab}, RoleSchoolAdmin},
		{AppInstall, Context{Ownership: Issued}, RoleSchoolAdmin},
		{AppInstall, Context{Ownership: Issued, SchoolHours: true}, RoleSchoolAdmin},
		{MoreTime, Context{Ownership: Issued, SchoolHours: true}, RoleTeacher},
		{Site, Context{Ownership: Issued, SchoolHours: true}, RoleTeacher},
		{MoreTime, Context{Ownership: Issued}, RoleParent},
		{ExtraHours, Context{Ownership: Issued}, RoleParent},
		{Site, Context{Ownership: Issued}, RoleTeacher},
	}
	for _, c := range cases {
		got, err := Route(c.kind, c.ctx)
		if err != nil || got != c.want {
			t.Errorf("Route(%s, %+v) = %s, %v; want %s", c.kind, c.ctx, got, err, c.want)
		}
	}
	for _, o := range []string{Family, Lab, Issued} {
		for _, k := range Kinds {
			if _, err := Route(k, Context{Ownership: o, Exam: true}); !errors.Is(err, ErrExamMode) {
				t.Errorf("exam: Route(%s, %s) = %v; want exam_mode", k, o, err)
			}
		}
	}
	if _, err := Route(MoreTime, Context{Ownership: "cafe"}); err == nil {
		t.Error("unknown ownership routed")
	}
}

func TestServerKnowsTheMode(t *testing.T) {
	e := newEnv(t)
	// A lab computer claiming to be a family computer still goes to school.
	r := e.create(t, "lab-pc", ask(AppInstall, Family))
	if r.Approver != RoleSchoolAdmin || r.Context.Ownership != Lab {
		t.Fatalf("approver %s, ownership %s", r.Approver, r.Context.Ownership)
	}
}

func TestValidation(t *testing.T) {
	e := newEnv(t)
	bads := map[string]func(*Ask){
		"bad_minutes": func(a *Ask) { a.Kind, a.Minutes = MoreTime, 45 },
		"bad_domain":  func(a *Ask) { a.Kind, a.Domain = Site, "https://example.com/secret?x=1" },
		"bad_reason":  func(a *Ask) { a.Kind, a.Minutes, a.Date, a.Reason = ExtraHours, 60, "2026-12-26", "<script>" },
		"bad_date":    func(a *Ask) { a.Kind, a.Minutes, a.Date = ExtraHours, 60, "2026-12-24" },
		"bad_app":     func(a *Ask) { a.Kind, a.App = AppInstall, "../../etc" },
		"bad_kind":    func(a *Ask) { a.Kind = "pocket_money" },
		"bad_request": func(a *Ask) { a.Kind, a.Minutes, a.Domain = MoreTime, 30, "example.com" },
	}
	for want, f := range bads {
		a := Ask{ID: "validation" + want, Context: Context{Ownership: Family}}
		f(&a)
		if _, _, err := e.s.Create(context.Background(), Device{ID: "home-pc"}, a); code(err) != want {
			t.Errorf("%s: got %v", want, err)
		}
	}
	long := ask(ExtraHours, Family)
	long.Reason = "a very long reason that goes on and on and on and on and on and on and on and on and on"
	if _, _, err := e.s.Create(context.Background(), Device{ID: "home-pc"}, long); code(err) != "bad_reason" {
		t.Errorf("long reason: %v", err)
	}
	// Only the domain is kept, lower-case, without www.
	r := e.create(t, "home-pc", ask(Site, Family))
	if r.Domain != "khanacademy.org" {
		t.Errorf("domain %q", r.Domain)
	}
	for _, d := range []string{"192.168.1.1", "localhost", "example.com:8080", "ex ample.com", "user@example.com", "a..b.com"} {
		if _, ok := NormalizeDomain(d); ok {
			t.Errorf("NormalizeDomain(%q) accepted", d)
		}
	}
}

func TestRateLimitsAndDedupe(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	first := e.create(t, "home-pc", ask(MoreTime, Family))
	// The same thing asked again while open: the same request.
	again, created, err := e.s.Create(ctx, Device{ID: "home-pc"}, ask(MoreTime, Family))
	if err != nil || created || again.Key != first.Key {
		t.Fatalf("dedupe: %v %v %v", created, err, again.Key == first.Key)
	}
	// A retry with the same id: the same request, also after it is decided.
	retry := first.Ask
	if r, created, err := e.s.Create(ctx, Device{ID: "home-pc"}, retry); err != nil || created || r.Key != first.Key {
		t.Fatalf("retry: %v %v", created, err)
	}
	for i := 0; i < 2; i++ {
		e.clk.Add(time.Minute)
		if _, err := e.s.Cancel(ctx, "home-pc", e.latest(t, "home-pc").ID); err != nil {
			t.Fatal(err)
		}
		e.create(t, "home-pc", ask(MoreTime, Family))
	}
	_, _, err = e.s.Create(ctx, Device{ID: "home-pc"}, ask(Site, Family))
	if err != nil {
		t.Fatalf("other kinds are counted apart: %v", err)
	}
	if _, err := e.s.Cancel(ctx, "home-pc", e.latestKind(t, "home-pc", MoreTime).ID); err != nil {
		t.Fatal(err)
	}
	_, _, err = e.s.Create(ctx, Device{ID: "home-pc"}, ask(MoreTime, Family))
	var re *Error
	if !errors.As(err, &re) || re.Code != "rate_limited" || re.Status != http.StatusTooManyRequests || re.RetryAfter <= 0 {
		t.Fatalf("4th more time in an hour: %v", err)
	}
	// Another computer has its own limit.
	e.create(t, "far-pc", ask(MoreTime, Family))
	// An hour later it may ask again.
	e.clk.Add(time.Hour)
	e.create(t, "home-pc", ask(MoreTime, Family))
}

func (e *env) latest(t *testing.T, dev string) Request {
	t.Helper()
	l, err := e.s.DeviceRequests(context.Background(), dev, nil)
	if err != nil || len(l) == 0 {
		t.Fatalf("no requests on %s: %v", dev, err)
	}
	return l[0]
}

func (e *env) latestKind(t *testing.T, dev string, k Kind) Request {
	t.Helper()
	l, _ := e.s.DeviceRequests(context.Background(), dev, nil)
	for _, r := range l {
		if r.Kind == k {
			return r
		}
	}
	t.Fatalf("no %s on %s", k, dev)
	return Request{}
}

func TestExpiry(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	r := e.create(t, "home-pc", ask(MoreTime, Family))
	if want := friday.Add(15 * time.Minute); !r.ExpiresAt.Equal(want) {
		t.Fatalf("expires %v, want %v", r.ExpiresAt, want)
	}
	// Extra hours expire at the end of their day at the latest.
	x := ask(ExtraHours, Family)
	x.Date = "2026-12-25"
	xr := e.create(t, "home-pc", x)
	if want := time.Date(2026, 12, 26, 0, 0, 0, 0, ist); !xr.ExpiresAt.Equal(want) {
		t.Fatalf("extra hours expire %v, want %v", xr.ExpiresAt, want)
	}
	e.clk.Add(16 * time.Minute)
	if _, err := e.s.Decide(ctx, e.mum, r.Key, true, ""); code(err) != "expired" {
		t.Fatalf("decide after expiry: %v", err)
	}
	got, _ := e.s.DeviceRequests(ctx, "home-pc", []string{r.ID})
	if len(got) != 1 || got[0].State != Expired {
		t.Fatalf("state %v", got)
	}
	// An expired request no longer blocks asking again.
	e.create(t, "home-pc", ask(MoreTime, Family))
	e.s.Sweep(ctx)
	audit, _ := e.s.Audit(ctx, e.mum, "home-pc", nil, 50)
	if !slices.ContainsFunc(audit, func(a AuditEntry) bool { return a.Action == "expired" && a.RequestKey == r.Key }) {
		t.Fatal("no expired audit entry")
	}
}

func TestExamModeBlocksRequests(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	// The computer says exam.
	a := ask(MoreTime, Family)
	a.Context.Exam = true
	if _, _, err := e.s.Create(ctx, Device{ID: "home-pc"}, a); !errors.Is(err, ErrExamMode) {
		t.Fatalf("computer in exam mode: %v", err)
	}
	// The server says exam, whatever the computer claims.
	e.exam["lab-pc"] = true
	for _, k := range Kinds {
		if _, _, err := e.s.Create(ctx, Device{ID: "lab-pc"}, ask(k, Lab)); !errors.Is(err, ErrExamMode) {
			t.Fatalf("%s in the school's exam: %v", k, err)
		}
	}
	audit, _ := e.s.Audit(ctx, e.admin, "lab-pc", nil, 50)
	if len(audit) == 0 || audit[0].Action != "refused" || audit[0].Detail != "exam_mode" {
		t.Fatalf("audit %+v", audit)
	}
}

func TestAuthorizationAndIDOR(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	home := e.create(t, "home-pc", ask(MoreTime, Family))

	// Another family's parent: the request does not exist for them.
	if _, err := e.s.Decide(ctx, e.otherParent, home.Key, true, ""); !errors.Is(err, ErrNotFound) {
		t.Fatalf("other parent decides: %v", err)
	}
	if _, err := e.s.Get(ctx, e.otherParent, home.Key); !errors.Is(err, ErrNotFound) {
		t.Fatalf("other parent reads: %v", err)
	}
	if l, _ := e.s.Inbox(ctx, e.otherParent, nil, 100); len(l) != 0 {
		t.Fatalf("other parent's inbox has %d", len(l))
	}
	if _, err := e.s.Audit(ctx, e.otherParent, "home-pc", nil, 10); !errors.Is(err, ErrNotFound) {
		t.Fatalf("other parent's audit: %v", err)
	}
	// School staff never decide a family's request.
	if _, err := e.s.Decide(ctx, e.admin, home.Key, true, ""); !errors.Is(err, ErrNotFound) {
		t.Fatalf("admin decides a family's: %v", err)
	}
	// Mum decides; Dad then finds it decided.
	if err := e.s.SetApproverName(ctx, e.mum, "Mummy"); err != nil {
		t.Fatal(err)
	}
	r, err := e.s.Decide(ctx, e.mum, home.Key, true, "")
	if err != nil || r.State != Approved || r.DecidedBy.Name != "Mummy" || r.DecidedBy.Role != RoleParent {
		t.Fatalf("mum approves: %v %+v", err, r.DecidedBy)
	}
	if _, err := e.s.Decide(ctx, e.dad, home.Key, false, ""); !errors.Is(err, ErrAlreadyDecided) {
		t.Fatalf("dad after mum: %v", err)
	}
	// The account id never reaches the computer.
	d := r.Device()
	if d.DecidedBy == nil || d.DecidedBy.Name != "Mummy" {
		t.Fatalf("device view %+v", d)
	}

	// School lab install: the teacher can't approve; the admin can.
	inst := e.create(t, "lab-pc", ask(AppInstall, Lab))
	if _, err := e.s.Decide(ctx, e.teacher, inst.Key, true, ""); !errors.Is(err, ErrNotYours) {
		t.Fatalf("teacher approves an install: %v", err)
	}
	items, _ := e.s.Inbox(ctx, e.teacher, []State{Pending}, 50)
	if len(items) != 1 || e.teacher.MayDecide(items[0].Approver) {
		t.Fatalf("teacher's inbox: %+v", items)
	}
	r, err = e.s.Decide(ctx, e.admin, inst.Key, true, "")
	if err != nil || r.State != Approved || r.DecidedBy.Role != RoleSchoolAdmin {
		t.Fatalf("admin approves: %v", err)
	}
	// The teacher decides lab time; the admin's answer to a teacher's
	// request says "your school".
	more := e.create(t, "lab-pc", ask(MoreTime, Lab))
	if r, err := e.s.Decide(ctx, e.teacher, more.Key, false, ""); err != nil || r.DecidedBy.Role != RoleTeacher {
		t.Fatalf("teacher denies more time: %v", err)
	}
	site := e.create(t, "lab-pc", ask(Site, Lab))
	if r, err := e.s.Decide(ctx, e.admin, site.Key, true, ""); err != nil || r.DecidedBy.Role != RoleSchoolAdmin {
		t.Fatalf("admin approves a teacher's request: %v", err)
	}
	// A parent never decides a school-routed request on a take-home computer.
	e.owner["take-pc"] = Issued
	ta := ask(Site, Issued)
	tr := e.create(t, "take-pc", ta)
	if tr.Approver != RoleTeacher {
		t.Fatalf("take-home site at home goes to %s", tr.Approver)
	}

	// The device's own endpoints are scoped to the device.
	if _, err := e.s.Cancel(ctx, "far-pc", home.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("another computer cancels: %v", err)
	}
	if _, err := e.s.Applied(ctx, "far-pc", home.ID, AppliedDone, ""); !errors.Is(err, ErrNotFound) {
		t.Fatalf("another computer reports applied: %v", err)
	}
	if _, err := e.s.DecidedOnComputer(ctx, "far-pc", home.ID, Approved, RoleParent, time.Time{}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("another computer decides: %v", err)
	}
	// Rules: only one's own scope, and teachers keep none.
	if _, err := e.s.SaveRules(ctx, e.otherParent, "fam:1", nil); !errors.Is(err, ErrNotFound) {
		t.Fatalf("other parent edits rules: %v", err)
	}
	if _, err := e.s.Rules(ctx, e.teacher, "school:1"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("teacher reads rules: %v", err)
	}
}

func TestDecidedOnComputer(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	inst := e.create(t, "lab-pc", ask(AppInstall, Lab))
	// The lab in-charge's PIN is not enough for an install.
	if _, err := e.s.DecidedOnComputer(ctx, "lab-pc", inst.ID, Approved, RoleTeacher, time.Time{}); !errors.Is(err, ErrNotYours) {
		t.Fatalf("lab PIN approves an install: %v", err)
	}
	r, err := e.s.DecidedOnComputer(ctx, "lab-pc", inst.ID, Approved, RoleSchoolAdmin, friday.Add(-time.Minute))
	if err != nil || r.State != Approved || r.DecidedBy.Via != ViaComputer {
		t.Fatalf("admin credentials on the computer: %v", err)
	}
	if _, err := e.s.Decide(ctx, e.admin, inst.Key, false, ""); !errors.Is(err, ErrAlreadyDecided) {
		t.Fatalf("after the computer decided: %v", err)
	}
	// Applied is reported once.
	if r, err := e.s.Applied(ctx, "lab-pc", inst.ID, AppliedDone, ""); err != nil || r.Applied != AppliedDone {
		t.Fatalf("applied: %v", err)
	}
	if _, err := e.s.Applied(ctx, "lab-pc", inst.ID, AppliedFailed, "x"); err != nil {
		t.Fatalf("applied again: %v", err)
	}
	if r, _ := e.s.Store().ByKey(ctx, inst.Key); r.Applied != AppliedDone {
		t.Fatalf("second report changed it: %s", r.Applied)
	}
}

func TestAutoApproveRules(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	rules := []Rule{
		{Effect: EffectApprove, Kinds: []Kind{MoreTime, ExtraHours}, MaxMinutes: 30, Days: []string{"sat", "sun"}, Label: "Weekends"},
		{Effect: EffectApprove, Kinds: []Kind{AppInstall}, AppTags: []string{"learning"}, Label: "Learning apps"},
		{Effect: EffectApprove, Kinds: []Kind{Site}, Domains: []string{"*.wikipedia.org"}, Label: "Wikipedia"},
		{Effect: EffectDeny, From: "2027-03-01", To: "2027-03-07", Label: "Exam week"},
	}
	saved, err := e.s.SaveRules(ctx, e.mum, "fam:1", rules)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range saved {
		if r.Role != RoleParent || r.ID == "" {
			t.Fatalf("saved %+v", r)
		}
	}
	// Friday: the weekend rule does not apply.
	if r := e.create(t, "home-pc", ask(MoreTime, Family)); r.State != Pending {
		t.Fatalf("friday more time: %s", r.State)
	}
	// Extra 30 minutes for Saturday: approved by the rule (the day asked for counts).
	x := ask(ExtraHours, Family)
	x.Minutes = 30
	if r := e.create(t, "home-pc", x); r.State != Approved || r.DecidedBy.Via != ViaRule || r.DecidedBy.Rule != "Weekends" {
		t.Fatalf("saturday 30: %s %+v", r.State, r.DecidedBy)
	}
	// 60 minutes is over the rule's limit.
	x = ask(ExtraHours, Family)
	x.Date = "2026-12-27"
	if r := e.create(t, "home-pc", x); r.State != Pending {
		t.Fatalf("sunday 60: %s", r.State)
	}
	// A learning app: approved. A game: waits for a parent.
	if r := e.create(t, "home-pc", ask(AppInstall, Family)); r.State != Approved {
		t.Fatalf("learning app: %s", r.State)
	}
	g := ask(AppInstall, Family)
	g.App, g.AppTags = "org.example.Game", []string{"games"}
	if r := e.create(t, "home-pc", g); r.State != Pending {
		t.Fatalf("game: %s", r.State)
	}
	s := ask(Site, Family)
	s.Domain = "hi.wikipedia.org"
	if r := e.create(t, "home-pc", s); r.State != Approved {
		t.Fatalf("wikipedia: %s", r.State)
	}
	// Exam week: the deny rule beats the others.
	e.clk.Add(time.Date(2027, 3, 6, 10, 0, 0, 0, ist).Sub(friday)) // a Saturday in exam week
	m := ask(MoreTime, Family)
	m.Minutes = 15
	if r := e.create(t, "home-pc", m); r.State != Denied || r.DecidedBy.Rule != "Exam week" {
		t.Fatalf("exam week: %s %+v", r.State, r.DecidedBy)
	}
	// A parent's rules never decide for the school.
	if r := e.create(t, "lab-pc", ask(AppInstall, Lab)); r.State != Pending {
		t.Fatalf("family rule decided a school request: %s", r.State)
	}
	// Approve rules must be narrow.
	for _, bad := range []Rule{
		{Effect: EffectApprove},
		{Effect: EffectApprove, Kinds: []Kind{MoreTime}},
		{Effect: EffectApprove, Kinds: []Kind{AppInstall}},
		{Effect: EffectApprove, Kinds: []Kind{Site}},
		{Effect: EffectApprove, Kinds: []Kind{MoreTime}, MaxMinutes: 500},
		{Effect: EffectDeny, Days: []string{"someday"}},
		{Effect: EffectDeny, From: "2027-03-07", To: "2027-03-01"},
	} {
		if _, err := e.s.SaveRules(ctx, e.mum, "fam:1", []Rule{bad}); code(err) != "bad_rule" {
			t.Errorf("rule %+v saved: %v", bad, err)
		}
	}
	too := make([]Rule, MaxRules+1)
	for i := range too {
		too[i] = Rule{Effect: EffectDeny}
	}
	if _, err := e.s.SaveRules(ctx, e.mum, "fam:1", too); code(err) != "too_many_rules" {
		t.Errorf("too many rules: %v", err)
	}
	// A school admin's rule covers the teacher's requests too.
	if _, err := e.s.SaveRules(ctx, e.admin, "school:1", []Rule{{Effect: EffectApprove, Kinds: []Kind{MoreTime}, MaxMinutes: 15}}); err != nil {
		t.Fatal(err)
	}
	if r := e.create(t, "lab-pc", m); r.State != Approved {
		t.Fatalf("school rule: %s", r.State)
	}
}

func TestQuickActions(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	r := e.create(t, "home-pc", ask(MoreTime, Family))
	e.mu.Lock()
	if len(e.notes) != 1 || len(e.notes[0].To) != 2 {
		t.Fatalf("notifications %+v", e.notes)
	}
	var mumTok, opTok string
	for _, to := range e.notes[0].To {
		if to.Actor.ID == "mum" {
			mumTok = to.Approve
		}
	}
	e.mu.Unlock()
	// A token for another request or forged: refused.
	opTok = e.s.ActionToken(r.Key, "op", true, r.ExpiresAt)
	if _, err := e.s.UseAction(ctx, opTok); !errors.Is(err, ErrNotFound) {
		t.Fatalf("other parent's token: %v", err)
	}
	if _, err := e.s.UseAction(ctx, mumTok[:len(mumTok)-2]+"xx"); code(err) != "bad_token" {
		t.Fatalf("forged: %v", err)
	}
	got, err := e.s.UseAction(ctx, mumTok)
	if err != nil || got.State != Approved || got.DecidedBy.Via != ViaPush {
		t.Fatalf("push approve: %v", err)
	}
	if _, err := e.s.UseAction(ctx, mumTok); code(err) != "token_used" {
		t.Fatalf("used twice: %v", err)
	}
	r2 := e.create(t, "home-pc", ask(Site, Family))
	tok := e.s.ActionToken(r2.Key, "mum", false, r2.ExpiresAt)
	e.clk.Add(2 * time.Hour)
	if _, err := e.s.UseAction(ctx, tok); code(err) != "expired" {
		t.Fatalf("expired token: %v", err)
	}
}

func TestLongPollWakes(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	r := e.create(t, "home-pc", ask(MoreTime, Family))
	done := make(chan time.Duration)
	go func() {
		start := time.Now()
		e.s.Wait(ctx, "home-pc", 10*time.Second)
		done <- time.Since(start)
	}()
	time.Sleep(50 * time.Millisecond)
	if _, err := e.s.Decide(ctx, e.mum, r.Key, true, ""); err != nil {
		t.Fatal(err)
	}
	select {
	case d := <-done:
		if d > 2*time.Second {
			t.Fatalf("woke after %v", d)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the long poll did not wake")
	}
}

func TestEvaluateOrder(t *testing.T) {
	q := &Request{Ask: Ask{Kind: MoreTime, Minutes: 15}, Approver: RoleParent}
	rules := []Rule{
		{ID: "a", Effect: EffectApprove, Role: RoleParent, MaxMinutes: 30},
		{ID: "d", Effect: EffectDeny, Role: RoleParent},
	}
	if r, ok := Evaluate(rules, q, friday); !ok || r.ID != "d" {
		t.Fatalf("deny must win: %+v", r)
	}
	if !SiteMatches("*.example.org", "example.org") || !SiteMatches("*.example.org", "a.example.org") || SiteMatches("*.example.org", "badexample.org") {
		t.Fatal("SiteMatches")
	}
}
