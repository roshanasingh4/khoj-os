// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package collector

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/roshanasingh4/khoj-os/fleet/internal/agent"
	"github.com/roshanasingh4/khoj-os/fleet/internal/join"
	"github.com/roshanasingh4/khoj-os/fleet/internal/pdf"
	"github.com/roshanasingh4/khoj-os/fleet/internal/qrseq"
	"github.com/roshanasingh4/khoj-os/fleet/internal/record"
	"github.com/roshanasingh4/khoj-os/fleet/internal/server"
)

var ist = time.FixedZone("IST", 5*3600+1800)

func newCollector(t *testing.T) *Collector {
	t.Helper()
	_, key, _ := ed25519.GenerateKey(rand.Reader)
	c := &Collector{Dir: t.TempDir(), Key: key, Loc: ist, Seat: "Teacher PC",
		School: record.School{Code: "09120100101", Name: "Test School", District: "Test", Block: "Block 1"}}
	if err := c.Load(); err != nil {
		t.Fatal(err)
	}
	return c
}

func sim(t *testing.T, seat, profile string, seed uint64) *agent.Agent {
	t.Helper()
	conf := agent.Defaults()
	conf.School = "09120100101"
	end := time.Now().In(ist).AddDate(0, 0, -1).Format("2006-01-02")
	a, err := agent.Simulate(context.Background(), agent.SimOptions{Dir: t.TempDir(), Seat: seat, Conf: conf, Profile: profile,
		Days: 30, End: end, Seed: seed, Loc: ist, Version: "test"})
	if err != nil {
		t.Fatal(err)
	}
	return a
}

