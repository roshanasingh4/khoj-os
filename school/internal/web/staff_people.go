// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package web

import (
	"bytes"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/roshanasingh4/khoj-os/school/internal/auth"
	"github.com/roshanasingh4/khoj-os/school/internal/store"
)

func (s *Server) routesStaff(m *http.ServeMux) {
	m.HandleFunc("GET /{$}", s.staff("", s.overview))
	m.HandleFunc("GET /school", s.staff(PermOrg, s.schoolPage))
	m.HandleFunc("POST /school", s.staff(PermOrg, s.schoolPost))
	m.HandleFunc("POST /school/pin", s.staff(PermOrg, s.adminPINPost))
	m.HandleFunc("POST /school/photos", s.staff(PermOrg, s.photosPost))
	m.HandleFunc("GET /people", s.staff(PermPeople, s.peoplePage))
	m.HandleFunc("POST /people/invite", s.staff(PermPeople, s.invitePost))
	m.HandleFunc("POST /people/invites/{id}/revoke", s.staff(PermPeople, s.inviteRevoke))
	m.HandleFunc("POST /people/{uid}/role", s.staff(PermPeople, s.rolePost))
	m.HandleFunc("POST /people/{uid}/remove", s.staff(PermPeople, s.memberRemove))
	m.HandleFunc("GET /account", s.staff("", s.accountPage))
	m.HandleFunc("POST /account/password", s.staff("", s.passwordPost))

	m.HandleFunc("GET /classes", s.staff(PermClassView, s.classesPage))
	m.HandleFunc("POST /classes", s.staff(PermClasses, s.classCreate))
	m.HandleFunc("GET /classes/{id}", s.staff(PermClassView, s.classPage))
	m.HandleFunc("POST /classes/{id}", s.staff(PermClasses, s.classUpdate))
	m.HandleFunc("POST /classes/{id}/delete", s.staff(PermClasses, s.classDelete))
	m.HandleFunc("POST /classes/{id}/teachers", s.staff(PermClasses, s.classTeachers))
	m.HandleFunc("POST /classes/{id}/students", s.staff(PermRoster, s.studentAdd))
	m.HandleFunc("POST /classes/{id}/import", s.staff(PermRoster, s.rosterImport))
	m.HandleFunc("GET /classes/{id}/roster.csv", s.staff(PermRoster, s.rosterCSV))
	m.HandleFunc("POST /classes/{id}/cards", s.staff(PermRoster, s.cardsPost))
	m.HandleFunc("POST /classes/{id}/pins", s.staff(PermRoster, s.pinsPost))
	m.HandleFunc("GET /students/{id}", s.staff(PermClassView, s.studentPage))
	m.HandleFunc("POST /students/{id}", s.staff(PermRoster, s.studentUpdate))
	m.HandleFunc("POST /students/{id}/photo", s.staff(PermRoster, s.photoPost))
	m.HandleFunc("GET /students/{id}/photo", s.staff(PermClassView, s.photoGet))
	m.HandleFunc("POST /students/{id}/delete", s.staff(PermRoster, s.studentDelete))

	s.routesLabs(m)
	s.routesRules(m)
	s.routesImpact(m)
}

// ---------- Overview ----------

type overviewData struct {
	Labs     []store.Lab
	Devices  int
	Online   int
	Waiting  int
	Classes  int
	Students int
	Periods  []store.Period
	Now      string // the period running now
	Bookings map[string]string
	Health   map[string]int
	Fleet    bool
	Today    string
}

