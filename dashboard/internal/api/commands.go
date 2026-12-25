// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package api

// Khoj OS instant commands ("Instant commands" in Khoj OS
// docs/contracts.md):
//
//	POST /api/devices/commands/poll        device, long-poll, bearer token
//	POST /api/devices/commands/{id}/ack    device, bearer token
//	POST /api/devices/{id}/commands        guardian, session + CSRF
//	GET  /api/devices/{id}/commands/{cid}  guardian, session
//	GET  /api/devices/{id}/remote          guardian, session

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"sync"
	"time"

	"github.com/roshanasingh4/khoj-os/dashboard/internal/auth"
	"github.com/roshanasingh4/khoj-os/dashboard/internal/store"
)

// Command limits. MaxPollWait is in seconds. Polls and acknowledgements
// are counted per device (a 25-second poll is 144 an hour), commands per
// guardian.
const (
	CommandTTL        = 10 * time.Minute
	MaxPollWait       = 25
	PollLimit         = 720
	PollWindow        = time.Hour
	AckLimit          = 600
	AckWindow         = time.Hour
	CommandLimit      = 60
	CommandWindow     = time.Hour
	OnlineWindow      = 60 * time.Second
	maxPollBodyBytes  = 4 << 10
	errCommandUnknown = "not_found"
)

// Command states shown to the guardian.
const (
	CommandPending   = "pending"
	CommandDelivered = "delivered"
)

var commandTypes = map[string]bool{
	store.CommandLock: true, store.CommandUnlock: true, store.CommandAddTime: true,
	store.CommandPauseInternet: true, store.CommandResumeInternet: true,
}

// AddTimeMinutes are the amounts a guardian can add.
var AddTimeMinutes = map[int]bool{15: true, 30: true, 60: true}

var uuidRe = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

// ValidUUID reports whether s looks like a UUID.
func ValidUUID(s string) bool { return uuidRe.MatchString(s) }

// broker wakes the long-polls waiting for one device.
type broker struct {
	mu     sync.Mutex
	wait   map[string]chan struct{}
	closed chan struct{}
	once   sync.Once
}

func newBroker() *broker {
	return &broker{wait: map[string]chan struct{}{}, closed: make(chan struct{})}
}

// watch returns a channel closed at the next notify for deviceID.
func (b *broker) watch(deviceID string) <-chan struct{} {
	b.mu.Lock()
	defer b.mu.Unlock()
	c, ok := b.wait[deviceID]
	if !ok {
		c = make(chan struct{})
		b.wait[deviceID] = c
	}
	return c
}

func (b *broker) notify(deviceID string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if c, ok := b.wait[deviceID]; ok {
		close(c)
		delete(b.wait, deviceID)
	}
}

func (b *broker) close() { b.once.Do(func() { close(b.closed) }) }

// Shutdown ends every long-poll at once, so the server can stop. Call it
// from http.Server.RegisterOnShutdown.
func (a *API) Shutdown() { a.cmds.close() }

func (a *API) registerCommands(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/devices/commands/poll", a.pollCommands)
	mux.HandleFunc("POST /api/devices/commands/{cid}/ack", a.ackCommand)
	mux.HandleFunc("POST /api/devices/{id}/commands", a.createCommand)
	mux.HandleFunc("GET /api/devices/{id}/commands/{cid}", a.getCommand)
	mux.HandleFunc("GET /api/devices/{id}/remote", a.getRemote)
}

// commandsAllow is devicePolicyAllow for the command paths.
func commandsAllow(path string) string {
	parts := splitPath(path)
	switch {
	case len(parts) == 4 && parts[2] == "commands" && parts[3] == "poll":
		return http.MethodPost
	case len(parts) == 5 && parts[2] == "commands" && parts[4] == "ack":
		return http.MethodPost
	case len(parts) == 4 && parts[3] == "commands":
		return http.MethodPost
	case len(parts) == 5 && parts[3] == "commands":
		return "GET, HEAD"
	case len(parts) == 4 && parts[3] == "remote":
		return "GET, HEAD"
	}
	return ""
}

