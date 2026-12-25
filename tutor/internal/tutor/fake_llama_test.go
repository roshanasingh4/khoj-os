package tutor

import (
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"testing"
	"time"
)

// TestMain lets the test binary act as a fake llama-server when the supervisor runs it
// with KHOJ_FAKE_LLAMA=1. The fake speaks the parts of llama-server's API the tutor uses:
// --host <socket>, GET /health and streaming POST /v1/chat/completions.
func TestMain(m *testing.M) {
	if os.Getenv("KHOJ_FAKE_LLAMA") == "1" {
		runFakeLlama()
		os.Exit(0)
	}
	os.Exit(m.Run())
}

func runFakeLlama() {
	args := os.Args[1:]
	host := ""
	for i := 0; i+1 < len(args); i++ {
		if args[i] == "--host" {
			host = args[i+1]
		}
	}
	if f := os.Getenv("FAKE_ARGS_LOG"); f != "" {
		_ = os.WriteFile(f, []byte(strings.Join(args, " ")), 0o600)
	}
	if os.Getenv("FAKE_CRASH") == "1" {
		fmt.Fprintln(os.Stderr, "fake llama: crashing on purpose")
		os.Exit(3)
	}
	ln, err := net.Listen("unix", host)
	if err != nil {
		fmt.Fprintln(os.Stderr, "fake llama:", err)
		os.Exit(2)
	}
	delay, _ := time.ParseDuration(os.Getenv("FAKE_LOAD_DELAY"))
	readyAt := time.Now().Add(delay)
	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		if time.Now().Before(readyAt) {
			w.WriteHeader(http.StatusServiceUnavailable)
			io.WriteString(w, `{"error":{"message":"Loading model"}}`)
			return
		}
		io.WriteString(w, `{"status":"ok"}`)
	})
	// One token per 4 bytes is enough for the prompt budget tests.
	mux.HandleFunc("/tokenize", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Content string `json:"content"`
		}
		json.NewDecoder(r.Body).Decode(&in)
		json.NewEncoder(w).Encode(map[string]any{"tokens": make([]int, len(in.Content)/4)})
	})
	mux.HandleFunc("/v1/chat/completions", func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		if f := os.Getenv("FAKE_REQ_LOG"); f != "" {
			_ = os.WriteFile(f, body, 0o600)
		}
		reply := ""
		if f := os.Getenv("FAKE_REPLY_FILE"); f != "" {
			b, _ := os.ReadFile(f)
			reply = string(b)
		}
		w.Header().Set("Content-Type", "text/event-stream")
		fl := w.(http.Flusher)
		words := strings.SplitAfter(reply, " ")
		for _, wd := range words {
			b, _ := json.Marshal(map[string]any{"choices": []any{map[string]any{"index": 0, "delta": map[string]any{"content": wd}}}})
			fmt.Fprintf(w, "data: %s\n\n", b)
			fl.Flush()
		}
		b, _ := json.Marshal(map[string]any{
			"choices": []any{map[string]any{"index": 0, "delta": map[string]any{}, "finish_reason": "stop"}},
			"timings": map[string]any{"prompt_n": 120, "prompt_ms": 60.0, "prompt_per_second": 2000.0,
				"predicted_n": len(words), "predicted_ms": 20.0, "predicted_per_second": 50.0},
		})
		fmt.Fprintf(w, "data: %s\n\ndata: [DONE]\n\n", b)
	})
	go func() {
		sig := make(chan os.Signal, 1)
		signal.Notify(sig, syscall.SIGTERM, os.Interrupt)
		<-sig
		ln.Close()
		os.Exit(0)
	}()
	_ = http.Serve(ln, mux)
}
