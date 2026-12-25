package server

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"math/rand/v2"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/roshanasingh4/khoj-os/exam/internal/model"
	"github.com/roshanasingh4/khoj-os/exam/internal/report"
	"github.com/roshanasingh4/khoj-os/exam/internal/sign"
	"github.com/roshanasingh4/khoj-os/exam/internal/store"
)

// Exam states.
const (
	ExamReady   = "ready"
	ExamRunning = "running"
	ExamPaused  = "paused"
	ExamEnded   = "ended"
)

// Exam is one sitting of a paper. The paper, its questions, the profile and
// the seat plan are copied in when the exam is made, so later edits don't
// change an exam that has run.
type Exam struct {
	ID           string           `json:"id"`
	Title        model.Text       `json:"title"`
	Paper        model.Paper      `json:"paper"`
	Questions    []model.Question `json:"questions"`
	Profile      model.Profile    `json:"profile"`
	SeatPlan     model.SeatPlan   `json:"seat_plan"`
	State        string           `json:"state"`
	CreatedAt    time.Time        `json:"created_at"`
	CreatedBy    string           `json:"created_by"`
	StartedAt    *time.Time       `json:"started_at,omitempty"`
	EndedAt      *time.Time       `json:"ended_at,omitempty"`
	RunMs        int64            `json:"run_ms"` // time the exam has been running (not paused)
	RunSince     *time.Time       `json:"run_since,omitempty"`
	ExtraMinutes int              `json:"extra_minutes"`
	Released     bool             `json:"released"`
	Grading      string           `json:"grading"`
	StartsAt     *time.Time       `json:"starts_at,omitempty"` // starts by itself then (set from the school dashboard)

	attempts map[string]*Attempt // by roll number
	media    map[string]string   // image name -> base64, loaded when needed
}

// Attempt is one student's sitting, kept in exams/<id>/attempts/<roll>.json.
type Attempt struct {
	Roll         string                  `json:"roll"`
	Seat         string                  `json:"seat"`
	Device       string                  `json:"device"`
	Key          string                  `json:"key"`
	State        string                  `json:"state"` // "answering", "pending", "submitted"
	Paused       bool                    `json:"paused,omitempty"`
	LoginAt      time.Time               `json:"login_at"`
	UsedMs       int64                   `json:"used_ms"`
	RunningSince *time.Time              `json:"running_since,omitempty"`
	ExtraMinutes int                     `json:"extra_minutes,omitempty"`
	LastSeen     time.Time               `json:"last_seen"`
	Connected    bool                    `json:"connected"`
	BreakIdx     int                     `json:"break_idx"`
	BreakUntil   *time.Time              `json:"break_until,omitempty"`
	Order        []string                `json:"order"`
	OptOrder     map[string][]int        `json:"opt_order,omitempty"`
	Answers      map[string]model.Answer `json:"answers"`
	Seq          int64                   `json:"seq"`
	EventSeq     int64                   `json:"event_seq"`
	Last         *Signed                 `json:"last,omitempty"`
	Submission   *Signed                 `json:"submission,omitempty"`
	SubmittedAt  *time.Time              `json:"submitted_at,omitempty"`
	SubmitReason string                  `json:"submit_reason,omitempty"`
	Events       []Event                 `json:"events"`
	EventHead    string                  `json:"event_head"`
	Marks        map[string]*report.Mark `json:"marks,omitempty"`
	Lockdown     map[string]string       `json:"lockdown,omitempty"`
	Pending      *Pending                `json:"pending,omitempty"`
}

// Pending is a login that needs the invigilator: a roll number that the
// seat plan puts on another seat, a student moving to another computer, or a
// late arrival.
type Pending struct {
	Device string    `json:"device"`
	Key    string    `json:"key"`
	Seat   string    `json:"seat"`
	Reason string    `json:"reason"` // "roll_mismatch", "other_device", "too_late"
	At     time.Time `json:"at"`
}

// Signed is a message exactly as the lab PC signed it.
type Signed struct {
	Payload string    `json:"payload"`
	Sig     string    `json:"sig"`
	Key     string    `json:"key"`
	Seq     int64     `json:"seq"`
	At      time.Time `json:"received_at"`
}

