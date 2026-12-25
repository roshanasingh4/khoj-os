// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package server

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/roshanasingh4/khoj-os/dashboard/internal/auth"
	"github.com/roshanasingh4/khoj-os/dashboard/internal/policy"
	"github.com/roshanasingh4/khoj-os/dashboard/internal/store"
)

type commandOut struct {
	ID         string `json:"id"`
	Type       string `json:"type"`
	Minutes    int    `json:"minutes"`
	Warning    int    `json:"warning_seconds"`
	State      string `json:"state"`
	Error      string `json:"error"`
	ExpiresAt  string `json:"expires_at"`
	TTLSeconds int    `json:"ttl_seconds"`
}

type pollOut struct {
	Commands []commandOut `json:"commands"`
}

// guardianComputer links a computer for a signed-in guardian and returns
// the guardian's client, its CSRF token, the device id and token.
func (e *env) guardianComputer(email, osID string) (*http.Client, string, string, string) {
	e.t.Helper()
	g := e.user(email, store.RoleViewer)
	gid := e.group("Home "+email, g)
	c := e.client()
	e.login(c, email)
	id, tok := e.linkComputer(c, osID, gid)
	csrf := csrfOf(e.t, e.do(c, http.MethodGet, "/computers/"+id, "").body)
	return c, csrf, id, tok
}

func (e *env) command(c *http.Client, csrf, id, body string) resp {
	e.t.Helper()
	return e.do(c, http.MethodPost, "/api/devices/"+id+"/commands", body, "X-CSRF-Token", csrf)
}

func decodeJSON[T any](t *testing.T, r resp) T {
	t.Helper()
	var v T
	if err := json.Unmarshal([]byte(r.body), &v); err != nil {
		t.Fatalf("bad JSON %q: %v", r.body, err)
	}
	return v
}

func (e *env) poll(tok string, wait int) pollOut {
	e.t.Helper()
	r := e.do(nil, http.MethodPost, "/api/devices/commands/poll", fmt.Sprintf(`{"wait":%d}`, wait), bearer(tok)...)
	e.want(r, 200, "poll")
	return decodeJSON[pollOut](e.t, r)
}

func (e *env) ack(tok, id, body string) resp {
	e.t.Helper()
	return e.do(nil, http.MethodPost, "/api/devices/commands/"+id+"/ack", body, bearer(tok)...)
}

func TestCommandLongPoll(t *testing.T) {
	e := newEnv(t)
	c, csrf, id, tok := e.guardianComputer("g@example.com", "machine-0001")

	// The computer is waiting when the guardian taps "Lock now".
	got := make(chan pollOut, 1)
	errc := make(chan error, 1)
	go func() {
		req, _ := http.NewRequest(http.MethodPost, e.srv.URL+"/api/devices/commands/poll", strings.NewReader(`{"wait":20}`))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+tok)
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			errc <- err
			return
		}
		defer res.Body.Close()
		var p pollOut
		b, _ := io.ReadAll(res.Body)
		if err := json.Unmarshal(b, &p); err != nil {
			errc <- fmt.Errorf("%d %s", res.StatusCode, b)
			return
		}
		got <- p
	}()
	time.Sleep(300 * time.Millisecond)
	sent := time.Now()
	r := e.command(c, csrf, id, `{"type":"lock"}`)
	e.want(r, http.StatusCreated, "lock")
	cmd := decodeJSON[commandOut](t, r)
	if cmd.State != "pending" || len(cmd.ID) != 36 {
		t.Fatalf("new command %+v", cmd)
	}
	select {
	case p := <-got:
		if took := time.Since(sent); took > 2*time.Second {
			t.Errorf("the command took %v to arrive", took)
		}
		if len(p.Commands) != 1 || p.Commands[0].ID != cmd.ID || p.Commands[0].Type != "lock" || p.Commands[0].TTLSeconds != 600 {
			t.Fatalf("poll answer %+v", p)
		}
	case err := <-errc:
		t.Fatal(err)
	case <-time.After(5 * time.Second):
		t.Fatal("the waiting poll did not get the command")
	}

	// A poll with nothing waiting ends after its wait with no commands.
	e.want(e.ack(tok, cmd.ID, `{"result":"done","state":{"locked":true,"internet_paused":false}}`), 200, "ack")
	start := time.Now()
	if p := e.poll(tok, 1); len(p.Commands) != 0 {
		t.Fatalf("poll after ack %+v", p)
	}
	if took := time.Since(start); took < 900*time.Millisecond || took > 4*time.Second {
		t.Errorf("an empty 1-second poll took %v", took)
	}

	// Shutting down ends a waiting poll at once.
	done := make(chan struct{})
	go func() {
		req, _ := http.NewRequest(http.MethodPost, e.srv.URL+"/api/devices/commands/poll", strings.NewReader(`{"wait":25}`))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+tok)
		if res, err := http.DefaultClient.Do(req); err == nil {
			res.Body.Close()
		}
		close(done)
	}()
	time.Sleep(200 * time.Millisecond)
	e.app.API.Shutdown()
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("shutdown did not end the long-poll")
	}
}

