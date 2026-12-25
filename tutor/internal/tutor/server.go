package tutor

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode/utf8"
)

// Version is set at build time.
var Version = "dev"

// Config is the tutor's configuration (command-line flags in cmd/khoj-tutor).
type Config struct {
	Listen         string
	PolicydURL     string
	BinDir         string // holds llama-server-avx2 and llama-server-baseline
	LlamaBinary    string // overrides BinDir and the build choice (tests)
	Build          string // auto, avx2 or baseline
	ManifestPath   string
	ModelDir       string
	ModelID        string // force a model id
	Threads        int    // 0: llama.cpp's default (physical cores)
	IdleTimeout    time.Duration
	StartTimeout   time.Duration
	RuntimeDir     string
	MaxTokens      int
	I18nDir        string        // optional catalogs that override the built-in texts
	GenTimeout     time.Duration // longest time one answer may take
	MaxQueue       int
	PolicyInterval time.Duration
	AllowedOrigins []string
	CPUInfoPath    string
	MemInfoPath    string
	ExtraEnv       []string
	ExtraArgs      []string
	Log            io.Writer
}

func (c *Config) defaults() {
	if c.Listen == "" {
		c.Listen = "127.0.0.1:8733"
	}
	if c.PolicydURL == "" {
		c.PolicydURL = "http://127.0.0.1:8731"
	}
	if c.BinDir == "" {
		c.BinDir = "/usr/lib/khoj-tutor"
	}
	if c.ManifestPath == "" {
		c.ManifestPath = "/usr/share/khoj-tutor/models.json"
	}
	if c.ModelDir == "" {
		c.ModelDir = "/usr/share/khoj-tutor/models"
	}
	if c.RuntimeDir == "" {
		c.RuntimeDir = "/run/khoj-tutor"
	}
	if c.IdleTimeout == 0 {
		c.IdleTimeout = 5 * time.Minute
	}
	if c.StartTimeout == 0 {
		c.StartTimeout = 3 * time.Minute
	}
	if c.MaxTokens == 0 {
		c.MaxTokens = 320
	}
	if c.GenTimeout == 0 {
		c.GenTimeout = 4 * time.Minute
	}
	if c.MaxQueue == 0 {
		c.MaxQueue = 4
	}
	if c.PolicyInterval == 0 {
		c.PolicyInterval = 2 * time.Second
	}
	if c.AllowedOrigins == nil {
		c.AllowedOrigins = []string{"http://127.0.0.1:8730", "http://localhost:8730"}
	}
	if c.CPUInfoPath == "" {
		c.CPUInfoPath = "/proc/cpuinfo"
	}
	if c.MemInfoPath == "" {
		c.MemInfoPath = "/proc/meminfo"
	}
	if c.Log == nil {
		c.Log = os.Stderr
	}
}

// Server is the khoj-tutor HTTP service.
type Server struct {
	cfg      Config
	manifest *Manifest
	build    string
	binary   string
	sup      *Supervisor
	policy   *PolicyClient
	log      *log.Logger

	gen      chan struct{} // one answer at a time (llama-server runs one slot)
	queued   atomic.Int32
	examMode atomic.Bool

	mu       sync.Mutex
	inflight map[uint64]context.CancelCauseFunc
	nextID   uint64
}

// stopError ends running answers; code is sent to the client (exam_mode, time_over, not_allowed).
type stopError struct{ code string }

func (e stopError) Error() string { return "stopped by policy: " + e.code }

