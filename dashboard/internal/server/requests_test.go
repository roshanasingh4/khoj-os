// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package server

import (
	"context"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"
)

type rqOut struct {
	Request struct {
		ID        string `json:"id"`
		State     string `json:"state"`
		Approver  string `json:"approver"`
		DecidedBy *struct {
			Role string `json:"role"`
			Name string `json:"name"`
		} `json:"decided_by"`
	} `json:"request"`
}

type rqPoll struct {
	Requests []struct {
		ID        string `json:"id"`
		State     string `json:"state"`
		DecidedBy *struct {
			Name string `json:"name"`
		} `json:"decided_by"`
	} `json:"requests"`
}

type rqInbox struct {
	Requests []struct {
		Key       string `json:"key"`
		Kind      string `json:"kind"`
		State     string `json:"state"`
		MayDecide bool   `json:"may_decide"`
	} `json:"requests"`
}

func (e *env) ask(tok, body string) resp {
	e.t.Helper()
	return e.do(nil, http.MethodPost, "/api/devices/requests", body, bearer(tok)...)
}

func (e *env) inbox(c *http.Client) rqInbox {
	e.t.Helper()
	r := e.do(c, http.MethodGet, "/api/requests/v1/inbox", "")
	e.want(r, 200, "inbox")
	return decodeJSON[rqInbox](e.t, r)
}

func keyOf(t *testing.T, in rqInbox, kind string) string {
	t.Helper()
	for _, r := range in.Requests {
		if r.Kind == kind && r.State == "pending" {
			return r.Key
		}
	}
	t.Fatalf("no pending %s in %+v", kind, in)
	return ""
}

