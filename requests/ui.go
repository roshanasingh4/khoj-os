// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package requests

import (
	"context"
	"crypto/subtle"
	"embed"
	"errors"
	"fmt"
	"html/template"
	"io/fs"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/roshanasingh4/khoj-os/i18n"
)

//go:embed i18n/*.json
var catalogFS embed.FS

//go:embed ui/templates/*.html
var templateFS embed.FS

//go:embed ui/static/*
var staticFS embed.FS

// Catalogs returns the shared catalogs (the same files the computer's
// screens load from /requests/i18n/).
func Catalogs() (*i18n.Bundle, error) { return i18n.Load(catalogFS, "i18n", i18n.Options{}) }

// Scope is a rule set an approver may edit, with its name ("Home", "Lab 2").
type Scope struct {
	ID    string
	Label string
}

// UI is the approver's pages: the request inbox, the auto-approve rule
// editor and the audit log. It is plain HTML with forms (no scripts), on
// the host's session, and styled only by tokens (--k-* custom properties
// with fallbacks), so the dashboards can restyle it when their redesign
// lands. Routes under Prefix (default /requests):
//
//	GET  Prefix                  the inbox
//	POST Prefix/{key}/decide     form: decision=approve|deny
//	GET  Prefix/rules?scope=     the rule editor; POST adds or removes a rule
//	GET  Prefix/audit            the audit log
//	POST Prefix/name             form: name (what the children call you)
//	GET  Prefix/static/...       the stylesheet
type UI struct {
	S       *Service
	Prefix  string
	Session func(*http.Request) (a Actor, csrf string, ok bool)
	// Login is where to send a signed-out visitor (next= is added).
	Login string
	// Scopes lists the rule sets the approver may edit.
	Scopes func(ctx context.Context, a Actor) []Scope
	// DeviceName names a device for the approver ("Asha's computer").
	DeviceName func(ctx context.Context, deviceID string) string
	// Lang picks the page language (default: the khoj_lang cookie, then
	// Accept-Language).
	Lang func(*http.Request) string
	// ExtraCSS are the host's own stylesheets, loaded first.
	ExtraCSS []string
	// Home is the host's home page, for the back link.
	Home string
	// Title is the host's name in the header ("Khoj dashboard").
	Title string

	bundle *i18n.Bundle
	tmpl   *template.Template
}

// Register adds the pages to mux.
func (u *UI) Register(mux *http.ServeMux) error {
	if u.Prefix == "" {
		u.Prefix = "/requests"
	}
	if u.Login == "" {
		u.Login = "/login"
	}
	b, err := Catalogs()
	if err != nil {
		return err
	}
	u.bundle = b
	t, err := template.ParseFS(templateFS, "ui/templates/*.html")
	if err != nil {
		return err
	}
	u.tmpl = t
	static, _ := fs.Sub(staticFS, "ui/static")
	files := http.FileServerFS(static)
	p := u.Prefix
	mux.Handle("GET "+p+"/static/", http.StripPrefix(p+"/static/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "public, max-age=300")
		files.ServeHTTP(w, r)
	})))
	mux.HandleFunc("GET "+p, u.page(u.inbox))
	mux.HandleFunc("POST "+p+"/{key}/decide", u.page(u.decide))
	mux.HandleFunc("GET "+p+"/rules", u.page(u.rules))
	mux.HandleFunc("POST "+p+"/rules", u.page(u.rulesPost))
	mux.HandleFunc("GET "+p+"/audit", u.page(u.auditPage))
	mux.HandleFunc("POST "+p+"/name", u.page(u.namePost))
	return nil
}

type uiReq struct {
	a    Actor
	csrf string
	loc  *i18n.Localizer
	lang string
}

func (u *UI) page(fn func(http.ResponseWriter, *http.Request, *uiReq)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		a, csrf, ok := u.Session(r)
		if !ok {
			next := u.Prefix
			if r.Method == http.MethodGet {
				next = r.URL.RequestURI()
			}
			http.Redirect(w, r, u.Login+"?next="+url.QueryEscape(next), http.StatusSeeOther)
			return
		}
		lang := ""
		if u.Lang != nil {
			lang = u.Lang(r)
		} else {
			saved := ""
			if c, err := r.Cookie("khoj_lang"); err == nil {
				saved = c.Value
			}
			lang = i18n.Negotiate(r.Header.Get("Accept-Language"), saved)
		}
		q := &uiReq{a: a, csrf: csrf, loc: u.bundle.For(lang), lang: lang}
		if r.Method == http.MethodPost {
			r.Body = http.MaxBytesReader(w, r.Body, MaxBody)
			if r.ParseForm() != nil || subtle.ConstantTimeCompare([]byte(r.PostFormValue("csrf")), []byte(csrf)) != 1 {
				http.Error(w, "forbidden", http.StatusForbidden)
				return
			}
		}
		fn(w, r, q)
	}
}

