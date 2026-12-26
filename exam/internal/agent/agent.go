// Package agent is the exam agent on each lab PC. It runs as root, keeps the
// device key, serves the exam page on 127.0.0.1:8760, saves every answer to
// disk at once (so a power cut loses nothing), sends the answers to the exam
// server every few seconds, signed, and locks the PC down while an exam runs.
package agent

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/roshanasingh4/khoj-os/exam/internal/lockdown"
	"github.com/roshanasingh4/khoj-os/exam/internal/model"
	"github.com/roshanasingh4/khoj-os/exam/internal/server"
	"github.com/roshanasingh4/khoj-os/exam/internal/sign"
	"github.com/roshanasingh4/khoj-os/exam/internal/store"
)

// Options configure the agent.
type Options struct {
	Server   string // http://teacher-pc:8761
	State    string // /var/lib/khoj-exam
	WWW      string // www/ (student/)
	Shared   string // the design system
	RunDir   string // /run/khoj-exam
	Web      string // khoj-web, for the lab notices (default http://127.0.0.1:8730)
	DeviceID string
	Host     string
	Version  string
	Lock     *lockdown.Lockdown // nil: no lockdown (tests)
	Log      *slog.Logger
}

// Local is the attempt as this PC keeps it: /var/lib/khoj-exam/attempt.json.
type Local struct {
	Exam        string                  `json:"exam"`
	Title       model.Text              `json:"title"`
	Phase       string                  `json:"phase"`
	Reason      string                  `json:"reason,omitempty"`
	Seat        string                  `json:"seat"`
	Roll        string                  `json:"roll"`
	LoginRoll   string                  `json:"login_roll,omitempty"` // typed, not yet sent
	AskedRoll   string                  `json:"asked_roll,omitempty"` // sent, waiting for the invigilator
	Cancel      bool                    `json:"cancel,omitempty"`     // the student took back a sign-in that waits
	Seq         int64                   `json:"seq"`
	AckSeq      int64                   `json:"ack_seq"`
	Answers     map[string]model.Answer `json:"answers"`
	Events      []server.ClientEvent    `json:"events"` // not yet acknowledged
	EventSeq    int64                   `json:"event_seq"`
	OfflineMs   int64                   `json:"offline_ms"` // page time while the server was out of reach, not yet credited
	SentOffline int64                   `json:"sent_offline"`
	SentSeq     int64                   `json:"sent_seq"`
	RemainingMs int64                   `json:"remaining_ms"`
	LimitMs     int64                   `json:"limit_ms"`
	Running     bool                    `json:"running"`
	BreakUntil  *time.Time              `json:"break_until,omitempty"`
	Paper       *server.StudentPaper    `json:"paper,omitempty"`
	Results     *server.StudentResult   `json:"results,omitempty"`
	Profile     *model.Profile          `json:"profile,omitempty"` // the lockdown rules while the exam runs
	LockedUpTo  int                     `json:"locked_up_to"`      // with no going back: the first question that can still change
	Submit      bool                    `json:"submit"`            // the student submitted (or time ran out) here
	Unlocked    string                  `json:"unlocked,omitempty"`
	SyncedAt    time.Time               `json:"synced_at"`
	Dirty       bool                    `json:"dirty"` // answers changed since the last numbered message
}

// Agent is the running agent.
type Agent struct {
	// pageLang is the exam page's language, for the "closed" page.
	pageLang string

	opt  Options
	key  ed25519.PrivateKey
	hc   *http.Client
	mu   sync.Mutex
	l    Local
	kick chan struct{}

	online    bool
	lastSync  time.Time // monotonic, for the local countdown
	pageSeen  time.Time
	lastTick  time.Time
	lockState map[string]string
}

