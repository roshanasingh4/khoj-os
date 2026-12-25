package report

import (
	"bytes"
	"fmt"
	"strings"
)

// PDF is a small PDF writer for tables of text: A4 landscape pages, the
// standard Helvetica fonts, lines. It has no dependencies, so the exam
// server stays one static binary. The standard fonts have no Devanagari:
// Hindi text is written as "?" and the CSV exports (UTF-8) and the printable
// page in the console keep it.
type PDF struct {
	pages []*bytes.Buffer
	cur   *bytes.Buffer
	W, H  float64
	y     float64
	head  func(*PDF)
}

// NewPDF starts a document. head, if set, draws the top of every page and
// leaves p.Y below it.
func NewPDF(head func(*PDF)) *PDF {
	p := &PDF{W: 842, H: 595, head: head}
	p.AddPage()
	return p
}

// Margin is the page margin in points.
const Margin = 36.0

// AddPage starts a new page.
func (p *PDF) AddPage() {
	p.cur = &bytes.Buffer{}
	p.pages = append(p.pages, p.cur)
	p.y = p.H - Margin
	if p.head != nil {
		p.head(p)
	}
}

// Y is the current line position (from the bottom of the page).
func (p *PDF) Y() float64 { return p.y }

// SetY moves the current line.
func (p *PDF) SetY(y float64) { p.y = y }

// Need starts a new page unless h points fit.
func (p *PDF) Need(h float64) bool {
	if p.y-h < Margin+14 {
		p.AddPage()
		return true
	}
	return false
}

// Text writes s at (x, y).
func (p *PDF) Text(x, y, size float64, bold bool, s string) {
	font := "F1"
	if bold {
		font = "F2"
	}
	fmt.Fprintf(p.cur, "BT /%s %.1f Tf %.2f %.2f Td (%s) Tj ET\n", font, size, x, y, pdfString(s))
}

// Line draws a line.
func (p *PDF) Line(x1, y1, x2, y2, width float64, grey float64) {
	fmt.Fprintf(p.cur, "%.2f G %.2f w %.2f %.2f m %.2f %.2f l S\n", grey, width, x1, y1, x2, y2)
}

// Fill draws a filled rectangle in grey (0 black, 1 white).
func (p *PDF) Fill(x, y, w, h, grey float64) {
	fmt.Fprintf(p.cur, "%.3f g %.2f %.2f %.2f %.2f re f 0 g\n", grey, x, y, w, h)
}

// Fit cuts s so it fits width points at size (Helvetica, roughly).
func Fit(s string, width, size float64) string {
	maxc := int(width / (size * 0.52))
	r := []rune(s)
	if len(r) <= maxc || maxc < 2 {
		return s
	}
	return string(r[:maxc-1]) + "."
}

// Table draws rows with a header row, repeating the header on new pages.
// Columns with align 'r' are right-aligned.
func (p *PDF) Table(cols []string, widths []float64, align string, rows [][]string, size float64) {
	rowH := size * 1.75
	drawHead := func() {
		p.Need(rowH * 2)
		x := Margin
		p.Fill(Margin, p.y-rowH+size*0.45, sum(widths), rowH, 0.93)
		for i, c := range cols {
			p.cell(x, widths[i], align, i, c, size, true)
			x += widths[i]
		}
		p.y -= rowH
	}
	drawHead()
	for _, r := range rows {
		if p.Need(rowH) {
			drawHead()
		}
		x := Margin
		for i := range cols {
			v := ""
			if i < len(r) {
				v = r[i]
			}
			p.cell(x, widths[i], align, i, v, size, false)
			x += widths[i]
		}
		p.Line(Margin, p.y-size*0.55, Margin+sum(widths), p.y-size*0.55, 0.4, 0.8)
		p.y -= rowH
	}
}

func (p *PDF) cell(x, w float64, align string, i int, s string, size float64, bold bool) {
	s = Fit(s, w-6, size)
	if i < len(align) && align[i] == 'r' {
		x = x + w - 4 - float64(len([]rune(s)))*size*0.52
	} else {
		x += 3
	}
	p.Text(x, p.y, size, bold, s)
}

func sum(v []float64) float64 {
	t := 0.0
	for _, x := range v {
		t += x
	}
	return t
}

// Bytes returns the finished document.
func (p *PDF) Bytes() []byte {
	var b bytes.Buffer
	var offs []int
	obj := func(s string) {
		offs = append(offs, b.Len())
		fmt.Fprintf(&b, "%d 0 obj\n%s\nendobj\n", len(offs), s)
	}
	b.WriteString("%PDF-1.4\n%\xe2\xe3\xcf\xd3\n")
	n := len(p.pages)
	// 1 catalog, 2 pages, 3 and 4 fonts, then page and content pairs.
	obj("<< /Type /Catalog /Pages 2 0 R >>")
	kids := make([]string, n)
	for i := range kids {
		kids[i] = fmt.Sprintf("%d 0 R", 5+2*i)
	}
	obj(fmt.Sprintf("<< /Type /Pages /Kids [%s] /Count %d >>", strings.Join(kids, " "), n))
	obj("<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica /Encoding /WinAnsiEncoding >>")
	obj("<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica-Bold /Encoding /WinAnsiEncoding >>")
	for i, pg := range p.pages {
		obj(fmt.Sprintf("<< /Type /Page /Parent 2 0 R /MediaBox [0 0 %.0f %.0f] /Resources << /Font << /F1 3 0 R /F2 4 0 R >> >> /Contents %d 0 R >>",
			p.W, p.H, 6+2*i))
		obj(fmt.Sprintf("<< /Length %d >>\nstream\n%sendstream", pg.Len(), pg.String()))
	}
	x := b.Len()
	fmt.Fprintf(&b, "xref\n0 %d\n0000000000 65535 f \n", len(offs)+1)
	for _, o := range offs {
		fmt.Fprintf(&b, "%010d 00000 n \n", o)
	}
	fmt.Fprintf(&b, "trailer\n<< /Size %d /Root 1 0 R /Info << /Producer (Khoj OS exam server) >> >>\nstartxref\n%d\n%%%%EOF\n", len(offs)+1, x)
	return b.Bytes()
}

// pdfString escapes s for a PDF literal string in WinAnsi. Runes the
// standard fonts can't show become "?".
func pdfString(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch {
		case r == '(' || r == ')' || r == '\\':
			b.WriteByte('\\')
			b.WriteRune(r)
		case r == '\n' || r == '\t':
			b.WriteByte(' ')
		case r >= 32 && r < 127:
			b.WriteRune(r)
		case r >= 0xA0 && r <= 0xFF:
			fmt.Fprintf(&b, "\\%03o", r)
		case r == '…':
			b.WriteString("\\205")
		case r == '–' || r == '—':
			b.WriteString("\\226")
		case r == '₹':
			b.WriteString("Rs")
		default:
			b.WriteByte('?')
		}
	}
	return b.String()
}
