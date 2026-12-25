package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/roshanasingh4/khoj-os/beta/report"
	"github.com/roshanasingh4/khoj-os/beta/scrub"
)

// Config is the receiver's settings.
type Config struct {
	Addr, Repo, API                   string
	TokenFile, AppID, AppInstallation string
	AppKeyFile, StateDir, ShotBranch  string
	AllowPublic, TrustProxy           bool
	MinReports, IssuesPerDay          int
}

// Receiver is the HTTP handler.
type Receiver struct {
	cfg   Config
	gh    *GitHub
	sc    *scrub.Scrubber
	now   func() time.Time
	limit *limiter

	mu        sync.Mutex
	seen      map[string]int // report id -> issue number, so a report sent twice (or uploaded again) files one issue
	seenOrder []string
	dayCount  int
	day       string
	health    *healthTotals
}

var reRepo = regexp.MustCompile(`^[A-Za-z0-9_.-]{1,100}/[A-Za-z0-9_.-]{1,100}$`)

// New checks the settings and loads the state.
func New(cfg Config) (*Receiver, error) {
	if !reRepo.MatchString(cfg.Repo) {
		return nil, errors.New("set -repo (or KHOJ_FEEDBACK_REPO) to owner/name of the feedback repository")
	}
	if cfg.MinReports < 1 {
		cfg.MinReports = 1
	}
	auth, err := newAuth(cfg)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(cfg.StateDir, 0o700); err != nil {
		return nil, err
	}
	r := &Receiver{cfg: cfg, gh: &GitHub{API: strings.TrimSuffix(cfg.API, "/"), Repo: cfg.Repo, Auth: auth,
		Client: &http.Client{Timeout: 60 * time.Second}}, sc: scrub.New(nil), now: time.Now,
		limit: newLimiter(), seen: map[string]int{}}
	r.loadSeen()
	if r.health, err = loadHealth(filepath.Join(cfg.StateDir, "health-totals.json")); err != nil {
		return nil, err
	}
	return r, nil
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func fail(w http.ResponseWriter, status int, code string) {
	writeJSON(w, status, map[string]string{"error": code})
}

// clientKey is what rate limits count by. It is kept in memory only, never logged.
func (r *Receiver) clientKey(req *http.Request) string {
	if r.cfg.TrustProxy {
		if xff := req.Header.Get("X-Forwarded-For"); xff != "" {
			parts := strings.Split(xff, ",")
			return strings.TrimSpace(parts[len(parts)-1])
		}
	}
	h, _, err := net.SplitHostPort(req.RemoteAddr)
	if err != nil {
		return req.RemoteAddr
	}
	return h
}

func (r *Receiver) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	h := w.Header()
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Referrer-Policy", "no-referrer")
	h.Set("Content-Security-Policy", receiverCSP)
	switch {
	case req.URL.Path == "/healthz":
		w.Header().Set("Content-Type", "text/plain")
		_, _ = io.WriteString(w, "ok\n")
	case req.URL.Path == "/v1/feedback" && req.Method == http.MethodPost:
		r.postFeedback(w, req)
	case req.URL.Path == "/upload" && req.Method == http.MethodGet:
		r.uploadPage(w, req, nil)
	case req.URL.Path == "/upload" && req.Method == http.MethodPost:
		r.upload(w, req)
	case req.URL.Path == "/v1/health" && req.Method == http.MethodPost:
		r.postHealth(w, req)
	case req.URL.Path == "/v1/health/summary" && req.Method == http.MethodGet:
		r.healthSummary(w, req)
	default:
		fail(w, http.StatusNotFound, "not_found")
	}
}

// The upload page needs no script and no outside resource.
const receiverCSP = "default-src 'none'; style-src 'unsafe-inline'; img-src 'self' data:; form-action 'self'; " +
	"frame-ancestors 'none'; base-uri 'none'"

