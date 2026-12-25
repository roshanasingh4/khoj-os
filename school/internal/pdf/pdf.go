// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package pdf writes simple report PDFs: a title, some lines of text and
// tables, on A4 pages, in the standard Helvetica font (no embedded fonts,
// so the file stays small). Helvetica has no Devanagari: Hindi text is
// replaced by '?', so reports in PDF are in English and the CSV export
// carries both languages.
package pdf

import (
	"bytes"
	"fmt"
	"strings"
	"time"
)

// Doc is a report being written.
type Doc struct {
	pages  []*bytes.Buffer
	cur    *bytes.Buffer
	y      float64
	Title  string
	Footer string
}

const (
	pageW, pageH = 595.0, 842.0
	margin       = 48.0
	lineH        = 14.0
)

// New starts a document.
func New(title, footer string) *Doc {
	d := &Doc{Title: title, Footer: footer}
	d.newPage()
	return d
}

func (d *Doc) newPage() {
	d.cur = &bytes.Buffer{}
	d.pages = append(d.pages, d.cur)
	d.y = pageH - margin
}

func (d *Doc) need(h float64) {
	if d.y-h < margin+24 {
		d.newPage()
	}
}

func esc(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch {
		case r == '(' || r == ')' || r == '\\':
			b.WriteByte('\\')
			b.WriteRune(r)
		case r >= 32 && r < 127:
			b.WriteRune(r)
		case r == '\u2013' || r == '\u2014':
			b.WriteByte('-')
		default:
			b.WriteByte('?')
		}
	}
	return b.String()
}

func (d *Doc) text(x, y float64, size float64, bold bool, s string) {
	f := "F1"
	if bold {
		f = "F2"
	}
	fmt.Fprintf(d.cur, "BT /%s %.1f Tf %.1f %.1f Td (%s) Tj ET\n", f, size, x, y, esc(s))
}

// Heading writes a heading.
func (d *Doc) Heading(s string) {
	d.need(32)
	d.y -= 22
	d.text(margin, d.y, 15, true, s)
	d.y -= 8
}

// Line writes one line of text (cut to fit).
func (d *Doc) Line(s string) {
	d.need(lineH)
	d.y -= lineH
	if len(s) > 100 {
		s = s[:100]
	}
	d.text(margin, d.y, 10, false, s)
}

// Table writes a table; widths are fractions of the page width.
func (d *Doc) Table(head []string, widths []float64, rows [][]string) {
	w := pageW - 2*margin
	row := func(cells []string, bold bool) {
		d.need(lineH + 4)
		d.y -= lineH + 2
		x := margin
		for i, c := range cells {
			cw := w * widths[i]
			max := int(cw / 5.2)
			if len(c) > max && max > 1 {
				c = c[:max-1] + "."
			}
			d.text(x, d.y, 9.5, bold, c)
			x += cw
		}
	}
	row(head, true)
	fmt.Fprintf(d.cur, "%.1f %.1f m %.1f %.1f l 0.6 w S\n", margin, d.y-4, pageW-margin, d.y-4)
	d.y -= 2
	for _, r := range rows {
		row(r, false)
	}
	d.y -= 6
}

// Bytes finishes the document.
func (d *Doc) Bytes(now time.Time) []byte {
	var out bytes.Buffer
	var offs []int
	obj := func(body string) {
		offs = append(offs, out.Len())
		fmt.Fprintf(&out, "%d 0 obj\n%s\nendobj\n", len(offs), body)
	}
	out.WriteString("%PDF-1.4\n%\xe2\xe3\xcf\xd3\n")
	n := len(d.pages)
	// 1 catalog, 2 pages, 3 F1, 4 F2, then per page: page, contents.
	obj("<< /Type /Catalog /Pages 2 0 R >>")
	kids := make([]string, n)
	for i := range d.pages {
		kids[i] = fmt.Sprintf("%d 0 R", 5+2*i)
	}
	obj(fmt.Sprintf("<< /Type /Pages /Count %d /Kids [%s] >>", n, strings.Join(kids, " ")))
	obj("<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica /Encoding /WinAnsiEncoding >>")
	obj("<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica-Bold /Encoding /WinAnsiEncoding >>")
	for i, p := range d.pages {
		var c bytes.Buffer
		fmt.Fprintf(&c, "BT /F2 9 Tf %.1f %.1f Td (%s) Tj ET\n", margin, pageH-28, esc(d.Title))
		fmt.Fprintf(&c, "BT /F1 8 Tf %.1f %.1f Td (%s) Tj ET\n", margin, 24.0, esc(fmt.Sprintf("%s   Page %d of %d   %s", d.Footer, i+1, n, now.Format("2006-01-02 15:04"))))
		c.Write(p.Bytes())
		obj(fmt.Sprintf("<< /Type /Page /Parent 2 0 R /MediaBox [0 0 %.0f %.0f] /Resources << /Font << /F1 3 0 R /F2 4 0 R >> >> /Contents %d 0 R >>", pageW, pageH, 6+2*i))
		obj(fmt.Sprintf("<< /Length %d >>\nstream\n%sendstream", c.Len(), c.String()))
	}
	xref := out.Len()
	fmt.Fprintf(&out, "xref\n0 %d\n0000000000 65535 f \n", len(offs)+1)
	for _, o := range offs {
		fmt.Fprintf(&out, "%010d 00000 n \n", o)
	}
	fmt.Fprintf(&out, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(offs)+1, xref)
	return out.Bytes()
}
