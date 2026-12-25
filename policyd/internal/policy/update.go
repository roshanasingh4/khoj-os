// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package policy

// Update channels (docs/contracts.md, "OS updates").
const (
	UpdateCanary = "canary"
	UpdateBeta   = "beta"
	UpdateStable = "stable"
)

// NormalizeChannel returns the channel c names: "" is UpdateStable and the
// release channel "dev" is UpdateCanary. ok is false for anything else.
func NormalizeChannel(c string) (string, bool) {
	switch c {
	case "":
		return UpdateStable, true
	case "dev":
		return UpdateCanary, true
	case UpdateCanary, UpdateBeta, UpdateStable:
		return c, true
	}
	return "", false
}

// FeedbackApp is the beta programme's Send feedback (khoj-beta on 8756). It
// is always allowed, like the guardian screen, except in exam mode, and
// cannot be blocked.
const FeedbackApp = "khoj-feedback"
