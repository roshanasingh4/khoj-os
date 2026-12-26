// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package web

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"math/big"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/roshanasingh4/khoj-os/school/internal/auth"
	"github.com/roshanasingh4/khoj-os/school/internal/policy"
	"github.com/roshanasingh4/khoj-os/school/internal/store"
)

const deviceAPI = "/api/school/v1/devices/"

func (s *Server) routesDevice(m *http.ServeMux) {
	m.HandleFunc("POST "+deviceAPI+"enrol", s.apiEnrol)
	m.HandleFunc("POST "+deviceAPI+"pair/start", s.apiPairStart)
	m.HandleFunc("GET "+deviceAPI+"pair/status", s.apiPairStatus)
	m.HandleFunc("GET "+deviceAPI+"config", s.device(s.apiConfig))
	m.HandleFunc("POST "+deviceAPI+"update-status", s.device(s.apiUpdateStatus))
	m.HandleFunc("POST "+deviceAPI+"usage", s.device(s.apiUsage))
	m.HandleFunc("POST "+deviceAPI+"unenrol", s.device(s.apiUnenrol))
	m.HandleFunc("POST "+deviceAPI+"factory-reset", s.device(s.apiFactoryReset))
	m.HandleFunc("POST "+deviceAPI+"commands/poll", s.device(s.apiPoll))
	m.HandleFunc("POST "+deviceAPI+"commands/{id}/ack", s.device(s.apiAck))
	m.HandleFunc(deviceAPI, func(w http.ResponseWriter, r *http.Request) { jsonErr(w, http.StatusNotFound, "not_found") })
}

func jsonOut(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func jsonErr(w http.ResponseWriter, status int, code string) {
	jsonOut(w, status, map[string]string{"error": code})
}

func rateLimited(w http.ResponseWriter, seconds int) {
	w.Header().Set("Retry-After", strconv.Itoa(seconds))
	jsonOut(w, http.StatusTooManyRequests, map[string]any{"error": "rate_limited", "retry_after": seconds})
}

// decode reads a JSON body of at most 64 KiB, refusing unknown fields.
func decode(w http.ResponseWriter, r *http.Request, v any) bool {
	if ct := r.Header.Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
		jsonErr(w, http.StatusUnsupportedMediaType, "unsupported_media_type")
		return false
	}
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		jsonErr(w, http.StatusBadRequest, "bad_request")
		return false
	}
	return true
}

var deviceIDRe = regexp.MustCompile(`^[A-Za-z0-9_-]{8,64}$`)

func validName(s string) bool {
	n := utf8.RuneCountInString(s)
	if !utf8.ValidString(s) || n < 1 || n > 64 {
		return false
	}
	for _, r := range s {
		if unicode.IsControl(r) {
			return false
		}
	}
	return true
}

func validOwnership(o string) bool { return o == store.OwnLab || o == store.OwnIssued }

// device wraps a device endpoint: it finds the computer by its token.
func (s *Server) device(h func(http.ResponseWriter, *http.Request, store.Device)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		tok, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		if !ok || len(tok) < 20 || len(tok) > 512 {
			jsonErr(w, http.StatusUnauthorized, "unauthorized")
			return
		}
		d, err := s.St.DeviceByToken(auth.HashToken(tok))
		if err != nil {
			jsonErr(w, http.StatusUnauthorized, "unauthorized")
			return
		}
		if d.Released {
			// Signed, so that over plain http a fake hub cannot free a computer.
			s.signedJSON(w, http.StatusGone, []byte(`{"error":"released"}`+"\n"))
			return
		}
		if !s.deviceLim.Allow(strconv.FormatInt(d.ID, 10)) {
			rateLimited(w, 60)
			return
		}
		s.St.SeenDevice(d.ID)
		h(w, r, d)
	}
}

// ---------- Enrolment ----------

type enrolment struct {
	DeviceToken  string     `json:"device_token"`
	School       schoolInfo `json:"school"`
	DeviceName   string     `json:"device_name"`
	Ownership    string     `json:"ownership"`
	AdminPINHash string     `json:"admin_pin_hash"`
	SchoolKey    string     `json:"school_key"`
}