func TestPushExportAndUpload(t *testing.T) {
	c := newCollector(t)
	lan := httptest.NewServer(c.LAN())
	defer lan.Close()
	pcs := []*agent.Agent{sim(t, "Lab PC 1", "healthy", 1), sim(t, "Lab PC 2", "power-cuts", 2), sim(t, "Lab PC 3", "disk-failing", 3)}
	total := 0
	for _, a := range pcs {
		res, err := a.Push(context.Background(), lan.URL)
		if err != nil {
			t.Fatal(err)
		}
		if res.Accepted != res.Sent || res.Head != a.Head().Seq {
			t.Fatalf("%s: sent %d accepted %d head %d, want %d", a.Conf.Seat, res.Sent, res.Accepted, res.Head, a.Head().Seq)
		}
		total += res.Accepted
		// A second push sends nothing new.
		if res, err := a.Push(context.Background(), lan.URL); err != nil || res.Sent != 0 {
			t.Fatalf("second push: %+v %v", res, err)
		}
	}

	// It survives a restart.
	c2 := &Collector{Dir: c.Dir, Key: c.Key, Loc: ist, School: c.School, Seat: c.Seat}
	if err := c2.Load(); err != nil {
		t.Fatal(err)
	}
	data, _, n, err := c2.Bundle("", nil)
	if err != nil || n != total {
		t.Fatalf("bundle: %d records, want %d (%v)", n, total, err)
	}
	b, info, err := record.OpenBundle(data)
	if err != nil || !info.Signed || info.SignerID != record.DeviceID(c.Key.Public().(ed25519.PublicKey)) {
		t.Fatalf("open bundle: %+v %v", info, err)
	}
	if _, probs := record.VerifyChain(b.Envelopes()); len(probs) != 0 {
		t.Fatalf("problems: %+v", probs)
	}
	if len(b.Status) != 3 {
		t.Fatalf("%d status records, want 3", len(b.Status))
	}

	// QR frames rebuild the same bundle.
	frames, err := c2.QRFrames(7)
	if err != nil {
		t.Fatal(err)
	}
	joined, err := qrseq.Join(frames)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := record.OpenBundle(joined); err != nil {
		t.Fatal(err)
	}

	// The PDF carries the bundle.
	doc, _, err := c2.Report(30)
	if err != nil {
		t.Fatal(err)
	}
	att, err := pdf.Extract(doc)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := record.OpenBundle(att); err != nil {
		t.Fatal(err)
	}

	// Upload to a server: everything once, then only what is new.
	st, err := server.Open(filepath.Join(t.TempDir(), "fleet.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	tok := server.NewToken()
	if err := st.AddSchool(context.Background(), server.SchoolRow{Code: c.School.Code, Name: c.School.Name}, tok); err != nil {
		t.Fatal(err)
	}
	srv, err := server.New(st, ist, "Test district", "test")
	if err != nil {
		t.Fatal(err)
	}
	web := httptest.NewServer(srv.Handler())
	defer web.Close()
	if _, err := c2.Upload(context.Background(), web.URL, "kft_wrong"); err == nil {
		t.Fatal("upload with a wrong token worked")
	}
	up, err := c2.Upload(context.Background(), web.URL, tok)
	if err != nil || up.New != total {
		t.Fatalf("upload: %+v %v", up, err)
	}
	if up, err = c2.Upload(context.Background(), web.URL, tok); err != nil || up.New != 0 {
		t.Fatalf("second upload: %+v %v", up, err)
	}
	devs, _ := st.Devices(context.Background(), c.School.Code)
	if len(devs) != 3 {
		t.Fatalf("server knows %d computers, want 3", len(devs))
	}
}

func TestRefusesTamperedAndForked(t *testing.T) {
	c := newCollector(t)
	a := sim(t, "Lab PC 1", "healthy", 4)
	recs, _ := a.Records(0)
	if len(recs) < 5 {
		t.Fatalf("only %d records", len(recs))
	}
	var lines [][]byte
	for _, e := range recs[:4] {
		lines = append(lines, bytes.TrimSpace(e.MarshalLine()))
	}
	if n, rej, err := c.Add(lines); err != nil || n != 4 || len(rej) != 0 {
		t.Fatalf("add: %d %v %v", n, rej, err)
	}

	// An edited record: more minutes than were used.
	e := recs[4]
	edited := record.Envelope{Body: bytes.Replace(e.Body, []byte(`"sessions":`), []byte(`"sessions":9`), 1), Sig: e.Sig}
	if _, rej, _ := c.Add([][]byte{bytes.TrimSpace(edited.MarshalLine())}); len(rej) != 1 {
		t.Fatalf("an edited record was accepted")
	}
	// A different record 3, signed by the same key.
	b, _ := record.Open(recs[2])
	b.Usage.ActiveMinutes++
	if b.Usage.ActiveMinutes > b.Usage.OnMinutes {
		b.Usage.OnMinutes = b.Usage.ActiveMinutes
	}
	forked, err := record.Sign(a.Key, b)
	if err != nil {
		t.Fatal(err)
	}
	if _, rej, _ := c.Add([][]byte{bytes.TrimSpace(forked.MarshalLine())}); len(rej) != 1 || !strings.Contains(rej[0].Reason, "already held") {
		t.Fatalf("a fork was accepted: %v", rej)
	}
	// What was refused travels in the bundle.
	data, _, _, _ := c.Bundle("", nil)
	bd, _, err := record.OpenBundle(data)
	if err != nil || len(bd.Rejected) != 2 {
		t.Fatalf("rejected in bundle: %d %v", len(bd.Rejected), err)
	}
	// A gap is accepted (the district sees it as missing records).
	if n, rej, _ := c.Add([][]byte{bytes.TrimSpace(recs[len(recs)-1].MarshalLine())}); n != 1 || len(rej) != 0 {
		t.Fatalf("a later record was refused: %v", rej)
	}
}

func TestLANRefusesPublicAndDenied(t *testing.T) {
	c := newCollector(t)
	h := c.LAN()
	for _, addr := range []string{"8.8.8.8:1234", "10.42.0.20:5555"} {
		_, n, _ := netParse("10.42.0.0/24")
		c.Deny = append(c.Deny[:0], n)
		r := httptest.NewRequest("GET", "/v1/head?device=0123456789abcdef", nil)
		r.RemoteAddr = addr
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != http.StatusForbidden {
			t.Errorf("%s: %d, want 403", addr, w.Code)
		}
	}
	r := httptest.NewRequest("GET", "/v1/head?device=0123456789abcdef", nil)
	r.RemoteAddr = "192.168.1.20:5555"
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != http.StatusOK {
		t.Errorf("lab address: %d, want 200", w.Code)
	}
}

func TestPageGuards(t *testing.T) {
	c := newCollector(t)
	a := sim(t, "Lab PC 1", "healthy", 5)
	recs, _ := a.Records(0)
	var lines [][]byte
	for _, e := range recs {
		lines = append(lines, bytes.TrimSpace(e.MarshalLine()))
	}
	if _, _, err := c.Add(lines); err != nil {
		t.Fatal(err)
	}
	mounts := filepath.Join(t.TempDir(), "mounts")
	stick := t.TempDir()
	_ = os.WriteFile(mounts, []byte("/dev/sdb1 /media/khoj/STICK vfat rw,nosuid 0 0\n"), 0o644)
	p := &Page{C: c, Mounts: mounts, Token: func() string { return "" }, Version: "test"}
	h := p.Handler()
	get := func(host, path string) *httptest.ResponseRecorder {
		r := httptest.NewRequest("GET", path, nil)
		r.Host = host
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	if w := get("127.0.0.1:8763", "/"); w.Code != 200 || !strings.Contains(w.Body.String(), "Lab PC 1") {
		t.Fatalf("page: %d", w.Code)
	}
	if w := get("evil.example:8763", "/"); w.Code != http.StatusMisdirectedRequest {
		t.Fatalf("foreign host: %d", w.Code)
	}
	if w := get("127.0.0.1:8763", "/qr"); w.Code != 200 || !strings.Contains(w.Body.String(), "/qr/1.png") {
		t.Fatalf("qr page: %d", w.Code)
	}
	if w := get("127.0.0.1:8763", "/qr/1.png"); w.Code != 200 || w.Header().Get("Content-Type") != "image/png" {
		t.Fatalf("qr png: %d", w.Code)
	}
	if w := get("127.0.0.1:8763", "/report.pdf"); w.Code != 200 || !bytes.HasPrefix(w.Body.Bytes(), []byte("%PDF-")) {
		t.Fatalf("pdf: %d", w.Code)
	}
	// A write from another origin is refused.
	r := httptest.NewRequest("POST", "/usb", strings.NewReader("stick=/media/khoj/STICK"))
	r.Host = "127.0.0.1:8763"
	r.Header.Set("Origin", "http://evil.example")
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != http.StatusForbidden {
		t.Fatalf("cross-origin post: %d", w.Code)
	}
	// Saving goes only to a listed stick.
	if Sticks(mounts)[0] != "/media/khoj/STICK" {
		t.Fatalf("sticks: %v", Sticks(mounts))
	}
	files, err := c.SaveTo(stick)
	if err != nil || len(files) != 2 {
		t.Fatalf("save: %v %v", files, err)
	}
	f, _ := os.Open(files[0])
	head, _ := io.ReadAll(io.LimitReader(f, 2))
	f.Close()
	if !bytes.Equal(head, []byte{0x1f, 0x8b}) {
		t.Fatalf("bundle is not gzip")
	}
}

func netParse(s string) (any, *net.IPNet, error) {
	_, n, err := net.ParseCIDR(s)
	return nil, n, err
}

// A teacher pastes the district's join code on the hub's page: it is kept,
// the reports go up at once, and the upload button appears.
func TestJoinFromPage(t *testing.T) {
	ctx := context.Background()
	st, err := server.Open(filepath.Join(t.TempDir(), "fleet.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	tok := server.NewToken()
	if err := st.AddSchool(ctx, server.SchoolRow{Code: "09120100101", Name: "Test School", Computers: 2}, tok); err != nil {
		t.Fatal(err)
	}
	srv, err := server.New(st, ist, "Test", "test")
	if err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()

	c := newCollector(t)
	a := sim(t, "Lab PC 1", "healthy", 3)
	recs, _ := a.Records(0)
	var lines [][]byte
	for _, e := range recs {
		lines = append(lines, bytes.TrimSpace(e.MarshalLine()))
	}
	if _, _, err := c.Add(lines); err != nil {
		t.Fatal(err)
	}
	p := &Page{C: c, Token: func() string { return "" }, Version: "test"}
	h := p.Handler()
	post := func(code string) string {
		r := httptest.NewRequest("POST", "/join", strings.NewReader(url.Values{"code": {code}}.Encode()))
		r.Host = "127.0.0.1:8763"
		r.Header.Set("Origin", "http://127.0.0.1:8763")
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w.Body.String()
	}
	page := func() string {
		r := httptest.NewRequest("GET", "/", nil)
		r.Host = "127.0.0.1:8763"
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w.Body.String()
	}
	if b := page(); !strings.Contains(b, `action="/join"`) || strings.Contains(b, `action="/upload"`) {
		t.Fatal("no join form before joining")
	}
	if b := post("not a code"); !strings.Contains(b, "That is not a join code") {
		t.Fatal("a bad code was taken")
	}
	other := join.Make(join.Code{Server: ts.URL, School: "OTHER", Token: tok})
	if b := post(other); !strings.Contains(b, "for another school") {
		t.Fatal("another school's code was taken")
	}
	if _, ok := c.District(); ok {
		t.Fatal("a refused code was kept")
	}
	good := join.Make(join.Code{Server: ts.URL, School: "09120100101", Name: "Test School", Token: tok})
	if b := post(good); !strings.Contains(b, "Connected to the district") {
		t.Fatalf("join: %s", b)
	}
	d, ok := c.District()
	if !ok || d.Server != ts.URL || d.Token != tok {
		t.Fatalf("kept %+v %v", d, ok)
	}
	fi, err := os.Stat(filepath.Join(c.Dir, "district.json"))
	if err != nil || fi.Mode().Perm() != 0o600 {
		t.Fatalf("district.json: %v %v", fi, err)
	}
	devs, err := st.Devices(ctx, "09120100101")
	if err != nil || len(devs) != 1 {
		t.Fatalf("server has %d computers, %v", len(devs), err)
	}
	if b := page(); !strings.Contains(b, `action="/upload"`) || !strings.Contains(b, ts.URL) {
		t.Fatal("no upload button after joining")
	}
	if srvURL, tk := c.Target("", ""); srvURL != ts.URL || tk != tok {
		t.Fatalf("target %q", srvURL)
	}
	// The QR page names the district's import page.
	r := httptest.NewRequest("GET", "/qr", nil)
	r.Host = "127.0.0.1:8763"
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if !strings.Contains(w.Body.String(), ts.URL+"/import") || !strings.Contains(w.Body.String(), `data-qr="toggle"`) {
		t.Fatal("qr page lacks the district address or controls")
	}
}
