// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package web

import (
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/roshanasingh4/khoj-os/school/internal/auth"
	"github.com/roshanasingh4/khoj-os/school/internal/store"
)

func itoa(n int64) string { return strconv.FormatInt(n, 10) }

// fixture is one school with a lab, two classes (the teacher has only
// the first), a student, a period, a booking and a computer.
type fixture struct {
	org, lab, class, other, student, period, device int64
	emails                                          map[string]string
	token                                           string
}

func (e *env) fixture(name string) fixture {
	e.t.Helper()
	var f fixture
	f.org, f.emails = e.school(name)
	var err error
	if f.lab, err = e.st.CreateLab(f.org, "Lab 1", "Room 1"); err != nil {
		e.t.Fatal(err)
	}
	f.class, _ = e.st.CreateClass(f.org, "7 B", 7)
	f.other, _ = e.st.CreateClass(f.org, "8 A", 8)
	e.st.SetClassTeachers(f.org, f.class, []int64{e.userID(f.emails["teacher"])})
	f.student, _ = e.st.AddStudent(f.org, f.class, "Asha Kumari", "1", "")
	e.st.AddStudent(f.org, f.other, "Ravi Meena", "1", "")
	f.period, _ = e.st.CreatePeriod(store.Period{OrgID: f.org, Name: "Period 3", Start: "09:20", Stop: "10:00", Days: []string{"mon", "tue", "wed", "thu", "fri"}})
	e.st.SetBooking(f.org, f.lab, f.class, f.period, []string{"wed"})
	hw := "hw-" + strings.ToLower(strings.ReplaceAll(name, " ", "")) + "-01"
	f.token = e.enrol(e.code(f.org, f.lab, 5, time.Hour), hw)
	f.device = e.deviceByHW(f.org, hw).ID
	return f
}

func TestRolePermissions(t *testing.T) {
	e := newEnv(t)
	f := e.fixture("North School")
	c, l, d, s := itoa(f.class), itoa(f.lab), itoa(f.device), itoa(f.student)
	type check struct {
		method, path string
		form         url.Values
		want         map[string]int // role -> status; missing roles get 404
	}
	ok := func(roles ...string) map[string]int {
		m := map[string]int{"admin": 200}
		for _, r := range roles {
			m[r] = 200
		}
		return m
	}
	checks := []check{
		{"GET", "/school", nil, ok()},
		{"GET", "/people", nil, ok()},
		{"GET", "/classes", nil, ok("head", "teacher", "lab")},
		{"GET", "/classes/" + c, nil, ok("head", "teacher", "lab")},
		{"GET", "/students/" + s, nil, ok("head", "teacher", "lab")},
		{"GET", "/labs", nil, ok("head", "teacher", "lab")},
		{"GET", "/labs/" + l, nil, ok("head", "teacher", "lab")},
		{"GET", "/devices/" + d, nil, ok("head", "teacher", "lab")},
		{"GET", "/enrolment", nil, ok("lab")},
		{"GET", "/rules", nil, ok("head", "teacher", "lab")},
		{"GET", "/timetable", nil, ok("head", "teacher", "lab")},
		{"GET", "/exams", nil, ok("head", "teacher")},
		{"GET", "/updates", nil, ok("lab")},
		{"GET", "/reports", nil, ok("head", "lab")},
		{"GET", "/reports/usage.csv", nil, ok("head")},
		{"GET", "/reports/health.csv", nil, ok("head", "lab")},
		{"GET", "/teach", nil, ok("teacher")},
		// Writes (303 on success).
		{"POST", "/labs", url.Values{"name": {"New lab"}}, map[string]int{"admin": 303, "lab": 303}},
		{"POST", "/classes", url.Values{"name": {"9 C"}, "grade": {"9"}}, map[string]int{"admin": 303}},
		{"POST", "/classes/" + c + "/students", url.Values{"name": {"New Student"}, "roll": {"99"}}, map[string]int{"admin": 303, "teacher": 303}},
		{"POST", "/rules/school/0", url.Values{"set_safe_search": {"1"}, "safe_search": {"1"}}, map[string]int{"admin": 303, "head": 404, "teacher": 404, "lab": 404}},
		{"POST", "/rules/lab/" + l, url.Values{"set_lab_mode": {"1"}, "lab_mode": {"1"}}, map[string]int{"admin": 303, "lab": 303, "head": 404, "teacher": 404}},
		{"POST", "/rules/class/" + c, url.Values{"set_safe_search": {"1"}}, map[string]int{"admin": 303, "teacher": 303, "head": 404, "lab": 404}},
		{"POST", "/labs/" + l + "/command", url.Values{"type": {"lock"}}, map[string]int{"admin": 303, "teacher": 303, "lab": 303}},
		{"POST", "/labs/" + l + "/command", url.Values{"type": {"restart"}}, map[string]int{"admin": 303, "lab": 303}},
		{"POST", "/updates/ring", url.Values{"ring": {"2"}}, map[string]int{"admin": 303, "lab": 303}},
		{"POST", "/people/invite", url.Values{"role": {"teacher"}}, map[string]int{"admin": 200}},
		{"POST", "/school", url.Values{"name": {"North School"}}, map[string]int{"admin": 303}},
		{"POST", "/labs/" + l + "/codes", url.Values{"uses": {"1"}, "hours": {"1"}, "ownership": {"school_lab"}}, map[string]int{"admin": 200, "lab": 200}},
	}
	for _, role := range []string{"admin", "head", "teacher", "lab"} {
		b := e.browser()
		b.login(f.emails[role])
		for _, ch := range checks {
			want, okk := ch.want[role]
			if !okk {
				want = 404
			}
			var code int
			if ch.method == "GET" {
				req, _ := http.NewRequest("GET", e.ts.URL+ch.path, nil)
				code, _, _ = b.do(req)
			} else {
				form := url.Values{}
				for k, v := range ch.form {
					form[k] = v
				}
				if form.Get("roll") != "" {
					form.Set("roll", role) // one new student per role
				}
				code, _ = b.post(ch.path, form)
			}
			if code != want {
				t.Errorf("%s %s %s: got %d, want %d", role, ch.method, ch.path, code, want)
			}
		}
	}
}