// New makes a server. The model is not loaded until the first question.
func New(cfg Config) (*Server, error) {
	cfg.defaults()
	if cfg.I18nDir != "" {
		if err := LoadCatalogs(cfg.I18nDir); err != nil {
			return nil, err
		}
	}
	man, err := LoadManifest(cfg.ManifestPath)
	if err != nil {
		return nil, err
	}
	s := &Server{
		cfg:      cfg,
		manifest: man,
		policy:   &PolicyClient{URL: cfg.PolicydURL},
		log:      log.New(cfg.Log, "khoj-tutor: ", 0),
		gen:      make(chan struct{}, 1),
		inflight: map[uint64]context.CancelCauseFunc{},
	}
	if cfg.LlamaBinary != "" {
		s.build, s.binary = "custom", cfg.LlamaBinary
	} else {
		b, err := PickBuild(cfg.Build, cfg.CPUInfoPath)
		if err != nil {
			return nil, err
		}
		// If the chosen build is not installed, use the next slower one.
		bin := filepath.Join(cfg.BinDir, "llama-server-"+b)
		for i, name := range Builds {
			if name != b {
				continue
			}
			for _, next := range Builds[i:] {
				p := filepath.Join(cfg.BinDir, "llama-server-"+next)
				if _, err := os.Stat(p); err == nil {
					b, bin = next, p
					break
				}
			}
		}
		s.build, s.binary = b, bin
	}
	env := []string{"HOME=" + cfg.RuntimeDir, "LLAMA_CACHE=" + cfg.RuntimeDir}
	s.sup = NewSupervisor(SupervisorConfig{
		Binary:       s.binary,
		Socket:       filepath.Join(cfg.RuntimeDir, "llama.sock"),
		ChooseModel:  s.chooseModel,
		Args:         s.llamaArgs,
		Env:          append(env, cfg.ExtraEnv...),
		IdleTimeout:  cfg.IdleTimeout,
		StartTimeout: cfg.StartTimeout,
		Log:          cfg.Log,
	})
	inst := []string{}
	for _, m := range man.Installed(cfg.ModelDir) {
		inst = append(inst, m.ID)
	}
	s.log.Printf("version %s, llama.cpp %s, build %s, models installed: %v", Version, man.LlamaCpp.Tag, s.build, inst)
	return s, nil
}

// Supervisor exposes the model supervisor (tests and shutdown).
func (s *Server) Supervisor() *Supervisor { return s.sup }

func (s *Server) chooseModel() (*Model, string, error) {
	total, avail, err := ReadMemInfo(s.cfg.MemInfoPath)
	if err != nil {
		total, avail = 0, 0
	}
	m, path, err := s.manifest.Choose(s.cfg.ModelDir, total, avail, s.cfg.ModelID)
	if err == nil {
		s.log.Printf("RAM %d MiB total, %d MiB available: using %s", total, avail, m.ID)
	}
	return m, path, err
}

func (s *Server) llamaArgs(m *Model, path, socket string) []string {
	ctx := m.Ctx
	if ctx <= 0 {
		ctx = 4096
	}
	args := []string{
		"-m", path,
		"--host", socket,
		"-c", strconv.Itoa(ctx),
		"-np", "1",
		"-fa", "on", "-ctk", "q8_0", "-ctv", "q8_0",
		"--no-webui", "--jinja", "--reasoning", "off", "--offline",
		"--cache-ram", "0", "--no-warmup",
	}
	if s.cfg.Threads > 0 {
		t := strconv.Itoa(s.cfg.Threads)
		args = append(args, "-t", t, "-tb", t)
	}
	return append(args, s.cfg.ExtraArgs...)
}

// Handler returns the HTTP API.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/ask", s.handleAsk)
	mux.HandleFunc("/v1/status", s.handleStatus)
	return s.guard(mux)
}

// guard rejects other hosts (DNS rebinding) and other web origins, and answers CORS for khoj-web.
func (s *Server) guard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host := r.Host
		if h, _, err := net.SplitHostPort(host); err == nil {
			host = h
		}
		host = strings.Trim(host, "[]")
		if host != "127.0.0.1" && host != "localhost" && host != "::1" {
			writeError(w, http.StatusForbidden, "forbidden_host")
			return
		}
		if origin := r.Header.Get("Origin"); origin != "" {
			ok := false
			for _, o := range s.cfg.AllowedOrigins {
				if o == origin {
					ok = true
				}
			}
			if !ok {
				writeError(w, http.StatusForbidden, "forbidden_origin")
				return
			}
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Add("Vary", "Origin")
			if r.Method == http.MethodOptions {
				w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
				w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
				w.Header().Set("Access-Control-Max-Age", "600")
				w.WriteHeader(http.StatusNoContent)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, code string) {
	writeJSON(w, status, map[string]string{"error": code})
}

func (s *Server) handleStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method_not_allowed")
		return
	}
	state, model := s.sup.State()
	inst := []string{}
	for _, m := range s.manifest.Installed(s.cfg.ModelDir) {
		inst = append(inst, m.ID)
	}
	var mp *string
	if model != "" {
		mp = &model
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"state":     state,
		"model":     mp,
		"build":     s.build,
		"models":    inst,
		"exam_mode": s.examMode.Load(),
		"version":   Version,
		"llama_cpp": s.manifest.LlamaCpp.Tag,
	})
}