type schoolInfo struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func schoolID(o store.Org) string { return "school-" + strconv.FormatInt(o.ID, 10) }

func (s *Server) enrolReply(orgID int64, token, name, ownership string) (enrolment, error) {
	o, err := s.St.Org(orgID)
	if err != nil {
		return enrolment{}, err
	}
	return enrolment{DeviceToken: token, School: schoolInfo{ID: schoolID(o), Name: o.Name}, DeviceName: name,
		Ownership: ownership, AdminPINHash: s.St.AdminPIN(orgID), SchoolKey: s.Key.PublicB64()}, nil
}

// Code hashes: a kind prefix keeps a code and a token apart.
func codeHash(norm string) string   { return auth.HashToken("code:" + norm) }
func tokenHash(token string) string { return auth.HashToken("token:" + token) }

const codeAlphabet = "23456789ABCDEFGHJKMNPQRSTVWXYZ"

func validCode(c string) bool {
	if len(c) != 8 {
		return false
	}
	for _, r := range c {
		if !strings.ContainsRune(codeAlphabet, r) {
			return false
		}
	}
	return true
}

func (s *Server) apiEnrol(w http.ResponseWriter, r *http.Request) {
	ip := s.clientIP(r)
	if s.enrolLim.Blocked(ip) {
		rateLimited(w, 900)
		return
	}
	var req struct {
		Code       string `json:"code"`
		Token      string `json:"token"`
		DeviceID   string `json:"device_id"`
		DeviceName string `json:"device_name"`
		Ownership  string `json:"ownership"`
		Version    string `json:"khoj_version"`
	}
	if !decode(w, r, &req) {
		return
	}
	req.DeviceName = strings.TrimSpace(req.DeviceName)
	if !deviceIDRe.MatchString(req.DeviceID) || !validName(req.DeviceName) || (req.Code == "") == (req.Token == "") {
		jsonErr(w, http.StatusBadRequest, "bad_request")
		return
	}
	var c store.EnrolCode
	var err error
	if req.Code != "" {
		norm := auth.NormCode(req.Code)
		if !validCode(norm) {
			s.enrolLim.Add(ip)
			jsonErr(w, http.StatusNotFound, "code_invalid")
			return
		}
		c, err = s.St.UseEnrolCode(codeHash(norm), store.KindCode)
	} else {
		if len(req.Token) < 16 || len(req.Token) > 512 {
			jsonErr(w, http.StatusBadRequest, "bad_request")
			return
		}
		c, err = s.St.UseEnrolCode(tokenHash(req.Token), store.KindToken)
	}
	if err != nil {
		s.enrolLim.Add(ip)
		jsonErr(w, http.StatusNotFound, "code_invalid")
		return
	}
	tok := auth.Token(32)
	if _, err := s.St.EnrolDevice(c.OrgID, c.LabID, req.DeviceID, req.DeviceName, c.Ownership, auth.HashToken(tok)); err != nil {
		log.Printf("enrol: %v", err)
		jsonErr(w, http.StatusInternalServerError, "failed")
		return
	}
	s.St.Audit(c.OrgID, 0, "device.enrol", req.DeviceName, c.LabName, codeKindKey(c), c.Hint)
	out, err := s.enrolReply(c.OrgID, tok, req.DeviceName, c.Ownership)
	if err != nil {
		jsonErr(w, http.StatusInternalServerError, "failed")
		return
	}
	jsonOut(w, http.StatusCreated, out)
}

// sixDigits is a random number shown on the computer and to staff.
func sixDigits() string {
	n, _ := rand.Int(rand.Reader, big.NewInt(1000000))
	return fmt.Sprintf("%06d", n.Int64())
}

const pairTTL = 15 * time.Minute

