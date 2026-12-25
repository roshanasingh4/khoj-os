// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package clock

import (
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// fakeHub signs its time like the school hub (docs/contracts.md).
func fakeHub(t *testing.T, key ed25519.PrivateKey, at time.Time, tamper func(map[string]string)) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		nonce := r.URL.Query().Get("nonce")
		ts := at.Format(time.RFC3339Nano)
		body := map[string]string{"time": ts, "nonce": nonce,
			"sig": base64.StdEncoding.EncodeToString(ed25519.Sign(key, HubTimeMessage(nonce, ts)))}
		if tamper != nil {
			tamper(body)
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(body)
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestHubTime(t *testing.T) {
	pub, priv, _ := ed25519.GenerateKey(nil)
	at := time.Date(2026, 12, 25, 4, 30, 0, 0, time.UTC)
	srv := fakeHub(t, priv, at, nil)
	h := &Hub{URL: srv.URL + "/time/v1", Key: pub, HTTP: srv.Client()}
	got, err := h.Fetch(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if d := got.Sub(at); d < 0 || d > time.Second {
		t.Errorf("time %v, want %v", got, at)
	}

	for name, tamper := range map[string]func(map[string]string){
		"time changed": func(b map[string]string) { b["time"] = at.Add(-time.Hour).Format(time.RFC3339Nano) },
		"old nonce":    func(b map[string]string) { b["nonce"] = "00" },
		"no signature": func(b map[string]string) { b["sig"] = "" },
		"not base64":   func(b map[string]string) { b["sig"] = "!!" },
	} {
		srv := fakeHub(t, priv, at, tamper)
		h := &Hub{URL: srv.URL, Key: pub, HTTP: srv.Client()}
		if _, err := h.Fetch(context.Background()); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	// Another hub's key.
	_, other, _ := ed25519.GenerateKey(nil)
	srv = fakeHub(t, other, at, nil)
	h = &Hub{URL: srv.URL, Key: pub, HTTP: srv.Client()}
	if _, err := h.Fetch(context.Background()); err == nil {
		t.Error("wrong key accepted")
	}
}

func TestLoadHub(t *testing.T) {
	dir := t.TempDir()
	pub, _, _ := ed25519.GenerateKey(nil)
	key := base64.StdEncoding.EncodeToString(pub)
	write := func(s string) string {
		p := filepath.Join(dir, "hub-time.conf")
		if err := os.WriteFile(p, []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
		return p
	}
	if h, err := LoadHub(filepath.Join(dir, "missing")); h != nil || err != nil {
		t.Errorf("missing file: %v %v", h, err)
	}
	h, err := LoadHub(write("# school hub\nurl=http://khoj.lan/time/v1\nkey=" + key + "\n"))
	if err != nil || h.URL != "http://khoj.lan/time/v1" || !h.Key.Equal(pub) {
		t.Fatalf("good file: %+v %v", h, err)
	}
	for _, bad := range []string{
		"url=http://khoj.lan/time/v1\n",
		"key=" + key + "\n",
		"url=ftp://khoj.lan/\nkey=" + key + "\n",
		"url=http://khoj.lan/t?x=1\nkey=" + key + "\n",
		"url=http://khoj.lan/time/v1\nkey=c2hvcnQ=\n",
		"nonsense\n",
	} {
		if _, err := LoadHub(write(bad)); err == nil {
			t.Errorf("accepted %q", bad)
		}
	}
}