// AskRequest is the body of POST /v1/ask.
type AskRequest struct {
	Class    int       `json:"class"`
	Question string    `json:"question"`
	Passages []Passage `json:"passages"`
	Language string    `json:"language"`
}

const (
	maxQuestionRunes = 1000
	maxPassages      = 8
	maxPassageBytes  = 6000
	maxTotalBytes    = 16000
)

func (q *AskRequest) validate() error {
	if q.Class < 1 || q.Class > 12 {
		return errors.New("class must be 1 to 12")
	}
	q.Question = strings.TrimSpace(q.Question)
	if q.Question == "" || utf8.RuneCountInString(q.Question) > maxQuestionRunes {
		return errors.New("question is empty or too long")
	}
	if q.Language != "" && !supportedLanguage(q.Language) {
		return errors.New("language must be one of " + strings.Join(SupportedLanguages, ", "))
	}
	if len(q.Passages) > maxPassages {
		return errors.New("too many passages")
	}
	total := 0
	for _, p := range q.Passages {
		if strings.TrimSpace(p.Text) == "" || len(p.Text) > maxPassageBytes || len(p.ID) > 200 {
			return errors.New("bad passage")
		}
		total += len(p.Text)
	}
	if total > maxTotalBytes {
		return errors.New("passages too long")
	}
	return nil
}

// Events of the /v1/ask stream (NDJSON, one object per line).
type startEvent struct {
	Type     string `json:"type"`
	Language string `json:"language"`
	Maths    bool   `json:"maths"`
	Helpline string `json:"helpline,omitempty"`
}

type statusEvent struct {
	Type  string `json:"type"`
	State string `json:"state"`
}

type deltaEvent struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

// TimingsOut are the speeds reported in the done event.
type TimingsOut struct {
	LoadMS          float64 `json:"load_ms"`
	PromptTokens    int     `json:"prompt_tokens"`
	PromptMS        float64 `json:"prompt_ms"`
	PromptTPS       float64 `json:"prompt_tokens_per_second"`
	Tokens          int     `json:"tokens"`
	GenerationMS    float64 `json:"generation_ms"`
	TokensPerSecond float64 `json:"tokens_per_second"`
	TotalMS         float64 `json:"total_ms"`
}

type doneEvent struct {
	Type      string     `json:"type"`
	Answer    string     `json:"answer"`
	Refused   bool       `json:"refused"`
	Reason    string     `json:"reason,omitempty"`
	Citations []Citation `json:"citations"`
	Helpline  string     `json:"helpline,omitempty"`
	Model     string     `json:"model,omitempty"`

	// PassagesUsed is how many of the passages (the first ones) fitted in the prompt.
	PassagesUsed int         `json:"passages_used"`
	Timings      *TimingsOut `json:"timings,omitempty"`
}

type errorEvent struct {
	Type  string `json:"type"`
	Error string `json:"error"`
}

type eventWriter struct {
	w   http.ResponseWriter
	enc *json.Encoder
	f   http.Flusher
}

func (e *eventWriter) send(v any) {
	if err := e.enc.Encode(v); err == nil && e.f != nil {
		e.f.Flush()
	}
}

func (s *Server) track(cancel context.CancelCauseFunc) uint64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.nextID++
	s.inflight[s.nextID] = cancel
	return s.nextID
}

func (s *Server) untrack(id uint64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.inflight, id)
}

func (s *Server) cancelAll(cause error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, c := range s.inflight {
		c(cause)
	}
}