func (s *Server) apiPairStart(w http.ResponseWriter, r *http.Request) {
	ip := s.clientIP(r)
	if !s.pairLim.Allow(ip) {
		rateLimited(w, 900)
		return
	}
	var req struct {
		DeviceID   string `json:"device_id"`
		DeviceName string `json:"device_name"`
		Ownership  string `json:"ownership"`
		Source     string `json:"source"`
	}
	if !decode(w, r, &req) {
		return
	}
	req.DeviceName = strings.TrimSpace(req.DeviceName)
	if req.Ownership == "" {
		req.Ownership = store.OwnLab
	}
	if !deviceIDRe.MatchString(req.DeviceID) || !validName(req.DeviceName) || !validOwnership(req.Ownership) ||
		(req.Source != "qr" && req.Source != "lan") {
		jsonErr(w, http.StatusBadRequest, "bad_request")
		return
	}
	p := store.Pair{HWID: req.DeviceID, Name: req.DeviceName, Ownership: req.Ownership, Match: sixDigits(), Source: req.Source,
		ExpiresAt: s.Now().Add(pairTTL)}
	if req.Source == "lan" {
		labs, _ := s.St.OpenPairingLabs(0)
		if !privateIP(ip) || len(labs) == 0 {
			jsonErr(w, http.StatusConflict, "not_open")
			return
		}
		p.OrgID, p.LabID, p.LabName = labs[0].OrgID, labs[0].ID, labs[0].Name
	}
	tok, link := auth.Token(24), auth.Token(16)
	if _, err := s.St.CreatePair(p, auth.HashToken(tok), auth.HashToken(link)); err != nil {
		log.Printf("pair: %v", err)
		jsonErr(w, http.StatusInternalServerError, "failed")
		return
	}
	out := map[string]any{"pair_token": tok, "qr_url": s.baseURL(r) + "/pair?c=" + link, "match": p.Match,
		"expires_at": p.ExpiresAt.UTC().Format(time.RFC3339)}
	if p.LabName != "" {
		out["lab"] = p.LabName
	}
	jsonOut(w, http.StatusCreated, out)
}

func (s *Server) apiPairStatus(w http.ResponseWriter, r *http.Request) {
	t := r.URL.Query().Get("t")
	if len(t) < 20 || len(t) > 100 {
		jsonOut(w, http.StatusOK, map[string]string{"state": "expired"})
		return
	}
	h := auth.HashToken(t)
	if !s.statusLim.Allow(h) {
		rateLimited(w, 60)
		return
	}
	p, err := s.St.PairByToken(h)
	if err != nil || s.Now().After(p.ExpiresAt) || p.State == "collected" {
		jsonOut(w, http.StatusOK, map[string]string{"state": "expired"})
		return
	}
	switch p.State {
	case "waiting", "denied":
		jsonOut(w, http.StatusOK, map[string]string{"state": p.State})
		return
	}
	// Approved: hand the token over once.
	if err := s.St.CollectPair(p.ID); err != nil {
		jsonOut(w, http.StatusOK, map[string]string{"state": "expired"})
		return
	}
	e, err := s.enrolReply(p.OrgID, p.Token, p.Name, p.Ownership)
	if err != nil {
		jsonErr(w, http.StatusInternalServerError, "failed")
		return
	}
	jsonOut(w, http.StatusOK, map[string]any{"state": "approved", "enrolment": e})
}

// ---------- Configuration ----------

type rosterEntry struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Class    string `json:"class,omitempty"`
	Section  string `json:"section,omitempty"`
	PINHash  string `json:"pin_hash,omitempty"`
	CardHash string `json:"card_hash,omitempty"`
	Photo    string `json:"photo,omitempty"`
}

type examState struct {
	Active bool      `json:"active"`
	Until  time.Time `json:"until"`
	Sites  []string  `json:"sites"`
}

// DeviceConfig is GET .../config.
type DeviceConfig struct {
	School       schoolInfo        `json:"school"`
	Ownership    string            `json:"ownership"`
	Policy       policy.Policy     `json:"policy"`
	SchoolHours  []policy.RunHours `json:"school_hours"`
	Exam         examState         `json:"exam"`
	Lab          labSettings       `json:"lab"`
	Roster       []rosterEntry     `json:"roster"`
	AdminPINHash string            `json:"admin_pin_hash"`
	ValidUntil   *time.Time        `json:"valid_until"`
}

type labSettings struct {
	RestoreOnReboot bool `json:"restore_on_reboot"`
	Guest           bool `json:"guest"`
}

