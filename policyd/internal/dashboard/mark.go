// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package dashboard

import (
	"net"
	"net/http"
	"time"
)

// SocketMark is set with SO_MARK on every connection to the dashboard, so
// "Pause internet" (enforce.PauseRules) lets the command channel through.
// It must equal enforce.SocketMark.
const SocketMark = 0x4b484a

// markedTransport is http.DefaultTransport with marked sockets.
func markedTransport() *http.Transport {
	t := http.DefaultTransport.(*http.Transport).Clone()
	d := &net.Dialer{Timeout: 30 * time.Second, KeepAlive: 30 * time.Second, Control: markControl}
	t.DialContext = d.DialContext
	return t
}
