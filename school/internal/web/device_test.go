// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package web

import (
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/roshanasingh4/khoj-os/school/internal/auth"
	"github.com/roshanasingh4/khoj-os/school/internal/sim"
	"github.com/roshanasingh4/khoj-os/school/internal/store"
)

func TestEnrolCodes(t *testing.T) {
	e := newEnv(t)
	org, _ := e.school("North School")
	lab, _ := e.st.CreateLab(org, "Lab 1", "")
	one := e.code(org, lab, 1, time.Hour)
	// Codes are typed: lower case, spaces and no dash all work.
	typed := strings.ToLower(strings.ReplaceAll(one, "-", " "))
	if s, out, _ := e.api("POST", "enrol", "", map[string]string{"code": typed, "device_id": "hw-aaaaaaaa", "device_name": "PC 1"}); s != 201 ||
		out["ownership"] != "school_lab" || out["school"].(map[string]any)["name"] != "North School" || out["school_key"] == "" {
		t.Fatalf("enrol: %d %v", s, out)
	}
	// Single use.
	if s, out, _ := e.api("POST", "enrol", "", map[string]string{"code": one, "device_id": "hw-bbbbbbbb", "device_name": "PC 2"}); s != 404 || out["error"] != "code_invalid" {
		t.Fatalf("second use: %d %v", s, out)
	}
	// Multi-use up to its count.
	three := e.code(org, lab, 3, time.Hour)
	for i, hw := range []string{"hw-c0000001", "hw-c0000002", "hw-c0000003", "hw-c0000004"} {
		s, _, _ := e.api("POST", "enrol", "", map[string]string{"code": three, "device_id": hw, "device_name": "PC"})
		if (i < 3 && s != 201) || (i == 3 && s != 404) {
			t.Fatalf("use %d: %d", i+1, s)
		}
	}
	// Ended and revoked codes.
	ended := e.code(org, lab, 5, time.Minute)
	e.clock.Add(2 * time.Minute)
	if s, _, _ := e.api("POST", "enrol", "", map[string]string{"code": ended, "device_id": "hw-dddddddd", "device_name": "PC"}); s != 404 {
		t.Fatalf("ended code: %d", s)
	}
	rev := e.code(org, lab, 5, time.Hour)
	codes, _ := e.st.EnrolCodes(org)
	e.st.RevokeEnrolCode(org, codes[0].ID)
	if s, _, _ := e.api("POST", "enrol", "", map[string]string{"code": rev, "device_id": "hw-eeeeeeee", "device_name": "PC"}); s != 404 {
		t.Fatalf("revoked code: %d", s)
	}
	// Bad requests.
	for _, body := range []map[string]string{
		{"code": three, "device_id": "x", "device_name": "PC"},
		{"code": three, "device_id": "hw-ffffffff", "device_name": ""},
		{"code": three, "token": "also", "device_id": "hw-ffffffff", "device_name": "PC"},
	} {
		if s, _, _ := e.api("POST", "enrol", "", body); s != 400 {
			t.Errorf("bad request %v: %d", body, s)
		}
	}
	// Twenty wrong codes from one address block it.
	for i := 0; i < 20; i++ {
		e.api("POST", "enrol", "", map[string]string{"code": "ZZZZ-ZZZZ", "device_id": "hw-gggggggg", "device_name": "PC"})
	}
	good := e.code(org, lab, 1, time.Hour)
	if s, _, _ := e.api("POST", "enrol", "", map[string]string{"code": good, "device_id": "hw-gggggggg", "device_name": "PC"}); s != http.StatusTooManyRequests {
		t.Fatalf("after 20 wrong codes: %d", s)
	}
}