func TestTeacherOnlyOwnClasses(t *testing.T) {
	e := newEnv(t)
	f := e.fixture("North School")
	b := e.browser()
	b.login(f.emails["teacher"])
	other := itoa(f.other)
	for _, p := range []string{"/classes/" + other, "/rules/class/" + other} {
		if code, _ := b.get(p); code != 404 {
			t.Errorf("GET %s: %d", p, code)
		}
	}
	if code, _ := b.post("/classes/"+other+"/students", url.Values{"name": {"X"}, "roll": {"5"}}); code != 404 {
		t.Errorf("add student to another class: %d", code)
	}
	if code, _ := b.post("/rules/class/"+other, url.Values{"set_safe_search": {"1"}}); code != 404 {
		t.Errorf("rule for another class: %d", code)
	}
	// The class list holds only their class.
	_, body := b.get("/classes")
	if !strings.Contains(body, "7 B") || strings.Contains(body, "8 A") {
		t.Error("teacher sees another class in the list")
	}
	// A lab their class is not booked in cannot be commanded.
	lab2, _ := e.st.CreateLab(f.org, "Lab 2", "")
	if code, _ := b.post("/labs/"+itoa(lab2)+"/command", url.Values{"type": {"lock"}}); code != 404 {
		t.Errorf("command another lab: %d", code)
	}
}