func (s *Server) handleAsk(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method_not_allowed")
		return
	}
	began := time.Now()
	var req AskRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 256<<10)).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "bad_request")
		return
	}
	if err := req.validate(); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "bad_request", "detail": err.Error()})
		return
	}

	pol, err := s.policy.Check(r.Context())
	if err != nil {
		s.log.Printf("policyd unreachable, refusing: %v", err)
		writeError(w, http.StatusServiceUnavailable, "policy_unavailable")
		return
	}
	s.examMode.Store(pol.ExamMode())
	if !pol.Allowed {
		writeError(w, http.StatusForbidden, pol.ErrorCode())
		return
	}

	lang := DetectLanguage(req.Question, req.Language)
	maths := IsMaths(req.Question, req.Passages)
	helpline := ""
	if DetectDistress(req.Question) {
		helpline = Helpline(lang)
	}

	var pre *Outcome
	switch {
	case IsCompanion(req.Question):
		pre = &Outcome{Answer: CompanionRefusal(lang), Refused: true, Reason: ReasonCompanion}
	case len(req.Passages) == 0:
		pre = &Outcome{Answer: Refusal(lang, req.Class), Refused: true, Reason: ReasonNoPassages}
	case OffTopic(req.Question, req.Passages, lang):
		pre = &Outcome{Answer: Refusal(lang, req.Class), Refused: true, Reason: ReasonOffTopic}
	}
	if pre == nil {
		if int(s.queued.Add(1)) > s.cfg.MaxQueue {
			s.queued.Add(-1)
			writeError(w, http.StatusTooManyRequests, "busy")
			return
		}
		defer s.queued.Add(-1)
	}

	ctx, cancel := context.WithCancelCause(r.Context())
	defer cancel(nil)
	id := s.track(cancel)
	defer s.untrack(id)

	w.Header().Set("Content-Type", "application/x-ndjson; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(http.StatusOK)
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	f, _ := w.(http.Flusher)
	ev := &eventWriter{w: w, enc: enc, f: f}
	ev.send(startEvent{Type: "start", Language: lang, Maths: maths, Helpline: helpline})

	if pre != nil {
		s.log.Printf("ask: lang=%s refused=%s (no model)", lang, pre.Reason)
		ev.send(doneEvent{Type: "done", Answer: pre.Answer, Refused: true, Reason: pre.Reason, Citations: []Citation{}, Helpline: helpline})
		return
	}

	select {
	case s.gen <- struct{}{}:
	default:
		ev.send(statusEvent{Type: "status", State: "queued"})
		select {
		case s.gen <- struct{}{}:
		case <-ctx.Done():
			s.sendCancel(ev, ctx)
			return
		}
	}
	defer func() { <-s.gen }()

	if st, _ := s.sup.State(); st != "ready" {
		ev.send(statusEvent{Type: "status", State: "loading"})
	}
	loadStart := time.Now()
	lease, err := s.sup.Acquire(ctx)
	if err != nil {
		if ctx.Err() != nil {
			s.sendCancel(ev, ctx)
			return
		}
		s.log.Printf("model unavailable: %v", err)
		ev.send(errorEvent{Type: "error", Error: "model_unavailable"})
		return
	}
	defer lease.Release()
	loadMS := float64(time.Since(loadStart).Microseconds()) / 1000

	passages, msgs := s.fitPassages(ctx, lease.Model, req, lang, maths)
	genCtx, genCancel := context.WithTimeout(ctx, s.cfg.GenTimeout)
	defer genCancel()
	var tf thinkFilter
	raw, tm, err := StreamChat(genCtx, s.sup.Client(), msgs, GenOptions{MaxTokens: s.cfg.MaxTokens}, func(d string) {
		if v := tf.push(d); v != "" {
			ev.send(deltaEvent{Type: "delta", Text: v})
		}
	})
	if err != nil {
		if ctx.Err() != nil {
			s.sendCancel(ev, ctx)
			return
		}
		if errors.Is(genCtx.Err(), context.DeadlineExceeded) {
			s.log.Printf("generation took longer than %s", s.cfg.GenTimeout)
			ev.send(errorEvent{Type: "error", Error: "timeout"})
			return
		}
		s.log.Printf("generation failed: %v", err)
		ev.send(errorEvent{Type: "error", Error: "model_failed"})
		return
	}
	out := Finalize(raw, req.Class, lang, passages, maths)
	t := &TimingsOut{LoadMS: loadMS, TotalMS: float64(time.Since(began).Microseconds()) / 1000}
	if tm != nil {
		t.PromptTokens, t.PromptMS, t.PromptTPS = tm.PromptN, tm.PromptMS, tm.PromptPerSecond
		t.Tokens, t.GenerationMS, t.TokensPerSecond = tm.PredictedN, tm.PredictedMS, tm.PredictedPerSecond
	}
	s.log.Printf("ask: model=%s lang=%s maths=%v refused=%v %s prompt=%d tok gen=%d tok %.1f tok/s",
		lease.Model.ID, lang, maths, out.Refused, out.Reason, t.PromptTokens, t.Tokens, t.TokensPerSecond)
	if os.Getenv("KHOJ_TUTOR_LOG_RAW") == "1" {
		// CI only: the model's own text, to see why an answer was refused or changed.
		s.log.Printf("ask: raw model answer: %q", raw)
	}
	ev.send(doneEvent{Type: "done", Answer: out.Answer, Refused: out.Refused, Reason: out.Reason,
		Citations: out.Citations, Helpline: helpline, Model: lease.Model.ID, PassagesUsed: len(passages), Timings: t})
}