func TestCommandDeliveryAndAck(t *testing.T) {
	e := newEnv(t)
	c, csrf, id, tok := e.guardianComputer("g@example.com", "machine-0001")

	r := e.command(c, csrf, id, `{"type":"add_time","minutes":30}`)
	e.want(r, http.StatusCreated, "add time")
	add := decodeJSON[commandOut](t, r)
	e.advance(time.Second)
	pause := decodeJSON[commandOut](t, e.command(c, csrf, id, `{"type":"pause_internet"}`))

	// Delivered oldest first, and again until acknowledged.
	for i := 0; i < 2; i++ {
		p := e.poll(tok, 0)
		if len(p.Commands) != 2 || p.Commands[0].ID != add.ID || p.Commands[0].Minutes != 30 || p.Commands[1].ID != pause.ID {
			t.Fatalf("poll %d: %+v", i, p)
		}
	}
	st := decodeJSON[commandOut](t, e.do(c, http.MethodGet, "/api/devices/"+id+"/commands/"+add.ID, ""))
	if st.State != "delivered" {
		t.Fatalf("state after delivery %q", st.State)
	}

	// The first acknowledgement is kept.
	r = e.ack(tok, add.ID, `{"result":"failed","error":"extend_limit"}`)
	e.want(r, 200, "ack add")
	r = e.ack(tok, add.ID, `{"result":"done"}`)
	e.want(r, 200, "ack again")
	if !strings.Contains(r.body, `"result":"failed"`) {
		t.Fatalf("a repeated ack changed the result: %s", r.body)
	}
	st = decodeJSON[commandOut](t, e.do(c, http.MethodGet, "/api/devices/"+id+"/commands/"+add.ID, ""))
	if st.State != "failed" || st.Error != "extend_limit" {
		t.Fatalf("status after failed ack %+v", st)
	}
	e.want(e.ack(tok, pause.ID, `{"result":"done","state":{"locked":false,"internet_paused":true,"now_allowed":true,"future":1}}`), 200, "ack pause")
	if p := e.poll(tok, 0); len(p.Commands) != 0 {
		t.Fatalf("acknowledged commands sent again: %+v", p)
	}

	// The guardian sees what the computer said.
	rem := e.do(c, http.MethodGet, "/api/devices/"+id+"/remote", "")
	e.want(rem, 200, "remote")
	var rb struct {
		Online         bool `json:"online"`
		Locked         bool `json:"locked"`
		InternetPaused bool `json:"internet_paused"`
	}
	_ = json.Unmarshal([]byte(rem.body), &rb)
	if !rb.Online || rb.Locked || !rb.InternetPaused {
		t.Fatalf("remote state %s", rem.body)
	}
	page := e.do(c, http.MethodGet, "/computers/"+id, "")
	if !strings.Contains(page.body, `class="child `) || !strings.Contains(page.body, "Internet paused") || !strings.Contains(page.body, "/do/resume") {
		t.Fatalf("the card does not show the state: %.400s", page.body)
	}
	e.advance(2 * time.Minute)
	if strings.Contains(e.do(c, http.MethodGet, "/api/devices/"+id+"/remote", "").body, `"online":true`) {
		t.Fatal("still online two minutes after the last poll")
	}

	// The same request id makes one command.
	body := `{"type":"lock","request_id":"6f1c1d3e-6a7b-4c1d-9e2f-0a1b2c3d4e5f"}`
	r1 := e.command(c, csrf, id, body)
	e.want(r1, http.StatusCreated, "first")
	r2 := e.command(c, csrf, id, body)
	e.want(r2, 200, "repeat")
	if decodeJSON[commandOut](t, r1).ID != decodeJSON[commandOut](t, r2).ID {
		t.Fatal("a repeated request id made a second command")
	}
	if p := e.poll(tok, 0); len(p.Commands) != 1 {
		t.Fatalf("poll after repeated request %+v", p)
	}

	// Acks need a known result.
	e.want(e.ack(tok, add.ID, `{"result":"maybe"}`), http.StatusBadRequest, "bad result")
	e.want(e.ack(tok, add.ID, `{"result":"done","extra":1}`), http.StatusBadRequest, "unknown field")
	e.want(e.ack(tok, "00000000-0000-4000-8000-000000000000", `{"result":"done"}`), http.StatusNotFound, "unknown id")
}

func TestCommandExpiry(t *testing.T) {
	e := newEnv(t)
	c, csrf, id, tok := e.guardianComputer("g@example.com", "machine-0001")
	cmd := decodeJSON[commandOut](t, e.command(c, csrf, id, `{"type":"lock"}`))

	e.advance(4 * time.Minute)
	p := e.poll(tok, 0)
	if len(p.Commands) != 1 || p.Commands[0].TTLSeconds != 360 {
		t.Fatalf("ttl after 4 minutes: %+v", p)
	}
	e.advance(6*time.Minute + time.Second)
	if p := e.poll(tok, 0); len(p.Commands) != 0 {
		t.Fatalf("an expired command was delivered: %+v", p)
	}
	st := decodeJSON[commandOut](t, e.do(c, http.MethodGet, "/api/devices/"+id+"/commands/"+cmd.ID, ""))
	if st.State != "expired" {
		t.Fatalf("state after expiry %q", st.State)
	}
	// A computer that got it too late says so.
	e.want(e.ack(tok, cmd.ID, `{"result":"expired"}`), 200, "ack expired")

	// Commands that were never picked up wait, then expire, unseen.
	never := decodeJSON[commandOut](t, e.command(c, csrf, id, `{"type":"unlock"}`))
	e.advance(10*time.Minute + time.Second)
	if p := e.poll(tok, 0); len(p.Commands) != 0 {
		t.Fatalf("delivered after expiry: %+v", p)
	}
	if st := decodeJSON[commandOut](t, e.do(c, http.MethodGet, "/api/devices/"+id+"/commands/"+never.ID, "")); st.State != "expired" {
		t.Fatalf("never delivered: %q", st.State)
	}
}

