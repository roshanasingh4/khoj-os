// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package server

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/csv"
	"encoding/json"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/roshanasingh4/khoj-os/fleet/internal/agent"
	"github.com/roshanasingh4/khoj-os/fleet/internal/join"
	"github.com/roshanasingh4/khoj-os/fleet/internal/pdf"
	"github.com/roshanasingh4/khoj-os/fleet/internal/record"
)

var ist = time.FixedZone("IST", 5*3600+1800)

type lab struct {
	school record.School
	key    ed25519.PrivateKey // the hub's
	pcs    [][]record.Envelope
	keys   []ed25519.PrivateKey // the computers'
}

func newLab(t *testing.T, code string, profiles ...string) *lab {
	t.Helper()
	_, key, _ := ed25519.GenerateKey(rand.Reader)
	l := &lab{school: record.School{Code: code, Name: "School " + code, District: "Test", Block: "One"}, key: key}
	end := time.Now().In(ist).AddDate(0, 0, -1).Format("2006-01-02")
	for i, p := range profiles {
		conf := agent.Defaults()
		conf.School = code
		a, err := agent.Simulate(context.Background(), agent.SimOptions{Dir: t.TempDir(), Seat: "Lab PC " + string(rune('1'+i)),
			Conf: conf, Profile: p, Days: 40, End: end, Seed: uint64(i + 1), Loc: ist, Version: "test"})
		if err != nil {
			t.Fatal(err)
		}
		recs, err := a.Records(0)
		if err != nil {
			t.Fatal(err)
		}
		l.pcs = append(l.pcs, recs)
		l.keys = append(l.keys, a.Key)
	}
	return l
}

