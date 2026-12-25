// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package report draws the PDF reports: one school's lab report (made by
// the school's hub or by the district server) and the district summary.
// Each school report carries the signed records it summarises as an
// attachment, and prints the attachment's SHA-256, so the page can be
// checked against the records and the records against the computers' keys.
package report

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/roshanasingh4/khoj-os/fleet/internal/i18n"
	"github.com/roshanasingh4/khoj-os/fleet/internal/pdf"
	"github.com/roshanasingh4/khoj-os/fleet/internal/qrseq"
	"github.com/roshanasingh4/khoj-os/fleet/internal/record"
	"github.com/roshanasingh4/khoj-os/fleet/internal/status"
)

// PDFs are English only: they use the PDF base fonts, which have no
// Devanagari. The web pages print in Hindi from the browser.
const lang = "en"

var (
	ink    = pdf.Hex("#141820")
	ink2   = pdf.Hex("#4E5768")
	ink3   = pdf.Hex("#6E7788")
	line   = pdf.Hex("#E4E7EC")
	fill   = pdf.Hex("#F1F3F6")
	accent = pdf.Hex("#1446A0")
	levelC = map[status.Level]pdf.RGB{status.Green: pdf.Hex("#0B7A4B"), status.Amber: pdf.Hex("#B7791F"), status.Red: pdf.Hex("#C4314B")}
)

const (
	left  = 48.0
	right = pdf.W - 48
)

// PC is one row of the computers table.
type PC struct {
	Seat     string
	DeviceID string
	Status   status.PC
	DaysOn   int
	AvgUse   int
}

// Day is one bar of the use chart.
type Day struct {
	Date    string
	Minutes int
	PCs     int
}

// App is minutes for a category.
type App struct {
	Cat     string
	Minutes int
	Pct     int
}

// School is what a school report shows.
type School struct {
	School   record.School
	From, To string
	Made     time.Time
	Status   status.School
	PCs      []PC
	Days     []Day
	Apps     []App
	Minutes  int
	Verified int64
	Missing  int64
	Invalid  int
	MadeBy   string // "the school's hub" or the server's name
}

type writer struct {
	d    *pdf.Doc
	p    *pdf.Page
	y    float64
	page int
	foot string
}

func (w *writer) newPage() {
	w.p = w.d.AddPage()
	w.page++
	w.y = 56
	w.p.Text(left, pdf.H-28, 8, false, ink3, w.foot)
	w.p.TextRight(right, pdf.H-28, 8, false, ink3, "Page "+strconv.Itoa(w.page))
}

func (w *writer) need(h float64) {
	if w.y+h > pdf.H-56 {
		w.newPage()
	}
}

func (w *writer) heading(s string) {
	w.need(40)
	w.y += 18
	w.p.Text(left, w.y, 12, true, ink, s)
	w.y += 8
	w.p.Rect(left, w.y, right-left, 0.6, line)
	w.y += 16
}

// wrap breaks s into lines that fit width at size.
func wrap(s string, size, width float64, bold bool) []string {
	var out []string
	cur := ""
	for _, word := range strings.Fields(s) {
		try := word
		if cur != "" {
			try = cur + " " + word
		}
		if pdf.Width(try, size, bold) > width && cur != "" {
			out = append(out, cur)
			cur = word
		} else {
			cur = try
		}
	}
	if cur != "" {
		out = append(out, cur)
	}
	return out
}

func (w *writer) para(s string, size float64, c pdf.RGB) {
	for _, l := range wrap(s, size, right-left, false) {
		w.need(size + 4)
		w.p.Text(left, w.y, size, false, c, l)
		w.y += size + 4.5
	}
}

func day(date string) string {
	t, err := time.Parse("2006-01-02", date)
	if err != nil {
		return date
	}
	return t.Format("2 Jan 2006")
}

func hours(min int) string { return strconv.FormatFloat(float64(min)/60, 'f', 1, 64) }

