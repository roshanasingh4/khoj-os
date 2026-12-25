// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package web

import (
	"encoding/csv"
	"errors"
	"fmt"
	"log"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/roshanasingh4/khoj-os/school/internal/integrations"
	"github.com/roshanasingh4/khoj-os/school/internal/pdf"
	"github.com/roshanasingh4/khoj-os/school/internal/policy"
	"github.com/roshanasingh4/khoj-os/school/internal/store"
)

func (s *Server) routesMore(m *http.ServeMux) {
	m.HandleFunc("GET /exams", s.staff(PermExamView, s.examsPage))
	m.HandleFunc("POST /exams/profiles", s.staff(PermExams, s.profileSave))
	m.HandleFunc("POST /exams/schedule", s.staff(PermExams, s.examSchedule))
	m.HandleFunc("POST /labs/{id}/exam", s.staff(PermExams, s.labExam))
	m.HandleFunc("GET /updates", s.staff(PermUpdates, s.updatesPage))
	m.HandleFunc("POST /updates/labs/{id}", s.staff(PermUpdates, s.updatesLab))
	m.HandleFunc("POST /updates/ring", s.staff(PermUpdates, s.updatesRing))
	m.HandleFunc("POST /updates/canary", s.staff(PermUpdates, s.updatesCanary))
	m.HandleFunc("GET /reports", s.staff(PermHealth, s.reportsPage))
	m.HandleFunc("GET /reports/{name}", s.staff(PermHealth, s.reportFile))
	m.HandleFunc("GET /teach", s.staff(PermTeach, s.teachPage))
}

// ---------- Exams (through exam/'s API) ----------

type examsData struct {
	Connected bool
	Err       string
	Profiles  []integrations.Profile
	Papers    []integrations.Paper
	Exams     []integrations.Scheduled
	Labs      []store.Lab
	Apps      []string
	Edit      integrations.Profile
}

func (s *Server) examsData(r *http.Request, c *Ctx) examsData {
	d := examsData{Connected: s.Exam.Connected(), Apps: integrations.ExamApps, Edit: integrations.DefaultProfile()}
	d.Labs, _ = s.St.Labs(c.Org.ID)
	if !d.Connected {
		return d
	}
	var err error
	if d.Profiles, err = s.Exam.Profiles(s.ctx(r)); err != nil {
		d.Err = err.Error()
	}
	d.Papers, _ = s.Exam.Papers(s.ctx(r))
	d.Exams, _ = s.Exam.Exams(s.ctx(r))
	if e := r.URL.Query().Get("edit"); e != "" {
		for _, p := range d.Profiles {
			if p.ID == e {
				d.Edit = p
			}
		}
	}
	return d
}

func (s *Server) examsPage(w http.ResponseWriter, r *http.Request, c *Ctx) {
	s.render(w, 200, "exams", s.page(r, c, "nav.exams", "exams", s.examsData(r, c)))
}

var examIDRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,63}$`)

func (s *Server) examFail(w http.ResponseWriter, r *http.Request, c *Ctx, err error) {
	d := s.examsData(r, c)
	p := s.page(r, c, "nav.exams", "exams", d)
	p.Error = "err.exam"
	var ie *integrations.Error
	if errors.As(err, &ie) {
		d.Err = ie.Error()
	} else if err != nil {
		d.Err = err.Error()
	}
	p.Data = d
	s.render(w, http.StatusBadGateway, "exams", p)
}

func (s *Server) profileSave(w http.ResponseWriter, r *http.Request, c *Ctx) {
	r.ParseForm()
	id := r.FormValue("id")
	if !examIDRe.MatchString(id) {
		s.fail(w, r, c, http.StatusBadRequest, "err.examid")
		return
	}
	// Start from the stored profile, so fields this form does not show
	// keep exam/'s values.
	prof := integrations.DefaultProfile()
	if ps, err := s.Exam.Profiles(s.ctx(r)); err == nil {
		for _, p := range ps {
			if p.ID == id {
				prof = p
			}
		}
	}
	prof.ID = id
	prof.Name = integrations.Text{En: clean(r.FormValue("name_en"), 80), Hi: clean(r.FormValue("name_hi"), 80)}
	prof.Apps = []string{}
	for _, a := range r.Form["app"] {
		if slices.Contains(integrations.ExamApps, a) {
			prof.Apps = append(prof.Apps, a)
		}
	}
	prof.Internet = integrations.ProfileInternet{Mode: "off"}
	if r.FormValue("internet") == "allowlist" {
		prof.Internet = integrations.ProfileInternet{Mode: "allowlist", Sites: lines(r.FormValue("sites"))}
	}
	prof.Timing.DurationMinutes, _ = strconv.Atoi(r.FormValue("duration"))
	prof.Calc = r.FormValue("calculator")
	prof.Language = r.FormValue("language")
	prof.Results = r.FormValue("results")
	if err := s.Exam.SaveProfile(s.ctx(r), prof); err != nil {
		s.examFail(w, r, c, err)
		return
	}
	s.St.Audit(c.Org.ID, c.User.ID, "exam.profile", id)
	done(w, r, "/exams", "saved")
}

func (s *Server) examSchedule(w http.ResponseWriter, r *http.Request, c *Ctx) {
	l, err := s.St.Lab(c.Org.ID, formID(r, "lab"))
	if s.notFound(w, r, c, err) {
		return
	}
	at, err := time.ParseInLocation("2006-01-02T15:04", r.FormValue("starts_at"), c.Org.Location())
	title := clean(r.FormValue("title"), 120)
	if err != nil || title == "" {
		s.fail(w, r, c, http.StatusBadRequest, "err.required")
		return
	}
	ex := integrations.Scheduled{ID: fmt.Sprintf("%s-%d", schoolID(c.Org), s.Now().UnixNano()), Title: title, PaperID: r.FormValue("paper"),
		ProfileID: r.FormValue("profile"), Lab: l.Name, StartsAt: at}
	if err := s.Exam.Schedule(s.ctx(r), ex); err != nil {
		s.examFail(w, r, c, err)
		return
	}
	s.St.Audit(c.Org.ID, c.User.ID, "exam.schedule", title)
	done(w, r, "/exams", "scheduled")
}

// labExam is the lab's exam switch, sent to its computers in the config.
func (s *Server) labExam(w http.ResponseWriter, r *http.Request, c *Ctx) {
	mins, _ := strconv.Atoi(r.FormValue("minutes"))
	until := time.Time{}
	if mins > 0 {
		if mins > 600 {
			s.fail(w, r, c, http.StatusBadRequest, "err.required")
			return
		}
		until = s.Now().Add(time.Duration(mins) * time.Minute)
	}
	var l policy.Layer
	sites := lines(r.FormValue("sites"))
	l.ExamSites = &sites
	if err := l.Validate(); err != nil {
		s.fail(w, r, c, http.StatusBadRequest, "err.rule")
		return
	}
	if err := s.St.SetLabExam(c.Org.ID, id(r, "id"), until, *l.ExamSites); s.notFound(w, r, c, err) {
		return
	}
	s.St.Audit(c.Org.ID, c.User.ID, "lab.exam", r.PathValue("id"), mins)
	done(w, r, safeNext(r.FormValue("back")), "saved")
}

// ---------- Updates ----------

type updatesData struct {
	Labs     []store.Lab
	OpenRing int
	Latest   map[string]string
	Versions map[string]map[string]int // lab name -> version -> computers
	States   map[string]int            // update status message key -> computers
	Channels []string                  // offered for labs: stable and beta, and canary when the advanced setting is on
	Canary   bool
	Connect  bool
	Devices  []devRow
	Fleet    bool
}

// offeredChannels are the update channels a lab may be put on: stable
// (the default) and beta, and canary only when the school turned on the
// advanced setting.
func offeredChannels(o store.Org) []string {
	if o.Canary {
		return policy.Channels
	}
	return []string{"stable", "beta"}
}

// updateKey is the message for a computer's update state (status.json's
// state, as its last report gave it).
func updateKey(state string) string {
	switch state {
	case "":
		return "updates.st.none"
	case "idle":
		return "updates.st.uptodate"
	case "paused":
		return "updates.st.paused"
	case "checking", "downloading", "staging":
		return "updates.st.downloading"
	case "staged":
		return "updates.st.ready"
	case "rebooting", "booting":
		return "updates.st.restarting"
	case "rolled_back":
		return "updates.st.rolledback"
	case "error":
		return "updates.st.error"
	}
	return "updates.st.other"
}

// updateTone is the tag colour for a computer's update state.
func updateTone(state string) string {
	switch state {
	case "idle":
		return "ok"
	case "paused", "staged":
		return "warn"
	case "rolled_back", "error":
		return "bad"
	}
	return ""
}

func (s *Server) updatesPage(w http.ResponseWriter, r *http.Request, c *Ctx) {
	d := updatesData{OpenRing: c.Org.OpenRing, Versions: map[string]map[string]int{}, States: map[string]int{}, Channels: offeredChannels(c.Org),
		Canary: c.Org.Canary, Connect: s.Updates.Connected()}
	d.Labs, _ = s.St.Labs(c.Org.ID)
	if d.Connect {
		d.Latest, _ = s.Updates.Latest(s.ctx(r))
	}
	devs, _ := s.St.Devices(c.Org.ID, store.DeviceFilter{})
	for _, dv := range devs {
		lab := dv.LabName
		if d.Versions[lab] == nil {
			d.Versions[lab] = map[string]int{}
		}
		v := dv.OSVersion
		if v == "" {
			v = "?"
		}
		d.Versions[lab][v]++
		if dv.UpdateState != "" {
			d.States[updateKey(dv.UpdateState)]++
		}
	}
	d.Devices, d.Fleet = s.rows(r, c, devs)
	s.render(w, 200, "updates", s.page(r, c, "nav.updates", "updates", d))
}

func (s *Server) updatesLab(w http.ResponseWriter, r *http.Request, c *Ctx) {
	ch := r.FormValue("channel")
	ring, _ := strconv.Atoi(r.FormValue("ring"))
	if !slices.Contains(policy.Channels, ch) || ring < 1 || ring > 3 {
		s.fail(w, r, c, http.StatusBadRequest, "err.required")
		return
	}
	if !slices.Contains(offeredChannels(c.Org), ch) {
		s.fail(w, r, c, http.StatusBadRequest, "err.canaryoff")
		return
	}
	if err := s.St.SetLabUpdates(c.Org.ID, id(r, "id"), ch, r.FormValue("paused") == "1", ring); s.notFound(w, r, c, err) {
		return
	}
	s.St.SetLabHealth(c.Org.ID, id(r, "id"), r.FormValue("health") == "1")
	s.St.Audit(c.Org.ID, c.User.ID, "updates.lab", r.PathValue("id"), "@channel."+ch, ring, map[bool]string{true: "@on", false: "@off"}[r.FormValue("health") == "1"])
	done(w, r, "/updates", "saved")
}

// updatesCanary turns the advanced "offer the canary channel" setting on
// or off. Off moves labs on canary to beta.
func (s *Server) updatesCanary(w http.ResponseWriter, r *http.Request, c *Ctx) {
	on := r.FormValue("canary") == "1"
	moved, err := s.St.SetCanary(c.Org.ID, on)
	if s.notFound(w, r, c, err) {
		return
	}
	if on {
		s.St.Audit(c.Org.ID, c.User.ID, "updates.canary.on")
	} else {
		s.St.Audit(c.Org.ID, c.User.ID, "updates.canary.off", moved)
	}
	done(w, r, "/updates", "saved")
}

func (s *Server) updatesRing(w http.ResponseWriter, r *http.Request, c *Ctx) {
	ring, _ := strconv.Atoi(r.FormValue("ring"))
	if ring < 1 || ring > 3 {
		s.fail(w, r, c, http.StatusBadRequest, "err.required")
		return
	}
	if err := s.St.SetOpenRing(c.Org.ID, ring); s.notFound(w, r, c, err) {
		return
	}
	s.St.Audit(c.Org.ID, c.User.ID, "updates.ring", strconv.Itoa(ring))
	done(w, r, "/updates", "saved")
}

// ---------- Reports ----------

type healthRow struct {
	Lab, Name, Version, Health, Seen string
	Issues                           string
}

type reportsData struct {
	From, To  string
	Usage     []store.UsageRow
	Total     int
	Health    []healthRow
	Counts    map[string]int
	Exams     []integrations.Summary
	ExamErr   bool
	Fleet     bool
	Impact    bool // the learning report page (impact/) is connected
	Full      bool
	ExamConn  bool
	Devices   int
	Stale     int
	UsageDays int
}

func (s *Server) reportRange(r *http.Request, c *Ctx) (string, string) {
	now := s.Now().In(c.Org.Location())
	to, from := now.Format("2006-01-02"), now.AddDate(0, 0, -29).Format("2006-01-02")
	if v := r.URL.Query().Get("from"); validDate(v) {
		from = v
	}
	if v := r.URL.Query().Get("to"); validDate(v) {
		to = v
	}
	return from, to
}

func validDate(v string) bool { _, err := time.Parse("2006-01-02", v); return err == nil }

func (s *Server) reports(r *http.Request, c *Ctx) reportsData {
	d := reportsData{Counts: map[string]int{}, Full: Can(c.Role(), PermReports), ExamConn: s.Exam.Connected(), Impact: s.Cfg.ImpactWWW != ""}
	d.From, d.To = s.reportRange(r, c)
	if d.Full {
		d.Usage, _ = s.St.LabUsage(c.Org.ID, d.From, d.To)
		days := map[string]bool{}
		for _, u := range d.Usage {
			d.Total += u.Minutes
			days[u.Date] = true
		}
		d.UsageDays = len(days)
	}
	devs, _ := s.St.Devices(c.Org.ID, store.DeviceFilter{})
	rows, fleet := s.rows(r, c, devs)
	d.Fleet = fleet
	d.Devices = len(rows)
	lang := s.lang(r)
	for _, x := range rows {
		h := "unknown"
		issues := ""
		if x.Fleet != nil {
			h = x.Fleet.Health
			issues = strings.Join(x.Fleet.Issues, "; ")
		}
		if s.Now().Sub(x.LastSeen) > 7*24*time.Hour {
			d.Stale++
		}
		d.Counts[h]++
		lab := x.LabName
		if lab == "" {
			lab = tr(lang, "nolab")
		}
		d.Health = append(d.Health, healthRow{Lab: lab, Name: x.Name, Version: x.OSVersion, Health: h, Seen: x.LastSeen.In(c.Org.Location()).Format("2006-01-02 15:04"), Issues: issues})
	}
	if d.Full && d.ExamConn {
		exams, err := s.Exam.Exams(s.ctx(r))
		if err != nil {
			d.ExamErr = true
		}
		for _, e := range exams {
			if sm, err := s.Exam.Summary(s.ctx(r), e.ID); err == nil {
				d.Exams = append(d.Exams, sm)
			}
		}
	}
	return d
}

func (s *Server) reportsPage(w http.ResponseWriter, r *http.Request, c *Ctx) {
	s.render(w, 200, "reports", s.page(r, c, "nav.reports", "reports", s.reports(r, c)))
}

func (s *Server) reportFile(w http.ResponseWriter, r *http.Request, c *Ctx) {
	name := r.PathValue("name")
	base, ext, _ := strings.Cut(name, ".")
	if (base != "health" && !Can(c.Role(), PermReports)) || (ext != "csv" && ext != "pdf" && ext != "json") {
		s.fail(w, r, c, http.StatusNotFound, "err.notfound")
		return
	}
	if base == "verified" {
		s.verified(w, r, c, ext)
		return
	}
	d := s.reports(r, c)
	var head []string
	var rows [][]string
	var widths []float64
	title := ""
	switch base {
	case "usage":
		title = "Lab usage (aggregate)"
		head, widths = []string{"Date", "Lab", "Computers used", "Minutes", "Minutes per computer"}, []float64{.18, .32, .17, .15, .18}
		for _, u := range d.Usage {
			lab := u.LabName
			if lab == "" {
				lab = "No lab"
			}
			rows = append(rows, []string{u.Date, lab, strconv.Itoa(u.Devices), strconv.Itoa(u.Minutes), strconv.Itoa(u.AvgPerPC)})
		}
	case "health":
		title = "Computer health"
		head, widths = []string{"Lab", "Computer", "OS version", "Health", "Last seen", "Issues"}, []float64{.15, .17, .15, .1, .17, .26}
		for _, h := range d.Health {
			rows = append(rows, []string{h.Lab, h.Name, h.Version, h.Health, h.Seen, h.Issues})
		}
	case "exams":
		title = "Exam results (summaries)"
		head, widths = []string{"Exam", "Students", "Submitted", "Mean %", "Median %", "Highest %"}, []float64{.35, .13, .13, .13, .13, .13}
		for _, e := range d.Exams {
			f := func(v float64) string { return strconv.FormatFloat(v, 'f', 1, 64) }
			rows = append(rows, []string{e.Title, strconv.Itoa(e.Students), strconv.Itoa(e.Submitted), f(e.MeanPct), f(e.MedianPct), f(e.MaxPct)})
		}
	default:
		s.fail(w, r, c, http.StatusNotFound, "err.notfound")
		return
	}
	file := fmt.Sprintf("%s-%s-%s-%s.%s", strings.ToLower(strings.ReplaceAll(fleetSchool(c.Org), " ", "-")), base, d.From, d.To, ext)
	w.Header().Set("Content-Disposition", `attachment; filename="`+file+`"`)
	w.Header().Set("Cache-Control", "no-store")
	s.St.Audit(c.Org.ID, c.User.ID, "report.export", name)
	if ext == "csv" {
		w.Header().Set("Content-Type", "text/csv; charset=utf-8")
		w.Write([]byte("\xef\xbb\xbf"))
		cw := csv.NewWriter(w)
		cw.Write([]string{c.Org.Name, "UDISE " + c.Org.UDISE, title, d.From + " to " + d.To})
		cw.Write(head)
		for _, row := range rows {
			for i := range row {
				row[i] = csvSafe(row[i])
			}
			cw.Write(row)
		}
		cw.Flush()
		return
	}
	if ext != "pdf" {
		s.fail(w, r, c, http.StatusNotFound, "err.notfound")
		return
	}
	doc := pdf.New(c.Org.Name+"  "+title, "Khoj school dashboard")
	doc.Heading(title)
	doc.Line(fmt.Sprintf("%s  UDISE %s  %s", c.Org.Name, c.Org.UDISE, strings.TrimSpace(c.Org.District+" "+c.Org.State)))
	doc.Line(fmt.Sprintf("From %s to %s", d.From, d.To))
	if base == "usage" {
		doc.Line(fmt.Sprintf("Total %d computer minutes on %d days. Counts per lab and day only: nothing about any student.", d.Total, d.UsageDays))
	}
	if base == "health" {
		doc.Line(fmt.Sprintf("%d computers, %d not seen for 7 days.", d.Devices, d.Stale))
	}
	doc.Table(head, widths, rows)
	w.Header().Set("Content-Type", "application/pdf")
	w.Write(doc.Bytes(s.Now().In(c.Org.Location())))
}

// verified passes on fleet/'s verified report as it is.
func (s *Server) verified(w http.ResponseWriter, r *http.Request, c *Ctx, ext string) {
	if ext == "csv" || !s.Fleet.Connected() {
		s.fail(w, r, c, http.StatusNotFound, "err.fleet")
		return
	}
	from, to := s.reportRange(r, c)
	data, hdr, err := s.Fleet.Raw(s.ctx(r), http.MethodGet, integrations.VerifiedPath(ext, fleetSchool(c.Org), from, to), nil)
	if err != nil {
		log.Printf("fleet report: %v", err)
		s.fail(w, r, c, http.StatusBadGateway, "err.fleet")
		return
	}
	ct := "application/pdf"
	if ext == "json" {
		ct = "application/json"
	}
	if v := hdr.Get("Content-Type"); v != "" {
		ct = v
	}
	w.Header().Set("Content-Type", ct)
	w.Header().Set("Content-Disposition", `attachment; filename="verified-fleet-report-`+from+`-`+to+`.`+ext+`"`)
	w.Write(data)
}

// ---------- Teacher view ----------

type teachClass struct {
	Class store.Class
	Slots []string // "Lab 1, period 3 (mon wed)"
	Now   *store.Lab
}

type teachData struct {
	Classes   []teachClass
	Classroom string
	NowLab    *store.Lab
	NowClass  string
}

func (s *Server) teachPage(w http.ResponseWriter, r *http.Request, c *Ctx) {
	d := teachData{Classroom: s.Cfg.ClassroomURL}
	var teacher int64
	if c.Role() == store.RoleTeacher {
		teacher = c.User.ID
	}
	cls, _ := s.St.Classes(c.Org.ID, teacher)
	bs, _ := s.St.Bookings(c.Org.ID)
	ps, _ := s.St.Periods(c.Org.ID)
	labs, _ := s.St.Labs(c.Org.ID)
	pm := map[int64]store.Period{}
	for _, p := range ps {
		pm[p.ID] = p
	}
	now := s.Now().In(c.Org.Location())
	today := policy.Days[(int(now.Weekday())+6)%7]
	hm := now.Format("15:04")
	for _, cl := range cls {
		tc := teachClass{Class: cl}
		for _, b := range bs {
			if b.ClassID != cl.ID {
				continue
			}
			p := pm[b.PeriodID]
			days := make([]string, len(b.Days))
			for i, dy := range b.Days {
				days[i] = tr(s.lang(r), "day."+dy)
			}
			tc.Slots = append(tc.Slots, fmt.Sprintf("%s, %s %s–%s, %s", b.LabName, p.Name, p.Start, p.Stop, strings.Join(days, " ")))
			if slices.Contains(b.Days, today) && hm >= p.Start && hm < p.Stop {
				for i := range labs {
					if labs[i].ID == b.LabID {
						tc.Now = &labs[i]
						if d.NowLab == nil {
							d.NowLab, d.NowClass = &labs[i], cl.Name
						}
					}
				}
			}
		}
		d.Classes = append(d.Classes, tc)
	}
	s.render(w, 200, "teach", s.page(r, c, "nav.teach", "teach", d))
}
