// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/roshanasingh4/khoj-os/school/internal/auth"
	"github.com/roshanasingh4/khoj-os/school/internal/store"
)

// demoOut is what the screenshot and e2e scripts read.
type demoOut struct {
	Base         string `json:"base"`
	AdminEmail   string `json:"admin_email"`
	TeacherEmail string `json:"teacher_email"`
	HeadEmail    string `json:"head_email"`
	LabEmail     string `json:"lab_email"`
	LabID        int64  `json:"lab_id"`
	Lab2ID       int64  `json:"lab2_id"`
	ClassID      int64  `json:"class_id"`
	StudentID    int64  `json:"student_id"`
	DeviceID     int64  `json:"device_id"`
	IssuedID     int64  `json:"issued_id"`
	PairURL      string `json:"pair_url"`
	ParentURL    string `json:"parent_url"`
	EnrolCode    string `json:"enrol_code"`
	InviteURL    string `json:"invite_url"`
	InviteCode   string `json:"invite_code"`
	EnrolURL     string `json:"enrol_url"`
	// With KHOJ_DEMO_LAB_SESSION=1 (the e2e run): a booking of 8 A in Computer lab 2 that started this minute,
	// and when it ends (RFC 3339, UTC); empty when it would cross midnight.
	SessionEnd   string `json:"session_end,omitempty"`
	SessionClass string `json:"session_class,omitempty"`
}

// The demo school and everyone in it are made up.
var demoPeriods = []struct{ name, start, stop string }{{"Period 1", "08:00", "08:40"}, {"Period 2", "08:40", "09:20"}, {"Period 3", "09:20", "10:00"},
	{"Period 4", "10:20", "11:00"}, {"Period 5", "11:00", "11:40"}, {"Period 6", "11:40", "12:20"}}

var demoClasses = []struct {
	name     string
	grade    int
	students []string
}{
	{"6 A", 6, []string{"Aarav Meena", "Anjali Saini", "Bhavna Jat", "Deepak Gurjar", "Farhan Qureshi", "Gauri Sharma", "Harsh Yadav", "Ishita Rathore", "Jyoti Bairwa", "Kunal Prajapat"}},
	{"7 B", 7, []string{"Asha Kumari", "Ravi Meena", "Sunita Choudhary", "Imran Khan", "Pooja Verma", "Mohit Saini", "Neha Kanwar", "Rahul Jangid", "Sakshi Joshi", "Tarun Mali", "Uma Regar", "Vikram Singh"}},
	{"8 A", 8, []string{"Amit Kumawat", "Bharti Swami", "Chetan Sain", "Divya Agarwal", "Gopal Dhakad", "Kavita Nayak", "Lokesh Bunkar", "Manisha Rawat"}},
}

