package main

import (
	"bytes"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"hash/crc32"
	"image"
	"image/color"
	"image/png"
	"io"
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

// fakePolicyd is khoj-policyd's HTTP API, as much of it as this service uses.
type fakePolicyd struct {
	mu       sync.Mutex
	state    map[string]any
	narrow   bool // has PUT /v1/update
	keep     bool // keeps update_channel
	puts     []map[string]any
	pinCheck int
}

func (f *fakePolicyd) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var body map[string]any
	if r.Method != http.MethodGet {
		_ = json.NewDecoder(r.Body).Decode(&body)
		if r.Header.Get("Origin") != "" {
			w.WriteHeader(403)
			return
		}
	}
	pinOK := func() bool {
		if body["guardian_pin"] != "4826" {
			w.WriteHeader(403)
			_, _ = io.WriteString(w, `{"error":"pin_wrong","attempts_left":4}`)
			return false
		}
		return true
	}
	switch {
	case r.Method == http.MethodGet && r.URL.Path == "/v1/state":
		_ = json.NewEncoder(w).Encode(f.state)
	case r.URL.Path == "/v1/pin/check":
		f.pinCheck++
		if pinOK() {
			w.WriteHeader(204)
		}
	case r.URL.Path == "/v1/update" && f.narrow, r.URL.Path == "/v1/policy":
		if !pinOK() {
			return
		}
		if f.state["linked"] == true {
			w.WriteHeader(409)
			_, _ = io.WriteString(w, `{"error":"linked"}`)
			return
		}
		f.puts = append(f.puts, body)
		pol := f.state["policy"].(map[string]any)
		ch, _ := body["channel"].(string)
		if p, ok := body["policy"].(map[string]any); ok {
			ch, _ = p["update_channel"].(string)
		}
		if f.keep {
			pol["update_channel"] = ch
		}
		_ = json.NewEncoder(w).Encode(f.state)
	default:
		w.WriteHeader(404)
		_, _ = io.WriteString(w, `{"error":"not_found"}`)
	}
}

type env struct {
	t        *testing.T
	srv      *Server
	ts       *httptest.Server
	pd       *fakePolicyd
	dir      string
	received chan []byte
}

func writeScript(t *testing.T, dir, name, body string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte("#!/bin/sh\n"+body), 0o755); err != nil {
		t.Fatal(err)
	}
}