func TestCommandAuth(t *testing.T) {
	e := newEnv(t)
	c, csrf, id, tok := e.guardianComputer("g@example.com", "machine-0001")
	other, ocsrf, oid, otok := e.guardianComputer("other@example.com", "machine-0002")
	cmd := decodeJSON[commandOut](t, e.command(c, csrf, id, `{"type":"lock"}`))
	path := "/api/devices/" + id + "/commands"

	// Guardians: session, CSRF, same origin, membership.
	e.want(e.do(nil, http.MethodPost, path, `{"type":"lock"}`), http.StatusUnauthorized, "no session")
	e.want(e.do(c, http.MethodPost, path, `{"type":"lock"}`), http.StatusForbidden, "no CSRF")
	e.want(e.do(c, http.MethodPost, path, `{"type":"lock"}`, "X-CSRF-Token", "wrong"), http.StatusForbidden, "wrong CSRF")
	e.want(e.do(c, http.MethodPost, path, `{"type":"lock"}`, "X-CSRF-Token", csrf, "Sec-Fetch-Site", "cross-site"), http.StatusForbidden, "cross-site")
	e.want(e.command(other, ocsrf, id, `{"type":"lock"}`), http.StatusNotFound, "another family's computer")
	e.want(e.do(other, http.MethodGet, path+"/"+cmd.ID, ""), http.StatusNotFound, "another family's command")
	e.want(e.do(other, http.MethodGet, "/api/devices/"+id+"/remote", ""), http.StatusNotFound, "another family's state")
	e.want(e.do(nil, http.MethodGet, "/api/devices/"+id+"/remote", ""), http.StatusUnauthorized, "remote without session")
	// A command id is only found under its own computer.
	e.want(e.do(other, http.MethodGet, "/api/devices/"+oid+"/commands/"+cmd.ID, ""), http.StatusNotFound, "command under another computer")
	e.want(e.command(c, csrf, "00000000-0000-4000-8000-000000000000", `{"type":"lock"}`), http.StatusNotFound, "unknown computer")
	for name, body := range map[string]string{
		"unknown type":     `{"type":"shutdown"}`,
		"minutes on lock":  `{"type":"lock","minutes":15}`,
		"add 20":           `{"type":"add_time","minutes":20}`,
		"add without":      `{"type":"add_time"}`,
		"bad request id":   `{"type":"lock","request_id":"x"}`,
		"warning 30":       `{"type":"lock","warning_seconds":30}`,
		"warning on time":  `{"type":"add_time","minutes":15,"warning_seconds":60}`,
		"warning on pause": `{"type":"pause_internet","warning_seconds":60}`,
		"unknown field":    `{"type":"lock","why":"x"}`,
		"not JSON":         `lock`,
	} {
		e.want(e.command(c, csrf, id, body), http.StatusBadRequest, name)
	}

	// Devices: their own token, their own commands, Khoj OS only.
	e.want(e.ack(otok, cmd.ID, `{"result":"done"}`), http.StatusNotFound, "another computer's ack")
	if p := e.poll(otok, 0); len(p.Commands) != 0 {
		t.Fatalf("another computer got the command: %+v", p)
	}
	e.want(e.ack(tok, cmd.ID, `{"result":"done"}`), 200, "own ack")
	for _, hdr := range [][]string{nil, bearer(strings.Repeat("A", 43))} {
		e.want(e.do(nil, http.MethodPost, "/api/devices/commands/poll", `{"wait":0}`, hdr...), http.StatusUnauthorized, "poll without a token")
		e.want(e.do(nil, http.MethodPost, "/api/devices/commands/"+cmd.ID+"/ack", `{"result":"done"}`, hdr...), http.StatusUnauthorized, "ack without a token")
	}
	// A browser's device token is not a Khoj OS computer's.
	db, err := sql.Open("sqlite", e.dbp)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	btok := auth.NewToken()
	gid := e.group("Browsers")
	if _, err := db.Exec(`INSERT INTO devices(id, group_id, token_hash, nickname, device_name, platform, khoj_version, created_at)
		VALUES (?, ?, ?, 'Phone', 'phone', 'android', '1', ?)`, auth.NewUUID(), gid, auth.HashToken(btok), start.Unix()); err != nil {
		t.Fatal(err)
	}
	e.want(e.do(nil, http.MethodPost, "/api/devices/commands/poll", `{"wait":0}`, bearer(btok)...), http.StatusUnauthorized, "browser token")

	// Poll limits.
	e.want(e.do(nil, http.MethodPost, "/api/devices/commands/poll", `{"wait":26}`, bearer(tok)...), http.StatusBadRequest, "wait over 25")
	e.want(e.do(nil, http.MethodPost, "/api/devices/commands/poll", `{"wait":-1}`, bearer(tok)...), http.StatusBadRequest, "negative wait")
	e.want(e.do(nil, http.MethodGet, "/api/devices/commands/poll", "", bearer(tok)...), http.StatusMethodNotAllowed, "GET poll")

	// After unlinking, the token and commands are gone.
	e.want(e.form(c, "/computers/"+id+"/unlink", url.Values{"csrf": {csrf}, "confirm": {"yes"}}), http.StatusSeeOther, "unlink")
	e.want(e.do(nil, http.MethodPost, "/api/devices/commands/poll", `{"wait":0}`, bearer(tok)...), http.StatusUnauthorized, "poll after unlink")
}

func TestCommandRateLimits(t *testing.T) {
	e := newEnv(t)
	c, csrf, id, tok := e.guardianComputer("g@example.com", "machine-0001")
	for i := 0; i < 60; i++ {
		e.want(e.command(c, csrf, id, `{"type":"lock"}`), http.StatusCreated, "command")
	}
	e.want(e.command(c, csrf, id, `{"type":"lock"}`), http.StatusTooManyRequests, "61st command")
	for i := 0; i < 720; i++ {
		e.want(e.do(nil, http.MethodPost, "/api/devices/commands/poll", `{"wait":0}`, bearer(tok)...), 200, "poll")
	}
	e.want(e.do(nil, http.MethodPost, "/api/devices/commands/poll", `{"wait":0}`, bearer(tok)...), http.StatusTooManyRequests, "721st poll")
}

