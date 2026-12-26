// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package web

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/roshanasingh4/khoj-os/school/internal/auth"
	"github.com/roshanasingh4/khoj-os/school/internal/integrations"
	"github.com/roshanasingh4/khoj-os/school/internal/store"
)

func (s *Server) routesLabs(m *http.ServeMux) {
	m.HandleFunc("POST /labs/{id}/labmode", s.staff(PermPolLab, s.labModePost("lab", PermPolLab)))
	m.HandleFunc("POST /devices/{id}/labmode", s.staff(PermPolDevice, s.labModePost("device", PermPolDevice)))
	m.HandleFunc("GET /labs", s.staff(PermDevView, s.labsPage))
	m.HandleFunc("POST /labs", s.staff(PermLabs, s.labCreate))
	m.HandleFunc("GET /labs/{id}", s.staff(PermDevView, s.labPage))
	m.HandleFunc("POST /labs/{id}", s.staff(PermLabs, s.labUpdate))
	m.HandleFunc("POST /labs/{id}/delete", s.staff(PermLabs, s.labDelete))
	m.HandleFunc("POST /labs/{id}/codes", s.staff(PermLabs, s.codeCreate))
	m.HandleFunc("POST /labs/{id}/file", s.staff(PermLabs, s.fileCreate))
	m.HandleFunc("POST /labs/{id}/pairing", s.staff(PermLabs, s.pairingPost))
	m.HandleFunc("POST /labs/{id}/command", s.staff(PermCmdBasic, s.labCommand))
	m.HandleFunc("POST /codes/{id}/revoke", s.staff(PermLabs, s.codeRevoke))
	m.HandleFunc("GET /enrolment", s.staff(PermLabs, s.enrolmentPage))
	m.HandleFunc("POST /approvals", s.staff(PermLabs, s.approvalsPost))

	m.HandleFunc("GET /devices", s.staff(PermDevView, s.devicesPage))
	m.HandleFunc("GET /devices/{id}", s.staff(PermDevView, s.devicePage))
	m.HandleFunc("POST /devices/{id}", s.staff(PermDevEdit, s.deviceUpdate))
	m.HandleFunc("POST /devices/{id}/command", s.staff(PermCmdBasic, s.deviceCommand))
	m.HandleFunc("POST /devices/{id}/release", s.staff(PermDevEdit, s.deviceRelease))
	m.HandleFunc("POST /devices/{id}/parent", s.staff(PermDevEdit, s.parentLinkPost))
}

// ---------- Labs ----------

type labsData struct {
	Labs    []store.Lab
	Waiting map[int64]int
	Other   int // waiting with no lab
}

func (s *Server) labsPage(w http.ResponseWriter, r *http.Request, c *Ctx) {
	d := labsData{Waiting: map[int64]int{}}
	d.Labs, _ = s.St.Labs(c.Org.ID)
	ps, _ := s.St.Pairs(c.Org.ID)
	for _, p := range ps {
		if p.LabID == 0 {
			d.Other++
		}
		d.Waiting[p.LabID]++
	}
	s.render(w, 200, "labs", s.page(r, c, "nav.labs", "labs", d))
}

func (s *Server) labCreate(w http.ResponseWriter, r *http.Request, c *Ctx) {
	name := clean(r.FormValue("name"), 40)
	if name == "" {
		s.fail(w, r, c, http.StatusBadRequest, "err.required")
		return
	}
	lid, err := s.St.CreateLab(c.Org.ID, name, clean(r.FormValue("room"), 40))
	if s.notFound(w, r, c, err) {
		return
	}
	s.St.Audit(c.Org.ID, c.User.ID, "lab.create", name)
	done(w, r, "/labs/"+strconv.FormatInt(lid, 10), "created")
}

type devRow struct {
	store.Device
	Fleet  *integrations.FleetDevice
	Online bool
}

type labData struct {
	Lab     store.Lab
	Devices []devRow
	Codes   []store.EnrolCode
	Waiting []store.Pair
	New     *newCode
	Fleet   bool
	KeyFP   string
	CanEdit bool
	CanCmd  bool
	CanPow  bool
	LabMode labModeState
	CanRule bool
	History []store.DeviceEvent
}

type newCode struct {
	Code    string
	QR      string
	Uses    int
	Expires time.Time
}

