// Package server is the exam server that runs on the teacher's PC or the
// classroom hub. It serves the admin console, the invigilator's live view
// and the API the lab PCs' agents call. It is LAN-only: it refuses clients
// outside private address ranges and never connects to anything itself.
package server

import (
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"net/netip"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/roshanasingh4/khoj-os/exam/i18n"
	"github.com/roshanasingh4/khoj-os/exam/internal/model"
	"github.com/roshanasingh4/khoj-os/exam/internal/sign"
	"github.com/roshanasingh4/khoj-os/exam/internal/store"
)

// Roles.
const (
	RoleAdmin       = "admin"       // profiles, seat plans, accounts, devices, everything below
	RoleInvigilator = "invigilator" // question bank, papers, running exams, marking, reports
)

// User is a school admin or an invigilator (teacher).
type User struct {
	Name     string    `json:"name"`
	Display  string    `json:"display,omitempty"`
	Role     string    `json:"role"`
	Salt     string    `json:"salt"`
	Hash     string    `json:"hash"`
	Iter     int       `json:"iter"`
	Created  time.Time `json:"created"`
	Disabled bool      `json:"disabled,omitempty"`
}

// Device is a lab PC that has called the server.
type Device struct {
	ID         string    `json:"id"`
	Host       string    `json:"host"`
	Key        string    `json:"key"`
	PendingKey string    `json:"pending_key,omitempty"` // a different key, waiting for the admin
	OldKeys    []string  `json:"old_keys,omitempty"`    // keys replaced by the admin, to check earlier signatures
	Addr       string    `json:"addr"`
	Version    string    `json:"version,omitempty"`
	FirstSeen  time.Time `json:"first_seen"`
	LastSeen   time.Time `json:"last_seen"`
}

// Token is a read-only token for the dashboard summary. Only its hash is kept.
type Token struct {
	Name    string    `json:"name"`
	Scope   string    `json:"scope,omitempty"` // "" (the read-only summary) or "school" (the school dashboard's admin calls)
	Created time.Time `json:"created"`
	By      string    `json:"by"`
}

// Config is everything except the exams' attempts: config.json.
type Config struct {
	School    string                     `json:"school"`
	Users     map[string]*User           `json:"users"`
	Profiles  map[string]*model.Profile  `json:"profiles"`
	Bank      map[string]*model.Question `json:"bank"`
	Papers    map[string]*model.Paper    `json:"papers"`
	SeatPlans map[string]*model.SeatPlan `json:"seat_plans"`
	Devices   map[string]*Device         `json:"devices"`
	Tokens    map[string]*Token          `json:"tokens"` // sha256 hex -> token
	AuditHead string                     `json:"audit_head"`
	AuditN    int64                      `json:"audit_n"`
}

// Options configure the server.
type Options struct {
	State     string         // state folder
	WWW       string         // www/ folder (admin/ and student/)
	Shared    string         // the design system (/shared/)
	AdminFrom []netip.Prefix // addresses that may open the console
	Now       func() time.Time
	Log       *slog.Logger
}

// Server is the exam server.
type Server struct {
	opt   Options
	mu    sync.Mutex
	cfg   Config
	exams map[string]*Exam

	sessions map[string]*session
	fails    map[string][]time.Time // login failures by address
}

type session struct {
	User    string
	Expires time.Time
}

// New loads the state folder.
func New(opt Options) (*Server, error) {
	if opt.Now == nil {
		opt.Now = time.Now
	}
	if opt.Log == nil {
		opt.Log = slog.Default()
	}
	s := &Server{opt: opt, exams: map[string]*Exam{}, sessions: map[string]*session{}, fails: map[string][]time.Time{}}
	if err := os.MkdirAll(filepath.Join(opt.State, "exams"), 0o700); err != nil {
		return nil, err
	}
	if _, err := store.ReadJSON(s.path("config.json"), &s.cfg); err != nil {
		return nil, fmt.Errorf("config.json: %w", err)
	}
	c := &s.cfg
	if c.Users == nil {
		c.Users = map[string]*User{}
	}
	if c.Profiles == nil {
		c.Profiles = map[string]*model.Profile{}
		for _, p := range Presets() {
			p := p
			c.Profiles[p.ID] = &p
		}
	}
	if c.Bank == nil {
		c.Bank = map[string]*model.Question{}
	}
	if c.Papers == nil {
		c.Papers = map[string]*model.Paper{}
	}
	if c.SeatPlans == nil {
		c.SeatPlans = map[string]*model.SeatPlan{}
	}
	if c.Devices == nil {
		c.Devices = map[string]*Device{}
	}
	if c.Tokens == nil {
		c.Tokens = map[string]*Token{}
	}
	if err := s.loadExams(); err != nil {
		return nil, err
	}
	return s, s.saveConfig()
}