// SchoolPDF draws a school's report with the bundle attached.
func SchoolPDF(s School, attachName string, bundle []byte) []byte {
	d := pdf.New("Lab report: "+s.School.Name, s.Made)
	w := &writer{d: d, foot: fmt.Sprintf("Khoj lab report, %s, made %s by %s", s.School.Code, s.Made.Format("2 Jan 2006 15:04 MST"), s.MadeBy)}
	w.newPage()
	p := w.p
	p.Text(left, w.y, 9, false, ink3, "Khoj lab report")
	w.y += 26
	for _, l := range wrap(s.School.Name, 20, right-left, true) {
		p.Text(left, w.y, 20, true, ink, l)
		w.y += 24
	}
	meta := []string{"Code " + s.School.Code}
	if s.School.Block != "" {
		meta = append(meta, "Block "+s.School.Block)
	}
	if s.School.District != "" {
		meta = append(meta, "District "+s.School.District)
	}
	meta = append(meta, day(s.From)+" to "+day(s.To))
	p.Text(left, w.y, 10, false, ink2, strings.Join(meta, ",  "))
	w.y += 26

	// Status.
	p.Circle(left+5, w.y-3.5, 5, levelC[s.Status.Level])
	p.Text(left+16, w.y, 13, true, ink, i18n.Level(lang, s.Status.Level))
	x := left + 16 + pdf.Width(i18n.Level(lang, s.Status.Level), 13, true) + 12
	var rs []string
	for _, r := range s.Status.Reasons {
		rs = append(rs, i18n.Reason(lang, r))
	}
	for i, l := range wrap(strings.Join(rs, ". "), 10, right-x, false) {
		p.Text(x, w.y+float64(i)*14, 10, false, ink2, l)
		if i > 0 {
			w.y += 14
		}
	}
	w.y += 26

	// Facts.
	pcDays := 0
	for _, dd := range s.Days {
		pcDays += dd.PCs
	}
	avg := 0
	if pcDays > 0 {
		avg = s.Minutes / pcDays
	}
	facts := [][2]string{
		{fmt.Sprintf("%d of %d", s.Status.Working, s.Status.Total), "computers working"},
		{hours(s.Minutes), "hours of lab use"},
		{strconv.Itoa(avg), "minutes a computer a day"},
		{strconv.FormatInt(s.Verified, 10), "records verified"},
	}
	colW := (right - left) / 4
	p.Rect(left, w.y-14, right-left, 0.6, line)
	for i, f := range facts {
		fx := left + float64(i)*colW
		p.Text(fx, w.y+12, 16, true, ink, f[0])
		p.Text(fx, w.y+28, 9, false, ink2, f[1])
	}
	w.y += 44
	p.Rect(left, w.y, right-left, 0.6, line)
	w.y += 6

	// Use chart.
	w.heading("Lab use, hours a day")
	if len(s.Days) > 0 {
		const ch = 90.0
		maxMin := 60
		for _, dd := range s.Days {
			maxMin = max(maxMin, dd.Minutes)
		}
		slot := (right - left) / float64(len(s.Days))
		p.Rect(left, w.y+ch, right-left, 0.6, line)
		p.TextRight(right, w.y+6, 8, false, ink3, hours(maxMin)+" h")
		for i, dd := range s.Days {
			bh := ch * float64(dd.Minutes) / float64(maxMin)
			bx := left + float64(i)*slot + slot*0.18
			if dd.PCs == 0 {
				p.Rect(bx, w.y+ch-1.5, slot*0.64, 1.5, fill)
			} else {
				p.Rect(bx, w.y+ch-bh, slot*0.64, max(bh, 1), accent)
			}
		}
		w.y += ch + 14
		p.Text(left, w.y, 8, false, ink3, day(s.Days[0].Date))
		p.TextRight(right, w.y, 8, false, ink3, day(s.Days[len(s.Days)-1].Date))
		w.y += 8
	}

	// Apps.
	w.heading("What the lab is used for")
	if len(s.Apps) == 0 {
		w.para(i18n.T(lang, "school.apps.none"), 10, ink2)
	}
	largest := 1
	for _, a := range s.Apps {
		largest = max(largest, a.Minutes)
	}
	for _, a := range s.Apps {
		w.need(18)
		w.p.Text(left, w.y, 10, false, ink, i18n.T(lang, "cat."+a.Cat))
		bw := 220 * float64(a.Minutes) / float64(largest)
		w.p.Rect(left+130, w.y-7, 220, 6, fill)
		w.p.Rect(left+130, w.y-7, max(bw, 1), 6, accent)
		w.p.TextRight(right, w.y, 10, false, ink2, fmt.Sprintf("%s h, %d%%", hours(a.Minutes), a.Pct))
		w.y += 17
	}

	// Computers.
	w.heading("Computers")
	cols := []float64{left, left + 120, left + 220, left + 268, left + 318}
	w.p.Text(cols[0], w.y, 8.5, true, ink2, "Computer")
	w.p.Text(cols[1], w.y, 8.5, true, ink2, "Status")
	w.p.Text(cols[2], w.y, 8.5, true, ink2, "Days on")
	w.p.Text(cols[3], w.y, 8.5, true, ink2, "Min/day")
	w.p.Text(cols[4], w.y, 8.5, true, ink2, "Notes")
	w.y += 14
	for _, pc := range s.PCs {
		var notes []string
		for _, r := range pc.Status.Reasons {
			notes = append(notes, i18n.Reason(lang, r))
		}
		if pc.Status.LastSeen != "" {
			notes = append(notes, "last report "+day(pc.Status.LastSeen))
		}
		ls := wrap(strings.Join(notes, ". "), 8.5, right-cols[4], false)
		h := float64(max(1, len(ls)))*11 + 6
		w.need(h + 6)
		w.p.Rect(left, w.y-10, right-left, 0.4, line)
		w.y += 4
		w.p.Text(cols[0], w.y, 9.5, true, ink, pc.Seat)
		w.p.Mono(cols[0], w.y+11, 7, ink3, record.Fingerprint(pc.DeviceID))
		w.p.Circle(cols[1]+3, w.y-3, 3, levelC[pc.Status.Level])
		w.p.Text(cols[1]+10, w.y, 9, false, ink, i18n.Level(lang, pc.Status.Level))
		w.p.Text(cols[2], w.y, 9, false, ink, strconv.Itoa(pc.DaysOn))
		w.p.Text(cols[3], w.y, 9, false, ink, strconv.Itoa(pc.AvgUse))
		for i, l := range ls {
			w.p.Text(cols[4], w.y+float64(i)*11, 8.5, false, ink2, l)
		}
		w.y += max(h, 22)
	}

	// Verification.
	sum := sha256.Sum256(bundle)
	w.heading("Verification")
	if s.Invalid == 0 && s.Missing == 0 {
		w.para(fmt.Sprintf("All %d records held for this school verify: each was signed by the computer it describes, "+
			"and none has been changed, removed or reordered since.", s.Verified), 10, ink)
	} else {
		w.para(fmt.Sprintf("%d records verify. %d records did not verify and %d are missing from the computers' chains. "+
			"The details are on the server's school page.", s.Verified, s.Invalid, s.Missing), 10, levelC[status.Red])
	}
	w.y += 6
	w.para("The signed records are attached to this PDF as "+attachName+". To check them yourself, and that this page "+
		"matches them, run:", 9.5, ink2)
	w.need(30)
	w.p.Rect(left, w.y-9, right-left, 22, fill)
	w.p.Mono(left+8, w.y+5, 9, ink, "khoj-fleet-verify "+strings.TrimSuffix(attachName, ".khojfleet")+".pdf")
	w.y += 26
	w.need(30)
	w.p.Text(left, w.y, 8.5, false, ink3, "SHA-256 of the attached records")
	w.y += 12
	w.p.Mono(left, w.y, 8, ink, hex.EncodeToString(sum[:]))
	w.y += 16
	w.para("A signature proves a record came from the computer holding that key and was not changed afterwards. It does "+
		"not prove that the use it reports was real learning. See \"What verification proves\" on the server.", 8.5, ink3)

	d.Attach(attachName, "Signed Khoj lab records ("+s.School.Code+")", bundle)
	return d.Bytes()
}

