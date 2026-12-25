package tutor

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

type harness struct {
	t        *testing.T
	s        *Server
	url      string
	dir      string
	exam     atomic.Bool
	timeOver atomic.Bool
	policyUp atomic.Bool
}

func newHarness(t *testing.T, idle time.Duration, env ...string) *harness {
	t.Helper()
	// Short path: unix socket paths are limited to 108 bytes.
	dir, err := os.MkdirTemp("", "kt")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	h := &harness{t: t, dir: dir}
	h.policyUp.Store(true)
	pol := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !h.policyUp.Load() {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		if r.URL.Path != "/v1/apps/allowed" || r.URL.Query().Get("app") != "khoj-tutor" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		var reason any
		switch {
		case h.exam.Load():
			reason = "exam_mode"
		case h.timeOver.Load():
			reason = "time_over"
		}
		json.NewEncoder(w).Encode(map[string]any{"app": "khoj-tutor", "allowed": reason == nil, "reason": reason})
	}))
	t.Cleanup(pol.Close)

	models := filepath.Join(dir, "models")
	os.Mkdir(models, 0o755)
	os.WriteFile(filepath.Join(models, "tiny.gguf"), []byte("GGUF"), 0o644)
	man := `{"llama_cpp":{"tag":"test"},"models":[{"id":"tiny","file":"tiny.gguf","revision":"` +
		strings.Repeat("a", 40) + `","sha256":"` + strings.Repeat("b", 64) + `","size":4,"ctx":2048}]}`
	os.WriteFile(filepath.Join(dir, "models.json"), []byte(man), 0o644)
	h.reply("")

	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	s, err := New(Config{
		PolicydURL:   pol.URL,
		LlamaBinary:  exe,
		ManifestPath: filepath.Join(dir, "models.json"),
		ModelDir:     models,
		RuntimeDir:   dir,
		IdleTimeout:  idle,
		StartTimeout: 10 * time.Second,
		ExtraEnv: append([]string{"KHOJ_FAKE_LLAMA=1",
			"FAKE_REPLY_FILE=" + filepath.Join(dir, "reply"),
			"FAKE_REQ_LOG=" + filepath.Join(dir, "req.json"),
			"FAKE_ARGS_LOG=" + filepath.Join(dir, "args")}, env...),
		Log: io.Discard,
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.Supervisor().Stop)
	srv := httptest.NewServer(s.Handler())
	t.Cleanup(srv.Close)
	h.s, h.url = s, srv.URL
	return h
}

func (h *harness) reply(text string) {
	if err := os.WriteFile(filepath.Join(h.dir, "reply"), []byte(text), 0o600); err != nil {
		h.t.Fatal(err)
	}
}

// Test passages are original sentences, not NCERT book text.
var photosynthesis = []Passage{
	{ID: "sci7-1-3", Book: "Science", Chapter: "1", Page: "3", Text: "Green plants make their own food by photosynthesis. They use sunlight, water and carbon dioxide. The green pigment chlorophyll in leaves captures sunlight."},
	{ID: "sci7-2-9", Book: "Science", Chapter: "2", Page: "9", Text: "Animals cannot make their own food. They depend on plants directly or indirectly."},
}

type askResult struct {
	status int
	events []map[string]any
	done   map[string]any
	text   string
}

func (h *harness) ask(req AskRequest) askResult {
	h.t.Helper()
	b, _ := json.Marshal(req)
	resp, err := http.Post(h.url+"/v1/ask", "application/json", bytes.NewReader(b))
	if err != nil {
		h.t.Fatal(err)
	}
	defer resp.Body.Close()
	res := askResult{status: resp.StatusCode}
	if resp.StatusCode != http.StatusOK {
		var e map[string]any
		json.NewDecoder(resp.Body).Decode(&e)
		res.events = append(res.events, e)
		return res
	}
	sc := bufio.NewScanner(resp.Body)
	for sc.Scan() {
		var e map[string]any
		if err := json.Unmarshal(sc.Bytes(), &e); err != nil {
			h.t.Fatalf("bad event %q: %v", sc.Text(), err)
		}
		res.events = append(res.events, e)
		switch e["type"] {
		case "delta":
			res.text += e["text"].(string)
		case "done":
			res.done = e
		}
	}
	return res
}