func (s *Server) rows(r *http.Request, c *Ctx, devs []store.Device) ([]devRow, bool) {
	var fl map[string]integrations.FleetDevice
	connected := s.Fleet.Connected()
	if connected {
		fl, _ = s.Fleet.Devices(s.ctx(r), fleetSchool(c.Org))
	}
	now := s.Now()
	out := make([]devRow, 0, len(devs))
	for _, d := range devs {
		row := devRow{Device: d, Online: d.Online(now)}
		if f, ok := fl[d.HWID]; ok {
			f := f
			row.Fleet = &f
			if row.OSVersion == "" {
				row.OSVersion = f.OSVersion
			}
			if f.LastSeen.After(row.LastSeen) {
				row.LastSeen = f.LastSeen
			}
		}
		out = append(out, row)
	}
	return out, connected
}

func (s *Server) labLoad(w http.ResponseWriter, r *http.Request, c *Ctx) (labData, bool) {
	l, err := s.St.Lab(c.Org.ID, id(r, "id"))
	if s.notFound(w, r, c, err) {
		return labData{}, false
	}
	d := labData{Lab: l, KeyFP: auth.Fingerprint(s.Key.Public), CanEdit: Can(c.Role(), PermLabs),
		CanCmd: Can(c.Role(), PermCmdBasic) && s.teacherLab(c, l.ID), CanPow: Can(c.Role(), PermCmdPower),
		LabMode: s.labModeOf(c.Org.ID, "lab", l.ID), CanRule: Can(c.Role(), PermPolLab)}
	devs, _ := s.St.Devices(c.Org.ID, store.DeviceFilter{LabID: l.ID})
	d.Devices, d.Fleet = s.rows(r, c, devs)
	d.History, _ = s.St.LabEvents(c.Org.ID, d.Lab.ID, 50)
	if d.CanEdit {
		all, _ := s.St.EnrolCodes(c.Org.ID)
		for _, x := range all {
			if x.LabID == l.ID && x.Live(s.Now()) {
				d.Codes = append(d.Codes, x)
			}
		}
		ps, _ := s.St.Pairs(c.Org.ID)
		for _, p := range ps {
			if p.LabID == l.ID {
				d.Waiting = append(d.Waiting, p)
			}
		}
	}
	return d, true
}

func (s *Server) labPage(w http.ResponseWriter, r *http.Request, c *Ctx) {
	d, ok := s.labLoad(w, r, c)
	if !ok {
		return
	}
	s.render(w, 200, "lab", s.page(r, c, "nav.labs", "labs", d))
}

func (s *Server) labUpdate(w http.ResponseWriter, r *http.Request, c *Ctx) {
	l, err := s.St.Lab(c.Org.ID, id(r, "id"))
	if s.notFound(w, r, c, err) {
		return
	}
	l.Name = clean(r.FormValue("name"), 40)
	l.Room = clean(r.FormValue("room"), 40)
	l.RestoreOnReboot = r.FormValue("restore") == "1"
	l.Guest = r.FormValue("guest") == "1"
	if l.Name == "" {
		s.fail(w, r, c, http.StatusBadRequest, "err.required")
		return
	}
	if err := s.St.UpdateLab(l); s.notFound(w, r, c, err) {
		return
	}
	done(w, r, "/labs/"+r.PathValue("id"), "saved")
}

func (s *Server) labDelete(w http.ResponseWriter, r *http.Request, c *Ctx) {
	if r.FormValue("confirm") != "yes" {
		s.fail(w, r, c, http.StatusBadRequest, "err.confirmdelete")
		return
	}
	if err := s.St.DeleteLab(c.Org.ID, id(r, "id")); s.notFound(w, r, c, err) {
		return
	}
	done(w, r, "/labs", "deleted")
}