// Event is one line of a seat's event log. Hash chains it to the line
// before.
type Event struct {
	N        int64      `json:"n"`
	At       time.Time  `json:"at"`
	ClientAt *time.Time `json:"client_at,omitempty"`
	Kind     string     `json:"kind"`
	Detail   string     `json:"detail,omitempty"`
	By       string     `json:"by"` // "pc", "server" or the invigilator's name
	Hash     string     `json:"hash"`
}

func (s *Server) examDir(id string) string { return s.path("exams", id) }

func (s *Server) loadExams() error {
	dirs, err := os.ReadDir(s.path("exams"))
	if err != nil {
		return err
	}
	for _, d := range dirs {
		if !d.IsDir() || !model.ValidID(d.Name()) {
			continue
		}
		e := &Exam{}
		if ok, err := store.ReadJSON(filepath.Join(s.examDir(d.Name()), "exam.json"), e); err != nil || !ok {
			s.opt.Log.Error("exam not loaded", "exam", d.Name(), "err", err)
			continue
		}
		e.attempts = map[string]*Attempt{}
		files, _ := filepath.Glob(filepath.Join(s.examDir(e.ID), "attempts", "*.json"))
		for _, f := range files {
			a := &Attempt{}
			if ok, err := store.ReadJSON(f, a); err != nil || !ok {
				s.opt.Log.Error("attempt not loaded", "file", f, "err", err)
				continue
			}
			e.attempts[a.Roll] = a
		}
		s.exams[e.ID] = e
	}
	return nil
}

func (s *Server) saveExam(e *Exam) error {
	return store.WriteJSON(filepath.Join(s.examDir(e.ID), "exam.json"), e)
}

func (s *Server) saveAttempt(e *Exam, a *Attempt) {
	if err := store.WriteJSON(filepath.Join(s.examDir(e.ID), "attempts", a.Roll+".json"), a); err != nil {
		s.opt.Log.Error("attempt not saved", "exam", e.ID, "roll", a.Roll, "err", err)
	}
}

func (s *Server) event(a *Attempt, kind, detail, by string, clientAt *time.Time) {
	ev := Event{N: int64(len(a.Events)) + 1, At: s.opt.Now().UTC(), ClientAt: clientAt, Kind: kind, Detail: detail, By: by}
	b, _ := json.Marshal(ev)
	ev.Hash = sign.Chain(a.EventHead, b)
	a.EventHead = ev.Hash
	if len(a.Events) < 5000 {
		a.Events = append(a.Events, ev)
	}
}

// ---------- The clock ----------

func ptr[T any](v T) *T { return &v }

func ms(d time.Duration) int64 { return d.Milliseconds() }

// limitMs is a student's total time: the profile's duration plus the seat
// plan's accommodation, the invigilator's extensions for the seat and for
// the whole exam.
func (e *Exam) limitMs(a *Attempt) int64 {
	min := e.Profile.Timing.DurationMinutes + e.ExtraMinutes + a.ExtraMinutes
	if st := e.seat(a.Seat); st != nil {
		min += st.ExtraMinutes
	}
	return int64(min) * 60000
}

func (e *Exam) seat(id string) *model.Seat {
	for i := range e.SeatPlan.Seats {
		if e.SeatPlan.Seats[i].ID == id {
			return &e.SeatPlan.Seats[i]
		}
	}
	return nil
}

func (e *Exam) seatForDevice(dev, host string) *model.Seat {
	for i := range e.SeatPlan.Seats {
		d := e.SeatPlan.Seats[i].Device
		if d != "" && (strings.EqualFold(d, dev) || strings.EqualFold(d, host)) {
			return &e.SeatPlan.Seats[i]
		}
	}
	return nil
}

func (e *Exam) runMs(now time.Time) int64 {
	r := e.RunMs
	if e.RunSince != nil {
		r += ms(now.Sub(*e.RunSince))
	}
	return r
}

func (a *Attempt) used(now time.Time) int64 {
	u := a.UsedMs
	if a.RunningSince != nil {
		u += ms(now.Sub(*a.RunningSince))
	}
	return u
}

func (s *Server) disconnectAfter(e *Exam) time.Duration {
	return time.Duration(3*e.Profile.AutosaveSeconds+6) * time.Second
}

// wantRun reports whether a student's clock should run now.
func (e *Exam) wantRun(a *Attempt) bool {
	return e.State == ExamRunning && a.State == "answering" && !a.Paused && a.BreakUntil == nil &&
		(e.Profile.OnDisconnect == "run" || a.Connected)
}

