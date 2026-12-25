// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package state

import "time"

// Forgotten-PIN request states.
const (
	PINResetWaiting = "waiting"
	PINResetDone    = "done"
	PINResetExpired = "expired"
)

// PINReset is a request to the linked dashboard for a new guardian PIN.
type PINReset struct {
	RequestedAt time.Time `json:"requested_at"`
	State       string    `json:"state"`
}
