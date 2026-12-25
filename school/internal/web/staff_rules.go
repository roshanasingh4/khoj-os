// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package web

import (
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"

	"github.com/roshanasingh4/khoj-os/school/internal/policy"
	"github.com/roshanasingh4/khoj-os/school/internal/store"
)

func (s *Server) routesRules(m *http.ServeMux) {
	m.HandleFunc("GET /rules", s.staff(PermDevView, s.rulesPage))
	m.HandleFunc("GET /rules/{level}/{scope}", s.staff(PermDevView, s.ruleEditor))
	m.HandleFunc("POST /rules/{level}/{scope}", s.staff(PermDevView, s.ruleSave))
	m.HandleFunc("GET /timetable", s.staff(PermTimeView, s.timetablePage))
	m.HandleFunc("POST /timetable/periods", s.staff(PermTimetable, s.periodAdd))
	m.HandleFunc("POST /timetable/periods/{id}/delete", s.staff(PermTimetable, s.periodDelete))
	m.HandleFunc("POST /timetable/bookings", s.staff(PermTimetable, s.bookingAdd))
	m.HandleFunc("POST /timetable/bookings/{id}/delete", s.staff(PermTimetable, s.bookingDelete))
	s.routesMore(m)
}

// ---------- Rules ----------

func levelPerm(l policy.Level) string {
	return map[policy.Level]string{policy.School: PermPolSchool, policy.Lab: PermPolLab, policy.Class: PermPolClass, policy.Device: PermPolDevice}[l]
}

type ruleRow struct {
	Level, Scope, Period string
	Href                 string
	Fields               []string
	Updated              string
}

type rulesData struct {
	Rows    []ruleRow
	Labs    []store.Lab
	Classes []store.Class
	Devices []store.Device
}

func (s *Server) scopeName(c *Ctx, level string, scope int64) (string, bool) {
	switch level {
	case "school":
		return c.Org.Name, scope == 0
	case "lab":
		l, err := s.St.Lab(c.Org.ID, scope)
		return l.Name, err == nil
	case "class":
		cl, err := s.St.Class(c.Org.ID, scope)
		return cl.Name, err == nil && s.ownClass(c, scope)
	case "device":
		d, err := s.St.Device(c.Org.ID, scope)
		return d.Name, err == nil
	}
	return "", false
}

func (s *Server) rulesPage(w http.ResponseWriter, r *http.Request, c *Ctx) {
	var d rulesData
	rules, _ := s.St.Rules(c.Org.ID)
	periods, _ := s.St.Periods(c.Org.ID)
	pname := map[int64]string{}
	for _, p := range periods {
		pname[p.ID] = p.Name
	}
	lang := s.lang(r)
	for _, ru := range rules {
		if ru.Level == "class" && !s.ownClass(c, ru.ScopeID) {
			continue
		}
		name, ok := s.scopeName(c, ru.Level, ru.ScopeID)
		if !ok {
			continue
		}
		l, _ := policy.ParseLayer([]byte(ru.Layer))
		row := ruleRow{Level: tr(lang, "level."+ru.Level), Scope: name, Period: tr(lang, "rules.always"),
			Href: fmt.Sprintf("/rules/%s/%d?period=%d", ru.Level, ru.ScopeID, ru.PeriodID), Updated: ru.UpdatedAt.Format("2 Jan")}
		if ru.PeriodID != 0 {
			row.Period = pname[ru.PeriodID]
		}
		for _, f := range l.Set() {
			row.Fields = append(row.Fields, tr(lang, "field."+f))
		}
		d.Rows = append(d.Rows, row)
	}
	d.Labs, _ = s.St.Labs(c.Org.ID)
	var teacher int64
	if c.Role() == store.RoleTeacher {
		teacher = c.User.ID
	}
	d.Classes, _ = s.St.Classes(c.Org.ID, teacher)
	d.Devices, _ = s.St.Devices(c.Org.ID, store.DeviceFilter{})
	s.render(w, 200, "rules", s.page(r, c, "nav.rules", "rules", d))
}

type editorData struct {
	Level    string
	ScopeID  int64
	Scope    string
	PeriodID int64
	Periods  []store.Period
	Layer    policy.Layer
	Set      map[string]bool
	Apps     []string
	Hours    []policy.RunHours
	AppLimit map[string]int
	Limit    int
	Lists    map[string]string
	Bools    map[string]bool
	Strs     map[string]string
	Days     []string
	Error    string
	CanEdit  bool
}