// SchoolLine is one school in the district report.
type SchoolLine struct {
	Code, Name, Block string
	Status            status.School
	Minutes           int
	Verified          int64
	Invalid           int
	LastSeen          string
}

// District is the district summary.
type District struct {
	Name     string
	From, To string
	Made     time.Time
	Schools  []SchoolLine
}

// DistrictPDF draws the district summary.
func DistrictPDF(dr District) []byte {
	d := pdf.New("Lab report: "+dr.Name, dr.Made)
	w := &writer{d: d, foot: fmt.Sprintf("Khoj lab reports, %s, made %s", dr.Name, dr.Made.Format("2 Jan 2006 15:04 MST"))}
	w.newPage()
	w.p.Text(left, w.y, 9, false, ink3, "Khoj lab reports")
	w.y += 26
	w.p.Text(left, w.y, 20, true, ink, dr.Name)
	w.y += 20
	w.p.Text(left, w.y, 10, false, ink2, day(dr.From)+" to "+day(dr.To))
	w.y += 26
	var counts [3]int
	pcs, working, minutes := 0, 0, 0
	var verified int64
	for _, s := range dr.Schools {
		counts[s.Status.Level]++
		pcs += s.Status.Total
		working += s.Status.Working
		minutes += s.Minutes
		verified += s.Verified
	}
	x := left
	for _, l := range []status.Level{status.Green, status.Amber, status.Red} {
		w.p.Circle(x+4, w.y-3.5, 4, levelC[l])
		t := fmt.Sprintf("%d %s", counts[l], strings.ToLower(i18n.Level(lang, l)))
		w.p.Text(x+12, w.y, 11, true, ink, t)
		x += 12 + pdf.Width(t, 11, true) + 22
	}
	w.y += 18
	w.p.Text(left, w.y, 10, false, ink2, fmt.Sprintf("%d schools. %d of %d computers working. %s hours of lab use. %d records verified.",
		len(dr.Schools), working, pcs, hours(minutes), verified))
	w.y += 10
	w.heading("Schools")
	cols := []float64{left, left + 190, left + 290, left + 350, left + 410}
	for i, h := range []string{"School", "Status", "Working", "Hours", "Notes"} {
		w.p.Text(cols[i], w.y, 8.5, true, ink2, h)
	}
	w.y += 14
	for _, s := range dr.Schools {
		var notes []string
		for _, r := range s.Status.Reasons {
			notes = append(notes, i18n.Reason(lang, r))
		}
		ls := wrap(strings.Join(notes, ". "), 8, right-cols[4], false)
		names := wrap(s.Name, 9, cols[1]-cols[0]-8, true)
		h := float64(max(len(ls), len(names)+1))*11 + 6
		w.need(h + 6)
		w.p.Rect(left, w.y-10, right-left, 0.4, line)
		w.y += 4
		for i, n := range names {
			w.p.Text(cols[0], w.y+float64(i)*11, 9, true, ink, n)
		}
		w.p.Text(cols[0], w.y+float64(len(names))*11, 7.5, false, ink3, strings.TrimSpace(s.Code+"  "+s.Block))
		w.p.Circle(cols[1]+3, w.y-3, 3, levelC[s.Status.Level])
		w.p.Text(cols[1]+10, w.y, 9, false, ink, i18n.Level(lang, s.Status.Level))
		w.p.Text(cols[2], w.y, 9, false, ink, fmt.Sprintf("%d of %d", s.Status.Working, s.Status.Total))
		w.p.Text(cols[3], w.y, 9, false, ink, hours(s.Minutes))
		for i, l := range ls {
			w.p.Text(cols[4], w.y+float64(i)*11, 8, false, ink2, l)
		}
		w.y += max(h, 24)
	}
	w.y += 8
	w.para("Each school's figures come from daily records signed by its computers. The school report PDFs carry those "+
		"records, and khoj-fleet-verify checks them.", 8.5, ink3)
	return d.Bytes()
}

// QRSheets draws QR frames 12 to a page, numbered, for printing.
func QRSheets(title string, made time.Time, frames []string) ([]byte, error) {
	d := pdf.New(title, made)
	const per, cols = 12, 3
	cell := (right - left) / cols
	var p *pdf.Page
	for i, f := range frames {
		if i%per == 0 {
			p = d.AddPage()
			p.Text(left, 40, 11, true, ink, title)
			p.TextRight(right, 40, 9, false, ink3, fmt.Sprintf("Codes %d to %d of %d", i+1, min(i+per, len(frames)), len(frames)))
		}
		c, err := qrseq.Code(f)
		if err != nil {
			return nil, err
		}
		k := i % per
		x := left + float64(k%cols)*cell
		y := 60 + float64(k/cols)*186
		module := (cell - 24) / float64(c.Size+8)
		p.Modules(x+12+4*module, y+4*module, module, c.Size, c.Black)
		p.Text(x+12, y+(cell-24)+12, 9, false, ink2, fmt.Sprintf("%d of %d", i+1, len(frames)))
	}
	return d.Bytes(), nil
}