// New loads the key and the saved attempt.
func New(opt Options) (*Agent, error) {
	if opt.Log == nil {
		opt.Log = slog.Default()
	}
	k, err := sign.LoadOrCreate(filepath.Join(opt.State, "device.key"))
	if err != nil {
		return nil, err
	}
	a := &Agent{opt: opt, key: k, hc: &http.Client{Timeout: 8 * time.Second}, kick: make(chan struct{}, 1)}
	if _, err := store.ReadJSON(a.path(), &a.l); err != nil {
		opt.Log.Error("saved attempt unreadable, starting empty", "err", err)
		a.l = Local{}
	}
	if a.l.Answers == nil {
		a.l.Answers = map[string]model.Answer{}
	}
	if a.l.Phase == "" {
		a.l.Phase = "idle"
	}
	if a.l.Exam != "" && a.l.Phase != "ended" && a.l.Phase != "idle" {
		// We are back after a power cut or a restart in the middle of an exam.
		a.addEvent("power_resume", "")
		if a.l.Profile != nil && opt.Lock != nil && a.l.Unlocked != a.l.Exam {
			// Lock again before anything else: the exam is still on as far as we know.
			a.lockState = opt.Lock.Apply(a.l.Exam, *a.l.Profile)
		}
	}
	a.lastTick = time.Now()
	return a, nil
}

func (a *Agent) path() string { return filepath.Join(a.opt.State, "attempt.json") }

// Fingerprint is the device key's fingerprint.
func (a *Agent) Fingerprint() string { return sign.Fingerprint(sign.PublicKey(a.key)) }

func (a *Agent) save() {
	if err := store.WriteJSON(a.path(), &a.l); err != nil {
		a.opt.Log.Error("attempt not saved", "err", err)
	}
}

func (a *Agent) addEvent(kind, detail string) {
	a.l.EventSeq++
	if len(a.l.Events) < 2000 {
		a.l.Events = append(a.l.Events, server.ClientEvent{Seq: a.l.EventSeq, At: time.Now().UTC(), Kind: kind, Detail: detail})
	}
}

func (a *Agent) poke() {
	select {
	case a.kick <- struct{}{}:
	default:
	}
}

// Run syncs with the server until ctx ends.
func (a *Agent) Run(ctx context.Context) {
	tick := time.NewTicker(time.Second)
	defer tick.Stop()
	next := time.Now()
	for {
		a.tick()
		if !time.Now().Before(next) {
			a.sync(ctx)
			next = time.Now().Add(a.interval())
		}
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		case <-a.kick:
			next = time.Now()
		}
	}
}

func (a *Agent) interval() time.Duration {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.l.Phase == "answering" && a.l.Profile != nil {
		return time.Duration(a.l.Profile.AutosaveSeconds) * time.Second
	}
	return 3 * time.Second
}

// tick moves the local countdown on and keeps the lockdown fresh.
func (a *Agent) tick() {
	a.mu.Lock()
	defer a.mu.Unlock()
	now := time.Now()
	dt := now.Sub(a.lastTick)
	a.lastTick = now
	if dt > 5*time.Second || dt < 0 {
		dt = 0 // the PC slept or the clock jumped
	}
	if fu := filepath.Join(a.opt.RunDir, "force-unlock"); fileExists(fu) {
		_ = os.Remove(fu)
		if a.l.Exam != "" && a.l.Unlocked != a.l.Exam {
			a.forceUnlock()
		}
	}
	if a.l.Phase != "answering" {
		return
	}
	pageAlive := now.Sub(a.pageSeen) < 5*time.Second
	if a.online {
		return // remaining time comes from the server
	}
	// Offline: keep counting down here. "run": the clock runs regardless.
	// "pause": it runs only while the exam page is on screen, and that time is
	// sent to the server when it is back.
	if a.l.Profile != nil && a.l.Profile.OnDisconnect == "run" {
		a.l.RemainingMs -= dt.Milliseconds()
	} else if pageAlive && a.l.Running {
		a.l.RemainingMs -= dt.Milliseconds()
		a.l.OfflineMs += dt.Milliseconds()
	}
	if a.l.RemainingMs <= 0 {
		a.l.RemainingMs = 0
		if !a.l.Submit {
			a.l.Submit = true
			a.addEvent("submit_click", "time up on this computer")
			a.save()
		}
	}
	if a.opt.Lock != nil {
		if n := a.opt.Lock.Refresh(); n > 0 {
			a.addEvent("usb_blocked", fmt.Sprintf("%d device(s)", n))
		}
	}
}