func TestCommandForm(t *testing.T) {
	e := newEnv(t)
	c, csrf, id, tok := e.guardianComputer("g@example.com", "machine-0001")
	r := e.form(c, "/computers/"+id+"/command", url.Values{"csrf": {csrf}, "type": {"add_time"}, "minutes": {"15"}})
	e.want(r, http.StatusSeeOther, "form command")
	p := e.poll(tok, 0)
	if len(p.Commands) != 1 || p.Commands[0].Type != "add_time" || p.Commands[0].Minutes != 15 {
		t.Fatalf("form command not delivered: %+v", p)
	}
	// The receipt: sent and waiting, then the computer's own answer.
	receipt := "/computers/" + id + "/sent/" + p.Commands[0].ID
	if loc := r.h.Get("Location"); loc != receipt {
		t.Fatalf("redirect to %q, want %q", loc, receipt)
	}
	page := e.do(c, http.MethodGet, receipt, "")
	for _, want := range []string{"Sent. Waiting for the computer", `http-equiv="refresh"`, "Extra time"} {
		if !strings.Contains(page.body, want) {
			t.Errorf("receipt while waiting has no %q", want)
		}
	}
	e.want(e.ack(tok, p.Commands[0].ID, `{"result":"done"}`), 200, "ack")
	page = e.do(c, http.MethodGet, receipt, "")
	if !strings.Contains(page.body, "15 minutes added.") || strings.Contains(page.body, `http-equiv="refresh"`) {
		t.Errorf("receipt after the answer: %.600s", page.body)
	}
	e.want(e.do(c, http.MethodGet, "/computers/"+id+"/sent/no-such-command", ""), http.StatusNotFound, "unknown command")
	// Every action asks first, with how to undo it.
	for action, want := range map[string]string{"lock": "Lock in 1 minute", "unlock": "Unlock now", "time": `name="minutes" value="60"`,
		"pause": "To undo, tap Resume internet here.", "resume": "Turn the internet back on for"} {
		cf := e.do(c, http.MethodGet, "/computers/"+id+"/do/"+action, "")
		e.want(cf, 200, "confirm "+action)
		if !strings.Contains(html.UnescapeString(cf.body), want) || !strings.Contains(cf.body, `action="/computers/`+id+`/command"`) {
			t.Errorf("confirm %s has no %q", action, want)
		}
	}
	e.want(e.do(c, http.MethodGet, "/computers/"+id+"/do/reboot", ""), http.StatusNotFound, "unknown action")
	e.want(e.form(c, "/computers/"+id+"/command", url.Values{"csrf": {csrf}, "type": {"add_time"}, "minutes": {"45"}}), http.StatusBadRequest, "45 minutes")
	e.want(e.form(c, "/computers/"+id+"/command", url.Values{"csrf": {csrf}, "type": {"reboot"}}), http.StatusBadRequest, "unknown")
	e.want(e.form(c, "/computers/"+id+"/command", url.Values{"type": {"lock"}}), http.StatusForbidden, "no csrf")
	other, ocsrf, _, _ := e.guardianComputer("other@example.com", "machine-0002")
	e.want(e.form(other, "/computers/"+id+"/command", url.Values{"csrf": {ocsrf}, "type": {"lock"}}), http.StatusNotFound, "another family")
}

// A lock warns the child for a minute unless the guardian chose "Lock now
// without warning".
func TestCommandLockWarning(t *testing.T) {
	e := newEnv(t)
	c, csrf, id, tok := e.guardianComputer("g@example.com", "machine-0001")

	warned := decodeJSON[commandOut](t, e.command(c, csrf, id, `{"type":"lock"}`))
	if warned.Warning != 60 {
		t.Fatalf("a lock without warning_seconds: %+v", warned)
	}
	p := e.poll(tok, 0)
	if len(p.Commands) != 1 || p.Commands[0].Warning != 60 {
		t.Fatalf("the computer was not told to warn: %+v", p)
	}
	e.want(e.ack(tok, warned.ID, `{"result":"done","state":{"locked":false,"lock_at":"2026-12-25T05:01:00Z"}}`), 200, "ack")
	now := decodeJSON[commandOut](t, e.command(c, csrf, id, `{"type":"lock","warning_seconds":0}`))
	if now.Warning != 0 {
		t.Fatalf("lock now without warning: %+v", now)
	}
	raw := e.do(nil, http.MethodPost, "/api/devices/commands/poll", `{"wait":0}`, bearer(tok)...)
	if strings.Contains(raw.body, "warning_seconds") {
		t.Fatalf("a lock without warning has warning_seconds: %s", raw.body)
	}
	if st := e.do(c, http.MethodGet, "/api/devices/"+id+"/commands/"+warned.ID, ""); !strings.Contains(st.body, `"warning_seconds":60`) {
		t.Fatalf("status %s", st.body)
	}
	e.want(e.ack(tok, now.ID, `{"result":"done"}`), 200, "ack now")

	// The form: the default button warns, the other locks at once.
	r := e.form(c, "/computers/"+id+"/command", url.Values{"csrf": {csrf}, "type": {"lock"}, "warning_seconds": {"60"}})
	e.want(r, http.StatusSeeOther, "form lock")
	p = e.poll(tok, 0)
	if len(p.Commands) != 1 || p.Commands[0].Warning != 60 {
		t.Fatalf("form lock: %+v", p)
	}
	if loc := r.h.Get("Location"); loc != "/computers/"+id+"/sent/"+p.Commands[0].ID {
		t.Fatalf("redirect to %q", loc)
	}
	e.want(e.ack(tok, p.Commands[0].ID, `{"result":"done","state":{"locked":false,"lock_at":"2026-12-25T05:01:00Z"}}`), 200, "ack form lock")
	if rc := e.do(c, http.MethodGet, r.h.Get("Location"), ""); !strings.Contains(rc.body, "Locks in 1 minute. Your child was asked to save their work.") {
		t.Errorf("receipt of a warned lock: %.600s", rc.body)
	}
	page := e.do(c, http.MethodGet, "/computers/"+id+"/do/lock", "")
	for _, want := range []string{"Your child sees a countdown", "Lock in 1 minute", "Lock now without warning", `name="warning_seconds" value="0"`,
		`name="warning_seconds" value="60"`, "To undo, tap Unlock here"} {
		if !strings.Contains(page.body, want) {
			t.Errorf("lock confirm has no %q", want)
		}
	}
	r = e.form(c, "/computers/"+id+"/command", url.Values{"csrf": {csrf}, "type": {"lock"}, "warning_seconds": {"0"}})
	if loc := r.h.Get("Location"); !strings.HasPrefix(loc, "/computers/"+id+"/sent/") {
		t.Fatalf("redirect to %q", loc)
	}
}

