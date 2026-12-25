// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package collector

import (
	"bufio"
	"bytes"
	"context"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/roshanasingh4/khoj-os/fleet/internal/atomicfile"
	"github.com/roshanasingh4/khoj-os/fleet/internal/i18n"
	"github.com/roshanasingh4/khoj-os/fleet/internal/join"
	"github.com/roshanasingh4/khoj-os/fleet/internal/qrseq"
	"github.com/roshanasingh4/khoj-os/fleet/internal/record"
	"github.com/roshanasingh4/khoj-os/fleet/internal/report"
	"github.com/roshanasingh4/khoj-os/fleet/internal/status"
	"github.com/roshanasingh4/khoj-os/fleet/internal/webassets"
)

//go:embed page.html
var pageFS embed.FS

// Row is one computer on the hub's page.
type Row struct {
	PCData
	In     status.PCInput
	Status status.PC
	Today  int // minutes in use today
}

// View is the hub's page.
type View struct {
	Lang, Theme string
	School      record.School
	Status      status.School
	Rows        []Row
	Upload      UploadState
	Server      bool
	ServerURL   string // where the district's import page is, for the QR codes
	Joined      *District
	Sticks      []string
	QR          []string
	QRDays      int
	Notice      string
	Error       string
	Version     string
	assets      map[string]string
}

// T translates.
func (v *View) T(key string, args ...any) string { return i18n.T(v.Lang, key, args...) }

// Asset is a static file's URL.
func (v *View) Asset(p string) string { return v.assets[p] }

func (c *Collector) today() string { return c.now().In(c.Loc).Format("2006-01-02") }

// rows rates every computer.
func (c *Collector) rows() ([]Row, status.School, UploadState) {
	pcs, up := c.Snapshot()
	today := c.today()
	var rows []Row
	var ins []status.PCInput
	var sts []status.PC
	for _, p := range pcs {
		in := status.PCInput{DeviceID: p.ID, Seat: p.Seat, Missing: int(p.Head) - p.Count}
		for _, b := range p.Days {
			in.Days = append(in.Days, status.Day{Date: b.Date, MadeAt: b.MadeAt, Usage: b.Usage, Health: b.Health})
		}
		r := Row{PCData: p, In: in}
		if p.Status != nil {
			in.Status = &status.Day{Date: p.Status.Date, MadeAt: p.Status.MadeAt, Usage: p.Status.Usage, Health: p.Status.Health}
			if p.Status.Date == today {
				r.Today = p.Status.Usage.ActiveMinutes
			}
		}
		r.In = in
		r.Status = status.ForPC(in, today)
		rows = append(rows, r)
		ins = append(ins, in)
		sts = append(sts, r.Status)
	}
	sort.SliceStable(rows, func(i, j int) bool { return rows[i].Seat < rows[j].Seat })
	return rows, status.ForSchool(ins, sts, today), up
}

// Report draws the school's PDF over the last days, with a bundle of the
// same records attached.
func (c *Collector) Report(days int) ([]byte, string, error) {
	today := c.today()
	from := addDays(today, -days)
	bundle, _, _, err := c.Bundle("", nil)
	if err != nil {
		return nil, "", err
	}
	rows, st, _ := c.rows()
	rep := report.School{School: c.School, From: from, To: addDays(today, -1), Made: c.now().In(c.Loc), Status: st,
		MadeBy: "the school's hub (" + c.Seat + ")"}
	perDay := map[string]report.Day{}
	apps := map[string]int{}
	for _, r := range rows {
		pc := report.PC{Seat: r.Seat, DeviceID: r.ID, Status: r.Status}
		total := 0
		for _, b := range r.Days {
			if b.Date < from {
				continue
			}
			if b.Usage.OnMinutes > 0 {
				pc.DaysOn++
			}
			total += b.Usage.ActiveMinutes
			d := perDay[b.Date]
			d.Date, d.Minutes, d.PCs = b.Date, d.Minutes+b.Usage.ActiveMinutes, d.PCs+1
			perDay[b.Date] = d
			for k, v := range b.Usage.Apps {
				apps[k] += v
			}
			rep.Minutes += b.Usage.ActiveMinutes
		}
		if pc.DaysOn > 0 {
			pc.AvgUse = total / pc.DaysOn
		}
		rep.Verified += int64(r.Count)
		rep.Missing += int64(r.In.Missing)
		rep.PCs = append(rep.PCs, pc)
	}
	for d := from; d < today; d = addDays(d, 1) {
		if t, _ := time.Parse("2006-01-02", d); t.Weekday() == time.Sunday {
			continue
		}
		p := perDay[d]
		p.Date = d
		rep.Days = append(rep.Days, p)
	}
	for k, v := range apps {
		if v > 0 {
			pct := 0
			if rep.Minutes > 0 {
				pct = (v*100 + rep.Minutes/2) / rep.Minutes
			}
			rep.Apps = append(rep.Apps, report.App{Cat: k, Minutes: v, Pct: pct})
		}
	}
	sort.Slice(rep.Apps, func(i, j int) bool { return rep.Apps[i].Minutes > rep.Apps[j].Minutes })
	name := c.FileName(today)
	return report.SchoolPDF(rep, name+".khojfleet", bundle), name, nil
}