// splitPath splits "/api/devices/x/y" into its non-empty parts.
func splitPath(p string) []string {
	var out []string
	start := -1
	for i := 0; i <= len(p); i++ {
		if i == len(p) || p[i] == '/' {
			if start >= 0 && i > start {
				out = append(out, p[start:i])
			}
			start = i + 1
		}
	}
	if len(out) < 2 || out[0] != "api" || out[1] != "devices" {
		return nil
	}
	return out
}

// RemoteStateBody is the computer's state on a poll or acknowledgement.
// It is decoded loosely: unknown fields are ignored.
type RemoteStateBody struct {
	Locked          *bool   `json:"locked"`
	InternetPaused  *bool   `json:"internet_paused"`
	NowAllowed      *bool   `json:"now_allowed"`
	BlockedReason   *string `json:"blocked_reason"`
	TimeLeftMinutes *int    `json:"time_left_minutes"`
	// PinResetRequested is the forgotten-PIN request's requested_at while
	// one waits, null once none does ("Forgotten PIN").
	PinResetRequested json.RawMessage `json:"pin_reset_requested"`
}

// CommandBody is a command as the computer receives it.
type CommandBody struct {
	ID      string `json:"id"`
	Type    string `json:"type"`
	Minutes int    `json:"minutes,omitempty"`
	// WarningSeconds is for lock: how long the child is warned first.
	WarningSeconds int    `json:"warning_seconds,omitempty"`
	IssuedAt       string `json:"issued_at"`
	ExpiresAt      string `json:"expires_at"`
	TTLSeconds     int    `json:"ttl_seconds"`
	// PinHash and RequestedAt are for set_pin: the new PIN in policyd's
	// hash format, and the request it answers, as the computer sent it.
	PinHash     string `json:"pin_hash,omitempty"`
	RequestedAt string `json:"requested_at,omitempty"`
}

func commandBody(c store.OSCommand, now time.Time) CommandBody {
	return CommandBody{
		ID:             c.ID,
		Type:           c.Type,
		Minutes:        c.Minutes,
		WarningSeconds: c.WarningSeconds,
		IssuedAt:       c.IssuedAt.UTC().Format(time.RFC3339),
		ExpiresAt:      c.ExpiresAt.UTC().Format(time.RFC3339),
		TTLSeconds:     max(0, int(c.ExpiresAt.Sub(now)/time.Second)),
		PinHash:        c.PinHash,
		RequestedAt:    c.RequestedAt,
	}
}

// saveState stores the state a computer sent, if any, and counts as the
// computer being seen.
func (a *API) saveState(ctx context.Context, deviceID string, raw json.RawMessage) {
	now := a.Now()
	if err := a.Store.TouchOSDevice(ctx, deviceID, now); err != nil && !errors.Is(err, store.ErrNotFound) {
		a.Log.Error("touch device", "err", err)
	}
	if len(raw) == 0 || string(raw) == "null" {
		return
	}
	var st RemoteStateBody
	if err := json.Unmarshal(raw, &st); err != nil {
		return
	}
	rs := store.RemoteState{At: now}
	if st.Locked != nil {
		rs.Locked = *st.Locked
	}
	if st.InternetPaused != nil {
		rs.InternetPaused = *st.InternetPaused
	}
	if err := a.Store.SaveRemoteState(ctx, deviceID, rs); err != nil && !errors.Is(err, store.ErrNotFound) {
		a.Log.Error("save remote state", "err", err)
	}
	a.pinResetState(ctx, deviceID, st.PinResetRequested, now)
}

// pinResetState keeps the computer's forgotten-PIN request: its
// requested_at while one waits, null once none does. Anything else is
// ignored, as is a missing field (a computer from before the request).
func (a *API) pinResetState(ctx context.Context, deviceID string, raw json.RawMessage, now time.Time) {
	if len(raw) == 0 {
		return
	}
	var at *string
	if json.Unmarshal(raw, &at) != nil {
		return
	}
	var err error
	switch {
	case at == nil:
		var cur store.PinReset
		if cur, err = a.Store.PinReset(ctx, deviceID); err == nil {
			err = a.Store.ClearPinReset(ctx, deviceID, cur.RequestedAt)
		}
	case len(*at) <= 40:
		if _, perr := time.Parse(time.RFC3339, *at); perr != nil {
			return
		}
		err = a.Store.SavePinReset(ctx, deviceID, *at, now)
	default:
		return
	}
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		a.Log.Error("pin reset", "err", err)
	}
}