// view is what the templates get.
type view struct {
	loc      *i18n.Localizer
	Lang     string
	CSRF     string
	Prefix   string
	Home     string
	Title    string
	ExtraCSS []string
	Page     string
	Flash    string
	FlashBad bool

	Pending []item
	Recent  []item
	Name    string

	Scopes []Scope
	Scope  Scope
	Rules  []ruleView
	Days   []string
	Months []option
	MDays  []int
	Years  []int
	TodayD int
	TodayM int
	Audit  []auditView
}

type option struct {
	Value int
	Label string
}

type item struct {
	Key       string
	Kind      Kind
	What      string
	Detail    string
	Device    string
	Asked     string
	Expires   string
	State     State
	Outcome   string
	Applied   string // "Done on the computer.", on its own line
	MayDecide bool
	WhoCan    string
}

type ruleView struct {
	ID      string
	Summary string
	Deny    bool
}

type auditView struct {
	At     string
	Device string
	What   string
	Actor  string
	Detail string
}

func (u *UI) view(q *uiReq, page string) *view {
	return &view{
		loc:  q.loc,
		Lang: q.loc.Locale(), CSRF: q.csrf, Prefix: u.Prefix, Home: u.Home, Title: u.Title, ExtraCSS: u.ExtraCSS, Page: page,
		Days: DayKeys,
	}
}

// dateFields fills in the day, month and year choices of the rules form,
// so dates read the local way (26 Dec 2026, 26 दिस॰ 2026) in every browser.
func (u *UI) dateFields(v *view, q *uiReq) {
	for d := 1; d <= 31; d++ {
		v.MDays = append(v.MDays, d)
	}
	for m := 1; m <= 12; m++ {
		v.Months = append(v.Months, option{m, q.loc.T(fmt.Sprintf("month.%d", m))})
	}
	now := u.S.o.Now().In(u.S.o.Location)
	v.Years = []int{now.Year(), now.Year() + 1}
	v.TodayD, v.TodayM = now.Day(), int(now.Month())
}

// T translates key with name, value pairs: {{.T "inbox.title" "n" 3}}.
func (v *view) T(key string, kv ...any) string {
	args := i18n.Args{}
	for i := 0; i+1 < len(kv); i += 2 {
		if s, ok := kv[i].(string); ok {
			args[s] = kv[i+1]
		}
	}
	return v.loc.T(key, args)
}

func (u *UI) render(w http.ResponseWriter, status int, name string, v *view) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	if err := u.tmpl.ExecuteTemplate(w, name, v); err != nil {
		u.S.o.Log.Error("requests page failed", "page", name, "err", err)
	}
}

// deviceLabel is how a computer is named on the page. A family computer's
// name in the dashboard is the child's ("Asha"), so it reads "Asha's
// computer" / "Asha का कंप्यूटर"; a school's ("Lab 2, PC 7") is shown as is.
func (u *UI) deviceLabel(ctx context.Context, q *uiReq, id string, o string) string {
	n := u.deviceName(ctx, id)
	if o == Family && n != id {
		return q.loc.T("inbox.device.child", i18n.Args{"name": n})
	}
	return n
}

func (u *UI) deviceName(ctx context.Context, id string) string {
	if u.DeviceName != nil {
		if n := u.DeviceName(ctx, id); n != "" {
			return n
		}
	}
	return id
}

func (u *UI) when(q *uiReq, t time.Time) string {
	l := t.In(u.S.o.Location)
	now := u.S.o.Now().In(u.S.o.Location)
	hm := clockText(q.loc, l)
	if l.Format(time.DateOnly) == now.Format(time.DateOnly) {
		return q.loc.T("inbox.today", i18n.Args{"time": hm})
	}
	return q.loc.T("inbox.on", i18n.Args{"date": u.date(q, l), "time": hm})
}