// codeCreate makes an enrolment code for a lab and shows it (with its QR
// code) once.
func (s *Server) codeCreate(w http.ResponseWriter, r *http.Request, c *Ctx) {
	d, ok := s.labLoad(w, r, c)
	if !ok {
		return
	}
	uses, _ := strconv.Atoi(r.FormValue("uses"))
	hours, _ := strconv.Atoi(r.FormValue("hours"))
	own := r.FormValue("ownership")
	if uses < 1 || uses > 500 || hours < 1 || hours > 24*14 || !validOwnership(own) {
		s.fail(w, r, c, http.StatusBadRequest, "err.code")
		return
	}
	code := auth.Code(8)
	exp := s.Now().Add(time.Duration(hours) * time.Hour)
	ec := store.EnrolCode{OrgID: c.Org.ID, LabID: d.Lab.ID, Kind: store.KindCode, Hint: code[6:], Ownership: own, MaxUses: uses, ExpiresAt: exp,
		Note: clean(r.FormValue("note"), 60)}
	if _, err := s.St.CreateEnrolCode(ec, codeHash(code), c.User.ID); s.notFound(w, r, c, err) {
		return
	}
	s.St.Audit(c.Org.ID, c.User.ID, "code.create", d.Lab.Name, uses, hours)
	d, _ = s.labLoad(w, r, c)
	g := auth.GroupCode(code)
	d.New = &newCode{Code: g, QR: s.baseURL(r) + "/enrol?code=" + g, Uses: uses, Expires: exp}
	p := s.page(r, c, "nav.labs", "labs", d)
	p.Flash = "ok.code"
	s.render(w, 200, "lab", p)
}

func (s *Server) codeRevoke(w http.ResponseWriter, r *http.Request, c *Ctx) {
	ec, err := s.St.EnrolCode(c.Org.ID, id(r, "id"))
	if s.notFound(w, r, c, err) {
		return
	}
	s.St.RevokeEnrolCode(c.Org.ID, ec.ID)
	s.St.Audit(c.Org.ID, c.User.ID, "code.revoke", codeKindKey(ec), ec.Hint)
	to := "/enrolment"
	if ec.LabID != 0 && r.FormValue("back") == "lab" {
		to = "/labs/" + strconv.FormatInt(ec.LabID, 10)
	}
	done(w, r, to, "revoked")
}

// EnrolFile is an imaging or USB enrolment file (contracts: modes' file
// format plus lab_name, expires_at, school_key and signature).
type EnrolFile struct {
	Format         int    `json:"khoj_enrolment"`
	SchoolURL      string `json:"school_url"`
	SchoolName     string `json:"school_name"`
	LabName        string `json:"lab_name"`
	EnrolmentToken string `json:"enrolment_token"`
	Ownership      string `json:"ownership"`
	Language       string `json:"language"`
	AdminPINHash   string `json:"admin_pin_hash"`
	ExpiresAt      string `json:"expires_at"`
	SchoolKey      string `json:"school_key"`
	Signature      string `json:"signature"`
}

// SignedBytes are the bytes a file's signature covers.
func (f EnrolFile) SignedBytes() []byte {
	return []byte(f.SchoolURL + "\n" + f.EnrolmentToken + "\n" + f.Ownership + "\n" + f.ExpiresAt + "\n" + f.AdminPINHash + "\n")
}

// fileCreate makes an imaging token and downloads it as an enrolment
// file: school-enrolment.json (for /etc/khoj/ in a disk image) or
// khoj-enrol.json (for a USB stick). The token is in the file only.
func (s *Server) fileCreate(w http.ResponseWriter, r *http.Request, c *Ctx) {
	l, err := s.St.Lab(c.Org.ID, id(r, "id"))
	if s.notFound(w, r, c, err) {
		return
	}
	uses, _ := strconv.Atoi(r.FormValue("uses"))
	days, _ := strconv.Atoi(r.FormValue("days"))
	own, kind := r.FormValue("ownership"), r.FormValue("kind")
	if uses < 1 || uses > 2000 || days < 1 || days > 90 || !validOwnership(own) || (kind != "image" && kind != "usb") {
		s.fail(w, r, c, http.StatusBadRequest, "err.code")
		return
	}
	tok := auth.Token(32)
	exp := s.Now().Add(time.Duration(days) * 24 * time.Hour).UTC()
	ec := store.EnrolCode{OrgID: c.Org.ID, LabID: l.ID, Kind: store.KindToken, Hint: tok[len(tok)-4:], Ownership: own, MaxUses: uses,
		ExpiresAt: exp, Note: kind}
	if _, err := s.St.CreateEnrolCode(ec, tokenHash(tok), c.User.ID); s.notFound(w, r, c, err) {
		return
	}
	f := EnrolFile{Format: 1, SchoolURL: s.baseURL(r), SchoolName: c.Org.Name, LabName: l.Name, EnrolmentToken: tok, Ownership: own,
		Language: s.lang(r), AdminPINHash: s.St.AdminPIN(c.Org.ID), ExpiresAt: exp.Format(time.RFC3339), SchoolKey: s.Key.PublicB64()}
	f.Signature = s.Key.Sign(auth.DomainEnrolFile, f.SignedBytes())
	name := "school-enrolment.json"
	if kind == "usb" {
		name = "khoj-enrol.json"
	}
	s.St.Audit(c.Org.ID, c.User.ID, "token.create", l.Name, "@enrol.file."+kind, uses, days)
	b, _ := json.MarshalIndent(f, "", "  ")
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Content-Disposition", `attachment; filename="`+name+`"`)
	w.Header().Set("Cache-Control", "no-store")
	w.Write(append(b, '\n'))
}

