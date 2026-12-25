// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package web

import (
	"fmt"
	"html/template"
	"net/smtp"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/roshanasingh4/khoj-os/school/internal/qr"
	"github.com/roshanasingh4/khoj-os/school/internal/store"
)

// Permissions. A teacher's class permissions are limited to their own
// classes by the handlers (see ownClass).
const (
	PermOrg       = "org.edit"       // school profile, admin PIN, audit log
	PermPeople    = "people.manage"  // invites and roles
	PermClasses   = "classes.manage" // make and delete classes, assign teachers
	PermClassView = "classes.view"   // see classes and rosters (teacher: own)
	PermRoster    = "roster.edit"    // students, PINs, cards, photos (teacher: own)
	PermLabs      = "labs.manage"    // labs, enrolment, approvals
	PermDevView   = "devices.view"
	PermDevEdit   = "devices.edit" // rename, move, release, parent links
	PermCmdBasic  = "cmd.basic"    // lock, unlock, message, add time
	PermCmdPower  = "cmd.power"    // restart, pause internet
	PermPolSchool = "policy.school"
	PermPolLab    = "policy.lab"
	PermPolClass  = "policy.class" // teacher: own classes
	PermPolDevice = "policy.device"
	PermTimetable = "timetable.edit"
	PermTimeView  = "timetable.view"
	PermExams     = "exams.manage"
	PermExamView  = "exams.view"
	PermUpdates   = "updates.manage"
	PermReports   = "reports.view"   // all reports and exports
	PermHealth    = "reports.health" // device health report
	PermTeach     = "teach"          // the teacher view
)

var rolePerms = map[string][]string{
	store.RoleAdmin: nil, // everything
	store.RoleHead:  {PermClassView, PermDevView, PermTimeView, PermExamView, PermReports, PermHealth},
	store.RoleTeacher: {PermClassView, PermRoster, PermDevView, PermCmdBasic, PermPolClass, PermTimeView, PermExamView,
		PermTeach},
	store.RoleLab: {PermClassView, PermLabs, PermDevView, PermDevEdit, PermCmdBasic, PermCmdPower, PermPolLab,
		PermPolDevice, PermTimetable, PermTimeView, PermUpdates, PermHealth},
}

// Can reports whether a role has a permission.
func Can(role, perm string) bool {
	if role == store.RoleAdmin {
		return true
	}
	for _, p := range rolePerms[role] {
		if p == perm {
			return true
		}
	}
	return false
}

// ownClass reports whether the viewer may act on a class: anyone with the
// permission, but a teacher only for their own classes.
func (s *Server) ownClass(c *Ctx, classID int64) bool {
	if c.Role() != store.RoleTeacher {
		return true
	}
	return s.St.Teaches(c.User.ID, classID)
}

// teacherLab reports whether a teacher has a class booked in a lab.
func (s *Server) teacherLab(c *Ctx, labID int64) bool {
	if c.Role() != store.RoleTeacher {
		return true
	}
	bs, _ := s.St.Bookings(c.Org.ID)
	for _, b := range bs {
		if b.LabID == labID && s.St.Teaches(c.User.ID, b.ClassID) {
			return true
		}
	}
	return false
}

// ---------- Mail ----------

// Mailer sends sign-in emails.
type Mailer interface {
	Send(to, subject, body string) error
}

// SMTP sends through a mail server (STARTTLS when offered).
type SMTP struct {
	Addr, User, Password, From string
}

// Send sends one message.
func (m SMTP) Send(to, subject, body string) error {
	host := strings.Split(m.Addr, ":")[0]
	var a smtp.Auth
	if m.User != "" {
		a = smtp.PlainAuth("", m.User, m.Password, host)
	}
	msg := "From: " + m.From + "\r\nTo: " + to + "\r\nSubject: " + subject +
		"\r\nMIME-Version: 1.0\r\nContent-Type: text/plain; charset=utf-8\r\n\r\n" + body
	return smtp.SendMail(m.Addr, a, m.From, []string{to}, []byte(msg))
}

// Dir writes each message to a file: for a hub with no mail server (an
// admin reads them) and for CI.
type Dir struct{ Path string }

// Send writes the message.
func (d Dir) Send(to, subject, body string) error {
	name := fmt.Sprintf("%d-%s.eml", time.Now().UnixNano(), strings.NewReplacer("@", "_at_", "/", "_").Replace(to))
	return os.WriteFile(filepath.Join(d.Path, name), []byte("To: "+to+"\nSubject: "+subject+"\n\n"+body), 0o600)
}

// ---------- QR ----------

// qrSVG draws text as a QR code (an inline SVG, as the CSP allows data
// images but not remote ones).
func qrSVG(text string) template.HTML {
	c, err := qr.Encode([]byte(text))
	if err != nil {
		return ""
	}
	return template.HTML(c.SVG()) // made here from our own modules, no user markup
}
