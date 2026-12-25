// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package dashboard

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"time"
)

// Instant commands ("Instant commands" in docs/contracts.md).

// Command types.
const (
	CmdLock           = "lock"
	CmdUnlock         = "unlock"
	CmdAddTime        = "add_time"
	CmdPauseInternet  = "pause_internet"
	CmdResumeInternet = "resume_internet"
	// CmdSetPIN sets the guardian PIN the parent typed on the dashboard
	// (as a pin hash), answering the computer's pin_reset_requested.
	CmdSetPIN = "set_pin"
)

// Acknowledgement results.
const (
	ResultDone    = "done"
	ResultFailed  = "failed"
	ResultExpired = "expired"
)

// MaxLockWarning is the longest lock warning the computer accepts.
const MaxLockWarning = 300 * time.Second

// MaxPollWait is the longest a command poll may wait on the dashboard.
const MaxPollWait = 25 * time.Second

// Command is one command from the guardian.
type Command struct {
	ID      string `json:"id"`
	Type    string `json:"type"`
	Minutes int    `json:"minutes,omitempty"`
	// WarningSeconds is for lock: how long the child is warned to save
	// their work first. 0 or missing locks at once.
	WarningSeconds int `json:"warning_seconds,omitempty"`
	// PINHash and RequestedAt are for set_pin.
	PINHash     string `json:"pin_hash,omitempty"`
	RequestedAt string `json:"requested_at,omitempty"`
	IssuedAt    string `json:"issued_at"`
	ExpiresAt   string `json:"expires_at"`
	TTLSeconds  int    `json:"ttl_seconds"`
}

// RemoteState is the computer's state sent with polls and acks.
type RemoteState struct {
	Locked          bool    `json:"locked"`
	InternetPaused  bool    `json:"internet_paused"`
	NowAllowed      bool    `json:"now_allowed"`
	BlockedReason   *string `json:"blocked_reason"`
	TimeLeftMinutes *int    `json:"time_left_minutes"`
	// LockAt is when a lock sent with a warning takes effect (RFC 3339),
	// null if none is waiting.
	LockAt *string `json:"lock_at"`
	// PINResetRequested is when the computer asked for a new guardian PIN
	// (RFC 3339, UTC), null if no request is waiting.
	PINResetRequested *string `json:"pin_reset_requested"`
}

// PollCommands waits up to wait for commands. An empty list means none
// arrived in time.
func (c *Client) PollCommands(ctx context.Context, base, token string, wait time.Duration, st RemoteState) ([]Command, error) {
	wait = min(max(wait, 0), MaxPollWait)
	// The shared client gives up after 20 seconds; a long poll needs the
	// wait plus time for the answer.
	hc := *c.HTTP
	hc.Timeout = wait + 20*time.Second
	cc := *c
	cc.HTTP = &hc
	var out struct {
		Commands []Command `json:"commands"`
	}
	body := map[string]any{"wait": int(wait / time.Second), "state": st}
	if _, err := cc.do(ctx, http.MethodPost, base+"/api/devices/commands/poll", token, "", body, &out); err != nil {
		return nil, err
	}
	return out.Commands, nil
}

// ErrBadCommandID is returned for an id that cannot be put in a path.
var ErrBadCommandID = errors.New("dashboard: bad command id")

// AckCommand acknowledges a command with its result. errCode is sent for
// ResultFailed.
func (c *Client) AckCommand(ctx context.Context, base, token, id, result, errCode string, st RemoteState) error {
	if id == "" || len(id) > 64 || url.PathEscape(id) != id {
		return ErrBadCommandID
	}
	body := map[string]any{"result": result, "state": st}
	if errCode != "" {
		body["error"] = errCode
	}
	_, err := c.do(ctx, http.MethodPost, base+"/api/devices/commands/"+id+"/ack", token, "", body, nil)
	return err
}