// promptOverhead covers the chat template's tokens around the messages.
const promptOverhead = 48

// fitPassages keeps the prompt within the model's context: it drops the last (lowest-ranked)
// passages and, if one passage alone is too long, shortens it. Tokens are counted by
// llama-server; if that fails, about 3 bytes per token is assumed.
func (s *Server) fitPassages(ctx context.Context, m *Model, req AskRequest, lang string, maths bool) ([]Passage, []ChatMessage) {
	ctxSize := m.Ctx
	if ctxSize <= 0 {
		ctxSize = 4096
	}
	budget := ctxSize - s.cfg.MaxTokens - promptOverhead
	ps := append([]Passage(nil), req.Passages...)
	count := func(msgs []ChatMessage) int {
		text := msgs[0].Content + "\n" + msgs[1].Content
		if n, err := CountTokens(ctx, s.sup.Client(), text); err == nil {
			return n
		}
		return len(text) / 3
	}
	for tries := 0; ; tries++ {
		msgs := BuildMessages(req.Class, req.Question, ps, lang, maths)
		n := count(msgs)
		if n <= budget || tries >= 12 {
			if len(ps) < len(req.Passages) || tries > 0 {
				s.log.Printf("prompt fitted to %d tokens with %d of %d passages", n, len(ps), len(req.Passages))
			}
			return ps, msgs
		}
		if len(ps) > 1 {
			ps = ps[:len(ps)-1]
			continue
		}
		r := []rune(ps[0].Text)
		keep := int(float64(len(r)) * float64(budget) / float64(n) * 0.9)
		if keep < 1 {
			keep = 1
		}
		if keep >= len(r) {
			keep = len(r) - 1
		}
		ps[0].Text = string(r[:keep])
	}
}

func (s *Server) sendCancel(ev *eventWriter, ctx context.Context) {
	var se stopError
	if errors.As(context.Cause(ctx), &se) {
		ev.send(errorEvent{Type: "error", Error: se.code})
	}
}

// CheckPolicy polls policyd once. When the tutor is no longer allowed (exam mode, time
// over, not an allowed app) it stops every answer and kills the model at once.
func (s *Server) CheckPolicy(ctx context.Context) {
	pol, err := s.policy.Check(ctx)
	if err != nil {
		return
	}
	s.examMode.Store(pol.ExamMode())
	if !pol.Allowed {
		s.cancelAll(stopError{code: pol.ErrorCode()})
		if s.sup.Busy() {
			s.log.Printf("tutor not allowed now (%s): unloading the model", pol.ErrorCode())
			s.sup.Kill()
		}
	}
}

func (s *Server) inflightCount() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.inflight)
}

// WatchPolicy runs CheckPolicy every PolicyInterval while a model is loaded or a question
// is being answered (each new question is checked on its own).
func (s *Server) WatchPolicy(ctx context.Context) {
	t := time.NewTicker(s.cfg.PolicyInterval)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			if s.sup.Busy() || s.inflightCount() > 0 {
				s.CheckPolicy(ctx)
			}
		}
	}
}

// Serve serves on ln until ctx ends or run returns, then unloads the model. run is
// (*http.Server).Serve or, in main, the socket-activated serve that returns nil after
// an idle exit; the model is stopped then too, so no llama-server is left behind.
func (s *Server) Serve(ctx context.Context, ln net.Listener, run func(*http.Server, net.Listener) error) error {
	if err := os.MkdirAll(s.cfg.RuntimeDir, 0o700); err != nil {
		ln.Close()
		return err
	}
	srv := &http.Server{Handler: s.Handler(), ReadHeaderTimeout: 10 * time.Second}
	go s.WatchPolicy(ctx)
	errc := make(chan error, 1)
	go func() { errc <- run(srv, ln) }()
	s.log.Printf("listening on http://%s/", ln.Addr())
	select {
	case err := <-errc:
		s.sup.Stop()
		return err
	case <-ctx.Done():
	}
	sctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = srv.Shutdown(sctx)
	s.sup.Stop()
	return nil
}