// Effective is a computer's resolved policy and where it came from.
type Effective struct {
	Result policy.Result
	Lab    store.Lab
	Org    store.Org
	Rules  []policy.Rule
	// Classes are the classes this computer serves now: for a lab
	// computer, those the timetable puts in its lab at this moment.
	Classes []int64
}

// effective runs the cascade for one computer now.
func (s *Server) effective(d store.Device) (Effective, error) {
	var e Effective
	org, err := s.St.Org(d.OrgID)
	if err != nil {
		return e, err
	}
	e.Org = org
	now := s.Now().In(org.Location())
	sp, err := s.St.Periods(d.OrgID)
	if err != nil {
		return e, err
	}
	var periods []policy.Period
	for _, p := range sp {
		periods = append(periods, policy.Period{ID: p.ID, Name: p.Name, Start: p.Start, End: p.Stop, Days: p.Days})
	}
	active := map[int64]bool{}
	for _, p := range periods {
		if p.At(now) {
			active[p.ID] = true
		}
	}
	today := policy.Days[(int(now.Weekday())+6)%7]
	var classes []int64
	if d.Ownership == store.OwnIssued {
		if d.ClassID != 0 {
			classes = append(classes, d.ClassID)
		}
	} else if d.LabID != 0 {
		bs, err := s.St.Bookings(d.OrgID)
		if err != nil {
			return e, err
		}
		for _, b := range bs {
			if b.LabID == d.LabID && active[b.PeriodID] && slices.Contains(b.Days, today) {
				classes = append(classes, b.ClassID)
			}
		}
	}
	e.Classes = classes
	rules, err := s.St.Rules(d.OrgID)
	if err != nil {
		return e, err
	}
	labs, _ := s.St.Labs(d.OrgID)
	names := map[string]string{}
	for _, l := range labs {
		names["lab:"+strconv.FormatInt(l.ID, 10)] = l.Name
		if l.ID == d.LabID {
			e.Lab = l
		}
	}
	cls, _ := s.St.Classes(d.OrgID, 0)
	for _, c := range cls {
		names["class:"+strconv.FormatInt(c.ID, 10)] = c.Name
	}
	for _, r := range rules {
		lv, ok := policy.ParseLevel(r.Level)
		if !ok {
			continue
		}
		switch lv {
		case policy.Lab:
			if r.ScopeID != d.LabID || d.LabID == 0 {
				continue
			}
		case policy.Class:
			// Kept for the cascade; it applies only to active classes.
		case policy.Device:
			if r.ScopeID != d.ID {
				continue
			}
		}
		l, err := policy.ParseLayer([]byte(r.Layer))
		if err != nil {
			continue
		}
		label := names[r.Level+":"+strconv.FormatInt(r.ScopeID, 10)]
		switch lv {
		case policy.School:
			label = org.Name
		case policy.Device:
			label = d.Name
		}
		e.Rules = append(e.Rules, policy.Rule{Level: lv, ScopeID: r.ScopeID, PeriodID: r.PeriodID, Layer: l, Label: label})
	}
	e.Result = policy.Resolve(policy.Input{Now: now, Periods: periods, Rules: e.Rules, ActiveClasses: classes})
	// Updates: the lab's channel and pause, and its rollout ring.
	p := &e.Result.Policy
	ring := 3
	if e.Lab.ID != 0 {
		p.UpdateChannel = e.Lab.Channel
		p.UpdatesPaused = e.Lab.UpdatesPaused
		ring = e.Lab.Ring
	}
	if ring > org.OpenRing {
		p.UpdatesPaused = true
	}
	// Daily health counts (beta programme): the lab's switch, unless the
	// computer has its own; off by default.
	p.HealthReports = e.Lab.ID != 0 && e.Lab.HealthReports
	if d.Health >= 0 {
		p.HealthReports = d.Health == 1
	}
	p.UpdateChannel = policy.NormChannel(p.UpdateChannel)
	if !slices.Contains(policy.Channels, p.UpdateChannel) {
		p.UpdateChannel = "stable"
	}
	return e, nil
}

