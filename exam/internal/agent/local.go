package agent

import (
	"cmp"
	"encoding/json"
	"html"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"github.com/roshanasingh4/khoj-os/exam/i18n"
	"github.com/roshanasingh4/khoj-os/exam/internal/lockdown"
	"github.com/roshanasingh4/khoj-os/exam/internal/model"
	"github.com/roshanasingh4/khoj-os/exam/internal/server"
)

// Handler serves the exam page and its API on 127.0.0.1:8760. Only the
// student's browser on this PC talks to it.
func (a *Agent) Handler() http.Handler {
	m := http.NewServeMux()
	m.HandleFunc("GET /api/v1/state", a.getState)
	m.HandleFunc("POST /api/v1/login", a.postLogin)
	m.HandleFunc("POST /api/v1/login/cancel", a.postCancel)
	m.HandleFunc("PUT /api/v1/answer", a.putAnswer)
	m.HandleFunc("POST /api/v1/nav", a.postNav)
	m.HandleFunc("POST /api/v1/event", a.postEvent)
	m.HandleFunc("POST /api/v1/submit", a.postSubmit)
	m.HandleFunc("GET /media/{name}", func(w http.ResponseWriter, r *http.Request) {
		name := r.PathValue("name")
		if !model.ValidMedia(name) {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Cache-Control", "max-age=86400")
		http.ServeFile(w, r, filepath.Join(a.opt.State, "media", name))
	})
	// The shared runtime asks policyd for the computer's state; in an exam the
	// page doesn't need it, so it gets an answer that changes nothing.
	m.HandleFunc("GET /api/policyd/v1/state", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, map[string]any{"onboarded": true, "now_allowed": true, "exam": true})
	})
	m.HandleFunc("GET /api/system/notifications", a.notices)
	m.Handle("GET /shared/", http.StripPrefix("/shared/", static(a.opt.Shared)))
	m.Handle("GET /i18n/", http.StripPrefix("/i18n/", i18n.Handler()))
	// The shared runtime loads the classroom tools' hook on every page; classroom tools stay out of exams.
	m.HandleFunc("GET /classroom/hook.js", emptyScript)
	m.Handle("GET /student/", http.StripPrefix("/student/", static(filepath.Join(a.opt.WWW, "student"))))
	m.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, filepath.Join(a.opt.WWW, "student", "index.html"))
	})
	return a.guard(m)
}

func static(dir string) http.Handler {
	fs := http.FileServer(http.Dir(dir))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/") || strings.Contains(r.URL.Path, "/.") {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Cache-Control", "no-cache")
		fs.ServeHTTP(w, r)
	})
}

// guard: loopback Host only, same-origin JSON writes, and the khoj-web
// security headers.
func (a *Agent) guard(next http.Handler) http.Handler {
	origin := map[string]bool{}
	for _, h := range []string{"127.0.0.1", "localhost"} {
		origin["http://"+h+":8760"] = true
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !origin["http://"+r.Host] {
			// The lockdown sends the student's other web traffic here: say calmly that the site is closed.
			a.mu.Lock()
			l := a.pageLang
			a.mu.Unlock()
			closedPage(w, l)
			return
		}
		h := w.Header()
		h.Set("Content-Security-Policy", "default-src 'self'; script-src 'self' 'wasm-unsafe-eval'; style-src 'self' 'unsafe-inline'; img-src 'self' data: blob:; connect-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
		h.Set("Cross-Origin-Opener-Policy", "same-origin")
		h.Set("Cross-Origin-Embedder-Policy", "require-corp")
		h.Set("Cross-Origin-Resource-Policy", "same-origin")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			if o := r.Header.Get("Origin"); o != "" && !origin[o] {
				writeJSON(w, 403, map[string]string{"error": "forbidden_origin"})
				return
			}
			if !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
				writeJSON(w, 415, map[string]string{"error": "content_type"})
				return
			}
			r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
		}
		next.ServeHTTP(w, r)
	})
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

// View is what the exam page polls every second.
type View struct {
	Phase       string                  `json:"phase"`
	Reason      string                  `json:"reason,omitempty"`
	Online      bool                    `json:"online"`
	Exam        string                  `json:"exam,omitempty"`
	Title       model.Text              `json:"title"`
	Seat        string                  `json:"seat,omitempty"`
	Roll        string                  `json:"roll,omitempty"`
	LoginRoll   string                  `json:"login_roll,omitempty"`
	Host        string                  `json:"host"`
	RemainingMs int64                   `json:"remaining_ms"`
	LimitMs     int64                   `json:"limit_ms"`
	Running     bool                    `json:"running"`
	BreakUntil  *time.Time              `json:"break_until,omitempty"`
	Paper       *server.StudentPaper    `json:"paper,omitempty"` // only when the page's copy is out of date
	PaperHash   string                  `json:"paper_hash,omitempty"`
	Answers     map[string]model.Answer `json:"answers,omitempty"`
	LockedUpTo  int                     `json:"locked_up_to"`
	Submitted   bool                    `json:"submitted"`
	Unsent      bool                    `json:"unsent"` // answers saved here, not yet on the server
	Results     *server.StudentResult   `json:"results,omitempty"`
	SavedAt     time.Time               `json:"saved_at"`
	Lockdown    map[string]string       `json:"lockdown,omitempty"`
	Profile     *model.Profile          `json:"profile,omitempty"`
}

