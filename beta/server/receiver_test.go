package main

import (
	"bufio"
	"bytes"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/roshanasingh4/khoj-os/beta/report"
)

// fakeGitHub records what the receiver asks of GitHub.
type fakeGitHub struct {
	mu       sync.Mutex
	private  bool
	issues   []map[string]any
	files    map[string][]byte
	branches map[string]bool
	labels   map[string]bool
	tokens   int
	appKey   *rsa.PublicKey
	auth     []string
}

func (g *fakeGitHub) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.auth = append(g.auth, r.Header.Get("Authorization"))
	var body map[string]any
	_ = json.NewDecoder(r.Body).Decode(&body)
	p := r.URL.Path
	switch {
	case r.Method == "POST" && p == "/app/installations/77/access_tokens":
		jwt := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		parts := strings.Split(jwt, ".")
		sig, _ := base64.RawURLEncoding.DecodeString(parts[2])
		sum := sha256.Sum256([]byte(parts[0] + "." + parts[1]))
		claims, _ := base64.RawURLEncoding.DecodeString(parts[1])
		if len(parts) != 3 || rsa.VerifyPKCS1v15(g.appKey, crypto.SHA256, sum[:], sig) != nil ||
			!strings.Contains(string(claims), `"iss":"12345"`) {
			w.WriteHeader(401)
			return
		}
		g.tokens++
		_ = json.NewEncoder(w).Encode(map[string]any{"token": "ghs_installation", "expires_at": time.Now().Add(time.Hour)})
	case !strings.HasPrefix(r.Header.Get("Authorization"), "Bearer ghs_") && !strings.HasPrefix(r.Header.Get("Authorization"), "Bearer github_pat_"):
		w.WriteHeader(401)
	case r.Method == "GET" && p == "/repos/khoj/feedback":
		_ = json.NewEncoder(w).Encode(map[string]any{"private": g.private, "html_url": "https://github.example/khoj/feedback",
			"default_branch": "main"})
	case r.Method == "POST" && p == "/repos/khoj/feedback/labels":
		name := body["name"].(string)
		if g.labels[name] {
			w.WriteHeader(422)
			return
		}
		g.labels[name] = true
		w.WriteHeader(201)
	case r.Method == "POST" && p == "/repos/khoj/feedback/issues":
		g.issues = append(g.issues, body)
		w.WriteHeader(201)
		_ = json.NewEncoder(w).Encode(map[string]any{"number": 100 + len(g.issues)})
	case r.Method == "GET" && strings.HasPrefix(p, "/repos/khoj/feedback/git/ref/heads/"):
		b := strings.TrimPrefix(p, "/repos/khoj/feedback/git/ref/heads/")
		if !g.branches[b] {
			w.WriteHeader(404)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"object": map[string]any{"sha": "abc123"}})
	case r.Method == "POST" && p == "/repos/khoj/feedback/git/refs":
		g.branches[strings.TrimPrefix(body["ref"].(string), "refs/heads/")] = true
		w.WriteHeader(201)
	case r.Method == "PUT" && strings.HasPrefix(p, "/repos/khoj/feedback/contents/"):
		if !g.branches[body["branch"].(string)] {
			w.WriteHeader(404)
			return
		}
		b, _ := base64.StdEncoding.DecodeString(body["content"].(string))
		g.files[strings.TrimPrefix(p, "/repos/khoj/feedback/contents/")] = b
		w.WriteHeader(201)
	default:
		w.WriteHeader(404)
	}
}

func newFake() *fakeGitHub {
	return &fakeGitHub{private: true, files: map[string][]byte{}, branches: map[string]bool{"main": true},
		labels: map[string]bool{}}
}

func newReceiver(t *testing.T, g *fakeGitHub, cfg Config) (*Receiver, *httptest.Server) {
	t.Helper()
	gts := httptest.NewServer(g)
	t.Cleanup(gts.Close)
	dir := t.TempDir()
	if cfg.TokenFile == "" && cfg.AppID == "" {
		cfg.TokenFile = filepath.Join(dir, "token")
		_ = os.WriteFile(cfg.TokenFile, []byte("github_pat_test\n"), 0o600)
	}
	cfg.Repo, cfg.API, cfg.StateDir = "khoj/feedback", gts.URL, filepath.Join(dir, "state")
	if cfg.ShotBranch == "" {
		cfg.ShotBranch = "screenshots"
	}
	if cfg.MinReports == 0 {
		cfg.MinReports = 5
	}
	if cfg.IssuesPerDay == 0 {
		cfg.IssuesPerDay = 300
	}
	r, err := New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewServer(r)
	t.Cleanup(ts.Close)
	return r, ts
}

func pngB64() string {
	b := append([]byte("\x89PNG\r\n\x1a\n"), bytes.Repeat([]byte{1}, 40)...)
	return base64.StdEncoding.EncodeToString(b)
}