// clockText is a time of day the one way the locale writes it (2:31 pm).
func clockText(loc *i18n.Localizer, t time.Time) string {
	ap := "time.am"
	if t.Hour() >= 12 {
		ap = "time.pm"
	}
	h := t.Hour() % 12
	if h == 0 {
		h = 12
	}
	return loc.T("time.clock", i18n.Args{"h": strconv.Itoa(h), "m": fmt.Sprintf("%02d", t.Minute()), "ap": loc.T(ap)})
}

// longDate is an ISO date with its year, in the page's language (1 Mar 2027).
func longDate(loc *i18n.Localizer, iso string) string {
	d, err := time.Parse(time.DateOnly, iso)
	if err != nil {
		return iso
	}
	return loc.T("date.long", i18n.Args{"day": strconv.Itoa(d.Day()), "month": loc.T(fmt.Sprintf("month.%d", int(d.Month()))), "year": strconv.Itoa(d.Year())})
}

// date is a day and month in the page's language ("26 Dec", "26 दिस॰").
func (u *UI) date(q *uiReq, t time.Time) string {
	return q.loc.T("inbox.date", i18n.Args{"day": strconv.Itoa(t.Day()), "month": q.loc.T(fmt.Sprintf("month.%d", int(t.Month())))})
}

func (u *UI) item(ctx context.Context, q *uiReq, r Request) item {
	it := item{Key: r.Key, Kind: r.Kind, Device: u.deviceLabel(ctx, q, r.DeviceID, r.Context.Ownership), Asked: u.when(q, r.CreatedAt), State: r.State,
		MayDecide: r.State == Pending && q.a.MayDecide(r.Approver)}
	switch r.Kind {
	case MoreTime:
		it.What = q.loc.T("inbox.what.more_time", i18n.Args{"minutes": r.Minutes})
	case ExtraHours:
		date := r.Date
		if d, err := time.Parse(time.DateOnly, r.Date); err == nil {
			date = q.loc.T("day."+dayKey(d)) + " " + u.date(q, d)
		}
		it.What = q.loc.T("inbox.what.extra_hours", i18n.Args{"minutes": r.Minutes, "date": date})
		if r.Reason != "" {
			it.Detail = q.loc.T("inbox.reason", i18n.Args{"reason": r.Reason})
		}
	case AppInstall:
		name := r.AppName
		if name == "" {
			name = r.App
		}
		it.What = q.loc.T("inbox.what.app_install", i18n.Args{"app": name})
		if slices.Contains(r.AppTags, "learning") {
			it.Detail = q.loc.T("inbox.tag.learning")
		}
	case Site:
		it.What = q.loc.T("inbox.what.site", i18n.Args{"domain": r.Domain})
	}
	if r.State == Pending {
		it.Expires = q.loc.T("inbox.expires", i18n.Args{"time": u.when(q, r.ExpiresAt)})
		if !it.MayDecide {
			it.WhoCan = q.loc.T("inbox.who." + string(r.Approver))
		}
	} else {
		it.Outcome = u.outcome(q, r)
		if r.State == Approved && r.Applied == AppliedDone {
			it.Applied = q.loc.T("inbox.applied."+string(r.Kind), i18n.Args{"minutes": r.Minutes})
		}
	}
	return it
}

func (u *UI) outcome(q *uiReq, r Request) string {
	switch r.State {
	case Approved, Denied:
		by := ""
		if r.DecidedBy != nil {
			switch {
			case r.DecidedBy.Via == ViaRule:
				by = q.loc.T("inbox.by.rule", i18n.Args{"rule": r.DecidedBy.Rule})
			case r.DecidedBy.Via == ViaComputer:
				by = q.loc.T("inbox.by.computer")
			case r.DecidedBy.Name != "":
				by = r.DecidedBy.Name
			default:
				by = q.loc.T("inbox.by." + string(r.DecidedBy.Role))
			}
		}
		key := "inbox.state.approved"
		if r.State == Denied {
			key = "inbox.state.denied"
		}
		return q.loc.T(key, i18n.Args{"by": by})
	}
	return q.loc.T("inbox.state." + string(r.State))
}