// schoolHours is, for each day, the first period's start to the last
// period's end, with days of the same hours grouped.
func schoolHours(periods []store.Period) []policy.RunHours {
	type span struct{ a, b string }
	byDay := map[string]span{}
	for _, p := range periods {
		for _, d := range p.Days {
			sp, ok := byDay[d]
			if !ok || p.Start < sp.a {
				sp.a = p.Start
			}
			if !ok || p.Stop > sp.b {
				sp.b = p.Stop
			}
			byDay[d] = sp
		}
	}
	out := []policy.RunHours{}
	idx := map[span]int{}
	for _, d := range policy.Days {
		sp, ok := byDay[d]
		if !ok {
			continue
		}
		if i, ok := idx[sp]; ok {
			out[i].Days = append(out[i].Days, d)
			continue
		}
		idx[sp] = len(out)
		out = append(out, policy.RunHours{Days: []string{d}, Start: sp.a, End: sp.b})
	}
	return out
}

func (s *Server) config(d store.Device) (DeviceConfig, error) {
	e, err := s.effective(d)
	if err != nil {
		return DeviceConfig{}, err
	}
	periods, _ := s.St.Periods(d.OrgID)
	cfg := DeviceConfig{School: schoolInfo{ID: schoolID(e.Org), Name: e.Org.Name}, Ownership: d.Ownership, Policy: e.Result.Policy,
		SchoolHours: schoolHours(periods), Exam: examState{Sites: []string{}}, Lab: labSettings{RestoreOnReboot: true, Guest: true},
		Roster: []rosterEntry{}, AdminPINHash: s.St.AdminPIN(d.OrgID)}
	if e.Lab.ID != 0 {
		cfg.Lab = labSettings{RestoreOnReboot: e.Lab.RestoreOnReboot, Guest: e.Lab.Guest}
		if e.Lab.ExamUntil.After(s.Now()) {
			cfg.Exam = examState{Active: true, Until: e.Lab.ExamUntil.UTC(), Sites: e.Lab.ExamSites}
			if cfg.Exam.Sites == nil {
				cfg.Exam.Sites = []string{}
			}
		}
	}
	if !e.Result.ValidUntil.IsZero() {
		v := e.Result.ValidUntil.UTC()
		cfg.ValidUntil = &v
	}
	if cfg.Exam.Active && (cfg.ValidUntil == nil || cfg.Exam.Until.Before(*cfg.ValidUntil)) {
		v := cfg.Exam.Until
		cfg.ValidUntil = &v
	}
	students, err := s.St.RosterForDevice(d)
	if err != nil {
		return DeviceConfig{}, err
	}
	for _, st := range students {
		// A lab computer holds a class's names (and photos) only while the
		// class is booked into its lab: at the booking's end (valid_until)
		// the roster comes back without them (compliance K2).
		if d.Ownership != store.OwnIssued && !slices.Contains(e.Classes, st.ClassID) {
			continue
		}
		re := rosterEntry{ID: "s" + strconv.FormatInt(st.ID, 10), Name: st.Name, Class: clean(st.ClassName, 32), PINHash: st.PINHash, CardHash: st.CardHash}
		if st.HasPhoto && e.Org.Photos { // compliance K1
			if b, typ, err := s.St.StudentPhoto(d.OrgID, st.ID); err == nil && typ == "image/jpeg" && len(b) <= 48<<10 {
				re.Photo = base64.StdEncoding.EncodeToString(b)
			}
		}
		cfg.Roster = append(cfg.Roster, re)
	}
	return cfg, nil
}

func (s *Server) apiConfig(w http.ResponseWriter, r *http.Request, d store.Device) {
	cfg, err := s.config(d)
	if err != nil {
		log.Printf("config: %v", err)
		jsonErr(w, http.StatusInternalServerError, "failed")
		return
	}
	b, _ := json.Marshal(cfg)
	sum := sha256.Sum256(b)
	etag := `"` + hex.EncodeToString(sum[:12]) + `"`
	age := 300
	if cfg.ValidUntil != nil {
		if sec := int(cfg.ValidUntil.Sub(s.Now()).Seconds()); sec < age {
			age = max(sec, 1)
		}
	}
	w.Header().Set("ETag", etag)
	w.Header().Set("Cache-Control", "private, max-age="+strconv.Itoa(age))
	if r.Header.Get("If-None-Match") == etag {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	s.signedJSON(w, http.StatusOK, b)
}

// signedJSON writes a JSON body with X-Khoj-Signature: ed25519 by the school
// key over "khoj-school/config/v1\n" plus the body bytes.
func (s *Server) signedJSON(w http.ResponseWriter, status int, body []byte) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("X-Khoj-Signature", s.Key.Sign(auth.DomainConfig, body))
	if status != http.StatusOK {
		w.Header().Set("Cache-Control", "no-store")
	}
	w.WriteHeader(status)
	w.Write(body)
}

