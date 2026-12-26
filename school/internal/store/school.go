// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package store

import (
	"database/sql"
	"encoding/json"
	"strings"
	"time"
)

func unix(v int64) time.Time {
	if v == 0 {
		return time.Time{}
	}
	return time.Unix(v, 0)
}

func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}

// SetAdminPIN stores the hash of the PIN for local admin actions on the
// school's computers (pbkdf2-sha256, the guardian PIN format).
func (s *Store) SetAdminPIN(orgID int64, hash string) error {
	return affected(s.DB.Exec(`UPDATE orgs SET admin_pin_hash = ? WHERE id = ?`, hash, orgID))
}

// AdminPIN reads that hash.
func (s *Store) AdminPIN(orgID int64) string {
	var h string
	s.DB.QueryRow(`SELECT admin_pin_hash FROM orgs WHERE id = ?`, orgID).Scan(&h)
	return h
}

// ---------- Labs ----------

// Lab is a computer lab (or, for take-home computers, none).
type Lab struct {
	ID              int64
	OrgID           int64
	Name            string
	Room            string
	Channel         string
	UpdatesPaused   bool
	Ring            int
	HealthReports   bool // send daily health counts (beta programme), off by default
	RestoreOnReboot bool
	Guest           bool
	ExamUntil       time.Time
	ExamSites       []string
	PairUntil       time.Time
	Devices         int
	Online          int
}

const labCols = `l.id, l.org_id, l.name, l.room, l.channel, l.updates_paused, l.ring, l.health_reports, l.restore_on_reboot, l.guest, l.exam_until, l.exam_sites, l.pair_until,
	(SELECT COUNT(*) FROM devices d WHERE d.lab_id = l.id AND d.released = 0),
	(SELECT COUNT(*) FROM devices d WHERE d.lab_id = l.id AND d.released = 0 AND d.last_seen > ?)`

func (s *Store) scanLab(sc interface{ Scan(...any) error }) (Lab, error) {
	var l Lab
	var paused, health, restore, guest int
	var exam, pair int64
	var sites string
	err := sc.Scan(&l.ID, &l.OrgID, &l.Name, &l.Room, &l.Channel, &paused, &l.Ring, &health, &restore, &guest, &exam, &sites, &pair, &l.Devices, &l.Online)
	l.UpdatesPaused, l.HealthReports, l.RestoreOnReboot, l.Guest = paused == 1, health == 1, restore == 1, guest == 1
	l.ExamUntil, l.PairUntil = unix(exam), unix(pair)
	json.Unmarshal([]byte(sites), &l.ExamSites)
	return l, err
}

// OnlineWindow is how recently a computer must have called to count as on.
const OnlineWindow = 10 * time.Minute

func (s *Store) onlineCut() int64 { return s.Now().Add(-OnlineWindow).Unix() }

// CreateLab adds a lab.
func (s *Store) CreateLab(orgID int64, name, room string) (int64, error) {
	return insert(s.DB.Exec(`INSERT INTO labs (org_id, name, room, created_at) VALUES (?,?,?,?)`, orgID, name, room, s.now()))
}

// Lab reads a lab of this school.
func (s *Store) Lab(orgID, id int64) (Lab, error) {
	l, err := s.scanLab(s.DB.QueryRow(`SELECT `+labCols+` FROM labs l WHERE l.org_id = ? AND l.id = ?`, s.onlineCut(), orgID, id))
	return l, one(err)
}

