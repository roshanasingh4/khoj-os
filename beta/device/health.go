package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log"
	"math/rand/v2"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/roshanasingh4/khoj-os/beta/report"
)

// ---------- state ----------

// stateFile is /var/lib/khoj-beta/state.json: the guardian's health choice and the last day sent. Nothing else.
type stateFile struct {
	path string
	mu   sync.Mutex
	S    struct {
		HealthOptIn bool   `json:"health_opt_in"`
		ChangedAt   string `json:"changed_at,omitempty"`
		LastDay     string `json:"last_day,omitempty"` // the last day whose counts were sent (or the day of opting in)
	}
}

func openState(dir string) (*stateFile, error) {
	st := &stateFile{path: filepath.Join(dir, "state.json")}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	if b, err := os.ReadFile(st.path); err == nil {
		_ = json.Unmarshal(b, &st.S)
	}
	return st, nil
}

func (st *stateFile) save() error {
	b, _ := json.MarshalIndent(st.S, "", " ")
	tmp := st.path + ".new"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, st.path)
}

// healthChoice is whether counts are sent, and who decided: the policy's health_reports (a dashboard or school),
// or the guardian on this computer.
func (s *Server) healthChoice(p *policyState) (bool, string) {
	if v, ok := p.flag("health_reports"); ok {
		return v, "policy"
	}
	s.state.mu.Lock()
	defer s.state.mu.Unlock()
	return s.state.S.HealthOptIn, "local"
}

// ---------- API ----------

func (s *Server) serveHealth(w http.ResponseWriter, r *http.Request, rest string) {
	switch {
	case rest == "" && r.Method == http.MethodGet:
		p := s.policy(r.Context())
		on, src := s.healthChoice(p)
		day := s.yesterday()
		h := s.healthFor(r.Context(), p, day)
		s.state.mu.Lock()
		last := s.state.S.LastDay
		s.state.mu.Unlock()
		writeJSON(w, 200, map[string]any{"opt_in": on, "source": src, "sending": s.cfg.HealthURL != "",
			"mode": modeOf(p), "linked": p != nil && p.Linked, "last_day": last, "example": h})
	case rest == "opt-in" && r.Method == http.MethodPost:
		s.setHealth(w, r)
	default:
		fail(w, http.StatusNotFound, "not_found")
	}
}

func (s *Server) setHealth(w http.ResponseWriter, r *http.Request) {
	var req struct {
		PIN   string `json:"guardian_pin"`
		OptIn bool   `json:"opt_in"`
	}
	if err := decodeBody(r, 1<<10, &req); err != nil {
		fail(w, http.StatusBadRequest, "bad_request")
		return
	}
	p := s.policy(r.Context())
	if _, src := s.healthChoice(p); src == "policy" {
		fail(w, http.StatusConflict, "set_by_policy")
		return
	}
	if req.PIN == "" {
		fail(w, http.StatusUnauthorized, "pin_required")
		return
	}
	status, body, err := s.localPost(r.Context(), http.MethodPost, s.cfg.Policyd+"/v1/pin/check",
		map[string]string{"guardian_pin": req.PIN})
	if err != nil {
		fail(w, http.StatusServiceUnavailable, "policyd_unavailable")
		return
	}
	if status != 204 && status != 200 {
		passThrough(w, status, body)
		return
	}
	s.state.mu.Lock()
	s.state.S.HealthOptIn = req.OptIn
	s.state.S.ChangedAt = s.now().Format(time.RFC3339)
	// Nothing from before the choice is ever sent: the first counts are today's, sent tomorrow.
	s.state.S.LastDay = s.now().AddDate(0, 0, -1).Format("2006-01-02")
	err = s.state.save()
	s.state.mu.Unlock()
	if err != nil {
		fail(w, http.StatusInternalServerError, "failed")
		return
	}
	writeJSON(w, 200, map[string]any{"opt_in": req.OptIn, "source": "local"})
}

func (s *Server) yesterday() string { return s.now().AddDate(0, 0, -1).Format("2006-01-02") }

// ---------- counting ----------

// The boot log asked of updates/: /var/lib/khoj-update/boot-log (0644), one line per event,
// "<RFC 3339 time> <event> <version> <channel>", event one of boot, good, trial, rollback.
var reBootLine = regexp.MustCompile(`^(\S+) (boot|good|trial|rollback) (\S+) (\S+)$`)

// healthFor counts one local day. It reads only counts: the boot log, and the journal's "process exited" records
// of khoj-* services.
func (s *Server) healthFor(ctx context.Context, p *policyState, day string) *report.Health {
	u, _ := s.updateStatus()
	ch, _ := channelOf(p, u)
	h := &report.Health{Schema: report.Schema, Kind: report.KindHealth, Day: day, Channel: ch, Version: "unknown",
		Trials: map[string]int{}, Rollbacks: map[string]int{}, Crashes: map[string]int{}}
	h.Version = s.bootedVersion(u)
	if f, err := os.Open(s.cfg.BootLog); err == nil {
		sc := bufio.NewScanner(io.LimitReader(f, 4<<20))
		for sc.Scan() {
			m := reBootLine.FindStringSubmatch(strings.TrimSpace(sc.Text()))
			if m == nil {
				continue
			}
			t, err := time.Parse(time.RFC3339, m[1])
			if err != nil || t.In(time.Local).Format("2006-01-02") != day {
				continue
			}
			v := m[3]
			if !versionOK(v) {
				v = "unknown"
			}
			switch m[2] {
			case "boot":
				h.Boots++
			case "good":
				h.BootsGood++
			case "trial":
				if len(h.Trials) < 5 || h.Trials[v] > 0 {
					h.Trials[v]++
				}
			case "rollback":
				if len(h.Rollbacks) < 5 || h.Rollbacks[v] > 0 {
					h.Rollbacks[v]++
				}
			}
		}
		f.Close()
	}
	if h.BootsGood > h.Boots {
		h.BootsGood = h.Boots
	}
	h.Boots, h.BootsGood = min(h.Boots, 200), min(h.BootsGood, 200)
	for k, n := range h.Trials {
		h.Trials[k] = min(n, 50)
	}
	for k, n := range h.Rollbacks {
		h.Rollbacks[k] = min(n, 50)
	}
	s.countCrashes(ctx, day, h)
	return h
}