func (s *Server) editorLoad(w http.ResponseWriter, r *http.Request, c *Ctx) (*editorData, policy.Level, bool) {
	level := r.PathValue("level")
	lv, ok := policy.ParseLevel(level)
	scope, _ := strconv.ParseInt(r.PathValue("scope"), 10, 64)
	if !ok {
		s.fail(w, r, c, http.StatusNotFound, "err.notfound")
		return nil, 0, false
	}
	name, ok := s.scopeName(c, level, scope)
	if !ok {
		s.fail(w, r, c, http.StatusNotFound, "err.notfound")
		return nil, 0, false
	}
	period, _ := strconv.ParseInt(r.URL.Query().Get("period"), 10, 64)
	if r.Method == http.MethodPost {
		period = formID(r, "period")
	}
	d := &editorData{Level: level, ScopeID: scope, Scope: name, PeriodID: period, Days: policy.Days, CanEdit: Can(c.Role(), levelPerm(lv))}
	d.Periods, _ = s.St.Periods(c.Org.ID)
	if period != 0 && !slices.ContainsFunc(d.Periods, func(p store.Period) bool { return p.ID == period }) {
		s.fail(w, r, c, http.StatusNotFound, "err.notfound")
		return nil, 0, false
	}
	rules, _ := s.St.Rules(c.Org.ID)
	for _, ru := range rules {
		if ru.Level == level && ru.ScopeID == scope && ru.PeriodID == period {
			d.Layer, _ = policy.ParseLayer([]byte(ru.Layer))
		}
	}
	d.fill()
	return d, lv, true
}

// fill sets the form's view of the layer.
func (d *editorData) fill() {
	l := d.Layer
	d.Set = map[string]bool{}
	for _, f := range l.Set() {
		d.Set[f] = true
	}
	d.Apps = policy.DefaultApps
	if l.AllowedApps != nil {
		d.Apps = *l.AllowedApps
	}
	d.Hours = nil
	if l.RunHours != nil {
		d.Hours = *l.RunHours
	}
	for len(d.Hours) < 3 {
		d.Hours = append(d.Hours, policy.RunHours{})
	}
	d.AppLimit = map[string]int{}
	if l.AppRules != nil {
		for a, ru := range *l.AppRules {
			if ru.DailyLimitMinutes != nil {
				d.AppLimit[a] = *ru.DailyLimitMinutes
			}
		}
	}
	if l.DailyLimitMinutes != nil {
		d.Limit = *l.DailyLimitMinutes
	}
	list := func(p *[]string) string {
		if p == nil {
			return ""
		}
		return strings.Join(*p, "\n")
	}
	d.Lists = map[string]string{"allowed_sites": list(l.AllowedSites), "blocked_sites": list(l.BlockedSites), "exam_sites": list(l.ExamSites)}
	b := func(p *bool) bool { return p != nil && *p }
	d.Bools = map[string]bool{"safe_search": b(l.SafeSearch), "allowed_sites_only": b(l.AllowedSitesOnly), "lab_mode": b(l.LabMode),
		"install_allowed": b(l.InstallAllowed), "exam_mode": b(l.ExamMode)}
	str := func(p *string, def string) string {
		if p == nil {
			return def
		}
		return *p
	}
	d.Strs = map[string]string{"lab_my_work": str(l.LabMyWork, "off"), "hub": str(l.Hub, "teacher")}
}

// KnownApps for the editor.
func (d *editorData) KnownApps() []string { return policy.KnownApps }

func (s *Server) ruleEditor(w http.ResponseWriter, r *http.Request, c *Ctx) {
	d, _, ok := s.editorLoad(w, r, c)
	if !ok {
		return
	}
	s.render(w, 200, "rule", s.page(r, c, "nav.rules", "rules", d))
}

func ptr[T any](v T) *T { return &v }

func lines(s string) []string {
	var out []string
	for _, l := range strings.FieldsFunc(s, func(r rune) bool { return r == '\n' || r == ',' || r == ' ' || r == '\r' }) {
		if l = strings.TrimSpace(l); l != "" {
			out = append(out, l)
		}
	}
	if out == nil {
		out = []string{}
	}
	return out
}

