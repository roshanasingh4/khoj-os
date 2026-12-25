// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package server

import (
	"encoding/csv"
	"fmt"
	"net/http"
	"sort"
	"strconv"
	"strings"

	"github.com/roshanasingh4/khoj-os/fleet/internal/i18n"
	"github.com/roshanasingh4/khoj-os/fleet/internal/record"
	"github.com/roshanasingh4/khoj-os/fleet/internal/report"
)

func attach(w http.ResponseWriter, ctype, name string) {
	w.Header().Set("Content-Type", ctype)
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, name))
	w.Header().Set("Cache-Control", "no-store")
}

// csvSafe keeps a spreadsheet from running a cell as a formula.
func csvSafe(s string) string {
	if s != "" && strings.ContainsRune("=+-@\t\r", rune(s[0])) {
		return "'" + s
	}
	return s
}

var dayHeader = []string{"school_code", "school", "computer", "device_id", "date", "on_minutes", "active_minutes", "sessions",
	"boots", "power_cuts", "on_battery_minutes", "books", "tutor", "reference", "coding", "learning", "office", "creative",
	"web", "other", "disk_smart", "free_percent", "failed_units", "os_version", "record_seq", "record_sha256", "signed_at"}

func dayRow(sc SchoolRow, seat string, h Held) []string {
	b := h.Body
	smart, free := "", ""
	for _, d := range b.Health.Disks {
		if smart == "" || d.Smart == "failed" {
			smart = d.Smart
		}
	}
	for _, f := range b.Health.Filesystems {
		free = strconv.Itoa(int(f.FreePct() + 0.5))
		break
	}
	row := []string{csvSafe(sc.Code), csvSafe(sc.Name), csvSafe(seat), b.DeviceID, b.Date, strconv.Itoa(b.Usage.OnMinutes),
		strconv.Itoa(b.Usage.ActiveMinutes), strconv.Itoa(b.Usage.Sessions), strconv.Itoa(b.Health.Boots),
		strconv.Itoa(b.Health.UncleanShutdowns), strconv.Itoa(b.Health.Power.OnBatteryMinutes)}
	for _, c := range record.Categories {
		row = append(row, strconv.Itoa(b.Usage.Apps[c]))
	}
	return append(row, smart, free, csvSafe(strings.Join(b.Health.FailedUnits, " ")), csvSafe(b.Health.OS.Version),
		strconv.FormatInt(b.Seq, 10), h.Hash, b.MadeAt.Format("2006-01-02T15:04:05Z07:00"))
}

func (s *Server) writeDays(w *csv.Writer, sc SchoolRow, since string, r *http.Request) error {
	held, _, err := s.Store.Records(r.Context(), sc.Code, since)
	if err != nil {
		return err
	}
	devs, err := s.Store.Devices(r.Context(), sc.Code)
	if err != nil {
		return err
	}
	seats := map[string]string{}
	for _, d := range devs {
		seats[d.ID] = d.Seat
	}
	sort.SliceStable(held, func(i, j int) bool {
		if held[i].Body.Date != held[j].Body.Date {
			return held[i].Body.Date < held[j].Body.Date
		}
		return seats[held[i].DeviceID] < seats[held[j].DeviceID]
	})
	for _, h := range held {
		if err := w.Write(dayRow(sc, seats[h.DeviceID], h)); err != nil {
			return err
		}
	}
	return nil
}

func (s *Server) schoolCSV(w http.ResponseWriter, r *http.Request) {
	sc, ok := s.schoolRow(r)
	if !ok {
		s.fail(w, r, http.StatusNotFound, "error.notfound")
		return
	}
	attach(w, "text/csv; charset=utf-8", "lab-days-"+sc.Code+".csv")
	cw := csv.NewWriter(w)
	_ = cw.Write(dayHeader)
	if err := s.writeDays(cw, sc, addDays(s.Today(), -period(r)), r); err != nil {
		s.logf("csv: %v", err)
	}
	cw.Flush()
}

func (s *Server) daysCSV(w http.ResponseWriter, r *http.Request) {
	rows, err := s.Store.Schools(r.Context())
	if err != nil {
		s.fail(w, r, http.StatusInternalServerError, "error.title")
		return
	}
	attach(w, "text/csv; charset=utf-8", "lab-days-"+s.Today()+".csv")
	cw := csv.NewWriter(w)
	_ = cw.Write(dayHeader)
	for _, sc := range rows {
		if err := s.writeDays(cw, sc, addDays(s.Today(), -period(r)), r); err != nil {
			s.logf("csv: %v", err)
		}
	}
	cw.Flush()
}