func (s *Server) overview(w http.ResponseWriter, r *http.Request, c *Ctx) {
	if c.Role() == store.RoleTeacher {
		http.Redirect(w, r, "/teach", http.StatusSeeOther)
		return
	}
	d := overviewData{Bookings: map[string]string{}, Health: map[string]int{}}
	d.Labs, _ = s.St.Labs(c.Org.ID)
	for _, l := range d.Labs {
		d.Devices += l.Devices
		d.Online += l.Online
	}
	ps, _ := s.St.Pairs(c.Org.ID)
	d.Waiting = len(ps)
	cls, _ := s.St.Classes(c.Org.ID, 0)
	d.Classes = len(cls)
	for _, cl := range cls {
		d.Students += cl.Students
	}
	d.Periods, _ = s.St.Periods(c.Org.ID)
	now := s.Now().In(c.Org.Location())
	today := []string{"sun", "mon", "tue", "wed", "thu", "fri", "sat"}[now.Weekday()]
	d.Today = today
	hm := now.Format("15:04")
	var todays []store.Period
	for _, p := range d.Periods {
		if slices.Contains(p.Days, today) {
			todays = append(todays, p)
			if hm >= p.Start && hm < p.Stop {
				d.Now = p.Name
			}
		}
	}
	d.Periods = todays
	bs, _ := s.St.Bookings(c.Org.ID)
	for _, b := range bs {
		if slices.Contains(b.Days, today) {
			d.Bookings[fmt.Sprintf("%d:%d", b.LabID, b.PeriodID)] = b.ClassName
		}
	}
	if s.Fleet.Connected() {
		d.Fleet = true
		if fl, err := s.Fleet.Devices(s.ctx(r), fleetSchool(c.Org)); err == nil {
			for _, f := range fl {
				d.Health[f.Health]++
			}
		}
	}
	s.render(w, 200, "overview", s.page(r, c, "nav.overview", "overview", d))
}

// fleetSchool is how fleet/ names the school: its UDISE code, else our id.
func fleetSchool(o store.Org) string {
	if o.UDISE != "" {
		return o.UDISE
	}
	return schoolID(o)
}

// ---------- School profile ----------

type schoolData struct {
	Org     store.Org
	HasPIN  bool
	Audit   []store.AuditEntry
	KeyFP   string
	Admins  int
	Members int
	Impact  impactData
}

func (s *Server) schoolPage(w http.ResponseWriter, r *http.Request, c *Ctx) {
	d := schoolData{Org: c.Org, HasPIN: s.St.AdminPIN(c.Org.ID) != "", KeyFP: auth.Fingerprint(s.Key.Public), Impact: s.impactState()}
	d.Audit, _ = s.St.AuditLog(c.Org.ID, 50)
	s.render(w, 200, "school", s.page(r, c, "nav.school", "school", d))
}

func (s *Server) schoolPost(w http.ResponseWriter, r *http.Request, c *Ctx) {
	o := c.Org
	o.Name = clean(r.FormValue("name"), 120)
	o.UDISE = clean(r.FormValue("udise"), 11)
	o.District = clean(r.FormValue("district"), 80)
	o.State = clean(r.FormValue("state"), 80)
	o.ParentURL = clean(r.FormValue("parent_url"), 300)
	if o.Name == "" || (o.UDISE != "" && !validUDISE(o.UDISE)) ||
		(o.ParentURL != "" && !strings.HasPrefix(o.ParentURL, "https://") && !strings.HasPrefix(o.ParentURL, "http://")) {
		p := s.page(r, c, "nav.school", "school", schoolData{Org: o, KeyFP: auth.Fingerprint(s.Key.Public)})
		p.Error = "err.school"
		s.render(w, http.StatusBadRequest, "school", p)
		return
	}
	if err := s.St.UpdateOrg(o); s.notFound(w, r, c, err) {
		return
	}
	s.St.Audit(c.Org.ID, c.User.ID, "school.update", o.Name)
	done(w, r, "/school", "saved")
}