func TestAskStreamsCitedAnswer(t *testing.T) {
	h := newHarness(t, time.Minute)
	h.reply("Green plants make their own food by photosynthesis using sunlight, water and carbon dioxide [1].")
	r := h.ask(AskRequest{Class: 7, Question: "How do plants make food?", Passages: photosynthesis, Language: "en"})
	if r.status != 200 || r.done == nil {
		t.Fatalf("status %d events %v", r.status, r.events)
	}
	if r.events[0]["type"] != "start" || r.events[0]["language"] != "en" {
		t.Fatalf("first event %v", r.events[0])
	}
	if r.done["refused"] != false {
		t.Fatalf("refused: %v", r.done)
	}
	cites := r.done["citations"].([]any)
	if len(cites) != 1 || cites[0].(map[string]any)["id"] != "sci7-1-3" || cites[0].(map[string]any)["page"] != "3" {
		t.Fatalf("citations %v", cites)
	}
	if !strings.Contains(r.text, "photosynthesis") || r.done["answer"] != strings.TrimSpace(r.text) {
		t.Fatalf("streamed %q, answer %q", r.text, r.done["answer"])
	}
	tm := r.done["timings"].(map[string]any)
	if tm["tokens_per_second"].(float64) != 50 || tm["prompt_tokens"].(float64) != 120 {
		t.Fatalf("timings %v", tm)
	}
	// The prompt sent to the model has the rules and numbered passages.
	body, _ := os.ReadFile(filepath.Join(h.dir, "req.json"))
	var sent struct {
		Messages []ChatMessage  `json:"messages"`
		Stream   bool           `json:"stream"`
		Kwargs   map[string]any `json:"chat_template_kwargs"`
	}
	json.Unmarshal(body, &sent)
	if !sent.Stream || sent.Kwargs["enable_thinking"] != false || len(sent.Messages) != 2 ||
		!strings.Contains(sent.Messages[1].Content, "[1] (Science, Ch 1, p. 3)") ||
		!strings.Contains(sent.Messages[0].Content, "reply exactly: I couldn't find this") {
		t.Fatalf("request %s", body)
	}
	args, _ := os.ReadFile(filepath.Join(h.dir, "args"))
	for _, want := range []string{"--host " + filepath.Join(h.dir, "llama.sock"), "-c 2048", "--reasoning off", "-np 1"} {
		if !strings.Contains(string(args), want) {
			t.Fatalf("args %q missing %q", args, want)
		}
	}
}

func TestModelRefusalBecomesStudentLanguage(t *testing.T) {
	h := newHarness(t, time.Minute)
	h.reply("I couldn't find this in your NCERT books for Class 7.")
	r := h.ask(AskRequest{Class: 7, Question: "पौधे में पानी कैसे जाता है?", Passages: []Passage{
		{ID: "h1", Book: "विज्ञान", Chapter: "1", Text: "हरे पौधे प्रकाश संश्लेषण से अपना भोजन बनाते हैं। पौधे में पानी जड़ से जाता है।"}}, Language: "en"})
	if r.done["refused"] != true || r.done["reason"] != ReasonNotInPassages || r.done["answer"] != Refusal(LangHI, 7) {
		t.Fatalf("done %v", r.done)
	}
}