func (s *Server) apiUpdateStatus(w http.ResponseWriter, r *http.Request, d store.Device) {
	var req struct {
		Schema        int     `json:"schema"`
		Channel       string  `json:"channel"`
		Version       *string `json:"version"`
		Commit        string  `json:"commit"`
		State         string  `json:"state"`
		StagedVersion *string `json:"staged_version"`
		UpdatedAt     string  `json:"updated_at"`
		CheckedAt     *string `json:"checked_at"` // optional: status.json's checked_at
	}
	if !decode(w, r, &req) {
		return
	}
	v := ""
	if req.Version != nil {
		v = clean(*req.Version, 40)
	}
	req.Channel = policy.NormChannel(req.Channel)
	if req.Channel != "" && !slices.Contains(policy.Channels, req.Channel) {
		jsonErr(w, http.StatusBadRequest, "bad_request")
		return
	}
	staged := ""
	if req.StagedVersion != nil {
		staged = clean(*req.StagedVersion, 40)
	}
	// Last check: the computer's checked_at, else its updated_at, else now; never in the future.
	now := s.Now()
	checked := now
	for _, t := range []*string{req.CheckedAt, &req.UpdatedAt} {
		if t == nil {
			continue
		}
		if at, err := time.Parse(time.RFC3339, *t); err == nil {
			checked = at
			break
		}
	}
	if checked.After(now) {
		checked = now
	}
	s.St.SetUpdateStatus(d.ID, v, req.Channel, clean(req.State, 20), staged, checked)
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) apiUsage(w http.ResponseWriter, r *http.Request, d store.Device) {
	var req struct {
		Schema int `json:"schema"`
		Days   []struct {
			Date         string         `json:"date"`
			Minutes      int            `json:"minutes"`
			Apps         map[string]int `json:"apps"`
			SafetyAlerts int            `json:"safety_alerts"`
			ClockChanges int            `json:"clock_changes"`
			Practice     *struct {
				Minutes        int `json:"minutes"`
				SkillsMastered int `json:"skills_mastered"`
			} `json:"practice"`
			// No safety_events: warnings and blocked sites never leave the
			// computer (compliance decision C13), so a report with them is
			// refused as an unknown field, as on the parent dashboard.
		} `json:"days"`
	}
	if !decode(w, r, &req) {
		return
	}
	if len(req.Days) < 1 || len(req.Days) > 31 {
		jsonErr(w, http.StatusBadRequest, "bad_request")
		return
	}
	now := s.Now()
	days := map[string]int{}
	for _, x := range req.Days {
		t, err := time.Parse("2006-01-02", x.Date)
		if err != nil || x.Minutes < 0 || x.Minutes > 1440 || t.After(now.AddDate(0, 0, 1)) || t.Before(now.AddDate(0, 0, -62)) ||
			x.SafetyAlerts < 0 || x.SafetyAlerts > 100 || x.ClockChanges < 0 || x.ClockChanges > 20 || len(x.Apps) > 50 {
			jsonErr(w, http.StatusBadRequest, "bad_request")
			return
		}
		days[x.Date] = x.Minutes // apps, help alerts, clock changes and practice are checked, not kept
	}
	if err := s.St.SetUsage(d.ID, days); err != nil {
		jsonErr(w, http.StatusInternalServerError, "failed")
		return
	}
	jsonOut(w, http.StatusOK, map[string]int{"accepted_days": len(days)})
}

func (s *Server) apiUnenrol(w http.ResponseWriter, r *http.Request, d store.Device) {
	s.St.UnenrolDevice(d.ID)
	s.St.Audit(d.OrgID, 0, "device.unenrol", d.Name)
	w.WriteHeader(http.StatusNoContent)
}