// FileName is the base name for exported files.
func (c *Collector) FileName(today string) string {
	code := c.School.Code
	if code == "" {
		code = "school"
	}
	return "lab-report-" + code + "-" + today
}

func addDays(date string, n int) string {
	t, _ := time.Parse("2006-01-02", date)
	return t.AddDate(0, 0, n).Format("2006-01-02")
}

// QRFrames returns the QR frames for the last days of records.
func (c *Collector) QRFrames(days int) ([]string, error) {
	data, _, _, err := c.Bundle(addDays(c.today(), -days), nil)
	if err != nil {
		return nil, err
	}
	return qrseq.Frames(data), nil
}

// Sticks lists mounted USB sticks a teacher can save to.
func Sticks(mounts string) []string {
	f, err := os.Open(mounts)
	if err != nil {
		return nil
	}
	defer f.Close()
	var out []string
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		fs := strings.Fields(sc.Text())
		if len(fs) < 4 {
			continue
		}
		p := strings.ReplaceAll(fs[1], `\040`, " ")
		if (strings.HasPrefix(p, "/media/") || strings.HasPrefix(p, "/run/media/")) && !strings.Contains(","+fs[3]+",", ",ro,") {
			out = append(out, p)
		}
	}
	return out
}

// SaveTo writes the report PDF and the bundle to a USB stick.
func (c *Collector) SaveTo(dir string) ([]string, error) {
	pdf, name, err := c.Report(30)
	if err != nil {
		return nil, err
	}
	bundle, _, _, err := c.Bundle("", nil)
	if err != nil {
		return nil, err
	}
	a, b := filepath.Join(dir, name+".khojfleet"), filepath.Join(dir, name+".pdf")
	if err := atomicfile.Write(a, bundle, 0o644); err != nil {
		return nil, err
	}
	if err := atomicfile.Write(b, pdf, 0o644); err != nil {
		return nil, err
	}
	return []string{a, b}, nil
}

// Page serves the hub's page on 127.0.0.1:8763, opened from the teacher
// view. Server, token and mounts come from the command line.
type Page struct {
	C       *Collector
	Server  string
	Token   func() string
	Mounts  string
	Version string
	tmpl    *template.Template
	assets  map[string]string
}

var reStick = regexp.MustCompile(`^/(run/)?media/`)

