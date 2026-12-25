// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package state

import "time"

// DoneCommand is a dashboard command that was carried out (or refused),
// with the result it was acknowledged with.
type DoneCommand struct {
	ID     string    `json:"id"`
	Result string    `json:"result"`
	Error  string    `json:"error,omitempty"`
	At     time.Time `json:"at"`
}

// Limits on DoneCommands: a command expires 10 minutes after it is issued,
// so a day is far more than enough to recognise one sent again.
const (
	MaxDoneCommands = 200
	DoneCommandKeep = 24 * time.Hour
)