func (s *Server) adminPINPost(w http.ResponseWriter, r *http.Request, c *Ctx) {
	pin := strings.TrimSpace(r.FormValue("pin"))
	if auth.WeakPIN(pin) || pin != strings.TrimSpace(r.FormValue("confirm")) {
		p := s.page(r, c, "nav.school", "school", schoolData{Org: c.Org, HasPIN: s.St.AdminPIN(c.Org.ID) != "", KeyFP: auth.Fingerprint(s.Key.Public)})
		p.Error = "err.adminpin"
		s.render(w, http.StatusBadRequest, "school", p)
		return
	}
	h, err := auth.HashPIN(pin, auth.AdminPINIterations)
	if err == nil {
		err = s.St.SetAdminPIN(c.Org.ID, h)
	}
	if s.notFound(w, r, c, err) {
		return
	}
	s.St.Audit(c.Org.ID, c.User.ID, "school.adminpin")
	done(w, r, "/school", "pinset")
}

// ---------- People ----------

type peopleData struct {
	Members []store.Membership
	Invites []store.Invite
	New     *newInvite
}

type newInvite struct {
	Role string
	Link string
	Code string
}

func (s *Server) peopleData(c *Ctx) peopleData {
	var d peopleData
	d.Members, _ = s.St.Members(c.Org.ID)
	d.Invites, _ = s.St.Invites(c.Org.ID)
	return d
}

func (s *Server) peoplePage(w http.ResponseWriter, r *http.Request, c *Ctx) {
	s.render(w, 200, "people", s.page(r, c, "nav.people", "people", s.peopleData(c)))
}

const inviteTTL = 7 * 24 * time.Hour

func (s *Server) invitePost(w http.ResponseWriter, r *http.Request, c *Ctx) {
	role := r.FormValue("role")
	if !store.ValidRole(role) {
		s.fail(w, r, c, http.StatusBadRequest, "err.role")
		return
	}
	tok, code := auth.Token(24), auth.Code(10)
	if _, err := s.St.CreateInvite(c.Org.ID, c.User.ID, role, clean(r.FormValue("note"), 80), inviteHash(tok), inviteHash(code), inviteTTL); s.notFound(w, r, c, err) {
		return
	}
	s.St.Audit(c.Org.ID, c.User.ID, "invite.create", "@role."+role)
	d := s.peopleData(c)
	d.New = &newInvite{Role: role, Link: s.baseURL(r) + "/join?t=" + tok, Code: auth.GroupCode(code)}
	p := s.page(r, c, "nav.people", "people", d)
	p.Flash = "ok.invite"
	s.render(w, 200, "people", p)
}

func (s *Server) inviteRevoke(w http.ResponseWriter, r *http.Request, c *Ctx) {
	if err := s.St.RevokeInvite(c.Org.ID, id(r, "id")); s.notFound(w, r, c, err) {
		return
	}
	done(w, r, "/people", "revoked")
}

func (s *Server) rolePost(w http.ResponseWriter, r *http.Request, c *Ctx) {
	uid, role := id(r, "uid"), r.FormValue("role")
	m, err := s.St.Member(c.Org.ID, uid)
	if s.notFound(w, r, c, err) {
		return
	}
	if !store.ValidRole(role) {
		s.fail(w, r, c, http.StatusBadRequest, "err.role")
		return
	}
	if m.Role == store.RoleAdmin && role != store.RoleAdmin {
		if n, _ := s.St.CountAdmins(c.Org.ID); n <= 1 {
			s.fail(w, r, c, http.StatusConflict, "err.lastadmin")
			return
		}
	}
	if err := s.St.AddMember(c.Org.ID, uid, role); s.notFound(w, r, c, err) {
		return
	}
	s.St.Audit(c.Org.ID, c.User.ID, "member.role", m.Name, "@role."+role)
	done(w, r, "/people", "saved")
}