func seedDemo(st *store.Store, key *auth.Key, base, out string) error {
	email, pw := os.Getenv("KHOJ_DEMO_EMAIL"), os.Getenv("KHOJ_DEMO_PASSWORD")
	if email == "" || pw == "" {
		return errors.New("set KHOJ_DEMO_EMAIL and KHOJ_DEMO_PASSWORD")
	}
	if n, _ := st.CountUsers(); n > 0 {
		return errors.New("the database is not empty")
	}
	now := st.Now()
	hash, err := auth.HashPassword(pw)
	if err != nil {
		return err
	}
	o := demoOut{Base: base, AdminEmail: email, TeacherEmail: "teacher." + email, HeadEmail: "head." + email, LabEmail: "lab." + email}
	org, err := st.CreateOrg(store.Org{Name: "Government Senior Secondary School, Rampura", UDISE: "08120300101", District: "Jaipur", State: "Rajasthan",
		ParentURL: "https://dashboard.example.org/"})
	if err != nil {
		return err
	}
	users := map[string]int64{}
	for _, u := range []struct{ email, name, role string }{
		{o.AdminEmail, "Kiran Joshi", store.RoleAdmin}, {o.TeacherEmail, "Meena Sharma", store.RoleTeacher},
		{o.HeadEmail, "Rajendra Verma", store.RoleHead}, {o.LabEmail, "Sanjay Gupta", store.RoleLab},
	} {
		id, err := st.CreateUser(u.email, u.name, hash)
		if err != nil {
			return err
		}
		if err := st.AddMember(org, id, u.role); err != nil {
			return err
		}
		users[u.role] = id
	}
	admin := users[store.RoleAdmin]
	if h, err := auth.HashPIN("4826", auth.AdminPINIterations); err == nil {
		st.SetAdminPIN(org, h)
	}

	lab1, err := st.CreateLab(org, "Computer lab 1", "Room 12")
	if err != nil {
		return err
	}
	lab2, _ := st.CreateLab(org, "Computer lab 2", "Room 14")
	o.Lab2ID = lab2
	st.SetLabUpdates(org, lab1, "stable", false, 1)
	st.SetLabUpdates(org, lab2, "stable", false, 2)
	st.SetOpenRing(org, 1)
	o.LabID = lab1

	classIDs := []int64{}
	for ci, c := range demoClasses {
		cid, err := st.CreateClass(org, c.name, c.grade)
		if err != nil {
			return err
		}
		classIDs = append(classIDs, cid)
		for i, n := range c.students {
			ph := ""
			if i%4 != 3 {
				ph, _ = auth.HashPIN(fmt.Sprintf("%04d", 3917+i*137+ci), auth.StudentPINIterations)
			}
			sid, err := st.AddStudent(org, cid, n, strconv.Itoa(i+1), ph)
			if err != nil {
				return err
			}
			if i%3 == 0 {
				st.SetStudentCard(org, sid, auth.HashToken(auth.Token(18)))
			}
			if ci == 1 && i == 0 {
				o.StudentID = sid
			}
		}
	}
	o.ClassID = classIDs[1]
	st.SetClassTeachers(org, classIDs[1], []int64{users[store.RoleTeacher]})
	st.SetClassTeachers(org, classIDs[0], []int64{users[store.RoleTeacher]})

	week := []string{"mon", "tue", "wed", "thu", "fri", "sat"}
	var periods []int64
	for _, p := range demoPeriods {
		id, err := st.CreatePeriod(store.Period{OrgID: org, Name: p.name, Start: p.start, Stop: p.stop, Days: week})
		if err != nil {
			return err
		}
		periods = append(periods, id)
	}
	st.SetBooking(org, lab1, classIDs[1], periods[2], []string{"mon", "wed", "fri"})
	st.SetBooking(org, lab1, classIDs[0], periods[1], []string{"tue", "thu"})
	st.SetBooking(org, lab2, classIDs[2], periods[3], week)
	st.SetBooking(org, lab2, classIDs[0], periods[4], []string{"mon", "wed"})
	if os.Getenv("KHOJ_DEMO_LAB_SESSION") == "1" {
		// A short lab session now, so the e2e run sees a lab computer get the class's roster with valid_until at
		// the booking's end, and then lose it (compliance K2). It ends 90 to 150 s from now, on a minute.
		loc := store.Org{}.Location()
		if o2, err := st.Org(org); err == nil {
			loc = o2.Location()
		}
		now := time.Now().In(loc)
		start := now.Truncate(time.Minute)
		end := start.Add(2 * time.Minute)
		if end.Sub(now) < 90*time.Second {
			end = end.Add(time.Minute)
		}
		clash := false // another period's start or end inside the session would come first as valid_until
		for _, p := range demoPeriods {
			for _, t := range []string{p.start, p.stop} {
				if t >= start.Format("15:04") && t <= end.Format("15:04") {
					clash = true
				}
			}
		}
		if end.Day() == start.Day() && !clash {
			id, err := st.CreatePeriod(store.Period{OrgID: org, Name: "Lab session (test)", Start: start.Format("15:04"), Stop: end.Format("15:04"),
				Days: []string{"mon", "tue", "wed", "thu", "fri", "sat", "sun"}})
			if err != nil {
				return err
			}
			st.SetBooking(org, lab2, classIDs[2], id, []string{"mon", "tue", "wed", "thu", "fri", "sat", "sun"})
			o.SessionEnd, o.SessionClass = end.UTC().Format(time.RFC3339), demoClasses[2].name
		}
	}

	st.SetRule(org, "school", 0, 0, `{"safe_search":true,"blocked_sites":["*.example-games.com"],"run_hours":[{"days":["mon","tue","wed","thu","fri","sat"],"start":"07:30","end":"17:00"}]}`, admin)
	st.SetRule(org, "lab", lab1, 0, `{"lab_mode":true,"lab_my_work":"hub","allowed_apps":["khoj-browser","khoj-books","khoj-tutor","khoj-coding","khoj-typing"]}`, admin)
	st.SetRule(org, "class", classIDs[1], periods[2], `{"allowed_sites_only":true,"allowed_sites":["ncert.nic.in","diksha.gov.in"],"app_rules":{"khoj-coding":{"daily_limit_minutes":30}}}`, users[store.RoleTeacher])

	versions := []string{"2026.12.2", "2026.12.2", "2026.12.2", "2026.12.1"}
	for i := 1; i <= 20; i++ {
		lab, name := lab1, fmt.Sprintf("Lab 1 PC %02d", i)
		if i > 12 {
			lab, name = lab2, fmt.Sprintf("Lab 2 PC %02d", i-12)
		}
		id, err := st.EnrolDevice(org, lab, fmt.Sprintf("demo-hw-%04d-%s", i, auth.Token(6)), name, store.OwnLab, auth.HashToken(auth.Token(24)))
		if err != nil {
			return err
		}
		if i == 1 {
			o.DeviceID = id
		}
		st.SetUpdateStatus(id, versions[i%4], "stable", "idle", "", now.Add(-time.Duration(i%7) * time.Hour))
		seen := now.Add(-time.Duration(i%5) * time.Minute)
		if i%7 == 0 {
			seen = now.Add(-time.Duration(i) * time.Hour)
		}
		if i == 19 {
			seen = now.AddDate(0, 0, -9)
		}
		st.DB.Exec(`UPDATE devices SET last_seen = ? WHERE id = ?`, seen.Unix(), id)
		days := map[string]int{}
		for d := 0; d < 21; d++ {
			day := now.AddDate(0, 0, -d)
			if day.Weekday() == time.Sunday {
				continue
			}
			days[day.Format("2006-01-02")] = 35 + (i*13+d*7)%80
		}
		st.SetUsage(id, days)
	}
	students, _ := st.Students(org, classIDs[2])
	for i := 0; i < 2 && i < len(students); i++ {
		id, err := st.EnrolDevice(org, 0, fmt.Sprintf("demo-home-%d-%s", i, auth.Token(6)), "Take-home "+strconv.Itoa(i+1), store.OwnIssued, auth.HashToken(auth.Token(24)))
		if err != nil {
			return err
		}
		st.UpdateDevice(org, id, "Take-home "+strconv.Itoa(i+1), 0, students[i].ID)
		st.SetUpdateStatus(id, "2026.12.2", "stable", "idle", "", now.Add(-3*time.Hour))
		if i == 0 {
			o.IssuedID = id
			tok := auth.Token(18)
			st.SetParentLink(org, id, auth.HashToken("parent:"+tok))
			o.ParentURL = base + "/parent/" + tok
		}
	}

	// An enrolment code for Lab 2 and three computers waiting to join it.
	code := auth.Code(8)
	st.CreateEnrolCode(store.EnrolCode{OrgID: org, LabID: lab2, Kind: store.KindCode, Hint: code[6:], Ownership: store.OwnLab, MaxUses: 40,
		ExpiresAt: now.Add(8 * time.Hour), Note: ""}, auth.HashToken("code:"+code), admin)
	o.EnrolCode = auth.GroupCode(code)
	o.EnrolURL = base + "/enrol?code=" + o.EnrolCode
	tok := auth.Token(32)
	st.CreateEnrolCode(store.EnrolCode{OrgID: org, LabID: lab1, Kind: store.KindToken, Hint: tok[len(tok)-4:], Ownership: store.OwnLab, MaxUses: 60,
		ExpiresAt: now.AddDate(0, 0, 14), Note: "image"}, auth.HashToken("token:"+tok), admin)
	st.SetLabPairing(org, lab2, now.Add(30*time.Minute))
	for i, m := range []string{"417093", "268551", "903214"} {
		link := auth.Token(16)
		st.CreatePair(store.Pair{OrgID: org, LabID: lab2, HWID: fmt.Sprintf("demo-new-%d-%s", i, auth.Token(6)), Name: fmt.Sprintf("khoj-pc-%s", auth.Code(4)),
			Ownership: store.OwnLab, Match: m, Source: "lan", ExpiresAt: now.Add(15 * time.Minute)}, auth.HashToken(auth.Token(32)), auth.HashToken(link))
		if i == 0 {
			o.PairURL = base + "/pair?c=" + link
		}
	}
	itok, icode := auth.Token(24), auth.Code(10)
	st.CreateInvite(org, admin, store.RoleTeacher, "Science teacher", auth.HashToken("invite:"+auth.NormCode(itok)), auth.HashToken("invite:"+icode), 7*24*time.Hour)
	o.InviteURL = base + "/join?t=" + itok
	o.InviteCode = auth.GroupCode(icode)
	st.Audit(org, admin, "school.create", "demo")

	b, _ := json.MarshalIndent(o, "", "  ")
	return os.WriteFile(out, append(b, '\n'), 0o600)
}