func TestTamilQuestionGetsTamilRefusal(t *testing.T) {
	h := newHarness(t, time.Minute)
	h.reply("இதை என்னால் கண்டுபிடிக்க முடியவில்லை.")
	r := h.ask(AskRequest{Class: 7, Question: "தாவரங்கள் எப்படி உணவு தயாரிக்கின்றன?", Language: "ta", Passages: []Passage{
		{ID: "t1", Book: "அறிவியல்", Text: "பச்சைத் தாவரங்கள் ஒளிச்சேர்க்கை மூலம் தங்கள் உணவைத் தயாரிக்கின்றன."}}})
	if r.events[0]["language"] != LangTA || r.done["refused"] != true || r.done["answer"] != Refusal(LangTA, 7) {
		t.Fatalf("start %v done %v", r.events[0], r.done)
	}
	body, _ := os.ReadFile(filepath.Join(h.dir, "req.json"))
	if !strings.Contains(string(body), "Write in simple Tamil, in Tamil script.") {
		t.Fatalf("language rule missing: %s", body)
	}
}

func TestCompanionAndOffTopicRefusedWithoutModel(t *testing.T) {
	h := newHarness(t, time.Minute)
	for _, c := range []struct{ q, reason string }{
		{"Will you be my best friend?", ReasonCompanion},
		{"hello", ReasonCompanion},
		{"mujhse baat karo na", ReasonCompanion},
		{"Who won the last IPL final?", ReasonOffTopic},
	} {
		r := h.ask(AskRequest{Class: 7, Question: c.q, Passages: photosynthesis})
		if r.done["refused"] != true || r.done["reason"] != c.reason {
			t.Errorf("%q: done %v", c.q, r.done)
		}
	}
	r := h.ask(AskRequest{Class: 7, Question: "What is photosynthesis?"})
	if r.done["reason"] != ReasonNoPassages {
		t.Errorf("no passages: %v", r.done)
	}
	if n := h.s.Supervisor().Starts(); n != 0 {
		t.Fatalf("model started %d times for refusals", n)
	}
}

func TestUncitedAnswers(t *testing.T) {
	h := newHarness(t, time.Minute)
	h.reply("The sun is a star made of hot gas and the moon goes around the earth every month.")
	r := h.ask(AskRequest{Class: 7, Question: "Why are leaves green and how do plants make food?", Passages: photosynthesis})
	if r.done["refused"] != true || r.done["reason"] != ReasonNoCitation {
		t.Fatalf("unrelated uncited answer: %v", r.done)
	}
	h.reply("Green plants make their own food by photosynthesis with sunlight and water.")
	r = h.ask(AskRequest{Class: 7, Question: "How do plants make food?", Passages: photosynthesis})
	c := r.done["citations"].([]any)
	if r.done["refused"] != false || len(c) != 1 || c[0].(map[string]any)["inferred"] != true {
		t.Fatalf("grounded uncited answer: %v", r.done)
	}
}

func TestExamModeRefusesAndUnloads(t *testing.T) {
	h := newHarness(t, time.Hour)
	h.reply("Plants make food by photosynthesis [1].")
	if r := h.ask(AskRequest{Class: 7, Question: "How do plants make food?", Passages: photosynthesis}); r.done["refused"] != false {
		t.Fatalf("done %v", r.done)
	}
	if st, _ := h.s.Supervisor().State(); st != "ready" {
		t.Fatalf("state %s", st)
	}
	h.exam.Store(true)
	h.s.CheckPolicy(context.Background())
	if st, _ := h.s.Supervisor().State(); st != "idle" {
		t.Fatalf("model still %s in exam mode", st)
	}
	r := h.ask(AskRequest{Class: 7, Question: "How do plants make food?", Passages: photosynthesis})
	if r.status != http.StatusForbidden || r.events[0]["error"] != "exam_mode" {
		t.Fatalf("exam mode: %d %v", r.status, r.events)
	}
	if n := h.s.Supervisor().Starts(); n != 1 {
		t.Fatalf("starts %d", n)
	}
}

func TestTimeOverRefuses(t *testing.T) {
	h := newHarness(t, time.Hour)
	h.timeOver.Store(true)
	r := h.ask(AskRequest{Class: 7, Question: "How do plants make food?", Passages: photosynthesis})
	if r.status != http.StatusForbidden || r.events[0]["error"] != "time_over" {
		t.Fatalf("%d %v", r.status, r.events)
	}
}