type pollRequest struct {
	Wait  *int            `json:"wait"`
	State json.RawMessage `json:"state"`
}

func (a *API) pollCommands(w http.ResponseWriter, r *http.Request) {
	dev, ok := a.authOSDevice(w, r)
	if !ok {
		return
	}
	if !a.dp.poll.Allow(dev.ID) {
		rateLimited(w, PollWindow)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxPollBodyBytes)
	var req pollRequest
	if err := decodeStrict(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, errBadRequest)
		return
	}
	wait := 0
	if req.Wait != nil {
		wait = *req.Wait
	}
	if wait < 0 || wait > MaxPollWait {
		writeError(w, http.StatusBadRequest, errBadRequest)
		return
	}
	a.saveState(r.Context(), dev.ID, req.State)
	deadline := time.NewTimer(time.Duration(wait) * time.Second)
	defer deadline.Stop()
	for {
		// Watch before reading, so a command made in between still wakes us.
		woken := a.cmds.watch(dev.ID)
		cs, err := a.Store.DeliverOSCommands(r.Context(), dev.ID, a.Now())
		if err != nil {
			if r.Context().Err() != nil {
				return
			}
			a.internal(w, "deliver commands", err)
			return
		}
		if len(cs) > 0 || wait == 0 {
			now := a.Now()
			out := make([]CommandBody, len(cs))
			for i, c := range cs {
				out[i] = commandBody(c, now)
			}
			writeJSON(w, http.StatusOK, map[string]any{"commands": out})
			return
		}
		select {
		case <-woken:
		case <-deadline.C:
			writeJSON(w, http.StatusOK, map[string]any{"commands": []CommandBody{}})
			return
		case <-a.cmds.closed:
			writeJSON(w, http.StatusOK, map[string]any{"commands": []CommandBody{}})
			return
		case <-r.Context().Done():
			return
		}
	}
}

type ackRequest struct {
	Result string          `json:"result"`
	Error  string          `json:"error"`
	State  json.RawMessage `json:"state"`
}

var ackErrors = map[string]bool{"": true, "extend_limit": true, "not_onboarded": true, "unsupported": true, "bad_command": true}

func (a *API) ackCommand(w http.ResponseWriter, r *http.Request) {
	dev, ok := a.authOSDevice(w, r)
	if !ok {
		return
	}
	if !a.dp.ack.Allow(dev.ID) {
		rateLimited(w, AckWindow)
		return
	}
	id := r.PathValue("cid")
	if !ValidUUID(id) {
		writeError(w, http.StatusNotFound, errCommandUnknown)
		return
	}
	var req ackRequest
	if err := decodeStrict(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, errBadRequest)
		return
	}
	switch req.Result {
	case store.ResultDone, store.ResultExpired:
		req.Error = ""
	case store.ResultFailed:
		if !ackErrors[req.Error] {
			req.Error = "bad_command"
		}
	default:
		writeError(w, http.StatusBadRequest, errBadRequest)
		return
	}
	c, err := a.Store.AckOSCommand(r.Context(), dev.ID, id, req.Result, req.Error, a.Now())
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, errCommandUnknown)
		return
	}
	if err != nil {
		a.internal(w, "ack command", err)
		return
	}
	if c.Type == store.CommandSetPIN && c.Result == store.ResultDone {
		if err := a.Store.ClearPinReset(r.Context(), dev.ID, c.RequestedAt); err != nil {
			a.Log.Error("clear pin reset", "err", err)
		}
	}
	a.saveState(r.Context(), dev.ID, req.State)
	writeJSON(w, http.StatusOK, map[string]string{"id": c.ID, "result": c.Result})
}

// --- for the guardian ---