func newEnv(t *testing.T) *env {
	t.Helper()
	dir := t.TempDir()
	bin := filepath.Join(dir, "bin")
	_ = os.Mkdir(bin, 0o755)
	journal, _ := filepath.Abs("../scrub/testdata/journal-sample.jsonl")
	// Fake system tools: the journal sample, one failed unit, systemctl start recorded in a file.
	writeScript(t, bin, "journalctl", `case "$*" in *MESSAGE_ID=*) cat "`+filepath.Join(dir, "exits.jsonl")+`" 2>/dev/null ;; *) cat "`+journal+`" ;; esac`+"\n")
	writeScript(t, bin, "systemctl", `case "$1" in
list-units) echo "khoj-tutor.service loaded failed failed Khoj tutor"; echo "user@1001.service loaded failed failed User Manager" ;;
is-active) echo inactive; exit 3 ;;
start) echo "$*" >> "`+filepath.Join(dir, "started")+`" ;;
esac
`)
	writeScript(t, bin, "khoj-hwreport", `echo '{"schema":1,"cpu":"Intel(R) Celeron(R) N4020","ram_gb":4,"serial":"SN 4f1c2d3e4a5b6c7d8e9f0a1b2c3d4e5f"}'`+"\n")
	t.Setenv("PATH", bin+":"+os.Getenv("PATH"))

	pd := &fakePolicyd{state: map[string]any{
		"onboarded": true, "mode": "home", "language": "en", "linked": false, "dashboard_url": nil,
		"server_name": nil, "device_id": "dev-7f3a9c", "device_name": "Asha's laptop",
		"policy": map[string]any{"version": 1.0, "exam_mode": false, "update_channel": "stable"},
	}, keep: true}
	pts := httptest.NewServer(pd)
	t.Cleanup(pts.Close)

	received := make(chan []byte, 4)
	recv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		received <- append([]byte(r.Header.Get("X-Khoj-Via")+" "+r.URL.Path+"\n"), b...)
		w.WriteHeader(201)
		_, _ = io.WriteString(w, `{"issue":42,"duplicate":false}`)
	}))
	t.Cleanup(recv.Close)

	status := filepath.Join(dir, "status.json")
	_ = os.WriteFile(status, []byte(`{"state":"idle","message":null,"updated_at":"2026-12-25T09:00:00+05:30",`+
		`"booted":"3b5f1e0c9a8d7c6b5a4f3e2d1c0b9a8f7e6d5c4b3a2f1e0d9c8b7a6f5e4d3c2b1","booted_version":"2026.12.24.3",`+
		`"staged":null,"staged_version":null,"source":null,"reboot_approved":false,"checked_at":"2026-12-25T08:40:00+05:30"}`), 0o644)
	www := filepath.Join(dir, "www")
	_ = os.MkdirAll(filepath.Join(www, "feedback"), 0o755)
	_ = os.WriteFile(filepath.Join(www, "feedback", "index.html"), []byte("<!doctype html>feedback"), 0o644)
	_ = os.WriteFile(filepath.Join(dir, "machine-id"), []byte("4f1c2d3e4a5b6c7d8e9f0a1b2c3d4e5f\n"), 0o644)

	srv, err := New(Config{Root: www, Policyd: pts.URL, Web: "http://127.0.0.1:1", Profiles: "http://127.0.0.1:1",
		StatusFile: status, BootLog: filepath.Join(dir, "boot-log"), HWSummary: filepath.Join(dir, "none.json"),
		StateDir: filepath.Join(dir, "state"), MachineID: filepath.Join(dir, "machine-id"), FeedbackURL: recv.URL})
	if err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewServer(srv)
	t.Cleanup(ts.Close)
	return &env{t: t, srv: srv, ts: ts, pd: pd, dir: dir, received: received}
}

func (e *env) do(method, path string, body any, hdr ...string) (int, map[string]any) {
	e.t.Helper()
	var rd io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		rd = bytes.NewReader(b)
	}
	req, _ := http.NewRequest(method, e.ts.URL+path, rd)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	for i := 0; i+1 < len(hdr); i += 2 {
		req.Header.Set(hdr[i], hdr[i+1])
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		e.t.Fatal(err)
	}
	defer res.Body.Close()
	var out map[string]any
	_ = json.NewDecoder(res.Body).Decode(&out)
	return res.StatusCode, out
}

func pngData(t *testing.T) string {
	img := image.NewRGBA(image.Rect(0, 0, 40, 30))
	for x := 0; x < 40; x++ {
		img.Set(x, 10, color.RGBA{20, 70, 160, 255})
	}
	var b bytes.Buffer
	_ = png.Encode(&b, img)
	// A text chunk, as a camera or a screenshot tool might add: it must not survive.
	raw := b.Bytes()
	data := []byte("tEXtComment\x00Asha")
	chunk := binary.BigEndian.AppendUint32(nil, uint32(len(data)-4))
	chunk = append(chunk, data...)
	chunk = binary.BigEndian.AppendUint32(chunk, crc32.ChecksumIEEE(data))
	raw = append(raw[:33:33], append(chunk, raw[33:]...)...)
	return base64.StdEncoding.EncodeToString(raw)
}

func TestHostAndOrigin(t *testing.T) {
	e := newEnv(t)
	req, _ := http.NewRequest("GET", e.ts.URL+"/feedback/", nil)
	req.Host = "evil.example"
	res, _ := http.DefaultClient.Do(req)
	if res.StatusCode != 421 {
		t.Errorf("foreign host: %d", res.StatusCode)
	}
	if st, _ := e.do("POST", "/api/updates/v1/check", map[string]any{}, "Origin", "http://evil.example"); st != 403 {
		t.Errorf("foreign origin: %d", st)
	}
	if st, _ := e.do("POST", "/api/updates/v1/check", map[string]any{}, "Origin", "http://127.0.0.1:8730"); st != 202 {
		t.Errorf("shell origin: %d", st)
	}
	res, _ = http.Get(e.ts.URL + "/feedback/")
	if csp := res.Header.Get("Content-Security-Policy"); !strings.Contains(csp, "script-src 'self'") ||
		res.Header.Get("Cross-Origin-Embedder-Policy") != "require-corp" {
		t.Errorf("headers: %v", res.Header)
	}
}

