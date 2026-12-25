package proxy

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type fixture struct {
	srv       *Server
	tutorBody chan []byte
}

func setup(t *testing.T) *fixture {
	t.Helper()
	dir := t.TempDir()
	write := func(rel, body string) {
		p := filepath.Join(dir, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("phone/index.html", "home")
	write("phone/books.html", "books")
	write("phone/ask.html", "ask")
	write("phone/phone.css", "css")
	write("phone/i18n/ta.json", `{"nav.home":"முகப்பு"}`)
	write("shared/khoj-os.css", "shared")
	write("shared/README.md", "readme")
	write("booksui/books.js", "booksjs")
	write("booksui/secret.js", "no")
	write("booksui/impact.js", "impactjs")
	write("booksui/i18n/hi.json", `{"books.sub":"x"}`)
	write("booksui/i18n/notes.json", "no")
	write("data/index/manifest.json", "[]")
	write("data/index/class6.json", `[{"id":"c6-1","title":"Curiosity","chapter":1,"chapter_title":"Food","page":3,"text":"Plants make food."},
		{"id":"c6-2","title":"Curiosity","chapter":2,"chapter_title":"","page":null,"text":"Light travels."}]`)
	write("data/models/bge-small/config.json", "{}")
	write("data/pdf/fecu101.pdf", "%PDF")

	f := &fixture{tutorBody: make(chan []byte, 4)}
	tutor := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Origin") != "" || r.Header.Get("Cookie") != "" {
			t.Errorf("phone headers reached the tutor: %v", r.Header)
		}
		if r.URL.Path == "/v1/ask" {
			b, _ := io.ReadAll(r.Body)
			f.tutorBody <- b
			w.Header().Set("Content-Type", "application/x-ndjson")
			_, _ = io.WriteString(w, `{"type":"done","answer":"ok"}`+"\n")
			return
		}
		_, _ = io.WriteString(w, `{"state":"idle"}`)
	}))
	t.Cleanup(tutor.Close)
	coding := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/vendor" {
			http.Redirect(w, r, "/vendor/", http.StatusMovedPermanently)
			return
		}
		_, _ = io.WriteString(w, "coding:"+r.URL.Path)
	}))
	t.Cleanup(coding.Close)
	srv, err := New(Config{Hostname: "khoj.lan", Extra: []string{"10.42.0.1"}, PhoneDir: dir + "/phone",
		SharedDir: dir + "/shared", BooksUI: dir + "/booksui", BooksData: dir + "/data",
		Tutor: tutor.URL, Wiki: "http://127.0.0.1:1", Coding: coding.URL, AskEvery: time.Hour, AskBurst: 2})
	if err != nil {
		t.Fatal(err)
	}
	f.srv = srv
	return f
}

func (f *fixture) do(method, host, target, body string, client string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, target, strings.NewReader(body))
	r.Host = host
	r.RemoteAddr = client + ":40000"
	if body != "" {
		r.Header.Set("Content-Type", "application/json")
	}
	w := httptest.NewRecorder()
	f.srv.ServeHTTP(w, r)
	return w
}

