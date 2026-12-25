// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package pdf

import (
	"bytes"
	"fmt"
	"regexp"
	"strconv"
	"testing"
	"time"
)

func TestWriteAndExtract(t *testing.T) {
	d := New("Lab report (test)", time.Date(2026, 12, 25, 9, 0, 0, 0, time.UTC))
	p := d.AddPage()
	p.Text(40, 60, 18, true, Hex("#141820"), "Lab report · Govt. School (Rampur)")
	p.TextRight(555, 60, 10, false, Hex("#4E5768"), "25 Dec 2026")
	p.Rect(40, 80, 515, 1, Hex("#E4E7EC"))
	p.Line(40, 100, 555, 100, 0.5, Hex("#C9CFD9"))
	p.Circle(50, 120, 4, Hex("#0B7A4B"))
	p.Modules(40, 140, 2, 3, func(x, y int) bool { return (x+y)%2 == 0 })
	d.AddPage().Text(40, 60, 12, false, RGB{}, "Page two")
	payload := []byte("\x1f\x8b binary >>\nstream\n bundle bytes")
	d.Attach("lab-report.khojfleet", "Signed lab records", payload)
	out := d.Bytes()

	got, err := Extract(out)
	if err != nil || !bytes.Equal(got, payload) {
		t.Fatalf("extract: %v %q", err, got)
	}
	// Every xref offset points at its object.
	m := regexp.MustCompile(`(?s)xref\n0 (\d+)\n0000000000 65535 f \n(.*?)trailer`).FindSubmatch(out)
	if m == nil {
		t.Fatal("no xref")
	}
	n, _ := strconv.Atoi(string(m[1]))
	for i := 1; i < n; i++ {
		off, _ := strconv.Atoi(string(m[2][(i-1)*20 : (i-1)*20+10]))
		want := fmt.Sprintf("%d 0 obj", i)
		if !bytes.HasPrefix(out[off:], []byte(want)) {
			t.Fatalf("object %d is not at %d", i, off)
		}
	}
	if _, err := Extract([]byte("%PDF-1.7\nnothing")); err != ErrNoAttachment {
		t.Fatalf("want no attachment, got %v", err)
	}
	if w := Width("0000", 10, false); w < 22 || w > 23 {
		t.Fatalf("width %v", w)
	}
}