// The lab notices (docs/contracts.md) reach the shared runtime on this port too: khoj-web's list, GET only.
func TestNotificationsPassThrough(t *testing.T) {
	e := newEnv(t)
	web := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/system/notifications" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"notifications":[{"id":"ups-power","kind":"warn","title":{"en":"Running on battery"}}]}`)
	}))
	t.Cleanup(web.Close)
	e.srv.cfg.Web = web.URL
	st, body := e.do("GET", "/api/system/notifications", nil)
	if list, _ := body["notifications"].([]any); st != 200 || len(list) != 1 {
		t.Errorf("GET: %d %v", st, body)
	}
	if st, _ := e.do("POST", "/api/system/notifications", map[string]any{}, "Origin", "http://127.0.0.1:8730"); st != 405 {
		t.Errorf("POST: %d", st)
	}
}

func TestPrepareShowsExactlyWhatIsSent(t *testing.T) {
	e := newEnv(t)
	st, out := e.do("POST", "/api/feedback/v1/prepare", map[string]any{
		"category": "books", "role": "student", "how_often": "always", "language": "hi",
		"description": "Asha's laptop: books do not open. Call 98765 43210.", "include_system": true,
		"screenshot":         map[string]any{"type": "image/png", "width": 40, "height": 30, "data": pngData(t)},
		"screenshot_consent": true,
	})
	if st != 200 {
		t.Fatalf("prepare: %d %v", st, out)
	}
	shown, _ := json.Marshal(out["payload"])
	text := string(shown)
	for _, bad := range []string{"Asha", "98765", "4f1c2d3e4a5b", "Sharma", "192.0.2.44", "kp-asha", "rahul", "Comment"} {
		if strings.Contains(text, bad) {
			t.Errorf("%q in the report", bad)
		}
	}
	var f report.Feedback
	_ = json.Unmarshal(shown, &f)
	if f.System == nil || f.System.Version != "2026.12.24.3" || f.System.Commit != "3b5f1e0c9a8d" ||
		len(f.System.FailedUnits) != 2 || len(f.System.Journal) == 0 || f.System.Channel != "stable" {
		t.Errorf("system report: %+v", f.System)
	}
	if !strings.Contains(string(f.System.Hardware), "Celeron") || strings.Contains(string(f.System.Hardware), "4f1c") {
		t.Errorf("hardware: %s", f.System.Hardware)
	}
	raw, _ := base64.StdEncoding.DecodeString(f.Screenshot.Data)
	if bytes.Contains(raw, []byte("Asha")) {
		t.Error("the picture's text chunk survived")
	}
	if f.Hidden["computer"] == 0 || f.Hidden["phone"] == 0 {
		t.Errorf("hidden: %v", f.Hidden)
	}

	// Send: the receiver gets the very bytes shown.
	id, sum := out["id"].(string), out["sha256"].(string)
	if st, _ := e.do("POST", "/api/feedback/v1/send", map[string]any{"id": id, "sha256": "x" + sum[1:]}); st != 404 {
		t.Errorf("wrong checksum: %d", st)
	}
	if out["needs_consent"] != true {
		t.Errorf("words and a picture need consent: %v", out["needs_consent"])
	}
	// Words and a picture: a guardian (or the school admin) says yes with the PIN, at the moment of sending (B1).
	if st, out := e.do("POST", "/api/feedback/v1/send", map[string]any{"id": id, "sha256": sum}); st != 403 || out["error"] != "consent_required" {
		t.Errorf("no PIN: %d %v", st, out)
	}
	if st, out := e.do("POST", "/api/feedback/v1/send", map[string]any{"id": id, "sha256": sum, "guardian_pin": "1111"}); st != 403 || out["error"] != "pin_wrong" {
		t.Errorf("wrong PIN: %d %v", st, out)
	}
	select {
	case got := <-e.received:
		t.Fatalf("sent without consent: %q", got[:40])
	default:
	}
	st, out = e.do("POST", "/api/feedback/v1/send", map[string]any{"id": id, "sha256": sum, "guardian_pin": "4826"})
	if st != 200 || out["issue"] != 42.0 {
		t.Fatalf("send: %d %v", st, out)
	}
	got := <-e.received
	head, body, _ := bytes.Cut(got, []byte("\n"))
	if string(head) != "device /v1/feedback" {
		t.Errorf("sent to %q", head)
	}
	var sentPayload, shownPayload any
	_ = json.Unmarshal(body, &sentPayload)
	_ = json.Unmarshal(shown, &shownPayload)
	a, _ := json.Marshal(sentPayload)
	b, _ := json.Marshal(shownPayload)
	if !bytes.Equal(a, b) {
		t.Error("sent payload differs from the one shown")
	}
	if st, _ := e.do("POST", "/api/feedback/v1/send", map[string]any{"id": id, "sha256": sum, "guardian_pin": "4826"}); st != 404 {
		t.Errorf("sent twice: %d", st)
	}
}