func (s *Server) path(p ...string) string {
	return filepath.Join(append([]string{s.opt.State}, p...)...)
}

func (s *Server) saveConfig() error { return store.WriteJSON(s.path("config.json"), &s.cfg) }

// Presets are the profiles a new server starts with.
func Presets() []model.Profile {
	board := model.DefaultProfile()
	board.ID, board.Name = "board-it-practical", model.Text{En: "Board IT practical", Hi: "बोर्ड आईटी प्रायोगिक"}
	board.Apps = []string{"khoj-coding", "libreoffice-calc", "libreoffice-writer"}
	board.Timing = model.Timing{DurationMinutes: 120, Start: "fixed", GraceMinutes: 15}
	board.Nav = model.Nav{Layout: "one", Back: true, Review: true}
	board.RoughPad = true
	board.Results = "release"

	unit := model.DefaultProfile()
	unit.ID, unit.Name = "unit-test-mcq", model.Text{En: "Unit test MCQ", Hi: "इकाई परीक्षा बहुविकल्पी"}
	unit.Timing = model.Timing{DurationMinutes: 30, Start: "flexible", GraceMinutes: 30}
	unit.Order = model.Order{ShuffleQuestions: true, ShuffleOptions: true}
	unit.Nav = model.Nav{Layout: "one", Back: false, Review: false}
	unit.Calculator = "basic"
	unit.Results = "immediate"
	unit.Marking.Negative = true

	open := model.DefaultProfile()
	open.ID, open.Name = "open-book-research", model.Text{En: "Open-book research", Hi: "खुली किताब शोध"}
	open.Apps = []string{"khoj-books", "khoj-wiki"}
	open.Internet = model.Internet{Mode: "allowlist", Sites: []string{"ncert.nic.in", "*.wikipedia.org"}}
	open.Devices.Clipboard = true
	open.Timing = model.Timing{DurationMinutes: 90, Start: "flexible", GraceMinutes: 20, Breaks: []model.Break{{AfterMinutes: 45, Minutes: 10}}}
	open.Nav = model.Nav{Layout: "all", Back: true, Review: true}
	open.OnDisconnect = "run"
	open.Calculator = "scientific"
	open.RoughPad = true
	out := []model.Profile{board, unit, open}
	for i := range out {
		_ = out[i].Validate()
	}
	return out
}

// ---------- Users and sessions ----------

const pwIter = 120000

func hashPassword(pw string, salt []byte, iter int) string {
	k, err := pbkdf2.Key(sha256.New, pw, salt, iter, 32)
	if err != nil {
		return ""
	}
	return base64.StdEncoding.EncodeToString(k)
}

// SetPassword sets a user's password hash.
func (u *User) SetPassword(pw string) {
	salt := make([]byte, 16)
	_, _ = rand.Read(salt)
	u.Salt = base64.StdEncoding.EncodeToString(salt)
	u.Iter = pwIter
	u.Hash = hashPassword(pw, salt, pwIter)
}

func (u *User) check(pw string) bool {
	salt, err := base64.StdEncoding.DecodeString(u.Salt)
	if err != nil || u.Iter < 1 {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(hashPassword(pw, salt, u.Iter)), []byte(u.Hash)) == 1
}

// AddUser adds an account from the command line (khoj-exam useradd).
func (s *Server) AddUser(name, role, pw string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := validUser(name, role, pw); err != nil {
		return err
	}
	u := &User{Name: name, Role: role, Created: s.opt.Now().UTC()}
	if old := s.cfg.Users[name]; old != nil {
		u.Created, u.Display = old.Created, old.Display
	}
	u.SetPassword(pw)
	s.cfg.Users[name] = u
	s.audit("command line", "root", "user.set", name, map[string]any{"role": role})
	return s.saveConfig()
}

func validUser(name, role, pw string) error {
	if !model.ValidID(name) || len(name) > 32 {
		return errors.New("bad_name")
	}
	if role != RoleAdmin && role != RoleInvigilator {
		return errors.New("bad_role")
	}
	if len(pw) < 8 || len(pw) > 128 {
		return errors.New("weak_password")
	}
	return nil
}

