// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package server

import (
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"github.com/roshanasingh4/khoj-os/fleet/internal/join"
)

// Adding a school and connecting its hub, without the command line: the
// officer adds the school here and gets a join code; a teacher pastes it on
// the hub's page (khoj-fleet-collect, "Connect to the district").

var reCode = regexp.MustCompile(`^[A-Za-z0-9._-]{1,32}$`)

// NewSchoolData is the "Add a school" form.
type NewSchoolData struct {
	Row SchoolRow
	Err string
}

// JoinData is a freshly made join code.
type JoinData struct {
	Row    SchoolRow
	Code   string
	Server string
	New    bool // the school was just added
}

func (s *Server) newSchoolPage(w http.ResponseWriter, r *http.Request) {
	s.render(w, http.StatusOK, "newschool", s.view(r, "schools", "school.new", &NewSchoolData{}))
}

func (s *Server) newSchoolPost(w http.ResponseWriter, r *http.Request) {
	n, _ := strconv.Atoi(strings.TrimSpace(r.FormValue("computers")))
	row := SchoolRow{Code: strings.TrimSpace(r.FormValue("code")), Name: strings.TrimSpace(r.FormValue("name")),
		District: strings.TrimSpace(r.FormValue("district")), Block: strings.TrimSpace(r.FormValue("block")), Computers: n}
	if !reCode.MatchString(row.Code) || row.Name == "" || len(row.Name) > 120 || len(row.District) > 80 || len(row.Block) > 80 ||
		n < 0 || n > 500 {
		s.render(w, http.StatusBadRequest, "newschool", s.view(r, "schools", "school.new", &NewSchoolData{Row: row, Err: "school.f.err"}))
		return
	}
	token := NewToken()
	if err := s.Store.AddSchool(r.Context(), row, token); err != nil {
		s.logf("adding school: %v", err)
		s.fail(w, r, http.StatusInternalServerError, "error.title")
		return
	}
	s.invalidate()
	s.logf("school %s added by %s", row.Code, r.Context().Value(ctxKey{}).(*Session).User)
	s.showJoin(w, r, row, token, true)
}

// joinPost makes a new join code for a school; the old one stops working.
// It may also set how many computers the lab should have.
func (s *Server) joinPost(w http.ResponseWriter, r *http.Request) {
	row, ok := s.schoolRow(r)
	if !ok {
		s.fail(w, r, http.StatusNotFound, "error.notfound")
		return
	}
	if n, err := strconv.Atoi(strings.TrimSpace(r.FormValue("computers"))); err == nil && n > 0 && n <= 500 {
		row.Computers = n
		if err := s.Store.AddSchool(r.Context(), row, ""); err != nil {
			s.fail(w, r, http.StatusInternalServerError, "error.title")
			return
		}
	}
	if r.FormValue("token") == "new" {
		token := NewToken()
		if err := s.Store.SetToken(r.Context(), row.Code, token); err != nil {
			s.fail(w, r, http.StatusInternalServerError, "error.title")
			return
		}
		s.invalidate()
		s.logf("new join code for %s by %s", row.Code, r.Context().Value(ctxKey{}).(*Session).User)
		s.showJoin(w, r, row, token, false)
		return
	}
	s.invalidate()
	http.Redirect(w, r, "/schools/"+row.Code, http.StatusSeeOther)
}

func (s *Server) showJoin(w http.ResponseWriter, r *http.Request, row SchoolRow, token string, isNew bool) {
	base := s.publicURL(r)
	d := &JoinData{Row: row, Server: base, New: isNew,
		Code: join.Make(join.Code{Server: base, School: row.Code, Name: row.Name, Token: token})}
	v := s.view(r, "schools", "", d)
	v.Title = row.Name
	w.Header().Set("Cache-Control", "no-store")
	s.render(w, http.StatusOK, "joincode", v)
}

// publicURL is the address hubs reach this server at.
func (s *Server) publicURL(r *http.Request) string {
	if s.PublicURL != "" {
		return strings.TrimRight(s.PublicURL, "/")
	}
	scheme := "http"
	if r.TLS != nil || s.SecureCookie {
		scheme = "https"
	}
	return scheme + "://" + r.Host
}