// Labs lists a school's labs.
func (s *Store) Labs(orgID int64) ([]Lab, error) {
	rows, err := s.DB.Query(`SELECT `+labCols+` FROM labs l WHERE l.org_id = ? ORDER BY l.name`, s.onlineCut(), orgID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Lab
	for rows.Next() {
		l, err := s.scanLab(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, rows.Err()
}

// UpdateLab changes a lab's name, room and lab-mode settings.
func (s *Store) UpdateLab(l Lab) error {
	return affected(s.DB.Exec(`UPDATE labs SET name=?, room=?, restore_on_reboot=?, guest=? WHERE org_id=? AND id=?`,
		l.Name, l.Room, b2i(l.RestoreOnReboot), b2i(l.Guest), l.OrgID, l.ID))
}

// SetLabUpdates sets a lab's update channel, pause and rollout ring.
func (s *Store) SetLabUpdates(orgID, id int64, channel string, paused bool, ring int) error {
	return affected(s.DB.Exec(`UPDATE labs SET channel=?, updates_paused=?, ring=? WHERE org_id=? AND id=?`,
		channel, b2i(paused), ring, orgID, id))
}

// SetLabHealth turns the lab's daily health counts on or off.
func (s *Store) SetLabHealth(orgID, id int64, on bool) error {
	return affected(s.DB.Exec(`UPDATE labs SET health_reports=? WHERE org_id=? AND id=?`, b2i(on), orgID, id))
}

// SetDeviceHealth sets a computer's daily health counts: -1 as its lab, 0 off, 1 on.
func (s *Store) SetDeviceHealth(orgID, id int64, v int) error {
	if v < -1 || v > 1 {
		v = -1
	}
	return affected(s.DB.Exec(`UPDATE devices SET health_reports=? WHERE org_id=? AND id=?`, v, orgID, id))
}

// SetLabExam turns the lab's exam switch on until a time (zero: off).
func (s *Store) SetLabExam(orgID, id int64, until time.Time, sites []string) error {
	if sites == nil {
		sites = []string{}
	}
	b, _ := json.Marshal(sites)
	var u int64
	if !until.IsZero() {
		u = until.Unix()
	}
	return affected(s.DB.Exec(`UPDATE labs SET exam_until=?, exam_sites=? WHERE org_id=? AND id=?`, u, string(b), orgID, id))
}

// SetLabPairing opens (or with a zero time closes) the lab to computers
// asking to join from the school network.
func (s *Store) SetLabPairing(orgID, id int64, until time.Time) error {
	var u int64
	if !until.IsZero() {
		u = until.Unix()
	}
	return affected(s.DB.Exec(`UPDATE labs SET pair_until=? WHERE org_id=? AND id=?`, u, orgID, id))
}

// OpenPairingLabs lists labs open for network pairing, in one school or
// (orgID 0) on the whole server.
func (s *Store) OpenPairingLabs(orgID int64) ([]Lab, error) {
	q := `SELECT ` + labCols + ` FROM labs l WHERE l.pair_until > ?`
	args := []any{s.onlineCut(), s.now()}
	if orgID != 0 {
		q += ` AND l.org_id = ?`
		args = append(args, orgID)
	}
	rows, err := s.DB.Query(q+` ORDER BY l.pair_until DESC`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Lab
	for rows.Next() {
		l, err := s.scanLab(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, rows.Err()
}

// DeleteLab removes a lab; its computers stay, without a lab.
func (s *Store) DeleteLab(orgID, id int64) error {
	return affected(s.DB.Exec(`DELETE FROM labs WHERE org_id = ? AND id = ?`, orgID, id))
}

// ---------- Classes and students ----------

// Class is a class or section.
type Class struct {
	ID       int64
	OrgID    int64
	Name     string
	Grade    int
	Students int
	Teachers []int64
}

// CreateClass adds a class.
func (s *Store) CreateClass(orgID int64, name string, grade int) (int64, error) {
	return insert(s.DB.Exec(`INSERT INTO classes (org_id, name, grade, created_at) VALUES (?,?,?,?)`, orgID, name, grade, s.now()))
}

// UpdateClass renames a class.
func (s *Store) UpdateClass(orgID, id int64, name string, grade int) error {
	return affected(s.DB.Exec(`UPDATE classes SET name=?, grade=? WHERE org_id=? AND id=?`, name, grade, orgID, id))
}

// DeleteClass removes a class and its roster.
func (s *Store) DeleteClass(orgID, id int64) error {
	return affected(s.DB.Exec(`DELETE FROM classes WHERE org_id = ? AND id = ?`, orgID, id))
}

func (s *Store) classTeachers(id int64) []int64 {
	rows, err := s.DB.Query(`SELECT user_id FROM class_teachers WHERE class_id = ?`, id)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var out []int64
	for rows.Next() {
		var u int64
		rows.Scan(&u)
		out = append(out, u)
	}
	return out
}

// Class reads a class of this school.
func (s *Store) Class(orgID, id int64) (Class, error) {
	var c Class
	err := s.DB.QueryRow(`SELECT id, org_id, name, grade, (SELECT COUNT(*) FROM students WHERE class_id = classes.id) FROM classes WHERE org_id = ? AND id = ?`, orgID, id).
		Scan(&c.ID, &c.OrgID, &c.Name, &c.Grade, &c.Students)
	if err != nil {
		return c, one(err)
	}
	c.Teachers = s.classTeachers(c.ID)
	return c, nil
}

// Classes lists a school's classes; with teacherID, only that teacher's.
func (s *Store) Classes(orgID, teacherID int64) ([]Class, error) {
	q := `SELECT id, org_id, name, grade, (SELECT COUNT(*) FROM students WHERE class_id = classes.id) FROM classes WHERE org_id = ?`
	args := []any{orgID}
	if teacherID != 0 {
		q += ` AND id IN (SELECT class_id FROM class_teachers WHERE user_id = ?)`
		args = append(args, teacherID)
	}
	rows, err := s.DB.Query(q+` ORDER BY grade, name`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Class
	for rows.Next() {
		var c Class
		if err := rows.Scan(&c.ID, &c.OrgID, &c.Name, &c.Grade, &c.Students); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	rows.Close()
	for i := range out {
		out[i].Teachers = s.classTeachers(out[i].ID)
	}
	return out, rows.Err()
}

// SetClassTeachers replaces a class's teachers. Only members of the school
// are kept.
func (s *Store) SetClassTeachers(orgID, classID int64, users []int64) error {
	if _, err := s.Class(orgID, classID); err != nil {
		return err
	}
	tx, err := s.DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`DELETE FROM class_teachers WHERE class_id = ?`, classID); err != nil {
		return err
	}
	for _, u := range users {
		if _, err := tx.Exec(`INSERT OR IGNORE INTO class_teachers (class_id, user_id)
			SELECT ?, user_id FROM members WHERE org_id = ? AND user_id = ?`, classID, orgID, u); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// Teaches reports whether a user teaches a class.
func (s *Store) Teaches(userID, classID int64) bool {
	var n int
	s.DB.QueryRow(`SELECT COUNT(*) FROM class_teachers WHERE user_id = ? AND class_id = ?`, userID, classID).Scan(&n)
	return n > 0
}

// Student is one student: only what sign-in needs.
type Student struct {
	ID        int64
	OrgID     int64
	ClassID   int64
	ClassName string
	Name      string
	Roll      string
	HasPIN    bool
	HasCard   bool
	HasPhoto  bool
	PINHash   string
	CardHash  string
}

const studentCols = `st.id, st.org_id, st.class_id, c.name, st.name, st.roll, st.pin_hash, st.card_hash, st.photo IS NOT NULL`

func scanStudent(sc interface{ Scan(...any) error }) (Student, error) {
	var x Student
	var photo int
	err := sc.Scan(&x.ID, &x.OrgID, &x.ClassID, &x.ClassName, &x.Name, &x.Roll, &x.PINHash, &x.CardHash, &photo)
	x.HasPIN, x.HasCard, x.HasPhoto = x.PINHash != "", x.CardHash != "", photo == 1
	return x, err
}

// AddStudent adds a student to a class of this school.
func (s *Store) AddStudent(orgID, classID int64, name, roll, pinHash string) (int64, error) {
	if _, err := s.Class(orgID, classID); err != nil {
		return 0, err
	}
	return insert(s.DB.Exec(`INSERT INTO students (org_id, class_id, name, roll, pin_hash, created_at) VALUES (?,?,?,?,?,?)`,
		orgID, classID, name, roll, pinHash, s.now()))
}

// Student reads a student of this school.
func (s *Store) Student(orgID, id int64) (Student, error) {
	x, err := scanStudent(s.DB.QueryRow(`SELECT `+studentCols+` FROM students st JOIN classes c ON c.id = st.class_id WHERE st.org_id = ? AND st.id = ?`, orgID, id))
	return x, one(err)
}

// Students lists a class's roster, by roll number.
func (s *Store) Students(orgID, classID int64) ([]Student, error) {
	rows, err := s.DB.Query(`SELECT `+studentCols+` FROM students st JOIN classes c ON c.id = st.class_id
		WHERE st.org_id = ? AND st.class_id = ? ORDER BY length(st.roll), st.roll, st.name`, orgID, classID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Student
	for rows.Next() {
		x, err := scanStudent(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, x)
	}
	return out, rows.Err()
}

// UpdateStudent changes a student's name and roll number.
func (s *Store) UpdateStudent(orgID, id int64, name, roll string) error {
	return affected(s.DB.Exec(`UPDATE students SET name=?, roll=? WHERE org_id=? AND id=?`, name, roll, orgID, id))
}

// SetStudentPIN replaces the PIN hash.
func (s *Store) SetStudentPIN(orgID, id int64, hash string) error {
	return affected(s.DB.Exec(`UPDATE students SET pin_hash=? WHERE org_id=? AND id=?`, hash, orgID, id))
}

// SetStudentCard replaces the card secret's hash (a new card).
func (s *Store) SetStudentCard(orgID, id int64, hash string) error {
	return affected(s.DB.Exec(`UPDATE students SET card_hash=? WHERE org_id=? AND id=?`, hash, orgID, id))
}

// SetStudentPhoto stores (or with nil removes) a small photo.
func (s *Store) SetStudentPhoto(orgID, id int64, photo []byte, typ string) error {
	if photo == nil {
		return affected(s.DB.Exec(`UPDATE students SET photo=NULL, photo_type='' WHERE org_id=? AND id=?`, orgID, id))
	}
	return affected(s.DB.Exec(`UPDATE students SET photo=?, photo_type=? WHERE org_id=? AND id=?`, photo, typ, orgID, id))
}

// StudentPhoto reads the photo.
func (s *Store) StudentPhoto(orgID, id int64) ([]byte, string, error) {
	var b []byte
	var t string
	err := s.DB.QueryRow(`SELECT photo, photo_type FROM students WHERE org_id=? AND id=? AND photo IS NOT NULL`, orgID, id).Scan(&b, &t)
	return b, t, one(err)
}

// DeleteStudent removes a student and everything about them.
func (s *Store) DeleteStudent(orgID, id int64) error {
	return affected(s.DB.Exec(`DELETE FROM students WHERE org_id = ? AND id = ?`, orgID, id))
}

// ---------- Devices ----------

// Ownership values (the device-modes contract).
const (
	OwnLab    = "school_lab"
	OwnIssued = "school_issued"
)

// Device is an enrolled computer.
type Device struct {
	ID          int64
	OrgID       int64
	LabID       int64
	LabName     string
	HWID        string
	Name        string
	Ownership   string
	Released    bool
	StudentID   int64
	StudentName string
	ClassID     int64
	OSVersion   string
	Channel     string
	UpdateState string
	Staged      string    // the version downloaded and waiting for a restart
	Checked     time.Time // when the computer last checked for updates
	ResetAt     time.Time // the last factory reset it told us about
	NeedsEnrol  bool      // reset since, so it must join again
	Locked      bool
	InetPaused  bool
	StateAt     time.Time
	EnrolledAt  time.Time
	LastSeen    time.Time
	Health      int // daily health counts: -1 as its lab, 0 off, 1 on
}

// Online reports whether the computer called recently.
func (d Device) Online(now time.Time) bool { return now.Sub(d.LastSeen) < OnlineWindow }

const deviceCols = `d.id, d.org_id, COALESCE(d.lab_id, 0), COALESCE(l.name, ''), d.hw_id, d.name, d.ownership, d.released,
	COALESCE(d.student_id, 0), COALESCE(st.name, ''), COALESCE(st.class_id, 0), d.os_version, d.channel, d.update_state,
	d.staged_version, d.update_checked, d.reset_at, d.needs_enrol, d.locked, d.internet_paused, d.state_at, d.enrolled_at, d.last_seen, d.health_reports`
const deviceFrom = ` FROM devices d LEFT JOIN labs l ON l.id = d.lab_id LEFT JOIN students st ON st.id = d.student_id`

func scanDevice(sc interface{ Scan(...any) error }) (Device, error) {
	var d Device
	var rel, locked, paused int
	var st, en, seen, checked, reset int64
	err := sc.Scan(&d.ID, &d.OrgID, &d.LabID, &d.LabName, &d.HWID, &d.Name, &d.Ownership, &rel, &d.StudentID, &d.StudentName, &d.ClassID,
		&d.OSVersion, &d.Channel, &d.UpdateState, &d.Staged, &checked, &reset, &d.NeedsEnrol, &locked, &paused, &st, &en, &seen, &d.Health)
	d.Released, d.EnrolledAt, d.LastSeen, d.Checked, d.ResetAt = rel == 1, unix(en), unix(seen), unix(checked), unix(reset)
	d.Locked, d.InetPaused, d.StateAt = locked == 1, paused == 1, unix(st)
	return d, err
}

// EnrolDevice adds a computer (or, for a computer this school already
// has, re-enrols it with a new token). It returns the device row id.
func (s *Store) EnrolDevice(orgID, labID int64, hwID, name, ownership, tokenHash string) (int64, error) {
	var lab any
	if labID != 0 {
		lab = labID
	}
	var id int64
	err := s.DB.QueryRow(`INSERT INTO devices (org_id, lab_id, hw_id, name, ownership, token_hash, enrolled_at, last_seen) VALUES (?,?,?,?,?,?,?,?)
		ON CONFLICT (org_id, hw_id) DO UPDATE SET lab_id = excluded.lab_id, name = excluded.name, ownership = excluded.ownership,
		token_hash = excluded.token_hash, released = 0, needs_enrol = 0, enrolled_at = excluded.enrolled_at, last_seen = excluded.last_seen
		RETURNING id`, orgID, lab, hwID, name, ownership, tokenHash, s.now(), s.now()).Scan(&id)
	if isUnique(err) {
		return 0, ErrConflict
	}
	return id, err
}

// DeviceByToken finds a computer by its token hash (any school).
func (s *Store) DeviceByToken(tokenHash string) (Device, error) {
	d, err := scanDevice(s.DB.QueryRow(`SELECT `+deviceCols+deviceFrom+` WHERE d.token_hash = ?`, tokenHash))
	return d, one(err)
}

// DeviceByParent finds a take-home computer by its parent link hash.
func (s *Store) DeviceByParent(h string) (Device, error) {
	if h == "" {
		return Device{}, ErrNotFound
	}
	d, err := scanDevice(s.DB.QueryRow(`SELECT `+deviceCols+deviceFrom+` WHERE d.parent_hash = ? AND d.released = 0`, h))
	return d, one(err)
}

// Device reads a computer of this school.
func (s *Store) Device(orgID, id int64) (Device, error) {
	d, err := scanDevice(s.DB.QueryRow(`SELECT `+deviceCols+deviceFrom+` WHERE d.org_id = ? AND d.id = ?`, orgID, id))
	return d, one(err)
}

// DeviceFilter narrows Devices.
type DeviceFilter struct {
	LabID     int64 // -1: computers in no lab
	Ownership string
	Released  bool
}

// Devices lists a school's computers.
func (s *Store) Devices(orgID int64, f DeviceFilter) ([]Device, error) {
	q := `SELECT ` + deviceCols + deviceFrom + ` WHERE d.org_id = ? AND d.released = ?`
	args := []any{orgID, b2i(f.Released)}
	switch {
	case f.LabID > 0:
		q += ` AND d.lab_id = ?`
		args = append(args, f.LabID)
	case f.LabID < 0:
		q += ` AND d.lab_id IS NULL`
	}
	if f.Ownership != "" {
		q += ` AND d.ownership = ?`
		args = append(args, f.Ownership)
	}
	rows, err := s.DB.Query(q+` ORDER BY COALESCE(l.name, '~'), length(d.name), d.name`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Device
	for rows.Next() {
		d, err := scanDevice(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

// UpdateDevice changes a computer's name, lab and student.
func (s *Store) UpdateDevice(orgID, id int64, name string, labID, studentID int64) error {
	var lab, st any
	if labID != 0 {
		if _, err := s.Lab(orgID, labID); err != nil {
			return err
		}
		lab = labID
	}
	if studentID != 0 {
		if _, err := s.Student(orgID, studentID); err != nil {
			return err
		}
		st = studentID
	}
	return affected(s.DB.Exec(`UPDATE devices SET name=?, lab_id=?, student_id=? WHERE org_id=? AND id=?`, name, lab, st, orgID, id))
}

// SetParentLink stores the hash of a take-home computer's parent link.
func (s *Store) SetParentLink(orgID, id int64, h string) error {
	return affected(s.DB.Exec(`UPDATE devices SET parent_hash=? WHERE org_id=? AND id=?`, h, orgID, id))
}

// ReleaseDevice ends a computer's enrolment: its next call gets 410.
func (s *Store) ReleaseDevice(orgID, id int64) error {
	return affected(s.DB.Exec(`UPDATE devices SET released = 1, parent_hash = '' WHERE org_id = ? AND id = ?`, orgID, id))
}

// UnenrolDevice is the computer itself leaving (it was unlinked locally).
func (s *Store) UnenrolDevice(id int64) error {
	_, err := s.DB.Exec(`UPDATE devices SET released = 1, token_hash = 'unenrolled-' || id, parent_hash = '' WHERE id = ?`, id)
	return err
}

// SeenDevice notes a call.
func (s *Store) SeenDevice(id int64) {
	s.DB.Exec(`UPDATE devices SET last_seen = ? WHERE id = ?`, s.now(), id)
}

// SetUpdateStatus stores a computer's update report: its version,
// channel, state, the staged version and when it last checked.
func (s *Store) SetUpdateStatus(id int64, version, channel, state, staged string, checked time.Time) {
	s.DB.Exec(`UPDATE devices SET os_version = ?, channel = ?, update_state = ?, staged_version = ?, update_checked = ? WHERE id = ?`,
		version, channel, state, staged, checked.Unix(), id)
}

// FactoryReset records that a computer is being reset to factory settings
// (it said so from its recovery menu): it needs to join again, and its
// lab's history shows it.
func (s *Store) FactoryReset(d Device, at time.Time) error {
	if err := affected(s.DB.Exec(`UPDATE devices SET reset_at = ?, needs_enrol = 1 WHERE id = ?`, at.Unix(), d.ID)); err != nil {
		return err
	}
	var lab any
	if d.LabID != 0 {
		lab = d.LabID
	}
	_, err := s.DB.Exec(`INSERT INTO device_events (org_id, lab_id, device_id, device_name, kind, at) VALUES (?,?,?,?,?,?)`,
		d.OrgID, lab, d.ID, d.Name, EventFactoryReset, at.Unix())
	return err
}

// EventFactoryReset is a device event: reset to factory settings.
const EventFactoryReset = "factory_reset"

// DeviceEvent is one entry in a lab's history.
type DeviceEvent struct {
	DeviceID   int64
	DeviceName string
	Kind       string
	At         time.Time
}

// LabEvents is a lab's history, newest first.
func (s *Store) LabEvents(orgID, labID int64, limit int) ([]DeviceEvent, error) {
	rows, err := s.DB.Query(`SELECT COALESCE(device_id, 0), device_name, kind, at FROM device_events WHERE org_id = ? AND lab_id = ?
		ORDER BY at DESC, id DESC LIMIT ?`, orgID, labID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []DeviceEvent
	for rows.Next() {
		var e DeviceEvent
		var at int64
		if err := rows.Scan(&e.DeviceID, &e.DeviceName, &e.Kind, &at); err != nil {
			return nil, err
		}
		e.At = unix(at)
		out = append(out, e)
	}
	return out, rows.Err()
}

// SetDeviceState stores the state a computer sends with a command poll.
func (s *Store) SetDeviceState(id int64, locked, internetPaused bool) {
	s.DB.Exec(`UPDATE devices SET locked = ?, internet_paused = ?, state_at = ? WHERE id = ?`, b2i(locked), b2i(internetPaused), s.now(), id)
}

// ---------- Enrolment codes and imaging tokens ----------

// Code kinds.
const (
	KindCode  = "code"  // typed or scanned, 8 characters
	KindToken = "token" // long, for disk images and USB files
)

// EnrolCode is an enrolment code or token.
type EnrolCode struct {
	ID        int64
	OrgID     int64
	LabID     int64
	LabName   string
	Kind      string
	Hint      string // the last characters, to tell codes apart
	Note      string
	Ownership string
	MaxUses   int
	Uses      int
	ExpiresAt time.Time
	Revoked   bool
	CreatedAt time.Time
}

// Live reports whether the code can still enrol computers.
func (c EnrolCode) Live(now time.Time) bool {
	return !c.Revoked && now.Before(c.ExpiresAt) && c.Uses < c.MaxUses
}

const codeCols = `e.id, e.org_id, COALESCE(e.lab_id, 0), COALESCE(l.name, ''), e.kind, e.hint, e.note, e.ownership, e.max_uses, e.uses, e.expires_at, e.revoked, e.created_at`

func scanCode(sc interface{ Scan(...any) error }) (EnrolCode, error) {
	var c EnrolCode
	var exp, cr int64
	var rev int
	err := sc.Scan(&c.ID, &c.OrgID, &c.LabID, &c.LabName, &c.Kind, &c.Hint, &c.Note, &c.Ownership, &c.MaxUses, &c.Uses, &exp, &rev, &cr)
	c.ExpiresAt, c.Revoked, c.CreatedAt = unix(exp), rev == 1, unix(cr)
	return c, err
}

// CreateEnrolCode stores a code by its hash.
func (s *Store) CreateEnrolCode(c EnrolCode, codeHash string, by int64) (int64, error) {
	var lab any
	if c.LabID != 0 {
		if _, err := s.Lab(c.OrgID, c.LabID); err != nil {
			return 0, err
		}
		lab = c.LabID
	}
	return insert(s.DB.Exec(`INSERT INTO enrol_codes (org_id, lab_id, kind, code_hash, hint, note, ownership, max_uses, expires_at, created_by, created_at)
		VALUES (?,?,?,?,?,?,?,?,?,?,?)`, c.OrgID, lab, c.Kind, codeHash, c.Hint, c.Note, c.Ownership, c.MaxUses, c.ExpiresAt.Unix(), by, s.now()))
}

// EnrolCodes lists a school's codes and tokens, newest first.
func (s *Store) EnrolCodes(orgID int64) ([]EnrolCode, error) {
	rows, err := s.DB.Query(`SELECT `+codeCols+` FROM enrol_codes e LEFT JOIN labs l ON l.id = e.lab_id WHERE e.org_id = ? ORDER BY e.id DESC`, orgID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []EnrolCode
	for rows.Next() {
		c, err := scanCode(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// EnrolCode reads one code of this school.
func (s *Store) EnrolCode(orgID, id int64) (EnrolCode, error) {
	c, err := scanCode(s.DB.QueryRow(`SELECT `+codeCols+` FROM enrol_codes e LEFT JOIN labs l ON l.id = e.lab_id WHERE e.org_id = ? AND e.id = ?`, orgID, id))
	return c, one(err)
}

// RevokeEnrolCode stops a code.
func (s *Store) RevokeEnrolCode(orgID, id int64) error {
	return affected(s.DB.Exec(`UPDATE enrol_codes SET revoked = 1 WHERE org_id = ? AND id = ?`, orgID, id))
}

// UseEnrolCode spends one use of a live code, atomically, and returns it.
func (s *Store) UseEnrolCode(codeHash, kind string) (EnrolCode, error) {
	var id int64
	err := s.DB.QueryRow(`UPDATE enrol_codes SET uses = uses + 1 WHERE code_hash = ? AND kind = ? AND revoked = 0 AND expires_at > ? AND uses < max_uses RETURNING id`,
		codeHash, kind, s.now()).Scan(&id)
	if err != nil {
		return EnrolCode{}, one(err)
	}
	c, err := scanCode(s.DB.QueryRow(`SELECT `+codeCols+` FROM enrol_codes e LEFT JOIN labs l ON l.id = e.lab_id WHERE e.id = ?`, id))
	return c, one(err)
}

// ---------- Pairing requests ----------

// Pair is a computer asking to join.
type Pair struct {
	ID        int64
	OrgID     int64
	LabID     int64
	LabName   string
	HWID      string
	Name      string
	Ownership string
	Match     string // shown on the computer and to staff
	Source    string // "qr" or "lan"
	State     string // waiting, approved, denied, collected
	Token     string // the device token, held until the computer collects it
	DeviceRow int64
	CreatedAt time.Time
	ExpiresAt time.Time
}

const pairCols = `p.id, COALESCE(p.org_id, 0), COALESCE(p.lab_id, 0), COALESCE(l.name, ''), p.hw_id, p.name, p.ownership, p.match, p.source, p.state, p.device_token, COALESCE(p.device_row, 0), p.created_at, p.expires_at`

func scanPair(sc interface{ Scan(...any) error }) (Pair, error) {
	var p Pair
	var c, e int64
	err := sc.Scan(&p.ID, &p.OrgID, &p.LabID, &p.LabName, &p.HWID, &p.Name, &p.Ownership, &p.Match, &p.Source, &p.State, &p.Token, &p.DeviceRow, &c, &e)
	p.CreatedAt, p.ExpiresAt = unix(c), unix(e)
	return p, err
}

// CreatePair stores a request. orgID and labID may be 0 (not known yet).
func (s *Store) CreatePair(p Pair, tokenHash, linkHash string) (int64, error) {
	var org, lab any
	if p.OrgID != 0 {
		org = p.OrgID
	}
	if p.LabID != 0 {
		lab = p.LabID
	}
	// One request per computer and school: a new one replaces the old.
	s.DB.Exec(`DELETE FROM pairs WHERE hw_id = ? AND state = 'waiting' AND COALESCE(org_id, 0) = ?`, p.HWID, p.OrgID)
	return insert(s.DB.Exec(`INSERT INTO pairs (token_hash, link_hash, org_id, lab_id, hw_id, name, ownership, match, source, created_at, expires_at)
		VALUES (?,?,?,?,?,?,?,?,?,?,?)`, tokenHash, linkHash, org, lab, p.HWID, p.Name, p.Ownership, p.Match, p.Source, s.now(), p.ExpiresAt.Unix()))
}

// PairByToken is the computer's view of its request.
func (s *Store) PairByToken(tokenHash string) (Pair, error) {
	p, err := scanPair(s.DB.QueryRow(`SELECT `+pairCols+` FROM pairs p LEFT JOIN labs l ON l.id = p.lab_id WHERE p.token_hash = ?`, tokenHash))
	return p, one(err)
}

// PairByLink is the QR code's view of a request.
func (s *Store) PairByLink(linkHash string) (Pair, error) {
	p, err := scanPair(s.DB.QueryRow(`SELECT `+pairCols+` FROM pairs p LEFT JOIN labs l ON l.id = p.lab_id WHERE p.link_hash = ? AND p.state = 'waiting' AND p.expires_at > ?`, linkHash, s.now()))
	return p, one(err)
}

// Pair reads a waiting request visible to this school: its own, or one
// from the network that no school has claimed (single-school hubs).
func (s *Store) Pair(orgID, id int64) (Pair, error) {
	p, err := scanPair(s.DB.QueryRow(`SELECT `+pairCols+` FROM pairs p LEFT JOIN labs l ON l.id = p.lab_id
		WHERE p.id = ? AND p.org_id = ? AND p.state = 'waiting' AND p.expires_at > ?`, id, orgID, s.now()))
	return p, one(err)
}

// Pairs lists a school's waiting requests.
func (s *Store) Pairs(orgID int64) ([]Pair, error) {
	rows, err := s.DB.Query(`SELECT `+pairCols+` FROM pairs p LEFT JOIN labs l ON l.id = p.lab_id
		WHERE p.org_id = ? AND p.state = 'waiting' AND p.expires_at > ? ORDER BY COALESCE(l.name, '~'), p.created_at`, orgID, s.now())
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Pair
	for rows.Next() {
		p, err := scanPair(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// ClaimPair attaches a QR request (not yet in a school) to the school of
// the staff member who scanned it.
func (s *Store) ClaimPair(id, orgID int64) error {
	return affected(s.DB.Exec(`UPDATE pairs SET org_id = ? WHERE id = ? AND (org_id IS NULL OR org_id = ?) AND state = 'waiting'`, orgID, id, orgID))
}

// ApprovePair enrols the computer and keeps its token for collection
// (10 minutes).
func (s *Store) ApprovePair(orgID, id, labID int64, ownership, token, tokenHash string) (int64, error) {
	p, err := s.Pair(orgID, id)
	if err != nil {
		return 0, err
	}
	if labID == 0 {
		labID = p.LabID
	}
	if ownership == "" {
		ownership = p.Ownership
	}
	row, err := s.EnrolDevice(orgID, labID, p.HWID, p.Name, ownership, tokenHash)
	if err != nil {
		return 0, err
	}
	return row, affected(s.DB.Exec(`UPDATE pairs SET state = 'approved', device_token = ?, device_row = ?, ownership = ?, expires_at = ? WHERE id = ? AND state = 'waiting'`,
		token, row, ownership, s.Now().Add(10*time.Minute).Unix(), id))
}

// DenyPair refuses a request.
func (s *Store) DenyPair(orgID, id int64) error {
	return affected(s.DB.Exec(`UPDATE pairs SET state = 'denied' WHERE org_id = ? AND id = ? AND state = 'waiting'`, orgID, id))
}

// CollectPair hands the token over once.
func (s *Store) CollectPair(id int64) error {
	return affected(s.DB.Exec(`UPDATE pairs SET state = 'collected', device_token = '' WHERE id = ? AND state = 'approved'`, id))
}

// ---------- Timetable ----------

// Period is a timetable period.
type Period struct {
	ID    int64
	OrgID int64
	Name  string
	Start string
	Stop  string
	Days  []string
}

// CreatePeriod adds a period.
func (s *Store) CreatePeriod(p Period) (int64, error) {
	return insert(s.DB.Exec(`INSERT INTO periods (org_id, name, start, stop, days) VALUES (?,?,?,?,?)`, p.OrgID, p.Name, p.Start, p.Stop, strings.Join(p.Days, ",")))
}

// UpdatePeriod changes a period.
func (s *Store) UpdatePeriod(p Period) error {
	return affected(s.DB.Exec(`UPDATE periods SET name=?, start=?, stop=?, days=? WHERE org_id=? AND id=?`, p.Name, p.Start, p.Stop, strings.Join(p.Days, ","), p.OrgID, p.ID))
}

// DeletePeriod removes a period, its bookings and its rules.
func (s *Store) DeletePeriod(orgID, id int64) error {
	if err := affected(s.DB.Exec(`DELETE FROM periods WHERE org_id = ? AND id = ?`, orgID, id)); err != nil {
		return err
	}
	_, err := s.DB.Exec(`DELETE FROM rules WHERE org_id = ? AND period_id = ?`, orgID, id)
	return err
}

// Periods lists a school's periods by start time.
func (s *Store) Periods(orgID int64) ([]Period, error) {
	rows, err := s.DB.Query(`SELECT id, org_id, name, start, stop, days FROM periods WHERE org_id = ? ORDER BY start, name`, orgID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Period
	for rows.Next() {
		var p Period
		var days string
		if err := rows.Scan(&p.ID, &p.OrgID, &p.Name, &p.Start, &p.Stop, &days); err != nil {
			return nil, err
		}
		if days != "" {
			p.Days = strings.Split(days, ",")
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// Booking puts a class in a lab for a period on some days.
type Booking struct {
	ID        int64
	LabID     int64
	LabName   string
	ClassID   int64
	ClassName string
	PeriodID  int64
	Days      []string
}

// SetBooking books a lab for a class (replacing that lab, period and days).
func (s *Store) SetBooking(orgID, labID, classID, periodID int64, days []string) error {
	if _, err := s.Lab(orgID, labID); err != nil {
		return err
	}
	if _, err := s.Class(orgID, classID); err != nil {
		return err
	}
	var n int
	s.DB.QueryRow(`SELECT COUNT(*) FROM periods WHERE org_id = ? AND id = ?`, orgID, periodID).Scan(&n)
	if n == 0 {
		return ErrNotFound
	}
	_, err := s.DB.Exec(`INSERT INTO bookings (org_id, lab_id, class_id, period_id, days) VALUES (?,?,?,?,?)
		ON CONFLICT (lab_id, period_id, days) DO UPDATE SET class_id = excluded.class_id`, orgID, labID, classID, periodID, strings.Join(days, ","))
	return err
}

// DeleteBooking frees a lab slot.
func (s *Store) DeleteBooking(orgID, id int64) error {
	return affected(s.DB.Exec(`DELETE FROM bookings WHERE org_id = ? AND id = ?`, orgID, id))
}

// Bookings lists the school's lab bookings.
func (s *Store) Bookings(orgID int64) ([]Booking, error) {
	rows, err := s.DB.Query(`SELECT b.id, b.lab_id, l.name, b.class_id, c.name, b.period_id, b.days FROM bookings b
		JOIN labs l ON l.id = b.lab_id JOIN classes c ON c.id = b.class_id WHERE b.org_id = ? ORDER BY l.name, b.period_id`, orgID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Booking
	for rows.Next() {
		var b Booking
		var days string
		if err := rows.Scan(&b.ID, &b.LabID, &b.LabName, &b.ClassID, &b.ClassName, &b.PeriodID, &days); err != nil {
			return nil, err
		}
		if days != "" {
			b.Days = strings.Split(days, ",")
		}
		out = append(out, b)
	}
	return out, rows.Err()
}

// ---------- Rules ----------

// Rule is a stored policy layer.
type Rule struct {
	ID        int64
	OrgID     int64
	Level     string
	ScopeID   int64
	PeriodID  int64
	Layer     string // JSON
	UpdatedAt time.Time
}

// SetRule stores a layer (an empty layer deletes the rule).
func (s *Store) SetRule(orgID int64, level string, scopeID, periodID int64, layer string, by int64) error {
	if layer == "" || layer == "{}" {
		_, err := s.DB.Exec(`DELETE FROM rules WHERE org_id=? AND level=? AND scope_id=? AND period_id=?`, orgID, level, scopeID, periodID)
		return err
	}
	_, err := s.DB.Exec(`INSERT INTO rules (org_id, level, scope_id, period_id, layer, updated_at, updated_by) VALUES (?,?,?,?,?,?,?)
		ON CONFLICT (org_id, level, scope_id, period_id) DO UPDATE SET layer = excluded.layer, updated_at = excluded.updated_at, updated_by = excluded.updated_by`,
		orgID, level, scopeID, periodID, layer, s.now(), by)
	return err
}

// Rules lists a school's rules.
func (s *Store) Rules(orgID int64) ([]Rule, error) {
	rows, err := s.DB.Query(`SELECT id, org_id, level, scope_id, period_id, layer, updated_at FROM rules WHERE org_id = ? ORDER BY level, scope_id, period_id`, orgID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Rule
	for rows.Next() {
		var r Rule
		var u int64
		if err := rows.Scan(&r.ID, &r.OrgID, &r.Level, &r.ScopeID, &r.PeriodID, &r.Layer, &u); err != nil {
			return nil, err
		}
		r.UpdatedAt = unix(u)
		out = append(out, r)
	}
	return out, rows.Err()
}

// ---------- Commands ----------

// CommandTypes are the remote actions: the dashboard's "Instant commands"
// types plus the school's message and restart.
var CommandTypes = []string{"lock", "unlock", "add_time", "pause_internet", "resume_internet", "message", "restart"}

// Command is one remote action for one computer.
type Command struct {
	ID          int64
	UID         string
	OrgID       int64
	DeviceID    int64
	DeviceHW    string
	DeviceName  string
	Type        string
	Args        string // JSON object: minutes, text, seconds, delay_seconds
	IssuedBy    string
	IssuedAt    time.Time
	ExpiresAt   time.Time
	State       string // pending, delivered, done, failed, expired, cancelled
	Error       string
	DeliveredAt time.Time
}

// CommandTTL is how long a command can be delivered (the contract's 10
// minutes).
const CommandTTL = 10 * time.Minute

// AddCommand queues a command for a computer of this school.
func (s *Store) AddCommand(orgID, deviceID, by int64, uid, typ, args string) (int64, error) {
	now := s.Now()
	// A new lock or unlock (pause or resume) replaces one still waiting.
	pair := map[string][]string{"lock": {"lock", "unlock"}, "unlock": {"lock", "unlock"},
		"pause_internet": {"pause_internet", "resume_internet"}, "resume_internet": {"pause_internet", "resume_internet"}}[typ]
	for _, k := range pair {
		s.DB.Exec(`UPDATE commands SET state = 'cancelled' WHERE org_id = ? AND device_id = ? AND kind = ? AND state = 'pending'`, orgID, deviceID, k)
	}
	r, err := s.DB.Exec(`INSERT INTO commands (uid, org_id, device_id, kind, args, issued_by, issued_at, expires_at)
		SELECT ?, ?, id, ?, ?, ?, ?, ? FROM devices WHERE org_id = ? AND id = ? AND released = 0`,
		uid, orgID, typ, args, by, now.Unix(), now.Add(CommandTTL).Unix(), orgID, deviceID)
	if err != nil {
		if isUnique(err) {
			return 0, ErrConflict
		}
		return 0, err
	}
	if n, _ := r.RowsAffected(); n == 0 {
		return 0, ErrNotFound
	}
	return r.LastInsertId()
}

func scanCommand(sc interface{ Scan(...any) error }) (Command, error) {
	var c Command
	var at, exp int64
	var del sql.NullInt64
	err := sc.Scan(&c.ID, &c.UID, &c.OrgID, &c.DeviceID, &c.DeviceHW, &c.DeviceName, &c.Type, &c.Args, &c.IssuedBy, &at, &exp, &c.State, &c.Error, &del)
	c.IssuedAt, c.ExpiresAt = unix(at), unix(exp)
	if del.Valid {
		c.DeliveredAt = unix(del.Int64)
	}
	return c, err
}

const cmdCols = `c.id, c.uid, c.org_id, c.device_id, d.hw_id, d.name, c.kind, c.args, COALESCE(u.name, ''), c.issued_at, c.expires_at, c.state, c.error, c.done_at`
const cmdFrom = ` FROM commands c JOIN devices d ON d.id = c.device_id LEFT JOIN users u ON u.id = c.issued_by`

func (s *Store) commands(q string, args ...any) ([]Command, error) {
	rows, err := s.DB.Query(`SELECT `+cmdCols+cmdFrom+q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Command
	for rows.Next() {
		c, err := scanCommand(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// DeliverCommands returns a computer's commands that are waiting or were
// sent without an acknowledgement, oldest first, and marks them delivered.
// Expired ones are marked so and not returned.
func (s *Store) DeliverCommands(deviceID int64) ([]Command, error) {
	now := s.now()
	s.DB.Exec(`UPDATE commands SET state = 'expired' WHERE device_id = ? AND state IN ('pending', 'delivered') AND expires_at <= ?`, deviceID, now)
	out, err := s.commands(` WHERE c.device_id = ? AND c.state IN ('pending', 'delivered') ORDER BY c.id`, deviceID)
	if err != nil {
		return nil, err
	}
	s.DB.Exec(`UPDATE commands SET state = 'delivered' WHERE device_id = ? AND state = 'pending' AND expires_at > ?`, deviceID, now)
	return out, nil
}

// HasPending reports whether a computer has commands to deliver.
func (s *Store) HasPending(deviceID int64) bool {
	var n int
	s.DB.QueryRow(`SELECT COUNT(*) FROM commands WHERE device_id = ? AND state IN ('pending', 'delivered') AND expires_at > ?`, deviceID, s.now()).Scan(&n)
	return n > 0
}

// AckCommand records a computer's result for its own command. The first
// result is kept: it returns the kept result.
func (s *Store) AckCommand(deviceID int64, uid, result, errText string) (string, error) {
	s.DB.Exec(`UPDATE commands SET state = ?, error = ?, done_at = ? WHERE device_id = ? AND uid = ? AND state IN ('pending', 'delivered')`,
		result, errText, s.now(), deviceID, uid)
	var st string
	err := s.DB.QueryRow(`SELECT state FROM commands WHERE device_id = ? AND uid = ?`, deviceID, uid).Scan(&st)
	return st, one(err)
}

// Commands lists a school's latest commands (for one computer if deviceID).
func (s *Store) Commands(orgID, deviceID int64, limit int) ([]Command, error) {
	if deviceID != 0 {
		return s.commands(` WHERE c.org_id = ? AND c.device_id = ? ORDER BY c.id DESC LIMIT ?`, orgID, deviceID, limit)
	}
	return s.commands(` WHERE c.org_id = ? ORDER BY c.id DESC LIMIT ?`, orgID, limit)
}

// ---------- Usage ----------

// SetUsage stores a computer's minutes for some days.
func (s *Store) SetUsage(deviceID int64, days map[string]int) error {
	tx, err := s.DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for d, m := range days {
		if _, err := tx.Exec(`INSERT INTO usage (device_id, date, minutes) VALUES (?,?,?) ON CONFLICT (device_id, date) DO UPDATE SET minutes = excluded.minutes`, deviceID, d, m); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// UsageRow is one lab's total for one day.
type UsageRow struct {
	Date     string
	LabID    int64
	LabName  string
	Devices  int // computers that were used
	Minutes  int
	AvgPerPC int
}

// LabUsage sums computer minutes per lab and day, between two dates.
func (s *Store) LabUsage(orgID int64, from, to string) ([]UsageRow, error) {
	rows, err := s.DB.Query(`SELECT u.date, COALESCE(d.lab_id, 0), COALESCE(l.name, ''), COUNT(DISTINCT u.device_id), SUM(u.minutes)
		FROM usage u JOIN devices d ON d.id = u.device_id LEFT JOIN labs l ON l.id = d.lab_id
		WHERE d.org_id = ? AND u.date >= ? AND u.date <= ? AND u.minutes > 0
		GROUP BY u.date, d.lab_id ORDER BY u.date, l.name`, orgID, from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []UsageRow
	for rows.Next() {
		var r UsageRow
		if err := rows.Scan(&r.Date, &r.LabID, &r.LabName, &r.Devices, &r.Minutes); err != nil {
			return nil, err
		}
		if r.Devices > 0 {
			r.AvgPerPC = r.Minutes / r.Devices
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// RosterForDevice lists the students a computer may sign in: its lab's
// booked classes, or a take-home computer's student.
func (s *Store) RosterForDevice(d Device) ([]Student, error) {
	var rows *sql.Rows
	var err error
	if d.Ownership == OwnIssued {
		rows, err = s.DB.Query(`SELECT `+studentCols+` FROM students st JOIN classes c ON c.id = st.class_id WHERE st.org_id = ? AND st.id = ?`, d.OrgID, d.StudentID)
	} else {
		rows, err = s.DB.Query(`SELECT `+studentCols+` FROM students st JOIN classes c ON c.id = st.class_id
			WHERE st.org_id = ? AND st.class_id IN (SELECT class_id FROM bookings WHERE lab_id = ?) ORDER BY c.name, length(st.roll), st.roll`, d.OrgID, d.LabID)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Student
	for rows.Next() {
		x, err := scanStudent(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, x)
	}
	return out, rows.Err()
}
