package main

import (
	"bytes"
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

type env struct {
	srv     *Server
	ts      *httptest.Server
	store   *Store
	profile string
	tts     *httptest.Server
}

func newEnv(t *testing.T) *env {
	t.Helper()
	dir := t.TempDir()
	www := filepath.Join(dir, "www")
	content := filepath.Join(dir, "content", "en")
	for _, d := range []string{www, content} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	os.WriteFile(filepath.Join(www, "index.html"), []byte("<!doctype html><title>Read</title>"), 0o644)
	os.WriteFile(filepath.Join(content, "en-story-1.json"), []byte(`{"id":"en-story-1"}`), 0o644)
	os.WriteFile(filepath.Join(dir, "content", "ATTRIBUTION.md"), []byte("x"), 0o644)
	store, err := NewStore(filepath.Join(dir, "state"))
	if err != nil {
		t.Fatal(err)
	}
	e := &env{store: store, profile: "asha"}
	e.tts = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Origin") != "" {
			http.Error(w, `{"error":"forbidden_origin"}`, http.StatusForbidden)
			return
		}
		w.Header().Set("Content-Type", "audio/wav")
		w.Header().Set("X-Khoj-Voice", "test")
		io.WriteString(w, "RIFF")
	}))
	t.Cleanup(e.tts.Close)
	eng := &ScriptEngine{Script: map[string][]string{"en": {"the", "cat", "on", "the", "hat"}}, Unknown: map[string]bool{"zebu": true}, Step: 3200}
	srv, err := New(Config{Root: www, Content: filepath.Join(dir, "content"), Engine: eng, Store: store, TTS: e.tts.URL,
		Langs: AllLangs, Profile: func(*http.Request) string { return e.profile }})
	if err != nil {
		t.Fatal(err)
	}
	e.srv = srv
	e.ts = httptest.NewServer(srv)
	t.Cleanup(func() { e.ts.Close(); srv.Close() })
	return e
}