func TestEnrolFileAndRelease(t *testing.T) {
	e := newEnv(t)
	f := e.fixture("North School")
	admin := e.browser()
	admin.login(f.emails["admin"])
	admin.post("/school/pin", url.Values{"pin": {"4826"}, "confirm": {"4826"}})
	form := url.Values{"uses": {"2"}, "days": {"7"}, "ownership": {"school_lab"}, "kind": {"usb"}, "csrf": {admin.csrf}}
	req, _ := http.NewRequest("POST", e.ts.URL+"/labs/"+itoa(f.lab)+"/file", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := admin.c.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	file, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != 200 || !strings.Contains(resp.Header.Get("Content-Disposition"), "khoj-enrol.json") {
		t.Fatalf("file: %d %s", resp.StatusCode, resp.Header.Get("Content-Disposition"))
	}
	var ef EnrolFile
	if err := json.Unmarshal(file, &ef); err != nil || ef.Format != 1 || ef.LabName != "Lab 1" || !strings.HasPrefix(ef.AdminPINHash, "pbkdf2-sha256$") {
		t.Fatalf("file: %v %+v", err, ef)
	}
	// The signature covers the token: a changed file fails.
	key, _ := base64.StdEncoding.DecodeString(ef.SchoolKey)
	if !auth.VerifySig(ed25519.PublicKey(key), auth.DomainEnrolFile, ef.SignedBytes(), ef.Signature) {
		t.Fatal("signature does not verify")
	}
	bad := ef
	bad.Ownership = "school_issued"
	if auth.VerifySig(ed25519.PublicKey(key), auth.DomainEnrolFile, bad.SignedBytes(), bad.Signature) {
		t.Fatal("a changed file verifies")
	}
	// A computer enrols from it (twice allowed, then no more).
	ctx := context.Background()
	d := &sim.Device{Base: e.ts.URL, ID: "hw-usb-0001", Name: "USB PC"}
	if err := d.EnrolFile(ctx, file); err != nil {
		t.Fatal(err)
	}
	d2 := &sim.Device{Base: e.ts.URL, ID: "hw-usb-0002", Name: "USB PC 2"}
	if err := d2.EnrolFile(ctx, file); err != nil {
		t.Fatal(err)
	}
	if err := (&sim.Device{Base: e.ts.URL, ID: "hw-usb-0003", Name: "USB PC 3"}).EnrolFile(ctx, file); err == nil {
		t.Fatal("third use worked")
	}
	if dev := e.deviceByHW(f.org, "hw-usb-0001"); dev.LabID != f.lab {
		t.Fatalf("lab: %d", dev.LabID)
	}
	// Releasing it: the next call gets 410.
	dev := e.deviceByHW(f.org, "hw-usb-0001")
	if code, _ := admin.post("/devices/"+itoa(dev.ID)+"/release", url.Values{"confirm": {"yes"}}); code != 303 {
		t.Fatalf("release: %d", code)
	}
	if _, err := d.FetchConfig(ctx); err == nil || err.(*sim.Error).Status != http.StatusGone {
		t.Fatalf("released: %v", err)
	}
	// The 410 is signed with the school key, like config replies.
	req410, _ := http.NewRequest("GET", e.ts.URL+"/api/school/v1/devices/config", nil)
	req410.Header.Set("Authorization", "Bearer "+d.Token)
	resp410, err := http.DefaultClient.Do(req410)
	if err != nil {
		t.Fatal(err)
	}
	body410, _ := io.ReadAll(resp410.Body)
	resp410.Body.Close()
	if resp410.StatusCode != http.StatusGone || !auth.VerifySig(ed25519.PublicKey(key), auth.DomainConfig, body410, resp410.Header.Get("X-Khoj-Signature")) {
		t.Fatalf("410 not signed: %d %q", resp410.StatusCode, resp410.Header.Get("X-Khoj-Signature"))
	}
	// The computer leaving by itself.
	if s, _, _ := e.api("POST", "unenrol", f.token, map[string]string{}); s != 204 {
		t.Fatalf("unenrol: %d", s)
	}
	if s, _, _ := e.api("GET", "config", f.token, nil); s != http.StatusUnauthorized && s != http.StatusGone {
		t.Fatalf("after unenrol: %d", s)
	}
	if s, _, _ := e.api("GET", "config", "not-a-token", nil); s != http.StatusUnauthorized {
		t.Fatalf("bad token: %d", s)
	}
}

func TestPairing(t *testing.T) {
	e := newEnv(t)
	f := e.fixture("North School")
	ctx := context.Background()
	admin := e.browser()
	admin.login(f.emails["lab"])

	// LAN: refused until a lab opens pairing.
	lan := &sim.Device{Base: e.ts.URL, ID: "hw-lan-0001", Name: "LAN PC 1"}
	if _, err := lan.PairStart(ctx, "lan"); err == nil || err.(*sim.Error).Code != "not_open" {
		t.Fatalf("closed: %v", err)
	}
	if code, _ := admin.post("/labs/"+itoa(f.lab)+"/pairing", url.Values{"open": {"1"}}); code != 303 {
		t.Fatalf("open pairing: %d", code)
	}
	var lans []*sim.Device
	var pairs []sim.Pair
	for i := 1; i <= 3; i++ {
		d := &sim.Device{Base: e.ts.URL, ID: "hw-lan-000" + itoa(int64(i)), Name: "LAN PC " + itoa(int64(i))}
		p, err := d.PairStart(ctx, "lan")
		if err != nil || p.Lab != "Lab 1" || len(p.Match) != 6 {
			t.Fatalf("pair start: %v %+v", err, p)
		}
		lans, pairs = append(lans, d), append(pairs, p)
	}
	// "3 computers waiting to join".
	if _, body := admin.get("/labs/" + itoa(f.lab)); !strings.Contains(body, "3 computers waiting to join") {
		t.Fatal("waiting list missing on the lab page")
	}
	waiting, _ := e.st.Pairs(f.org)
	form := url.Values{"action": {"approve"}, "back": {"/enrolment"}}
	for _, w := range waiting[:2] {
		form.Add("pair", itoa(w.ID))
	}
	if code, loc := admin.post("/approvals", form); code != 303 || !strings.Contains(loc, "ok=approved") {
		t.Fatalf("approve: %d %s", code, loc)
	}
	admin.post("/approvals", url.Values{"action": {"deny"}, "pair": {itoa(waiting[2].ID)}, "back": {"/enrolment"}})
	got := map[string]string{}
	for i, d := range lans {
		st, err := d.PairWait(ctx, pairs[i])
		if err != nil {
			t.Fatal(err)
		}
		got[d.ID] = st
	}
	approved := 0
	for _, st := range got {
		if st == "approved" {
			approved++
		}
	}
	if approved != 2 || len(got) != 3 {
		t.Fatalf("states: %v", got)
	}
	// The token is handed over once.
	if s, out, _ := e.api("GET", "pair/status?t="+pairs[0].Token, "", nil); s != 200 || out["state"] != "expired" {
		t.Fatalf("second collect: %d %v", s, out)
	}

	// QR: the staff member scans the computer's code and approves it.
	qr := &sim.Device{Base: e.ts.URL, ID: "hw-qr-00001", Name: "QR PC"}
	p, err := qr.PairStart(ctx, "qr")
	if err != nil {
		t.Fatal(err)
	}
	u, _ := url.Parse(p.QRURL)
	if code, body := admin.get(u.RequestURI()); code != 200 || !strings.Contains(body, p.Match) {
		t.Fatalf("pair page: %d", code)
	}
	if code, _ := admin.post("/pair", url.Values{"c": {u.Query().Get("c")}, "lab": {itoa(f.lab)}, "ownership": {"school_lab"}, "action": {"approve"}}); code != 303 {
		t.Fatalf("approve QR: %d", code)
	}
	if st, err := qr.PairWait(ctx, p); err != nil || st != "approved" {
		t.Fatalf("QR: %s %v", st, err)
	}
	if _, err := qr.FetchConfig(ctx); err != nil {
		t.Fatal(err)
	}
	// Another school cannot see or approve it now.
	other := e.fixture("South School")
	ob := e.browser()
	ob.login(other.emails["admin"])
	if code, _ := ob.get(u.RequestURI()); code != 404 {
		t.Fatalf("other school sees the request: %d", code)
	}
}

func TestConfigCascade(t *testing.T) {
	e := newEnv(t)
	f := e.fixture("North School")
	admin := e.browser()
	admin.login(f.emails["admin"])
	save := func(path string, form url.Values) {
		t.Helper()
		if code, loc := admin.post(path, form); code != 303 {
			t.Fatalf("%s: %d %s", path, code, loc)
		}
	}
	// School: safe search and a blocked site. Lab: lab mode and fewer apps.
	// Class, in period 3: listed sites only. Device: install allowed.
	save("/rules/school/0", url.Values{"set_safe_search": {"1"}, "safe_search": {"1"}, "set_blocked_sites": {"1"}, "blocked_sites": {"games.example.com"}})
	save("/rules/lab/"+itoa(f.lab), url.Values{"set_lab_mode": {"1"}, "lab_mode": {"1"}, "set_allowed_apps": {"1"}, "app": {"khoj-books", "khoj-coding"}})
	save("/rules/class/"+itoa(f.class), url.Values{"period": {itoa(f.period)}, "set_allowed_sites_only": {"1"}, "allowed_sites_only": {"1"},
		"set_allowed_sites": {"1"}, "allowed_sites": {"ncert.nic.in"}, "set_app_rules": {"1"}, "applimit_khoj-coding": {"30"}})
	save("/rules/device/"+itoa(f.device), url.Values{"set_install_allowed": {"1"}, "install_allowed": {"1"}})
	// A bad rule is refused with a message.
	if code, _ := admin.post("/rules/lab/"+itoa(f.lab), url.Values{"set_run_hours": {"1"}, "hours_days_0": {"mon"}, "hours_start_0": {"9am"}, "hours_end_0": {"10:00"}}); code != 400 {
		t.Fatalf("bad rule: %d", code)
	}

	pol := func() (map[string]any, http.Header) {
		t.Helper()
		s, out, h := e.api("GET", "config", f.token, nil)
		if s != 200 {
			t.Fatalf("config: %d", s)
		}
		return out["policy"].(map[string]any), h
	}
	// Wednesday 09:30: period 3, the class is in the lab.
	p, h := pol()
	if p["safe_search"] != true || p["lab_mode"] != true || p["install_allowed"] != true || p["allowed_sites_only"] != true {
		t.Fatalf("in period: %v", p)
	}
	apps := p["allowed_apps"].([]any)
	if len(apps) != 3 { // books, coding and the browser, always
		t.Fatalf("apps: %v", apps)
	}
	if ar := p["app_rules"].(map[string]any)["khoj-coding"].(map[string]any); ar["daily_limit_minutes"] != float64(30) {
		t.Fatalf("app rule: %v", ar)
	}
	if cc := h.Get("Cache-Control"); !strings.Contains(cc, "max-age=300") {
		t.Fatalf("max-age: %s", cc)
	}
	// The reply is signed with the school key.
	{
		req, _ := http.NewRequest("GET", e.ts.URL+"/api/school/v1/devices/config", nil)
		req.Header.Set("Authorization", "Bearer "+f.token)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		b, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if !auth.VerifySig(e.srv.Key.Public, auth.DomainConfig, b, resp.Header.Get("X-Khoj-Signature")) {
			t.Fatal("config reply not signed")
		}
	}
	// Lab mode switch: the lab's page sets lab_mode and lab_my_work in its always-on rule.
	if code, _ := admin.post("/labs/"+itoa(f.lab)+"/labmode", url.Values{"mode": {"off"}, "my_work": {"usb"}}); code != 303 {
		t.Fatalf("lab mode switch: %d", code)
	}
	if p, _ := pol(); p["lab_mode"] != false || p["lab_my_work"] != "usb" || len(p["allowed_apps"].([]any)) != 3 {
		t.Fatalf("lab mode off: %v", p)
	}
	admin.post("/devices/"+itoa(f.device)+"/labmode", url.Values{"mode": {"on"}, "my_work": {""}})
	if p, _ := pol(); p["lab_mode"] != true || p["lab_my_work"] != "usb" {
		t.Fatalf("lab mode on for the computer: %v", p)
	}
	admin.post("/devices/"+itoa(f.device)+"/labmode", url.Values{"mode": {""}, "my_work": {""}})
	admin.post("/labs/"+itoa(f.lab)+"/labmode", url.Values{"mode": {"on"}, "my_work": {""}})
	if code, _ := admin.post("/labs/"+itoa(f.lab)+"/labmode", url.Values{"mode": {"maybe"}}); code != 400 {
		t.Fatalf("bad lab mode: %d", code)
	}
	// ETag: unchanged config is 304.
	req, _ := http.NewRequest("GET", e.ts.URL+"/api/school/v1/devices/config", nil)
	req.Header.Set("Authorization", "Bearer "+f.token)
	req.Header.Set("If-None-Match", h.Get("ETag"))
	if resp, err := http.DefaultClient.Do(req); err != nil || resp.StatusCode != 304 {
		t.Fatalf("304: %v %v", err, resp.StatusCode)
	}
	// 10:05: the period has ended, the class rule no longer applies.
	e.clock.Set(wed0930.Add(35 * time.Minute))
	p, _ = pol()
	if p["allowed_sites_only"] != false || p["lab_mode"] != true || p["app_rules"] != nil {
		t.Fatalf("after period: %v", p)
	}
	// The device page shows each rule's source.
	if code, body := admin.get("/devices/" + itoa(f.device)); !strings.Contains(body, "Lab: Lab 1") || !strings.Contains(body, "Computer: PC 01") {
		i := strings.Index(body, "<tbody>")
		if i < 0 {
			i = 0
		}
		t.Fatalf("sources missing on the device page (%d): %.3000s", code, stripTags(body[i:]))
	}
	// Thursday 09:30 is period 3 again, but the class is booked on Wednesdays only.
	e.clock.Set(wed0930.AddDate(0, 0, 1))
	if p, _ = pol(); p["allowed_sites_only"] != false {
		t.Fatalf("Thursday: %v", p)
	}
	admin = e.browser() // the session ended after 12 hours
	admin.login(f.emails["admin"])
	// Updates: a lab in ring 2 waits until ring 2 opens; pause holds it.
	admin.post("/updates/labs/"+itoa(f.lab), url.Values{"channel": {"beta"}, "ring": {"2"}})
	admin.post("/updates/ring", url.Values{"ring": {"1"}})
	if p, _ = pol(); p["update_channel"] != "beta" || p["updates_paused"] != true {
		t.Fatalf("ring held: %v", p)
	}
	admin.post("/updates/ring", url.Values{"ring": {"2"}})
	if p, _ = pol(); p["updates_paused"] != false {
		t.Fatalf("ring open: %v", p)
	}
	// Daily health counts: off by default, on for the lab, off again for one computer.
	if p["health_reports"] != false {
		t.Fatalf("health counts on by default: %v", p)
	}
	admin.post("/updates/labs/"+itoa(f.lab), url.Values{"channel": {"beta"}, "ring": {"2"}, "health": {"1"}})
	if p, _ = pol(); p["health_reports"] != true {
		t.Fatalf("lab health counts: %v", p)
	}
	admin.post("/devices/"+itoa(f.device), url.Values{"name": {"PC 01"}, "lab": {itoa(f.lab)}, "health": {"off"}})
	if p, _ = pol(); p["health_reports"] != false {
		t.Fatalf("computer health counts: %v", p)
	}
	// Safety warnings never leave the computer (C13): a report with them is refused.
	today := wed0930.Format("2006-01-02")
	if s, _, _ := e.api("POST", "usage", f.token, map[string]any{"schema": 1, "days": []map[string]any{{"date": today, "minutes": 5, "safety_events": 2}}}); s != 400 {
		t.Fatalf("safety_events accepted: %d", s)
	}
	if s, _, _ := e.api("POST", "usage", f.token, map[string]any{"schema": 1, "days": []map[string]any{{"date": today, "minutes": 5, "safety_alerts": 1, "clock_changes": 1}}}); s != 200 {
		t.Fatalf("usage with a help alert: %d", s)
	}
	// "dev" from an older computer is read as canary.
	if s, _, _ := e.api("POST", "update-status", f.token, map[string]any{"schema": 1, "channel": "dev", "version": "2026.12.2", "state": "idle"}); s != 204 {
		t.Fatalf("dev channel: %d", s)
	}
	if dv := e.deviceByHW(f.org, "hw-northschool-01"); dv.Channel != "canary" {
		t.Fatalf("channel %q", dv.Channel)
	}
	// Exam switch: exam mode on, hub off.
	admin.post("/labs/"+itoa(f.lab)+"/exam", url.Values{"minutes": {"60"}, "sites": {"exam.example.org"}, "back": {"/exams"}})
	s, out, _ := e.api("GET", "config", f.token, nil)
	if s != 200 || out["exam"].(map[string]any)["active"] != true {
		t.Fatalf("exam: %v", out["exam"])
	}
}

func TestRosterInConfig(t *testing.T) {
	e := newEnv(t)
	f := e.fixture("North School")
	b := e.browser()
	b.login(f.emails["teacher"])
	if code, body := b.post("/classes/"+itoa(f.class)+"/pins", nil); code != 200 || !strings.Contains(body, "Asha Kumari") {
		t.Fatalf("pins: %d", code)
	}
	if code, body := b.post("/classes/"+itoa(f.class)+"/cards", nil); code != 200 || !strings.Contains(body, "<svg") {
		t.Fatalf("cards: %d", code)
	}
	// During the class's period the lab computer has its roster, with hashes only.
	s, out, _ := e.api("GET", "config", f.token, nil)
	if s != 200 {
		t.Fatal(s)
	}
	roster := out["roster"].([]any)
	if len(roster) != 1 {
		t.Fatalf("roster: %v", roster)
	}
	r := roster[0].(map[string]any)
	if r["name"] != "Asha Kumari" || !strings.HasPrefix(r["pin_hash"].(string), "pbkdf2-sha256$") || len(r["card_hash"].(string)) != 64 {
		t.Fatalf("entry: %v", r)
	}
	// Students of a class not booked in this lab are never sent to it.
	for _, x := range roster {
		if x.(map[string]any)["name"] == "Ravi Meena" {
			t.Fatal("a class not booked in the lab is in its roster")
		}
	}
}

func TestCSVImport(t *testing.T) {
	e := newEnv(t)
	f := e.fixture("North School")
	b := e.browser()
	b.login(f.emails["teacher"])
	csv := "\ufeffRoll No,Name,Father's name,Phone\n1,Asha K.,X,999\n2,Ravi Meena,Y,888\n3,,Z,777\n4,Neha Kanwar,,\n"
	code, body := b.post("/classes/"+itoa(f.class)+"/import", url.Values{"csv": {csv}})
	if code != 200 || !strings.Contains(body, "2 added, 1 updated") || !strings.Contains(body, "row 4") {
		t.Fatalf("import: %d", code)
	}
	sts, _ := e.st.Students(f.org, f.class)
	if len(sts) != 3 || sts[0].Name != "Asha K." {
		t.Fatalf("students: %+v", sts)
	}
	// Only roll and name are kept: nothing else reaches the database.
	var n int
	e.st.DB.QueryRow(`SELECT COUNT(*) FROM students WHERE name LIKE '%999%' OR roll LIKE '%888%'`).Scan(&n)
	if n != 0 {
		t.Fatal("other columns stored")
	}
	// A spreadsheet formula in a name is defused in the export.
	e.st.AddStudent(f.org, f.class, "=HYPERLINK(1)", "9", "")
	req, _ := http.NewRequest("GET", e.ts.URL+"/classes/"+itoa(f.class)+"/roster.csv", nil)
	_, out, _ := b.do(req)
	if !strings.Contains(out, "'=HYPERLINK") {
		t.Fatalf("export: %q", out)
	}
}

func TestCommands(t *testing.T) {
	e := newEnv(t)
	f := e.fixture("North School")
	ctx := context.Background()
	d := &sim.Device{Base: e.ts.URL, ID: "hw-cmd-0001", Name: "Cmd PC"}
	if err := d.EnrolCode(ctx, e.code(f.org, f.lab, 1, time.Hour)); err != nil {
		t.Fatal(err)
	}
	teacher := e.browser()
	teacher.login(f.emails["teacher"])
	// A long poll wakes as soon as a command is sent.
	done := make(chan int, 1)
	go func() {
		n, _ := d.Poll(ctx, 20)
		done <- n
	}()
	time.Sleep(200 * time.Millisecond)
	if code, _ := teacher.post("/labs/"+itoa(f.lab)+"/command", url.Values{"type": {"lock"}, "back": {"/teach"}}); code != 303 {
		t.Fatalf("lock: %d", code)
	}
	select {
	case n := <-done:
		if n != 1 {
			t.Fatalf("commands: %d", n)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("long poll did not wake")
	}
	if !d.Snapshot().Locked {
		t.Fatal("not locked")
	}
	// A message with text, and an unlock that replaces a waiting lock.
	teacher.post("/labs/"+itoa(f.lab)+"/command", url.Values{"type": {"message"}, "text": {"Save your work: 5 minutes left"}, "seconds": {"30"}})
	teacher.post("/labs/"+itoa(f.lab)+"/command", url.Values{"type": {"lock"}})
	teacher.post("/labs/"+itoa(f.lab)+"/command", url.Values{"type": {"unlock"}})
	if _, err := d.Poll(ctx, 0); err != nil {
		t.Fatal(err)
	}
	snap := d.Snapshot()
	if snap.Locked || len(snap.Messages) != 1 || snap.Rejected != 0 || strings.Join(snap.Handled, ",") != "lock,message,unlock" {
		t.Fatalf("snapshot: %+v", snap)
	}
	// The device's state reached the dashboard.
	if dev := e.deviceByHW(f.org, "hw-cmd-0001"); dev.Locked {
		t.Fatal("state not stored")
	}
	// Ack twice: the first result is kept.
	cmds, _ := e.st.Commands(f.org, e.deviceByHW(f.org, "hw-cmd-0001").ID, 10)
	var doneUID string
	for _, c := range cmds {
		if c.State == "done" {
			doneUID = c.UID
		}
	}
	tok := d.Token
	s, out, _ := e.api("POST", "commands/"+doneUID+"/ack", tok, map[string]string{"result": "failed"})
	if s != 200 || out["result"] != "done" {
		t.Fatalf("second ack: %d %v", s, out)
	}
	// Another computer cannot ack it.
	if s, _, _ := e.api("POST", "commands/"+doneUID+"/ack", f.token, map[string]string{"result": "done"}); s != 404 {
		t.Fatalf("ack by another computer: %d", s)
	}
	// Bad commands are refused.
	for _, form := range []url.Values{{"type": {"format_disk"}}, {"type": {"message"}, "text": {""}}, {"type": {"add_time"}, "minutes": {"7"}}} {
		if code, _ := teacher.post("/labs/"+itoa(f.lab)+"/command", form); code != 400 {
			t.Errorf("%v: %d", form, code)
		}
	}
}

// TestEndToEnd: three simulated computers join a lab three different
// ways, follow its rules, act on commands and show up in the reports.
func TestEndToEnd(t *testing.T) {
	e := newEnv(t)
	f := e.fixture("North School")
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	admin := e.browser()
	admin.login(f.emails["admin"])

	// 1. A code from the lab page.
	_, body := admin.post("/labs/"+itoa(f.lab)+"/codes", url.Values{"uses": {"40"}, "hours": {"8"}, "ownership": {"school_lab"}})
	start := strings.Index(body, `class="bigcode" translate="no">`)
	if start < 0 {
		t.Fatal("no code shown")
	}
	code := body[start+len(`class="bigcode" translate="no">`):]
	code = code[:strings.Index(code, "<")]
	pc1 := &sim.Device{Base: e.ts.URL, ID: "hw-e2e-0001", Name: "E2E PC 1", Clock: e.clock.Now}
	if err := pc1.EnrolCode(ctx, code); err != nil {
		t.Fatal(err)
	}
	// 2. A disk image file.
	form := url.Values{"uses": {"10"}, "days": {"14"}, "ownership": {"school_lab"}, "kind": {"image"}, "csrf": {admin.csrf}}
	req, _ := http.NewRequest("POST", e.ts.URL+"/labs/"+itoa(f.lab)+"/file", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := admin.c.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	file, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	pc2 := &sim.Device{Base: e.ts.URL, ID: "hw-e2e-0002", Name: "E2E PC 2", Clock: e.clock.Now}
	if err := pc2.EnrolFile(ctx, file); err != nil {
		t.Fatal(err)
	}
	// 3. The school network, approved from the approvals queue.
	admin.post("/labs/"+itoa(f.lab)+"/pairing", url.Values{"open": {"1"}})
	pc3 := &sim.Device{Base: e.ts.URL, ID: "hw-e2e-0003", Name: "E2E PC 3", Clock: e.clock.Now}
	p, err := pc3.PairStart(ctx, "lan")
	if err != nil {
		t.Fatal(err)
	}
	waiting, _ := e.st.Pairs(f.org)
	admin.post("/approvals", url.Values{"action": {"approve"}, "pair": {itoa(waiting[0].ID)}, "back": {"/enrolment"}})
	if st, err := pc3.PairWait(ctx, p); err != nil || st != "approved" {
		t.Fatalf("pc3: %s %v", st, err)
	}
	pcs := []*sim.Device{pc1, pc2, pc3}

	// Lab rule: books only (and the browser).
	admin.post("/rules/lab/"+itoa(f.lab), url.Values{"set_allowed_apps": {"1"}, "app": {"khoj-books"}})
	for _, d := range pcs {
		if _, err := d.FetchConfig(ctx); err != nil {
			t.Fatal(err)
		}
		if err := d.Report(ctx, "2026.12.2"); err != nil {
			t.Fatal(err)
		}
		if apps := d.Policy()["allowed_apps"].([]any); len(apps) != 2 {
			t.Fatalf("%s apps: %v", d.Name, apps)
		}
	}
	// All three poll; the lab is locked and shown a message.
	errs := make(chan error, 3)
	for _, d := range pcs {
		go func() {
			deadline := time.Now().Add(15 * time.Second)
			for time.Now().Before(deadline) {
				if _, err := d.Poll(ctx, 3); err != nil {
					errs <- err
					return
				}
				if s := d.Snapshot(); s.Locked && len(s.Messages) == 1 {
					errs <- nil
					return
				}
			}
			errs <- context.DeadlineExceeded
		}()
	}
	time.Sleep(200 * time.Millisecond)
	admin.post("/labs/"+itoa(f.lab)+"/command", url.Values{"type": {"lock"}})
	admin.post("/labs/"+itoa(f.lab)+"/command", url.Values{"type": {"message"}, "text": {"Eyes on the board"}})
	for range pcs {
		if err := <-errs; err != nil {
			t.Fatal(err)
		}
	}
	// The dashboard shows them: 4 computers in the lab, the three locked.
	_, labPage := admin.get("/labs/" + itoa(f.lab))
	for _, d := range pcs {
		if !strings.Contains(labPage, d.Name) {
			t.Errorf("%s missing from the lab page", d.Name)
		}
	}
	devs, _ := e.st.Devices(f.org, store.DeviceFilter{LabID: f.lab})
	locked, reported := 0, 0
	for _, d := range devs {
		if d.Locked {
			locked++
		}
		if d.OSVersion == "2026.12.2" {
			reported++
		}
	}
	if len(devs) != 4 || locked != 3 || reported != 3 {
		t.Fatalf("devices %d, locked %d, reported %d", len(devs), locked, reported)
	}
	// Usage is in the report: 3 computers x 42 minutes today.
	req, _ = http.NewRequest("GET", e.ts.URL+"/reports/usage.csv", nil)
	_, csv, _ := admin.do(req)
	if !strings.Contains(csv, "2026-12-23,Lab 1,3,126,42") {
		t.Fatalf("usage report: %q", csv)
	}
	req, _ = http.NewRequest("GET", e.ts.URL+"/reports/health.pdf", nil)
	_, pdf, h := admin.do(req)
	if !strings.HasPrefix(pdf, "%PDF-") || h.Get("Content-Type") != "application/pdf" {
		t.Fatalf("health PDF: %q", h.Get("Content-Type"))
	}
}
