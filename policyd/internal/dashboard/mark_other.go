// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

//go:build !linux

package dashboard

import "syscall"

// markControl does nothing where there is no SO_MARK.
func markControl(_, _ string, _ syscall.RawConn) error { return nil }