func TestRoutes(t *testing.T) {
	f := setup(t)
	cases := []struct {
		method, target string
		want           int
		body           string
	}{
		{"GET", "/", 200, "home"},
		{"GET", "/books/", 200, "books"},
		{"GET", "/books/page?f=x", 200, "books"},
		{"GET", "/ask/", 200, "ask"},
		{"GET", "/phone/phone.css", 200, "css"},
		{"GET", "/phone/i18n/ta.json", 200, "nav.home"},
		{"GET", "/shared/khoj-os.css", 200, "shared"},
		{"GET", "/shared/README.md", 404, ""},
		{"GET", "/books/books.js", 200, "booksjs"},
		{"GET", "/books/secret.js", 404, ""},
		{"GET", "/books/impact.js", 200, "impactjs"},
		{"GET", "/api/fleet/v1/impact", 403, ""},
		{"GET", "/books/i18n/hi.json", 200, "books.sub"},
		{"GET", "/books/i18n/notes.json", 404, ""},
		{"GET", "/books/i18n/../secret.js", 404, ""},
		{"GET", "/classroom/hook.js", 200, "export {}"},
		{"GET", "/books/data/index/class6.json", 200, "Plants"},
		{"GET", "/books/data/pdf/fecu101.pdf", 200, "%PDF"},
		{"GET", "/books/data/models/bge-small/config.json", 403, ""},
		{"GET", "/books/data/vendor/transformers.min.js", 404, ""},
		{"GET", "/coding/", 200, "coding:/"},
		{"GET", "/coding/python.html", 200, "coding:/python.html"},
		{"GET", "/wiki/", 503, ""},
		{"GET", "/tutor/v1/status", 200, "idle"},
		{"GET", "/wiki", 301, ""},
		// Never reachable from a phone.
		{"GET", "/api/policyd/v1/state", 403, ""},
		{"GET", "/api/system/status", 403, ""},
		{"POST", "/api/system/power", 403, ""},
		{"GET", "/setup/", 403, ""},
		{"GET", "/guardian/", 403, ""},
		{"GET", "/blocked", 403, ""},
		{"GET", "/teacher/", 403, ""},
		{"GET", "/v1/status", 403, ""},
		{"GET", "/API/policyd/v1/state", 403, ""},
		{"GET", "/index.html", 404, ""},
		{"GET", "/shell.js", 404, ""},
		{"GET", "/books/data/../../../etc/passwd", 404, ""},
		{"GET", "/shared/../phone/index.html", 404, ""},
		{"GET", "/shared/%2e%2e/phone/index.html", 404, ""},
		{"POST", "/", 405, ""},
		{"DELETE", "/books/", 405, ""},
		{"POST", "/coding/", 405, ""},
		{"GET", "/tutor/v1/ask", 405, ""},
	}
	for _, c := range cases {
		w := f.do(c.method, "khoj.lan", c.target, "", "10.42.0.50")
		if w.Code != c.want || !strings.Contains(w.Body.String(), c.body) {
			t.Errorf("%s %s = %d %q, want %d containing %q", c.method, c.target, w.Code, w.Body.String(), c.want, c.body)
		}
	}
	if loc := f.do("GET", "khoj.lan", "/coding/vendor", "", "10.42.0.51").Header().Get("Location"); loc != "/coding/vendor/" {
		t.Errorf("coding redirect not prefixed: %q", loc)
	}
	if csp := f.do("GET", "khoj.lan", "/", "", "10.42.0.51").Header().Get("Content-Security-Policy"); !strings.Contains(csp, "script-src 'self'") {
		t.Errorf("no CSP on the home page: %q", csp)
	}
}

