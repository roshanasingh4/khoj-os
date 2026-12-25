package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/roshanasingh4/khoj-os/installer/internal/disk"
	"github.com/roshanasingh4/khoj-os/installer/internal/job"
)

func testServer(t *testing.T, test *testConfig) (*server, http.Handler) {
	t.Helper()
	b, err := os.ReadFile("testdata/lsblk.json")
	if err != nil {
		t.Fatal(err)
	}
	list := func(context.Context) ([]disk.Disk, error) {
		n, err := disk.Parse(b)
		if err != nil {
			return nil, err
		}
		return disk.Evaluate(n, disk.Env{BootSources: []string{"/dev/sda3"}, MinBytes: 15e9}), nil
	}
	s := &server{
		job:  job.New(job.Config{DryRun: true, ListDisks: list, DryRunCopy: 200 * time.Millisecond}),
		list: list, www: fstest.MapFS{"index.html": {Data: []byte("<!doctype html>")}}, shared: t.TempDir(),
		dryRun: true, test: test, power: func(string) error { return nil }, lang: newLangStore(""),
	}
	return s, s.routes()
}

func do(h http.Handler, method, url, body string, hdr ...string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, url, strings.NewReader(body))
	r.Host = "127.0.0.1:8746"
	if body != "" {
		r.Header.Set("Content-Type", "application/json")
	}
	for i := 0; i+1 < len(hdr); i += 2 {
		if hdr[i] == "Host" {
			r.Host = hdr[i+1]
		} else {
			r.Header.Set(hdr[i], hdr[i+1])
		}
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

func diskID(t *testing.T, h http.Handler, path string) string {
	var v struct{ Disks []disk.Disk }
	if err := json.Unmarshal(do(h, "GET", "/api/disks", "").Body.Bytes(), &v); err != nil {
		t.Fatal(err)
	}
	d, ok := disk.Find(v.Disks, path)
	if !ok {
		t.Fatalf("no %s", path)
	}
	return d.ID
}

func TestGuard(t *testing.T) {
	_, h := testServer(t, nil)
	if c := do(h, "GET", "/api/state", "", "Host", "evil.example:8746").Code; c != 421 {
		t.Errorf("foreign host: %d", c)
	}
	w := do(h, "GET", "/", "")
	if w.Code != 200 || !strings.Contains(w.Header().Get("Content-Security-Policy"), "script-src 'self'") ||
		w.Header().Get("Cross-Origin-Embedder-Policy") != "require-corp" {
		t.Errorf("home: %d %v", w.Code, w.Header())
	}
	body := `{"path":"/dev/vda","id":"x","confirm":"erase /dev/vda"}`
	if c := do(h, "POST", "/api/install", body, "Origin", "http://127.0.0.1:8730").Code; c != 403 {
		t.Errorf("other origin: %d", c)
	}
	r := httptest.NewRequest("POST", "/api/install", strings.NewReader(body))
	r.Host = "127.0.0.1:8746"
	r.Header.Set("Content-Type", "text/plain")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, r)
	if rec.Code != 415 {
		t.Errorf("text/plain: %d", rec.Code)
	}
	if c := do(h, "POST", "/api/test/mark", `{"screen":"x"}`).Code; c != 404 {
		t.Errorf("mark outside the test: %d", c)
	}
}

func TestInstallFlow(t *testing.T) {
	s, h := testServer(t, &testConfig{Serial: "KHOJTEST01", Lang: "en"})
	vda := diskID(t, h, "/dev/vda")
	sda := diskID(t, h, "/dev/sda")
	cases := []struct {
		body string
		code int
		err  string
	}{
		{`{"path":"/dev/vda","id":"` + vda + `"}`, 400, "not_confirmed"},
		{`{"path":"/dev/vda","id":"` + vda + `","confirm":"erase /dev/sdb"}`, 400, "not_confirmed"},
		{`{"path":"/dev/sda","id":"` + sda + `","confirm":"erase /dev/sda"}`, 409, "refused"},
		{`{"path":"/dev/vda","id":"` + sda + `","confirm":"erase /dev/vda"}`, 409, "disk_changed"},
	}
	for _, c := range cases {
		w := do(h, "POST", "/api/install", c.body)
		if w.Code != c.code || !strings.Contains(w.Body.String(), c.err) {
			t.Errorf("%s: %d %s", c.body, w.Code, w.Body)
		}
	}
	if w := do(h, "POST", "/api/install", `{"path":"/dev/vda","id":"`+vda+`","confirm":"erase /dev/vda"}`); w.Code != 202 {
		t.Fatalf("install: %d %s", w.Code, w.Body)
	}
	if c := do(h, "POST", "/api/power", `{"action":"reboot"}`).Code; c != 409 {
		t.Errorf("reboot during the install: %d", c)
	}
	dl := time.Now().Add(10 * time.Second)
	for s.job.Status().State == "running" && time.Now().Before(dl) {
		time.Sleep(50 * time.Millisecond)
	}
	if st := s.job.Status().State; st != "done" {
		t.Fatalf("state %s", st)
	}
	if c := do(h, "POST", "/api/power", `{"action":"reboot"}`).Code; c != 202 {
		t.Errorf("reboot: %d", c)
	}
	if c := do(h, "POST", "/api/test/mark", `{"screen":"disks"}`).Code; c != 204 {
		t.Errorf("mark: %d", c)
	}
	if c := do(h, "POST", "/api/test/mark", `{"screen":"../x"}`).Code; c != 400 {
		t.Errorf("bad mark: %d", c)
	}
}

func TestLangStore(t *testing.T) {
	p := filepath.Join(t.TempDir(), "khoj", "installer-lang")
	s := newLangStore(p)
	if s.get() != "" || s.set("xx") == nil {
		t.Fatal("empty store or unknown language accepted")
	}
	if err := s.set("ta"); err != nil {
		t.Fatal(err)
	}
	if got := newLangStore(p).get(); got != "ta" {
		t.Errorf("remembered %q", got)
	}
	if err := os.WriteFile(p, []byte("<script>\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := newLangStore(p).get(); got != "" {
		t.Errorf("a bad file gave %q", got)
	}
	var none *langStore
	if none.get() != "" {
		t.Error("nil store")
	}

	_, h := testServer(t, nil)
	if w := do(h, "POST", "/api/lang", `{"lang":"xx"}`); w.Code != 400 {
		t.Errorf("unknown language: %d", w.Code)
	}
	if w := do(h, "POST", "/api/lang", `{"lang":"kn"}`); w.Code != 204 {
		t.Errorf("set: %d %s", w.Code, w.Body)
	}
	if w := do(h, "GET", "/api/state", ""); !strings.Contains(w.Body.String(), `"lang":"kn"`) {
		t.Errorf("state: %s", w.Body)
	}
}

func TestParseTestAndBootArgs(t *testing.T) {
	if c := parseTest("KHOJTEST01:hi"); c == nil || c.Serial != "KHOJTEST01" || c.Lang != "hi" {
		t.Errorf("%+v", c)
	}
	if c := parseTest("A:ta"); c.Lang != "ta" {
		t.Errorf("tamil: %+v", c)
	}
	if c := parseTest("A:xx"); c.Lang != "en" {
		t.Errorf("unknown language: %+v", c)
	}
	if parseTest("") != nil || parseTest(":hi") != nil {
		t.Error("empty test flag accepted")
	}
	if v := argValue("root=UUID=1 khoj.live khoj.installer.test=A:en", "khoj.installer.test"); v != "A:en" {
		t.Errorf("%q", v)
	}
}