func TestUsageApps(t *testing.T) {
	e := newEnv(t)
	c, _, id, tok := e.guardianComputer("g@example.com", "machine-0001")
	post := func(body string) resp { return e.do(nil, http.MethodPost, "/api/devices/usage", body, bearer(tok)...) }

	e.want(post(`{"schema":1,"days":[{"date":"2026-12-18","minutes":95,"apps":{"khoj-wiki":40,"khoj-books":30,"org.gnome.Calculator":5,"khoj-browser":20}},`+
		`{"date":"2026-12-17","minutes":60,"apps":{"khoj-wiki":60}},{"date":"2026-12-16","minutes":10}]}`), 200, "usage with apps")
	got, err := e.st.AppUsage(context.Background(), id, "2026-12-01", "2026-12-31")
	if err != nil || len(got) != 5 {
		t.Fatalf("stored app usage %+v %v", got, err)
	}
	// A day with apps replaces that day's apps; a day without leaves them.
	e.want(post(`{"days":[{"date":"2026-12-18","minutes":100,"apps":{"khoj-wiki":45}},{"date":"2026-12-17","minutes":61}]}`), 200, "again")
	got, _ = e.st.AppUsage(context.Background(), id, "2026-12-01", "2026-12-31")
	if len(got) != 2 || got[0].Date != "2026-12-17" || got[0].Minutes != 60 || got[1].App != "khoj-wiki" || got[1].Minutes != 45 {
		t.Fatalf("after replace %+v", got)
	}
	page := e.do(c, http.MethodGet, "/computers/"+id+"/report", "")
	for _, s := range []string{`id="sec-appuse"`, "Time per app", "Wikipedia", "Last 7 days", "1 h 45 min"} {
		if !strings.Contains(html.UnescapeString(page.body), s) {
			t.Errorf("computer page does not show %q", s)
		}
	}

	many := make([]string, 51)
	for i := range many {
		many[i] = fmt.Sprintf(`"app.n%d":1`, i)
	}
	for name, body := range map[string]string{
		"51 apps":      `{"days":[{"date":"2026-12-18","minutes":1,"apps":{` + strings.Join(many, ",") + `}}]}`,
		"bad id":       `{"days":[{"date":"2026-12-18","minutes":1,"apps":{"no spaces":1}}]}`,
		"over a day":   `{"days":[{"date":"2026-12-18","minutes":1,"apps":{"khoj-wiki":1441}}]}`,
		"negative":     `{"days":[{"date":"2026-12-18","minutes":1,"apps":{"khoj-wiki":-1}}]}`,
		"fraction":     `{"days":[{"date":"2026-12-18","minutes":1,"apps":{"khoj-wiki":1.5}}]}`,
		"not a map":    `{"days":[{"date":"2026-12-18","minutes":1,"apps":["khoj-wiki"]}]}`,
		"title inside": `{"days":[{"date":"2026-12-18","minutes":1,"apps":{"khoj-wiki":{"minutes":1,"title":"x"}}}]}`,
	} {
		if r := post(body); r.code != http.StatusBadRequest {
			t.Errorf("%s: %d %s", name, r.code, r.body)
		}
	}
}

var appHoursRe = regexp.MustCompile(`name="apphours_khoj-books" value="([^"]*)"`)