const pairingWindow = 30 * time.Minute

func (s *Server) pairingPost(w http.ResponseWriter, r *http.Request, c *Ctx) {
	until := time.Time{}
	if r.FormValue("open") == "1" {
		until = s.Now().Add(pairingWindow)
	}
	if err := s.St.SetLabPairing(c.Org.ID, id(r, "id"), until); s.notFound(w, r, c, err) {
		return
	}
	flash := "pairingclosed"
	if !until.IsZero() {
		flash = "pairingopen"
	}
	done(w, r, "/labs/"+r.PathValue("id"), flash)
}

// ---------- Enrolment overview and approvals ----------

type enrolmentData struct {
	Codes   []store.EnrolCode
	Waiting []store.Pair
	Labs    []store.Lab
	Open    []store.Lab
	KeyFP   string
}

func (s *Server) enrolmentPage(w http.ResponseWriter, r *http.Request, c *Ctx) {
	d := enrolmentData{KeyFP: auth.Fingerprint(s.Key.Public)}
	d.Codes, _ = s.St.EnrolCodes(c.Org.ID)
	d.Waiting, _ = s.St.Pairs(c.Org.ID)
	d.Labs, _ = s.St.Labs(c.Org.ID)
	d.Open, _ = s.St.OpenPairingLabs(c.Org.ID)
	s.render(w, 200, "enrolment", s.page(r, c, "nav.enrolment", "enrolment", d))
}

// approvalsPost approves or denies waiting computers, one or many.
func (s *Server) approvalsPost(w http.ResponseWriter, r *http.Request, c *Ctx) {
	r.ParseForm()
	deny := r.FormValue("action") == "deny"
	lab := formID(r, "lab")
	n := 0
	for _, v := range r.Form["pair"] {
		pid, err := strconv.ParseInt(v, 10, 64)
		if err != nil {
			continue
		}
		if deny {
			if s.St.DenyPair(c.Org.ID, pid) == nil {
				n++
			}
			continue
		}
		p, err := s.St.Pair(c.Org.ID, pid)
		if err != nil {
			continue
		}
		l := lab
		if l == 0 {
			l = p.LabID
		}
		if !s.approve(w, r, c, pid, l, "") {
			return
		}
		n++
	}
	to := safeNext(r.FormValue("back"))
	if deny {
		done(w, r, to, "denied")
		return
	}
	if n == 0 {
		done(w, r, to, "none")
		return
	}
	done(w, r, to, "approved")
}

// ---------- Devices ----------

type devicesData struct {
	Devices []devRow
	Labs    []store.Lab
	Lab     int64
	Own     string
	Fleet   bool
}

func (s *Server) devicesPage(w http.ResponseWriter, r *http.Request, c *Ctx) {
	f := store.DeviceFilter{Ownership: r.URL.Query().Get("own")}
	if f.Ownership != "" && !validOwnership(f.Ownership) {
		f.Ownership = ""
	}
	lab, _ := strconv.ParseInt(r.URL.Query().Get("lab"), 10, 64)
	f.LabID = lab
	devs, _ := s.St.Devices(c.Org.ID, f)
	d := devicesData{Lab: lab, Own: f.Ownership}
	d.Devices, d.Fleet = s.rows(r, c, devs)
	d.Labs, _ = s.St.Labs(c.Org.ID)
	s.render(w, 200, "devices", s.page(r, c, "nav.devices", "devices", d))
}

