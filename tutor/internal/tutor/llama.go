package tutor

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

// ChatMessage is an OpenAI-style chat message.
type ChatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// Timings are llama-server's per-request timings (from the last stream chunk).
type Timings struct {
	PromptN            int     `json:"prompt_n"`
	PromptMS           float64 `json:"prompt_ms"`
	PromptPerSecond    float64 `json:"prompt_per_second"`
	PredictedN         int     `json:"predicted_n"`
	PredictedMS        float64 `json:"predicted_ms"`
	PredictedPerSecond float64 `json:"predicted_per_second"`
}

// GenOptions are the sampling settings for one answer.
type GenOptions struct {
	MaxTokens int
}

type streamChunk struct {
	Choices []struct {
		Delta struct {
			Content string `json:"content"`
		} `json:"delta"`
	} `json:"choices"`
	Timings *Timings `json:"timings"`
	Error   *struct {
		Message string `json:"message"`
	} `json:"error"`
}

// StreamChat sends a chat request to llama-server and calls onDelta for every piece of
// answer text. It returns the whole text and the timings.
func StreamChat(ctx context.Context, client *http.Client, msgs []ChatMessage, opt GenOptions, onDelta func(string)) (string, *Timings, error) {
	body := map[string]any{
		"messages":    msgs,
		"stream":      true,
		"max_tokens":  opt.MaxTokens,
		"temperature": 0.2,
		"top_p":       0.8,
		"top_k":       20,
		"min_p":       0.0,
		// Qwen3 is a hybrid model: always answer without the thinking phase.
		"chat_template_kwargs": map[string]any{"enable_thinking": false},
		"repeat_penalty":       1.05,
		"cache_prompt":         false,
	}
	b, err := json.Marshal(body)
	if err != nil {
		return "", nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "http://llama/v1/chat/completions", bytes.NewReader(b))
	if err != nil {
		return "", nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return "", nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return "", nil, fmt.Errorf("llama-server: HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(msg)))
	}
	var full strings.Builder
	var timings *Timings
	r := bufio.NewReaderSize(resp.Body, 64*1024)
	for {
		line, rerr := r.ReadString('\n')
		line = strings.TrimRight(line, "\r\n")
		if strings.HasPrefix(line, "data:") {
			data := strings.TrimSpace(line[len("data:"):])
			if data == "[DONE]" {
				break
			}
			var c streamChunk
			if err := json.Unmarshal([]byte(data), &c); err != nil {
				return full.String(), timings, fmt.Errorf("llama-server: bad stream chunk: %w", err)
			}
			if c.Error != nil {
				return full.String(), timings, fmt.Errorf("llama-server: %s", c.Error.Message)
			}
			if c.Timings != nil {
				timings = c.Timings
			}
			for _, ch := range c.Choices {
				if ch.Delta.Content != "" {
					full.WriteString(ch.Delta.Content)
					onDelta(ch.Delta.Content)
				}
			}
		}
		if rerr == io.EOF {
			break
		}
		if rerr != nil {
			return full.String(), timings, rerr
		}
	}
	if err := ctx.Err(); err != nil {
		return full.String(), timings, err
	}
	return full.String(), timings, nil
}

// CountTokens asks llama-server how many tokens a text is (POST /tokenize).
func CountTokens(ctx context.Context, client *http.Client, text string) (int, error) {
	b, _ := json.Marshal(map[string]any{"content": text})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "http://llama/tokenize", bytes.NewReader(b))
	if err != nil {
		return 0, err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("llama-server tokenize: HTTP %d", resp.StatusCode)
	}
	var out struct {
		Tokens []json.RawMessage `json:"tokens"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return 0, err
	}
	return len(out.Tokens), nil
}

// thinkFilter hides <think>...</think> blocks while streaming, in case a model emits them.
type thinkFilter struct {
	full strings.Builder
	sent string
}

func (t *thinkFilter) push(d string) string {
	t.full.WriteString(d)
	vis := visibleText(t.full.String(), true)
	if !strings.HasPrefix(vis, t.sent) || len(vis) == len(t.sent) {
		return ""
	}
	out := vis[len(t.sent):]
	t.sent = vis
	return out
}

// visibleText removes thinking blocks. With hold, a trailing partial "<think>" tag is held back.
func visibleText(s string, hold bool) string {
	const openTag, closeTag = "<think>", "</think>"
	if c := strings.Index(s, closeTag); c >= 0 {
		if o := strings.Index(s, openTag); o < 0 || o > c {
			s = s[c+len(closeTag):]
		}
	}
	for {
		o := strings.Index(s, openTag)
		if o < 0 {
			break
		}
		c := strings.Index(s[o:], closeTag)
		if c < 0 {
			s = s[:o]
			break
		}
		s = s[:o] + s[o+c+len(closeTag):]
	}
	if hold {
		for k := len(openTag) - 1; k > 0; k-- {
			if strings.HasSuffix(s, openTag[:k]) {
				s = s[:len(s)-k]
				break
			}
		}
	}
	return strings.TrimLeft(s, " \t\r\n")
}