// layerFromForm reads the editor: only fields marked "set here" are set.
func layerFromForm(r *http.Request) policy.Layer {
	r.ParseForm()
	on := func(f string) bool { return r.FormValue("set_"+f) == "1" }
	b := func(f string) *bool { return ptr(r.FormValue(f) == "1") }
	var l policy.Layer
	if on("run_hours") {
		var hs []policy.RunHours
		for i := 0; i < 3; i++ {
			k := strconv.Itoa(i)
			days := r.Form["hours_days_"+k]
			st, en := r.FormValue("hours_start_"+k), r.FormValue("hours_end_"+k)
			if len(days) == 0 && st == "" && en == "" {
				continue
			}
			hs = append(hs, policy.RunHours{Days: days, Start: st, End: en})
		}
		if hs == nil {
			hs = []policy.RunHours{}
		}
		l.RunHours = &hs
	}
	if on("daily_limit_minutes") {
		n, _ := strconv.Atoi(r.FormValue("daily_limit_minutes"))
		l.DailyLimitMinutes = &n
	}
	if on("allowed_apps") {
		apps := r.Form["app"]
		if apps == nil {
			apps = []string{}
		}
		l.AllowedApps = &apps
	}
	if on("app_rules") {
		rules := map[string]policy.AppRule{}
		for _, a := range policy.KnownApps {
			if n, err := strconv.Atoi(r.FormValue("applimit_" + a)); err == nil && n > 0 {
				rules[a] = policy.AppRule{DailyLimitMinutes: ptr(n)}
			}
		}
		l.AppRules = &rules
	}
	for _, f := range []string{"allowed_sites", "blocked_sites", "exam_sites"} {
		if on(f) {
			v := lines(r.FormValue(f))
			switch f {
			case "allowed_sites":
				l.AllowedSites = &v
			case "blocked_sites":
				l.BlockedSites = &v
			default:
				l.ExamSites = &v
			}
		}
	}
	if on("allowed_sites_only") {
		l.AllowedSitesOnly = b("allowed_sites_only")
	}
	if on("safe_search") {
		l.SafeSearch = b("safe_search")
	}
	if on("exam_mode") {
		l.ExamMode = b("exam_mode")
	}
	if on("lab_mode") {
		l.LabMode = b("lab_mode")
	}
	if on("install_allowed") {
		l.InstallAllowed = b("install_allowed")
	}
	if on("lab_my_work") {
		l.LabMyWork = ptr(r.FormValue("lab_my_work"))
	}
	if on("hub") {
		l.Hub = ptr(r.FormValue("hub"))
	}
	return l
}

func (s *Server) ruleSave(w http.ResponseWriter, r *http.Request, c *Ctx) {
	d, lv, ok := s.editorLoad(w, r, c)
	if !ok {
		return
	}
	if !d.CanEdit {
		s.fail(w, r, c, http.StatusNotFound, "err.notfound")
		return
	}
	l := layerFromForm(r)
	if err := l.Validate(); err != nil {
		d.Layer = l
		d.fill()
		d.Error = err.Error()
		p := s.page(r, c, "nav.rules", "rules", d)
		p.Error = "err.rule"
		s.render(w, http.StatusBadRequest, "rule", p)
		return
	}
	data := "{}"
	if !l.Empty() {
		b, _ := json.Marshal(l)
		data = string(b)
	}
	if err := s.St.SetRule(c.Org.ID, lv.String(), d.ScopeID, d.PeriodID, data, c.User.ID); s.notFound(w, r, c, err) {
		return
	}
	s.St.Audit(c.Org.ID, c.User.ID, "rule.save", fmt.Sprintf("%s %s (period %d): %s", lv, d.Scope, d.PeriodID, strings.Join(l.Set(), ", ")))
	done(w, r, fmt.Sprintf("/rules/%s/%d?period=%d", lv, d.ScopeID, d.PeriodID), "saved")
}