func (s *Server) stopClock(e *Exam, a *Attempt, now time.Time) {
	if a.RunningSince == nil {
		return
	}
	end := now
	// A computer that went quiet stopped working when it was last heard.
	if !a.Connected && e.Profile.OnDisconnect == "pause" && a.LastSeen.Before(now) {
		end = a.LastSeen
		if end.Before(*a.RunningSince) {
			end = *a.RunningSince
		}
	}
	a.UsedMs += ms(end.Sub(*a.RunningSince))
	a.RunningSince = nil
}

// tickAttempt moves one student's clock on. It returns true when something
// that must be saved changed.
func (s *Server) tickAttempt(e *Exam, a *Attempt, now time.Time) bool {
	if a.State != "answering" {
		return false
	}
	changed := false
	if a.Connected && now.Sub(a.LastSeen) > s.disconnectAfter(e) {
		a.Connected = false
		s.event(a, "disconnect", "", "server", nil)
		changed = true
	}
	if a.BreakUntil != nil && !now.Before(*a.BreakUntil) {
		a.BreakUntil = nil
		s.event(a, "break_end", "", "server", nil)
		changed = true
	}
	want := e.wantRun(a)
	if a.RunningSince != nil && !want {
		s.stopClock(e, a, now)
		changed = true
	} else if a.RunningSince == nil && want {
		a.RunningSince = ptr(now)
		changed = true
	}
	used := a.used(now)
	if br := e.Profile.Timing.Breaks; a.BreakIdx < len(br) && used >= int64(br[a.BreakIdx].AfterMinutes)*60000 {
		s.stopClock(e, a, now)
		a.BreakUntil = ptr(now.Add(time.Duration(br[a.BreakIdx].Minutes) * time.Minute))
		a.BreakIdx++
		s.event(a, "break", "", "server", nil)
		changed = true
	}
	if used >= e.limitMs(a) {
		s.submit(e, a, nil, "time", now)
		changed = true
	}
	return changed
}

// Tick runs every second.
func (s *Server) Tick() {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.opt.Now()
	for _, e := range s.exams {
		if e.State == ExamReady && e.StartsAt != nil && !now.Before(*e.StartsAt) {
			s.startExam(e, now)
			_ = s.saveExam(e)
			s.audit("server", "", "exam.start", e.ID, map[string]any{"scheduled": true})
			_ = s.saveConfig()
		}
		if e.State != ExamRunning && e.State != ExamPaused {
			continue
		}
		for _, a := range e.attempts {
			if s.tickAttempt(e, a, now) {
				s.saveAttempt(e, a)
			}
		}
	}
}

// submit closes an attempt. sig is the student's signed submission; without
// one (time up, exam stopped) the last signed autosave is the submission.
func (s *Server) submit(e *Exam, a *Attempt, sig *Signed, reason string, now time.Time) {
	if a.State == "submitted" {
		return
	}
	s.stopClock(e, a, now)
	if sig == nil {
		sig = a.Last
	}
	a.State = "submitted"
	a.Submission = sig
	a.SubmittedAt = ptr(now.UTC())
	a.SubmitReason = reason
	a.Pending = nil
	s.event(a, "submitted", reason, "server", nil)
}

// ---------- Exam lifecycle ----------

func (s *Server) startExam(e *Exam, now time.Time) {
	switch e.State {
	case ExamReady:
		e.StartedAt = ptr(now.UTC())
		fallthrough
	case ExamPaused:
		e.State = ExamRunning
		e.RunSince = ptr(now)
	}
	for _, a := range e.attempts {
		s.tickAttempt(e, a, now)
		s.saveAttempt(e, a)
	}
}

func (s *Server) pauseExam(e *Exam, now time.Time) {
	if e.State != ExamRunning {
		return
	}
	e.State = ExamPaused
	e.RunMs = e.runMs(now)
	e.RunSince = nil
	for _, a := range e.attempts {
		s.tickAttempt(e, a, now)
		s.saveAttempt(e, a)
	}
}

func (s *Server) stopExam(e *Exam, now time.Time) {
	if e.State == ExamEnded {
		return
	}
	if e.State == ExamReady {
		e.StartedAt = ptr(now.UTC())
	}
	e.RunMs = e.runMs(now)
	e.RunSince = nil
	e.State = ExamEnded
	e.EndedAt = ptr(now.UTC())
	for _, a := range e.attempts {
		if a.State != "submitted" {
			if a.State == "pending" && a.Last == nil {
				a.State = "absent"
				a.Pending = nil
				s.event(a, "not_admitted", "", "server", nil)
			} else {
				s.submit(e, a, nil, "stopped", now)
			}
		}
		s.saveAttempt(e, a)
	}
}