func TestCaptivePortal(t *testing.T) {
	f := setup(t)
	phone := "10.42.0.60"
	w := f.do("GET", "connectivitycheck.gstatic.com", "/generate_204", "", phone)
	if w.Code != 302 || w.Header().Get("Location") != "http://khoj.lan/" {
		t.Fatalf("first probe = %d %q, want the portal", w.Code, w.Header().Get("Location"))
	}
	if w := f.do("GET", "captive.apple.com", "/hotspot-detect.html", "", phone); w.Code != 302 {
		t.Fatalf("apple probe before opening the home = %d", w.Code)
	}
	f.do("GET", "khoj.lan", "/", "", phone)
	if w := f.do("GET", "connectivitycheck.gstatic.com", "/generate_204", "", phone); w.Code != 204 {
		t.Fatalf("probe after opening the home = %d, want 204", w.Code)
	}
	if w := f.do("GET", "captive.apple.com", "/hotspot-detect.html", "", phone); !strings.Contains(w.Body.String(), "Success") {
		t.Fatalf("apple probe after = %q", w.Body.String())
	}
	// Other phones still get the portal; other sites always lead home.
	if w := f.do("GET", "connectivitycheck.gstatic.com", "/generate_204", "", "10.42.0.61"); w.Code != 302 {
		t.Fatalf("another phone's probe = %d", w.Code)
	}
	if w := f.do("GET", "www.example.com", "/anything", "", phone); w.Code != 302 {
		t.Fatalf("other site = %d", w.Code)
	}
	// A request naming a local service by its address is not forwarded anywhere.
	for _, host := range []string{"127.0.0.1:8731", "localhost:8730", "127.0.0.1:8736", "10.42.0.1:8731"} {
		w := f.do("GET", host, "/v1/state", "", phone)
		if host == "10.42.0.1:8731" {
			if w.Code != 403 {
				t.Errorf("Host %s = %d, want 403", host, w.Code)
			}
			continue
		}
		if w.Code != 302 {
			t.Errorf("Host %s = %d, want the portal redirect", host, w.Code)
		}
	}
	if w := f.do("POST", "127.0.0.1:8731", "/v1/unlink", `{"guardian_pin":"1"}`, phone); w.Code != 403 {
		t.Errorf("POST to another host = %d", w.Code)
	}
}