// fieldRows describes an effective policy, with each field's source.
func (s *Server) fieldRows(r *http.Request, e Effective) []fieldRow {
	lang := s.lang(r)
	p := e.Result.Policy
	yes := func(b bool) string {
		if b {
			return tr(lang, "on")
		}
		return tr(lang, "off")
	}
	list := func(l []string) string {
		if len(l) == 0 {
			return tr(lang, "none")
		}
		return strings.Join(l, ", ")
	}
	hours := tr(lang, "anytime")
	if len(p.RunHours) > 0 {
		var hs []string
		for _, h := range p.RunHours {
			hs = append(hs, strings.Join(h.Days, " ")+" "+h.Start+"–"+h.End)
		}
		hours = strings.Join(hs, "; ")
	}
	limit := tr(lang, "nolimit")
	if p.DailyLimitMinutes != nil {
		limit = tr(lang, "minutes", *p.DailyLimitMinutes)
	}
	var ar []string
	for a, ru := range p.AppRules {
		if ru.DailyLimitMinutes != nil {
			ar = append(ar, fmt.Sprintf("%s %d", a, *ru.DailyLimitMinutes))
		}
	}
	slices.Sort(ar)
	vals := map[string]string{"run_hours": hours, "daily_limit_minutes": limit, "allowed_apps": list(p.AllowedApps), "app_rules": list(ar),
		"allowed_sites_only": yes(p.AllowedSitesOnly), "allowed_sites": list(p.AllowedSites), "blocked_sites": list(p.BlockedSites),
		"safe_search": yes(p.SafeSearch), "exam_mode": yes(p.ExamMode), "exam_sites": list(p.ExamSites), "lab_mode": yes(p.LabMode),
		"lab_my_work": p.LabMyWork, "install_allowed": yes(p.InstallAllowed), "hub": p.Hub}
	var out []fieldRow
	for _, f := range policy.Fields {
		row := fieldRow{Name: tr(lang, "field."+f), Value: vals[f], Source: tr(lang, "rules.default")}
		if ru := e.Result.Sources[f]; ru != nil {
			row.Level = ru.Level.String()
			row.Source = tr(lang, "level."+ru.Level.String()) + ": " + ru.Label
			if ru.PeriodID != 0 && e.Result.Period != nil {
				row.Source += " (" + e.Result.Period.Name + ")"
			}
		}
		if row.Value == "" {
			row.Value = tr(lang, "none")
		}
		out = append(out, row)
	}
	out = append(out, fieldRow{Name: tr(lang, "field.updates"), Value: p.UpdateChannel + map[bool]string{true: ", " + tr(lang, "paused"), false: ""}[p.UpdatesPaused],
		Source: tr(lang, "level.lab")})
	return out
}

// ---------- Timetable ----------

type timetableData struct {
	Periods  []store.Period
	Labs     []store.Lab
	Classes  []store.Class
	Bookings []store.Booking
	Days     []string
	Grid     map[string][]store.Booking
}

func (s *Server) timetablePage(w http.ResponseWriter, r *http.Request, c *Ctx) {
	d := timetableData{Days: policy.Days, Grid: map[string][]store.Booking{}}
	d.Periods, _ = s.St.Periods(c.Org.ID)
	d.Labs, _ = s.St.Labs(c.Org.ID)
	d.Classes, _ = s.St.Classes(c.Org.ID, 0)
	d.Bookings, _ = s.St.Bookings(c.Org.ID)
	for _, b := range d.Bookings {
		k := fmt.Sprintf("%d:%d", b.LabID, b.PeriodID)
		d.Grid[k] = append(d.Grid[k], b)
	}
	s.render(w, 200, "timetable", s.page(r, c, "nav.timetable", "timetable", d))
}

func cleanDays(in []string) []string {
	var out []string
	for _, d := range policy.Days {
		if slices.Contains(in, d) {
			out = append(out, d)
		}
	}
	return out
}

func (s *Server) periodAdd(w http.ResponseWriter, r *http.Request, c *Ctx) {
	r.ParseForm()
	p := store.Period{OrgID: c.Org.ID, Name: clean(r.FormValue("name"), 20), Start: r.FormValue("start"), Stop: r.FormValue("stop"), Days: cleanDays(r.Form["days"])}
	if p.Name == "" || !policy.ValidHHMM(p.Start) || !policy.ValidHHMM(p.Stop) || p.Stop <= p.Start || len(p.Days) == 0 {
		s.fail(w, r, c, http.StatusBadRequest, "err.period")
		return
	}
	if _, err := s.St.CreatePeriod(p); s.notFound(w, r, c, err) {
		return
	}
	done(w, r, "/timetable", "saved")
}

func (s *Server) periodDelete(w http.ResponseWriter, r *http.Request, c *Ctx) {
	if err := s.St.DeletePeriod(c.Org.ID, id(r, "id")); s.notFound(w, r, c, err) {
		return
	}
	done(w, r, "/timetable", "deleted")
}

func (s *Server) bookingAdd(w http.ResponseWriter, r *http.Request, c *Ctx) {
	r.ParseForm()
	days := cleanDays(r.Form["days"])
	if len(days) == 0 {
		s.fail(w, r, c, http.StatusBadRequest, "err.period")
		return
	}
	if err := s.St.SetBooking(c.Org.ID, formID(r, "lab"), formID(r, "class"), formID(r, "period"), days); s.notFound(w, r, c, err) {
		return
	}
	done(w, r, "/timetable", "saved")
}

func (s *Server) bookingDelete(w http.ResponseWriter, r *http.Request, c *Ctx) {
	if err := s.St.DeleteBooking(c.Org.ID, id(r, "id")); s.notFound(w, r, c, err) {
		return
	}
	done(w, r, "/timetable", "deleted")
}