func TestPolicyFormKeepsAppRules(t *testing.T) {
	e := newEnv(t)
	c, csrf, id, tok := e.guardianComputer("g@example.com", "machine-0001")

	// Rules set through the API, one with hours the form cannot show.
	p := policy.Default()
	wiki, books := 30, 20
	p.AppRules = map[string]policy.AppRule{
		"khoj-wiki":  {DailyLimitMinutes: &wiki, RunHours: []policy.Range{{Days: policy.Days, Start: "10:00", End: "24:00"}}},
		"khoj-books": {DailyLimitMinutes: &books, RunHours: []policy.Range{{Days: []string{"sat", "sun"}, Start: "09:00", End: "11:00"}}},
	}
	e.want(e.do(c, http.MethodPut, "/api/devices/"+id+"/policy", string(p.JSON()), "X-CSRF-Token", csrf), 200, "put rules")

	page := e.do(c, http.MethodGet, "/computers/"+id+"/rules", "")
	body := html.UnescapeString(page.body)
	for _, s := range []string{`name="applimit_khoj-wiki"`, `<option value="30" selected>`, `id="appfrom_khoj-wiki" name="appfrom_khoj-wiki" value="10:00"`,
		`value="00:00"`, "Different hours are set on different days"} {
		if !strings.Contains(body, s) {
			t.Errorf("editor does not show %q", s)
		}
	}
	m := appHoursRe.FindStringSubmatch(page.body)
	if m == nil {
		t.Fatal("the complex rule's hours are not kept in the form")
	}

	// Save the form as the browser sends it: the rules stay, and an edit
	// to one of them is saved.
	v := url.Values{"csrf": {csrf}, "revision": {"2"}, "limit": {"none"}, "safe_search": {"on"}, "family_filter": {"on"}}
	for _, d := range policy.Days {
		v.Set("day_"+d, "hours")
		v.Set("start_"+d, "06:00")
		v.Set("end_"+d, "21:00")
	}
	for _, a := range policy.KnownApps {
		v.Set("app_"+a, "on")
		if a != policy.BrowserApp {
			v.Add("apprule", a)
			v.Set("applimit_"+a, "none")
		}
	}
	v.Set("applimit_khoj-wiki", "45")
	v.Set("appfrom_khoj-wiki", "16:00")
	v.Set("appto_khoj-wiki", "00:00")
	v.Set("applimit_khoj-books", "20")
	v.Set("apphours_khoj-books", html.UnescapeString(m[1]))
	v.Set("applimit_khoj-coding", "60")
	e.want(e.form(c, "/computers/"+id+"/policy", v), http.StatusSeeOther, "save form")
	got := e.policyOf(id)
	w, b, cd := got.AppRules["khoj-wiki"], got.AppRules["khoj-books"], got.AppRules["khoj-coding"]
	if w.DailyLimitMinutes == nil || *w.DailyLimitMinutes != 45 || len(w.RunHours) != 1 || w.RunHours[0].Start != "16:00" || w.RunHours[0].End != "24:00" {
		t.Errorf("wiki rule %+v", w)
	}
	if b.DailyLimitMinutes == nil || *b.DailyLimitMinutes != 20 || len(b.RunHours) != 1 || strings.Join(b.RunHours[0].Days, ",") != "sat,sun" {
		t.Errorf("books rule not kept: %+v", b)
	}
	if cd.DailyLimitMinutes == nil || *cd.DailyLimitMinutes != 60 || len(cd.RunHours) != 0 {
		t.Errorf("coding rule %+v", cd)
	}
	if _, ok := got.AppRules["khoj-tutor"]; ok {
		t.Error("a row with no limit and no hours made a rule")
	}
	// The computer gets them.
	pr := e.do(nil, http.MethodGet, "/api/devices/policy", "", bearer(tok)...)
	if !strings.Contains(pr.body, `"app_rules":{"khoj-books"`) {
		t.Fatalf("policy for the computer: %s", pr.body)
	}

	// A bad time names the app's row.
	v.Set("revision", "3")
	v.Set("appfrom_khoj-wiki", "16:00")
	v.Set("appto_khoj-wiki", "16:00")
	r := e.form(c, "/computers/"+id+"/policy", v)
	e.want(r, http.StatusBadRequest, "same times")
	if !strings.Contains(r.body, `id="err-apprule-khoj-wiki"`) {
		t.Error("the app row's error is not shown")
	}
}