func (r *Receiver) postFeedback(w http.ResponseWriter, req *http.Request) {
	if !strings.HasPrefix(req.Header.Get("Content-Type"), "application/json") {
		fail(w, http.StatusUnsupportedMediaType, "unsupported_media_type")
		return
	}
	if !r.limit.allow("fb:"+r.clientKey(req), 30, time.Hour) {
		w.Header().Set("Retry-After", "600")
		fail(w, http.StatusTooManyRequests, "rate_limited")
		return
	}
	b, err := io.ReadAll(io.LimitReader(req.Body, report.MaxPayload+1))
	if err != nil || len(b) > report.MaxPayload {
		fail(w, http.StatusRequestEntityTooLarge, "too_large")
		return
	}
	via := "device"
	if req.Header.Get("X-Khoj-Via") == "usb" {
		via = "usb"
	}
	// A saved file posted directly (curl --data-binary @file) is accepted too.
	if payload, err := report.ReadFile(b); err == nil {
		b, via = payload, "usb"
	} else if report.Code(err) == "bad_checksum" {
		fail(w, http.StatusBadRequest, "bad_checksum")
		return
	}
	status, res := r.file(req.Context(), b, via)
	writeJSON(w, status, res)
}

// file turns one payload into an issue. It answers the HTTP status and the JSON body.
func (r *Receiver) file(ctx context.Context, b []byte, via string) (int, map[string]any) {
	f, err := report.DecodeFeedback(b)
	if err != nil {
		return http.StatusBadRequest, map[string]any{"error": report.Code(err)}
	}
	r.mu.Lock()
	if n, ok := r.seen[f.ID]; ok {
		r.mu.Unlock()
		if n < 0 {
			return http.StatusConflict, map[string]any{"error": "in_progress"}
		}
		return http.StatusOK, map[string]any{"issue": n, "duplicate": true}
	}
	today := r.now().UTC().Format("2006-01-02")
	if r.day != today {
		r.day, r.dayCount = today, 0
	}
	if r.dayCount >= r.cfg.IssuesPerDay {
		r.mu.Unlock()
		return http.StatusTooManyRequests, map[string]any{"error": "rate_limited"}
	}
	r.dayCount++
	r.seen[f.ID] = -1 // being filed
	r.mu.Unlock()
	filed := false
	defer func() {
		if !filed {
			r.mu.Lock()
			if r.seen[f.ID] < 0 {
				delete(r.seen, f.ID)
			}
			r.dayCount--
			r.mu.Unlock()
		}
	}()

	f.Scrub(r.sc) // whatever the computer did, scrub again
	private, err := r.gh.Private(ctx)
	if err != nil {
		log.Printf("github: repository check failed: %v", err)
		return http.StatusBadGateway, map[string]any{"error": "github_unavailable"}
	}
	if !private && !r.cfg.AllowPublic {
		log.Printf("refusing to file reports in public repository %s (use a private one, or -allow-public-repo)", r.cfg.Repo)
		return http.StatusServiceUnavailable, map[string]any{"error": "not_configured"}
	}
	shotLink := ""
	if f.Screenshot != nil {
		if !private {
			f.Screenshot = nil // never put a child's screen in public
		} else if raw, err := f.Screenshot.Bytes(); err == nil {
			ext := ".png"
			if f.Screenshot.Type == "image/jpeg" {
				ext = ".jpg"
			}
			p := fmt.Sprintf("feedback/%s/%s%s", r.now().UTC().Format("2006-01"), f.ID, ext)
			shotLink, err = r.gh.PutFile(ctx, r.cfg.ShotBranch, p, raw, "Screenshot for feedback report "+f.ID[:8])
			if err != nil {
				log.Printf("github: screenshot upload failed: %v", err)
				shotLink = ""
			}
		}
	}
	title, body, labels := issueText(f, via, shotLink)
	n, err := r.gh.CreateIssue(ctx, title, body, labels)
	if err != nil {
		log.Printf("github: creating the issue failed: %v", err)
		return http.StatusBadGateway, map[string]any{"error": "github_unavailable"}
	}
	filed = true
	r.remember(f.ID, n)
	log.Printf("filed issue #%d (%s, via %s)", n, f.Category, via)
	return http.StatusCreated, map[string]any{"issue": n, "duplicate": false}
}