// systemd's "process exited" message (sd-messages.h SD_MESSAGE_UNIT_PROCESS_EXIT).
const msgProcessExit = "98e322203f7a4ed290d09fe03c09fe15"

var reComponent = regexp.MustCompile(`^khoj-[a-z0-9-]{1,40}$`)

func componentOf(unit string) string {
	c := strings.TrimSuffix(unit, ".service")
	if i := strings.IndexByte(c, '@'); i >= 0 {
		c = c[:i]
	}
	if !reComponent.MatchString(c) {
		return ""
	}
	return c
}

func (s *Server) countCrashes(ctx context.Context, day string, h *report.Health) {
	start, err := time.ParseInLocation("2006-01-02", day, time.Local)
	if err != nil {
		return
	}
	out, err := run(ctx, 30*time.Second, "journalctl", "--output=json", "--no-pager", "--quiet",
		"--since="+start.Format("2006-01-02 15:04:05"), "--until="+start.AddDate(0, 0, 1).Format("2006-01-02 15:04:05"),
		"MESSAGE_ID="+msgProcessExit)
	if err != nil {
		return
	}
	sc := bufio.NewScanner(bytes.NewReader(out))
	sc.Buffer(make([]byte, 64<<10), 1<<20)
	for sc.Scan() {
		var e struct {
			Unit   string `json:"UNIT"`
			Code   string `json:"EXIT_CODE"`
			Status string `json:"EXIT_STATUS"`
		}
		if json.Unmarshal(sc.Bytes(), &e) != nil {
			continue
		}
		c := componentOf(e.Unit)
		if c == "" {
			continue
		}
		crashed := e.Code == "killed" || e.Code == "dumped" ||
			e.Code == "exited" && e.Status != "" && e.Status != "0"
		if !crashed {
			continue
		}
		if len(h.Crashes) >= 40 && h.Crashes[c] == 0 {
			continue
		}
		h.Crashes[c] = min(h.Crashes[c]+1, 1000)
	}
}

// ---------- sending ----------

// healthLoop sends the counts about once an hour, the first time 10 to 60 minutes after the start, or at once when
// now is set: a socket-activated khoj-beta exits when idle, and khoj-beta-health.timer starts it about once an hour
// for this.
func (s *Server) healthLoop(now bool) {
	if !now {
		time.Sleep(time.Duration(10+rand.IntN(50)) * time.Minute)
	}
	for {
		s.sending.Store(true)
		s.sendHealth(context.Background())
		s.sending.Store(false)
		// About once an hour, at a different minute each time.
		time.Sleep(time.Duration(50+rand.IntN(20)) * time.Minute)
	}
}

// busy reports work going on without a request open: health counts being sent, or a report shown to the person
// and kept in memory for Send or Save (preparedTTL). A socket-activated khoj-beta does not exit for being idle while
// it is true.
func (s *Server) busy() bool {
	if s.sending.Load() {
		return true
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, pr := range s.prepared {
		if s.now().Sub(pr.at) <= preparedTTL {
			return true
		}
	}
	return false
}

// sendHealth sends the counts of every whole day since the last one sent (at most 7), if counts are on.
func (s *Server) sendHealth(ctx context.Context) {
	if s.cfg.HealthURL == "" {
		return
	}
	p := s.policy(ctx)
	on, src := s.healthChoice(p)
	if !on {
		return
	}
	s.state.mu.Lock()
	last := s.state.S.LastDay
	s.state.mu.Unlock()
	yesterday := s.yesterday()
	first := s.now().AddDate(0, 0, -7).Format("2006-01-02")
	if src == "policy" && last == "" {
		last = s.now().AddDate(0, 0, -2).Format("2006-01-02") // a school turned it on: start with yesterday
	}
	if last == "" || last < first {
		last = first
	}
	d, _ := time.ParseInLocation("2006-01-02", last, time.Local)
	for {
		d = d.AddDate(0, 0, 1)
		day := d.Format("2006-01-02")
		if day > yesterday {
			return
		}
		h := s.healthFor(ctx, p, day)
		b, _ := json.Marshal(h)
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.cfg.HealthURL+"/v1/health", bytes.NewReader(b))
		if err != nil {
			return
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("User-Agent", "khoj-beta/1")
		res, err := s.out.Do(req)
		if err != nil {
			return // offline: try again in an hour
		}
		res.Body.Close()
		if res.StatusCode/100 != 2 && res.StatusCode != 400 {
			return
		}
		if res.StatusCode == 400 {
			log.Printf("health counts for %s refused by the receiver; skipping that day", day)
		}
		s.state.mu.Lock()
		s.state.S.LastDay = day
		_ = s.state.save()
		s.state.mu.Unlock()
	}
}
