// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package server

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"html"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/roshanasingh4/khoj-os/dashboard/internal/store"
)

// testPinHash is in policyd's format; the dashboard checks only the form.
var testPinHash = "pbkdf2-sha256$600000$" + strings.Repeat("A", 22) + "$" + strings.Repeat("B", 43)

func (e *env) pollState(tok, state string) resp {
	e.t.Helper()
	r := e.do(nil, http.MethodPost, "/api/devices/commands/poll", `{"wait":0,"state":`+state+`}`, bearer(tok)...)
	e.want(r, 200, "poll")
	return r
}

// TestPinReset: the computer's forgotten-PIN request shows on the
// computer page; the parent's browser sends only the new PIN's hash, which
// reaches the computer as set_pin and is cleared once acknowledged.
func TestPinReset(t *testing.T) {
	e := newEnv(t)
	c, csrf, id, tok := e.guardianComputer("g@example.com", "machine-0001")
	const lead = "Your child's computer asks for a new PIN."
	page := func() string { return html.UnescapeString(e.do(c, http.MethodGet, "/computers/"+id, "").body) }
	if strings.Contains(page(), lead) {
		t.Fatal("PIN card with no request")
	}
	at := "2026-12-25T10:00:00Z"
	e.pollState(tok, `{"pin_reset_requested":"`+at+`"}`)
	// The card says so and links to the PIN page, which has the form.
	home := html.UnescapeString(e.do(c, http.MethodGet, "/computers", "").body)
	if !strings.Contains(home, "asks for a new PIN") || !strings.Contains(home, `href="/computers/`+id+`/pin"`) {
		t.Fatalf("no PIN notice on the card: %.400s", home)
	}
	p := page() + html.UnescapeString(e.do(c, http.MethodGet, "/computers/"+id+"/pin", "").body)
	if !strings.Contains(p, lead) || !strings.Contains(p, `name="requested_at" value="`+at+`"`) {
		t.Fatalf("no PIN card: %.400s", p)
	}
	// The PIN fields have no name, so a browser never posts them.
	if strings.Contains(p, `name="pin"`) || strings.Contains(p, `name="new_pin"`) {
		t.Fatal("a PIN field has a name")
	}
	post := func(v url.Values) resp {
		v.Set("csrf", csrf)
		return e.form(c, "/computers/"+id+"/pin", v)
	}
	for name, h := range map[string]string{
		"empty":    "",
		"plain":    "4826",
		"few iter": "pbkdf2-sha256$1000$" + strings.Repeat("A", 22) + "$" + strings.Repeat("B", 43),
		"short":    "pbkdf2-sha256$600000$" + strings.Repeat("A", 22) + "$" + strings.Repeat("B", 40),
	} {
		e.want(post(url.Values{"pin_hash": {h}, "requested_at": {at}}), http.StatusBadRequest, name)
	}
	e.want(post(url.Values{"pin_hash": {testPinHash}, "requested_at": {"2026-12-24T10:00:00Z"}}), http.StatusConflict, "other request")
	// First the confirm step, with what the child will see; nothing is sent yet.
	r := post(url.Values{"pin_hash": {testPinHash}, "requested_at": {at}})
	e.want(r, http.StatusOK, "pin confirm")
	if b := html.UnescapeString(r.body); !strings.Contains(b, "Your parent set a new PIN.") || !strings.Contains(b, `name="confirm" value="yes"`) {
		t.Fatalf("confirm step: %.600s", b)
	}
	if n := e.poll(tok, 0); len(n.Commands) != 0 {
		t.Fatalf("sent before the confirm: %+v", n)
	}
	r = post(url.Values{"pin_hash": {testPinHash}, "requested_at": {at}, "confirm": {"yes"}})
	e.want(r, http.StatusSeeOther, "set pin")
	receipt := r.h.Get("Location")
	if !strings.HasPrefix(receipt, "/computers/"+id+"/sent/") {
		t.Fatalf("redirect to %q", receipt)
	}
	if !strings.Contains(page(), "The new PIN is on its way.") {
		t.Fatal("no sending state")
	}

	var got struct {
		Commands []struct {
			ID          string `json:"id"`
			Type        string `json:"type"`
			PinHash     string `json:"pin_hash"`
			RequestedAt string `json:"requested_at"`
		} `json:"commands"`
	}
	if err := json.Unmarshal([]byte(e.pollState(tok, `{"pin_reset_requested":"`+at+`"}`).body), &got); err != nil {
		t.Fatal(err)
	}
	if len(got.Commands) != 1 || got.Commands[0].Type != "set_pin" || got.Commands[0].PinHash != testPinHash || got.Commands[0].RequestedAt != at {
		t.Fatalf("set_pin not delivered: %+v", got)
	}
	cid := got.Commands[0].ID
	// The guardian's view of the command never has the hash.
	if s := e.do(c, http.MethodGet, "/api/devices/"+id+"/commands/"+cid, "").body; strings.Contains(s, "pbkdf2") {
		t.Fatalf("hash in the guardian's view: %s", s)
	}
	e.want(e.ack(tok, cid, `{"result":"done","state":{"pin_reset_requested":null}}`), 200, "ack")
	if cmd, err := e.st.OSCommand(context.Background(), id, cid); err != nil || cmd.PinHash != "" {
		t.Fatalf("hash kept after the ack: %+v %v", cmd, err)
	}
	if rc := e.do(c, http.MethodGet, receipt, "").body; !strings.Contains(rc, "The new PIN is set.") || strings.Contains(rc, "pbkdf2") {
		t.Fatalf("receipt after the ack: %.600s", rc)
	}
	if strings.Contains(page(), lead) {
		t.Fatal("PIN card after the reset")
	}
	if _, err := e.st.PinReset(context.Background(), id); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("request kept: %v", err)
	}
	db, err := sql.Open("sqlite", e.dbp)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var audit int
	if err := db.QueryRow(`SELECT COUNT(*) FROM audit_log WHERE action = 'device.command.set_pin'`).Scan(&audit); err != nil || audit != 1 {
		t.Fatalf("audit %d %v", audit, err)
	}

	// A request the computer withdraws (null) goes; one left waiting
	// expires after a day, even if the computer keeps sending it.
	e.pollState(tok, `{"pin_reset_requested":"2026-12-25T11:00:00Z"}`)
	e.pollState(tok, `{"pin_reset_requested":null}`)
	if strings.Contains(page(), lead) {
		t.Fatal("withdrawn request still shown")
	}
	at = "2026-12-25T12:00:00Z"
	e.pollState(tok, `{"pin_reset_requested":"`+at+`"}`)
	e.advance(25 * time.Hour)
	e.pollState(tok, `{"pin_reset_requested":"`+at+`"}`)
	// A day on, the parent's session has gone idle: sign in again.
	e.login(c, "g@example.com")
	csrf = csrfOf(t, e.do(c, http.MethodGet, "/computers/"+id, "").body)
	if strings.Contains(page(), lead) {
		t.Fatal("expired request still shown")
	}
	e.want(post(url.Values{"pin_hash": {testPinHash}, "requested_at": {at}}), http.StatusConflict, "expired request")
	// Junk is ignored.
	e.pollState(tok, `{"pin_reset_requested":"yesterday"}`)
	e.pollState(tok, `{"pin_reset_requested":42}`)
	if strings.Contains(page(), lead) {
		t.Fatal("junk request shown")
	}
	other, ocsrf, _, _ := e.guardianComputer("other@example.com", "machine-0002")
	e.want(e.form(other, "/computers/"+id+"/pin", url.Values{"csrf": {ocsrf}, "pin_hash": {testPinHash}, "requested_at": {at}}),
		http.StatusNotFound, "another family")
}
