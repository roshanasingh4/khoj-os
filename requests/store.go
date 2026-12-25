// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package requests

import (
	"context"
	"errors"
	"slices"
	"sort"
	"sync"
	"time"
)

// Store errors.
var (
	ErrNoRow     = errors.New("requests: not found")
	ErrDuplicate = errors.New("requests: already exists")
	ErrConflict  = errors.New("requests: changed since it was read")
)

// Filter selects requests.
type Filter struct {
	DeviceIDs []string // nil: every device
	States    []State  // nil: every state
	Kind      Kind     // "": every kind
	Since     time.Time
	Limit     int // 0: 200
}

// AuditEntry is one line of the audit log approvers see.
type AuditEntry struct {
	ID         int64     `json:"id"`
	At         time.Time `json:"at"`
	DeviceID   string    `json:"device_id"`
	RequestKey string    `json:"request_key,omitempty"`
	Kind       Kind      `json:"kind,omitempty"`
	// Action: created, auto_approved, auto_denied, approved, denied,
	// expired, cancelled, applied, apply_failed, decided_on_computer,
	// refused (exam mode or rate limit), rules_changed.
	Action string `json:"action"`
	// Actor: the approver's email, "rule", "computer" or "".
	Actor  string `json:"actor,omitempty"`
	Detail string `json:"detail,omitempty"`
}

// Store keeps requests, rules, approver names and the audit log. MemStore
// is for tests and the demo; SQLStore is for the dashboards.
type Store interface {
	// Insert stores a new request. ErrDuplicate if the device already has
	// a request with r.ID.
	Insert(ctx context.Context, r Request) error
	ByKey(ctx context.Context, key string) (Request, error)
	ByDeviceID(ctx context.Context, deviceID, id string) (Request, error)
	// Update replaces a request if its stored Version is r.Version-1.
	Update(ctx context.Context, r Request) error
	List(ctx context.Context, f Filter) ([]Request, error)
	// Created returns how many requests of kind deviceID made since since,
	// and when the oldest of them was made.
	Created(ctx context.Context, deviceID string, kind Kind, since time.Time) (int, time.Time, error)

	Rules(ctx context.Context, scope string) ([]Rule, error)
	SetRules(ctx context.Context, scope string, rules []Rule) error

	// ApproverName is what the children call the approver ("Mummy").
	ApproverName(ctx context.Context, actorID string) (string, error)
	SetApproverName(ctx context.Context, actorID, name string) error

	AddAudit(ctx context.Context, e AuditEntry) error
	// Audit returns the newest entries for the devices, newest first.
	Audit(ctx context.Context, deviceIDs []string, limit int) ([]AuditEntry, error)

	// Purge deletes final requests and audit entries older than before.
	Purge(ctx context.Context, before time.Time) (int64, error)
}

// MemStore is a Store in memory.
type MemStore struct {
	mu    sync.Mutex
	reqs  map[string]Request // by key
	rules map[string][]Rule
	names map[string]string
	audit []AuditEntry
}

// NewMemStore returns an empty MemStore.
func NewMemStore() *MemStore {
	return &MemStore{reqs: map[string]Request{}, rules: map[string][]Rule{}, names: map[string]string{}}
}

var _ Store = (*MemStore)(nil)

func (m *MemStore) Insert(_ context.Context, r Request) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.reqs[r.Key]; ok {
		return ErrDuplicate
	}
	for _, x := range m.reqs {
		if x.DeviceID == r.DeviceID && x.ID == r.ID {
			return ErrDuplicate
		}
	}
	m.reqs[r.Key] = r
	return nil
}

func (m *MemStore) ByKey(_ context.Context, key string) (Request, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	r, ok := m.reqs[key]
	if !ok {
		return Request{}, ErrNoRow
	}
	return r, nil
}

func (m *MemStore) ByDeviceID(_ context.Context, deviceID, id string) (Request, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, r := range m.reqs {
		if r.DeviceID == deviceID && r.ID == id {
			return r, nil
		}
	}
	return Request{}, ErrNoRow
}

func (m *MemStore) Update(_ context.Context, r Request) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	old, ok := m.reqs[r.Key]
	if !ok {
		return ErrNoRow
	}
	if old.Version != r.Version-1 {
		return ErrConflict
	}
	m.reqs[r.Key] = r
	return nil
}

func (m *MemStore) List(_ context.Context, f Filter) ([]Request, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []Request
	for _, r := range m.reqs {
		if f.DeviceIDs != nil && !slices.Contains(f.DeviceIDs, r.DeviceID) {
			continue
		}
		if f.States != nil && !slices.Contains(f.States, r.State) {
			continue
		}
		if f.Kind != "" && r.Kind != f.Kind {
			continue
		}
		if !f.Since.IsZero() && r.CreatedAt.Before(f.Since) {
			continue
		}
		out = append(out, r)
	}
	sort.Slice(out, func(i, j int) bool {
		if !out[i].CreatedAt.Equal(out[j].CreatedAt) {
			return out[i].CreatedAt.After(out[j].CreatedAt)
		}
		return out[i].Key < out[j].Key
	})
	limit := f.Limit
	if limit <= 0 {
		limit = 200
	}
	if len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

func (m *MemStore) Created(_ context.Context, deviceID string, kind Kind, since time.Time) (int, time.Time, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	n := 0
	var oldest time.Time
	for _, r := range m.reqs {
		if r.DeviceID != deviceID || r.Kind != kind || r.CreatedAt.Before(since) {
			continue
		}
		n++
		if oldest.IsZero() || r.CreatedAt.Before(oldest) {
			oldest = r.CreatedAt
		}
	}
	return n, oldest, nil
}

func (m *MemStore) Rules(_ context.Context, scope string) ([]Rule, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return slices.Clone(m.rules[scope]), nil
}

func (m *MemStore) SetRules(_ context.Context, scope string, rules []Rule) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.rules[scope] = slices.Clone(rules)
	return nil
}

func (m *MemStore) ApproverName(_ context.Context, actorID string) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.names[actorID], nil
}

func (m *MemStore) SetApproverName(_ context.Context, actorID, name string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if name == "" {
		delete(m.names, actorID)
	} else {
		m.names[actorID] = name
	}
	return nil
}

func (m *MemStore) AddAudit(_ context.Context, e AuditEntry) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	e.ID = int64(len(m.audit) + 1)
	m.audit = append(m.audit, e)
	return nil
}

func (m *MemStore) Audit(_ context.Context, deviceIDs []string, limit int) ([]AuditEntry, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if limit <= 0 {
		limit = 100
	}
	var out []AuditEntry
	for i := len(m.audit) - 1; i >= 0 && len(out) < limit; i-- {
		if deviceIDs == nil || slices.Contains(deviceIDs, m.audit[i].DeviceID) {
			out = append(out, m.audit[i])
		}
	}
	return out, nil
}

func (m *MemStore) Purge(_ context.Context, before time.Time) (int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var n int64
	for k, r := range m.reqs {
		if r.State.Final() && r.CreatedAt.Before(before) {
			delete(m.reqs, k)
			n++
		}
	}
	kept := m.audit[:0]
	for _, e := range m.audit {
		if !e.At.Before(before) {
			kept = append(kept, e)
		}
	}
	m.audit = kept
	return n, nil
}
