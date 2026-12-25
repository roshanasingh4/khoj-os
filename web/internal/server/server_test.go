package server

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/roshanasingh4/khoj-os/web/internal/system"
)

func write(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

type fakeSystem struct {
	lastAction string
	lastSSID   string
}

func (f *fakeSystem) Status(context.Context) system.Status {
	k := "wifi"
	return system.Status{Network: system.Network{State: "connected", Kind: &k}, Power: system.Power{CanPowerOff: true}}
}
func (f *fakeSystem) WiFiNetworks(context.Context) (system.WiFi, error) {
	return system.WiFi{Available: true, Networks: []system.WiFiNetwork{{SSID: "Home", Strength: 80, Secure: true}}}, nil
}
func (f *fakeSystem) WiFiConnect(_ context.Context, ssid, pw string) error {
	f.lastSSID = ssid
	if ssid == "missing" {
		return system.ErrNotFound
	}
	return nil
}
func (f *fakeSystem) WiFiForget(_ context.Context, ssid string) error {
	f.lastSSID = ssid
	if ssid != "Home" {
		return system.ErrNotFound
	}
	return nil
}
func (f *fakeSystem) SetVolume(_ context.Context, p *int, m *bool) (system.Volume, error) {
	v := system.Volume{Percent: 50}
	if p != nil {
		v.Percent = *p
	}
	return v, nil
}
func (f *fakeSystem) PowerAction(_ context.Context, a string) error { f.lastAction = a; return nil }

type env struct {
	srv     *httptest.Server
	policyd *httptest.Server
	state   string // JSON returned by the fake policyd
	sys     *fakeSystem
	www     string
}

func newEnv(t *testing.T, withSetup bool) *env {
	t.Helper()
	e := &env{state: `{"onboarded":true,"device_name":"Lab PC 4"}`, sys: &fakeSystem{}}
	e.policyd = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v1/state":
			w.Header().Set("Content-Type", "application/json")
			io.WriteString(w, e.state)
		case "/v1/echo", "/api/classroom/state", "/v1/impact", "/v1/impact/practice", "/v1/impact/day", "/v1/impact/other",
			"/v1/voices/install", "/v1/focus":
			b, _ := io.ReadAll(r.Body)
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(map[string]string{"method": r.Method, "path": r.URL.Path, "query": r.URL.RawQuery,
				"body": string(b), "cookie": r.Header.Get("Cookie")})
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(e.policyd.Close)
	dir := t.TempDir()
	e.www = filepath.Join(dir, "www")
	write(t, filepath.Join(e.www, "index.html"), "<!doctype html><title>home</title>")
	write(t, filepath.Join(e.www, "shared", "khoj-os.css"), ":root{}")
	write(t, filepath.Join(e.www, "guardian", "index.html"), "guardian")
	write(t, filepath.Join(e.www, "blocked", "index.html"), "blocked")
	write(t, filepath.Join(e.www, ".secret"), "no")
	write(t, filepath.Join(e.www, "nolist", "a.txt"), "a")
	if withSetup {
		write(t, filepath.Join(e.www, "setup", "index.html"), "setup")
	}
	write(t, filepath.Join(dir, "outside.txt"), "outside")
	books := filepath.Join(dir, "books")
	write(t, filepath.Join(books, "index", "manifest.json"), `[{"cls":6}]`)
	write(t, filepath.Join(books, "pdf", "fecu101.pdf"), "%PDF-1.4 fake")
	apps := filepath.Join(dir, "apps.d")
	write(t, filepath.Join(apps, "khoj-lifeskills.json"), `{"id":"khoj-lifeskills","url":"http://127.0.0.1:8739/",
		"shell_path":"/life-skills/","name":{"en":"Life skills","hi":"जीवन कौशल"},"category":"skills","offline":true}`)
	write(t, filepath.Join(apps, "evil.json"), `{"id":"evil","url":"https://example.com/","name":{"en":"Evil"}}`)
	write(t, filepath.Join(apps, "broken.json"), `{`)
	pu, _ := url.Parse(e.policyd.URL)
	// The fake policyd also stands in for the life skills app (its /v1/echo shows what arrived).
	write(t, filepath.Join(dir, "a11y", "keys", "index.html"), "keys")
	proxies := []Proxy{{Prefix: "/api/a11y", Target: pu, Strip: true}, {Prefix: "/api/classroom", Target: pu},
		{Prefix: "/api/tts", Target: pu, Strip: true},
		{Prefix: "/api/fleet", Target: pu, Strip: true, Only: []string{"GET /v1/impact", "POST /v1/impact/practice", "POST /v1/impact/day"}}}
	mounts := []Mount{{Prefix: "/a11y", Dir: filepath.Join(dir, "a11y")}, {Prefix: "/classroom", Dir: filepath.Join(dir, "missing")}}
	s, err := New(Config{WWW: e.www, Books: books, Policyd: pu, LifeSkills: pu, AppsDir: apps, System: e.sys, Proxies: proxies, Mounts: mounts})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	e.srv = httptest.NewServer(s)
	t.Cleanup(e.srv.Close)
	return e
}

var noRedirect = &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

func (e *env) get(t *testing.T, path string, hdr ...string) (*http.Response, string) {
	t.Helper()
	req, _ := http.NewRequest("GET", e.srv.URL+path, nil)
	for i := 0; i+1 < len(hdr); i += 2 {
		req.Header.Set(hdr[i], hdr[i+1])
	}
	res, err := noRedirect.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(res.Body)
	return res, string(b)
}

func (e *env) post(t *testing.T, path, body string, hdr ...string) (*http.Response, string) {
	t.Helper()
	req, _ := http.NewRequest("POST", e.srv.URL+path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	for i := 0; i+1 < len(hdr); i += 2 {
		req.Header.Set(hdr[i], hdr[i+1])
	}
	res, err := noRedirect.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(res.Body)
	return res, string(b)
}

func TestHomeWhenOnboarded(t *testing.T) {
	e := newEnv(t, true)
	res, body := e.get(t, "/")
	if res.StatusCode != 200 || !strings.Contains(body, "home") {
		t.Fatalf("got %d %q", res.StatusCode, body)
	}
}

func TestRedirectToSetupWhenNotOnboarded(t *testing.T) {
	e := newEnv(t, true)
	e.state = `{"onboarded":false}`
	res, _ := e.get(t, "/")
	if res.StatusCode != http.StatusFound || res.Header.Get("Location") != "/setup/" {
		t.Fatalf("got %d to %q", res.StatusCode, res.Header.Get("Location"))
	}
	if res.Header.Get("Cache-Control") != "no-store" {
		t.Fatalf("redirect must not be cached, got %q", res.Header.Get("Cache-Control"))
	}
	// The setup screen itself is served, never redirected.
	res, body := e.get(t, "/setup/")
	if res.StatusCode != 200 || body != "setup" {
		t.Fatalf("setup: %d %q", res.StatusCode, body)
	}
	// Other shell routes are not redirected either.
	if res, _ := e.get(t, "/books/"); res.StatusCode != 200 {
		t.Fatalf("books: %d", res.StatusCode)
	}
}

func TestNoRedirectWithoutSetupScreen(t *testing.T) {
	e := newEnv(t, false)
	e.state = `{"onboarded":false}`
	if res, _ := e.get(t, "/"); res.StatusCode != 200 {
		t.Fatalf("got %d, want the home (setup screen missing)", res.StatusCode)
	}
}

func TestHomeWhenPolicydDown(t *testing.T) {
	e := newEnv(t, true)
	e.policyd.Close()
	res, body := e.get(t, "/")
	if res.StatusCode != 200 || !strings.Contains(body, "home") {
		t.Fatalf("got %d %q", res.StatusCode, body)
	}
}

func TestHomeWhenPolicydSaysNonsense(t *testing.T) {
	e := newEnv(t, true)
	for _, st := range []string{`not json`, `{}`, `{"onboarded":null}`} {
		e.state = st
		if res, _ := e.get(t, "/"); res.StatusCode != 200 {
			t.Fatalf("state %s: got %d", st, res.StatusCode)
		}
	}
}

func TestShellRoutesServeIndex(t *testing.T) {
	e := newEnv(t, true)
	for p := range ShellRoutes {
		res, body := e.get(t, p+"?x=1")
		if res.StatusCode != 200 || !strings.Contains(body, "home") {
			t.Fatalf("%s: %d %q", p, res.StatusCode, body)
		}
		if ct := res.Header.Get("Content-Type"); !strings.HasPrefix(ct, "text/html") {
			t.Fatalf("%s: content type %q", p, ct)
		}
	}
}

func TestSecurityHeaders(t *testing.T) {
	e := newEnv(t, true)
	for _, p := range []string{"/", "/shared/khoj-os.css", "/books/data/pdf/fecu101.pdf", "/api/system/status", "/nope"} {
		res, _ := e.get(t, p)
		for h, want := range map[string]string{
			"Cross-Origin-Opener-Policy":   "same-origin",
			"Cross-Origin-Embedder-Policy": "require-corp",
			"Cross-Origin-Resource-Policy": "same-origin",
			"X-Content-Type-Options":       "nosniff",
			"Referrer-Policy":              "no-referrer",
		} {
			if got := res.Header.Get(h); got != want {
				t.Errorf("%s: %s = %q, want %q", p, h, got, want)
			}
		}
		if csp := res.Header.Get("Content-Security-Policy"); !strings.Contains(csp, "default-src 'self'") || strings.Contains(csp, "script-src 'self' 'unsafe-inline'") {
			t.Errorf("%s: CSP %q", p, csp)
		}
	}
}

func TestStaticFiles(t *testing.T) {
	e := newEnv(t, true)
	res, body := e.get(t, "/shared/khoj-os.css")
	if res.StatusCode != 200 || body != ":root{}" || !strings.HasPrefix(res.Header.Get("Content-Type"), "text/css") {
		t.Fatalf("css: %d %q %q", res.StatusCode, body, res.Header.Get("Content-Type"))
	}
	if res.Header.Get("Cache-Control") != "no-cache" || res.Header.Get("ETag") == "" {
		t.Fatalf("cache headers: %q %q", res.Header.Get("Cache-Control"), res.Header.Get("ETag"))
	}
	if res.Header.Get("Last-Modified") != "" {
		t.Fatalf("Last-Modified must not be sent (OSTree mtimes are all the epoch)")
	}
	res2, _ := e.get(t, "/shared/khoj-os.css", "If-None-Match", res.Header.Get("ETag"))
	if res2.StatusCode != http.StatusNotModified {
		t.Fatalf("revalidation: %d", res2.StatusCode)
	}
	// Directories redirect to the slash form, then serve index.html.
	res, _ = e.get(t, "/guardian")
	if res.StatusCode != http.StatusMovedPermanently || res.Header.Get("Location") != "/guardian/" {
		t.Fatalf("dir redirect: %d %q", res.StatusCode, res.Header.Get("Location"))
	}
	res, _ = e.get(t, "/blocked?from=policyd")
	if res.Header.Get("Location") != "/blocked/?from=policyd" {
		t.Fatalf("query kept: %q", res.Header.Get("Location"))
	}
	if res, body := e.get(t, "/guardian/"); res.StatusCode != 200 || body != "guardian" {
		t.Fatalf("guardian: %d %q", res.StatusCode, body)
	}
}

func TestNoListingsDotfilesOrEscapes(t *testing.T) {
	e := newEnv(t, true)
	for _, p := range []string{"/nolist/", "/.secret", "/books/data/", "/books/data/../outside.txt",
		"/%2e%2e/outside.txt", "/books/data/%2e%2e/%2e%2e/outside.txt", "/..%2foutside.txt"} {
		res, body := e.get(t, p)
		if res.StatusCode == 200 {
			t.Errorf("%s: served %q", p, body)
		}
	}
}

func TestSymlinkEscape(t *testing.T) {
	e := newEnv(t, true)
	if err := os.Symlink(filepath.Join(filepath.Dir(e.www), "outside.txt"), filepath.Join(e.www, "link.txt")); err != nil {
		t.Skip(err)
	}
	if res, body := e.get(t, "/link.txt"); res.StatusCode == 200 {
		t.Fatalf("symlink out of www served %q", body)
	}
}

func TestBooksData(t *testing.T) {
	e := newEnv(t, true)
	res, body := e.get(t, "/books/data/index/manifest.json")
	if res.StatusCode != 200 || body != `[{"cls":6}]` || res.Header.Get("Content-Type") != "application/json" {
		t.Fatalf("manifest: %d %q %q", res.StatusCode, body, res.Header.Get("Content-Type"))
	}
	res, _ = e.get(t, "/books/data/pdf/fecu101.pdf", "Range", "bytes=0-3")
	if res.StatusCode != http.StatusPartialContent || res.Header.Get("Content-Type") != "application/pdf" {
		t.Fatalf("pdf range: %d %q", res.StatusCode, res.Header.Get("Content-Type"))
	}
}

func TestPolicydProxy(t *testing.T) {
	e := newEnv(t, true)
	res, body := e.post(t, "/api/policyd/v1/echo?a=b", `{"guardian_pin":"1234"}`, "Origin", e.srv.URL, "Cookie", "x=y")
	if res.StatusCode != 200 {
		t.Fatalf("proxy: %d %q", res.StatusCode, body)
	}
	var got map[string]string
	json.Unmarshal([]byte(body), &got)
	if got["method"] != "POST" || got["path"] != "/v1/echo" || got["query"] != "a=b" || got["body"] != `{"guardian_pin":"1234"}` || got["cookie"] != "" {
		t.Fatalf("proxied as %v", got)
	}
	if res.Header.Get("Cache-Control") != "no-store" {
		t.Fatalf("proxy cache: %q", res.Header.Get("Cache-Control"))
	}
	e.policyd.Close()
	res, body = e.get(t, "/api/policyd/v1/state")
	if res.StatusCode != http.StatusBadGateway || !strings.Contains(body, "policyd_unavailable") {
		t.Fatalf("down: %d %q", res.StatusCode, body)
	}
}

func TestCrossOriginWritesRefused(t *testing.T) {
	e := newEnv(t, true)
	for _, h := range [][]string{{"Origin", "http://evil.example"}, {"Origin", "null"}, {"Sec-Fetch-Site", "cross-site"}} {
		res, _ := e.post(t, "/api/system/power", `{"action":"poweroff"}`, h...)
		if res.StatusCode != http.StatusForbidden {
			t.Errorf("%v: %d", h, res.StatusCode)
		}
		res, _ = e.post(t, "/api/policyd/v1/echo", `{}`, h...)
		if res.StatusCode != http.StatusForbidden {
			t.Errorf("proxy %v: %d", h, res.StatusCode)
		}
	}
	if e.sys.lastAction != "" {
		t.Fatalf("power action ran: %q", e.sys.lastAction)
	}
}

func TestForeignHostRefused(t *testing.T) {
	e := newEnv(t, true)
	req, _ := http.NewRequest("GET", e.srv.URL+"/", nil)
	req.Host = "rebind.example:8730"
	res, err := noRedirect.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusMisdirectedRequest {
		t.Fatalf("got %d", res.StatusCode)
	}
	for _, h := range []string{"127.0.0.1:8730", "localhost:8730", "[::1]:8730", "localhost"} {
		if !localHost(h) {
			t.Errorf("%s should be local", h)
		}
	}
}

func TestSystemAPI(t *testing.T) {
	e := newEnv(t, true)
	res, body := e.get(t, "/api/system/status")
	if res.StatusCode != 200 || !strings.Contains(body, `"state":"connected"`) || !strings.Contains(body, `"battery":null`) {
		t.Fatalf("status: %d %s", res.StatusCode, body)
	}
	if res.Header.Get("Cache-Control") != "no-store" {
		t.Fatalf("status cache: %q", res.Header.Get("Cache-Control"))
	}
	if res, body := e.get(t, "/api/system/wifi"); res.StatusCode != 200 || !strings.Contains(body, `"ssid":"Home"`) {
		t.Fatalf("wifi: %d %s", res.StatusCode, body)
	}
	if res, body := e.post(t, "/api/system/power", `{"action":"reboot"}`, "Origin", e.srv.URL); res.StatusCode != 202 || e.sys.lastAction != "reboot" {
		t.Fatalf("power: %d %s %q", res.StatusCode, body, e.sys.lastAction)
	}
	if res, _ := e.post(t, "/api/system/power", `{"action":"selfdestruct"}`); res.StatusCode != 400 {
		t.Fatalf("bad action: %d", res.StatusCode)
	}
	if res, body := e.post(t, "/api/system/volume", `{"percent":30}`); res.StatusCode != 200 || !strings.Contains(body, `"percent":30`) {
		t.Fatalf("volume: %d %s", res.StatusCode, body)
	}
	if res, body := e.post(t, "/api/system/wifi/forget", `{"ssid":"Home"}`); res.StatusCode != 200 || e.sys.lastSSID != "Home" {
		t.Fatalf("forget: %d %s", res.StatusCode, body)
	}
	if res, _ := e.post(t, "/api/system/wifi/forget", `{"ssid":"Other"}`); res.StatusCode != 404 {
		t.Fatalf("forget unknown: %d", res.StatusCode)
	}
	if res, _ := e.get(t, "/api/system/wifi/forget"); res.StatusCode == 200 {
		t.Fatalf("GET forget: %d", res.StatusCode)
	}
	if res, _ := e.post(t, "/api/system/wifi/connect", `{"ssid":"missing","password":"12345678"}`); res.StatusCode != 404 {
		t.Fatalf("connect missing: %d", res.StatusCode)
	}
	if res, _ := e.post(t, "/api/system/wifi/connect", `{"ssid":"Home","password":"12345678"}`); res.StatusCode != 202 || e.sys.lastSSID != "Home" {
		t.Fatalf("connect: %d", res.StatusCode)
	}
	// Form posts (no JSON type) are refused.
	req, _ := http.NewRequest("POST", e.srv.URL+"/api/system/volume", strings.NewReader("percent=1"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	r2, _ := noRedirect.Do(req)
	r2.Body.Close()
	if r2.StatusCode != http.StatusUnsupportedMediaType {
		t.Fatalf("form post: %d", r2.StatusCode)
	}
	if res, _ := e.post(t, "/api/system/volume", `{"percent":30,"extra":1}`); res.StatusCode != 400 {
		t.Fatalf("unknown field: %d", res.StatusCode)
	}
	if res, _ := e.get(t, "/api/system/nope"); res.StatusCode != 404 {
		t.Fatalf("unknown: %d", res.StatusCode)
	}
}

func TestStaticWritesRefused(t *testing.T) {
	e := newEnv(t, true)
	if res, _ := e.post(t, "/index.html", `{}`); res.StatusCode != http.StatusMethodNotAllowed {
		t.Fatalf("got %d", res.StatusCode)
	}
}

func TestLifeSkillsProxy(t *testing.T) {
	e := newEnv(t, false)
	res, body := e.get(t, "/life-skills/v1/echo?x=1", "Cookie", "a=b")
	if res.StatusCode != 200 || !strings.Contains(body, `"path":"/v1/echo"`) || !strings.Contains(body, `"cookie":""`) {
		t.Fatalf("%d %s", res.StatusCode, body)
	}
	if res, _ := e.get(t, "/life-skills"); res.StatusCode != http.StatusMovedPermanently || res.Header.Get("Location") != "/life-skills/" {
		t.Fatalf("no-slash: %d %s", res.StatusCode, res.Header.Get("Location"))
	}
}

func TestAppsList(t *testing.T) {
	e := newEnv(t, false)
	res, body := e.get(t, "/api/apps")
	var apps []App
	if res.StatusCode != 200 || json.Unmarshal([]byte(body), &apps) != nil || len(apps) != 1 || apps[0].ShellPath != "/life-skills/" || apps[0].Name["hi"] == "" {
		t.Fatalf("%d %s", res.StatusCode, body)
	}
}

func TestOtherProxiesAndMounts(t *testing.T) {
	e := newEnv(t, false)
	if res, body := e.post(t, "/api/a11y/v1/echo", `{"enabled":true}`); res.StatusCode != 200 || !strings.Contains(body, `"path":"/v1/echo"`) || !strings.Contains(body, `"method":"POST"`) {
		t.Fatalf("a11y: %d %s", res.StatusCode, body)
	}
	if res, body := e.get(t, "/api/classroom/state"); res.StatusCode != 200 || !strings.Contains(body, `"path":"/api/classroom/state"`) {
		t.Fatalf("classroom: %d %s", res.StatusCode, body)
	}
	if res, body := e.get(t, "/a11y/keys/"); res.StatusCode != 200 || body != "keys" {
		t.Fatalf("a11y keys: %d %s", res.StatusCode, body)
	}
	if res, _ := e.get(t, "/a11y"); res.StatusCode != http.StatusMovedPermanently {
		t.Fatalf("a11y no slash: %d", res.StatusCode)
	}
	if res, body := e.get(t, "/classroom/hook.js"); res.StatusCode != 200 || !strings.Contains(body, "export {}") {
		t.Fatalf("hook without classroom: %d %s", res.StatusCode, body)
	}
	if res, _ := e.get(t, "/classroom/other.js"); res.StatusCode != 404 {
		t.Fatalf("missing mount: %d", res.StatusCode)
	}
}

func TestFleetImpactProxy(t *testing.T) {
	e := newEnv(t, false)
	if res, body := e.get(t, "/api/fleet/v1/impact"); res.StatusCode != 200 || !strings.Contains(body, `"path":"/v1/impact"`) || !strings.Contains(body, `"method":"GET"`) {
		t.Fatalf("impact: %d %s", res.StatusCode, body)
	}
	for _, p := range []string{"/api/fleet/v1/impact/practice", "/api/fleet/v1/impact/day"} {
		if res, body := e.post(t, p, `{"days":[]}`); res.StatusCode != 200 || !strings.Contains(body, `"path":"`+strings.TrimPrefix(p, "/api/fleet")+`"`) || !strings.Contains(body, `{\"days\":[]}`) {
			t.Fatalf("%s: %d %s", p, res.StatusCode, body)
		}
	}
	// Nothing else reaches the agent.
	if res, _ := e.get(t, "/api/fleet/v1/impact/other"); res.StatusCode != 404 {
		t.Fatalf("other path: %d", res.StatusCode)
	}
	if res, _ := e.post(t, "/api/fleet/v1/impact", `{}`); res.StatusCode != http.StatusMethodNotAllowed {
		t.Fatalf("POST impact: %d", res.StatusCode)
	}
	if res, _ := e.get(t, "/api/fleet/v1/impact/practice"); res.StatusCode != http.StatusMethodNotAllowed {
		t.Fatalf("GET practice: %d", res.StatusCode)
	}
	if res, _ := e.get(t, "/api/fleet/v1/status"); res.StatusCode != 404 {
		t.Fatalf("status: %d", res.StatusCode)
	}
}

func TestTTSProxyAndFocus(t *testing.T) {
	e := newEnv(t, false)
	if res, body := e.post(t, "/api/tts/v1/voices/install", `{"lang":"mr"}`); res.StatusCode != 200 || !strings.Contains(body, `"path":"/v1/voices/install"`) {
		t.Fatalf("tts: %d %s", res.StatusCode, body)
	}
	// The shell's foreground app report goes to policyd as it is.
	if res, body := e.post(t, "/api/policyd/v1/focus", `{"source":"shell","app":"khoj-books"}`); res.StatusCode != 200 || !strings.Contains(body, `"path":"/v1/focus"`) || !strings.Contains(body, "khoj-books") {
		t.Fatalf("focus: %d %s", res.StatusCode, body)
	}
}

func TestClassroomPagesServed(t *testing.T) {
	dir := t.TempDir()
	www := filepath.Join(dir, "www")
	write(t, filepath.Join(www, "index.html"), "home")
	cls := filepath.Join(dir, "classroom")
	write(t, filepath.Join(cls, "index.html"), "classroom home")
	write(t, filepath.Join(cls, "join", "index.html"), "join a class")
	write(t, filepath.Join(cls, "hook.js"), "export const real = 1;")
	pol := httptest.NewServer(http.NotFoundHandler())
	t.Cleanup(pol.Close)
	pu, _ := url.Parse(pol.URL)
	s, err := New(Config{WWW: www, Books: filepath.Join(dir, "books"), Policyd: pu, System: &fakeSystem{},
		Mounts: []Mount{{Prefix: "/classroom", Dir: cls}}})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	e := &env{srv: httptest.NewServer(s)}
	t.Cleanup(e.srv.Close)
	for path, want := range map[string]string{"/classroom/": "classroom home", "/classroom/join/": "join a class", "/classroom/hook.js": "real = 1"} {
		if res, body := e.get(t, path); res.StatusCode != 200 || !strings.Contains(body, want) {
			t.Fatalf("%s: %d %q", path, res.StatusCode, body)
		}
	}
	if res, _ := e.get(t, "/classroom"); res.StatusCode != http.StatusMovedPermanently {
		t.Fatalf("no slash: %d", res.StatusCode)
	}
}

func TestA11ySetting(t *testing.T) {
	dir := t.TempDir()
	www := filepath.Join(dir, "www")
	write(t, filepath.Join(www, "index.html"), "home")
	pol := httptest.NewServer(http.NotFoundHandler())
	t.Cleanup(pol.Close)
	pu, _ := url.Parse(pol.URL)
	state := filepath.Join(dir, "state", "a11y.json")
	// No System: the setting works without the system backend (CI runs khoj-web with -no-system).
	s, err := New(Config{WWW: www, Books: filepath.Join(dir, "books"), Policyd: pu, A11yState: state})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	e := &env{srv: httptest.NewServer(s)}
	t.Cleanup(e.srv.Close)
	if res, body := e.get(t, "/api/system/a11y"); res.StatusCode != 200 || body != `{"contrast":false,"large":false}`+"\n" {
		t.Fatalf("default: %d %q", res.StatusCode, body)
	}
	put := func(body string, hdr ...string) (*http.Response, string) {
		req, _ := http.NewRequest("PUT", e.srv.URL+"/api/system/a11y", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		for i := 0; i+1 < len(hdr); i += 2 {
			req.Header.Set(hdr[i], hdr[i+1])
		}
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		b, _ := io.ReadAll(res.Body)
		return res, string(b)
	}
	// The desktop shell sends no Origin.
	if res, body := put(`{"contrast":true}`); res.StatusCode != 200 || !strings.Contains(body, `"contrast":true`) || !strings.Contains(body, `"large":false`) {
		t.Fatalf("put: %d %s", res.StatusCode, body)
	}
	if res, body := put(`{"large":true}`); res.StatusCode != 200 || body != `{"contrast":true,"large":true}`+"\n" {
		t.Fatalf("put large: %d %s", res.StatusCode, body)
	}
	if b, _ := os.ReadFile(state); !strings.Contains(string(b), `"large":true`) {
		t.Fatalf("file: %s", b)
	}
	if res, _ := put(`{"contrast":"yes"}`); res.StatusCode != 400 {
		t.Fatalf("bad value: %d", res.StatusCode)
	}
	if res, _ := put(`{"zoom":2}`); res.StatusCode != 400 {
		t.Fatalf("unknown field: %d", res.StatusCode)
	}
	if res, _ := put(`{"large":false}`, "Origin", "http://evil.example"); res.StatusCode == 200 {
		t.Fatalf("cross-origin write allowed")
	}
	// Without the reading layer installed, theme.js is an empty module (every screen imports it).
	if res, body := e.get(t, "/reader-mode/theme.js"); res.StatusCode != 200 || !strings.Contains(body, "export {}") ||
		!strings.HasPrefix(res.Header.Get("Content-Type"), "text/javascript") {
		t.Fatalf("theme.js fallback: %d %q", res.StatusCode, body)
	}
	write(t, filepath.Join(www, "reader-mode", "theme.js"), "export const real = 1;")
	if res, body := e.get(t, "/reader-mode/theme.js"); res.StatusCode != 200 || !strings.Contains(body, "real = 1") {
		t.Fatalf("theme.js: %d %q", res.StatusCode, body)
	}
}