func (a *Agent) sync(ctx context.Context) {
	a.mu.Lock()
	if a.opt.Server == "" {
		a.l.Phase = "no_server"
		a.mu.Unlock()
		return
	}
	if a.l.Dirty {
		a.l.Seq++
		a.l.Dirty = false
	}
	if a.l.Submit && a.l.SentSeq == a.l.Seq && a.l.AckSeq >= a.l.Seq && a.l.Phase == "answering" {
		a.l.Seq++ // a fresh signed message for the submission
	}
	msg := server.SyncMsg{Device: a.opt.DeviceID, Host: a.opt.Host, Version: a.opt.Version, Exam: a.l.Exam, Roll: a.l.Roll,
		Seq: a.l.Seq, At: time.Now().UTC(), Answers: a.l.Answers, Events: a.l.Events, OfflineMs: a.l.OfflineMs, Submit: a.l.Submit,
		Lockdown: a.lockState}
	if a.l.Paper != nil {
		msg.PaperHash = a.l.Paper.Hash
	}
	if a.l.Roll == "" && a.l.LoginRoll != "" {
		msg.Roll, msg.Login = a.l.LoginRoll, true
	}
	msg.Cancel = a.l.Cancel
	a.l.SentSeq, a.l.SentOffline = msg.Seq, msg.OfflineMs
	a.mu.Unlock()

	env, err := sign.Seal(a.key, msg)
	if err != nil {
		a.opt.Log.Error("sign", "err", err)
		return
	}
	body, _ := json.Marshal(env)
	req, _ := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimRight(a.opt.Server, "/")+"/agent/v1/sync", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	res, err := a.hc.Do(req)
	var reply server.SyncReply
	if err == nil {
		defer res.Body.Close()
		if res.StatusCode != 200 && res.StatusCode != 403 {
			err = fmt.Errorf("server answered %d", res.StatusCode)
		} else if derr := json.NewDecoder(io.LimitReader(res.Body, 32<<20)).Decode(&reply); derr != nil {
			err = derr
		}
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if err != nil {
		if a.online {
			a.opt.Log.Warn("exam server out of reach", "err", err)
			a.addEvent("offline", "")
		}
		a.online = false
		a.save()
		return
	}
	if !a.online {
		a.online = true
		if a.l.Exam != "" {
			a.addEvent("online", "")
		}
	}
	a.apply(msg, reply)
	a.save()
}

// apply takes in the server's reply.
func (a *Agent) apply(sent server.SyncMsg, r server.SyncReply) {
	a.lastSync = time.Now()
	a.l.SyncedAt = time.Now().UTC()
	if r.Phase == "refused" && r.Reason == "key_changed" {
		// This PC's key is new to the server: keep everything until the admin accepts it.
		a.l.Phase, a.l.Reason = r.Phase, r.Reason
		return
	}
	if r.Exam != a.l.Exam {
		// A new exam (or none): start a clean attempt.
		a.l = Local{Exam: r.Exam, Answers: map[string]model.Answer{}, Unlocked: a.l.Unlocked}
	}
	a.l.Phase, a.l.Reason, a.l.Title = r.Phase, r.Reason, r.Title
	if r.Seat != "" {
		a.l.Seat = r.Seat
	}
	if r.Roll != "" && (r.Phase == "answering" || r.Phase == "submitted" || r.Phase == "paused" || r.Phase == "break") {
		if a.l.Roll != r.Roll {
			a.l.Roll = r.Roll
		}
		a.l.LoginRoll = ""
	}
	if r.Phase == "pending" && a.l.LoginRoll != "" {
		// Asked once: the invigilator's answer comes back on the next syncs. Sending the roll number again
		// after a refusal would only ask again.
		a.l.AskedRoll, a.l.LoginRoll = a.l.LoginRoll, ""
	}
	if r.Phase != "pending" {
		a.l.AskedRoll = ""
		if sent.Cancel {
			a.l.Cancel = false
		}
	}
	if r.Phase == "login" || r.Phase == "refused" {
		a.l.LoginRoll = ""
	}
	if r.AckSeq >= sent.Seq && r.AckSeq > a.l.AckSeq {
		a.l.AckSeq = r.AckSeq
		// The offline time went with an accepted message.
		a.l.OfflineMs = max(0, a.l.OfflineMs-a.l.SentOffline)
	}
	if r.Answers != nil && (a.l.Seq < r.AckSeq || len(a.l.Answers) == 0) {
		a.l.Answers = r.Answers
		a.l.Seq = r.AckSeq
		a.l.AckSeq = r.AckSeq
	}
	if r.AckSeq > a.l.Seq {
		a.l.Seq = r.AckSeq
	}
	if r.AckEvent > 0 {
		kept := a.l.Events[:0]
		for _, e := range a.l.Events {
			if e.Seq > r.AckEvent {
				kept = append(kept, e)
			}
		}
		a.l.Events = kept
		if a.l.EventSeq < r.AckEvent {
			a.l.EventSeq = r.AckEvent
		}
	}
	a.l.RemainingMs, a.l.LimitMs, a.l.Running, a.l.BreakUntil = r.RemainingMs, r.LimitMs, r.Running, r.BreakUntil
	if r.Paper != nil {
		a.savePaper(r.Paper)
	}
	if r.Phase == "submitted" {
		a.l.Submit = true
	}
	a.l.Results = r.Results
	if r.Lockdown != nil {
		a.l.Profile = r.Lockdown
	}
	if r.Paper != nil {
		a.l.Profile = &r.Paper.Profile
	}

	// Lock while an exam is on for this PC; unlock only when the server says
	// it is over (or there is none). Out of reach, it stays locked.
	if a.opt.Lock == nil {
		return
	}
	switch {
	case r.Phase == "idle" || r.Phase == "ended" || r.Phase == "not_in_plan" || r.ExamState == server.ExamEnded:
		if a.opt.Lock.Active() != "" {
			a.opt.Lock.Lift()
			a.lockState = nil
		}
	case r.Lockdown != nil && a.l.Unlocked != r.Exam:
		before := a.opt.Lock.Active()
		a.lockState = a.opt.Lock.Apply(r.Exam, *r.Lockdown)
		if before != r.Exam {
			a.addEvent("lockdown", summarize(a.lockState))
		}
		for k, v := range a.lockState {
			if strings.HasPrefix(v, "failed") {
				a.addEvent("lockdown_failed", k+": "+v)
			}
		}
	}
}

func summarize(m map[string]string) string {
	var p []string
	for _, k := range []string{"firewall", "usb", "policyd", "kiosk"} {
		if v, ok := m[k]; ok {
			p = append(p, k+"="+v)
		}
	}
	return strings.Join(p, " ")
}

// savePaper keeps the paper and writes its images to disk, so the page shows
// them with the server out of reach.
func (a *Agent) savePaper(p *server.StudentPaper) {
	for name, b64 := range p.Media {
		if !model.ValidMedia(name) {
			continue
		}
		b, err := base64.StdEncoding.DecodeString(b64)
		if err != nil {
			continue
		}
		dst := filepath.Join(a.opt.State, "media", name)
		if _, err := os.Stat(dst); err == nil {
			continue
		}
		if err := store.WriteFile(dst, b, 0o644); err != nil {
			a.opt.Log.Error("media", "err", err)
		}
	}
	cp := *p
	cp.Media = nil
	a.l.Paper = &cp
}

// remaining is the time left now, as the page should show it.
func (a *Agent) remaining() int64 {
	r := a.l.RemainingMs
	if a.online && a.l.Running && a.l.Phase == "answering" {
		r -= time.Since(a.lastSync).Milliseconds()
	}
	return max(0, r)
}

func fileExists(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}

// forceUnlock is root's way out (khoj-exam unlock): the lockdown ends for
// this exam on this PC, and the event goes to the server.
func (a *Agent) forceUnlock() {
	a.opt.Log.Warn("unlocked by root", "exam", a.l.Exam)
	a.l.Unlocked = a.l.Exam
	a.addEvent("lockdown", "unlocked by the administrator on this computer")
	if a.opt.Lock != nil {
		a.opt.Lock.Lift()
	}
	a.lockState = nil
	a.save()
}