type deviceData struct {
	Dev        devRow
	Labs       []store.Lab
	Students   []store.Student
	Commands   []store.Command
	Eff        Effective
	Fields     []fieldRow
	ParentLink string
	CanEdit    bool
	CanCmd     bool
	CanPow     bool
	LabMode    labModeState
	CanRule    bool
}

type fieldRow struct {
	Name   string
	Value  string
	Source string
	Level  string
}

func (s *Server) deviceLoad(w http.ResponseWriter, r *http.Request, c *Ctx) (deviceData, bool) {
	dev, err := s.St.Device(c.Org.ID, id(r, "id"))
	if s.notFound(w, r, c, err) {
		return deviceData{}, false
	}
	rows, _ := s.rows(r, c, []store.Device{dev})
	d := deviceData{Dev: rows[0], CanEdit: Can(c.Role(), PermDevEdit), CanCmd: Can(c.Role(), PermCmdBasic) && s.teacherLab(c, dev.LabID),
		CanPow: Can(c.Role(), PermCmdPower), LabMode: s.labModeOf(c.Org.ID, "device", dev.ID), CanRule: Can(c.Role(), PermPolDevice)}
	d.Commands, _ = s.St.Commands(c.Org.ID, dev.ID, 10)
	if e, err := s.effective(dev); err == nil {
		d.Eff = e
		d.Fields = s.fieldRows(r, e)
	}
	if d.CanEdit {
		d.Labs, _ = s.St.Labs(c.Org.ID)
		if dev.Ownership == store.OwnIssued {
			cls, _ := s.St.Classes(c.Org.ID, 0)
			for _, cl := range cls {
				sts, _ := s.St.Students(c.Org.ID, cl.ID)
				d.Students = append(d.Students, sts...)
			}
		}
	}
	return d, true
}

func (s *Server) devicePage(w http.ResponseWriter, r *http.Request, c *Ctx) {
	d, ok := s.deviceLoad(w, r, c)
	if !ok {
		return
	}
	s.render(w, 200, "device", s.page(r, c, "nav.devices", "devices", d))
}

func (s *Server) deviceUpdate(w http.ResponseWriter, r *http.Request, c *Ctx) {
	dev, err := s.St.Device(c.Org.ID, id(r, "id"))
	if s.notFound(w, r, c, err) {
		return
	}
	name := clean(r.FormValue("name"), 64)
	if !validName(name) {
		s.fail(w, r, c, http.StatusBadRequest, "err.required")
		return
	}
	st := formID(r, "student")
	if dev.Ownership != store.OwnIssued {
		st = 0
	}
	if err := s.St.UpdateDevice(c.Org.ID, dev.ID, name, formID(r, "lab"), st); s.notFound(w, r, c, err) {
		return
	}
	if h, ok := map[string]int{"lab": -1, "off": 0, "on": 1}[r.FormValue("health")]; ok && h != dev.Health {
		s.St.SetDeviceHealth(c.Org.ID, dev.ID, h)
		s.St.Audit(c.Org.ID, c.User.ID, "device.health", dev.Name, map[string]string{"lab": "@health.aslab", "on": "@on", "off": "@off"}[r.FormValue("health")])
	}
	done(w, r, "/devices/"+r.PathValue("id"), "saved")
}

func (s *Server) deviceRelease(w http.ResponseWriter, r *http.Request, c *Ctx) {
	if r.FormValue("confirm") != "yes" {
		s.fail(w, r, c, http.StatusBadRequest, "err.confirmdelete")
		return
	}
	dev, err := s.St.Device(c.Org.ID, id(r, "id"))
	if s.notFound(w, r, c, err) {
		return
	}
	s.St.ReleaseDevice(c.Org.ID, dev.ID)
	s.St.Audit(c.Org.ID, c.User.ID, "device.release", dev.Name)
	done(w, r, "/devices", "released")
}