// The category and the scrubbed system report alone need no PIN; words, a picture, or a saved file with either do.
func TestOnlyCategoryAndSystemNeedNoPIN(t *testing.T) {
	e := newEnv(t)
	st, out := e.do("POST", "/api/feedback/v1/prepare", map[string]any{"category": "sound", "role": "student",
		"description": "   ", "include_system": true})
	if st != 200 || out["needs_consent"] != false {
		t.Fatalf("prepare: %d %v", st, out)
	}
	if st, out := e.do("POST", "/api/feedback/v1/send", map[string]any{"id": out["id"], "sha256": out["sha256"]}); st != 200 {
		t.Fatalf("send without PIN: %d %v", st, out)
	}
	<-e.received
	_, out = e.do("POST", "/api/feedback/v1/prepare", map[string]any{"category": "sound", "description": "my words"})
	if st, out := e.do("POST", "/api/feedback/v1/file", map[string]any{"id": out["id"], "sha256": out["sha256"]}); st != 403 || out["error"] != "consent_required" {
		t.Errorf("save words without PIN: %d %v", st, out)
	}
}

func TestScreenshotNeedsConsentAndExamModeStops(t *testing.T) {
	e := newEnv(t)
	shot := map[string]any{"type": "image/png", "width": 40, "height": 30, "data": pngData(t)}
	if st, out := e.do("POST", "/api/feedback/v1/prepare", map[string]any{"category": "other", "description": "x",
		"screenshot": shot}); st != 400 || out["error"] != "screenshot_consent" {
		t.Errorf("no consent: %d %v", st, out)
	}
	e.pd.state["policy"].(map[string]any)["exam_mode"] = true
	if st, out := e.do("POST", "/api/feedback/v1/prepare", map[string]any{"category": "other", "description": "x"}); st != 403 {
		t.Errorf("exam mode: %d %v", st, out)
	}
}

