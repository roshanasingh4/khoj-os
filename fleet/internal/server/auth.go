// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package server

import (
	"context"
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	pbkdfIter   = 600_000
	sessionLife = 12 * time.Hour
)

func hashPassword(pw string) (string, error) {
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	k, err := pbkdf2.Key(sha256.New, pw, salt, pbkdfIter, 32)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("pbkdf2-sha256$%d$%s$%s", pbkdfIter, base64.RawStdEncoding.EncodeToString(salt),
		base64.RawStdEncoding.EncodeToString(k)), nil
}

func checkPassword(stored, pw string) bool {
	p := strings.Split(stored, "$")
	if len(p) != 4 || p[0] != "pbkdf2-sha256" {
		return false
	}
	iter, err := strconv.Atoi(p[1])
	salt, err2 := base64.RawStdEncoding.DecodeString(p[2])
	want, err3 := base64.RawStdEncoding.DecodeString(p[3])
	if err != nil || err2 != nil || err3 != nil || iter < 1 {
		return false
	}
	got, err := pbkdf2.Key(sha256.New, pw, salt, iter, len(want))
	return err == nil && subtle.ConstantTimeCompare(got, want) == 1
}

// dummyHash keeps a wrong name as slow as a wrong password.
var dummyHash, _ = hashPassword("not a real password")

// SetUser adds a user or changes their password.
func (s *Store) SetUser(ctx context.Context, name, pw string) error {
	if name == "" || len(name) > 64 || len(pw) < 10 {
		return errors.New("a name and a password of at least 10 characters are needed")
	}
	h, err := hashPassword(pw)
	if err != nil {
		return err
	}
	_, err = s.db.ExecContext(ctx, `INSERT INTO users(name, pass, created_at) VALUES(?, ?, ?)
		ON CONFLICT(name) DO UPDATE SET pass = excluded.pass`, name, h, ts(s.Now()))
	if err == nil {
		_, err = s.db.ExecContext(ctx, `DELETE FROM sessions WHERE user = ?`, name)
	}
	return err
}

// Login checks a password and starts a session. It returns the session
// cookie value.
func (s *Store) Login(ctx context.Context, name, pw string) (string, bool, error) {
	var stored string
	err := s.db.QueryRowContext(ctx, `SELECT pass FROM users WHERE name = ?`, name).Scan(&stored)
	if errors.Is(err, sql.ErrNoRows) {
		checkPassword(dummyHash, pw)
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	if !checkPassword(stored, pw) {
		return "", false, nil
	}
	id, csrf := randToken(), randToken()
	_, err = s.db.ExecContext(ctx, `INSERT INTO sessions(id_hash, user, csrf, expires) VALUES(?, ?, ?, ?)`,
		sessHash(id), name, csrf, ts(s.Now().Add(sessionLife)))
	_, _ = s.db.ExecContext(ctx, `DELETE FROM sessions WHERE expires < ?`, ts(s.Now()))
	return id, err == nil, err
}

// Session is a signed-in user.
type Session struct {
	User string
	CSRF string
	id   string
}

// Session returns the session for a cookie value.
func (s *Store) Session(ctx context.Context, id string) (*Session, error) {
	if id == "" {
		return nil, nil
	}
	var se Session
	var exp string
	err := s.db.QueryRowContext(ctx, `SELECT user, csrf, expires FROM sessions WHERE id_hash = ?`, sessHash(id)).
		Scan(&se.User, &se.CSRF, &exp)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if parseTS(exp).Before(s.Now()) {
		return nil, nil
	}
	se.id = id
	return &se, nil
}

// Logout ends a session.
func (s *Store) Logout(ctx context.Context, id string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM sessions WHERE id_hash = ?`, sessHash(id))
	return err
}

func sessHash(id string) string {
	h := sha256.Sum256([]byte("khoj-fleet-session\n" + id))
	return hex.EncodeToString(h[:])
}

func randToken() string {
	b := make([]byte, 32)
	_, _ = rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}

// NewToken makes a school upload token.
func NewToken() string { return "kft_" + randToken() }

// limiter counts failures per key in a window.
type limiter struct {
	mu     sync.Mutex
	max    int
	window time.Duration
	hits   map[string][]time.Time
}

func newLimiter(max int, window time.Duration) *limiter {
	return &limiter{max: max, window: window, hits: map[string][]time.Time{}}
}

// allow records a hit and reports whether the key is under the limit.
func (l *limiter) allow(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := time.Now()
	h := l.hits[key][:0]
	for _, t := range l.hits[key] {
		if now.Sub(t) < l.window {
			h = append(h, t)
		}
	}
	if len(h) >= l.max {
		l.hits[key] = h
		return false
	}
	l.hits[key] = append(h, now)
	if len(l.hits) > 10000 {
		l.hits = map[string][]time.Time{}
	}
	return true
}