// Handler returns the page's routes.
func (p *Page) Handler() http.Handler {
	p.assets = webassets.Paths("/static/")
	p.tmpl = template.Must(template.New("page.html").Funcs(template.FuncMap{
		"level":  func(lang string, l status.Level) string { return i18n.Level(lang, l) },
		"reason": func(lang string, r status.Reason) string { return i18n.Reason(lang, r) },
		"todo":   func(lang string, r status.Reason) string { return i18n.Todo(lang, r) },
		"plural": func(lang, key string, n int) string { return i18n.N(lang, key, n) },
		"verdict": func(lang string, l status.Level, rs []status.Reason) map[string]any {
			return map[string]any{"Lang": lang, "Level": l, "Reasons": rs, "Label": i18n.T(lang, "todo.label")}
		},
		"key": func(l status.Level) string { return l.String() },
		"fp":  record.Fingerprint,
		"inc": func(i int) int { return i + 1 },
	}).ParseFS(pageFS, "page.html"))
	mux := http.NewServeMux()
	mux.Handle("GET /static/", webassets.Handler("/static/"))
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) { p.render(w, r, "", "") })
	mux.HandleFunc("GET /lang/{l}", func(w http.ResponseWriter, r *http.Request) {
		if l := r.PathValue("l"); l == "en" || l == "hi" {
			http.SetCookie(w, &http.Cookie{Name: "kf_lang", Value: l, Path: "/", MaxAge: 365 * 86400, HttpOnly: true, SameSite: http.SameSiteStrictMode})
		}
		http.Redirect(w, r, "/", http.StatusSeeOther)
	})
	mux.HandleFunc("GET /report.pdf", func(w http.ResponseWriter, r *http.Request) {
		data, name, err := p.C.Report(30)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/pdf")
		w.Header().Set("Content-Disposition", `attachment; filename="`+name+`.pdf"`)
		_, _ = w.Write(data)
	})
	mux.HandleFunc("GET /records.khojfleet", func(w http.ResponseWriter, r *http.Request) {
		data, _, _, err := p.C.Bundle("", nil)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/octet-stream")
		w.Header().Set("Content-Disposition", `attachment; filename="`+p.C.FileName(p.C.today())+`.khojfleet"`)
		_, _ = w.Write(data)
	})
	mux.HandleFunc("GET /qr", func(w http.ResponseWriter, r *http.Request) { p.render(w, r, "", "") })
	mux.HandleFunc("GET /qr/{n}", func(w http.ResponseWriter, r *http.Request) {
		frames, err := p.C.QRFrames(qrDays(r))
		n, _ := strconv.Atoi(strings.TrimSuffix(r.PathValue("n"), ".png"))
		if err != nil || n < 1 || n > len(frames) {
			http.NotFound(w, r)
			return
		}
		png, err := qrseq.PNG(frames[n-1], 6)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "image/png")
		w.Header().Set("Cache-Control", "no-store")
		_, _ = w.Write(png)
	})
	mux.HandleFunc("GET /qr.pdf", func(w http.ResponseWriter, r *http.Request) {
		frames, err := p.C.QRFrames(qrDays(r))
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		data, err := report.QRSheets("Khoj lab report QR codes: "+p.C.School.Name, p.C.now(), frames)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/pdf")
		w.Header().Set("Content-Disposition", `attachment; filename="`+p.C.FileName(p.C.today())+`-qr.pdf"`)
		_, _ = w.Write(data)
	})
	mux.HandleFunc("POST /usb", func(w http.ResponseWriter, r *http.Request) {
		dir := r.FormValue("stick")
		ok := false
		for _, s := range Sticks(p.Mounts) {
			ok = ok || s == dir
		}
		if !ok || !reStick.MatchString(dir) {
			p.render(w, r, "", "hub.usb.none")
			return
		}
		if _, err := p.C.SaveTo(dir); err != nil {
			p.C.logf("saving to %s: %v", dir, err)
			p.render(w, r, "", "hub.usb.failed")
			return
		}
		p.render(w, r, "hub.usb.done", "")
	})
	mux.HandleFunc("POST /join", func(w http.ResponseWriter, r *http.Request) {
		code, err := join.Parse(r.FormValue("code"))
		if err != nil {
			p.render(w, r, "", "hub.join.invalid")
			return
		}
		if _, err := p.C.Join(code); errors.Is(err, ErrOtherSchool) {
			p.render(w, r, "", "hub.join.other")
			return
		} else if err != nil {
			p.C.logf("joining: %v", err)
			p.render(w, r, "", "hub.join.failed")
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Minute)
		defer cancel()
		if _, err := p.C.Upload(ctx, code.Server, code.Token); err != nil {
			p.C.logf("first upload after joining: %v", err)
			p.render(w, r, "", "hub.join.offline")
			return
		}
		p.render(w, r, "hub.join.done", "")
	})
	mux.HandleFunc("POST /upload", func(w http.ResponseWriter, r *http.Request) {
		server, token := p.target()
		if server == "" {
			p.render(w, r, "", "hub.upload.none")
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Minute)
		defer cancel()
		if _, err := p.C.Upload(ctx, server, token); err != nil {
			p.render(w, r, "", "hub.upload.failed")
			return
		}
		p.render(w, r, "hub.upload.done", "")
	})
	return guardLocal(mux)
}

// target is where uploads go: the joined server, else the command line's.
func (p *Page) target() (string, string) {
	tok := ""
	if p.Token != nil {
		tok = p.Token()
	}
	return p.C.Target(p.Server, tok)
}

func qrDays(r *http.Request) int {
	if r.URL.Query().Get("days") == "31" {
		return 31
	}
	return 7
}

func (p *Page) render(w http.ResponseWriter, r *http.Request, notice, errKey string) {
	rows, st, up := p.C.rows()
	server, _ := p.target()
	v := &View{Lang: "en", School: p.C.School, Status: st, Rows: rows, Upload: up, Server: server != "",
		Sticks: Sticks(p.Mounts), Notice: notice, Error: errKey, Version: p.Version, assets: p.assets, QRDays: qrDays(r)}
	if c, err := r.Cookie("kf_lang"); err == nil && c.Value == "hi" {
		v.Lang = "hi"
	}
	if server != "" {
		v.ServerURL = server + "/import"
	}
	if d, ok := p.C.District(); ok {
		v.Joined = &d
	}
	if r.URL.Path == "/qr" {
		frames, err := p.C.QRFrames(v.QRDays)
		if err == nil {
			v.QR = frames
		}
	}
	var buf bytes.Buffer
	if err := p.tmpl.Execute(&buf, v); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = io.Copy(w, &buf)
}

// guardLocal allows only this computer: a loopback Host, and for writes
// the page's own origin.
func guardLocal(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host, _, err := net.SplitHostPort(r.Host)
		if err != nil {
			host = r.Host
		}
		if host != "127.0.0.1" && host != "localhost" {
			http.Error(w, "forbidden host", http.StatusMisdirectedRequest)
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			o := r.Header.Get("Origin")
			if o == "" || (o != "http://"+r.Host) {
				http.Error(w, "forbidden origin", http.StatusForbidden)
				return
			}
		}
		h := w.Header()
		h.Set("Content-Security-Policy", "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self'; "+
			"frame-ancestors 'none'; form-action 'self'; base-uri 'none'")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		next.ServeHTTP(w, r)
	})
}

// String is used in logs.
func (u UploadState) String() string {
	b, _ := json.Marshal(u)
	return fmt.Sprint(string(b))
}