func (e *env) do(t *testing.T, method, path, ctype string, body []byte, hdr ...string) (*http.Response, []byte) {
	t.Helper()
	req, _ := http.NewRequest(method, e.ts.URL+path, bytes.NewReader(body))
	if ctype != "" {
		req.Header.Set("Content-Type", ctype)
	}
	for i := 0; i+1 < len(hdr); i += 2 {
		if hdr[i] == "Host" {
			req.Host = hdr[i+1]
		} else {
			req.Header.Set(hdr[i], hdr[i+1])
		}
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(res.Body)
	return res, b
}

func TestHeadersAndHostCheck(t *testing.T) {
	e := newEnv(t)
	res, _ := e.do(t, "GET", "/", "", nil)
	if res.StatusCode != 200 {
		t.Fatalf("GET /: %d", res.StatusCode)
	}
	for h, want := range map[string]string{
		"Content-Security-Policy":      "frame-ancestors 'self' http://127.0.0.1:8730",
		"Cross-Origin-Embedder-Policy": "require-corp",
		"Cross-Origin-Opener-Policy":   "same-origin",
		"Permissions-Policy":           "microphone=(self",
	} {
		if !strings.Contains(res.Header.Get(h), want) {
			t.Errorf("%s: %q, want %q", h, res.Header.Get(h), want)
		}
	}
	if !strings.Contains(res.Header.Get("Content-Security-Policy"), "script-src 'self' 'wasm-unsafe-eval';") {
		t.Error("CSP must not allow inline scripts")
	}
	if res, _ := e.do(t, "GET", "/", "", nil, "Host", "evil.example"); res.StatusCode != http.StatusMisdirectedRequest {
		t.Errorf("foreign host: %d", res.StatusCode)
	}
	if res, _ := e.do(t, "GET", "/content/en/en-story-1.json", "", nil); res.StatusCode != 200 {
		t.Errorf("content json: %d", res.StatusCode)
	}
	if res, _ := e.do(t, "GET", "/content/ATTRIBUTION.md", "", nil); res.StatusCode != 404 {
		t.Errorf("content non-json: %d", res.StatusCode)
	}
	if res, _ := e.do(t, "GET", "/books/data/pdf/x.pdf", "", nil); res.StatusCode != 404 {
		t.Errorf("book pdfs are not proxied: %d", res.StatusCode)
	}
}

func TestStatus(t *testing.T) {
	e := newEnv(t)
	_, b := e.do(t, "GET", "/api/v1/status", "", nil)
	var st struct {
		Languages []langStatus `json:"languages"`
		Levels    []string     `json:"levels"`
	}
	if err := json.Unmarshal(b, &st); err != nil {
		t.Fatal(err)
	}
	if len(st.Languages) != 8 || st.Languages[0].Code != "en" || !st.Languages[0].Listen || st.Languages[1].Listen {
		t.Errorf("languages %+v", st.Languages)
	}
	if len(st.Levels) != 5 {
		t.Errorf("levels %v", st.Levels)
	}
}

func startReading(t *testing.T, e *env, lang, text string) (string, []map[string]any) {
	t.Helper()
	body, _ := json.Marshal(map[string]string{"lang": lang, "level": "sentences", "text": text})
	res, b := e.do(t, "POST", "/api/v1/sessions", "application/json", body, "Origin", e.ts.URL)
	if res.StatusCode != http.StatusCreated {
		t.Fatalf("start: %d %s", res.StatusCode, b)
	}
	var out struct {
		ID     string           `json:"id"`
		Tokens []map[string]any `json:"tokens"`
	}
	if err := json.Unmarshal(b, &out); err != nil {
		t.Fatal(err)
	}
	return out.ID, out.Tokens
}

func TestReadingFollowsAlongAndSavesNumbersOnly(t *testing.T) {
	e := newEnv(t)
	id, tokens := startReading(t, e, "en", "The cat sat on the mat.")
	if len(tokens) != 6 || tokens[0]["t"] != "The" {
		t.Fatalf("tokens %v", tokens)
	}
	chunk := make([]byte, 3200) // 0.1 s; the script engine hears a word per 3200 bytes
	var live Live
	for i := 0; i < 3; i++ {
		res, b := e.do(t, "POST", "/api/v1/sessions/"+id+"/audio", "application/octet-stream", chunk, "Origin", e.ts.URL)
		if res.StatusCode != 200 {
			t.Fatalf("audio: %d %s", res.StatusCode, b)
		}
		json.Unmarshal(b, &live)
	}
	if live.Marks != "ccscpp" || live.Current != 4 {
		t.Errorf("live after 'the cat on': %+v", live)
	}
	for i := 0; i < 2; i++ {
		e.do(t, "POST", "/api/v1/sessions/"+id+"/audio", "application/octet-stream", chunk, "Origin", e.ts.URL)
	}
	res, b := e.do(t, "POST", "/api/v1/sessions/"+id+"/end", "application/json", []byte(`{"save":true}`), "Origin", e.ts.URL)
	if res.StatusCode != 200 {
		t.Fatalf("end: %d %s", res.StatusCode, b)
	}
	var fin struct {
		Marks   string  `json:"marks"`
		Summary Summary `json:"summary"`
		Saved   bool    `json:"saved"`
	}
	json.Unmarshal(b, &fin)
	if fin.Marks != "ccsccm" || !fin.Saved || fin.Summary.Correct != 4 || fin.Summary.Skipped != 1 || fin.Summary.Misread != 1 {
		t.Errorf("end: %s", b)
	}
	// The session is gone.
	if res, _ := e.do(t, "POST", "/api/v1/sessions/"+id+"/audio", "application/octet-stream", chunk, "Origin", e.ts.URL); res.StatusCode != 404 {
		t.Errorf("audio after end: %d", res.StatusCode)
	}
	// Progress has the numbers; the file has no words of the page.
	_, b = e.do(t, "GET", "/api/v1/progress", "", nil)
	var prog struct {
		Profile string   `json:"profile"`
		Records []Record `json:"records"`
		Days    []Day    `json:"days"`
	}
	json.Unmarshal(b, &prog)
	if prog.Profile != "asha" || len(prog.Records) != 1 || prog.Records[0].Correct != 4 || len(prog.Days) != 1 {
		t.Errorf("progress %s", b)
	}
	raw, _ := os.ReadFile(filepath.Join(e.store.dir, "asha.json"))
	for _, w := range []string{"cat", "mat", "sat"} {
		if strings.Contains(string(raw), w) {
			t.Errorf("records hold the word %q: %s", w, raw)
		}
	}
}

func TestReadingsBelongToTheirProfile(t *testing.T) {
	e := newEnv(t)
	id, _ := startReading(t, e, "en", "The cat sat.")
	e.profile = "ravi"
	if res, _ := e.do(t, "POST", "/api/v1/sessions/"+id+"/audio", "application/octet-stream", make([]byte, 320), "Origin", e.ts.URL); res.StatusCode != 404 {
		t.Errorf("another profile's reading: %d", res.StatusCode)
	}
}

func TestReadingRefusals(t *testing.T) {
	e := newEnv(t)
	post := func(body string, hdr ...string) int {
		res, _ := e.do(t, "POST", "/api/v1/sessions", "application/json", []byte(body), hdr...)
		return res.StatusCode
	}
	if c := post(`{"lang":"ta","level":"story","text":"x"}`, "Origin", e.ts.URL); c != http.StatusConflict {
		t.Errorf("no model: %d", c)
	}
	if c := post(`{"lang":"en","level":"poem","text":"x"}`, "Origin", e.ts.URL); c != 400 {
		t.Errorf("bad level: %d", c)
	}
	if c := post(`{"lang":"en","level":"story","text":"x"}`, "Origin", "http://evil.example"); c != 403 {
		t.Errorf("cross origin: %d", c)
	}
	if c := post(`{"lang":"en","level":"story","text":"x"}`, "Origin", "http://127.0.0.1:8730"); c != 201 {
		t.Errorf("the shell's origin: %d", c)
	}
	if c := post(`{"lang":"en","level":"story","text":"`+strings.Repeat("word ", 1000)+`"}`, "Origin", e.ts.URL); c != 413 {
		t.Errorf("too long: %d", c)
	}
	id, _ := startReading(t, e, "en", "one two")
	res, _ := e.do(t, "POST", "/api/v1/sessions/"+id+"/audio", "text/plain", []byte("ab"), "Origin", e.ts.URL)
	if res.StatusCode != 415 {
		t.Errorf("audio type: %d", res.StatusCode)
	}
	res, _ = e.do(t, "POST", "/api/v1/sessions/"+id+"/audio", "application/octet-stream", make([]byte, MaxChunkBytes+2), "Origin", e.ts.URL)
	if res.StatusCode != 400 {
		t.Errorf("chunk too big: %d", res.StatusCode)
	}
	// At most MaxSessions readings at once.
	for i := 0; i < MaxSessions; i++ {
		startReadingNoCheck(e, t)
	}
	if c := post(`{"lang":"en","level":"story","text":"x"}`, "Origin", e.ts.URL); c != 429 {
		t.Errorf("too many: %d", c)
	}
}

func startReadingNoCheck(e *env, t *testing.T) {
	e.do(t, "POST", "/api/v1/sessions", "application/json", []byte(`{"lang":"en","level":"story","text":"x y"}`), "Origin", e.ts.URL)
}

func TestUsageIsAggregateAndLocal(t *testing.T) {
	e := newEnv(t)
	today := time.Now().Format("2006-01-02")
	e.store.Add("asha", Record{Date: today, Lang: "hi", Level: "story", Words: 50, Read: 50, Correct: 45, Seconds: 90, WCPM: 30, Accuracy: 0.9})
	e.store.Add("asha", Record{Date: today, Lang: "hi", Level: "words", Words: 10, Read: 10, Correct: 10, Seconds: 30, WCPM: 20, Accuracy: 1})
	res, b := e.do(t, "GET", "/v1/usage?since="+today, "", nil)
	if res.StatusCode != 200 {
		t.Fatalf("usage: %d", res.StatusCode)
	}
	var u struct {
		Profiles []struct {
			ID   string `json:"id"`
			Days []Day  `json:"days"`
		} `json:"profiles"`
	}
	json.Unmarshal(b, &u)
	if len(u.Profiles) != 1 || len(u.Profiles[0].Days) != 1 {
		t.Fatalf("usage %s", b)
	}
	d := u.Profiles[0].Days[0]
	if d.Sessions != 2 || d.Minutes != 2 || d.Words != 55 || d.WCPM != 30 || d.Accuracy != 0.95 {
		t.Errorf("day %+v", d)
	}
	if res, _ := e.do(t, "GET", "/v1/usage?since="+today, "", nil, "Origin", "http://127.0.0.1:8730"); res.StatusCode != 403 {
		t.Errorf("usage from a page: %d", res.StatusCode)
	}
	// Erasing a profile's records.
	if res, _ := e.do(t, "DELETE", "/api/v1/progress", "", nil, "Origin", e.ts.URL); res.StatusCode != 204 {
		t.Errorf("erase: %d", res.StatusCode)
	}
	if recs, _ := e.store.Load("asha"); len(recs) != 0 {
		t.Errorf("records after erase: %v", recs)
	}
}

func TestTTSProxyDropsOrigin(t *testing.T) {
	e := newEnv(t)
	res, b := e.do(t, "POST", "/api/tts/v1/speak", "application/json", []byte(`{"text":"cat","lang":"en"}`), "Origin", e.ts.URL)
	if res.StatusCode != 200 || res.Header.Get("X-Khoj-Voice") != "test" || string(b) != "RIFF" {
		t.Errorf("tts: %d %s", res.StatusCode, b)
	}
}

// The lab notices (docs/contracts.md) reach the shared runtime on this port too: khoj-web's list, GET only.
func TestNotificationsPassThrough(t *testing.T) {
	e := newEnv(t)
	web := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/system/notifications" || r.Method != http.MethodGet {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"notifications":[{"id":"ups-power","kind":"warn","title":{"en":"Running on battery"}}]}`)
	}))
	t.Cleanup(web.Close)
	e.srv.cfg.Web = web.URL
	res, b := e.do(t, "GET", "/api/system/notifications", "", nil)
	if res.StatusCode != 200 || !bytes.Contains(b, []byte(`"ups-power"`)) {
		t.Errorf("GET: %d %s", res.StatusCode, b)
	}
	if res, _ := e.do(t, "DELETE", "/api/system/notifications", "", nil, "Origin", e.ts.URL); res.StatusCode == 200 {
		t.Errorf("DELETE was passed through")
	}
}

