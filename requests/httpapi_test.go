// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package requests

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func newHTTP(t *testing.T) (*env, *httptest.Server) {
	e := newEnv(t)
	tokens := map[string]string{"tok-home": "home-pc", "tok-far": "far-pc", "tok-lab": "lab-pc"}
	actors := map[string]Actor{"mum": e.mum, "op": e.otherParent, "t1": e.teacher, "a1": e.admin}
	mux := http.NewServeMux()
	api := &API{S: e.s,
		DeviceAuth: func(r *http.Request) (Device, bool) {
			id, ok := tokens[strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")]
			return Device{ID: id}, ok
		},
		Session: func(r *http.Request) (Actor, string, bool) {
			c, err := r.Cookie("s")
			if err != nil {
				return Actor{}, "", false
			}
			a, ok := actors[c.Value]
			return a, "csrf-" + c.Value, ok
		},
	}
	api.Register(mux)
	ui := &UI{S: e.s, Session: api.Session, Scopes: func(_ context.Context, a Actor) []Scope {
		if a.ID == "mum" {
			return []Scope{{ID: "fam:1", Label: "Home"}}
		}
		return nil
	}}
	if err := ui.Register(mux); err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return e, srv
}

func call(t *testing.T, srv *httptest.Server, method, path, auth, cookie, csrf, body string) (int, map[string]any) {
	t.Helper()
	req, _ := http.NewRequest(method, srv.URL+path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if auth != "" {
		req.Header.Set("Authorization", "Bearer "+auth)
	}
	if cookie != "" {
		req.AddCookie(&http.Cookie{Name: "s", Value: cookie})
	}
	if csrf != "" {
		req.Header.Set("X-CSRF-Token", csrf)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(res.Body)
	out := map[string]any{}
	_ = json.Unmarshal(b, &out)
	return res.StatusCode, out
}

func TestHTTPDeviceAndApprover(t *testing.T) {
	_, srv := newHTTP(t)
	ask := `{"id":"abcdefgh01","kind":"more_time","minutes":30,"context":{"ownership":"family"}}`
	if c, _ := call(t, srv, "POST", "/api/devices/requests", "", "", "", ask); c != http.StatusUnauthorized {
		t.Fatalf("no token: %d", c)
	}
	if c, _ := call(t, srv, "POST", "/api/devices/requests", "tok-home", "", "", `{"id":"abcdefgh01","kind":"more_time","minutes":30,"context":{"ownership":"family"},"history":"x"}`); c != http.StatusBadRequest {
		t.Fatalf("unknown field: %d", c)
	}
	c, out := call(t, srv, "POST", "/api/devices/requests", "tok-home", "", "", ask)
	if c != http.StatusCreated {
		t.Fatalf("create: %d %v", c, out)
	}
	if c, _ := call(t, srv, "POST", "/api/devices/requests", "tok-home", "", "", ask); c != http.StatusOK {
		t.Fatalf("retry: %d", c)
	}
	// Inbox: Mum sees it; the other parent does not.
	_, inbox := call(t, srv, "GET", "/api/requests/v1/inbox?state=pending", "", "mum", "", "")
	items, _ := inbox["requests"].([]any)
	if len(items) != 1 {
		t.Fatalf("mum's inbox: %v", inbox)
	}
	key := items[0].(map[string]any)["key"].(string)
	if _, ok := items[0].(map[string]any)["decider_id"]; ok {
		t.Fatal("decider id leaks")
	}
	_, other := call(t, srv, "GET", "/api/requests/v1/inbox", "", "op", "", "")
	if l, _ := other["requests"].([]any); len(l) != 0 {
		t.Fatalf("other parent's inbox: %v", other)
	}
	// IDOR: the other parent, with a valid session and CSRF token.
	if c, _ := call(t, srv, "POST", "/api/requests/v1/"+key+"/decide", "", "op", "csrf-op", `{"decision":"approve"}`); c != http.StatusNotFound {
		t.Fatalf("other parent decides: %d", c)
	}
	// CSRF.
	if c, _ := call(t, srv, "POST", "/api/requests/v1/"+key+"/decide", "", "mum", "", `{"decision":"approve"}`); c != http.StatusForbidden {
		t.Fatalf("no csrf: %d", c)
	}
	// The long poll answers as soon as Mum decides.
	type pollResult struct {
		code int
		out  map[string]any
		took time.Duration
	}
	ch := make(chan pollResult)
	go func() {
		start := time.Now()
		c, out := call(t, srv, "POST", "/api/devices/requests/poll", "tok-home", "", "", `{"wait":20,"versions":{"abcdefgh01":1}}`)
		ch <- pollResult{c, out, time.Since(start)}
	}()
	time.Sleep(200 * time.Millisecond)
	if c, out := call(t, srv, "POST", "/api/requests/v1/"+key+"/decide", "", "mum", "csrf-mum", `{"decision":"approve"}`); c != http.StatusOK {
		t.Fatalf("mum decides: %d %v", c, out)
	}
	p := <-ch
	reqs, _ := p.out["requests"].([]any)
	if p.code != http.StatusOK || len(reqs) != 1 || reqs[0].(map[string]any)["state"] != "approved" || p.took > 5*time.Second {
		t.Fatalf("poll: %d %v after %v", p.code, p.out, p.took)
	}
	// Another computer can't read or touch this one's request.
	_, far := call(t, srv, "POST", "/api/devices/requests/poll", "tok-far", "", "", `{"wait":0,"ids":["abcdefgh01"]}`)
	if l, _ := far["requests"].([]any); len(l) != 0 {
		t.Fatalf("far-pc reads home-pc's request: %v", far)
	}
	if c, _ := call(t, srv, "POST", "/api/devices/requests/abcdefgh01/applied", "tok-far", "", "", `{"result":"done"}`); c != http.StatusNotFound {
		t.Fatalf("far-pc reports applied: %d", c)
	}
	if c, _ := call(t, srv, "POST", "/api/devices/requests/abcdefgh01/applied", "tok-home", "", "", `{"result":"done"}`); c != http.StatusOK {
		t.Fatalf("applied: %d", c)
	}
	// Rules: Mum's own scope only.
	if c, _ := call(t, srv, "PUT", "/api/requests/v1/rules?scope=fam:2", "", "mum", "csrf-mum", `{"rules":[]}`); c != http.StatusNotFound {
		t.Fatalf("another family's rules: %d", c)
	}
	if c, out := call(t, srv, "PUT", "/api/requests/v1/rules?scope=fam:1", "", "mum", "csrf-mum",
		`{"rules":[{"effect":"approve","kinds":["more_time"],"max_minutes":30,"days":["sat","sun"]}]}`); c != http.StatusOK {
		t.Fatalf("rules: %d %v", c, out)
	}
	// The audit log lists what happened, for Mum only.
	_, audit := call(t, srv, "GET", "/api/requests/v1/audit?device=home-pc", "", "mum", "", "")
	list, _ := audit["audit"].([]any)
	if len(list) < 3 {
		t.Fatalf("audit: %v", audit)
	}
	if c, _ := call(t, srv, "GET", "/api/requests/v1/audit?device=home-pc", "", "op", "", ""); c != http.StatusNotFound {
		t.Fatalf("other parent's audit: %d", c)
	}
	// The inbox page renders, and the decide form needs the CSRF field.
	req, _ := http.NewRequest("GET", srv.URL+"/requests", nil)
	req.AddCookie(&http.Cookie{Name: "s", Value: "mum"})
	res, err := http.DefaultClient.Do(req)
	if err != nil || res.StatusCode != http.StatusOK {
		t.Fatalf("inbox page: %v %v", err, res)
	}
	page, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if !strings.Contains(string(page), "30") || !strings.Contains(string(page), "csrf-mum") {
		t.Fatalf("inbox page: %s", page)
	}
	for _, path := range []string{"/requests/rules", "/requests/audit"} {
		req, _ := http.NewRequest("GET", srv.URL+path, nil)
		req.AddCookie(&http.Cookie{Name: "s", Value: "mum"})
		res, err := http.DefaultClient.Do(req)
		if err != nil || res.StatusCode != http.StatusOK {
			t.Fatalf("%s: %v %v", path, err, res)
		}
		res.Body.Close()
	}
	form, _ := http.NewRequest("POST", srv.URL+"/requests/"+key+"/decide", strings.NewReader("decision=deny"))
	form.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	form.AddCookie(&http.Cookie{Name: "s", Value: "mum"})
	res, err = http.DefaultClient.Do(form)
	if err != nil || res.StatusCode != http.StatusForbidden {
		t.Fatalf("form without csrf: %v %v", err, res)
	}
	res.Body.Close()
}