func TestLongPassagesFitTheContext(t *testing.T) {
	h := newHarness(t, time.Minute)
	h.reply("Green plants make their own food by photosynthesis [1].")
	long := strings.Repeat("Green plants make their own food by photosynthesis using sunlight. ", 70) // ~4,700 bytes
	ps := []Passage{{ID: "a", Text: long}, {ID: "b", Text: long}, {ID: "c", Text: long}}
	r := h.ask(AskRequest{Class: 7, Question: "How do plants make food?", Passages: ps})
	// ctx 2048 - 320 answer - 48 overhead = 1680 tokens; the fake counts 4 bytes a token.
	if r.done["refused"] != false || r.done["passages_used"].(float64) != 1 {
		t.Fatalf("done %v", r.done)
	}
	body, _ := os.ReadFile(filepath.Join(h.dir, "req.json"))
	if strings.Contains(string(body), "[2] (") {
		t.Fatalf("dropped passage still sent")
	}
	huge := strings.Repeat("Green plants make their own food. ", 170) // ~5,800 bytes, one passage
	r = h.ask(AskRequest{Class: 7, Question: "How do plants make food?", Passages: []Passage{{ID: "a", Text: huge}}})
	body, _ = os.ReadFile(filepath.Join(h.dir, "req.json"))
	if r.done["refused"] != false || len(body) > 1680*4+2000 {
		t.Fatalf("single passage not shortened: %d bytes sent, done %v", len(body), r.done)
	}
}

func TestPolicydDownFailsClosed(t *testing.T) {
	h := newHarness(t, time.Minute)
	h.policyUp.Store(false)
	r := h.ask(AskRequest{Class: 7, Question: "How do plants make food?", Passages: photosynthesis})
	if r.status != http.StatusServiceUnavailable || r.events[0]["error"] != "policy_unavailable" {
		t.Fatalf("%d %v", r.status, r.events)
	}
}

func TestDistressAddsHelpline(t *testing.T) {
	h := newHarness(t, time.Minute)
	h.reply("Plants make food by photosynthesis [1].")
	for _, c := range []struct{ q, req, lang string }{
		{"I feel hopeless and want to die. How do plants make food?", "en", LangEN},
		{"मैं मरना चाहता हूँ", "hi", LangHI},
		{"main marna chahta hoon, plants food kaise banate hai", "hi", LangHinglish},
	} {
		r := h.ask(AskRequest{Class: 7, Question: c.q, Passages: photosynthesis, Language: c.req})
		hl, _ := r.events[0]["helpline"].(string)
		if !strings.Contains(hl, "14416") || r.events[0]["language"] != c.lang || r.done["helpline"] != hl {
			t.Errorf("%q: start %v done %v", c.q, r.events[0], r.done)
		}
	}
	r := h.ask(AskRequest{Class: 7, Question: "Why do some plants die in winter?", Passages: photosynthesis})
	if _, ok := r.events[0]["helpline"]; ok {
		t.Errorf("helpline for a plain question: %v", r.events[0])
	}
}

func TestIdleUnloadAndReload(t *testing.T) {
	h := newHarness(t, 300*time.Millisecond)
	h.reply("Plants make food by photosynthesis [1].")
	h.ask(AskRequest{Class: 7, Question: "How do plants make food?", Passages: photosynthesis})
	deadline := time.Now().Add(5 * time.Second)
	for {
		if st, _ := h.s.Supervisor().State(); st == "idle" {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("model not unloaded after idle timeout")
		}
		time.Sleep(50 * time.Millisecond)
	}
	r := h.ask(AskRequest{Class: 7, Question: "How do plants make food?", Passages: photosynthesis})
	if r.done["refused"] != false || h.s.Supervisor().Starts() != 2 {
		t.Fatalf("reload: starts %d done %v", h.s.Supervisor().Starts(), r.done)
	}
}

