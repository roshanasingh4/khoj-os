// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

//go:build !linux

package clock

import "time"

var processStart = time.Now()

// bootTime falls back to Go's monotonic clock outside Linux.
func bootTime() time.Duration { return time.Since(processStart) }