// guardianDevice checks the session (and, for writes, the CSRF token and
// origin) and that the account may act on the device in the path. It
// writes the error itself.
func (a *API) guardianDevice(w http.ResponseWriter, r *http.Request, write bool) (store.User, store.OSDevice, bool) {
	u, csrf, ok := a.Session(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, errUnauthorized)
		return u, store.OSDevice{}, false
	}
	if write {
		if err := crossOrigin.Check(r); err != nil || !auth.Equal(r.Header.Get("X-CSRF-Token"), csrf) {
			writeError(w, http.StatusForbidden, errCSRF)
			return u, store.OSDevice{}, false
		}
	}
	d, ok := a.MemberDevice(w, r, u, r.PathValue("id"))
	return u, d, ok
}

// MemberDevice returns the Khoj OS computer id if u may see it: an admin,
// or a member of its group. Anything else is 404, as for a missing
// computer, so ids cannot be probed.
func (a *API) MemberDevice(w http.ResponseWriter, r *http.Request, u store.User, id string) (store.OSDevice, bool) {
	if len(id) != 36 {
		writeError(w, http.StatusNotFound, errNotFound)
		return store.OSDevice{}, false
	}
	d, err := a.Store.OSDevice(r.Context(), id)
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, errNotFound)
		return d, false
	}
	if err != nil {
		a.internal(w, "device lookup", err)
		return d, false
	}
	if u.Role != store.RoleAdmin {
		member, err := a.Store.IsMember(r.Context(), d.GroupID, u.ID)
		if err != nil {
			a.internal(w, "membership", err)
			return d, false
		}
		if !member {
			writeError(w, http.StatusNotFound, errNotFound)
			return d, false
		}
	}
	return d, true
}

// CommandStatus is a command as the guardian sees it.
type CommandStatus struct {
	ID             string `json:"id"`
	Type           string `json:"type"`
	Minutes        int    `json:"minutes,omitempty"`
	WarningSeconds int    `json:"warning_seconds,omitempty"`
	State          string `json:"state"`
	Error          string `json:"error,omitempty"`
	IssuedAt       string `json:"issued_at"`
	ExpiresAt      string `json:"expires_at"`
	DeliveredAt    string `json:"delivered_at,omitempty"`
	AckedAt        string `json:"acked_at,omitempty"`
}

// StatusOf returns what the guardian sees of c at now.
func StatusOf(c store.OSCommand, now time.Time) CommandStatus {
	s := CommandStatus{
		ID:             c.ID,
		Type:           c.Type,
		Minutes:        c.Minutes,
		WarningSeconds: c.WarningSeconds,
		Error:          c.Error,
		IssuedAt:       c.IssuedAt.UTC().Format(time.RFC3339),
		ExpiresAt:      c.ExpiresAt.UTC().Format(time.RFC3339),
	}
	if !c.DeliveredAt.IsZero() {
		s.DeliveredAt = c.DeliveredAt.UTC().Format(time.RFC3339)
	}
	switch {
	case !c.AckedAt.IsZero():
		s.State = c.Result
		s.AckedAt = c.AckedAt.UTC().Format(time.RFC3339)
	case !now.Before(c.ExpiresAt):
		s.State = store.ResultExpired
	case !c.DeliveredAt.IsZero():
		s.State = CommandDelivered
	default:
		s.State = CommandPending
	}
	return s
}

// ErrBadCommand is returned by IssueCommand for an unknown type or minutes.
var ErrBadCommand = errors.New("unknown command or minutes")

// LockWarning is how long a lock warns the child to save their work,
// unless the guardian chose "Lock now without warning".
const LockWarning = 60 * time.Second