func TestSaveFileAndSendItLater(t *testing.T) {
	e := newEnv(t)
	_, out := e.do("POST", "/api/feedback/v1/prepare", map[string]any{"category": "wifi", "description": "no wifi",
		"language": "en", "include_system": false})
	post := func(path string, body any) *http.Response {
		b, _ := json.Marshal(body)
		req, _ := http.NewRequest("POST", e.ts.URL+path, bytes.NewReader(b))
		req.Header.Set("Content-Type", "application/json")
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		return res
	}
	res := post("/api/feedback/v1/file", map[string]any{"id": out["id"], "sha256": out["sha256"], "guardian_pin": "4826"})
	if res.StatusCode != 200 || !strings.Contains(res.Header.Get("Content-Disposition"), "khoj-feedback-") {
		t.Fatalf("file: %v", res)
	}
	file, _ := io.ReadAll(res.Body)
	if res := post("/api/feedback/v1/send-file", map[string]any{"file": string(file)}); res.StatusCode != 403 {
		t.Errorf("saved words sent without this computer's PIN: %d", res.StatusCode)
	}
	res = post("/api/feedback/v1/send-file", map[string]any{"file": string(file), "guardian_pin": "4826"})
	if res.StatusCode != 200 {
		b, _ := io.ReadAll(res.Body)
		t.Fatalf("send-file: %d %s", res.StatusCode, b)
	}
	got := <-e.received
	if !bytes.HasPrefix(got, []byte("usb /v1/feedback\n")) {
		t.Errorf("got %q", got[:30])
	}
	bad := bytes.Replace(file, []byte("no wifi"), []byte("hacked!"), 1)
	res = post("/api/feedback/v1/send-file", map[string]any{"file": string(bad), "guardian_pin": "4826"})
	if res.StatusCode != 400 {
		t.Errorf("tampered file: %d", res.StatusCode)
	}
}

func TestNotConfigured(t *testing.T) {
	e := newEnv(t)
	e.srv.cfg.FeedbackURL = ""
	_, out := e.do("POST", "/api/feedback/v1/prepare", map[string]any{"category": "wifi", "description": "x"})
	st, out := e.do("POST", "/api/feedback/v1/send", map[string]any{"id": out["id"], "sha256": out["sha256"], "guardian_pin": "4826"})
	if st != 503 || out["error"] != "not_configured" {
		t.Errorf("%d %v", st, out)
	}
}

func TestUpdatesStatusAndCheck(t *testing.T) {
	e := newEnv(t)
	st, out := e.do("GET", "/api/updates/v1/status", nil)
	if st != 200 || out["version"] != "2026.12.24.3" || out["channel"] != "stable" || out["change_with"] != "guardian_pin" ||
		out["checked_at"] != "2026-12-25T08:40:00+05:30" {
		t.Fatalf("status: %v", out)
	}
	e.pd.state["mode"] = "school"
	if _, out := e.do("GET", "/api/updates/v1/status", nil); out["change_with"] != "admin_pin" {
		t.Errorf("school: %v", out["change_with"])
	}
	if st, _ := e.do("POST", "/api/updates/v1/check", map[string]any{}); st != 202 {
		t.Errorf("check: %d", st)
	}
	b, _ := os.ReadFile(filepath.Join(e.dir, "started"))
	if !strings.Contains(string(b), "start --no-block --no-ask-password khoj-update.service") {
		t.Errorf("started: %q", b)
	}
	e.pd.state["policy"].(map[string]any)["updates_paused"] = true
	if st, out := e.do("POST", "/api/updates/v1/check", map[string]any{}); st != 409 || out["error"] != "paused" {
		t.Errorf("paused: %d %v", st, out)
	}
}

func TestChannelSwitch(t *testing.T) {
	e := newEnv(t)
	if st, out := e.do("POST", "/api/updates/v1/channel", map[string]any{"guardian_pin": "4826", "channel": "canary"}); st != 400 ||
		out["error"] != "canary_not_accepted" {
		t.Errorf("canary without the warning: %d %v", st, out)
	}
	if st, out := e.do("POST", "/api/updates/v1/channel", map[string]any{"guardian_pin": "1111", "channel": "beta"}); st != 403 ||
		out["attempts_left"] != 4.0 {
		t.Errorf("wrong PIN: %d %v", st, out)
	}
	// Older policyd: no narrow endpoint; the whole policy is sent back with the channel changed.
	st, out := e.do("POST", "/api/updates/v1/channel", map[string]any{"guardian_pin": "4826", "channel": "beta"})
	if st != 200 || out["channel"] != "beta" {
		t.Fatalf("beta: %d %v", st, out)
	}
	last := e.pd.puts[len(e.pd.puts)-1]
	if pol, ok := last["policy"].(map[string]any); !ok || pol["update_channel"] != "beta" || pol["version"] != 1.0 {
		t.Errorf("full policy put: %v", last)
	}
	e.pd.narrow = true
	st, out = e.do("POST", "/api/updates/v1/channel", map[string]any{"guardian_pin": "4826", "channel": "canary", "accept_risk": true})
	if st != 200 || out["channel"] != "canary" {
		t.Fatalf("canary: %d %v", st, out)
	}
	if last := e.pd.puts[len(e.pd.puts)-1]; last["channel"] != "canary" || last["policy"] != nil {
		t.Errorf("narrow put: %v", last)
	}
	e.pd.keep = false
	if st, out := e.do("POST", "/api/updates/v1/channel", map[string]any{"guardian_pin": "4826", "channel": "stable"}); st != 409 ||
		out["error"] != "not_kept" {
		t.Errorf("policyd dropped the field: %d %v", st, out)
	}
	e.pd.state["linked"] = true
	if st, out := e.do("POST", "/api/updates/v1/channel", map[string]any{"guardian_pin": "4826", "channel": "beta"}); st != 409 ||
		out["error"] != "linked" {
		t.Errorf("linked: %d %v", st, out)
	}
}

