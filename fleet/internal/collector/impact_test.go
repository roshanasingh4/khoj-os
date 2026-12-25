// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package collector

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	impact "github.com/roshanasingh4/khoj-os/impact/record"
)

func impactDays(t *testing.T, key ed25519.PrivateKey, school string, n int) [][]byte {
	t.Helper()
	var out [][]byte
	prev := ""
	for i := 1; i <= n; i++ {
		d := &impact.Day{Seq: int64(i), Prev: prev, Date: fmt.Sprintf("2026-12-%02d", i), TZ: "Asia/Kolkata",
			MadeAt: time.Date(2026, 12, i+1, 9, 0, 0, 0, ist), School: school,
			Practice: []impact.Practice{{Grade: 6, Profiles: 3, Active: 1, Minutes: 20, Items: 40}},
			Lab:      impact.Lab{OnMinutes: 60, ActiveMinutes: 40, Apps: map[string]int{"learning": 40}}}
		e, err := impact.Sign(key, d)
		if err != nil {
			t.Fatal(err)
		}
		prev = impact.Hash(e)
		out = append(out, bytes.TrimSpace(e.Line()))
	}
	return out
}

func TestImpactInbox(t *testing.T) {
	c := newCollector(t)
	_, key, _ := ed25519.GenerateKey(rand.Reader)
	id := impact.DeviceID(key.Public().(ed25519.PublicKey))
	days := impactDays(t, key, c.School.Code, 5)

	// Off until there is an inbox.
	srv := httptest.NewServer(c.LAN())
	defer srv.Close()
	if resp, err := http.Get(srv.URL + "/v1/impact/head?device=" + id); err != nil || resp.StatusCode != http.StatusNotFound {
		t.Fatalf("without an inbox: %v %v", resp, err)
	}
	c.ImpactInbox = t.TempDir()
	c.ImpactConfig = filepath.Join(t.TempDir(), "impact.json")
	if c.ImpactOptedIn() {
		t.Fatal("opted in without impact.json")
	}
	if _, _, err := c.AddImpact(days[:1]); !errors.Is(err, ErrNotOptedIn) {
		t.Fatalf("before the opt-in: %v", err)
	}
	if err := os.WriteFile(c.ImpactConfig, []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	resp0, err := http.Get(srv.URL + "/v1/impact/opt-in")
	if err != nil || resp0.StatusCode != http.StatusOK {
		t.Fatalf("opt-in: %v %v", resp0, err)
	}
	var opt struct {
		OptIn  bool   `json:"opt_in"`
		School string `json:"school"`
	}
	if err := json.NewDecoder(resp0.Body).Decode(&opt); err != nil || !opt.OptIn || opt.School != c.School.Code {
		t.Fatalf("opt-in %+v %v", opt, err)
	}

	acc, rej, err := c.AddImpact(days[:3])
	if err != nil || acc != 3 || len(rej) != 0 {
		t.Fatalf("first three: %d %v %v", acc, rej, err)
	}
	// Known lines are skipped; a gap, a tampered line and another school are refused.
	edited := bytes.Replace(days[4], []byte(`"minutes":20`), []byte(`"minutes":90`), 1)
	_, other, _ := ed25519.GenerateKey(rand.Reader)
	acc, rej, err = c.AddImpact([][]byte{days[0], days[4], edited, impactDays(t, other, "OTHER", 1)[0]})
	if err != nil || acc != 0 || len(rej) != 3 {
		t.Fatalf("refusals: %d %v %v", acc, rej, err)
	}
	want := map[string]bool{"gap": true, "bad_signature": true, "wrong_school": true}
	for _, r := range rej {
		if !want[r.Reason] {
			t.Fatalf("reason %q", r.Reason)
		}
	}
	// impact/ prunes the file (and may own it now); the rest still follows.
	path := filepath.Join(c.ImpactInbox, id+".jsonl")
	if err := os.WriteFile(path, append(days[2], '\n'), 0o644); err != nil {
		t.Fatal(err)
	}
	resp, err := http.Post(srv.URL+"/v1/impact", "application/x-ndjson", bytes.NewReader(bytes.Join(days[3:], []byte("\n"))))
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("post: %v %v", resp, err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	envs, probs := impact.ReadLines(data)
	if len(probs) != 0 || len(envs) != 3 {
		t.Fatalf("inbox: %d lines, %v", len(envs), probs)
	}
	if h := c.ImpactHeadOf(id); h.Seq != 5 {
		t.Fatalf("head %+v", h)
	}
	// The heads survive a restart.
	c2 := &Collector{Dir: c.Dir, Key: c.Key, Loc: ist, School: c.School, ImpactInbox: c.ImpactInbox, ImpactConfig: c.ImpactConfig}
	if h := c2.ImpactHeadOf(id); h.Seq != 5 {
		t.Fatalf("head after restart %+v", h)
	}
}
