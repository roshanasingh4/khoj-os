// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package daemon

import "github.com/roshanasingh4/khoj-os/policyd/internal/state"

// redactState leaves the device id out of /v1/state bodies on the TCP API
// (security review D1): no page needs it, and a student who knows it could
// ask for the computer to be linked again in their name. The admin socket
// still has it.
func redactState(out any, admin bool) any {
	if admin {
		return out
	}
	if s, ok := out.(StateResponse); ok {
		s.DeviceID = ""
		return s
	}
	if s, ok := out.(OnboardingResponse); ok {
		s.DeviceID = ""
		return s
	}
	return out
}

// noteLinkLostLocked records that the dashboard revoked the link, for the
// guardian screen. Events stay on this computer.
func (d *Daemon) noteLinkLostLocked() {
	d.st.AddEvent(state.EventLinkLost, d.nowLocked())
}