func TestOldDevChannelShowsAsCanary(t *testing.T) {
	e := newEnv(t)
	e.pd.state["policy"].(map[string]any)["update_channel"] = "dev"
	if _, out := e.do("GET", "/api/updates/v1/status", nil); out["channel"] != "canary" {
		t.Errorf("dev: %v", out["channel"])
	}
}

func TestRestartNeedsStagedAndPIN(t *testing.T) {
	e := newEnv(t)
	if st, _ := e.do("POST", "/api/updates/v1/restart", map[string]any{"guardian_pin": "4826"}); st != 409 {
		t.Errorf("nothing staged: %d", st)
	}
	_ = os.WriteFile(e.srv.cfg.StatusFile, []byte(`{"state":"staged","booted_version":"2026.12.24.3","staged_version":"2026.12.25.1"}`), 0o644)
	if st, _ := e.do("POST", "/api/updates/v1/restart", map[string]any{"guardian_pin": "0000"}); st != 403 {
		t.Errorf("wrong PIN: %d", st)
	}
	if st, _ := e.do("POST", "/api/updates/v1/restart", map[string]any{"guardian_pin": "4826"}); st != 202 {
		t.Errorf("approve: %d", st)
	}
	b, _ := os.ReadFile(filepath.Join(e.dir, "started"))
	if !strings.Contains(string(b), "khoj-update-approve.service") {
		t.Errorf("started: %q", b)
	}
}