// apiFactoryReset: the computer is about to be reset to factory settings
// from its recovery menu (policyd's POST /v1/factory-reset/notify). The
// body is only the ownership mode and the time, nothing about anyone who
// used it. The school records it, shows it on the computer and in its
// lab's history, and marks the computer as needing to join again. The
// token keeps working, in case the reset does not happen.
func (s *Server) apiFactoryReset(w http.ResponseWriter, r *http.Request, d store.Device) {
	var req struct {
		Schema    int    `json:"schema"`
		Ownership string `json:"ownership"`
		ResetAt   string `json:"reset_at"`
	}
	if !decode(w, r, &req) {
		return
	}
	if req.Schema != 1 || (req.Ownership != store.OwnLab && req.Ownership != store.OwnIssued) {
		jsonErr(w, http.StatusBadRequest, "bad_request")
		return
	}
	now := s.Now()
	at, err := time.Parse(time.RFC3339, req.ResetAt)
	if err != nil {
		jsonErr(w, http.StatusBadRequest, "bad_request")
		return
	}
	if at.After(now) || at.Before(now.Add(-24*time.Hour)) {
		at = now // a wrong clock: the school's time is what it is told
	}
	if err := s.St.FactoryReset(d, at); err != nil {
		jsonErr(w, http.StatusInternalServerError, "internal")
		return
	}
	s.St.Audit(d.OrgID, 0, "device.reset", d.Name)
	w.WriteHeader(http.StatusNoContent)
}

// ---------- Commands ----------

type wireCommand struct {
	ID           string `json:"id"`
	Type         string `json:"type"`
	Minutes      int    `json:"minutes,omitempty"`
	Text         string `json:"text,omitempty"`
	Seconds      int    `json:"seconds,omitempty"`
	DelaySeconds int    `json:"delay_seconds,omitempty"`
	IssuedAt     string `json:"issued_at"`
	ExpiresAt    string `json:"expires_at"`
	TTLSeconds   int    `json:"ttl_seconds"`
	Signed       string `json:"signed"`
	Sig          string `json:"sig"`
}

// CommandArgs are a command's arguments as stored.
type CommandArgs struct {
	Minutes      int    `json:"minutes,omitempty"`
	Text         string `json:"text,omitempty"`
	Seconds      int    `json:"seconds,omitempty"`
	DelaySeconds int    `json:"delay_seconds,omitempty"`
}

func (s *Server) wire(c store.Command) wireCommand {
	var a CommandArgs
	json.Unmarshal([]byte(c.Args), &a)
	exp := c.ExpiresAt.UTC().Format(time.RFC3339)
	signed, _ := json.Marshal(struct {
		ID           string `json:"id"`
		DeviceID     string `json:"device_id"`
		Type         string `json:"type"`
		Minutes      int    `json:"minutes,omitempty"`
		Text         string `json:"text,omitempty"`
		Seconds      int    `json:"seconds,omitempty"`
		DelaySeconds int    `json:"delay_seconds,omitempty"`
		ExpiresAt    string `json:"expires_at"`
	}{c.UID, c.DeviceHW, c.Type, a.Minutes, a.Text, a.Seconds, a.DelaySeconds, exp})
	return wireCommand{ID: c.UID, Type: c.Type, Minutes: a.Minutes, Text: a.Text, Seconds: a.Seconds, DelaySeconds: a.DelaySeconds,
		IssuedAt: c.IssuedAt.UTC().Format(time.RFC3339), ExpiresAt: exp, TTLSeconds: int(c.ExpiresAt.Sub(s.Now()).Seconds()),
		Signed: base64.StdEncoding.EncodeToString(signed), Sig: s.Key.Sign(auth.DomainCommand, signed)}
}

type deviceState struct {
	Locked         bool `json:"locked"`
	InternetPaused bool `json:"internet_paused"`
}