func newToken() string {
	b := make([]byte, 32)
	_, _ = rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}

const cookieName = "khoj_exam"

// who returns the signed-in user, or nil.
func (s *Server) who(r *http.Request) *User {
	c, err := r.Cookie(cookieName)
	if err != nil {
		return nil
	}
	sess := s.sessions[c.Value]
	if sess == nil || s.opt.Now().After(sess.Expires) {
		delete(s.sessions, c.Value)
		return nil
	}
	u := s.cfg.Users[sess.User]
	if u == nil || u.Disabled {
		return nil
	}
	sess.Expires = s.opt.Now().Add(12 * time.Hour)
	return u
}

// ---------- Audit log ----------

// AuditEntry is one line of audit.log. Each line carries the hash of the
// line before it, so a removed or changed line shows.
type AuditEntry struct {
	N      int64     `json:"n"`
	At     time.Time `json:"at"`
	User   string    `json:"user"`
	Role   string    `json:"role"`
	Action string    `json:"action"`
	Target string    `json:"target,omitempty"`
	Detail any       `json:"detail,omitempty"`
	Prev   string    `json:"prev"`
	Hash   string    `json:"hash,omitempty"`
}

func (s *Server) audit(user, role, action, target string, detail any) {
	s.cfg.AuditN++
	e := AuditEntry{N: s.cfg.AuditN, At: s.opt.Now().UTC(), User: user, Role: role, Action: action, Target: target, Detail: detail, Prev: s.cfg.AuditHead}
	b, _ := json.Marshal(e)
	e.Hash = sign.Chain(s.cfg.AuditHead, b)
	s.cfg.AuditHead = e.Hash
	line, _ := json.Marshal(e)
	if err := store.AppendLine(s.path("audit.log"), line); err != nil {
		s.opt.Log.Error("audit log", "err", err)
	}
}

func (s *Server) auditBy(u *User, action, target string, detail any) {
	s.audit(u.Name, u.Role, action, target, detail)
}

// ReadAudit returns the last n entries and whether the chain checks out.
func (s *Server) readAudit(n int) ([]AuditEntry, bool) {
	b, err := os.ReadFile(s.path("audit.log"))
	if err != nil {
		return []AuditEntry{}, true
	}
	var all []AuditEntry
	ok := true
	prev := ""
	for _, line := range strings.Split(strings.TrimSpace(string(b)), "\n") {
		if line == "" {
			continue
		}
		var e AuditEntry
		if json.Unmarshal([]byte(line), &e) != nil {
			ok = false
			continue
		}
		h := e.Hash
		e.Hash = ""
		raw, _ := json.Marshal(e)
		if e.Prev != prev || sign.Chain(prev, raw) != h {
			ok = false
		}
		e.Hash = h
		prev = h
		all = append(all, e)
	}
	if len(all) > n {
		all = all[len(all)-n:]
	}
	return all, ok
}

// ---------- HTTP ----------

// privateNets are the only client addresses the server answers.
var privateNets = []netip.Prefix{
	netip.MustParsePrefix("127.0.0.0/8"), netip.MustParsePrefix("10.0.0.0/8"),
	netip.MustParsePrefix("172.16.0.0/12"), netip.MustParsePrefix("192.168.0.0/16"),
	netip.MustParsePrefix("169.254.0.0/16"), netip.MustParsePrefix("100.64.0.0/10"),
	netip.MustParsePrefix("::1/128"), netip.MustParsePrefix("fc00::/7"), netip.MustParsePrefix("fe80::/10"),
}

func clientAddr(r *http.Request) netip.Addr {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return netip.Addr{}
	}
	a, err := netip.ParseAddr(host)
	if err != nil {
		return netip.Addr{}
	}
	return a.Unmap()
}

func inNets(a netip.Addr, nets []netip.Prefix) bool {
	for _, p := range nets {
		if p.Contains(a) {
			return true
		}
	}
	return false
}