func TestUsageProfiles(t *testing.T) {
	e := newEnv(t)
	c, _, id, tok := e.guardianComputer("g@example.com", "machine-0001")
	post := func(body string) resp { return e.do(nil, http.MethodPost, "/api/devices/usage", body, bearer(tok)...) }
	report := func() string {
		return html.UnescapeString(e.do(c, http.MethodGet, "/computers/"+id+"/report", "").body)
	}

	// One child profile and a parent: the computer's week is that child's.
	e.want(post(`{"schema":1,"days":[{"date":"2026-12-18","minutes":95},{"date":"2026-12-17","minutes":60}],"profiles":[`+
		`{"id":"meera","name":"Meera","kind":"student","days":[{"date":"2026-12-18","minutes":50},{"date":"2026-12-17","minutes":40}]},`+
		`{"id":"papa","name":"Papa","kind":"parent","days":[{"date":"2026-12-18","minutes":45}]}]}`), 200, "usage with profiles")
	got, err := e.st.ProfileUsage(context.Background(), id, "2026-12-01", "2026-12-31")
	if err != nil || len(got) != 3 {
		t.Fatalf("stored profile usage %+v %v", got, err)
	}
	if body := report(); strings.Contains(body, `id="sec-kids"`) {
		t.Error("each child's week shown with one child profile")
	}

	// Two child profiles: each one's days, by the name typed for it.
	e.want(post(`{"days":[{"date":"2026-12-18","minutes":120}],"profiles":[`+
		`{"id":"meera","name":"Meera","days":[{"date":"2026-12-18","minutes":70}]},`+
		`{"id":"arjun","name":"Arjun <b>","kind":"student","days":[{"date":"2026-12-18","minutes":35}]},`+
		`{"id":"papa","name":"Papa","kind":"parent","days":[{"date":"2026-12-18","minutes":15}]}]}`), 200, "two children")
	got, _ = e.st.ProfileUsage(context.Background(), id, "2026-12-18", "2026-12-18")
	if len(got) != 3 || got[0].ProfileID != "arjun" || got[1].Minutes != 70 || got[1].Kind != "student" {
		t.Fatalf("after replace %+v", got)
	}
	body := report()
	for _, s := range []string{`id="sec-kids"`, "Each child's time", "2 children use this computer", "Meera", "Arjun <b>", ">70<", ">35<", ">40<"} {
		if !strings.Contains(body, s) {
			t.Errorf("report does not show %q", s)
		}
	}
	if strings.Contains(body, "Papa") || strings.Contains(body, "papa") {
		t.Error("report shows a parent profile")
	}
	if strings.Index(body, "Arjun") > strings.Index(body, "Meera") {
		t.Error("children are not in name order")
	}
	if raw := e.do(c, http.MethodGet, "/computers/"+id+"/report", ""); strings.Contains(raw.body, "Arjun <b>") {
		t.Error("profile name not escaped")
	}

	// A report without profiles leaves them as they were.
	e.want(post(`{"days":[{"date":"2026-12-18","minutes":121}]}`), 200, "no profiles")
	if got, _ = e.st.ProfileUsage(context.Background(), id, "2026-12-18", "2026-12-18"); len(got) != 3 {
		t.Fatalf("profiles dropped by a report without them: %+v", got)
	}

	nine := make([]string, 9)
	for i := range nine {
		nine[i] = fmt.Sprintf(`{"id":"p%d","name":"","days":[]}`, i)
	}
	day := `"days":[{"date":"2026-12-18","minutes":1}]`
	for name, profiles := range map[string]string{
		"nine profiles": strings.Join(nine, ","),
		"bad id":        `{"id":"Meera","name":"Meera",` + day + `}`,
		"long id":       `{"id":"abcdefghijklmnopq","name":"x",` + day + `}`,
		"same id":       `{"id":"a","name":"x",` + day + `},{"id":"a","name":"y",` + day + `}`,
		"bad kind":      `{"id":"a","name":"x","kind":"guest",` + day + `}`,
		"long name":     `{"id":"a","name":"` + strings.Repeat("x", 65) + `",` + day + `}`,
		"control":       `{"id":"a","name":"x\u0007",` + day + `}`,
		"avatar":        `{"id":"a","name":"x","avatar":"lotus",` + day + `}`,
		"apps":          `{"id":"a","name":"x","days":[{"date":"2026-12-18","minutes":1,"apps":{"khoj-wiki":1}}]}`,
		"other date":    `{"id":"a","name":"x","days":[{"date":"2026-12-16","minutes":1}]}`,
		"same date":     `{"id":"a","name":"x","days":[{"date":"2026-12-18","minutes":1},{"date":"2026-12-18","minutes":2}]}`,
		"over a day":    `{"id":"a","name":"x","days":[{"date":"2026-12-18","minutes":1441}]}`,
		"no minutes":    `{"id":"a","name":"x","days":[{"date":"2026-12-18"}]}`,
	} {
		if r := post(`{"days":[{"date":"2026-12-18","minutes":5},{"date":"2026-12-17","minutes":5}],"profiles":[` + profiles + `]}`); r.code != http.StatusBadRequest {
			t.Errorf("%s: %d %s", name, r.code, r.body)
		}
	}
	// Up to 64 characters of any script is a name.
	e.want(post(`{"days":[{"date":"2026-12-18","minutes":5}],"profiles":[{"id":"a","name":"`+strings.Repeat("आ", 64)+`",`+day+`}]}`), 200, "64 characters")
}

func TestUsagePractice(t *testing.T) {
	e := newEnv(t)
	c, _, id, tok := e.guardianComputer("g@example.com", "machine-0001")
	post := func(body string) resp { return e.do(nil, http.MethodPost, "/api/devices/usage", body, bearer(tok)...) }
	report := func() string {
		return html.UnescapeString(e.do(c, http.MethodGet, "/computers/"+id+"/report", "").body)
	}

	// No practice reported: no practice card.
	e.want(post(`{"days":[{"date":"2026-12-18","minutes":30}]}`), 200, "no practice")
	if strings.Contains(report(), `id="sec-practice"`) {
		t.Error("practice card without practice")
	}

	e.want(post(`{"schema":1,"days":[{"date":"2026-12-18","minutes":95,"practice":{"minutes":20,"skills_mastered":2}},`+
		`{"date":"2026-12-17","minutes":60,"practice":{"minutes":0,"skills_mastered":0}},`+
		`{"date":"2026-12-16","minutes":40,"practice":{"minutes":15,"skills_mastered":1}},`+
		`{"date":"2026-12-05","minutes":40,"practice":{"minutes":50,"skills_mastered":9}}]}`), 200, "practice")
	got, err := e.st.Usage(context.Background(), id, "2026-12-16", "2026-12-18")
	if err != nil || len(got) != 3 || got[2].Practice == nil || got[2].Practice.Minutes != 20 || got[2].Practice.SkillsMastered != 2 {
		t.Fatalf("stored practice %+v %v", got, err)
	}
	body := report()
	for _, s := range []string{`id="sec-practice"`, "Maths practice: 2 days this week", "35 min in all.", "3 new skills learnt.", "The questions and answers stay on the computer."} {
		if !strings.Contains(body, s) {
			t.Errorf("report does not show %q", s)
		}
	}

	// A day reported again without practice keeps it.
	e.want(post(`{"days":[{"date":"2026-12-18","minutes":99}]}`), 200, "again")
	if got, _ = e.st.Usage(context.Background(), id, "2026-12-18", "2026-12-18"); len(got) != 1 || got[0].Minutes != 99 || got[0].Practice == nil || got[0].Practice.Minutes != 20 {
		t.Fatalf("practice lost by a day without it: %+v", got)
	}

	// A week whose practice is all zeros says so.
	e2 := newEnv(t)
	c2, _, id2, tok2 := e2.guardianComputer("h@example.com", "machine-0002")
	e2.want(e2.do(nil, http.MethodPost, "/api/devices/usage", `{"days":[{"date":"2026-12-18","minutes":5,"practice":{"minutes":0,"skills_mastered":0}}]}`, bearer(tok2)...), 200, "zero")
	if p := html.UnescapeString(e2.do(c2, http.MethodGet, "/computers/"+id2+"/report", "").body); !strings.Contains(p, "No maths practice this week") {
		t.Error("zero practice week not said")
	}

	for name, day := range map[string]string{
		"minutes over":  `"practice":{"minutes":1441,"skills_mastered":0}`,
		"skills over":   `"practice":{"minutes":1,"skills_mastered":501}`,
		"negative":      `"practice":{"minutes":-1,"skills_mastered":0}`,
		"no skills":     `"practice":{"minutes":1}`,
		"no minutes":    `"practice":{"skills_mastered":1}`,
		"extra":         `"practice":{"minutes":1,"skills_mastered":0,"questions":12}`,
		"not an object": `"practice":20`,
	} {
		if r := post(`{"days":[{"date":"2026-12-18","minutes":5,` + day + `}]}`); r.code != http.StatusBadRequest {
			t.Errorf("%s: %d %s", name, r.code, r.body)
		}
	}
}