func (s *Server) memberRemove(w http.ResponseWriter, r *http.Request, c *Ctx) {
	uid := id(r, "uid")
	m, err := s.St.Member(c.Org.ID, uid)
	if s.notFound(w, r, c, err) {
		return
	}
	if m.Role == store.RoleAdmin {
		if n, _ := s.St.CountAdmins(c.Org.ID); n <= 1 {
			s.fail(w, r, c, http.StatusConflict, "err.lastadmin")
			return
		}
	}
	if err := s.St.RemoveMember(c.Org.ID, uid); s.notFound(w, r, c, err) {
		return
	}
	s.St.Audit(c.Org.ID, c.User.ID, "member.remove", m.Name)
	done(w, r, "/people", "removed")
}

func (s *Server) accountPage(w http.ResponseWriter, r *http.Request, c *Ctx) {
	s.render(w, 200, "account", s.page(r, c, "nav.account", "account", nil))
}

func (s *Server) passwordPost(w http.ResponseWriter, r *http.Request, c *Ctx) {
	bad := func(msg string) {
		p := s.page(r, c, "nav.account", "account", nil)
		p.Error = msg
		s.render(w, http.StatusBadRequest, "account", p)
	}
	if !s.loginEmail.Allow("pw:" + strconv.FormatInt(c.User.ID, 10)) {
		bad("err.ratelimit")
		return
	}
	if c.User.PassHash != "" && !auth.Verify(c.User.PassHash, r.FormValue("current")) {
		bad("err.current")
		return
	}
	pw := r.FormValue("password")
	if auth.CheckPassword(pw) != nil {
		bad("err.password")
		return
	}
	if pw != r.FormValue("confirm") {
		bad("err.confirm")
		return
	}
	h, err := auth.HashPassword(pw)
	if err == nil {
		err = s.St.SetPassword(c.User.ID, h)
	}
	if err != nil {
		bad("err.internal")
		return
	}
	s.St.DeleteUserSessions(c.User.ID)
	s.startSession(w, c.User.ID)
	done(w, r, "/account", "password")
}

// ---------- Classes ----------

type classesData struct {
	Classes []store.Class
	Members []store.Membership
}

func (s *Server) classesPage(w http.ResponseWriter, r *http.Request, c *Ctx) {
	var d classesData
	var teacher int64
	if c.Role() == store.RoleTeacher {
		teacher = c.User.ID
	}
	d.Classes, _ = s.St.Classes(c.Org.ID, teacher)
	d.Members, _ = s.St.Members(c.Org.ID)
	s.render(w, 200, "classes", s.page(r, c, "nav.classes", "classes", d))
}

func (s *Server) classCreate(w http.ResponseWriter, r *http.Request, c *Ctx) {
	name := clean(r.FormValue("name"), 40)
	grade, _ := strconv.Atoi(r.FormValue("grade"))
	if name == "" || grade < 0 || grade > 12 {
		s.fail(w, r, c, http.StatusBadRequest, "err.required")
		return
	}
	cid, err := s.St.CreateClass(c.Org.ID, name, grade)
	if s.notFound(w, r, c, err) {
		return
	}
	s.St.Audit(c.Org.ID, c.User.ID, "class.create", name)
	done(w, r, "/classes/"+strconv.FormatInt(cid, 10), "created")
}

type classData struct {
	Class    store.Class
	Students []store.Student
	Members  []store.Membership
	Import   *importResult
	Cards    []card
	PINs     []pinSlip
	Org      string
}

type card struct {
	Name, Roll, Class, Payload string
}

type pinSlip struct {
	Name, Roll, PIN string
}

func (s *Server) classLoad(w http.ResponseWriter, r *http.Request, c *Ctx) (classData, bool) {
	cid := id(r, "id")
	cl, err := s.St.Class(c.Org.ID, cid)
	if s.notFound(w, r, c, err) {
		return classData{}, false
	}
	if !s.ownClass(c, cid) {
		s.fail(w, r, c, http.StatusNotFound, "err.notfound")
		return classData{}, false
	}
	d := classData{Class: cl, Org: c.Org.Name}
	d.Students, _ = s.St.Students(c.Org.ID, cid)
	if Can(c.Role(), PermClasses) {
		d.Members, _ = s.St.Members(c.Org.ID)
	}
	return d, true
}