// parentLinkPost makes a new parent link for a take-home computer (the
// old one stops working) and shows it once, with a QR code to print.
func (s *Server) parentLinkPost(w http.ResponseWriter, r *http.Request, c *Ctx) {
	d, ok := s.deviceLoad(w, r, c)
	if !ok {
		return
	}
	if d.Dev.Ownership != store.OwnIssued {
		s.fail(w, r, c, http.StatusBadRequest, "err.notissued")
		return
	}
	tok := auth.Token(18)
	if err := s.St.SetParentLink(c.Org.ID, d.Dev.ID, parentHash(tok)); s.notFound(w, r, c, err) {
		return
	}
	s.St.Audit(c.Org.ID, c.User.ID, "device.parentlink", d.Dev.Name)
	d.ParentLink = s.baseURL(r) + "/parent/" + tok
	p := s.page(r, c, "nav.devices", "devices", d)
	p.Flash = "ok.parentlink"
	s.render(w, 200, "device", p)
}

// commandArgs reads and checks a command form.
func commandArgs(r *http.Request) (string, CommandArgs, bool) {
	typ := r.FormValue("type")
	var a CommandArgs
	switch typ {
	case "lock", "unlock", "resume_internet":
	case "add_time":
		a.Minutes, _ = strconv.Atoi(r.FormValue("minutes"))
		if a.Minutes != 15 && a.Minutes != 30 && a.Minutes != 60 {
			return "", a, false
		}
	case "pause_internet":
		a.Minutes, _ = strconv.Atoi(r.FormValue("minutes"))
		if a.Minutes == 0 {
			a.Minutes = 40
		}
		if a.Minutes < 1 || a.Minutes > 240 {
			return "", a, false
		}
	case "message":
		a.Text = strings.TrimSpace(r.FormValue("text"))
		a.Seconds, _ = strconv.Atoi(r.FormValue("seconds"))
		if a.Seconds == 0 {
			a.Seconds = 60
		}
		if n := utf8.RuneCountInString(a.Text); n < 1 || n > 280 || a.Seconds < 5 || a.Seconds > 600 {
			return "", a, false
		}
	case "restart":
		a.DelaySeconds, _ = strconv.Atoi(r.FormValue("delay"))
		if a.DelaySeconds == 0 {
			a.DelaySeconds = 60
		}
		if a.DelaySeconds < 60 || a.DelaySeconds > 600 {
			return "", a, false
		}
	default:
		return "", a, false
	}
	return typ, a, true
}

func powerCommand(typ string) bool {
	return typ == "restart" || typ == "pause_internet" || typ == "resume_internet"
}

func (s *Server) command(w http.ResponseWriter, r *http.Request, c *Ctx, devs []store.Device, labID int64, back string) {
	typ, args, ok := commandArgs(r)
	if !ok {
		s.fail(w, r, c, http.StatusBadRequest, "err.command")
		return
	}
	if (powerCommand(typ) && !Can(c.Role(), PermCmdPower)) || !s.teacherLab(c, labID) {
		s.fail(w, r, c, http.StatusNotFound, "err.notfound")
		return
	}
	if !s.cmdLim.Allow(strconv.FormatInt(c.User.ID, 10)) {
		s.fail(w, r, c, http.StatusTooManyRequests, "err.ratelimit")
		return
	}
	n, err := s.sendCommand(c, devs, typ, args)
	if s.notFound(w, r, c, err) {
		return
	}
	s.St.Audit(c.Org.ID, c.User.ID, "command", "@cmd."+typ, n)
	done(w, r, back, "sent")
}

func (s *Server) labCommand(w http.ResponseWriter, r *http.Request, c *Ctx) {
	l, err := s.St.Lab(c.Org.ID, id(r, "id"))
	if s.notFound(w, r, c, err) {
		return
	}
	devs, _ := s.St.Devices(c.Org.ID, store.DeviceFilter{LabID: l.ID})
	back := safeNext(r.FormValue("back"))
	if back == "/" {
		back = "/labs/" + r.PathValue("id")
	}
	s.command(w, r, c, devs, l.ID, back)
}

func (s *Server) deviceCommand(w http.ResponseWriter, r *http.Request, c *Ctx) {
	dev, err := s.St.Device(c.Org.ID, id(r, "id"))
	if s.notFound(w, r, c, err) {
		return
	}
	s.command(w, r, c, []store.Device{dev}, dev.LabID, "/devices/"+r.PathValue("id"))
}