func feedback(id string) *report.Feedback {
	return &report.Feedback{
		Schema: 1, Kind: report.KindFeedback, ID: id, Created: time.Now().UTC().Truncate(time.Minute).Format(time.RFC3339),
		Category: "books", Role: "student", HowOften: "always", Language: "hi",
		Description: "किताब नहीं खुलती @octocat #12 ``` call 98765 43210",
		System: &report.System{Version: "2026.12.24.3", Commit: "3b5f1e0c9a8d", Channel: "beta", UpdateState: "idle",
			Mode: "school", Hardware: json.RawMessage(`{"ram_gb":4,"cpu":"Celeron N4020"}`), FailedUnits: []string{"khoj-tutor.service"},
			Journal: []report.JournalEntry{}},
		Screenshot: &report.Screenshot{Type: "image/png", Width: 8, Height: 5, Data: pngB64()},
	}
}

func post(t *testing.T, url string, v any, hdr ...string) (int, map[string]any) {
	t.Helper()
	b, _ := json.Marshal(v)
	if raw, ok := v.([]byte); ok {
		b = raw
	}
	req, _ := http.NewRequest("POST", url, bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	for i := 0; i+1 < len(hdr); i += 2 {
		req.Header.Set(hdr[i], hdr[i+1])
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	var out map[string]any
	_ = json.NewDecoder(res.Body).Decode(&out)
	return res.StatusCode, out
}

const id1 = "0b9f1c2e-3d4a-4b5c-8d6e-7f8091a2b3c4"

func TestFeedbackBecomesAnIssue(t *testing.T) {
	g := newFake()
	_, ts := newReceiver(t, g, Config{})
	st, out := post(t, ts.URL+"/v1/feedback", feedback(id1))
	if st != 201 || out["issue"] != 101.0 {
		t.Fatalf("%d %v", st, out)
	}
	is := g.issues[0]
	labels := fmt.Sprint(is["labels"])
	for _, l := range []string{"feedback", "area:books", "channel:beta", "from:student", "has-screenshot", "lang:hi"} {
		if !strings.Contains(labels, l) {
			t.Errorf("label %s missing: %s", l, labels)
		}
	}
	body := is["body"].(string)
	title := is["title"].(string)
	if strings.Contains(body+title, "@octocat") || strings.Contains(body+title, "#12") {
		t.Error("mention or reference not neutralised")
	}
	if strings.Contains(body, "98765") {
		t.Error("phone number not scrubbed again")
	}
	if !strings.Contains(body, "````text\n") {
		t.Error("description fence can be closed by the text")
	}
	if !g.branches["screenshots"] || len(g.files) != 1 {
		t.Errorf("screenshot: branches %v files %d", g.branches, len(g.files))
	}
	for p := range g.files {
		if !strings.Contains(body, "https://github.example/khoj/feedback/blob/screenshots/"+p) {
			t.Errorf("no link to %s in\n%s", p, body)
		}
	}
	if !strings.HasPrefix(title, "[feedback] Books: ") {
		t.Errorf("title %q", title)
	}

	// The same report again (a retry, or the USB file uploaded too) files nothing new.
	st, out = post(t, ts.URL+"/v1/feedback", feedback(id1))
	if st != 200 || out["duplicate"] != true || out["issue"] != 101.0 || len(g.issues) != 1 {
		t.Errorf("duplicate: %d %v (%d issues)", st, out, len(g.issues))
	}
}

func TestRawJournalIsScrubbedByTheReceiver(t *testing.T) {
	g := newFake()
	_, ts := newReceiver(t, g, Config{})
	f := feedback("1b9f1c2e-3d4a-4b5c-8d6e-7f8091a2b3c4")
	// A buggy or old computer that did not scrub: raw journal messages straight from the sample.
	fh, err := os.Open("../scrub/testdata/journal-sample.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	defer fh.Close()
	sc := bufio.NewScanner(fh)
	for sc.Scan() {
		var m map[string]any
		_ = json.Unmarshal(sc.Bytes(), &m)
		msg, ok := m["MESSAGE"].(string)
		// The computer always drops the browser's and sudo's lines (report.ParseJournal); only scrubbing is skipped here.
		if id := m["SYSLOG_IDENTIFIER"]; id == "sudo" || id == "chromium" {
			continue
		}
		if !ok || len(f.System.Journal) >= report.MaxJournal {
			continue
		}
		if len(msg) > report.MaxMessage {
			msg = msg[:report.MaxMessage]
		}
		f.System.Journal = append(f.System.Journal, report.JournalEntry{Time: "2026-12-25T08:06:00Z", Unit: "khoj-web.service",
			Priority: 3, Message: msg, Count: 1})
	}
	f.Screenshot = nil
	if st, out := post(t, ts.URL+"/v1/feedback", f); st != 201 {
		t.Fatalf("%d %v", st, out)
	}
	body := g.issues[0]["body"].(string)
	for _, p := range []string{"Sharma", "HomeNet", "a4:2b:b0", "192.0.2.44", "kp-asha", "rahul", "Secret#2026", "Riya",
		"RIYA", "3f2504e0", "2001:db8", "priya", "eyJhbGci", "98765", "91234", "2345 6789", "ABCDE1234F", "192.168.1.1",
		"my+secret", "videos.example", "hunter22", "4f1c2d3e4a5b"} {
		if strings.Contains(body, p) {
			t.Errorf("%q in the issue", p)
		}
	}
	if !strings.Contains(body, "2026.12.24.3") || !strings.Contains(body, "Hidden before sending") {
		t.Error("issue lost useful text")
	}
}

func TestPublicRepositoryRefused(t *testing.T) {
	g := newFake()
	g.private = false
	_, ts := newReceiver(t, g, Config{})
	if st, out := post(t, ts.URL+"/v1/feedback", feedback(id1)); st != 503 || out["error"] != "not_configured" || len(g.issues) != 0 {
		t.Errorf("%d %v", st, out)
	}
	g2 := newFake()
	g2.private = false
	_, ts2 := newReceiver(t, g2, Config{AllowPublic: true})
	if st, _ := post(t, ts2.URL+"/v1/feedback", feedback(id1)); st != 201 || len(g2.files) != 0 {
		t.Errorf("public allowed: %d, %d screenshots (want 0)", st, len(g2.files))
	}
}

func TestBadReportsRefused(t *testing.T) {
	g := newFake()
	_, ts := newReceiver(t, g, Config{})
	f := feedback(id1)
	f.Category = "spam"
	if st, out := post(t, ts.URL+"/v1/feedback", f); st != 400 || out["error"] != "bad_category" {
		t.Errorf("%d %v", st, out)
	}
	if st, _ := post(t, ts.URL+"/v1/feedback", []byte(`{"schema":1,"kind":"khoj-feedback","extra":1}`)); st != 400 {
		t.Errorf("unknown field: %d", st)
	}
	req, _ := http.NewRequest("POST", ts.URL+"/v1/feedback", strings.NewReader("x"))
	req.Header.Set("Content-Type", "text/plain")
	if res, _ := http.DefaultClient.Do(req); res.StatusCode != 415 {
		t.Errorf("text/plain: %d", res.StatusCode)
	}
	if len(g.issues) != 0 {
		t.Error("issue filed for a bad report")
	}
}

func TestRateLimit(t *testing.T) {
	g := newFake()
	_, ts := newReceiver(t, g, Config{IssuesPerDay: 3})
	for i := 0; i < 4; i++ {
		f := feedback(fmt.Sprintf("2b9f1c2e-3d4a-4b5c-8d6e-7f8091a2b3c%d", i))
		f.Screenshot = nil
		st, _ := post(t, ts.URL+"/v1/feedback", f)
		if want := map[bool]int{true: 201, false: 429}[i < 3]; st != want {
			t.Errorf("report %d: %d, want %d", i, st, want)
		}
	}
	for i := 0; i < 30; i++ {
		post(t, ts.URL+"/v1/feedback", []byte(`{}`))
	}
	if st, _ := post(t, ts.URL+"/v1/feedback", []byte(`{}`)); st != 429 {
		t.Errorf("per-address limit: %d", st)
	}
}

func TestUploadSavedFiles(t *testing.T) {
	g := newFake()
	_, ts := newReceiver(t, g, Config{})
	f := feedback(id1)
	payload, _ := json.Marshal(f)
	file, _ := report.NewFile(payload)
	tampered := bytes.Replace(file, []byte(`"books"`), []byte(`"ask"`), 1)
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	for name, b := range map[string][]byte{"khoj-feedback-a.json": file, "khoj-feedback-b.json": tampered, "notes.txt": []byte("hello")} {
		w, _ := mw.CreateFormFile("file", name)
		_, _ = w.Write(b)
	}
	_ = mw.Close()
	res, err := http.Post(ts.URL+"/upload", mw.FormDataContentType(), &buf)
	if err != nil {
		t.Fatal(err)
	}
	page, _ := io.ReadAll(res.Body)
	if !strings.Contains(string(page), "Sent: report 101") || !strings.Contains(string(page), "changed after it was saved") ||
		!strings.Contains(string(page), "not a Khoj OS feedback file") {
		t.Errorf("page:\n%s", page)
	}
	if len(g.issues) != 1 || !strings.Contains(fmt.Sprint(g.issues[0]["labels"]), "via:usb") {
		t.Errorf("issues: %v", g.issues)
	}
	get, _ := http.Get(ts.URL + "/upload")
	if csp := get.Header.Get("Content-Security-Policy"); !strings.Contains(csp, "default-src 'none'") {
		t.Errorf("csp %q", csp)
	}
	// The saved file posted directly works too, and counts as the same report.
	if st, out := post(t, ts.URL+"/v1/feedback", file); st != 200 || out["duplicate"] != true {
		t.Errorf("file posted: %d %v", st, out)
	}
}

func TestGitHubApp(t *testing.T) {
	key, _ := rsa.GenerateKey(rand.Reader, 2048)
	g := newFake()
	g.appKey = &key.PublicKey
	dir := t.TempDir()
	kf := filepath.Join(dir, "app.pem")
	_ = os.WriteFile(kf, pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(key)}), 0o600)
	_, ts := newReceiver(t, g, Config{AppID: "12345", AppInstallation: "77", AppKeyFile: kf})
	for i := 0; i < 2; i++ {
		f := feedback(fmt.Sprintf("3b9f1c2e-3d4a-4b5c-8d6e-7f8091a2b3c%d", i))
		if st, out := post(t, ts.URL+"/v1/feedback", f); st != 201 {
			t.Fatalf("%d %v", st, out)
		}
	}
	if g.tokens != 1 {
		t.Errorf("installation tokens: %d (want 1, cached)", g.tokens)
	}
}

func health(day, ver string, boots, good int, trials, rollbacks map[string]int) map[string]any {
	return map[string]any{"schema": 1, "kind": "khoj-health", "day": day, "channel": "beta", "version": ver,
		"boots": boots, "boots_good": good, "trials": trials, "rollbacks": rollbacks, "crashes": map[string]int{"khoj-tutor": 1}}
}

func TestHealthTotalsAndSuppression(t *testing.T) {
	g := newFake()
	r, ts := newReceiver(t, g, Config{MinReports: 5})
	day := time.Now().AddDate(0, 0, -1).Format("2006-01-02")
	// Four computers took 2026.12.24.3; one of them rolled back to 2026.12.20.1.
	for i := 0; i < 4; i++ {
		rb := map[string]int{}
		ver := "2026.12.24.3"
		if i == 0 {
			rb["2026.12.24.3"] = 1
			ver = "2026.12.20.1"
		}
		if st, out := post(t, ts.URL+"/v1/health", health(day, ver, 2, 2, map[string]int{"2026.12.24.3": 1}, rb)); st != 204 {
			t.Fatalf("%d %v", st, out)
		}
	}
	res, _ := http.Get(ts.URL + "/v1/health/summary?channel=beta")
	var sum struct {
		Versions []VersionSummary `json:"versions"`
	}
	_ = json.NewDecoder(res.Body).Decode(&sum)
	for _, v := range sum.Versions {
		if !v.Suppressed || v.RollbackPct != nil || v.Boots != nil {
			t.Errorf("fewer than 5 reports must be suppressed: %+v", v)
		}
	}
	post(t, ts.URL+"/v1/health", health(day, "2026.12.24.3", 3, 2, map[string]int{"2026.12.24.3": 1}, nil))
	res, _ = http.Get(ts.URL + "/v1/health/summary?channel=beta&version=2026.12.24.3")
	_ = json.NewDecoder(res.Body).Decode(&sum)
	if len(sum.Versions) != 1 {
		t.Fatalf("summary %+v", sum)
	}
	v := sum.Versions[0]
	if v.Suppressed || *v.Trials != 5 || *v.Rollbacks != 1 || *v.RollbackPct != 20 || *v.Boots != 9 || *v.BootSuccessPct != 88.9 ||
		v.Crashes["khoj-tutor"] != 4 {
		t.Errorf("totals %+v", v)
	}
	// Nothing about single reports is kept: only the totals file.
	entries, _ := os.ReadDir(r.cfg.StateDir)
	for _, e := range entries {
		if e.Name() != "health-totals.json" && e.Name() != "seen.json" {
			t.Errorf("unexpected state file %s", e.Name())
		}
	}
	b, _ := os.ReadFile(filepath.Join(r.cfg.StateDir, "health-totals.json"))
	if strings.Contains(string(b), "127.0.0.1") {
		t.Error("an address was stored")
	}
	if st, _ := post(t, ts.URL+"/v1/health", map[string]any{"schema": 1, "kind": "khoj-health", "day": day, "channel": "beta",
		"version": "2026.12.24.3", "boots": 1, "boots_good": 1, "device_id": "x"}); st != 400 {
		t.Errorf("an id in a health report: %d", st)
	}
	if res, _ := http.Get(ts.URL + "/v1/health/summary?channel=dev"); res.StatusCode != 400 {
		t.Errorf("dev channel: %d", res.StatusCode)
	}
}

func TestFence(t *testing.T) {
	if got := fence("a ```` b", "text"); !strings.HasPrefix(got, "`````text\n") {
		t.Errorf("%q", got)
	}
}