func (s *Server) classPage(w http.ResponseWriter, r *http.Request, c *Ctx) {
	d, ok := s.classLoad(w, r, c)
	if !ok {
		return
	}
	s.render(w, 200, "class", s.page(r, c, "nav.classes", "classes", d))
}

func (s *Server) classUpdate(w http.ResponseWriter, r *http.Request, c *Ctx) {
	name := clean(r.FormValue("name"), 40)
	grade, _ := strconv.Atoi(r.FormValue("grade"))
	if name == "" || grade < 0 || grade > 12 {
		s.fail(w, r, c, http.StatusBadRequest, "err.required")
		return
	}
	if err := s.St.UpdateClass(c.Org.ID, id(r, "id"), name, grade); s.notFound(w, r, c, err) {
		return
	}
	done(w, r, "/classes/"+r.PathValue("id"), "saved")
}

func (s *Server) classDelete(w http.ResponseWriter, r *http.Request, c *Ctx) {
	if r.FormValue("confirm") != "yes" {
		s.fail(w, r, c, http.StatusBadRequest, "err.confirmdelete")
		return
	}
	cl, err := s.St.Class(c.Org.ID, id(r, "id"))
	if s.notFound(w, r, c, err) {
		return
	}
	if err := s.St.DeleteClass(c.Org.ID, cl.ID); s.notFound(w, r, c, err) {
		return
	}
	s.St.Audit(c.Org.ID, c.User.ID, "class.delete", cl.Name)
	done(w, r, "/classes", "deleted")
}

func (s *Server) classTeachers(w http.ResponseWriter, r *http.Request, c *Ctx) {
	r.ParseForm()
	var ids []int64
	for _, v := range r.Form["teacher"] {
		if n, err := strconv.ParseInt(v, 10, 64); err == nil {
			ids = append(ids, n)
		}
	}
	if err := s.St.SetClassTeachers(c.Org.ID, id(r, "id"), ids); s.notFound(w, r, c, err) {
		return
	}
	done(w, r, "/classes/"+r.PathValue("id"), "saved")
}

// Student data rules: a name (up to 60 characters) and a roll number (up
// to 12). Nothing else is asked for. See school/DATA.md.
func validStudent(name, roll string) bool {
	return name != "" && roll != "" && utf8.RuneCountInString(name) <= 60 && len(roll) <= 12
}

func (s *Server) studentAdd(w http.ResponseWriter, r *http.Request, c *Ctx) {
	cid := id(r, "id")
	if !s.ownClass(c, cid) {
		s.fail(w, r, c, http.StatusNotFound, "err.notfound")
		return
	}
	name, roll := clean(r.FormValue("name"), 60), clean(r.FormValue("roll"), 12)
	if !validStudent(name, roll) {
		s.fail(w, r, c, http.StatusBadRequest, "err.student")
		return
	}
	_, err := s.St.AddStudent(c.Org.ID, cid, name, roll, "")
	if errors.Is(err, store.ErrConflict) {
		s.fail(w, r, c, http.StatusConflict, "err.rolltaken")
		return
	}
	if s.notFound(w, r, c, err) {
		return
	}
	done(w, r, "/classes/"+r.PathValue("id"), "added")
}

type importResult struct {
	Added, Updated int
	Errors         []string
}

// rosterImport reads a CSV with the columns roll and name (headers in any
// order; Hindi headers too), and optionally pin. Existing roll numbers
// are renamed, new ones added. Other columns are ignored and not stored.
func (s *Server) rosterImport(w http.ResponseWriter, r *http.Request, c *Ctx) {
	d, ok := s.classLoad(w, r, c)
	if !ok {
		return
	}
	f, _, err := r.FormFile("file")
	var data []byte
	if err == nil {
		data, err = io.ReadAll(io.LimitReader(f, 1<<20))
		f.Close()
	} else {
		data, err = []byte(r.FormValue("csv")), nil
	}
	res := &importResult{}
	if err != nil || len(bytes.TrimSpace(data)) == 0 {
		res.Errors = append(res.Errors, tr(s.lang(r), "import.empty"))
	} else {
		s.importRows(c, d.Class.ID, data, res)
	}
	s.St.Audit(c.Org.ID, c.User.ID, "roster.import", d.Class.Name, res.Added, res.Updated)
	d, _ = s.classLoad(w, r, c)
	d.Import = res
	s.render(w, 200, "class", s.page(r, c, "nav.classes", "classes", d))
}