// Handler returns the HTTP handler.
func (s *Server) Handler() http.Handler {
	m := http.NewServeMux()
	// Agent API (lab PCs).
	m.HandleFunc("POST /agent/v1/sync", s.agentSync)
	// Dashboard summary (read-only, token).
	m.HandleFunc("GET /api/summary/v1", s.summary)
	// The school dashboard (token with the "school" scope).
	s.schoolRoutes(m)

	// Console.
	admin := http.NewServeMux()
	admin.HandleFunc("GET /api/v1/session", s.getSession)
	admin.HandleFunc("POST /api/v1/setup", s.setup)
	admin.HandleFunc("POST /api/v1/login", s.login)
	admin.HandleFunc("POST /api/v1/logout", s.logout)
	// The shared runtime asks for policyd's state on every screen; the console has no policyd.
	admin.HandleFunc("GET /api/policyd/v1/state", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, map[string]any{"onboarded": true, "now_allowed": true})
	})
	admin.HandleFunc("GET /classroom/hook.js", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		_, _ = w.Write([]byte("// The exam console has no classroom tools.\n"))
	})
	s.routes(admin)
	admin.Handle("GET /shared/", http.StripPrefix("/shared/", static(s.opt.Shared)))
	admin.Handle("GET /i18n/", http.StripPrefix("/i18n/", i18n.Handler()))
	admin.Handle("GET /admin/", http.StripPrefix("/admin/", static(filepath.Join(s.opt.WWW, "admin"))))
	admin.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, filepath.Join(s.opt.WWW, "admin", "index.html"))
	})
	adminH := http.Handler(admin)
	m.Handle("/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !inNets(clientAddr(r), s.opt.AdminFrom) {
			jsonErr(w, http.StatusForbidden, "console_not_here")
			return
		}
		adminH.ServeHTTP(w, r)
	}))
	return s.guard(m)
}

// guard applies the LAN-only rule, security headers and same-origin writes.
func (s *Server) guard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !inNets(clientAddr(r), privateNets) {
			http.Error(w, "LAN only", http.StatusForbidden)
			return
		}
		h := w.Header()
		h.Set("Content-Security-Policy", "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data: blob:; connect-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'self'")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Cross-Origin-Opener-Policy", "same-origin")
		h.Set("Cross-Origin-Resource-Policy", "same-origin")
		h.Set("Cache-Control", "no-store")
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			if o := r.Header.Get("Origin"); o != "" && o != "http://"+r.Host {
				jsonErr(w, http.StatusForbidden, "forbidden_origin")
				return
			}
			ct := r.Header.Get("Content-Type")
			if !strings.HasPrefix(ct, "application/json") && !strings.HasPrefix(ct, "text/") && ct != "application/octet-stream" {
				jsonErr(w, http.StatusUnsupportedMediaType, "content_type")
				return
			}
			r.Body = http.MaxBytesReader(w, r.Body, 12<<20)
		}
		next.ServeHTTP(w, r)
	})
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

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func jsonErr(w http.ResponseWriter, code int, e string, extra ...any) {
	m := map[string]any{"error": e}
	for i := 0; i+1 < len(extra); i += 2 {
		m[fmt.Sprint(extra[i])] = extra[i+1]
	}
	writeJSON(w, code, m)
}

func readJSON(r *http.Request, v any) error {
	d := json.NewDecoder(r.Body)
	return d.Decode(v)
}

// authed wraps a console handler: the user must be signed in, with one of
// the roles.
func (s *Server) authed(roles string, fn func(http.ResponseWriter, *http.Request, *User)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		defer s.mu.Unlock()
		u := s.who(r)
		if u == nil {
			jsonErr(w, http.StatusUnauthorized, "signed_out")
			return
		}
		if !strings.Contains(roles, u.Role) {
			jsonErr(w, http.StatusForbidden, "role")
			return
		}
		fn(w, r, u)
	}
}

func (s *Server) getSession(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := map[string]any{"setup_needed": len(s.cfg.Users) == 0, "school": s.cfg.School, "user": nil}
	if u := s.who(r); u != nil {
		out["user"] = map[string]any{"name": u.Name, "display": u.Display, "role": u.Role}
	}
	writeJSON(w, 200, out)
}

// setup makes the first school admin. Only from the computer itself.
func (s *Server) setup(w http.ResponseWriter, r *http.Request) {
	var in struct{ Name, Password, School string }
	if err := readJSON(r, &in); err != nil {
		jsonErr(w, 400, "bad_request")
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.cfg.Users) > 0 {
		jsonErr(w, 409, "already_set_up")
		return
	}
	if !clientAddr(r).IsLoopback() {
		jsonErr(w, 403, "setup_on_this_computer")
		return
	}
	if err := validUser(in.Name, RoleAdmin, in.Password); err != nil {
		jsonErr(w, 400, err.Error())
		return
	}
	u := &User{Name: in.Name, Role: RoleAdmin, Created: s.opt.Now().UTC()}
	u.SetPassword(in.Password)
	s.cfg.Users[u.Name] = u
	s.cfg.School = strings.TrimSpace(in.School)
	s.auditBy(u, "setup", u.Name, nil)
	if err := s.saveConfig(); err != nil {
		jsonErr(w, 500, "save_failed")
		return
	}
	s.startSession(w, u)
	writeJSON(w, 200, map[string]any{"ok": true})
}