func TestStoreKeepsAYear(t *testing.T) {
	dir := t.TempDir()
	s, _ := NewStore(dir)
	s.now = func() time.Time { return time.Date(2027, 6, 1, 10, 0, 0, 0, time.Local) }
	s.Add("asha", Record{Date: "2025-01-01", Correct: 1})
	s.Add("asha", Record{Correct: 2})
	recs, _ := s.Load("asha")
	if len(recs) != 1 || recs[0].Date != "2027-06-01" {
		t.Errorf("records %+v", recs)
	}
	if err := s.Add("../etc", Record{}); err == nil {
		t.Error("a bad profile name was accepted")
	}
}

func TestReadWAV(t *testing.T) {
	var b bytes.Buffer
	pcm := []byte{1, 0, 2, 0}
	b.WriteString("RIFF")
	b.Write([]byte{36 + 4, 0, 0, 0})
	b.WriteString("WAVEfmt ")
	b.Write([]byte{16, 0, 0, 0, 1, 0, 1, 0, 0x80, 0x3e, 0, 0, 0, 0x7d, 0, 0, 2, 0, 16, 0})
	b.WriteString("data")
	b.Write([]byte{4, 0, 0, 0})
	b.Write(pcm)
	got, err := ReadWAV(b.Bytes())
	if err != nil || !bytes.Equal(got, pcm) {
		t.Errorf("ReadWAV: %v %v", got, err)
	}
}