// IssueCommand stores a command from guardian u for device d and wakes the
// computer's long-poll. warning is for lock: 0 or LockWarning seconds.
// requestID may be "". It returns the command and whether it is new
// (false for a repeated request id).
func (a *API) IssueCommand(ctx context.Context, u store.User, d store.OSDevice, typ string, minutes, warning int, requestID string) (store.OSCommand, bool, error) {
	if !commandTypes[typ] || (typ == store.CommandAddTime) != (minutes != 0) || (minutes != 0 && !AddTimeMinutes[minutes]) {
		return store.OSCommand{}, false, ErrBadCommand
	}
	if warning != 0 && (typ != store.CommandLock || warning != int(LockWarning/time.Second)) {
		return store.OSCommand{}, false, ErrBadCommand
	}
	if requestID != "" && !ValidUUID(requestID) {
		return store.OSCommand{}, false, ErrBadCommand
	}
	now := a.Now()
	c, created, err := a.Store.CreateOSCommand(ctx, store.OSCommand{
		ID: auth.NewUUID(), DeviceID: d.ID, CreatedBy: u.ID, RequestID: requestID,
		Type: typ, Minutes: minutes, WarningSeconds: warning, IssuedAt: now, ExpiresAt: now.Add(CommandTTL),
	})
	if err != nil {
		return c, false, err
	}
	if created {
		a.cmds.notify(d.ID)
		// The detail is the computer's usual "nickname (group)", so erasing
		// the computer also erases its name here; the command is the action.
		action := "device.command." + typ
		if minutes != 0 {
			action += fmt.Sprintf(".%d", minutes)
		}
		if typ == store.CommandLock && warning == 0 {
			action += ".now"
		}
		detail := fmt.Sprintf("%s (%s)", d.Nickname, d.GroupName)
		if err := a.Store.AddAudit(ctx, store.AuditEntry{At: now, Actor: u.Email, Action: action, Detail: detail}); err != nil {
			a.Log.Error("audit log write failed", "action", "device.command", "err", err)
		}
	}
	return c, created, nil
}

// pinHashRe is policyd's PIN hash format (policyd/internal/pin): PBKDF2-
// SHA256, a 16-byte salt and a 32-byte key, base64url without padding.
var pinHashRe = regexp.MustCompile(`^pbkdf2-sha256\$([0-9]{6,8})\$[A-Za-z0-9_-]{22}\$[A-Za-z0-9_-]{43}$`)

// Iterations a set_pin hash may use: at least what policyd makes itself,
// at most what it accepts.
const (
	MinPinIterations = 600000
	MaxPinIterations = 10000000
)

// ValidPinHash reports whether h is a PIN hash policyd will take.
func ValidPinHash(h string) bool {
	m := pinHashRe.FindStringSubmatch(h)
	if m == nil {
		return false
	}
	n, err := strconv.Atoi(m[1])
	return err == nil && n >= MinPinIterations && n <= MaxPinIterations
}

// ErrNoPinReset is returned by IssueSetPIN when the computer has no
// waiting forgotten-PIN request with that requested_at, or it expired.
var ErrNoPinReset = errors.New("no waiting PIN reset")

// WaitingPinReset returns the computer's forgotten-PIN request if it is
// still waiting at now.
func (a *API) WaitingPinReset(ctx context.Context, deviceID string) (store.PinReset, bool, error) {
	p, err := a.Store.PinReset(ctx, deviceID)
	if errors.Is(err, store.ErrNotFound) {
		return p, false, nil
	}
	if err != nil {
		return p, false, err
	}
	return p, a.Now().Before(p.ReceivedAt.Add(store.PinResetTTL)), nil
}

// IssueSetPIN answers the computer's waiting forgotten-PIN request with
// pinHash, made in guardian u's browser. The dashboard never sees the PIN.
func (a *API) IssueSetPIN(ctx context.Context, u store.User, d store.OSDevice, pinHash, requestedAt string) (store.OSCommand, error) {
	if !ValidPinHash(pinHash) {
		return store.OSCommand{}, ErrBadCommand
	}
	p, ok, err := a.WaitingPinReset(ctx, d.ID)
	if err != nil {
		return store.OSCommand{}, err
	}
	if !ok || p.RequestedAt != requestedAt {
		return store.OSCommand{}, ErrNoPinReset
	}
	now := a.Now()
	c, _, err := a.Store.CreateOSCommand(ctx, store.OSCommand{
		ID: auth.NewUUID(), DeviceID: d.ID, CreatedBy: u.ID, Type: store.CommandSetPIN,
		PinHash: pinHash, RequestedAt: requestedAt, IssuedAt: now, ExpiresAt: now.Add(CommandTTL),
	})
	if err != nil {
		return c, err
	}
	if err := a.Store.SetPinResetCommand(ctx, d.ID, requestedAt, c.ID); err != nil {
		return c, err
	}
	a.cmds.notify(d.ID)
	detail := fmt.Sprintf("%s (%s)", d.Nickname, d.GroupName)
	if err := a.Store.AddAudit(ctx, store.AuditEntry{At: now, Actor: u.Email, Action: "device.command." + store.CommandSetPIN, Detail: detail}); err != nil {
		a.Log.Error("audit log write failed", "action", "device.command", "err", err)
	}
	return c, nil
}