func (s *Server) wait(deviceID int64) (chan struct{}, func()) {
	ch := make(chan struct{})
	s.waitMu.Lock()
	s.waiters[deviceID] = append(s.waiters[deviceID], ch)
	s.waitMu.Unlock()
	return ch, func() {
		s.waitMu.Lock()
		defer s.waitMu.Unlock()
		list := s.waiters[deviceID]
		for i, c := range list {
			if c == ch {
				s.waiters[deviceID] = append(list[:i], list[i+1:]...)
				break
			}
		}
		if len(s.waiters[deviceID]) == 0 {
			delete(s.waiters, deviceID)
		}
	}
}

// notify wakes a computer's long poll.
func (s *Server) notify(deviceID int64) {
	s.waitMu.Lock()
	defer s.waitMu.Unlock()
	for _, ch := range s.waiters[deviceID] {
		close(ch)
	}
	delete(s.waiters, deviceID)
}

func (s *Server) apiPoll(w http.ResponseWriter, r *http.Request, d store.Device) {
	var req struct {
		Wait  int             `json:"wait"`
		State json.RawMessage `json:"state"`
	}
	if !decode(w, r, &req) {
		return
	}
	if req.Wait < 0 || req.Wait > 25 {
		jsonErr(w, http.StatusBadRequest, "bad_request")
		return
	}
	if len(req.State) > 0 && string(req.State) != "null" {
		var st deviceState
		if json.Unmarshal(req.State, &st) == nil {
			s.St.SetDeviceState(d.ID, st.Locked, st.InternetPaused)
		}
	}
	if req.Wait > 0 && !s.St.HasPending(d.ID) {
		ch, cancel := s.wait(d.ID)
		t := time.NewTimer(time.Duration(req.Wait) * time.Second)
		select {
		case <-ch:
		case <-t.C:
		case <-r.Context().Done():
		}
		t.Stop()
		cancel()
	}
	cmds, err := s.St.DeliverCommands(d.ID)
	if err != nil {
		jsonErr(w, http.StatusInternalServerError, "failed")
		return
	}
	out := []wireCommand{}
	for _, c := range cmds {
		out = append(out, s.wire(c))
	}
	jsonOut(w, http.StatusOK, map[string]any{"commands": out})
}

func (s *Server) apiAck(w http.ResponseWriter, r *http.Request, d store.Device) {
	var req struct {
		Result string          `json:"result"`
		Error  string          `json:"error"`
		State  json.RawMessage `json:"state"`
	}
	if !decode(w, r, &req) {
		return
	}
	if req.Result != "done" && req.Result != "failed" && req.Result != "expired" {
		jsonErr(w, http.StatusBadRequest, "bad_request")
		return
	}
	if len(req.State) > 0 && string(req.State) != "null" {
		var st deviceState
		if json.Unmarshal(req.State, &st) == nil {
			s.St.SetDeviceState(d.ID, st.Locked, st.InternetPaused)
		}
	}
	uid := r.PathValue("id")
	kept, err := s.St.AckCommand(d.ID, uid, req.Result, clean(req.Error, 40))
	if errors.Is(err, store.ErrNotFound) {
		jsonErr(w, http.StatusNotFound, "not_found")
		return
	}
	if err != nil {
		jsonErr(w, http.StatusInternalServerError, "failed")
		return
	}
	jsonOut(w, http.StatusOK, map[string]string{"id": uid, "result": kept})
}

// uuid4 makes a random UUID for a command.
func uuid4() string {
	b := make([]byte, 16)
	rand.Read(b)
	b[6] = b[6]&0x0f | 0x40
	b[8] = b[8]&0x3f | 0x80
	h := hex.EncodeToString(b)
	return h[0:8] + "-" + h[8:12] + "-" + h[12:16] + "-" + h[16:20] + "-" + h[20:]
}

// sendCommand queues a command for some computers and wakes them.
func (s *Server) sendCommand(c *Ctx, devices []store.Device, typ string, args CommandArgs) (int, error) {
	b, _ := json.Marshal(args)
	n := 0
	for _, d := range devices {
		if d.Released {
			continue
		}
		if _, err := s.St.AddCommand(c.Org.ID, d.ID, c.User.ID, uuid4(), typ, string(b)); err != nil {
			return n, err
		}
		s.notify(d.ID)
		n++
	}
	return n, nil
}
