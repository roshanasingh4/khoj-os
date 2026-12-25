// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package daemon

import "testing"

// Device names follow the dashboard's rule (printable characters), so a
// name the device takes never fails at claim start.
func TestDeviceNamesArePrintable(t *testing.T) {
	for _, ok := range []string{"Ravi's PC", "रवि का कंप्यूटर", "Lab 2 · PC 14"} {
		if !validName(ok) {
			t.Errorf("%q refused", ok)
		}
	}
	for _, bad := range []string{"PC\u200b", "PC\u00a0 2", "a\u202eb", "tab\tname", "\u2028"} {
		if validName(bad) {
			t.Errorf("%q accepted", bad)
		}
	}
}
