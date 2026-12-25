// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package pdf

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestPDF(t *testing.T) {
	d := New("Lab usage", "Test school")
	d.Heading("Lab usage (aggregate)")
	d.Line("From 2026-12-01 to 2026-12-07 (Hindi: \u0915\u0916)")
	var rows [][]string
	for i := 0; i < 120; i++ {
		rows = append(rows, []string{"2026-12-01", fmt.Sprintf("Lab %d (a)", i), "12", "340"})
	}
	d.Table([]string{"Date", "Lab", "Computers", "Minutes"}, []float64{.25, .35, .2, .2}, rows)
	b := d.Bytes(time.Unix(0, 0))
	if !bytes.HasPrefix(b, []byte("%PDF-1.4")) || !bytes.HasSuffix(b, []byte("%%EOF\n")) {
		t.Fatal("not a PDF")
	}
	if !bytes.Contains(b, []byte(`(Lab 3 \(a\)) Tj`)) {
		t.Fatal("parentheses not escaped")
	}
	if len(d.pages) < 3 {
		t.Fatalf("120 rows should take several pages, got %d", len(d.pages))
	}
	// With PDF_OUT set, CI checks the file with pdfinfo and pdftotext.
	if out := os.Getenv("PDF_OUT"); out != "" {
		os.WriteFile(filepath.Join(out, "test.pdf"), b, 0o644)
	}
}
