// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package policy

// ExamSession is a school lab exam run by the exam agent (docs/contracts.md,
// "School lab exam mode"), on top of the device policy. It is never part of
// the policy's JSON.
type ExamSession struct {
	ID string
	// StartURL is the exam page (the agent's, 127.0.0.1:8760).
	StartURL string
	// Apps are the only apps allowed; nothing newer, no store app.
	Apps        []string
	Printing    bool
	Screenshots bool
	Clipboard   bool
}
