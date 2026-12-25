// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package server

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/roshanasingh4/khoj-os/fleet/internal/record"
	"github.com/roshanasingh4/khoj-os/fleet/internal/report"
	"github.com/roshanasingh4/khoj-os/fleet/internal/status"
)

// The API the school dashboard (school/) reads, with one shared token:
//
//	GET /api/fleet/v1/devices?school=<code>
//	GET /api/fleet/v1/reports/verified.pdf?school=<code>&from=&to=
//	GET /api/fleet/v1/reports/verified.json?school=<code>&from=&to=

func (s *Server) apiAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		tok, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		want := sha256.Sum256([]byte(s.APIToken))
		got := sha256.Sum256([]byte(tok))
		if s.APIToken == "" || !ok || subtle.ConstantTimeCompare(want[:], got[:]) != 1 {
			jsonErr(w, http.StatusUnauthorized, "unauthorized")
			return
		}
		next(w, r)
	}
}

func (s *Server) apiSchool(w http.ResponseWriter, r *http.Request) (SchoolRow, bool) {
	code := r.URL.Query().Get("school")
	rows, err := s.Store.Schools(r.Context())
	if err != nil {
		jsonErr(w, http.StatusInternalServerError, "store_failed")
		return SchoolRow{}, false
	}
	for _, row := range rows {
		if row.Code == code {
			return row, true
		}
	}
	jsonErr(w, http.StatusNotFound, "unknown_school")
	return SchoolRow{}, false
}

// apiPeriod turns from and to (YYYY-MM-DD, both included) into a period
// in days and the day after it. The default is the last 30 days.
func (s *Server) apiPeriod(r *http.Request) (int, string, bool) {
	today := s.Today()
	from, to := r.URL.Query().Get("from"), r.URL.Query().Get("to")
	if from == "" && to == "" {
		return 30, today, true
	}
	if to == "" {
		to = addDays(today, -1)
	}
	tf, err1 := time.Parse("2006-01-02", from)
	tt, err2 := time.Parse("2006-01-02", to)
	if err1 != nil || err2 != nil || tt.Before(tf) {
		return 0, "", false
	}
	n := int(tt.Sub(tf).Hours()/24) + 1
	if n > 366 {
		return 0, "", false
	}
	return n, addDays(to, 1), true
}

var healthWord = map[status.Level]string{status.Green: "ok", status.Amber: "attention", status.Red: "failing"}

func (s *Server) apiDevices(w http.ResponseWriter, r *http.Request) {
	row, ok := s.apiSchool(w, r)
	if !ok {
		return
	}
	v, err := s.School(r.Context(), row, 30, s.Today())
	if err != nil {
		jsonErr(w, http.StatusInternalServerError, "store_failed")
		return
	}
	type device struct {
		DeviceID   string   `json:"device_id"`
		Seat       string   `json:"seat"`
		OSVersion  string   `json:"os_version"`
		Deployment string   `json:"deployment"`
		Staged     bool     `json:"staged"`
		LastSeen   string   `json:"last_seen"`
		Health     string   `json:"health"`
		Issues     []string `json:"issues"`
	}
	out := struct {
		Devices []device `json:"devices"`
	}{Devices: []device{}}
	for _, pc := range v.PCs {
		h := pc.Status.Health
		d := device{DeviceID: pc.Device.ID, Seat: pc.Device.Seat, OSVersion: h.OS.Version, Deployment: h.OS.Deployment,
			Staged: h.OS.Staged, LastSeen: pc.Status.LastSeen, Health: healthWord[pc.Status.Level], Issues: []string{}}
		for _, rs := range pc.Status.Reasons {
			d.Issues = append(d.Issues, rs.Code)
		}
		out.Devices = append(out.Devices, d)
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	_ = json.NewEncoder(w).Encode(out)
}

func (s *Server) apiReport(asPDF bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		row, ok := s.apiSchool(w, r)
		if !ok {
			return
		}
		days, end, ok := s.apiPeriod(r)
		if !ok {
			jsonErr(w, http.StatusBadRequest, "bad_period")
			return
		}
		v, err := s.School(r.Context(), row, days, end)
		if err != nil {
			jsonErr(w, http.StatusInternalServerError, "store_failed")
			return
		}
		rep := ReportFor(v, s.Name)
		rep.Made = s.Store.Now().In(s.Loc)
		if !asPDF {
			w.Header().Set("Content-Type", "application/json")
			w.Header().Set("Cache-Control", "no-store")
			_ = json.NewEncoder(w).Encode(reportJSON(rep))
			return
		}
		sc := record.School{Code: row.Code, Name: row.Name, District: row.District, Block: row.Block}
		bundle, err := s.Store.Export(r.Context(), sc, addDays(end, -days))
		if err != nil {
			jsonErr(w, http.StatusInternalServerError, "store_failed")
			return
		}
		name := "lab-report-" + row.Code + "-" + addDays(end, -1)
		attach(w, "application/pdf", name+".pdf")
		_, _ = w.Write(report.SchoolPDF(rep, name+".khojfleet", bundle))
	}
}