func (l *lab) bundle(t *testing.T, recs []record.Envelope) []byte {
	t.Helper()
	b := &record.Bundle{Kind: record.KindBundle, MadeAt: time.Now(), School: l.school}
	for _, e := range recs {
		b.Records = append(b.Records, record.Item{R: e, ReceivedAt: time.Now()})
	}
	data, err := record.Seal(b, l.key)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func (l *lab) all() []record.Envelope {
	var out []record.Envelope
	for _, p := range l.pcs {
		out = append(out, p...)
	}
	return out
}

func openStore(t *testing.T) *Store {
	t.Helper()
	s, err := Open(filepath.Join(t.TempDir(), "fleet.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

func kinds(ps []record.Problem) string {
	var k []string
	for _, p := range ps {
		k = append(k, p.Kind)
	}
	return strings.Join(k, ",")
}

func TestImportVerifiesAndDetectsTampering(t *testing.T) {
	ctx := context.Background()
	s := openStore(t)
	l := newLab(t, "S1", "healthy", "power-cuts")
	pc1 := l.pcs[0]

	// Everything but record 5 of the first computer, and with record 8 edited.
	var sent []record.Envelope
	for i, e := range l.all() {
		if i == 4 {
			continue
		}
		if i == 7 {
			e = record.Envelope{Body: bytes.Replace(e.Body, []byte(`"active_minutes":`), []byte(`"active_minutes":1`), 1), Sig: e.Sig}
		}
		sent = append(sent, e)
	}
	res, err := s.Import(ctx, l.bundle(t, sent), "usb", "test", "")
	if err != nil {
		t.Fatal(err)
	}
	if kinds(res.Problems) != record.BadSignature {
		t.Fatalf("problems %q, want bad_signature", kinds(res.Problems))
	}
	if res.New != len(sent)-1 {
		t.Fatalf("new %d, want %d", res.New, len(sent)-1)
	}
	devs, _ := s.Devices(ctx, "S1")
	var d Device
	for _, x := range devs {
		if x.ID == record.DeviceID(ed25519.PublicKey(mustOpen(t, pc1[0]).PubKey)) {
			d = x
		}
	}
	if d.HeadSeq-d.Count != 2 || d.Invalid != 1 {
		t.Fatalf("device: head %d, held %d, invalid %d; want 2 missing and 1 invalid", d.HeadSeq, d.Count, d.Invalid)
	}

	// The same records again add nothing.
	res, _ = s.Import(ctx, l.bundle(t, sent), "usb", "test", "")
	if res.New != 0 || res.Known != len(sent)-1 || res.Repeat {
		t.Fatalf("re-import: new %d known %d repeat %v", res.New, res.Known, res.Repeat)
	}
	// The very same file again is a repeat: no second receipt.
	same := l.bundle(t, sent[:3])
	receipts := func() (n int) {
		_ = s.db.QueryRow(`SELECT count(*) FROM imports`).Scan(&n)
		return n
	}
	_, _ = s.Import(ctx, same, "usb", "test", "")
	before := receipts()
	res, _ = s.Import(ctx, same, "qr", "test", "")
	if !res.Repeat || res.RepeatAt.IsZero() || res.New != 0 || receipts() != before {
		t.Fatalf("same file: repeat %v at %v new %d receipts %d then %d", res.Repeat, res.RepeatAt, res.New, before, receipts())
	}

	// The missing record arrives later and fits.
	res, _ = s.Import(ctx, l.bundle(t, []record.Envelope{pc1[4]}), "usb", "test", "")
	if res.New != 1 || len(res.Problems) != 0 {
		t.Fatalf("late record: %+v", res)
	}

	// A rewritten day, signed again by the same key, is a fork and is not kept.
	b := mustOpen(t, pc1[2])
	b.Usage.Sessions += 3
	forked, err := record.Sign(l.keys[0], b)
	if err != nil {
		t.Fatal(err)
	}
	res, _ = s.Import(ctx, l.bundle(t, []record.Envelope{forked}), "usb", "test", "")
	if kinds(res.Problems) != record.Fork || res.New != 0 {
		t.Fatalf("fork: %q new %d", kinds(res.Problems), res.New)
	}

	// The bundle itself: a record dropped after signing breaks the hub's signature.
	data := l.bundle(t, l.all())
	if _, err := s.Import(ctx, append(data[:len(data)-8:len(data)-8], 0, 0, 0, 0, 0, 0, 0, 0), "usb", "test", ""); err == nil {
		t.Fatal("a damaged bundle imported")
	}

	// Stored records are verified again when read: a hand-edited database shows.
	if _, err := s.db.Exec(`UPDATE records SET body = replace(body, '"sessions":', '"sessions":7') WHERE seq = 3`); err != nil {
		t.Fatal(err)
	}
	_, probs, err := s.Records(ctx, "S1", "")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(kinds(probs), record.BadSignature) {
		t.Fatalf("edited database not noticed: %q", kinds(probs))
	}
}

func mustOpen(t *testing.T, e record.Envelope) *record.Body {
	t.Helper()
	b, err := record.Open(e)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestMovedComputer(t *testing.T) {
	ctx := context.Background()
	s := openStore(t)
	a := newLab(t, "A1", "healthy")
	if _, err := s.Import(ctx, a.bundle(t, a.all()), "usb", "test", ""); err != nil {
		t.Fatal(err)
	}
	// The same computer's records sent again as another school's.
	b := &lab{school: record.School{Code: "B2", Name: "Other"}, key: a.key, pcs: a.pcs, keys: a.keys}
	res, err := s.Import(ctx, b.bundle(t, b.all()), "usb", "test", "")
	if err != nil {
		t.Fatal(err)
	}
	if kinds(res.Problems) != "moved" || res.New != 0 {
		t.Fatalf("moved: %q new %d", kinds(res.Problems), res.New)
	}
	// An upload token works only for its own school.
	tok := NewToken()
	_ = s.AddSchool(ctx, SchoolRow{Code: "B2", Name: "Other"}, tok)
	if code, err := s.SchoolForToken(ctx, tok); err != nil || code != "B2" {
		t.Fatalf("token: %q %v", code, err)
	}
	if _, err := s.Import(ctx, a.bundle(t, a.all()), "upload", "", "B2"); err != ErrWrongSchool {
		t.Fatalf("wrong school: %v", err)
	}
}

func TestWeb(t *testing.T) {
	ctx := context.Background()
	s := openStore(t)
	if err := s.SetUser(ctx, "officer", "short"); err == nil {
		t.Fatal("a short password was accepted")
	}
	if err := s.SetUser(ctx, "officer", "a long enough password"); err != nil {
		t.Fatal(err)
	}
	l := newLab(t, "W1", "healthy", "disk-failing", "power-cuts")
	srv, err := New(s, ist, "Test district", "test")
	if err != nil {
		t.Fatal(err)
	}
	srv.APIToken = "school-dashboard-token-0123"
	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()
	tok := NewToken()
	_ = s.AddSchool(ctx, SchoolRow{Code: "W1", Name: "School W1"}, tok)
	defer testSchoolAPI(t, ts.URL, srv.APIToken)

	// Upload API.
	post := func(token string) int {
		req, _ := http.NewRequest("POST", ts.URL+"/api/v1/bundles", bytes.NewReader(l.bundle(t, l.all())))
		req.Header.Set("Authorization", "Bearer "+token)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		return resp.StatusCode
	}
	if c := post("kft_nope"); c != http.StatusUnauthorized {
		t.Fatalf("bad token: %d", c)
	}
	if c := post(tok); c != http.StatusOK {
		t.Fatalf("upload: %d", c)
	}

	jar, _ := cookiejar.New(nil)
	cl := &http.Client{Jar: jar}
	get := func(path string) (int, string, http.Header) {
		resp, err := cl.Get(ts.URL + path)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		b, _ := io.ReadAll(resp.Body)
		return resp.StatusCode, string(b), resp.Header
	}
	if _, body, _ := get("/"); !strings.Contains(body, `name="password"`) {
		t.Fatal("not sent to sign in")
	}
	if code, body, _ := get("/verification"); code != 200 || !strings.Contains(body, "cannot prove") {
		t.Fatalf("verification page: %d", code)
	}
	resp, err := cl.PostForm(ts.URL+"/login", url.Values{"name": {"officer"}, "password": {"wrong password!"}})
	if err != nil || resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("wrong password: %v %d", err, resp.StatusCode)
	}
	resp.Body.Close()
	resp, err = cl.PostForm(ts.URL+"/login", url.Values{"name": {"officer"}, "password": {"a long enough password"}})
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("sign in: %v", err)
	}
	resp.Body.Close()

	code, body, hdr := get("/")
	if code != 200 || !strings.Contains(body, "School W1") {
		t.Fatalf("overview: %d", code)
	}
	if !strings.Contains(hdr.Get("Content-Security-Policy"), "script-src 'self'") {
		t.Fatal("no CSP")
	}
	if strings.Contains(body, "<script>") {
		t.Fatal("inline script")
	}
	for _, path := range []string{"/schools/W1", "/schools/W1?days=7", "/schools/W1?days=90", "/import"} {
		if code, body, _ := get(path); code != 200 || strings.Contains(body, "template error") {
			t.Fatalf("%s: %d", path, code)
		}
	}
	_, body, _ = get("/schools/W1")
	m := regexp.MustCompile(`/schools/W1/pcs/([0-9a-f]{16})`).FindStringSubmatch(body)
	if m == nil {
		t.Fatal("no computer links")
	}
	if code, _, _ := get("/schools/W1/pcs/" + m[1]); code != 200 {
		t.Fatalf("pc page: %d", code)
	}
	if !strings.Contains(body, "SMART") && !strings.Contains(body, "disk") {
		t.Fatal("the failing disk is not shown")
	}
	// Hindi.
	if code, _, _ := get("/lang/hi?next=/schools/W1"); code != 200 {
		t.Fatalf("lang: %d", code)
	}
	if _, body, _ := get("/schools/W1"); !strings.Contains(body, `lang="hi"`) {
		t.Fatal("not in Hindi")
	}

	// Exports.
	_, csvBody, hdr := get("/schools/W1/days.csv")
	if !strings.HasPrefix(hdr.Get("Content-Type"), "text/csv") {
		t.Fatalf("csv type %q", hdr.Get("Content-Type"))
	}
	rows, err := csv.NewReader(strings.NewReader(strings.TrimPrefix(csvBody, "\ufeff"))).ReadAll()
	if err != nil || len(rows) < 10 || rows[0][0] != "school_code" {
		t.Fatalf("csv: %d rows, %v", len(rows), err)
	}
	if _, schoolsCSV, _ := get("/export/schools.csv"); !strings.Contains(schoolsCSV, "W1") {
		t.Fatal("schools csv")
	}
	_, pdfBody, _ := get("/schools/W1/report.pdf")
	att, err := pdf.Extract([]byte(pdfBody))
	if err != nil {
		t.Fatal(err)
	}
	b, _, err := record.OpenBundle(att)
	if err != nil || len(b.Records) == 0 {
		t.Fatalf("attached bundle: %v", err)
	}
	if _, probs := record.VerifyChain(b.Envelopes()); len(probs) != 0 {
		t.Fatalf("export does not verify: %v", probs)
	}
	if _, d, _ := get("/export/report.pdf"); !strings.HasPrefix(d, "%PDF-") {
		t.Fatal("district pdf")
	}

	// Adding a school from the page gives a join code that uploads work with.
	if code, _, _ := get("/lang/en?next=/"); code != 200 {
		t.Fatalf("lang: %d", code)
	}
	if code, body, _ := get("/schools/new"); code != 200 || !strings.Contains(body, `name="computers"`) {
		t.Fatalf("add school page: %d", code)
	}
	_, body, _ = get("/schools/new")
	csrf := regexp.MustCompile(`name="csrf" value="([^"]+)"`).FindStringSubmatch(body)
	if csrf == nil {
		t.Fatal("no csrf token in the form")
	}
	resp, err = cl.PostForm(ts.URL+"/schools", url.Values{"csrf": {csrf[1]}, "code": {"bad code!"}, "name": {"X"}})
	if err != nil || resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("bad school code: %v %d", err, resp.StatusCode)
	}
	resp.Body.Close()
	resp, err = cl.PostForm(ts.URL+"/schools", url.Values{"csrf": {csrf[1]}, "code": {"W2"}, "name": {"School W2"},
		"district": {"Test"}, "block": {"Two"}, "computers": {"5"}})
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("add school: %v", err)
	}
	jb, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	jm := regexp.MustCompile(`kfj1\.[A-Za-z0-9_-]+`).FindString(string(jb))
	jc, err := join.Parse(jm)
	if err != nil || jc.School != "W2" || jc.Server != ts.URL || !strings.HasPrefix(jc.Token, "kft_") {
		t.Fatalf("join code %q: %+v %v", jm, jc, err)
	}
	l2 := newLab(t, "W2", "healthy", "healthy")
	req, _ := http.NewRequest("POST", ts.URL+"/api/v1/bundles", bytes.NewReader(l2.bundle(t, l2.all())))
	req.Header.Set("Authorization", "Bearer "+jc.Token)
	if r2, err := http.DefaultClient.Do(req); err != nil || r2.StatusCode != 200 {
		t.Fatalf("upload with the join code's token: %v", err)
	} else {
		r2.Body.Close()
	}
	srv.invalidate()
	if _, body, _ := get("/schools/W2"); !strings.Contains(body, "2 of 5 computers joined") {
		t.Fatal("joined count not shown")
	}
	if _, body, _ := get("/"); !strings.Contains(body, "Computers joined") {
		t.Fatal("joined total not shown")
	}
	// A new join code stops the old token.
	resp, err = cl.PostForm(ts.URL+"/schools/W2/join", url.Values{"csrf": {csrf[1]}, "token": {"new"}})
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("new join code: %v", err)
	}
	resp.Body.Close()
	if sc, err := s.SchoolForToken(ctx, jc.Token); err == nil || sc != "" {
		t.Fatal("the old token still works")
	}

	// A form post without the CSRF token is refused.
	resp, err = cl.PostForm(ts.URL+"/import", url.Values{"frames": {"KF1/00000000/1/1/AA"}})
	if err != nil || resp.StatusCode != http.StatusForbidden {
		t.Fatalf("csrf: %v %d", err, resp.StatusCode)
	}
	resp.Body.Close()
}