func TestUsageReading(t *testing.T) {
	e := newEnv(t)
	c, _, id, tok := e.guardianComputer("g@example.com", "machine-0001")
	post := func(body string) resp { return e.do(nil, http.MethodPost, "/api/devices/usage", body, bearer(tok)...) }
	report := func() string {
		return html.UnescapeString(e.do(c, http.MethodGet, "/computers/"+id+"/report", "").body)
	}

	e.want(post(`{"days":[{"date":"2026-12-18","minutes":30}]}`), 200, "no reading")
	if strings.Contains(report(), `id="sec-reading"`) {
		t.Error("reading card without reading")
	}

	// The computer's days and two children's, one of whom read with no
	// minutes counted by khoj-profiles.
	e.want(post(`{"schema":1,"days":[{"date":"2026-12-18","minutes":95,"reading":{"sessions":2,"minutes":12,"words":340}},`+
		`{"date":"2026-12-17","minutes":60},`+
		`{"date":"2026-12-16","minutes":40,"reading":{"sessions":1,"minutes":8,"words":200}},`+
		`{"date":"2026-12-02","minutes":40,"reading":{"sessions":1,"minutes":30,"words":900}}],"profiles":[`+
		`{"id":"meera","name":"Meera","kind":"student","days":[{"date":"2026-12-18","minutes":0,"reading":{"sessions":2,"minutes":12,"words":340}},`+
		`{"date":"2026-12-16","minutes":40,"reading":{"sessions":1,"minutes":8,"words":200}}]},`+
		`{"id":"arjun","name":"Arjun","days":[{"date":"2026-12-18","minutes":50}]}]}`), 200, "reading")
	got, err := e.st.Usage(context.Background(), id, "2026-12-16", "2026-12-18")
	if err != nil || len(got) != 3 || got[2].Reading == nil || got[2].Reading.Words != 340 || got[1].Reading != nil {
		t.Fatalf("stored reading %+v %v", got, err)
	}
	pu, err := e.st.ProfileUsage(context.Background(), id, "2026-12-18", "2026-12-18")
	if err != nil || len(pu) != 2 || pu[0].Reading != nil || pu[1].Reading == nil || pu[1].Reading.Sessions != 2 || pu[1].Minutes != 0 {
		t.Fatalf("stored profile reading %+v %v", pu, err)
	}
	body := report()
	for _, s := range []string{`id="sec-reading"`, "Reading practice: 2 days this week", "20 min reading aloud, 540 words in all.",
		"Recordings, speed and mistakes stay on the computer."} {
		if !strings.Contains(body, s) {
			t.Errorf("report does not show %q", s)
		}
	}
	// Meera read on 2 days, Arjun on none: only Meera's card says so.
	kids := body[strings.Index(body, `id="sec-kids"`):]
	if strings.Count(kids, "Reading practice: 2 days this week") != 1 || strings.Contains(kids, "Reading practice: 1 day") {
		t.Errorf("each child's reading days: %.600s", kids)
	}

	// A day sent again without reading keeps it.
	e.want(post(`{"days":[{"date":"2026-12-18","minutes":99}]}`), 200, "again")
	if got, _ = e.st.Usage(context.Background(), id, "2026-12-18", "2026-12-18"); len(got) != 1 || got[0].Reading == nil || got[0].Reading.Minutes != 12 {
		t.Fatalf("reading lost by a day without it: %+v", got)
	}

	for name, r := range map[string]string{
		"no sessions":   `{"sessions":0,"minutes":1,"words":1}`,
		"many sessions": `{"sessions":501,"minutes":1,"words":1}`,
		"minutes over":  `{"sessions":1,"minutes":1441,"words":1}`,
		"words over":    `{"sessions":1,"minutes":1,"words":200001}`,
		"negative":      `{"sessions":1,"minutes":-1,"words":1}`,
		"no words":      `{"sessions":1,"minutes":1}`,
		"speed":         `{"sessions":1,"minutes":1,"words":1,"wcpm":80}`,
		"accuracy":      `{"sessions":1,"minutes":1,"words":1,"accuracy":0.9}`,
	} {
		if res := post(`{"days":[{"date":"2026-12-18","minutes":5,"reading":` + r + `}]}`); res.code != http.StatusBadRequest {
			t.Errorf("day %s: %d %s", name, res.code, res.body)
		}
		if res := post(`{"days":[{"date":"2026-12-18","minutes":5}],"profiles":[{"id":"a","name":"x","days":[{"date":"2026-12-18","minutes":0,"reading":` + r + `}]}]}`); res.code != http.StatusBadRequest {
			t.Errorf("profile %s: %d %s", name, res.code, res.body)
		}
	}
}