func (a *Agent) view(have string) View {
	a.pageSeen = time.Now()
	l := &a.l
	v := View{Phase: l.Phase, Reason: l.Reason, Online: a.online, Exam: l.Exam, Title: l.Title, Seat: l.Seat, Roll: l.Roll,
		LoginRoll: cmp.Or(l.LoginRoll, l.AskedRoll), Host: a.opt.Host, RemainingMs: a.remaining(), LimitMs: l.LimitMs, Running: l.Running,
		BreakUntil: l.BreakUntil, LockedUpTo: l.LockedUpTo, Submitted: l.Submit, Unsent: a.l.Dirty || l.AckSeq < l.Seq,
		Results: l.Results, SavedAt: l.SyncedAt, Lockdown: a.lockState, Profile: l.Profile}
	if l.Unlocked == l.Exam && l.Exam != "" {
		v.Lockdown = map[string]string{"unlocked": "yes"}
	}
	if l.Paper != nil {
		v.PaperHash = l.Paper.Hash
		if have != l.Paper.Hash {
			v.Paper = l.Paper
		}
		v.Answers = l.Answers
	}
	if l.Submit && v.Phase == "answering" {
		v.Phase = "submitting"
	}
	return v
}

func (a *Agent) getState(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if l := r.URL.Query().Get("lang"); i18n.Has(l) {
		a.pageLang = l
	}
	writeJSON(w, 200, a.view(r.URL.Query().Get("have")))
}

func (a *Agent) postLogin(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Roll string `json:"roll"`
	}
	if json.NewDecoder(r.Body).Decode(&in) != nil {
		writeJSON(w, 400, map[string]string{"error": "bad_request"})
		return
	}
	roll := strings.ToUpper(strings.TrimSpace(in.Roll))
	if !model.ValidRoll(roll) {
		writeJSON(w, 400, map[string]string{"error": "bad_roll"})
		return
	}
	a.mu.Lock()
	if a.l.Phase != "login" && a.l.Phase != "refused" {
		a.mu.Unlock()
		writeJSON(w, 409, map[string]string{"error": "not_now"})
		return
	}
	a.l.LoginRoll = roll
	a.save()
	a.mu.Unlock()
	a.poke()
	writeJSON(w, 202, map[string]string{"state": "checking"})
}

// postCancel takes back a sign-in that waits for the invigilator (a mistyped
// roll number), so the student can type it again.
func (a *Agent) postCancel(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	if a.l.Phase != "pending" || a.l.Roll != "" {
		a.mu.Unlock()
		writeJSON(w, 409, map[string]string{"error": "not_now"})
		return
	}
	a.l.Cancel, a.l.LoginRoll, a.l.AskedRoll, a.l.Phase, a.l.Reason = true, "", "", "login", ""
	a.save()
	a.mu.Unlock()
	a.poke()
	writeJSON(w, 200, map[string]string{"state": "login"})
}