func (s *Server) importRows(c *Ctx, classID int64, data []byte, res *importResult) {
	data = bytes.TrimPrefix(data, []byte("\xef\xbb\xbf"))
	rd := csv.NewReader(bytes.NewReader(data))
	rd.FieldsPerRecord = -1
	rd.TrimLeadingSpace = true
	rows, err := rd.ReadAll()
	if err != nil || len(rows) == 0 {
		res.Errors = append(res.Errors, "CSV: "+fmt.Sprint(err))
		return
	}
	col := map[string]int{"roll": -1, "name": -1, "pin": -1}
	for i, h := range rows[0] {
		switch strings.ToLower(strings.TrimSpace(h)) {
		case "roll", "roll no", "roll number", "roll_no", "रोल", "रोल नंबर", "रोल नं":
			col["roll"] = i
		case "name", "student", "student name", "नाम", "छात्र का नाम":
			col["name"] = i
		case "pin":
			col["pin"] = i
		}
	}
	if col["roll"] < 0 || col["name"] < 0 {
		res.Errors = append(res.Errors, "CSV: the first row needs the headings roll and name")
		return
	}
	if len(rows) > 501 {
		res.Errors = append(res.Errors, "CSV: at most 500 students at a time")
		return
	}
	existing, _ := s.St.Students(c.Org.ID, classID)
	byRoll := map[string]store.Student{}
	for _, st := range existing {
		byRoll[st.Roll] = st
	}
	get := func(row []string, k string) string {
		if i := col[k]; i >= 0 && i < len(row) {
			return strings.TrimSpace(row[i])
		}
		return ""
	}
	for n, row := range rows[1:] {
		name, roll, pin := clean(get(row, "name"), 61), clean(get(row, "roll"), 13), get(row, "pin")
		if name == "" && roll == "" {
			continue
		}
		if !validStudent(name, roll) {
			res.Errors = append(res.Errors, fmt.Sprintf("row %d: needs a name (60 characters at most) and a roll number (12 at most)", n+2))
			continue
		}
		var ph string
		if pin != "" {
			if auth.WeakPIN(pin) {
				res.Errors = append(res.Errors, fmt.Sprintf("row %d: PIN too easy, not set", n+2))
			} else {
				ph, _ = auth.HashPIN(pin, auth.StudentPINIterations)
			}
		}
		if st, ok := byRoll[roll]; ok {
			if st.Name != name {
				s.St.UpdateStudent(c.Org.ID, st.ID, name, roll)
			}
			if ph != "" {
				s.St.SetStudentPIN(c.Org.ID, st.ID, ph)
			}
			res.Updated++
			continue
		}
		if _, err := s.St.AddStudent(c.Org.ID, classID, name, roll, ph); err != nil {
			res.Errors = append(res.Errors, fmt.Sprintf("row %d: %v", n+2, err))
			continue
		}
		byRoll[roll] = store.Student{}
		res.Added++
	}
}