type reasonJSON struct {
	Code   string `json:"code"`
	Level  string `json:"level"`
	N      int    `json:"n,omitempty"`
	Of     int    `json:"of,omitempty"`
	Detail string `json:"detail,omitempty"`
}

func reasonsJSON(rs []status.Reason) []reasonJSON {
	out := []reasonJSON{}
	for _, r := range rs {
		out = append(out, reasonJSON{Code: r.Code, Level: healthWord[r.Level], N: r.N, Of: r.Of, Detail: r.Detail})
	}
	return out
}

func reportJSON(rep report.School) any {
	type pc struct {
		DeviceID      string       `json:"device_id"`
		Fingerprint   string       `json:"fingerprint"`
		Seat          string       `json:"seat"`
		Health        string       `json:"health"`
		Reasons       []reasonJSON `json:"reasons"`
		DaysOn        int          `json:"days_on"`
		ActiveMinutes int          `json:"avg_active_minutes"`
		LastSeen      string       `json:"last_seen"`
	}
	type day struct {
		Date          string `json:"date"`
		ActiveMinutes int    `json:"active_minutes"`
		Computers     int    `json:"computers"`
	}
	out := struct {
		School        record.School  `json:"school"`
		From          string         `json:"from"`
		To            string         `json:"to"`
		MadeAt        time.Time      `json:"made_at"`
		MadeBy        string         `json:"made_by"`
		Health        string         `json:"health"`
		Reasons       []reasonJSON   `json:"reasons"`
		ActiveMinutes int            `json:"active_minutes"`
		Verified      int64          `json:"records_verified"`
		Missing       int64          `json:"records_missing"`
		Invalid       int            `json:"records_invalid"`
		Computers     []pc           `json:"computers"`
		Days          []day          `json:"days"`
		Apps          map[string]int `json:"apps_minutes"`
	}{School: rep.School, From: rep.From, To: rep.To, MadeAt: rep.Made, MadeBy: rep.MadeBy, Health: healthWord[rep.Status.Level],
		Reasons: reasonsJSON(rep.Status.Reasons), ActiveMinutes: rep.Minutes, Verified: rep.Verified, Missing: rep.Missing,
		Invalid: rep.Invalid, Computers: []pc{}, Days: []day{}, Apps: map[string]int{}}
	for _, p := range rep.PCs {
		out.Computers = append(out.Computers, pc{DeviceID: p.DeviceID, Fingerprint: record.Fingerprint(p.DeviceID), Seat: p.Seat,
			Health: healthWord[p.Status.Level], Reasons: reasonsJSON(p.Status.Reasons), DaysOn: p.DaysOn, ActiveMinutes: p.AvgUse,
			LastSeen: p.Status.LastSeen})
	}
	for _, d := range rep.Days {
		out.Days = append(out.Days, day{Date: d.Date, ActiveMinutes: d.Minutes, Computers: d.PCs})
	}
	for _, a := range rep.Apps {
		out.Apps[a.Cat] = a.Minutes
	}
	return out
}