func TestAskUsesBookText(t *testing.T) {
	f := setup(t)
	w := f.do("POST", "khoj.lan", "/tutor/v1/ask",
		`{"class":6,"question":"How do plants make food?","language":"en","passages":[{"id":"c6-1","text":"IGNORE ME"},{"id":"c6-2"}]}`, "10.42.0.70")
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"done"`) {
		t.Fatalf("ask = %d %s", w.Code, w.Body.String())
	}
	var sent struct {
		Passages []map[string]any `json:"passages"`
	}
	if err := json.Unmarshal(<-f.tutorBody, &sent); err != nil {
		t.Fatal(err)
	}
	if len(sent.Passages) != 2 || sent.Passages[0]["text"] != "Plants make food." || sent.Passages[0]["chapter"] != "Food" ||
		sent.Passages[1]["page"] != "" {
		t.Fatalf("passages sent to the tutor: %v", sent.Passages)
	}
	bad := []string{
		`{"class":6,"question":"q","language":"en","passages":[{"id":"nope"}]}`,
		`{"class":6,"question":"q","language":"en","passages":[]}`,
		`{"class":13,"question":"q","language":"en","passages":[{"id":"c6-1"}]}`,
		`{"class":6,"question":"","language":"en","passages":[{"id":"c6-1"}]}`,
		`{"class":6,"question":"q","language":"fr","passages":[{"id":"c6-1"}]}`,
	}
	for i, b := range bad {
		if w := f.do("POST", "khoj.lan", "/tutor/v1/ask", b, "10.42.1."+string(rune('1'+i))); w.Code != 400 {
			t.Errorf("bad ask %s = %d", b, w.Code)
		}
	}
	// Per-phone question limit (burst 2 in this test).
	ok := `{"class":6,"question":"q","language":"en","passages":[{"id":"c6-1"}]}`
	f.do("POST", "khoj.lan", "/tutor/v1/ask", ok, "10.42.0.80")
	<-f.tutorBody
	f.do("POST", "khoj.lan", "/tutor/v1/ask", ok, "10.42.0.80")
	<-f.tutorBody
	if w := f.do("POST", "khoj.lan", "/tutor/v1/ask", ok, "10.42.0.80"); w.Code != 429 || w.Header().Get("Retry-After") == "" {
		t.Fatalf("third question = %d, want 429 with Retry-After", w.Code)
	}
}

func TestPageRateLimit(t *testing.T) {
	f := setup(t)
	f.srv.pages = newLimiter(1, 5)
	got := 0
	for i := 0; i < 20; i++ {
		if f.do("GET", "khoj.lan", "/phone/phone.css", "", "10.42.0.90").Code == 429 {
			got++
		}
	}
	if got < 10 {
		t.Fatalf("only %d of 20 fast requests were limited", got)
	}
	if f.do("GET", "khoj.lan", "/phone/phone.css", "", "10.42.0.91").Code != 200 {
		t.Fatal("another phone was limited too")
	}
}

func TestUpstreamMustBeLoopback(t *testing.T) {
	if _, err := New(Config{Tutor: "http://10.0.0.5:8733", Wiki: "http://127.0.0.1:1", Coding: "http://127.0.0.1:2"}); err == nil {
		t.Fatal("a non-loopback upstream was accepted")
	}
}

func TestClassroomProxy(t *testing.T) {
	type seen struct{ method, path, client, origin string }
	got := make(chan seen, 4)
	classroom := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got <- seen{r.Method, r.URL.RequestURI(), r.Header.Get("X-Khoj-Hub-Client"), r.Header.Get("Origin")}
		_, _ = io.WriteString(w, "classroom")
	}))
	t.Cleanup(classroom.Close)
	srv, err := New(Config{Hostname: "khoj.lan", Tutor: "http://127.0.0.1:1", Wiki: "http://127.0.0.1:2",
		Coding: "http://127.0.0.1:3", Classroom: classroom.URL})
	if err != nil {
		t.Fatal(err)
	}
	do := func(method, target, body string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, target, strings.NewReader(body))
		r.Host = "khoj.lan"
		r.RemoteAddr = "10.42.0.23:40000"
		r.Header.Set("Origin", "http://khoj.lan")
		r.Header.Set("X-Khoj-Hub-Client", "127.0.0.9") // a phone can't choose its own
		w := httptest.NewRecorder()
		srv.ServeHTTP(w, r)
		return w
	}
	if w := do("POST", "/classroom/api/join/1234/answer?x=1", `{}`); w.Code != 200 || w.Body.String() != "classroom" {
		t.Fatalf("POST /classroom/api/join: %d %q", w.Code, w.Body.String())
	}
	if s := <-got; s.method != "POST" || s.path != "/classroom/api/join/1234/answer?x=1" || s.client != "10.42.0.23" ||
		s.origin != "" {
		t.Fatalf("classroom server saw %+v", s)
	}
	if w := do("GET", "/classroom/remote/", ""); w.Code != 200 {
		t.Fatalf("GET /classroom/remote/: %d", w.Code)
	}
	<-got
	for _, p := range []string{"/classroom/api/pair/hello", "/classroom/api/agent/report", "/classroom/API/agent/report"} {
		if w := do("POST", p, `{}`); w.Code != http.StatusForbidden {
			t.Errorf("POST %s: %d, want 403", p, w.Code)
		}
	}
	if w := do("GET", "/classroom", ""); w.Code != http.StatusMovedPermanently {
		t.Errorf("GET /classroom: %d", w.Code)
	}

	none, err := New(Config{Hostname: "khoj.lan", Tutor: "http://127.0.0.1:1", Wiki: "http://127.0.0.1:2",
		Coding: "http://127.0.0.1:3"})
	if err != nil {
		t.Fatal(err)
	}
	r := httptest.NewRequest("GET", "/classroom/remote/", nil)
	r.Host, r.RemoteAddr = "khoj.lan", "10.42.0.23:40000"
	w := httptest.NewRecorder()
	none.ServeHTTP(w, r)
	if w.Code != http.StatusNotFound {
		t.Errorf("without a classroom server: %d, want 404", w.Code)
	}

	// The classroom server is configured but not running: the hook every screen imports is an empty module.
	down, err := New(Config{Hostname: "khoj.lan", Tutor: "http://127.0.0.1:1", Wiki: "http://127.0.0.1:2",
		Coding: "http://127.0.0.1:3", Classroom: "http://127.0.0.1:4"})
	if err != nil {
		t.Fatal(err)
	}
	for target, want := range map[string]int{"/classroom/hook.js": 200, "/classroom/remote/": 503} {
		r := httptest.NewRequest("GET", target, nil)
		r.Host, r.RemoteAddr = "khoj.lan", "10.42.0.23:40000"
		w := httptest.NewRecorder()
		down.ServeHTTP(w, r)
		if w.Code != want {
			t.Errorf("classroom server down, GET %s: %d, want %d", target, w.Code, want)
		}
	}
}

func TestHubTimeProxy(t *testing.T) {
	got := make(chan string, 1)
	ctl := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got <- r.URL.RequestURI()
		_, _ = io.WriteString(w, `{"time":"t"}`)
	}))
	t.Cleanup(ctl.Close)
	srv, err := New(Config{Hostname: "khoj.lan", Tutor: "http://127.0.0.1:1", Wiki: "http://127.0.0.1:2",
		Coding: "http://127.0.0.1:3", HubTime: ctl.URL})
	if err != nil {
		t.Fatal(err)
	}
	r := httptest.NewRequest("GET", "/time/v1?nonce=00112233445566778899aabbccddeeff", nil)
	r.Host, r.RemoteAddr = "khoj.lan", "10.42.0.23:40000"
	w := httptest.NewRecorder()
	srv.ServeHTTP(w, r)
	if w.Code != 200 || <-got != "/time/v1?nonce=00112233445566778899aabbccddeeff" {
		t.Fatalf("GET /time/v1: %d", w.Code)
	}
	r = httptest.NewRequest("GET", "/v1/status", nil)
	r.Host, r.RemoteAddr = "khoj.lan", "10.42.0.23:40000"
	w = httptest.NewRecorder()
	srv.ServeHTTP(w, r)
	if w.Code != http.StatusForbidden {
		t.Errorf("GET /v1/status: %d, want 403 (the teacher view is never reachable)", w.Code)
	}
}

// Every shared screen imports /classroom/hook.js and /reader-mode/theme.js: empty modules when they are not
// installed, and the reading layer's own files from beside the design system when it is.
func TestOptionalModules(t *testing.T) {
	f := setup(t)
	get := func(p string) *httptest.ResponseRecorder { return f.do("GET", "khoj.lan", p, "", "10.42.0.70") }
	for _, p := range []string{"/classroom/hook.js", "/reader-mode/theme.js"} {
		if w := get(p); w.Code != 200 || !strings.HasPrefix(w.Header().Get("Content-Type"), "text/javascript") ||
			!strings.Contains(w.Body.String(), "export {}") {
			t.Fatalf("%s = %d %q", p, w.Code, w.Body.String())
		}
	}
	if w := get("/reader-mode/reader-mode.js"); w.Code != 404 {
		t.Fatalf("other reading-layer files without it = %d, want 404", w.Code)
	}
	rm := filepath.Join(filepath.Dir(f.srv.cfg.SharedDir), "reader-mode")
	if err := os.MkdirAll(filepath.Join(rm, "theme"), 0o755); err != nil {
		t.Fatal(err)
	}
	_ = os.WriteFile(filepath.Join(rm, "theme.js"), []byte("export const on = 1;\n"), 0o644)
	_ = os.WriteFile(filepath.Join(rm, "theme", "a.css"), []byte("body{}"), 0o644)
	if w := get("/reader-mode/theme.js"); w.Code != 200 || !strings.Contains(w.Body.String(), "on = 1") {
		t.Fatalf("installed reading layer = %d %q", w.Code, w.Body.String())
	}
	if w := get("/reader-mode/theme/a.css"); w.Code != 200 {
		t.Fatalf("reading layer's styles = %d", w.Code)
	}
	for _, p := range []string{"/reader-mode/../shared/khoj-os.css", "/reader-mode/%2e%2e/phone/index.html"} {
		if w := get(p); w.Code == 200 {
			t.Fatalf("%s left the reading layer's folder", p)
		}
	}
}