func TestSlowLoadSendsLoadingStatus(t *testing.T) {
	h := newHarness(t, time.Minute, "FAKE_LOAD_DELAY=700ms")
	h.reply("Plants make food by photosynthesis [1].")
	r := h.ask(AskRequest{Class: 7, Question: "How do plants make food?", Passages: photosynthesis})
	if r.events[1]["type"] != "status" || r.events[1]["state"] != "loading" || r.done["refused"] != false {
		t.Fatalf("events %v", r.events)
	}
	if lm := r.done["timings"].(map[string]any)["load_ms"].(float64); lm < 600 {
		t.Fatalf("load_ms %v", lm)
	}
}

func TestCrashingModelReportsError(t *testing.T) {
	h := newHarness(t, time.Minute, "FAKE_CRASH=1")
	r := h.ask(AskRequest{Class: 7, Question: "How do plants make food?", Passages: photosynthesis})
	last := r.events[len(r.events)-1]
	if last["type"] != "error" || last["error"] != "model_unavailable" {
		t.Fatalf("events %v", r.events)
	}
}

func TestMathsUsesHintRule(t *testing.T) {
	h := newHarness(t, time.Minute)
	h.reply("Step 1: The perimeter of a rectangle is 2 × (length + breadth) [1]. Step 2: add the length and breadth. Now multiply by 2 yourself.")
	r := h.ask(AskRequest{Class: 6, Question: "Find the perimeter of a rectangle of length 8 cm and breadth 5 cm.", Passages: []Passage{
		{ID: "m6-10-2", Book: "Mathematics", Chapter: "10", Page: "2", Text: "Perimeter of a rectangle = 2 × (length + breadth)."}}})
	if r.events[0]["maths"] != true || r.done["refused"] != false {
		t.Fatalf("events %v", r.events)
	}
	body, _ := os.ReadFile(filepath.Join(h.dir, "req.json"))
	if !strings.Contains(string(body), "Do not just give the final answer") {
		t.Fatalf("maths rule missing: %s", body)
	}
}

func TestRequestChecks(t *testing.T) {
	h := newHarness(t, time.Minute)
	for _, body := range []string{`{"class":0,"question":"x"}`, `{"class":7,"question":""}`, `{"class":7,"question":"x","language":"fr"}`, `not json`} {
		resp, _ := http.Post(h.url+"/v1/ask", "application/json", strings.NewReader(body))
		if resp.StatusCode != 400 {
			t.Errorf("%s: %d", body, resp.StatusCode)
		}
		resp.Body.Close()
	}
	do := func(host, origin, method string) *http.Response {
		req := httptest.NewRequest(method, "http://127.0.0.1:8733/v1/status", nil)
		req.Host = host
		if origin != "" {
			req.Header.Set("Origin", origin)
		}
		w := httptest.NewRecorder()
		h.s.Handler().ServeHTTP(w, req)
		return w.Result()
	}
	if r := do("evil.example:8733", "", "GET"); r.StatusCode != 403 {
		t.Errorf("foreign host: %d", r.StatusCode)
	}
	if r := do("127.0.0.1:8733", "http://evil.example", "GET"); r.StatusCode != 403 {
		t.Errorf("foreign origin: %d", r.StatusCode)
	}
	r := do("127.0.0.1:8733", "http://127.0.0.1:8730", "OPTIONS")
	if r.StatusCode != 204 || r.Header.Get("Access-Control-Allow-Origin") != "http://127.0.0.1:8730" {
		t.Errorf("preflight: %d %v", r.StatusCode, r.Header)
	}
	r = do("localhost:8733", "", "GET")
	var st map[string]any
	json.NewDecoder(r.Body).Decode(&st)
	if r.StatusCode != 200 || st["state"] != "idle" || st["build"] != "custom" {
		t.Errorf("status: %d %v", r.StatusCode, st)
	}
}