func TestCSVSafe(t *testing.T) {
	for in, want := range map[string]string{"=SUM(A1)": "'=SUM(A1)", "+1": "'+1", "Lab PC 1": "Lab PC 1", "@x": "'@x"} {
		if got := csvSafe(in); got != want {
			t.Errorf("csvSafe(%q) = %q", in, got)
		}
	}
}

// testSchoolAPI checks the calls school/ makes (run after the upload).
func testSchoolAPI(t *testing.T, base, token string) {
	call := func(path, tok string) (int, []byte) {
		req, _ := http.NewRequest("GET", base+path, nil)
		if tok != "" {
			req.Header.Set("Authorization", "Bearer "+tok)
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		b, _ := io.ReadAll(resp.Body)
		return resp.StatusCode, b
	}
	if c, _ := call("/api/fleet/v1/devices?school=W1", ""); c != http.StatusUnauthorized {
		t.Errorf("no token: %d", c)
	}
	if c, _ := call("/api/fleet/v1/devices?school=W1", "wrong-token-wrong-token"); c != http.StatusUnauthorized {
		t.Errorf("wrong token: %d", c)
	}
	if c, _ := call("/api/fleet/v1/devices?school=NOPE", token); c != http.StatusNotFound {
		t.Errorf("unknown school: %d", c)
	}
	c, b := call("/api/fleet/v1/devices?school=W1", token)
	var devs struct {
		Devices []struct {
			DeviceID, Seat, Health string
			Issues                 []string
		}
	}
	if c != 200 || json.Unmarshal(b, &devs) != nil || len(devs.Devices) != 3 {
		t.Fatalf("devices: %d %s", c, b)
	}
	failing := 0
	for _, d := range devs.Devices {
		if d.Health == "failing" {
			failing++
		}
	}
	if failing == 0 {
		t.Errorf("the computer with a failing disk is not failing: %s", b)
	}
	from := time.Now().In(ist).AddDate(0, 0, -14).Format("2006-01-02")
	to := time.Now().In(ist).AddDate(0, 0, -1).Format("2006-01-02")
	c, b = call("/api/fleet/v1/reports/verified.json?school=W1&from="+from+"&to="+to, token)
	var rep struct {
		From, To  string
		Computers []any
	}
	if c != 200 || json.Unmarshal(b, &rep) != nil || len(rep.Computers) != 3 {
		t.Fatalf("verified.json: %d %s", c, b)
	}
	if c, _ := call("/api/fleet/v1/reports/verified.json?school=W1&from=2026-13-01", token); c != http.StatusBadRequest {
		t.Errorf("bad period: %d", c)
	}
	c, b = call("/api/fleet/v1/reports/verified.pdf?school=W1&from="+from+"&to="+to, token)
	if c != 200 {
		t.Fatalf("verified.pdf: %d", c)
	}
	att, err := pdf.Extract(b)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := record.OpenBundle(att); err != nil {
		t.Fatal(err)
	}
}