// shuffle gives a student their own question and option order, the same
// every time for the same exam and roll number.
func shuffle(e *Exam, roll string) ([]string, map[string][]int) {
	h := sha256.Sum256([]byte(e.ID + "\x00" + roll))
	r := rand.New(rand.NewPCG(binary.LittleEndian.Uint64(h[:8]), binary.LittleEndian.Uint64(h[8:16])))
	order := make([]string, len(e.Questions))
	for i, q := range e.Questions {
		order[i] = q.ID
	}
	if e.Profile.Order.ShuffleQuestions {
		r.Shuffle(len(order), func(i, j int) { order[i], order[j] = order[j], order[i] })
	}
	opts := map[string][]int{}
	for _, q := range e.Questions {
		if q.Type != model.MCQ {
			continue
		}
		p := make([]int, len(q.Options))
		for i := range p {
			p[i] = i
		}
		if e.Profile.Order.ShuffleOptions {
			r.Shuffle(len(p), func(i, j int) { p[i], p[j] = p[j], p[i] })
		}
		opts[q.ID] = p
	}
	return order, opts
}

func (s *Server) newAttempt(e *Exam, roll string, seat *model.Seat, dev, key string, now time.Time) *Attempt {
	order, opts := shuffle(e, roll)
	a := &Attempt{Roll: roll, Seat: seat.ID, Device: dev, Key: key, State: "answering", LoginAt: now.UTC(), LastSeen: now,
		Connected: true, Order: order, OptOrder: opts, Answers: map[string]model.Answer{}, Events: []Event{}}
	if e.Profile.Timing.Start == "fixed" {
		// Everyone's clock started with the exam: a late student has less time.
		a.UsedMs = e.runMs(now)
	}
	e.attempts[roll] = a
	s.event(a, "login", "seat "+seat.ID, "server", nil)
	return a
}

func (e *Exam) attemptOnDevice(dev string) *Attempt {
	var best *Attempt
	for _, a := range e.attempts {
		if a.Device == dev && a.State != "absent" {
			if best == nil || a.LoginAt.After(best.LoginAt) {
				best = a
			}
		}
	}
	return best
}

func (e *Exam) pendingOnDevice(dev string) *Attempt {
	for _, a := range e.attempts {
		if a.Pending != nil && a.Pending.Device == dev {
			return a
		}
	}
	return nil
}

func (e *Exam) attemptOnSeat(seat string) *Attempt {
	var best *Attempt
	for _, a := range e.attempts {
		if a.Seat == seat || (a.Pending != nil && a.Pending.Seat == seat) {
			if best == nil || a.LoginAt.After(best.LoginAt) {
				best = a
			}
		}
	}
	return best
}

func (e *Exam) tooLate(now time.Time) bool {
	g := e.Profile.Timing.GraceMinutes
	return g > 0 && e.StartedAt != nil && now.Sub(*e.StartedAt) > time.Duration(g)*time.Minute
}

// ---------- What the student sees ----------

// StudentQ is a question without its answer.
type StudentQ struct {
	ID      string       `json:"id"`
	Type    string       `json:"type"`
	Text    model.Text   `json:"text"`
	Options []StudentOpt `json:"options,omitempty"`
	Marks   float64      `json:"marks"`
	Image   string       `json:"image,omitempty"`
	Starter string       `json:"starter,omitempty"`
	Rubric  []model.Text `json:"rubric,omitempty"` // what the marker looks for, shown to the student
}

// StudentOpt is an option with its index in the question's own order.
type StudentOpt struct {
	I    int        `json:"i"`
	Text model.Text `json:"text"`
}

// StudentPaper is the paper as one student sees it.
type StudentPaper struct {
	Exam         string            `json:"exam"`
	Hash         string            `json:"hash"`
	Title        model.Text        `json:"title"`
	Instructions model.Text        `json:"instructions"`
	School       string            `json:"school"`
	Profile      model.Profile     `json:"profile"`
	Questions    []StudentQ        `json:"questions"`
	TotalMarks   float64           `json:"total_marks"`
	ReadAloud    bool              `json:"read_aloud"`
	LargeText    bool              `json:"large_text"`
	Media        map[string]string `json:"media,omitempty"`
}

