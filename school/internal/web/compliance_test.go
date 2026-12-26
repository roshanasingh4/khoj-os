// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package web

import (
	"bytes"
	"mime/multipart"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/roshanasingh4/khoj-os/school/internal/auth"
	"github.com/roshanasingh4/khoj-os/school/internal/store"
)

// uploadPhoto posts a small JPEG as the student's photo.
func (b *browser) uploadPhoto(student int64) int {
	b.e.t.Helper()
	b.get("/students/" + itoa(student)) // for the CSRF token
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	mw.WriteField("csrf", b.csrf)
	fw, _ := mw.CreateFormFile("photo", "asha.jpg")
	fw.Write(append([]byte("\xff\xd8\xff\xe0\x00\x10JFIF\x00"), bytes.Repeat([]byte{0}, 200)...))
	mw.Close()
	req, _ := http.NewRequest("POST", b.e.ts.URL+"/students/"+itoa(student)+"/photo", &buf)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	code, _, _ := b.do(req)
	return code
}

// K1: student photos are off until a school admin turns them on, naming
// them in the notice to parents; turning them off deletes them.
func TestPhotosOffByDefault(t *testing.T) {
	e := newEnv(t)
	f := e.fixture("North School")
	teacher := e.browser()
	teacher.login(f.emails["teacher"])
	if _, body := teacher.get("/students/" + itoa(f.student)); !strings.Contains(body, "Student photos are off for this school") {
		t.Fatal("the student page offers photos while they are off")
	}
	if code := teacher.uploadPhoto(f.student); code != http.StatusForbidden {
		t.Fatalf("photo while off: %d", code)
	}
	if _, _, err := e.st.StudentPhoto(f.org, f.student); err == nil {
		t.Fatal("photo stored while off")
	}
	// Only a school admin, and only with the notice ticked.
	if code, _ := teacher.post("/school/photos", url.Values{"photos": {"on"}, "notice": {"1"}}); code != 404 {
		t.Fatalf("a teacher turned photos on: %d", code)
	}
	head := e.browser()
	head.login(f.emails["head"])
	if code, _ := head.post("/school/photos", url.Values{"photos": {"on"}, "notice": {"1"}}); code != 404 {
		t.Fatalf("the head teacher turned photos on: %d", code)
	}
	admin := e.browser()
	admin.login(f.emails["admin"])
	if _, body := admin.get("/school"); !strings.Contains(body, "Our notice to parents or lawful guardians says a small photo of each student is kept") {
		t.Fatal("the setting does not name the photos in the notice to parents")
	}
	if code, _ := admin.post("/school/photos", url.Values{"photos": {"on"}}); code != 400 {
		t.Fatalf("on without the notice: %d", code)
	}
	if code, _ := admin.post("/school/photos", url.Values{"photos": {"on"}, "notice": {"1"}}); code != 303 {
		t.Fatalf("on: %d", code)
	}
	if code := teacher.uploadPhoto(f.student); code != http.StatusSeeOther {
		t.Fatalf("photo while on: %d", code)
	}
	roster := func() []any {
		t.Helper()
		s, out, _ := e.api("GET", "config", f.token, nil)
		if s != 200 {
			t.Fatalf("config: %d", s)
		}
		return out["roster"].([]any)
	}
	if r := roster(); len(r) != 1 || r[0].(map[string]any)["photo"] == nil {
		t.Fatalf("photo not sent while on: %v", r)
	}
	// Off deletes every photo, on the server and in the next config.
	if code, _ := admin.post("/school/photos", url.Values{"photos": {"off"}}); code != 303 {
		t.Fatalf("off: %d", code)
	}
	if _, _, err := e.st.StudentPhoto(f.org, f.student); err == nil {
		t.Fatal("photo kept after photos were turned off")
	}
	if r := roster(); len(r) != 1 || r[0].(map[string]any)["photo"] != nil {
		t.Fatalf("photo still sent: %v", r)
	}
}

// K2: a lab computer holds a class's roster only while the class is booked
// into its lab; when the booking ends, the next config drops it.
func TestRosterOnlyDuringBooking(t *testing.T) {
	e := newEnv(t)
	f := e.fixture("North School")
	roster := func() ([]any, string) {
		t.Helper()
		s, out, _ := e.api("GET", "config", f.token, nil)
		if s != 200 {
			t.Fatalf("config: %d", s)
		}
		v, _ := out["valid_until"].(string)
		return out["roster"].([]any), v
	}
	// Wednesday 09:30: period 3, 7 B is booked into Lab 1.
	r, until := roster()
	if len(r) != 1 || r[0].(map[string]any)["name"] != "Asha Kumari" {
		t.Fatalf("in the booking: %v", r)
	}
	// The computer is told to fetch again when the period ends (10:00 IST).
	if want := time.Date(2026, 12, 23, 10, 0, 0, 0, ist).UTC().Format(time.RFC3339); until != want {
		t.Fatalf("valid_until %q, want %q", until, want)
	}
	// 10:00: the booking has ended, and with it the names.
	e.clock.Set(wed0930.Add(30 * time.Minute))
	if r, _ := roster(); len(r) != 0 {
		t.Fatalf("roster after the booking: %v", r)
	}
	// Before the period, and on a day the class is not booked: none either.
	e.clock.Set(wed0930.Add(-time.Hour))
	if r, _ := roster(); len(r) != 0 {
		t.Fatalf("roster before the booking: %v", r)
	}
	e.clock.Set(wed0930.AddDate(0, 0, 1))
	if r, _ := roster(); len(r) != 0 {
		t.Fatalf("roster on Thursday: %v", r)
	}
	// A take-home computer keeps its own student at any time, and only them.
	e.clock.Set(wed0930.Add(5 * time.Hour))
	tok := auth.Token(24)
	home, err := e.st.EnrolDevice(f.org, 0, "hw-take-home-9", "Take-home 9", store.OwnIssued, auth.HashToken(tok))
	if err != nil {
		t.Fatal(err)
	}
	e.st.UpdateDevice(f.org, home, "Take-home 9", 0, f.student)
	s, out, _ := e.api("GET", "config", tok, nil)
	if s != 200 {
		t.Fatalf("take-home config: %d", s)
	}
	if hr := out["roster"].([]any); len(hr) != 1 || hr[0].(map[string]any)["name"] != "Asha Kumari" {
		t.Fatalf("take-home roster: %v", hr)
	}
}
