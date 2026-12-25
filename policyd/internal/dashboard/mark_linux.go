// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package dashboard

import (
	"syscall"
)

// markControl sets SO_MARK. Without CAP_NET_ADMIN (tests, -dry-run as a
// user) the mark cannot be set; the connection is made anyway.
func markControl(_, _ string, c syscall.RawConn) error {
	return c.Control(func(fd uintptr) {
		_ = syscall.SetsockoptInt(int(fd), syscall.SOL_SOCKET, syscall.SO_MARK, SocketMark)
	})
}