func (s *Server) rosterCSV(w http.ResponseWriter, r *http.Request, c *Ctx) {
	d, ok := s.classLoad(w, r, c)
	if !ok {
		return
	}
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="roster.csv"`)
	w.Write([]byte("\xef\xbb\xbf"))
	cw := csv.NewWriter(w)
	cw.Write([]string{"roll", "name", "has_pin", "has_card"})
	for _, st := range d.Students {
		cw.Write([]string{st.Roll, csvSafe(st.Name), strconv.FormatBool(st.HasPIN), strconv.FormatBool(st.HasCard)})
	}
	cw.Flush()
}

// csvSafe stops a spreadsheet from running a cell as a formula.
func csvSafe(s string) string {
	if s != "" && strings.ContainsRune("=+-@\t\r", rune(s[0])) {
		return "'" + s
	}
	return s
}

func cardPayload(studentID int64, secret string) string {
	return "KHOJCARD1:s" + strconv.FormatInt(studentID, 10) + ":" + secret
}

// cardsPost issues new sign-in cards (for the students chosen, or all),
// replacing old ones, and shows them once for printing.
func (s *Server) cardsPost(w http.ResponseWriter, r *http.Request, c *Ctx) {
	d, ok := s.classLoad(w, r, c)
	if !ok {
		return
	}
	only := r.FormValue("student")
	for _, st := range d.Students {
		if only != "" && only != strconv.FormatInt(st.ID, 10) {
			continue
		}
		secret := auth.Token(18)
		if err := s.St.SetStudentCard(c.Org.ID, st.ID, auth.HashToken(secret)); err != nil {
			continue
		}
		d.Cards = append(d.Cards, card{Name: st.Name, Roll: st.Roll, Class: d.Class.Name, Payload: cardPayload(st.ID, secret)})
	}
	s.St.Audit(c.Org.ID, c.User.ID, "roster.cards", d.Class.Name, len(d.Cards))
	s.render(w, 200, "cards", s.page(r, c, "cards.title", "classes", d))
}

// pinsPost gives new random PINs (for the students chosen, or those with
// none) and shows them once for printing.
func (s *Server) pinsPost(w http.ResponseWriter, r *http.Request, c *Ctx) {
	d, ok := s.classLoad(w, r, c)
	if !ok {
		return
	}
	only, all := r.FormValue("student"), r.FormValue("all") == "1"
	for _, st := range d.Students {
		if only != "" && only != strconv.FormatInt(st.ID, 10) {
			continue
		}
		if only == "" && !all && st.HasPIN {
			continue
		}
		pin := auth.RandomPIN(4)
		h, err := auth.HashPIN(pin, auth.StudentPINIterations)
		if err != nil || s.St.SetStudentPIN(c.Org.ID, st.ID, h) != nil {
			continue
		}
		d.PINs = append(d.PINs, pinSlip{Name: st.Name, Roll: st.Roll, PIN: pin})
	}
	s.St.Audit(c.Org.ID, c.User.ID, "roster.pins", d.Class.Name, len(d.PINs))
	s.render(w, 200, "pins", s.page(r, c, "pins.title", "classes", d))
}

type studentData struct {
	Student store.Student
	Class   store.Class
}

func (s *Server) studentLoad(w http.ResponseWriter, r *http.Request, c *Ctx) (store.Student, bool) {
	st, err := s.St.Student(c.Org.ID, id(r, "id"))
	if s.notFound(w, r, c, err) {
		return st, false
	}
	if !s.ownClass(c, st.ClassID) {
		s.fail(w, r, c, http.StatusNotFound, "err.notfound")
		return st, false
	}
	return st, true
}

func (s *Server) studentPage(w http.ResponseWriter, r *http.Request, c *Ctx) {
	st, ok := s.studentLoad(w, r, c)
	if !ok {
		return
	}
	cl, _ := s.St.Class(c.Org.ID, st.ClassID)
	s.render(w, 200, "student", s.page(r, c, "nav.classes", "classes", studentData{Student: st, Class: cl}))
}

func (s *Server) studentUpdate(w http.ResponseWriter, r *http.Request, c *Ctx) {
	st, ok := s.studentLoad(w, r, c)
	if !ok {
		return
	}
	name, roll := clean(r.FormValue("name"), 60), clean(r.FormValue("roll"), 12)
	if !validStudent(name, roll) {
		s.fail(w, r, c, http.StatusBadRequest, "err.student")
		return
	}
	err := s.St.UpdateStudent(c.Org.ID, st.ID, name, roll)
	if errors.Is(err, store.ErrConflict) {
		s.fail(w, r, c, http.StatusConflict, "err.rolltaken")
		return
	}
	if s.notFound(w, r, c, err) {
		return
	}
	if r.FormValue("clear_pin") == "1" {
		s.St.SetStudentPIN(c.Org.ID, st.ID, "")
	}
	done(w, r, "/students/"+r.PathValue("id"), "saved")
}

// photoPost stores a small JPEG (the computers show it on the sign-in
// screen). Larger or other images are refused: resize on the phone first.
func (s *Server) photoPost(w http.ResponseWriter, r *http.Request, c *Ctx) {
	st, ok := s.studentLoad(w, r, c)
	if !ok {
		return
	}
	if r.FormValue("remove") == "1" {
		s.St.SetStudentPhoto(c.Org.ID, st.ID, nil, "")
		s.St.Audit(c.Org.ID, c.User.ID, "student.photoremove", st.Roll)
		done(w, r, "/students/"+r.PathValue("id"), "photoremoved")
		return
	}
	if !c.Org.Photos { // compliance K1: only after a school admin turns photos on
		s.fail(w, r, c, http.StatusForbidden, "err.photosoff")
		return
	}
	f, _, err := r.FormFile("photo")
	if err != nil {
		s.fail(w, r, c, http.StatusBadRequest, "err.photo")
		return
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, 48<<10+1))
	if err != nil || len(b) > 48<<10 || http.DetectContentType(b) != "image/jpeg" {
		s.fail(w, r, c, http.StatusBadRequest, "err.photo")
		return
	}
	if err := s.St.SetStudentPhoto(c.Org.ID, st.ID, b, "image/jpeg"); s.notFound(w, r, c, err) {
		return
	}
	done(w, r, "/students/"+r.PathValue("id"), "photo")
}

func (s *Server) photoGet(w http.ResponseWriter, r *http.Request, c *Ctx) {
	st, ok := s.studentLoad(w, r, c)
	if !ok {
		return
	}
	if !c.Org.Photos {
		s.fail(w, r, c, http.StatusNotFound, "err.notfound")
		return
	}
	b, typ, err := s.St.StudentPhoto(c.Org.ID, st.ID)
	if s.notFound(w, r, c, err) {
		return
	}
	w.Header().Set("Content-Type", typ)
	w.Header().Set("Cache-Control", "private, no-store")
	w.Write(b)
}

func (s *Server) studentDelete(w http.ResponseWriter, r *http.Request, c *Ctx) {
	st, ok := s.studentLoad(w, r, c)
	if !ok {
		return
	}
	if err := s.St.DeleteStudent(c.Org.ID, st.ID); s.notFound(w, r, c, err) {
		return
	}
	s.St.Audit(c.Org.ID, c.User.ID, "student.delete", st.Roll)
	done(w, r, "/classes/"+strconv.FormatInt(st.ClassID, 10), "deleted")
}

// photosPost turns student photos on or off (compliance K1). On needs the
// admin to confirm that the notice to parents or lawful guardians names the photos; off
// deletes every photo.
func (s *Server) photosPost(w http.ResponseWriter, r *http.Request, c *Ctx) {
	on := r.FormValue("photos") == "on"
	if on && r.FormValue("notice") != "1" {
		s.fail(w, r, c, http.StatusBadRequest, "err.photosnotice")
		return
	}
	if err := s.St.SetPhotos(c.Org.ID, on); s.notFound(w, r, c, err) {
		return
	}
	s.St.Audit(c.Org.ID, c.User.ID, map[bool]string{true: "photos.on", false: "photos.off"}[on])
	done(w, r, "/school", "saved")
}
