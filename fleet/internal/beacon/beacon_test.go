// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package beacon

import (
	"net"
	"testing"
)

func TestParse(t *testing.T) {
	cases := []struct {
		msg string
		ip  string
		url string
		ok  bool
	}{
		{"KHOJ-FLEET-COLLECTOR 1 8762", "192.168.1.20", "http://192.168.1.20:8762", true},
		{"KHOJ-FLEET-COLLECTOR 1 8762", "10.0.0.5", "http://10.0.0.5:8762", true},
		{"KHOJ-FLEET-COLLECTOR 1 8762", "8.8.8.8", "", false}, // never the internet
		{"KHOJ-FLEET-COLLECTOR 1 99999", "10.0.0.5", "", false},
		{"HELLO 8762", "10.0.0.5", "", false},
	}
	for _, c := range cases {
		url, ok := Parse([]byte(c.msg), net.ParseIP(c.ip))
		if ok != c.ok || url != c.url {
			t.Errorf("%q from %s: got %q %v", c.msg, c.ip, url, ok)
		}
	}
}
