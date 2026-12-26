// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package store keeps the school dashboard's data in SQLite (the pure-Go
// modernc.org/sqlite driver, so the server builds without cgo).
//
// Isolation between schools: every method that reads or changes a school's
// rows takes the org id and puts it in the WHERE clause, so an id from
// another school finds nothing (ErrNotFound) rather than its row.
package store

import (
	"database/sql"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

//go:embed schema.sql
var schema string

// ErrNotFound is returned for rows that do not exist in this school.
var ErrNotFound = errors.New("not found")

// ErrConflict is returned when a unique value is taken.
var ErrConflict = errors.New("conflict")

// Store is the database.
type Store struct {
	DB  *sql.DB
	Now func() time.Time
}

// Open opens or creates the database.
func Open(path string) (*Store, error) {
	if strings.ContainsAny(path, "?#") {
		return nil, fmt.Errorf("database path %q must not contain '?' or '#'", path)
	}
	dsn := path + "?_pragma=foreign_keys(1)&_pragma=journal_mode(WAL)&_pragma=busy_timeout(10000)&_pragma=synchronous(NORMAL)&_txlock=immediate"
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	if path == ":memory:" {
		db.SetMaxOpenConns(1)
	} else {
		db.SetMaxOpenConns(8)
	}
	s := &Store{DB: db, Now: time.Now}
	var v int
	if err := db.QueryRow(`PRAGMA user_version`).Scan(&v); err != nil {
		db.Close()
		return nil, err
	}
	if v == 0 {
		tx, err := db.Begin()
		if err != nil {
			db.Close()
			return nil, err
		}
		if _, err := tx.Exec(schema); err != nil {
			tx.Rollback()
			db.Close()
			return nil, fmt.Errorf("schema: %w", err)
		}
		if _, err := tx.Exec(`PRAGMA user_version = 1`); err != nil {
			tx.Rollback()
			db.Close()
			return nil, err
		}
		if err := tx.Commit(); err != nil {
			db.Close()
			return nil, err
		}
	}
	if path != ":memory:" {
		// Account hashes and student names: the server's user only.
		_ = os.Chmod(path, 0o600)
	}
	return s, nil
}

// Close closes the database.
func (s *Store) Close() error { return s.DB.Close() }

func (s *Store) now() int64 { return s.Now().Unix() }

func isUnique(err error) bool {
	return err != nil && strings.Contains(err.Error(), "UNIQUE constraint failed")
}

func one(err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	return err
}

func affected(r sql.Result, err error) error {
	if err != nil {
		if isUnique(err) {
			return ErrConflict
		}
		return err
	}
	n, err := r.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func insert(r sql.Result, err error) (int64, error) {
	if err != nil {
		if isUnique(err) {
			return 0, ErrConflict
		}
		return 0, err
	}
	return r.LastInsertId()
}

// ---------- Organisations, users, roles ----------

// Roles.
const (
	RoleAdmin   = "admin"
	RoleHead    = "head"
	RoleTeacher = "teacher"
	RoleLab     = "lab"
)

// Roles lists the roles in the order the UI shows them.
var Roles = []string{RoleAdmin, RoleHead, RoleTeacher, RoleLab}

// ValidRole reports whether r is a role.
func ValidRole(r string) bool {
	for _, x := range Roles {
		if x == r {
			return true
		}
	}
	return false
}

// Org is a school.
type Org struct {
	ID        int64
	Name      string
	UDISE     string
	District  string
	State     string
	TZ        string
	ParentURL string // the parent dashboard families use
	OpenRing  int    // labs in rings up to this one take updates
	Photos    bool   // student photos are kept (compliance K1); off by default
	Canary    bool   // the canary update channel is offered for labs; off by default
}

// Location is the school's time zone.
func (o Org) Location() *time.Location {
	if l, err := time.LoadLocation(o.TZ); err == nil {
		return l
	}
	return time.FixedZone("IST", 5*3600+1800)
}

// CreateOrg makes a school.
func (s *Store) CreateOrg(o Org) (int64, error) {
	if o.TZ == "" {
		o.TZ = "Asia/Kolkata"
	}
	if o.OpenRing == 0 {
		o.OpenRing = 3
	}
	return insert(s.DB.Exec(`INSERT INTO orgs (name, udise, district, state, tz, parent_url, open_ring, created_at) VALUES (?,?,?,?,?,?,?,?)`,
		o.Name, o.UDISE, o.District, o.State, o.TZ, o.ParentURL, o.OpenRing, s.now()))
}

// Org reads a school.
func (s *Store) Org(id int64) (Org, error) {
	var o Org
	err := s.DB.QueryRow(`SELECT id, name, udise, district, state, tz, parent_url, open_ring, photos, canary FROM orgs WHERE id = ?`, id).
		Scan(&o.ID, &o.Name, &o.UDISE, &o.District, &o.State, &o.TZ, &o.ParentURL, &o.OpenRing, &o.Photos, &o.Canary)
	return o, one(err)
}

// UpdateOrg changes the school profile.
func (s *Store) UpdateOrg(o Org) error {
	return affected(s.DB.Exec(`UPDATE orgs SET name=?, udise=?, district=?, state=?, parent_url=? WHERE id=?`,
		o.Name, o.UDISE, o.District, o.State, o.ParentURL, o.ID))
}

// SetPhotos turns student photos on or off (compliance K1). Turning them
// off deletes every photo the school has.
func (s *Store) SetPhotos(orgID int64, on bool) error {
	if !on {
		if _, err := s.DB.Exec(`UPDATE students SET photo=NULL, photo_type='' WHERE org_id=?`, orgID); err != nil {
			return err
		}
	}
	return affected(s.DB.Exec(`UPDATE orgs SET photos=? WHERE id=?`, b2i(on), orgID))
}

// SetCanary offers the canary update channel for labs, or stops offering
// it. Turning it off moves labs on canary to beta; it returns how many.
func (s *Store) SetCanary(orgID int64, on bool) (int64, error) {
	if err := affected(s.DB.Exec(`UPDATE orgs SET canary=? WHERE id=?`, b2i(on), orgID)); err != nil {
		return 0, err
	}
	if on {
		return 0, nil
	}
	res, err := s.DB.Exec(`UPDATE labs SET channel='beta' WHERE org_id=? AND channel='canary'`, orgID)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

// SetOpenRing opens update rings 1 to ring.
func (s *Store) SetOpenRing(orgID int64, ring int) error {
	return affected(s.DB.Exec(`UPDATE orgs SET open_ring=? WHERE id=?`, ring, orgID))
}

// User is a staff account.
type User struct {
	ID       int64
	Email    string
	Name     string
	PassHash string
}

// CountUsers is the number of accounts (0 means first run).
func (s *Store) CountUsers() (int, error) {
	var n int
	return n, s.DB.QueryRow(`SELECT COUNT(*) FROM users`).Scan(&n)
}

// CreateUser makes an account.
func (s *Store) CreateUser(email, name, passHash string) (int64, error) {
	return insert(s.DB.Exec(`INSERT INTO users (email, name, pass_hash, created_at) VALUES (?,?,?,?)`,
		strings.TrimSpace(email), name, passHash, s.now()))
}

// UserByEmail finds an account.
func (s *Store) UserByEmail(email string) (User, error) {
	var u User
	err := s.DB.QueryRow(`SELECT id, email, name, pass_hash FROM users WHERE email = ?`, strings.TrimSpace(email)).
		Scan(&u.ID, &u.Email, &u.Name, &u.PassHash)
	return u, one(err)
}

// UserByID reads an account.
func (s *Store) UserByID(id int64) (User, error) {
	var u User
	err := s.DB.QueryRow(`SELECT id, email, name, pass_hash FROM users WHERE id = ?`, id).Scan(&u.ID, &u.Email, &u.Name, &u.PassHash)
	return u, one(err)
}

// SetPassword replaces a password hash.
func (s *Store) SetPassword(userID int64, hash string) error {
	return affected(s.DB.Exec(`UPDATE users SET pass_hash = ? WHERE id = ?`, hash, userID))
}

// Membership is a user's role in a school.
type Membership struct {
	OrgID   int64
	OrgName string
	UserID  int64
	Name    string
	Email   string
	Role    string
}

// AddMember gives a user a role in a school (or changes it).
func (s *Store) AddMember(orgID, userID int64, role string) error {
	_, err := s.DB.Exec(`INSERT INTO members (org_id, user_id, role, created_at) VALUES (?,?,?,?)
		ON CONFLICT (org_id, user_id) DO UPDATE SET role = excluded.role`, orgID, userID, role, s.now())
	return err
}

// RemoveMember takes a user out of a school and ends their sessions there.
func (s *Store) RemoveMember(orgID, userID int64) error {
	if err := affected(s.DB.Exec(`DELETE FROM members WHERE org_id = ? AND user_id = ?`, orgID, userID)); err != nil {
		return err
	}
	_, err := s.DB.Exec(`DELETE FROM sessions WHERE org_id = ? AND user_id = ?`, orgID, userID)
	return err
}

// Member reads one membership.
func (s *Store) Member(orgID, userID int64) (Membership, error) {
	var m Membership
	err := s.DB.QueryRow(`SELECT m.org_id, o.name, m.user_id, u.name, u.email, m.role FROM members m
		JOIN orgs o ON o.id = m.org_id JOIN users u ON u.id = m.user_id WHERE m.org_id = ? AND m.user_id = ?`, orgID, userID).
		Scan(&m.OrgID, &m.OrgName, &m.UserID, &m.Name, &m.Email, &m.Role)
	return m, one(err)
}

// Memberships lists a user's schools.
func (s *Store) Memberships(userID int64) ([]Membership, error) {
	rows, err := s.DB.Query(`SELECT m.org_id, o.name, m.user_id, u.name, u.email, m.role FROM members m
		JOIN orgs o ON o.id = m.org_id JOIN users u ON u.id = m.user_id WHERE m.user_id = ? ORDER BY o.name`, userID)
	return scanMembers(rows, err)
}

// Members lists a school's staff.
func (s *Store) Members(orgID int64) ([]Membership, error) {
	rows, err := s.DB.Query(`SELECT m.org_id, o.name, m.user_id, u.name, u.email, m.role FROM members m
		JOIN orgs o ON o.id = m.org_id JOIN users u ON u.id = m.user_id WHERE m.org_id = ? ORDER BY u.name`, orgID)
	return scanMembers(rows, err)
}

func scanMembers(rows *sql.Rows, err error) ([]Membership, error) {
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Membership
	for rows.Next() {
		var m Membership
		if err := rows.Scan(&m.OrgID, &m.OrgName, &m.UserID, &m.Name, &m.Email, &m.Role); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

// CountAdmins counts a school's admins.
func (s *Store) CountAdmins(orgID int64) (int, error) {
	var n int
	return n, s.DB.QueryRow(`SELECT COUNT(*) FROM members WHERE org_id = ? AND role = 'admin'`, orgID).Scan(&n)
}

// ---------- Invites ----------

// Invite is a link or code that adds someone to a school.
type Invite struct {
	ID        int64
	OrgID     int64
	Role      string
	Note      string
	CreatedAt time.Time
	ExpiresAt time.Time
	Used      bool
}

// CreateInvite stores an invite by the hashes of its link token and code.
func (s *Store) CreateInvite(orgID, by int64, role, note, tokenHash, codeHash string, ttl time.Duration) (int64, error) {
	now := s.Now()
	return insert(s.DB.Exec(`INSERT INTO invites (org_id, role, token_hash, code_hash, note, created_by, created_at, expires_at) VALUES (?,?,?,?,?,?,?,?)`,
		orgID, role, tokenHash, codeHash, note, by, now.Unix(), now.Add(ttl).Unix()))
}

// InviteByHash finds an open invite by token or code hash.
func (s *Store) InviteByHash(h string) (Invite, error) {
	var i Invite
	var c, e int64
	var used sql.NullInt64
	err := s.DB.QueryRow(`SELECT id, org_id, role, note, created_at, expires_at, used_at FROM invites
		WHERE (token_hash = ? OR code_hash = ?)`, h, h).Scan(&i.ID, &i.OrgID, &i.Role, &i.Note, &c, &e, &used)
	if err != nil {
		return i, one(err)
	}
	i.CreatedAt, i.ExpiresAt, i.Used = time.Unix(c, 0), time.Unix(e, 0), used.Valid
	if i.Used || s.Now().After(i.ExpiresAt) {
		return i, ErrNotFound
	}
	return i, nil
}

// UseInvite marks an invite used; it fails if someone used it first.
func (s *Store) UseInvite(id int64) error {
	return affected(s.DB.Exec(`UPDATE invites SET used_at = ? WHERE id = ? AND used_at IS NULL AND expires_at > ?`, s.now(), id, s.now()))
}

// Invites lists a school's open invites.
func (s *Store) Invites(orgID int64) ([]Invite, error) {
	rows, err := s.DB.Query(`SELECT id, org_id, role, note, created_at, expires_at FROM invites
		WHERE org_id = ? AND used_at IS NULL AND expires_at > ? ORDER BY created_at DESC`, orgID, s.now())
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Invite
	for rows.Next() {
		var i Invite
		var c, e int64
		if err := rows.Scan(&i.ID, &i.OrgID, &i.Role, &i.Note, &c, &e); err != nil {
			return nil, err
		}
		i.CreatedAt, i.ExpiresAt = time.Unix(c, 0), time.Unix(e, 0)
		out = append(out, i)
	}
	return out, rows.Err()
}

// RevokeInvite deletes an invite.
func (s *Store) RevokeInvite(orgID, id int64) error {
	return affected(s.DB.Exec(`DELETE FROM invites WHERE org_id = ? AND id = ? AND used_at IS NULL`, orgID, id))
}

// ---------- Sessions and sign-in links ----------

// Session is a signed-in browser.
type Session struct {
	UserID    int64
	OrgID     int64
	CSRF      string
	ExpiresAt time.Time
}

// CreateSession stores a session by its token hash.
func (s *Store) CreateSession(tokenHash string, userID, orgID int64, csrf string, ttl time.Duration) error {
	now := s.Now()
	_, err := s.DB.Exec(`INSERT INTO sessions (token_hash, user_id, org_id, csrf, created_at, expires_at) VALUES (?,?,?,?,?,?)`,
		tokenHash, userID, orgID, csrf, now.Unix(), now.Add(ttl).Unix())
	return err
}

// Session reads a live session.
func (s *Store) Session(tokenHash string) (Session, error) {
	var x Session
	var e int64
	err := s.DB.QueryRow(`SELECT user_id, org_id, csrf, expires_at FROM sessions WHERE token_hash = ? AND expires_at > ?`, tokenHash, s.now()).
		Scan(&x.UserID, &x.OrgID, &x.CSRF, &e)
	x.ExpiresAt = time.Unix(e, 0)
	return x, one(err)
}

// SetSessionOrg switches the school a session works in.
func (s *Store) SetSessionOrg(tokenHash string, orgID int64) error {
	return affected(s.DB.Exec(`UPDATE sessions SET org_id = ? WHERE token_hash = ?`, orgID, tokenHash))
}

// DeleteSession signs out.
func (s *Store) DeleteSession(tokenHash string) error {
	_, err := s.DB.Exec(`DELETE FROM sessions WHERE token_hash = ?`, tokenHash)
	return err
}

// DeleteUserSessions signs a user out everywhere (after a password change).
func (s *Store) DeleteUserSessions(userID int64) error {
	_, err := s.DB.Exec(`DELETE FROM sessions WHERE user_id = ?`, userID)
	return err
}

// CreateMagic stores an email sign-in link and its one-time code.
func (s *Store) CreateMagic(tokenHash, otpHash string, userID int64, ttl time.Duration) error {
	_, err := s.DB.Exec(`DELETE FROM magic WHERE user_id = ? OR expires_at < ?`, userID, s.now())
	if err != nil {
		return err
	}
	_, err = s.DB.Exec(`INSERT INTO magic (token_hash, user_id, otp_hash, expires_at) VALUES (?,?,?,?)`, tokenHash, userID, otpHash, s.Now().Add(ttl).Unix())
	return err
}

// UseMagicLink spends a sign-in link and returns its user.
func (s *Store) UseMagicLink(tokenHash string) (int64, error) {
	var uid int64
	err := s.DB.QueryRow(`DELETE FROM magic WHERE token_hash = ? AND expires_at > ? RETURNING user_id`, tokenHash, s.now()).Scan(&uid)
	return uid, one(err)
}

// UseMagicCode checks a typed one-time code for a sign-in request. After
// five wrong tries the request is spent.
func (s *Store) UseMagicCode(tokenHash, otpHash string) (int64, error) {
	var uid int64
	var want string
	var tries int
	err := s.DB.QueryRow(`SELECT user_id, otp_hash, tries FROM magic WHERE token_hash = ? AND expires_at > ?`, tokenHash, s.now()).Scan(&uid, &want, &tries)
	if err != nil {
		return 0, one(err)
	}
	if want != otpHash {
		if tries >= 4 {
			s.DB.Exec(`DELETE FROM magic WHERE token_hash = ?`, tokenHash)
		} else {
			s.DB.Exec(`UPDATE magic SET tries = tries + 1 WHERE token_hash = ?`, tokenHash)
		}
		return 0, ErrNotFound
	}
	_, err = s.DB.Exec(`DELETE FROM magic WHERE token_hash = ?`, tokenHash)
	return uid, err
}

// Purge removes expired sessions, sign-in links, invites and commands,
// and usage older than keepDays.
func (s *Store) Purge(keepDays int) error {
	now := s.now()
	for _, q := range []string{
		`DELETE FROM sessions WHERE expires_at < ?`,
		`DELETE FROM magic WHERE expires_at < ?`,
		`DELETE FROM invites WHERE expires_at < ? - 2592000`,
		`DELETE FROM commands WHERE expires_at < ? - 2592000`,
		`DELETE FROM pairs WHERE expires_at < ? - 86400`,
	} {
		if _, err := s.DB.Exec(q, now); err != nil {
			return err
		}
	}
	cut := s.Now().AddDate(0, 0, -keepDays).Format("2006-01-02")
	if _, err := s.DB.Exec(`DELETE FROM usage WHERE date < ?`, cut); err != nil {
		return err
	}
	if _, err := s.DB.Exec(`DELETE FROM device_events WHERE at < ?`, now-int64(keepDays)*86400); err != nil {
		return err
	}
	_, err := s.DB.Exec(`DELETE FROM audit WHERE at < ?`, now-int64(keepDays)*86400)
	return err
}

// ---------- Audit ----------

// Audit records who did what. Details never hold PINs, tokens or
// passwords.
//
// The detail is the action's arguments, as a JSON list of strings, so the
// dashboard can show the line in the reader's language (message
// "audit.<action>"). An argument that starts with "@" is a message key.
func (s *Store) Audit(orgID, userID int64, action string, args ...any) {
	list := make([]string, len(args))
	for i, a := range args {
		list[i] = fmt.Sprint(a)
	}
	detail, _ := json.Marshal(list)
	s.DB.Exec(`INSERT INTO audit (org_id, user_id, at, action, detail) VALUES (?,?,?,?,?)`, orgID, userID, s.now(), action, string(detail))
}

// AuditEntry is one line of the audit log.
type AuditEntry struct {
	At     time.Time
	Who    string
	Action string
	Detail string
}

// AuditLog lists a school's latest audit lines.
func (s *Store) AuditLog(orgID int64, limit int) ([]AuditEntry, error) {
	rows, err := s.DB.Query(`SELECT a.at, COALESCE(u.name, ''), a.action, a.detail FROM audit a LEFT JOIN users u ON u.id = a.user_id
		WHERE a.org_id = ? ORDER BY a.id DESC LIMIT ?`, orgID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []AuditEntry
	for rows.Next() {
		var e AuditEntry
		var at int64
		if err := rows.Scan(&at, &e.Who, &e.Action, &e.Detail); err != nil {
			return nil, err
		}
		e.At = time.Unix(at, 0)
		out = append(out, e)
	}
	return out, rows.Err()
}
