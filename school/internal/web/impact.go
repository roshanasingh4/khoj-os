// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package web

import (
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Impact reports (docs/contracts.md, "Impact reports"; impact/METHOD.md).
// The school opts in here; impact/ makes and signs the reports. The page
// at /impact/ is impact's own, served behind the staff sign-in, and its API
// is proxied as it is. Nothing here describes a student or a computer.

// ImpactNotice is the version of the guardian notice (impact/METHOD.md, section 4).
const ImpactNotice = "impact-2026-12-v1"

// impactBy are the roles that may decide to opt in; the file records the role, never a name.
var impactBy = map[string]string{"head": "Head teacher", "admin": "School admin", "smc": "School management committee"}

type impactFile struct {
	School struct {
		Code     string `json:"code"`
		Name     string `json:"name"`
		District string `json:"district"`
		Block    string `json:"block"`
	} `json:"school"`
	OptIn struct {
		By     string `json:"by"`
		At     string `json:"at"`
		Notice string `json:"notice"`
	} `json:"opt_in"`
	K          int     `json:"k"`
	EpsLevels  float64 `json:"eps_levels"`
	EpsGains   float64 `json:"eps_gains"`
	EpsUsage   float64 `json:"eps_usage"`
	EpsYearCap float64 `json:"eps_year_cap"`
}

type impactData struct {
	Enabled bool // this server can write the opt-in (a hub)
	On      bool
	By      string
	At      string
	Roles   map[string]string
	URL     bool // the report page is connected
}

func (s *Server) routesImpact(m *http.ServeMux) {
	m.HandleFunc("POST /school/impact", s.staff(PermOrg, s.impactPost))
	m.HandleFunc("GET /impact/{file...}", s.staff(PermReports, s.impactPage))
	m.HandleFunc("GET /api/impact/v1/{rest...}", s.staff(PermReports, s.impactAPI))
	m.HandleFunc("GET /shared/khoj-os.css", s.staff(PermReports, s.impactSharedCSS))
}

func (s *Server) impactState() impactData {
	d := impactData{Enabled: s.Cfg.ImpactConfig != "", Roles: impactBy, URL: s.Cfg.ImpactURL != ""}
	if !d.Enabled {
		return d
	}
	b, err := os.ReadFile(s.Cfg.ImpactConfig)
	if err != nil {
		return d
	}
	var f impactFile
	if json.Unmarshal(b, &f) == nil {
		d.On, d.By, d.At = true, f.OptIn.By, f.OptIn.At
	}
	return d
}

func (s *Server) impactPost(w http.ResponseWriter, r *http.Request, c *Ctx) {
	path := s.Cfg.ImpactConfig
	if path == "" {
		s.fail(w, r, c, http.StatusNotFound, "err.notfound")
		return
	}
	if r.FormValue("action") == "off" {
		if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
			s.fail(w, r, c, http.StatusInternalServerError, "err.internal")
			return
		}
		s.St.Audit(c.Org.ID, c.User.ID, "impact.off")
		done(w, r, "/school", "saved")
		return
	}
	by, ok := impactBy[r.FormValue("by")]
	if !ok || r.FormValue("notice") != ImpactNotice {
		s.fail(w, r, c, http.StatusBadRequest, "err.impactnotice")
		return
	}
	var f impactFile
	f.School.Code, f.School.Name, f.School.District = fleetSchool(c.Org), c.Org.Name, c.Org.District
	f.OptIn.By, f.OptIn.At, f.OptIn.Notice = by, s.Now().In(c.Org.Location()).Format("2006-01-02"), ImpactNotice
	f.K, f.EpsLevels, f.EpsGains, f.EpsUsage, f.EpsYearCap = 10, 0.5, 0.2, 0.5, 7.5
	b, _ := json.MarshalIndent(f, "", "  ")
	// Written whole or not at all; readable by khoj-impact.
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, append(b, '\n'), 0o644); err != nil {
		s.fail(w, r, c, http.StatusInternalServerError, "err.internal")
		return
	}
	if err := os.Rename(tmp, path); err != nil {
		os.Remove(tmp)
		s.fail(w, r, c, http.StatusInternalServerError, "err.internal")
		return
	}
	s.St.Audit(c.Org.ID, c.User.ID, "impact.on", "@impact.by."+r.FormValue("by"), ImpactNotice)
	done(w, r, "/school", "saved")
}

// impactPage serves impact's page files (index.html, impact.js, impact.css).
func (s *Server) impactPage(w http.ResponseWriter, r *http.Request, c *Ctx) {
	name := r.PathValue("file")
	if name == "" {
		name = "index.html"
	}
	if s.Cfg.ImpactWWW == "" || strings.Contains(name, "..") || strings.ContainsAny(name, "/\\") {
		s.fail(w, r, c, http.StatusNotFound, "err.impactoff")
		return
	}
	f, err := os.Open(filepath.Join(s.Cfg.ImpactWWW, name))
	if err != nil {
		s.fail(w, r, c, http.StatusNotFound, "err.impactoff")
		return
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil || st.IsDir() {
		s.fail(w, r, c, http.StatusNotFound, "err.notfound")
		return
	}
	w.Header().Set("Cache-Control", "no-cache")
	http.ServeContent(w, r, name, st.ModTime(), f)
}

// impactSharedCSS: the impact page links khoj-web's shared stylesheet and
// has its own fallbacks, so an empty one is enough here.
func (s *Server) impactSharedCSS(w http.ResponseWriter, r *http.Request, c *Ctx) {
	w.Header().Set("Content-Type", "text/css; charset=utf-8")
	w.Header().Set("Cache-Control", "max-age=3600")
}

var impactClient = &http.Client{Timeout: 15 * time.Second}

// impactAPI proxies GET /api/impact/v1/* to khoj-impact as it is.
func (s *Server) impactAPI(w http.ResponseWriter, r *http.Request, c *Ctx) {
	if s.Cfg.ImpactURL == "" {
		jsonErr(w, http.StatusServiceUnavailable, "not_connected")
		return
	}
	req, err := http.NewRequestWithContext(r.Context(), http.MethodGet,
		strings.TrimRight(s.Cfg.ImpactURL, "/")+"/api/impact/v1/"+r.PathValue("rest")+queryOf(r), nil)
	if err != nil {
		jsonErr(w, http.StatusBadRequest, "bad_request")
		return
	}
	resp, err := impactClient.Do(req)
	if err != nil {
		jsonErr(w, http.StatusBadGateway, "not_connected")
		return
	}
	defer resp.Body.Close()
	for _, h := range []string{"Content-Type", "Content-Disposition", "Content-Length", "ETag", "Last-Modified"} {
		if v := resp.Header.Get(h); v != "" {
			w.Header().Set(h, v)
		}
	}
	w.WriteHeader(resp.StatusCode)
	io.Copy(w, io.LimitReader(resp.Body, 32<<20))
}

func queryOf(r *http.Request) string {
	if r.URL.RawQuery == "" {
		return ""
	}
	return "?" + r.URL.RawQuery
}