// AllowCommand reports whether guardian u may send another command now.
func (a *API) AllowCommand(u store.User) bool { return a.dp.command.Allow(fmt.Sprint(u.ID)) }

type createCommandRequest struct {
	Type    string `json:"type"`
	Minutes int    `json:"minutes"`
	// WarningSeconds is for lock: 60 (the default) or 0.
	WarningSeconds *int   `json:"warning_seconds"`
	RequestID      string `json:"request_id"`
}

func (a *API) createCommand(w http.ResponseWriter, r *http.Request) {
	u, d, ok := a.guardianDevice(w, r, true)
	if !ok {
		return
	}
	var req createCommandRequest
	if err := decodeStrict(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, errBadRequest)
		return
	}
	if !a.AllowCommand(u) {
		rateLimited(w, CommandWindow)
		return
	}
	warning := 0
	switch {
	case req.WarningSeconds != nil:
		warning = *req.WarningSeconds
	case req.Type == store.CommandLock:
		warning = int(LockWarning / time.Second)
	}
	c, created, err := a.IssueCommand(r.Context(), u, d, req.Type, req.Minutes, warning, req.RequestID)
	switch {
	case errors.Is(err, ErrBadCommand):
		writeError(w, http.StatusBadRequest, errBadRequest)
		return
	case errors.Is(err, store.ErrNotFound):
		writeError(w, http.StatusNotFound, errNotFound)
		return
	case err != nil:
		a.internal(w, "create command", err)
		return
	}
	status := http.StatusOK
	if created {
		status = http.StatusCreated
	}
	writeJSON(w, status, StatusOf(c, a.Now()))
}

func (a *API) getCommand(w http.ResponseWriter, r *http.Request) {
	_, d, ok := a.guardianDevice(w, r, false)
	if !ok {
		return
	}
	id := r.PathValue("cid")
	if !ValidUUID(id) {
		writeError(w, http.StatusNotFound, errNotFound)
		return
	}
	c, err := a.Store.OSCommand(r.Context(), d.ID, id)
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, errNotFound)
		return
	}
	if err != nil {
		a.internal(w, "command", err)
		return
	}
	writeJSON(w, http.StatusOK, StatusOf(c, a.Now()))
}

// RemoteBody is GET /api/devices/{id}/remote.
type RemoteBody struct {
	Online         bool    `json:"online"`
	SeenAt         *string `json:"seen_at"`
	Locked         bool    `json:"locked"`
	InternetPaused bool    `json:"internet_paused"`
	StateAt        *string `json:"state_at"`
}

// Remote returns what the guardian sees of the computer right now.
func (a *API) Remote(ctx context.Context, d store.OSDevice) (RemoteBody, error) {
	st, err := a.Store.RemoteState(ctx, d.ID)
	if err != nil {
		return RemoteBody{}, err
	}
	b := RemoteBody{Locked: st.Locked, InternetPaused: st.InternetPaused}
	if !d.LastSeenAt.IsZero() {
		s := d.LastSeenAt.UTC().Format(time.RFC3339) // the hour only
		b.SeenAt = &s
	}
	// Online comes from the live poll, kept in memory only.
	b.Online = !d.LiveAt.IsZero() && a.Now().Sub(d.LiveAt) < OnlineWindow
	if !st.At.IsZero() {
		s := st.At.UTC().Format(time.RFC3339)
		b.StateAt = &s
	}
	return b, nil
}

func (a *API) getRemote(w http.ResponseWriter, r *http.Request) {
	_, d, ok := a.guardianDevice(w, r, false)
	if !ok {
		return
	}
	b, err := a.Remote(r.Context(), d)
	if err != nil {
		a.internal(w, "remote state", err)
		return
	}
	writeJSON(w, http.StatusOK, b)
}