func (u *UI) inbox(w http.ResponseWriter, r *http.Request, q *uiReq) {
	ctx := r.Context()
	v := u.view(q, "inbox")
	list, err := u.S.Inbox(ctx, q.a, nil, 100)
	if err != nil {
		http.Error(w, "error", http.StatusInternalServerError)
		return
	}
	for _, x := range list {
		if x.State == Pending {
			v.Pending = append(v.Pending, u.item(ctx, q, x))
		} else if len(v.Recent) < 30 {
			v.Recent = append(v.Recent, u.item(ctx, q, x))
		}
	}
	v.Name, _ = u.S.ApproverName(ctx, q.a)
	if k := r.URL.Query().Get("done"); strings.HasPrefix(k, "inbox.done.") || strings.HasPrefix(k, "inbox.err.") {
		v.Flash, v.FlashBad = q.loc.T(k), r.URL.Query().Get("bad") == "1"
	}
	u.render(w, http.StatusOK, "inbox.html", v)
}

func flashKey(err error) string {
	var e *Error
	if errors.As(err, &e) {
		switch e.Code {
		case "not_your_decision", "already_decided", "expired", "not_found":
			return "inbox.err." + e.Code
		}
	}
	return "inbox.err.failed"
}

func (u *UI) decide(w http.ResponseWriter, r *http.Request, q *uiReq) {
	d := r.PostFormValue("decision")
	if d != "approve" && d != "deny" {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	_, err := u.S.Decide(r.Context(), q.a, r.PathValue("key"), d == "approve", "")
	if err != nil {
		http.Redirect(w, r, u.Prefix+"?bad=1&done="+url.QueryEscape(flashKey(err)), http.StatusSeeOther)
		return
	}
	http.Redirect(w, r, u.Prefix+"?done=inbox.done."+d, http.StatusSeeOther)
}

func (u *UI) namePost(w http.ResponseWriter, r *http.Request, q *uiReq) {
	if err := u.S.SetApproverName(r.Context(), q.a, r.PostFormValue("name")); err != nil {
		http.Redirect(w, r, u.Prefix+"?bad=1&done=inbox.err.name", http.StatusSeeOther)
		return
	}
	http.Redirect(w, r, u.Prefix+"?done=inbox.done.name", http.StatusSeeOther)
}

func (u *UI) scopes(ctx context.Context, q *uiReq) []Scope {
	if u.Scopes == nil || !q.a.MayEditRules() {
		return nil
	}
	return u.Scopes(ctx, q.a)
}

func (u *UI) pickScope(ctx context.Context, q *uiReq, id string) (Scope, []Scope, bool) {
	all := u.scopes(ctx, q)
	for _, s := range all {
		if s.ID == id || id == "" {
			return s, all, true
		}
	}
	return Scope{}, all, false
}

// RuleSummary is a rule in words ("Approve: more time, up to 30 min, on Sat and Sun").
func RuleSummary(loc *i18n.Localizer, r Rule) string {
	var parts []string
	kinds := r.Kinds
	if len(kinds) == 0 {
		parts = append(parts, loc.T("rules.sum.any"))
	}
	for _, k := range kinds {
		parts = append(parts, loc.T("kind."+string(k)))
	}
	s := strings.Join(parts, ", ")
	if r.MaxMinutes > 0 {
		s += ", " + loc.T("rules.sum.upto", i18n.Args{"minutes": r.MaxMinutes})
	}
	if len(r.AppTags) > 0 {
		var tags []string
		for _, t := range r.AppTags {
			tags = append(tags, loc.T("tag."+t))
		}
		s += ", " + loc.T("rules.sum.tags", i18n.Args{"tags": strings.Join(tags, ", ")})
	}
	if len(r.Domains) > 0 {
		s += ", " + strings.Join(r.Domains, ", ")
	}
	if len(r.Days) > 0 && len(r.Days) < 7 {
		var ds []string
		for _, d := range r.Days {
			ds = append(ds, loc.T("day."+d))
		}
		s += ", " + loc.T("rules.sum.days", i18n.Args{"days": strings.Join(ds, ", ")})
	}
	if r.From != "" || r.To != "" {
		s += ", " + loc.T("rules.sum.dates", i18n.Args{"from": longDate(loc, r.From), "to": longDate(loc, r.To)})
	}
	key := "rules.sum.approve"
	if r.Effect == EffectDeny {
		key = "rules.sum.deny"
	}
	out := loc.T(key, i18n.Args{"what": s})
	if r.Label != "" {
		out = r.Label + ": " + out
	}
	return out
}

func (u *UI) rules(w http.ResponseWriter, r *http.Request, q *uiReq) {
	u.showRules(w, r, q, r.URL.Query().Get("scope"), r.URL.Query().Get("done"), r.URL.Query().Get("bad") == "1")
}

func (u *UI) showRules(w http.ResponseWriter, r *http.Request, q *uiReq, scopeID, flash string, flashBad bool) {
	ctx := r.Context()
	v := u.view(q, "rules")
	u.dateFields(v, q)
	sc, all, ok := u.pickScope(ctx, q, scopeID)
	v.Scopes = all
	if !ok {
		u.render(w, http.StatusOK, "rules.html", v)
		return
	}
	v.Scope = sc
	rules, err := u.S.Rules(ctx, q.a, sc.ID)
	if err != nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	for _, x := range rules {
		v.Rules = append(v.Rules, ruleView{ID: x.ID, Summary: RuleSummary(q.loc, x), Deny: x.Effect == EffectDeny})
	}
	if strings.HasPrefix(flash, "rules.done.") || strings.HasPrefix(flash, "rules.err") {
		v.Flash, v.FlashBad = q.loc.T(flash), flashBad
	}
	u.render(w, http.StatusOK, "rules.html", v)
}

// formDate reads a date from the form's day, month and year choices
// (name_d, name_m, name_y), or an ISO date in name.
func formDate(f url.Values, name string) string {
	d, e1 := strconv.Atoi(f.Get(name + "_d"))
	m, e2 := strconv.Atoi(f.Get(name + "_m"))
	y, e3 := strconv.Atoi(f.Get(name + "_y"))
	if e1 != nil || e2 != nil || e3 != nil {
		return f.Get(name)
	}
	t := time.Date(y, time.Month(m), d, 0, 0, 0, 0, time.UTC)
	if t.Day() != d { // 31 Feb
		return "bad"
	}
	return t.Format(time.DateOnly)
}

// ruleFromForm builds a rule from the editor's form. Presets: "time"
// (more time and extra hours up to N minutes), "apps" (installs of apps
// with a tag), "sites" (listed sites) and "never" (say no between dates).
func ruleFromForm(f url.Values) (Rule, error) {
	r := Rule{Label: f.Get("label"), Days: f["days"]}
	if len(r.Days) == 7 {
		r.Days = nil
	}
	switch f.Get("preset") {
	case "time":
		r.Effect, r.Kinds = EffectApprove, []Kind{MoreTime, ExtraHours}
		m, err := strconv.Atoi(f.Get("minutes"))
		if err != nil {
			return r, bad("bad_rule", "max_minutes")
		}
		r.MaxMinutes = m
	case "apps":
		r.Effect, r.Kinds, r.AppTags = EffectApprove, []Kind{AppInstall}, []string{"learning"}
	case "sites":
		r.Effect, r.Kinds = EffectApprove, []Kind{Site}
		for _, d := range strings.FieldsFunc(strings.ToLower(f.Get("domains")), func(c rune) bool { return c == ',' || c == ' ' || c == '\n' || c == '\r' }) {
			r.Domains = append(r.Domains, d)
		}
	case "never":
		r.Effect = EffectDeny
		r.From, r.To = formDate(f, "from"), formDate(f, "to")
	default:
		return r, bad("bad_rule", "preset")
	}
	return r, nil
}

func (u *UI) rulesPost(w http.ResponseWriter, r *http.Request, q *uiReq) {
	ctx := r.Context()
	scope := r.PostFormValue("scope")
	back := u.Prefix + "/rules?scope=" + url.QueryEscape(scope)
	rules, err := u.S.Rules(ctx, q.a, scope)
	if err != nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	if del := r.PostFormValue("delete"); del != "" {
		rules = slices.DeleteFunc(rules, func(x Rule) bool { return x.ID == del })
		if _, err := u.S.SaveRules(ctx, q.a, scope, rules); err != nil {
			http.Redirect(w, r, back+"&bad=1&done=rules.err", http.StatusSeeOther)
			return
		}
		http.Redirect(w, r, back+"&done=rules.done.deleted", http.StatusSeeOther)
		return
	}
	nr, err := ruleFromForm(r.PostForm)
	if err == nil {
		_, err = u.S.SaveRules(ctx, q.a, scope, append(rules, nr))
	}
	if err != nil {
		key := "rules.err"
		var e *Error
		if errors.As(err, &e) && e.Field != "" {
			f := e.Field[strings.LastIndex(e.Field, ".")+1:]
			key = "rules.err." + f
			if _, _, ok := u.bundle.For("en").Lookup(key); !ok {
				key = "rules.err"
			}
		}
		w.Header().Set("Cache-Control", "no-store")
		u.showRules(w, r, q, scope, key, true)
		return
	}
	http.Redirect(w, r, back+"&done=rules.done.added", http.StatusSeeOther)
}

var auditActions = []string{"created", "auto_approved", "auto_denied", "approved", "denied", "expired", "cancelled",
	"applied", "apply_failed", "decided_on_computer", "refused", "rules_changed"}

func (u *UI) auditPage(w http.ResponseWriter, r *http.Request, q *uiReq) {
	ctx := r.Context()
	v := u.view(q, "audit")
	var scopes []string
	for _, s := range u.scopes(ctx, q) {
		scopes = append(scopes, s.ID)
	}
	list, err := u.S.Audit(ctx, q.a, "", scopes, 200)
	if err != nil {
		http.Error(w, "error", http.StatusInternalServerError)
		return
	}
	reqs := map[string]*Request{} // by key, read once each
	reqOf := func(key string) *Request {
		if key == "" {
			return nil
		}
		if r, ok := reqs[key]; ok {
			return r
		}
		var p *Request
		if r, err := u.S.o.Store.ByKey(ctx, key); err == nil {
			p = &r
		}
		reqs[key] = p
		return p
	}
	for _, e := range list {
		act := e.Action
		if !slices.Contains(auditActions, act) {
			continue
		}
		dev := ""
		if !strings.HasPrefix(e.DeviceID, "scope:") {
			dev = u.deviceName(ctx, e.DeviceID)
		}
		req := reqOf(e.RequestKey)
		if req != nil {
			dev = u.deviceLabel(ctx, q, e.DeviceID, req.Context.Ownership)
		}
		// What: the action and the request as the inbox words it ("Asked: Install KBruch").
		what := q.loc.T("audit." + act)
		if req != nil {
			what += ": " + u.item(ctx, q, *req).What
		} else if e.Kind != "" {
			what += ": " + q.loc.T("kind."+string(e.Kind))
		}
		// Who: never an email address. You, the name the children see, or the role.
		actor := ""
		switch {
		case e.Actor == "rule":
			actor = q.loc.T("audit.actor.rule")
		case e.Actor == "computer":
			if act != "applied" && act != "apply_failed" { // those already say "on the computer"
				actor = q.loc.T("audit.actor.computer")
			}
		case e.Actor == "":
			if act == "created" || act == "cancelled" {
				actor = q.loc.T("audit.actor.child")
			}
		case e.Actor == q.a.Email:
			actor = q.loc.T("audit.actor.you")
		case req != nil && req.DecidedBy != nil && (act == "approved" || act == "denied"):
			if req.DecidedBy.Name != "" {
				actor = req.DecidedBy.Name
			} else {
				actor = q.loc.T("inbox.by." + string(req.DecidedBy.Role))
			}
		default:
			actor = q.loc.T("audit.actor.other")
		}
		// Detail: in words, never an internal code.
		detail := ""
		switch act {
		case "auto_approved", "auto_denied":
			detail = e.Detail // the rule's name, which the parent wrote
		case "approved", "denied":
			if e.Detail == ViaPush || e.Detail == ViaDashboard || e.Detail == ViaSchool {
				detail = q.loc.T("audit.via." + e.Detail)
			}
		case "refused":
			if e.Detail == "exam_mode" || e.Detail == "rate_limited" {
				detail = q.loc.T("audit.refused." + e.Detail)
			}
		case "decided_on_computer":
			if e.Detail == string(Approved) || e.Detail == string(Denied) {
				detail = q.loc.T("audit." + e.Detail)
			}
		}
		v.Audit = append(v.Audit, auditView{At: u.when(q, e.At), Device: dev, What: what, Actor: actor, Detail: detail})
	}
	u.render(w, http.StatusOK, "audit.html", v)
}