// TestIDOR: an admin of one school gets 404 for every id of another.
func TestIDOR(t *testing.T) {
	e := newEnv(t)
	a := e.fixture("North School")
	bf := e.fixture("South School")
	ecode, _ := e.st.CreateEnrolCode(store.EnrolCode{OrgID: bf.org, LabID: bf.lab, Kind: store.KindCode, Hint: "XX", Ownership: store.OwnLab, MaxUses: 1,
		ExpiresAt: e.clock.Now().Add(time.Hour)}, codeHash(auth.Code(8)), 0)
	inv, _ := e.st.CreateInvite(bf.org, 0, "teacher", "", inviteHash(auth.Token(24)), inviteHash(auth.Code(10)), time.Hour)
	pair, _ := e.st.CreatePair(store.Pair{OrgID: bf.org, LabID: bf.lab, HWID: "hw-south-wait", Name: "PC", Ownership: store.OwnLab, Match: "123456",
		Source: "lan", ExpiresAt: e.clock.Now().Add(time.Hour)}, auth.HashToken("t"), auth.HashToken("l"))
	southAdmin := e.userID(bf.emails["admin"])

	b := e.browser()
	b.login(a.emails["admin"])
	gets := []string{
		"/classes/" + itoa(bf.class), "/students/" + itoa(bf.student), "/students/" + itoa(bf.student) + "/photo",
		"/labs/" + itoa(bf.lab), "/devices/" + itoa(bf.device), "/rules/lab/" + itoa(bf.lab), "/rules/class/" + itoa(bf.class),
		"/rules/device/" + itoa(bf.device), "/classes/" + itoa(bf.class) + "/roster.csv",
	}
	for _, p := range gets {
		req, _ := http.NewRequest("GET", e.ts.URL+p, nil)
		if code, _, _ := b.do(req); code != 404 {
			t.Errorf("GET %s: %d", p, code)
		}
	}
	posts := map[string]url.Values{
		"/classes/" + itoa(bf.class):                {"name": {"x"}, "grade": {"1"}},
		"/classes/" + itoa(bf.class) + "/delete":    {"confirm": {"yes"}},
		"/classes/" + itoa(bf.class) + "/students":  {"name": {"x"}, "roll": {"9"}},
		"/classes/" + itoa(bf.class) + "/pins":      {"all": {"1"}},
		"/classes/" + itoa(bf.class) + "/cards":     {},
		"/classes/" + itoa(bf.class) + "/teachers":  {"teacher": {itoa(southAdmin)}},
		"/students/" + itoa(bf.student):             {"name": {"x"}, "roll": {"9"}},
		"/students/" + itoa(bf.student) + "/delete": {},
		"/labs/" + itoa(bf.lab):                     {"name": {"x"}},
		"/labs/" + itoa(bf.lab) + "/delete":         {"confirm": {"yes"}},
		"/labs/" + itoa(bf.lab) + "/codes":          {"uses": {"1"}, "hours": {"1"}, "ownership": {"school_lab"}},
		"/labs/" + itoa(bf.lab) + "/file":           {"uses": {"1"}, "days": {"1"}, "ownership": {"school_lab"}, "kind": {"usb"}},
		"/labs/" + itoa(bf.lab) + "/pairing":        {"open": {"1"}},
		"/labs/" + itoa(bf.lab) + "/command":        {"type": {"lock"}},
		"/labs/" + itoa(bf.lab) + "/exam":           {"minutes": {"30"}},
		"/devices/" + itoa(bf.device):               {"name": {"x"}},
		"/devices/" + itoa(bf.device) + "/command":  {"type": {"lock"}},
		"/devices/" + itoa(bf.device) + "/release":  {"confirm": {"yes"}},
		"/devices/" + itoa(bf.device) + "/parent":   {},
		"/rules/lab/" + itoa(bf.lab):                {"set_lab_mode": {"1"}},
		"/rules/device/" + itoa(bf.device):          {"set_lab_mode": {"1"}},
		"/codes/" + itoa(ecode) + "/revoke":         {},
		"/people/invites/" + itoa(inv) + "/revoke":  {},
		"/people/" + itoa(southAdmin) + "/role":     {"role": {"teacher"}},
		"/people/" + itoa(southAdmin) + "/remove":   {},
		"/updates/labs/" + itoa(bf.lab):             {"channel": {"beta"}, "ring": {"1"}},
	}
	for p, form := range posts {
		if code, _ := b.post(p, form); code != 404 {
			t.Errorf("POST %s: %d", p, code)
		}
	}
	// Moving our own computer into their lab, or giving it their student.
	if code, _ := b.post("/devices/"+itoa(a.device), url.Values{"name": {"PC"}, "lab": {itoa(bf.lab)}}); code != 404 {
		t.Errorf("move into another school's lab: %d", code)
	}
	if code, _ := b.post("/timetable/bookings", url.Values{"lab": {itoa(a.lab)}, "class": {itoa(bf.class)}, "period": {itoa(a.period)}, "days": {"mon"}}); code != 404 {
		t.Errorf("book another school's class: %d", code)
	}
	if code, _ := b.post("/approvals", url.Values{"pair": {itoa(pair)}, "action": {"approve"}, "back": {"/enrolment"}}); code != 303 {
		t.Errorf("approvals: %d", code)
	}
	if p, _ := e.st.Pair(bf.org, pair); p.State != "waiting" {
		t.Errorf("another school's request was approved: %s", p.State)
	}
	// Nothing in the other school changed.
	if cl, _ := e.st.Class(bf.org, bf.class); cl.Name != "7 B" {
		t.Errorf("class renamed: %s", cl.Name)
	}
	if d, _ := e.st.Device(bf.org, bf.device); d.Released || d.Name != "PC 01" {
		t.Errorf("device changed: %+v", d)
	}
	if m, _ := e.st.Member(bf.org, southAdmin); m.Role != "admin" {
		t.Errorf("role changed: %s", m.Role)
	}
	if n, _ := e.st.Commands(bf.org, bf.device, 10); len(n) != 0 {
		t.Errorf("command reached another school: %d", len(n))
	}
	// A device token is for its own school only.
	status, out, _ := e.api("GET", "config", bf.token, nil)
	if status != 200 || out["school"].(map[string]any)["name"] != "South School" {
		t.Errorf("config: %d %v", status, out["school"])
	}
}
