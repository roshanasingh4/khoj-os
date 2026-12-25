// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package store defines the storage interface of the dashboard server.
// SQLite (package store/sqlite) is the only implementation today; the
// interface keeps the rest of the server independent of it so another
// database can be added later.
package store

import (
	"context"
	"errors"
	"time"
)

// Errors returned by Store implementations.
var (
	ErrNotFound  = errors.New("not found")
	ErrDuplicate = errors.New("already exists")
	ErrLimit     = errors.New("limit reached")
)

// Role is a dashboard account role.
type Role string

// Roles.
const (
	RoleAdmin  Role = "admin"
	RoleViewer Role = "viewer"
)

// Valid reports whether r is a known role.
func (r Role) Valid() bool { return r == RoleAdmin || r == RoleViewer }

// Settings are the server-wide settings an admin can change.
type Settings struct {
	ServerName          string
	RetentionDays       int
	ReportIntervalHours int
}

// DefaultSettings are used until an admin changes them.
var DefaultSettings = Settings{ServerName: "Khoj dashboard", RetentionDays: 400, ReportIntervalHours: 6}

// User is a dashboard account (an admin, or a parent or teacher viewer).
type User struct {
	ID           int64
	Email        string
	PasswordHash string
	Role         Role
	CreatedAt    time.Time
}

// Session is a signed-in browser session.
type Session struct {
	UserID     int64
	CSRF       string
	CreatedAt  time.Time
	LastSeenAt time.Time
}

// Group is a class or a family.
type Group struct {
	ID          int64
	Name        string
	CreatedAt   time.Time
	DeviceCount int
	MemberCount int
}

// Device is a linked Khoj browser. Nickname is chosen by the admin when the
// pairing code is made; DeviceName is suggested by the browser.
type Device struct {
	ID           string
	GroupID      int64
	Nickname     string
	DeviceName   string
	Platform     string
	KhojVersion  string
	CreatedAt    time.Time
	LastReportAt time.Time // zero if the device has never reported
}

// AuditRetention is how long audit entries are kept: one year, whatever
// the data retention setting (compliance/DATA-MAP.md C4).
const AuditRetention = 365 * 24 * time.Hour

// AuditEntry records an action taken on the dashboard.
type AuditEntry struct {
	ID     int64
	At     time.Time
	Actor  string // email of the account, or "" for a device or the system
	Action string
	Detail string
}

// Store is the part of the dashboard server's storage that the device
// policy extension needs. The methods are copied unchanged from the Store
// interface in khoj-browser server/internal/store; DevicePolicyStore (in
// devicepolicy.go) is the new part.
type Store interface {
	Close() error
	Ping(ctx context.Context) error

	Settings(ctx context.Context) (Settings, error)

	CountAdmins(ctx context.Context) (int, error)
	CreateUser(ctx context.Context, email, passwordHash string, role Role, now time.Time) (int64, error)
	UserByID(ctx context.Context, id int64) (User, error)
	UserByEmail(ctx context.Context, email string) (User, error)
	SetPassword(ctx context.Context, userID int64, passwordHash string) error

	CreateSession(ctx context.Context, tokenHash []byte, userID int64, csrf string, now time.Time) error
	// SessionByHash returns the session and its user.
	SessionByHash(ctx context.Context, tokenHash []byte) (Session, User, error)
	TouchSession(ctx context.Context, tokenHash []byte, now time.Time) error
	DeleteSession(ctx context.Context, tokenHash []byte) error

	CreateGroup(ctx context.Context, name string, now time.Time) (int64, error)
	Group(ctx context.Context, id int64) (Group, error)
	// ListGroups returns all groups if userID is 0, else the groups userID belongs to.
	ListGroups(ctx context.Context, userID int64) ([]Group, error)
	IsMember(ctx context.Context, groupID, userID int64) (bool, error)
	AddMember(ctx context.Context, groupID, userID int64) error

	DeviceByTokenHash(ctx context.Context, tokenHash []byte) (Device, error)
	Device(ctx context.Context, id string) (Device, error)
	// DeleteDevice removes the device and all its data.
	DeleteDevice(ctx context.Context, id string) error

	AddAudit(ctx context.Context, e AuditEntry) error
	// PurgeAudit deletes audit entries older than before (see AuditRetention).
	PurgeAudit(ctx context.Context, before time.Time) (int64, error)

	DevicePolicyStore
	NotifyStore
}