func (s *Server) studentPaper(e *Exam, a *Attempt) StudentPaper {
	byID := map[string]model.Question{}
	for _, q := range e.Questions {
		byID[q.ID] = q
	}
	p := StudentPaper{Exam: e.ID, Title: e.Title, Instructions: e.Paper.Instructions, School: s.cfg.School, Profile: e.Profile}
	if st := e.seat(a.Seat); st != nil {
		p.ReadAloud, p.LargeText = st.ReadAloud && e.Profile.Access.ReadAloud, st.LargeText
	}
	for _, id := range a.Order {
		q := byID[id]
		sq := StudentQ{ID: q.ID, Type: q.Type, Text: q.Text, Marks: q.Marks, Image: q.Image, Starter: q.Starter}
		for _, i := range a.OptOrder[q.ID] {
			sq.Options = append(sq.Options, StudentOpt{I: i, Text: q.Options[i]})
		}
		for _, r := range q.Rubric {
			sq.Rubric = append(sq.Rubric, r.Text)
		}
		p.Questions = append(p.Questions, sq)
		p.TotalMarks += q.Marks
	}
	b, _ := json.Marshal(p)
	p.Hash = sign.SumHex(b)[:16]
	return p
}

func (s *Server) paperMedia(e *Exam) map[string]string {
	if e.media == nil {
		e.media = map[string]string{}
		for _, q := range e.Questions {
			if q.Image == "" {
				continue
			}
			if b, err := os.ReadFile(s.path("media", q.Image)); err == nil {
				e.media[q.Image] = base64.StdEncoding.EncodeToString(b)
			}
		}
	}
	return e.media
}

// StudentResult is what a student may see of their marks.
type StudentResult struct {
	Total     float64       `json:"total"`
	Max       float64       `json:"max"`
	Percent   float64       `json:"percent"`
	Unmarked  int           `json:"unmarked"`
	Questions []ResultScore `json:"questions"`
}

// ResultScore is one question's score.
type ResultScore struct {
	ID    string   `json:"id"`
	Score *float64 `json:"score"` // nil until marked
	Marks float64  `json:"marks"`
}

func (s *Server) studentResult(e *Exam, a *Attempt) *StudentResult {
	if a.State != "submitted" {
		return nil
	}
	switch e.Profile.Results {
	case "immediate":
	case "release":
		if !e.Released {
			return nil
		}
	default:
		return nil
	}
	rep := report.Build(e.Questions, []report.Input{s.reportInput(e, a)}, e.Profile.Marking.Negative, "none")
	st := rep.Students[0]
	out := &StudentResult{Total: st.Total, Max: st.Max, Percent: st.Percent, Unmarked: st.Unmarked}
	byID := map[string]model.Question{}
	for _, q := range e.Questions {
		byID[q.ID] = q
	}
	for _, id := range a.Order {
		rs := ResultScore{ID: id, Marks: byID[id].Marks}
		if v, ok := st.Scores[id]; ok {
			rs.Score = ptr(v)
		}
		out.Questions = append(out.Questions, rs)
	}
	return out
}

// ---------- The agent API ----------

// SyncMsg is what a lab PC sends, signed, every few seconds.
type SyncMsg struct {
	Device    string                  `json:"device"`
	Host      string                  `json:"host"`
	Version   string                  `json:"version"`
	Exam      string                  `json:"exam"`
	Roll      string                  `json:"roll"`
	Login     bool                    `json:"login"`
	Seq       int64                   `json:"seq"`
	At        time.Time               `json:"at"`
	Answers   map[string]model.Answer `json:"answers"`
	Events    []ClientEvent           `json:"events"`
	OfflineMs int64                   `json:"offline_ms"` // time the exam page ran while the server could not be reached
	Submit    bool                    `json:"submit"`
	Cancel    bool                    `json:"cancel,omitempty"` // the student took back a sign-in that waits
	Lockdown  map[string]string       `json:"lockdown"`
	PaperHash string                  `json:"paper_hash"`
}

// ClientEvent is an event the lab PC saw (focus lost, idle, paste blocked).
type ClientEvent struct {
	Seq    int64     `json:"seq"`
	At     time.Time `json:"at"`
	Kind   string    `json:"kind"`
	Detail string    `json:"detail,omitempty"`
}