// ---------- the issue ----------

// neutral makes text safe to put in an issue: no @mentions (they notify people), no #references.
func neutral(s string) string {
	s = strings.ReplaceAll(s, "@", "@\u200b")
	return strings.ReplaceAll(s, "#", "#\u200b")
}

// fence puts text in a code block that the text itself cannot close.
func fence(s, lang string) string {
	n := 3
	for run, i := 0, 0; i < len(s); i++ {
		if s[i] == '`' {
			run++
			if run >= n {
				n = run + 1
			}
		} else {
			run = 0
		}
	}
	f := strings.Repeat("`", n)
	return f + lang + "\n" + s + "\n" + f + "\n"
}

func oneLine(s string, max int) string {
	s = strings.Join(strings.Fields(s), " ")
	if r := []rune(s); len(r) > max {
		s = string(r[:max]) + "…"
	}
	return s
}

func issueText(f *report.Feedback, via, shotLink string) (string, string, []string) {
	cat := report.CategoryTitle[f.Category]
	title := "[feedback] " + cat
	if d := oneLine(f.Description, 70); d != "" {
		title += ": " + neutral(d)
	}
	labels := []string{"feedback", "area:" + f.Category}
	if f.System != nil {
		labels = append(labels, "channel:"+f.System.Channel)
	}
	if f.Role != "" {
		labels = append(labels, "from:"+f.Role)
	}
	if via == "usb" {
		labels = append(labels, "via:usb")
	}
	if f.Screenshot != nil && shotLink != "" {
		labels = append(labels, "has-screenshot")
	}
	if f.Language != "en" {
		labels = append(labels, "lang:"+f.Language)
	}

	var b strings.Builder
	fmt.Fprintf(&b, "**What:** %s", cat)
	if f.HowOften != "" {
		fmt.Fprintf(&b, " · **How often:** %s", f.HowOften)
	}
	if f.Role != "" {
		fmt.Fprintf(&b, " · **From:** a %s", f.Role)
	}
	fmt.Fprintf(&b, " · **Written in:** %s · **Sent:** %s", languageNames[f.Language],
		map[string]string{"device": "from the computer", "usb": "from a saved file"}[via])
	b.WriteString("\n\n### In their words\n\n")
	if strings.TrimSpace(f.Description) == "" {
		b.WriteString("_Nothing written._\n")
	} else {
		b.WriteString(fence(neutral(f.Description), "text"))
	}
	if shotLink != "" {
		fmt.Fprintf(&b, "\n### Screenshot\n\nThe person looked at it and agreed to send it. [Open the screenshot](%s)\n", shotLink)
	}
	if s := f.System; s != nil {
		b.WriteString("\n### System\n\n| | |\n|---|---|\n")
		row := func(k, v string) {
			if v != "" {
				fmt.Fprintf(&b, "| %s | %s |\n", k, strings.ReplaceAll(neutral(v), "|", "\\|"))
			}
		}
		row("Version", s.Version)
		row("Commit", s.Commit)
		row("Channel", s.Channel)
		row("Update state", s.UpdateState)
		row("Staged version", s.Staged)
		row("Mode", s.Mode)
		row("Linked to a dashboard", map[bool]string{true: "yes", false: "no"}[s.Linked])
		row("Session", s.Session)
		row("Up for", fmt.Sprintf("%d min", s.Uptime))
		if len(s.FailedUnits) > 0 {
			row("Failed services", strings.Join(s.FailedUnits, ", "))
		}
		if len(s.Hardware) > 0 {
			b.WriteString("\n<details><summary>Hardware</summary>\n\n")
			var pretty any
			hw := string(s.Hardware)
			if json.Unmarshal(s.Hardware, &pretty) == nil {
				if p, err := json.MarshalIndent(pretty, "", "  "); err == nil {
					hw = string(p)
				}
			}
			b.WriteString(fence(neutral(hw), "json"))
			b.WriteString("\n</details>\n")
		}
		if len(s.Journal) > 0 {
			fmt.Fprintf(&b, "\n<details><summary>Journal errors (%d)</summary>\n\n", len(s.Journal))
			var j strings.Builder
			for _, e := range s.Journal {
				rep := ""
				if e.Count > 1 {
					rep = fmt.Sprintf(" (×%d)", e.Count)
				}
				fmt.Fprintf(&j, "%s %s p%d%s: %s\n", e.Time, e.Unit, e.Priority, rep, e.Message)
			}
			b.WriteString(fence(neutral(strings.TrimSuffix(j.String(), "\n")), "text"))
			b.WriteString("\n</details>\n")
		}
	} else {
		b.WriteString("\n_The person chose not to attach a system report._\n")
	}
	if len(f.Hidden) > 0 {
		keys := make([]string, 0, len(f.Hidden))
		for k := range f.Hidden {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		parts := make([]string, len(keys))
		for i, k := range keys {
			parts[i] = fmt.Sprintf("%s %d", k, f.Hidden[k])
		}
		fmt.Fprintf(&b, "\n<sub>Hidden before sending: %s.</sub>\n", strings.Join(parts, ", "))
	}
	fmt.Fprintf(&b, "\n<sub>Report %s, written %s. Filed by khoj-feedback-receiver.</sub>\n", f.ID, f.Created)
	return title, b.String(), labels
}

// ---------- duplicates ----------

const maxSeen = 20000

func (r *Receiver) seenPath() string { return filepath.Join(r.cfg.StateDir, "seen.json") }

func (r *Receiver) loadSeen() {
	b, err := os.ReadFile(r.seenPath())
	if err != nil {
		return
	}
	var s struct {
		Order []string       `json:"order"`
		Issue map[string]int `json:"issue"`
	}
	if json.Unmarshal(b, &s) == nil && s.Issue != nil {
		for id, n := range s.Issue {
			if n < 0 {
				delete(s.Issue, id) // was being filed when the receiver stopped
			}
		}
		r.seen, r.seenOrder = s.Issue, s.Order
	}
}

func (r *Receiver) remember(id string, n int) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.seen[id] = n
	r.seenOrder = append(r.seenOrder, id)
	for len(r.seenOrder) > maxSeen {
		delete(r.seen, r.seenOrder[0])
		r.seenOrder = r.seenOrder[1:]
	}
	b, _ := json.Marshal(map[string]any{"order": r.seenOrder, "issue": r.seen})
	tmp := r.seenPath() + ".new"
	if os.WriteFile(tmp, b, 0o600) == nil {
		_ = os.Rename(tmp, r.seenPath())
	}
}

// ---------- rate limits (memory only) ----------

type limiter struct {
	mu   sync.Mutex
	hits map[string][]time.Time
	last time.Time
}

func newLimiter() *limiter { return &limiter{hits: map[string][]time.Time{}} }

func (l *limiter) allow(key string, n int, per time.Duration) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := time.Now()
	if now.Sub(l.last) > 10*time.Minute { // forget old addresses
		for k, ts := range l.hits {
			if len(ts) == 0 || now.Sub(ts[len(ts)-1]) > 24*time.Hour {
				delete(l.hits, k)
			}
		}
		l.last = now
	}
	ts := l.hits[key]
	i := 0
	for i < len(ts) && now.Sub(ts[i]) > per {
		i++
	}
	ts = ts[i:]
	if len(ts) >= n {
		l.hits[key] = ts
		return false
	}
	l.hits[key] = append(ts, now)
	return true
}

// languageNames are the report languages in English, for the issue text the team reads.
var languageNames = map[string]string{"en": "English", "hi": "Hindi", "mr": "Marathi", "bn": "Bengali",
	"ta": "Tamil", "te": "Telugu", "gu": "Gujarati", "kn": "Kannada"}