func TestHealthCountsOptInOnly(t *testing.T) {
	e := newEnv(t)
	got := make(chan []byte, 10)
	hs := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		got <- b
		w.WriteHeader(204)
	}))
	defer hs.Close()
	e.srv.cfg.HealthURL = hs.URL
	now := time.Date(2026, 12, 25, 10, 0, 0, 0, time.Local)
	e.srv.now = func() time.Time { return now }
	day := "2026-12-24"
	_ = os.WriteFile(e.srv.cfg.BootLog, []byte(strings.Join([]string{
		"2026-12-24T07:00:00+05:30 boot 2026.12.23.1 beta",
		"2026-12-24T07:01:00+05:30 good 2026.12.23.1 beta",
		"2026-12-24T19:00:00+05:30 trial 2026.12.24.3 beta",
		"2026-12-24T19:00:00+05:30 boot 2026.12.24.3 beta",
		"2026-12-24T19:06:00+05:30 rollback 2026.12.24.3 beta",
		"2026-12-24T19:06:30+05:30 boot 2026.12.23.1 beta",
		"2026-12-24T19:07:00+05:30 good 2026.12.23.1 beta",
		"2026-12-23T07:00:00+05:30 boot 2026.12.23.1 beta",
		"nonsense line from someone",
	}, "\n")), 0o644)
	_ = os.WriteFile(filepath.Join(e.dir, "exits.jsonl"), []byte(strings.Join([]string{
		`{"UNIT":"khoj-tutor.service","EXIT_CODE":"dumped","EXIT_STATUS":"11"}`,
		`{"UNIT":"khoj-tutor.service","EXIT_CODE":"killed","EXIT_STATUS":"9"}`,
		`{"UNIT":"khoj-update-usb@sdb1.service","EXIT_CODE":"exited","EXIT_STATUS":"1"}`,
		`{"UNIT":"khoj-web.service","EXIT_CODE":"exited","EXIT_STATUS":"0"}`,
		`{"UNIT":"cups.service","EXIT_CODE":"dumped","EXIT_STATUS":"6"}`,
	}, "\n")), 0o644)

	e.srv.sendHealth(t.Context())
	select {
	case b := <-got:
		t.Fatalf("sent without opt-in: %s", b)
	default:
	}
	if st, _ := e.do("POST", "/api/health/v1/opt-in", map[string]any{"guardian_pin": "0000", "opt_in": true}); st != 403 {
		t.Errorf("wrong PIN: %d", st)
	}
	if st, out := e.do("POST", "/api/health/v1/opt-in", map[string]any{"guardian_pin": "4826", "opt_in": true}); st != 200 {
		t.Fatalf("opt in: %d %v", st, out)
	}
	// Opting in today sends nothing from before: today's counts go tomorrow.
	e.srv.sendHealth(t.Context())
	if len(got) != 0 {
		t.Fatal("sent a day from before the opt-in")
	}
	now = now.AddDate(0, 0, 1)
	h := e.srv.healthFor(t.Context(), e.srv.policy(t.Context()), day)
	if h.Boots != 3 || h.BootsGood != 2 || h.Trials["2026.12.24.3"] != 1 || h.Rollbacks["2026.12.24.3"] != 1 ||
		h.Crashes["khoj-tutor"] != 2 || h.Crashes["khoj-update-usb"] != 1 || len(h.Crashes) != 2 {
		t.Errorf("counts: %+v", h)
	}
	_ = os.WriteFile(e.srv.cfg.BootLog, []byte("2026-12-25T07:00:00+05:30 boot 2026.12.24.3 beta\n"), 0o644)
	e.srv.sendHealth(t.Context())
	b := <-got
	var sent map[string]any
	_ = json.Unmarshal(b, &sent)
	if sent["day"] != "2026-12-25" || sent["boots"] != 1.0 {
		t.Errorf("sent %s", b)
	}
	for _, k := range []string{"device_id", "machine", "id", "name", "ip"} {
		if _, ok := sent[k]; ok {
			t.Errorf("%s in a health report", k)
		}
	}
	if _, err := report.DecodeHealth(b, now); err != nil {
		t.Errorf("receiver would refuse: %v", err)
	}
	// Turning it off stops it.
	e.do("POST", "/api/health/v1/opt-in", map[string]any{"guardian_pin": "4826", "opt_in": false})
	now = now.AddDate(0, 0, 2)
	e.srv.sendHealth(t.Context())
	if len(got) != 0 {
		t.Error("sent after opting out")
	}
	// A school's policy wins and the local switch is refused.
	e.pd.state["policy"].(map[string]any)["health_reports"] = true
	if st, _ := e.do("POST", "/api/health/v1/opt-in", map[string]any{"guardian_pin": "4826", "opt_in": false}); st != 409 {
		t.Errorf("policy: %d", st)
	}
}

func TestVersionFromOSRelease(t *testing.T) {
	dir := t.TempDir()
	osr := filepath.Join(dir, "os-release")
	if err := os.WriteFile(osr, []byte("ID=khoj\nIMAGE_VERSION=\"2026.12.3-beta\"\nKHOJ_CHANNEL=beta\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	s := &Server{cfg: Config{OSRelease: osr}}
	if v := s.bootedVersion(&updateStatus{}); v != "2026.12.3-beta" {
		t.Errorf("os-release version: %q", v)
	}
	v := "2026.12.24.3"
	if got := s.bootedVersion(&updateStatus{BootedVersion: &v}); got != v {
		t.Errorf("khoj-update's version first: %q", got)
	}
	bad := "<b>"
	s.cfg.OSRelease = filepath.Join(dir, "missing")
	if got := s.bootedVersion(&updateStatus{BootedVersion: &bad}); got != "unknown" {
		t.Errorf("bad version: %q", got)
	}
}