// SyncReply is the server's answer.
type SyncReply struct {
	Phase       string                  `json:"phase"`
	Exam        string                  `json:"exam,omitempty"`
	ExamState   string                  `json:"exam_state,omitempty"`
	Title       model.Text              `json:"title,omitempty"`
	Seat        string                  `json:"seat,omitempty"`
	Roll        string                  `json:"roll,omitempty"`
	Reason      string                  `json:"reason,omitempty"`
	RemainingMs int64                   `json:"remaining_ms"`
	LimitMs     int64                   `json:"limit_ms"`
	Running     bool                    `json:"running"`
	BreakUntil  *time.Time              `json:"break_until,omitempty"`
	AckSeq      int64                   `json:"ack_seq"`
	AckEvent    int64                   `json:"ack_event"`
	Paper       *StudentPaper           `json:"paper,omitempty"`
	Answers     map[string]model.Answer `json:"answers,omitempty"` // the server's copy, for a student resuming elsewhere
	Results     *StudentResult          `json:"results,omitempty"`
	Lockdown    *model.Profile          `json:"lockdown,omitempty"` // the rules to enforce while the exam runs
	ServerTime  time.Time               `json:"server_time"`
}

var clientEventKinds = map[string]bool{"focus_lost": true, "focus_back": true, "idle": true, "active": true, "paste_blocked": true,
	"page_closed": true, "page_open": true, "offline": true, "online": true, "power_resume": true, "lockdown": true, "lockdown_failed": true,
	"usb_blocked": true, "language": true, "submit_click": true}