func (s *Server) startSession(w http.ResponseWriter, u *User) {
	tok := newToken()
	s.sessions[tok] = &session{User: u.Name, Expires: s.opt.Now().Add(12 * time.Hour)}
	http.SetCookie(w, &http.Cookie{Name: cookieName, Value: tok, Path: "/", HttpOnly: true, SameSite: http.SameSiteStrictMode})
}

func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	var in struct{ Name, Password string }
	if err := readJSON(r, &in); err != nil {
		jsonErr(w, 400, "bad_request")
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	addr := clientAddr(r).String()
	now := s.opt.Now()
	recent := s.fails[addr][:0]
	for _, t := range s.fails[addr] {
		if now.Sub(t) < 5*time.Minute {
			recent = append(recent, t)
		}
	}
	s.fails[addr] = recent
	if len(recent) >= 8 {
		w.Header().Set("Retry-After", "300")
		jsonErr(w, 429, "rate_limited", "retry_after", 300)
		return
	}
	u := s.cfg.Users[in.Name]
	if u == nil || u.Disabled || !u.check(in.Password) {
		s.fails[addr] = append(s.fails[addr], now)
		s.audit(in.Name, "", "login.failed", addr, nil)
		jsonErr(w, 403, "wrong_password")
		return
	}
	s.startSession(w, u)
	s.auditBy(u, "login", addr, nil)
	_ = s.saveConfig()
	writeJSON(w, 200, map[string]any{"name": u.Name, "role": u.Role})
}

func (s *Server) logout(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if c, err := r.Cookie(cookieName); err == nil {
		delete(s.sessions, c.Value)
	}
	http.SetCookie(w, &http.Cookie{Name: cookieName, Value: "", Path: "/", MaxAge: -1, HttpOnly: true, SameSite: http.SameSiteStrictMode})
	writeJSON(w, 200, map[string]any{"ok": true})
}

// summary is the read-only exam summary for the dashboard: no names, no roll
// numbers, no answers.
func (s *Server) summary(w http.ResponseWriter, r *http.Request) {
	tok, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	s.mu.Lock()
	defer s.mu.Unlock()
	sum := sha256.Sum256([]byte(tok))
	if !ok || s.cfg.Tokens[hex.EncodeToString(sum[:])] == nil {
		jsonErr(w, 401, "unauthorized")
		return
	}
	type ex struct {
		ID        string         `json:"id"`
		Title     model.Text     `json:"title"`
		State     string         `json:"state"`
		Profile   model.Text     `json:"profile"`
		StartedAt *time.Time     `json:"started_at"`
		EndedAt   *time.Time     `json:"ended_at"`
		Seats     int            `json:"seats"`
		Counts    map[string]int `json:"counts"`
		MeanPct   *float64       `json:"mean_percent"`
		Unmarked  int            `json:"unmarked"`
	}
	out := []ex{}
	for _, e := range s.sortedExams() {
		x := ex{ID: e.ID, Title: e.Title, State: e.State, Profile: e.Profile.Name, StartedAt: e.StartedAt, EndedAt: e.EndedAt,
			Seats: len(e.SeatPlan.Seats), Counts: map[string]int{}}
		for _, st := range s.seatViews(e) {
			x.Counts[st.Status]++
		}
		if e.State == "ended" {
			rep := s.buildReport(e, "none")
			if rep.Class.Sat > 0 {
				m := rep.Class.Mean
				x.MeanPct = &m
			}
			x.Unmarked = rep.Class.Unmarked
		}
		out = append(out, x)
	}
	writeJSON(w, 200, map[string]any{"school": s.cfg.School, "generated_at": s.opt.Now().UTC(), "exams": out})
}

func (s *Server) sortedExams() []*Exam {
	out := make([]*Exam, 0, len(s.exams))
	for _, e := range s.exams {
		out = append(out, e)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.After(out[j].CreatedAt) })
	return out
}
