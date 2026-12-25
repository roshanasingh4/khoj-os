// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package pdf writes small, plain PDF reports (A4, Helvetica, lines and
// boxes) with a file attached, and reads that file back. The attached file
// is the signed bundle the report summarises, so a PDF printed or emailed
// to a funder can still be checked record by record.
//
// It reads back attachments from PDFs it wrote. A PDF re-saved by another
// program may store the attachment differently; import the bundle file
// instead in that case.
package pdf

import (
	"bytes"
	"compress/zlib"
	"crypto/md5"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// A4 in points.
const (
	W = 595.28
	H = 841.89
)

// RGB is a colour, 0 to 1 each.
type RGB struct{ R, G, B float64 }

// Hex makes an RGB from "#RRGGBB".
func Hex(s string) RGB {
	s = strings.TrimPrefix(s, "#")
	v, _ := strconv.ParseUint(s, 16, 32)
	return RGB{float64(v>>16&0xff) / 255, float64(v>>8&0xff) / 255, float64(v&0xff) / 255}
}

// Doc is a document being written.
type Doc struct {
	Title   string
	Created time.Time
	pages   []*Page
	files   []file
}

type file struct {
	name, desc string
	data       []byte
}

// Page is one page. Coordinates are from the top left, in points.
type Page struct {
	buf bytes.Buffer
}

// New starts a document.
func New(title string, created time.Time) *Doc { return &Doc{Title: title, Created: created} }

// AddPage adds an A4 page.
func (d *Doc) AddPage() *Page {
	p := &Page{}
	d.pages = append(d.pages, p)
	return p
}

// Attach embeds a file.
func (d *Doc) Attach(name, desc string, data []byte) {
	d.files = append(d.files, file{name, desc, data})
}

func f(v float64) string { return strconv.FormatFloat(v, 'f', 2, 64) }

// Text draws s with its baseline at y.
func (p *Page) Text(x, y, size float64, bold bool, c RGB, s string) {
	font := "F1"
	if bold {
		font = "F2"
	}
	fmt.Fprintf(&p.buf, "BT /%s %s Tf %s %s %s rg %s %s Td (%s) Tj ET\n", font, f(size), f(c.R), f(c.G), f(c.B),
		f(x), f(H-y), escape(s))
}

// Mono draws s in Courier (for hashes and key fingerprints).
func (p *Page) Mono(x, y, size float64, c RGB, s string) {
	fmt.Fprintf(&p.buf, "BT /F3 %s Tf %s %s %s rg %s %s Td (%s) Tj ET\n", f(size), f(c.R), f(c.G), f(c.B), f(x), f(H-y), escape(s))
}

// TextRight draws s ending at x.
func (p *Page) TextRight(x, y, size float64, bold bool, c RGB, s string) {
	p.Text(x-Width(s, size, bold), y, size, bold, c, s)
}

// Rect fills a rectangle.
func (p *Page) Rect(x, y, w, h float64, c RGB) {
	fmt.Fprintf(&p.buf, "%s %s %s rg %s %s %s %s re f\n", f(c.R), f(c.G), f(c.B), f(x), f(H-y-h), f(w), f(h))
}

// Line draws a line.
func (p *Page) Line(x1, y1, x2, y2, width float64, c RGB) {
	fmt.Fprintf(&p.buf, "%s %s %s RG %s w %s %s m %s %s l S\n", f(c.R), f(c.G), f(c.B), f(width), f(x1), f(H-y1), f(x2), f(H-y2))
}

// Circle fills a circle (for status dots).
func (p *Page) Circle(cx, cy, r float64, c RGB) {
	k := 0.5523 * r
	y := H - cy
	fmt.Fprintf(&p.buf, "%s %s %s rg %s %s m %s %s %s %s %s %s c %s %s %s %s %s %s c %s %s %s %s %s %s c %s %s %s %s %s %s c f\n",
		f(c.R), f(c.G), f(c.B), f(cx+r), f(y),
		f(cx+r), f(y+k), f(cx+k), f(y+r), f(cx), f(y+r),
		f(cx-k), f(y+r), f(cx-r), f(y+k), f(cx-r), f(y),
		f(cx-r), f(y-k), f(cx-k), f(y-r), f(cx), f(y-r),
		f(cx+k), f(y-r), f(cx+r), f(y-k), f(cx+r), f(y))
}

// Modules draws a QR code (size x size modules, black(x, y)) at x, y.
func (p *Page) Modules(x, y, module float64, size int, black func(x, y int) bool) {
	p.buf.WriteString("0 0 0 rg\n")
	for j := 0; j < size; j++ {
		for i := 0; i < size; i++ {
			if black(i, j) {
				fmt.Fprintf(&p.buf, "%s %s %s %s re\n", f(x+float64(i)*module), f(H-y-float64(j+1)*module), f(module), f(module))
			}
		}
	}
	p.buf.WriteString("f\n")
}

// winAnsi maps the few non-ASCII characters reports use; others become "?".
var winAnsi = map[rune]byte{'·': 0xB7, '–': 0x96, '—': 0x97, '’': 0x92, '‘': 0x91, '“': 0x93, '”': 0x94, '…': 0x85,
	'₹': 'R', '×': 0xD7, '°': 0xB0, '≥': '>', '≤': '<', '→': '>'}

func encode(s string) []byte {
	var out []byte
	for _, r := range s {
		switch {
		case r >= 0x20 && r < 0x7f:
			out = append(out, byte(r))
		case winAnsi[r] != 0:
			out = append(out, winAnsi[r])
		default:
			out = append(out, '?')
		}
	}
	return out
}

func escape(s string) string {
	var b strings.Builder
	for _, c := range encode(s) {
		switch c {
		case '(', ')', '\\':
			b.WriteByte('\\')
			b.WriteByte(c)
		default:
			if c >= 0x80 {
				fmt.Fprintf(&b, "\\%03o", c)
			} else {
				b.WriteByte(c)
			}
		}
	}
	return b.String()
}

// helvetica holds Helvetica advance widths for ASCII 32 to 126 (per 1000).
var helvetica = [95]int{278, 278, 355, 556, 556, 889, 667, 191, 333, 333, 389, 584, 278, 333, 278, 278,
	556, 556, 556, 556, 556, 556, 556, 556, 556, 556, 278, 278, 584, 584, 584, 556,
	1015, 667, 667, 722, 722, 667, 611, 778, 722, 278, 500, 667, 556, 833, 722, 778,
	667, 778, 722, 667, 611, 722, 667, 944, 667, 667, 611, 278, 278, 278, 469, 556,
	333, 556, 556, 500, 556, 556, 278, 556, 556, 222, 222, 500, 222, 833, 556, 556,
	556, 556, 333, 500, 278, 556, 500, 722, 500, 500, 500, 334, 260, 334, 584}

// Width is the width of s in points.
func Width(s string, size float64, bold bool) float64 {
	w := 0
	for _, c := range encode(s) {
		if c >= 32 && c < 127 {
			w += helvetica[c-32]
		} else {
			w += 556
		}
	}
	k := 1.0
	if bold {
		k = 1.06
	}
	return float64(w) * size / 1000 * k
}

// Bytes writes the PDF.
func (d *Doc) Bytes() []byte {
	var out bytes.Buffer
	var offsets []int
	obj := func(body string) int {
		offsets = append(offsets, out.Len())
		n := len(offsets)
		fmt.Fprintf(&out, "%d 0 obj\n%s\nendobj\n", n, body)
		return n
	}
	stream := func(dict string, data []byte) int {
		offsets = append(offsets, out.Len())
		n := len(offsets)
		fmt.Fprintf(&out, "%d 0 obj\n<< %s /Length %d >>\nstream\n", n, dict, len(data))
		out.Write(data)
		out.WriteString("\nendstream\nendobj\n")
		return n
	}
	out.WriteString("%PDF-1.7\n%\xe2\xe3\xcf\xd3\n")
	// Fixed numbers: 1 catalog, 2 pages, 3 to 5 fonts, 6 info.
	nPages := len(d.pages)
	nFiles := len(d.files)
	first := 7 + 2*nFiles
	kids := make([]string, nPages)
	for i := range d.pages {
		kids[i] = fmt.Sprintf("%d 0 R", first+2*i)
	}
	names := make([]string, nFiles)
	for i, fl := range d.files {
		names[i] = fmt.Sprintf("(%s) %d 0 R", escape(fl.name), 7+2*i)
	}
	cat := "<< /Type /Catalog /Pages 2 0 R"
	if nFiles > 0 {
		cat += " /Names << /EmbeddedFiles << /Names [" + strings.Join(names, " ") + "] >> >> /PageMode /UseAttachments"
	}
	obj(cat + " >>")
	obj(fmt.Sprintf("<< /Type /Pages /Kids [%s] /Count %d >>", strings.Join(kids, " "), nPages))
	obj("<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica /Encoding /WinAnsiEncoding >>")
	obj("<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica-Bold /Encoding /WinAnsiEncoding >>")
	obj("<< /Type /Font /Subtype /Type1 /BaseFont /Courier /Encoding /WinAnsiEncoding >>")
	date := d.Created.UTC().Format("20060102150405Z")
	obj(fmt.Sprintf("<< /Title (%s) /Producer (Khoj fleet) /CreationDate (D:%s) >>", escape(d.Title), date))
	for i, fl := range d.files {
		sum := md5.Sum(fl.data)
		obj(fmt.Sprintf("<< /Type /Filespec /F (%s) /UF (%s) /Desc (%s) /AFRelationship /Data /EF << /F %d 0 R >> >>",
			escape(fl.name), escape(fl.name), escape(fl.desc), 8+2*i))
		stream(fmt.Sprintf("/Type /EmbeddedFile /Subtype /application#2Fgzip /Params << /Size %d /CheckSum <%x> /ModDate (D:%s) >>",
			len(fl.data), sum, date), fl.data)
	}
	for i, p := range d.pages {
		obj(fmt.Sprintf("<< /Type /Page /Parent 2 0 R /MediaBox [0 0 %s %s] /Resources << /Font << /F1 3 0 R /F2 4 0 R /F3 5 0 R >> >> /Contents %d 0 R >>",
			f(W), f(H), first+2*i+1))
		var z bytes.Buffer
		zw := zlib.NewWriter(&z)
		zw.Write(p.buf.Bytes())
		zw.Close()
		stream("/Filter /FlateDecode", z.Bytes())
	}
	xref := out.Len()
	fmt.Fprintf(&out, "xref\n0 %d\n0000000000 65535 f \n", len(offsets)+1)
	for _, o := range offsets {
		fmt.Fprintf(&out, "%010d 00000 n \n", o)
	}
	fmt.Fprintf(&out, "trailer\n<< /Size %d /Root 1 0 R /Info 6 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(offsets)+1, xref)
	return out.Bytes()
}

// ErrNoAttachment means the PDF has no attachment this package can read.
var ErrNoAttachment = errors.New("no attached report in this PDF")

// Extract returns the first attached file of a PDF written by this package.
func Extract(data []byte) ([]byte, error) {
	if !bytes.HasPrefix(data, []byte("%PDF-")) {
		return nil, errors.New("not a PDF")
	}
	i := bytes.Index(data, []byte("/Type /EmbeddedFile "))
	if i < 0 {
		return nil, ErrNoAttachment
	}
	rest := data[i:]
	j := bytes.Index(rest, []byte("/Length "))
	k := bytes.Index(rest, []byte(">>\nstream\n"))
	if j < 0 || k < 0 || j > k {
		return nil, ErrNoAttachment
	}
	lenField := rest[j+len("/Length "):]
	end := bytes.IndexAny(lenField, " >")
	if end < 0 {
		return nil, ErrNoAttachment
	}
	n, err := strconv.Atoi(string(lenField[:end]))
	start := k + len(">>\nstream\n")
	if err != nil || n < 0 || start+n > len(rest) {
		return nil, ErrNoAttachment
	}
	return rest[start : start+n], nil
}