func (s *Server) agentSync(w http.ResponseWriter, r *http.Request) {
	var env sign.Envelope
	if err := readJSON(r, &env); err != nil {
		jsonErr(w, 400, "bad_request")
		return
	}
	var msg SyncMsg
	if _, err := sign.Open(env, &msg); err != nil || !model.ValidID(msg.Device) {
		jsonErr(w, 400, "bad_signature")
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.opt.Now()
	addr := clientAddr(r).String()

	// Devices are trusted on first use. A known device with a new key (a
	// reinstalled PC, or someone pretending) waits for the admin.
	d := s.cfg.Devices[msg.Device]
	switch {
	case d == nil:
		d = &Device{ID: msg.Device, Host: msg.Host, Key: env.Key, Addr: addr, Version: msg.Version, FirstSeen: now.UTC()}
		s.cfg.Devices[msg.Device] = d
		s.audit("pc:"+msg.Device, "device", "device.new", msg.Device, map[string]any{"host": msg.Host, "key": sign.Fingerprint(env.Key)})
		_ = s.saveConfig()
	case d.Key != env.Key:
		if d.PendingKey != env.Key {
			d.PendingKey = env.Key
			s.audit("pc:"+msg.Device, "device", "device.key_changed", msg.Device, map[string]any{"key": sign.Fingerprint(env.Key)})
			_ = s.saveConfig()
		}
		writeJSON(w, 403, map[string]any{"error": "key_changed", "phase": "refused", "reason": "key_changed", "server_time": now.UTC()})
		return
	}
	if d.Host != msg.Host || d.Addr != addr || d.Version != msg.Version {
		d.Host, d.Addr, d.Version = msg.Host, addr, msg.Version
		_ = s.saveConfig()
	}
	d.LastSeen = now.UTC()

	reply := SyncReply{Phase: "idle", ServerTime: now.UTC()}
	e, a := s.findExam(msg)
	if e == nil {
		writeJSON(w, 200, reply)
		return
	}
	reply.Exam, reply.ExamState, reply.Title = e.ID, e.State, e.Title
	seat := e.seatForDevice(msg.Device, msg.Host)
	if a != nil {
		seat = e.seat(a.Seat)
	}
	if seat != nil {
		reply.Seat = seat.ID
	}
	if e.State != ExamEnded {
		prof := e.Profile
		reply.Lockdown = &prof
	}

	if a == nil && msg.Cancel {
		if p := e.pendingOnDevice(msg.Device); p != nil {
			s.cancelPending(e, p, "pc:"+msg.Device)
		}
	}
	if a == nil {
		if p := e.pendingOnDevice(msg.Device); p != nil {
			reply.Phase, reply.Roll, reply.Reason = "pending", p.Roll, p.Pending.Reason
			if p.Pending.Seat != "" {
				reply.Seat = p.Pending.Seat
			}
			writeJSON(w, 200, reply)
			return
		}
		switch {
		case e.State == ExamEnded:
			reply.Phase = "ended"
		case seat == nil:
			reply.Phase = "not_in_plan"
		case msg.Login && model.ValidRoll(msg.Roll):
			a = s.admit(e, seat, msg, env.Key, now, &reply)
			if a == nil {
				writeJSON(w, 200, reply)
				return
			}
		default:
			reply.Phase = "login"
			writeJSON(w, 200, reply)
			return
		}
		if a == nil {
			writeJSON(w, 200, reply)
			return
		}
	}

	// A known attempt on this device.
	if a.Key != env.Key {
		reply.Phase, reply.Reason = "refused", "key_changed"
		writeJSON(w, 200, reply)
		return
	}
	changed := false
	if a.State == "answering" || a.State == "submitted" {
		if !a.Connected && a.State == "answering" {
			a.Connected = true
			s.event(a, "reconnect", "", "server", nil)
			changed = true
		}
		a.LastSeen = now
	}
	if msg.Seq > a.Seq && a.State == "answering" && (msg.Roll == "" || msg.Roll == a.Roll) {
		if ans, ok := s.cleanAnswers(e, msg.Answers); ok {
			a.Answers = ans
			a.Last = &Signed{Payload: env.Payload, Sig: env.Sig, Key: env.Key, Seq: msg.Seq, At: now.UTC()}
		}
		a.Seq = msg.Seq
		// Time the page ran while the server was out of reach counts, when the clock pauses on a disconnect.
		if msg.OfflineMs > 0 && e.Profile.OnDisconnect == "pause" && e.State == ExamRunning {
			credit := min(msg.OfflineMs, 6*3600*1000)
			a.UsedMs += credit
			s.event(a, "offline_time", time.Duration(credit*int64(time.Millisecond)).Round(time.Second).String(), "server", nil)
		}
		changed = true
	}
	for _, ev := range msg.Events {
		if ev.Seq <= a.EventSeq || !clientEventKinds[ev.Kind] {
			continue
		}
		at := ev.At.UTC()
		detail := ev.Detail
		if len(detail) > 200 {
			detail = detail[:200]
		}
		s.event(a, ev.Kind, detail, "pc", &at)
		a.EventSeq = ev.Seq
		changed = true
	}
	if msg.Lockdown != nil {
		a.Lockdown = msg.Lockdown
	}
	if msg.Submit && a.State == "answering" && msg.Seq >= a.Seq {
		s.submit(e, a, a.Last, "student", now)
		changed = true
	}
	if s.tickAttempt(e, a, now) {
		changed = true
	}
	if changed {
		s.saveAttempt(e, a)
	}
	s.fillReply(e, a, msg, &reply, now)
	writeJSON(w, 200, reply)
}

// findExam picks the exam for a lab PC: one where it already has an attempt,
// else the newest running or paused exam whose seat plan has it, else the
// newest ended one in the last day (so the PC shows the results and unlocks).
func (s *Server) findExam(msg SyncMsg) (*Exam, *Attempt) {
	var live, ended *Exam
	for _, e := range s.sortedExams() {
		if e.State == ExamReady {
			continue
		}
		if e.State != ExamEnded {
			if a := e.attemptOnDevice(msg.Device); a != nil {
				return e, a
			}
			if e.pendingOnDevice(msg.Device) != nil {
				return e, nil
			}
			if live == nil && e.seatForDevice(msg.Device, msg.Host) != nil {
				live = e
			}
			continue
		}
		if ended == nil && e.EndedAt != nil && s.opt.Now().Sub(*e.EndedAt) < 24*time.Hour {
			if e.attemptOnDevice(msg.Device) != nil || e.seatForDevice(msg.Device, msg.Host) != nil {
				ended = e
			}
		}
	}
	if live != nil {
		return live, nil
	}
	if ended != nil {
		return ended, ended.attemptOnDevice(msg.Device)
	}
	return nil, nil
}

// admit admits a roll number at a seat, or puts it in front of the
// invigilator.
func (s *Server) admit(e *Exam, seat *model.Seat, msg SyncMsg, key string, now time.Time, reply *SyncReply) *Attempt {
	reply.Roll = msg.Roll
	if other := e.attempts[msg.Roll]; other != nil {
		if other.State == "submitted" {
			reply.Phase, reply.Reason = "refused", "already_submitted"
			return nil
		}
		// The student is moving to this computer (theirs broke) or someone is
		// using their roll number: the invigilator decides.
		other.Pending = &Pending{Device: msg.Device, Key: key, Seat: seat.ID, Reason: "other_device", At: now.UTC()}
		s.event(other, "relogin_request", "seat "+seat.ID, "server", nil)
		s.saveAttempt(e, other)
		reply.Phase, reply.Reason = "pending", "other_device"
		return nil
	}
	reason := ""
	switch {
	case seat.Roll != "" && !strings.EqualFold(seat.Roll, msg.Roll):
		reason = "roll_mismatch"
	case e.tooLate(now):
		reason = "too_late"
	}
	a := s.newAttempt(e, msg.Roll, seat, msg.Device, key, now)
	for _, st := range e.SeatPlan.Seats {
		if strings.EqualFold(st.Roll, msg.Roll) && st.ID != seat.ID {
			reason = "roll_mismatch"
		}
	}
	if reason != "" {
		a.State = "pending"
		a.Pending = &Pending{Device: msg.Device, Key: key, Seat: seat.ID, Reason: reason, At: now.UTC()}
		s.event(a, "admission_request", reason, "server", nil)
		s.saveAttempt(e, a)
		reply.Phase, reply.Reason = "pending", reason
		return nil
	}
	s.saveAttempt(e, a)
	return a
}

func (s *Server) cleanAnswers(e *Exam, in map[string]model.Answer) (map[string]model.Answer, bool) {
	byID := map[string]model.Question{}
	for _, q := range e.Questions {
		byID[q.ID] = q
	}
	out := map[string]model.Answer{}
	for id, ans := range in {
		q, ok := byID[id]
		if !ok {
			continue
		}
		if len(ans.Text) > model.MaxAnswerBytes {
			return nil, false
		}
		if q.Type == model.MCQ {
			ans.Text = ""
			if ans.Choice != nil && (*ans.Choice < 0 || *ans.Choice >= len(q.Options)) {
				ans.Choice = nil
			}
		} else {
			ans.Choice = nil
		}
		out[id] = ans
	}
	return out, true
}

func (s *Server) fillReply(e *Exam, a *Attempt, msg SyncMsg, reply *SyncReply, now time.Time) {
	reply.Roll, reply.Seat = a.Roll, a.Seat
	reply.AckSeq, reply.AckEvent = a.Seq, a.EventSeq
	limit := e.limitMs(a)
	reply.LimitMs = limit
	reply.RemainingMs = max(0, limit-a.used(now))
	reply.Running = a.RunningSince != nil
	reply.BreakUntil = a.BreakUntil
	switch {
	case a.State == "submitted":
		reply.Phase = "submitted"
	case a.State == "pending":
		reply.Phase, reply.Reason = "pending", a.Pending.Reason
	case a.State == "absent" || e.State == ExamEnded:
		reply.Phase = "ended"
	case a.BreakUntil != nil:
		reply.Phase = "break"
	case e.State == ExamPaused || a.Paused:
		reply.Phase = "paused"
	default:
		reply.Phase = "answering"
	}
	if a.State == "answering" || a.State == "submitted" {
		p := s.studentPaper(e, a)
		if p.Hash != msg.PaperHash {
			p.Media = s.paperMedia(e)
			reply.Paper = &p
		}
		// A PC that lost its copy (a new computer after a re-login) gets the server's.
		if msg.Seq < a.Seq || msg.Roll != a.Roll {
			reply.Answers = a.Answers
		}
	}
	reply.Results = s.studentResult(e, a)
}

// cancelPending forgets a sign-in that waits for the invigilator, as the
// student asked ("not my roll number"). A sitting that already began on
// another computer keeps going there.
func (s *Server) cancelPending(e *Exam, a *Attempt, by string) {
	detail := map[string]any{"roll": a.Roll, "reason": a.Pending.Reason, "seat": a.Pending.Seat}
	if a.State == "pending" {
		delete(e.attempts, a.Roll)
		_ = os.Remove(filepath.Join(s.examDir(e.ID), "attempts", a.Roll+".json"))
	} else {
		a.Pending = nil
		s.saveAttempt(e, a)
	}
	s.audit(by, "", "seat.cancel", e.ID, detail)
}