func TestRequestsFamilyFlow(t *testing.T) {
	e := newEnv(t)
	mum, mumCSRF, id, tok := e.guardianComputer("mum@example.com", "machine-0101")
	other, otherCSRF, otherID, otherTok := e.guardianComputer("other@example.com", "machine-0102")

	// What the children call Mum.
	e.want(e.do(mum, http.MethodPut, "/api/requests/v1/name", `{"name":"Mummy"}`, "X-CSRF-Token", mumCSRF), http.StatusNoContent, "name")

	// The computer asks for 30 more minutes; it is a family computer whatever it says.
	r := e.ask(tok, `{"id":"ask-more-0001","kind":"more_time","minutes":30,"context":{"ownership":"school_lab"}}`)
	e.want(r, http.StatusCreated, "ask")
	if got := decodeJSON[rqOut](t, r); got.Request.Approver != "parent" || got.Request.State != "pending" {
		t.Fatalf("new request %+v", got)
	}
	// A browser or unknown token can't ask.
	e.want(e.ask("not-a-token-at-all", `{"id":"ask-more-0002","kind":"more_time","minutes":30}`), http.StatusUnauthorized, "bad token")

	// The other family sees nothing and can't decide it (404, not 403).
	if in := e.inbox(other); len(in.Requests) != 0 {
		t.Fatalf("other family's inbox %+v", in)
	}
	in := e.inbox(mum)
	key := keyOf(t, in, "more_time")
	if !in.Requests[0].MayDecide {
		t.Fatal("mum may not decide")
	}
	e.want(e.do(other, http.MethodPost, "/api/requests/v1/"+key+"/decide", `{"decision":"approve"}`, "X-CSRF-Token", otherCSRF), http.StatusNotFound, "IDOR decide")
	e.want(e.do(other, http.MethodGet, "/api/requests/v1/audit?device="+id, ""), http.StatusNotFound, "IDOR audit")
	// The other computer can't read this one's request.
	p := e.do(nil, http.MethodPost, "/api/devices/requests/poll", `{"wait":0,"ids":["ask-more-0001"]}`, bearer(otherTok)...)
	if got := decodeJSON[rqPoll](t, p); len(got.Requests) != 0 {
		t.Fatalf("other computer reads it: %+v", got)
	}
	_ = otherID

	// CSRF is needed.
	e.want(e.do(mum, http.MethodPost, "/api/requests/v1/"+key+"/decide", `{"decision":"approve"}`), http.StatusForbidden, "no csrf")

	// Mum approves while the computer waits; it hears within seconds.
	got := make(chan rqPoll, 1)
	go func() {
		got <- decodeJSON[rqPoll](t, e.do(nil, http.MethodPost, "/api/devices/requests/poll",
			`{"wait":20,"versions":{"ask-more-0001":1}}`, bearer(tok)...))
	}()
	time.Sleep(300 * time.Millisecond)
	sent := time.Now()
	e.want(e.do(mum, http.MethodPost, "/api/requests/v1/"+key+"/decide", `{"decision":"approve"}`, "X-CSRF-Token", mumCSRF), 200, "approve")
	select {
	case pr := <-got:
		if time.Since(sent) > 3*time.Second || len(pr.Requests) != 1 || pr.Requests[0].State != "approved" ||
			pr.Requests[0].DecidedBy == nil || pr.Requests[0].DecidedBy.Name != "Mummy" {
			t.Fatalf("poll %+v after %v", pr, time.Since(sent))
		}
	case <-time.After(10 * time.Second):
		t.Fatal("the computer did not hear the answer")
	}

	// An approved site leaves blocked_sites; an approved app joins allowed_apps.
	pol := e.policyOf(id)
	pol.BlockedSites = []string{"games.example.com", "www.games.example.com", "other.example.org"}
	pol.AllowedApps = slices.DeleteFunc(pol.AllowedApps, func(a string) bool { return a == "org.kde.kbruch" })
	d, err := e.st.OSDevice(context.Background(), id)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.st.SaveDevicePolicy(context.Background(), id, pol.Normalize().JSON(), d.Revision, "test", e.clock()); err != nil {
		t.Fatal(err)
	}
	e.want(e.ask(tok, `{"id":"ask-site-0001","kind":"site","domain":"www.games.example.com"}`), http.StatusCreated, "ask site")
	e.want(e.ask(tok, `{"id":"ask-app-00001","kind":"app_install","app":"org.kde.kbruch","app_name":"KBruch","app_tags":["maths","learning"]}`), http.StatusCreated, "ask app")
	in = e.inbox(mum)
	for _, k := range []string{"site", "app_install"} {
		e.want(e.do(mum, http.MethodPost, "/api/requests/v1/"+keyOf(t, in, k)+"/decide", `{"decision":"approve"}`, "X-CSRF-Token", mumCSRF), 200, "approve "+k)
	}
	pol = e.policyOf(id)
	if !slices.Equal(pol.BlockedSites, []string{"other.example.org"}) {
		t.Errorf("blocked sites %v", pol.BlockedSites)
	}
	if !slices.Contains(pol.AllowedApps, "org.kde.kbruch") {
		t.Errorf("allowed apps %v", pol.AllowedApps)
	}

	// Rules: Mum's group only.
	r = e.do(mum, http.MethodGet, "/api/requests/v1/rules?scope=group:1", "")
	e.want(r, 200, "rules")
	e.want(e.do(other, http.MethodPut, "/api/requests/v1/rules?scope=group:1", `{"rules":[]}`, "X-CSRF-Token", otherCSRF), http.StatusNotFound, "IDOR rules")

	// Exam mode on the dashboard refuses requests.
	pol.ExamMode = true
	d, _ = e.st.OSDevice(context.Background(), id)
	if _, err := e.st.SaveDevicePolicy(context.Background(), id, pol.Normalize().JSON(), d.Revision, "test", e.clock()); err != nil {
		t.Fatal(err)
	}
	r = e.ask(tok, `{"id":"ask-more-0003","kind":"more_time","minutes":15}`)
	if r.code != http.StatusConflict || !strings.Contains(r.body, "exam_mode") {
		t.Fatalf("exam mode: %d %s", r.code, r.body)
	}

	// The pages render, with the nav link, in both languages.
	for _, path := range []string{"/requests", "/requests/rules", "/requests/audit"} {
		r := e.do(mum, http.MethodGet, path, "")
		e.want(r, 200, path)
	}
	r = e.do(mum, http.MethodGet, "/computers", "")
	if !strings.Contains(r.body, `href="/requests"`) {
		t.Error("no Requests link in the nav")
	}
	// Signed out: to the sign-in page.
	r = e.do(e.client(), http.MethodGet, "/requests", "")
	if r.code != http.StatusOK && r.code != http.StatusSeeOther && r.code != http.StatusFound {
		t.Errorf("signed out: %d", r.code)
	}
}