func (s *Server) schoolsCSV(w http.ResponseWriter, r *http.Request) {
	p := period(r)
	ov, err := s.Overview(r.Context(), p, s.Today())
	if err != nil {
		s.fail(w, r, http.StatusInternalServerError, "error.title")
		return
	}
	attach(w, "text/csv; charset=utf-8", "lab-schools-"+s.Today()+".csv")
	cw := csv.NewWriter(w)
	_ = cw.Write([]string{"school_code", "school", "block", "district", "status", "reasons", "computers", "computers_working",
		"lab_hours", "period_days", "from", "to", "last_report", "records_verified", "records_missing", "records_invalid"})
	for _, v := range ov.Schools {
		var rs []string
		for _, rr := range v.Status.Reasons {
			rs = append(rs, i18n.Reason("en", rr))
		}
		from, to := "", ""
		if len(v.Dates) > 0 {
			from, to = v.Dates[0], v.Dates[len(v.Dates)-1]
		}
		_ = cw.Write([]string{csvSafe(v.Row.Code), csvSafe(v.Row.Name), csvSafe(v.Row.Block), csvSafe(v.Row.District),
			v.Status.Level.String(), csvSafe(strings.Join(rs, "; ")), strconv.Itoa(v.Status.Total), strconv.Itoa(v.Status.Working),
			strconv.FormatFloat(float64(v.Minutes)/60, 'f', 1, 64), strconv.Itoa(p), from, to, v.LastSeen,
			strconv.FormatInt(v.Verified, 10), strconv.FormatInt(v.Missing, 10), strconv.Itoa(v.Invalid)})
	}
	cw.Flush()
}

// ReportFor turns a school view into a report.
func ReportFor(v *SchoolView, made string) report.School {
	rs := report.School{School: record.School{Code: v.Row.Code, Name: v.Row.Name, District: v.Row.District, Block: v.Row.Block},
		Status: v.Status, Minutes: v.Minutes, Verified: v.Verified, Missing: v.Missing, Invalid: v.Invalid, MadeBy: made}
	if len(v.Dates) > 0 {
		rs.From, rs.To = v.Dates[0], v.Dates[len(v.Dates)-1]
	}
	for _, pc := range v.PCs {
		rs.PCs = append(rs.PCs, report.PC{Seat: pc.Device.Seat, DeviceID: pc.Device.ID, Status: pc.Status, DaysOn: pc.DaysOn, AvgUse: pc.AvgUse})
	}
	for _, t := range v.Trend {
		rs.Days = append(rs.Days, report.Day{Date: t.Date, Minutes: t.Minutes, PCs: t.PCs})
	}
	for _, a := range v.Apps {
		rs.Apps = append(rs.Apps, report.App{Cat: a.Cat, Minutes: a.Minutes, Pct: a.Pct})
	}
	return rs
}

func (s *Server) schoolPDF(w http.ResponseWriter, r *http.Request) {
	sc, ok := s.schoolRow(r)
	if !ok {
		s.fail(w, r, http.StatusNotFound, "error.notfound")
		return
	}
	p := period(r)
	v, err := s.School(r.Context(), sc, p, s.Today())
	if err != nil {
		s.fail(w, r, http.StatusInternalServerError, "error.title")
		return
	}
	bundle, err := s.Store.Export(r.Context(), record.School{Code: sc.Code, Name: sc.Name, District: sc.District, Block: sc.Block},
		addDays(s.Today(), -p))
	if err != nil {
		s.fail(w, r, http.StatusInternalServerError, "error.title")
		return
	}
	rep := ReportFor(v, s.Name)
	rep.Made = s.Store.Now().In(s.Loc)
	name := "lab-report-" + sc.Code + "-" + s.Today()
	attach(w, "application/pdf", name+".pdf")
	_, _ = w.Write(report.SchoolPDF(rep, name+".khojfleet", bundle))
}

func (s *Server) schoolBundle(w http.ResponseWriter, r *http.Request) {
	sc, ok := s.schoolRow(r)
	if !ok {
		s.fail(w, r, http.StatusNotFound, "error.notfound")
		return
	}
	bundle, err := s.Store.Export(r.Context(), record.School{Code: sc.Code, Name: sc.Name, District: sc.District, Block: sc.Block}, "")
	if err != nil {
		s.fail(w, r, http.StatusInternalServerError, "error.title")
		return
	}
	attach(w, "application/octet-stream", "lab-records-"+sc.Code+"-"+s.Today()+".khojfleet")
	_, _ = w.Write(bundle)
}

func (s *Server) districtPDF(w http.ResponseWriter, r *http.Request) {
	p := period(r)
	ov, err := s.Overview(r.Context(), p, s.Today())
	if err != nil {
		s.fail(w, r, http.StatusInternalServerError, "error.title")
		return
	}
	dr := report.District{Name: s.Name, Made: s.Store.Now().In(s.Loc), From: addDays(s.Today(), -p), To: addDays(s.Today(), -1)}
	for _, v := range ov.Schools {
		dr.Schools = append(dr.Schools, report.SchoolLine{Code: v.Row.Code, Name: v.Row.Name, Block: v.Row.Block, Status: v.Status,
			Minutes: v.Minutes, Verified: v.Verified, Invalid: v.Invalid, LastSeen: v.LastSeen})
	}
	attach(w, "application/pdf", "lab-report-district-"+s.Today()+".pdf")
	_, _ = w.Write(report.DistrictPDF(dr))
}