// putAnswer saves one answer to disk before replying, so it survives a
// power cut the moment the student sees it saved.
func (a *Agent) putAnswer(w http.ResponseWriter, r *http.Request) {
	var in struct {
		QID    string       `json:"qid"`
		Index  int          `json:"index"`
		Answer model.Answer `json:"answer"`
	}
	if json.NewDecoder(r.Body).Decode(&in) != nil || len(in.Answer.Text) > model.MaxAnswerBytes {
		writeJSON(w, 400, map[string]string{"error": "bad_request"})
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.l.Phase != "answering" || a.l.Submit || a.l.Paper == nil {
		writeJSON(w, 409, map[string]string{"error": "not_answering"})
		return
	}
	idx := -1
	var q *server.StudentQ
	for i := range a.l.Paper.Questions {
		if a.l.Paper.Questions[i].ID == in.QID {
			idx, q = i, &a.l.Paper.Questions[i]
		}
	}
	if q == nil {
		writeJSON(w, 404, map[string]string{"error": "no_question"})
		return
	}
	if p := a.l.Paper.Profile; p.Nav.Layout == "one" && !p.Nav.Back && idx < a.l.LockedUpTo {
		writeJSON(w, 409, map[string]string{"error": "locked"})
		return
	}
	if q.Type == model.MCQ {
		in.Answer.Text = ""
		if c := in.Answer.Choice; c != nil {
			ok := false
			for _, o := range q.Options {
				ok = ok || o.I == *c
			}
			if !ok {
				in.Answer.Choice = nil
			}
		}
	} else {
		in.Answer.Choice = nil
	}
	a.l.Answers[q.ID] = in.Answer
	a.l.Dirty = true
	a.save()
	writeJSON(w, 200, map[string]any{"saved": true})
}

// postNav records moving forward when the profile allows no going back.
func (a *Agent) postNav(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Index int `json:"index"`
	}
	if json.NewDecoder(r.Body).Decode(&in) != nil {
		writeJSON(w, 400, map[string]string{"error": "bad_request"})
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.l.Paper != nil && in.Index > a.l.LockedUpTo && in.Index <= len(a.l.Paper.Questions) {
		if p := a.l.Paper.Profile; p.Nav.Layout == "one" && !p.Nav.Back {
			a.l.LockedUpTo = in.Index
			a.save()
		}
	}
	writeJSON(w, 200, map[string]any{"locked_up_to": a.l.LockedUpTo})
}

var pageEvents = map[string]string{"focus_lost": "focus", "focus_back": "focus", "idle": "idle", "active": "idle",
	"paste_blocked": "", "page_open": "", "language": "", "submit_click": ""}

func (a *Agent) postEvent(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Kind   string `json:"kind"`
		Detail string `json:"detail"`
	}
	if json.NewDecoder(r.Body).Decode(&in) != nil {
		writeJSON(w, 400, map[string]string{"error": "bad_request"})
		return
	}
	need, ok := pageEvents[in.Kind]
	if !ok || len(in.Detail) > 200 {
		writeJSON(w, 400, map[string]string{"error": "bad_event"})
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.l.Exam == "" || a.l.Paper == nil {
		writeJSON(w, 202, map[string]any{"logged": false})
		return
	}
	p := a.l.Paper.Profile.Proctor
	if (need == "focus" && !p.FocusLoss) || (need == "idle" && !p.Idle) {
		writeJSON(w, 202, map[string]any{"logged": false})
		return
	}
	a.addEvent(in.Kind, in.Detail)
	a.save()
	writeJSON(w, 202, map[string]any{"logged": true})
}

func (a *Agent) postSubmit(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	if a.l.Phase != "answering" {
		a.mu.Unlock()
		writeJSON(w, 409, map[string]string{"error": "not_answering"})
		return
	}
	a.l.Submit = true
	a.l.Dirty = true
	a.addEvent("submit_click", "")
	a.save()
	a.mu.Unlock()
	a.poke()
	writeJSON(w, 202, map[string]string{"state": "submitting"})
}

// ExamPort is re-exported for main.
const ExamPort = lockdown.ExamPort

func emptyScript(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
	_, _ = w.Write([]byte("// No classroom tools during exams.\n"))
}

// closedPage is what the student sees for any other site during the exam.
// It stands alone (inline style, system Noto fonts), because it shows under
// the other site's name.
func closedPage(w http.ResponseWriter, lang string) {
	h := w.Header()
	h.Set("Content-Type", "text/html; charset=utf-8")
	h.Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; base-uri 'none'; form-action 'none'")
	h.Set("Cache-Control", "no-store")
	h.Set("X-Khoj-Exam", "closed")
	w.WriteHeader(http.StatusForbidden)
	_, _ = w.Write([]byte(closedHTML(lang)))
}

// closedHTML says it in the exam page's language and in English (in English and Hindi when the page is in
// English), so a student who reads either one understands.
func closedHTML(lang string) string {
	second := "en"
	if lang == "" || lang == "en" {
		lang, second = "en", "hi"
	}
	in := func(l, key string) string { return html.EscapeString(i18n.T(l, key)) }
	block := func(l string) string {
		return `<section lang="` + l + `"><h1>` + in(l, "closed.title") + `</h1><p>` + in(l, "closed.body") + `</p></section>`
	}
	return `<!DOCTYPE html>
<html lang="` + lang + `"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1">
<title>` + in(lang, "closed.title") + `</title>
<style>
html { background: #eef1f8; color: #1a2233; font: 400 1.125rem/1.6 "Noto Sans", "Noto Sans Devanagari", "Noto Sans Tamil",
  "Noto Sans Telugu", "Noto Sans Bengali", "Noto Sans Gujarati", "Noto Sans Kannada", sans-serif; }
body { margin: 0; min-height: 100vh; display: grid; place-items: center; padding: 1.5rem; box-sizing: border-box; }
main { background: #fff; border-radius: 12px; padding: 2.5rem; max-width: 34rem; box-shadow: 0 1px 2px rgba(26,34,51,.08); }
h1 { font-size: 1.75rem; line-height: 1.3; margin: 0 0 .5rem; }
p { margin: 0 0 1rem; color: #414b5e; }
section + section { margin-top: 1.75rem; padding-top: 1.5rem; border-top: 1px solid #dde2ec; }
a { display: inline-flex; align-items: center; min-height: 2.75rem; padding: 0 1.25rem; border-radius: 8px; background: #1546a0;
  color: #fff; font-weight: 700; text-decoration: none; }
a:focus-visible { outline: 3px solid #1a2233; outline-offset: 2px; }
</style></head>
<body><main>
` + block(lang) + `
` + block(second) + `
<p><a href="http://127.0.0.1:8760/">` + in(lang, "closed.back") + ` / <span lang="` + second + `">` + in(second, "closed.back") + `</span></a></p>
</main></body></html>
`
}
