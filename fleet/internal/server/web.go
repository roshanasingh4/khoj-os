// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package server

import (
	"bytes"
	"context"
	"embed"
	"errors"
	"fmt"
	"html/template"
	"io"
	"log"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/roshanasingh4/khoj-os/fleet/internal/i18n"
	"github.com/roshanasingh4/khoj-os/fleet/internal/pdf"
	"github.com/roshanasingh4/khoj-os/fleet/internal/qrseq"
	"github.com/roshanasingh4/khoj-os/fleet/internal/record"
	"github.com/roshanasingh4/khoj-os/fleet/internal/status"
	"github.com/roshanasingh4/khoj-os/fleet/internal/webassets"
)

//go:embed templates/*.html
var templateFS embed.FS

// Server is the web app.
type Server struct {
	Store        *Store
	Loc          *time.Location
	Name         string // shown in the header, such as "Sitapur district"
	Version      string
	SecureCookie bool
	Log          *log.Logger
	APIToken     string // for school/'s calls; "" turns the API off
	PublicURL    string // the address hubs upload to, for join codes; default: this request's host

	tmpl    map[string]*template.Template
	assets  map[string]string // file -> file?v=hash
	login   *limiter
	uploads *limiter

	cacheMu sync.Mutex
	cache   map[string]cached
	gen     int
}

// New prepares the server.
func New(store *Store, loc *time.Location, name, version string) (*Server, error) {
	s := &Server{Store: store, Loc: loc, Name: name, Version: version, login: newLimiter(10, 15*time.Minute),
		uploads: newLimiter(120, time.Hour), cache: map[string]cached{}, assets: map[string]string{}}
	s.assets = webassets.Paths("/static/")
	if err := s.parseTemplates(); err != nil {
		return nil, err
	}
	return s, nil
}

func (s *Server) logf(format string, args ...any) {
	if s.Log != nil {
		s.Log.Printf(format, args...)
	}
}

// Today is today's date where the schools are.
func (s *Server) Today() string { return s.Store.Now().In(s.Loc).Format("2006-01-02") }

func (s *Server) invalidate() {
	s.cacheMu.Lock()
	s.gen++
	s.cacheMu.Unlock()
}

// Handler returns all routes.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.Handle("GET /static/", webassets.Handler("/static/"))
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, "ok\n") })
	mux.HandleFunc("GET /lang/{lang}", s.setPref("kf_lang", []string{"en", "hi"}))
	mux.HandleFunc("GET /theme/{lang}", s.setPref("kf_theme", []string{"system", "light", "dark"}))
	mux.HandleFunc("GET /login", s.loginPage)
	mux.HandleFunc("POST /login", s.loginPost)
	mux.HandleFunc("POST /logout", s.auth(s.logout))
	mux.HandleFunc("GET /verification", s.page("verification", "verify.title", nil))
	mux.HandleFunc("GET /{$}", s.auth(s.overview))
	mux.HandleFunc("GET /schools/new", s.auth(s.newSchoolPage))
	mux.HandleFunc("POST /schools", s.auth(s.newSchoolPost))
	mux.HandleFunc("POST /schools/{code}/join", s.auth(s.joinPost))
	mux.HandleFunc("GET /schools/{code}", s.auth(s.school))
	mux.HandleFunc("GET /schools/{code}/pcs/{id}", s.auth(s.pc))
	mux.HandleFunc("GET /schools/{code}/days.csv", s.auth(s.schoolCSV))
	mux.HandleFunc("GET /schools/{code}/report.pdf", s.auth(s.schoolPDF))
	mux.HandleFunc("GET /schools/{code}/records.khojfleet", s.auth(s.schoolBundle))
	mux.HandleFunc("GET /export/schools.csv", s.auth(s.schoolsCSV))
	mux.HandleFunc("GET /export/days.csv", s.auth(s.daysCSV))
	mux.HandleFunc("GET /export/report.pdf", s.auth(s.districtPDF))
	mux.HandleFunc("GET /import", s.auth(s.importPage))
	mux.HandleFunc("POST /import", s.auth(s.importPost))
	mux.HandleFunc("POST /api/v1/bundles", s.apiUpload)
	mux.HandleFunc("GET /api/fleet/v1/devices", s.apiAuth(s.apiDevices))
	mux.HandleFunc("GET /api/fleet/v1/reports/verified.pdf", s.apiAuth(s.apiReport(true)))
	mux.HandleFunc("GET /api/fleet/v1/reports/verified.json", s.apiAuth(s.apiReport(false)))
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) { s.fail(w, r, http.StatusNotFound, "error.notfound") })
	return s.headers(mux)
}

func (s *Server) headers(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Content-Security-Policy", "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; "+
			"img-src 'self' data: blob:; connect-src 'self'; frame-ancestors 'none'; form-action 'self'; base-uri 'none'; object-src 'none'")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "same-origin")
		h.Set("Cross-Origin-Opener-Policy", "same-origin")
		h.Set("Permissions-Policy", "camera=(self), microphone=(), geolocation=()")
		if s.SecureCookie {
			h.Set("Strict-Transport-Security", "max-age=31536000")
		}
		next.ServeHTTP(w, r)
	})
}

// ---------- Per-request context ----------

type ctxKey struct{}

// View is what every template gets.
type View struct {
	Lang, Theme, Path string
	Title             string
	ServerName        string
	Version           string
	Session           *Session
	Nav               string
	Today             string
	Data              any
	Error             string
	Query             url.Values
}

// T translates.
func (v *View) T(key string, args ...any) string { return i18n.T(v.Lang, key, args...) }

func (s *Server) view(r *http.Request, nav, title string, data any) *View {
	v := &View{Lang: "en", Path: r.URL.Path, Title: title, ServerName: s.Name, Version: s.Version, Nav: nav, Data: data,
		Today: s.Today(), Query: r.URL.Query()}
	if c, err := r.Cookie("kf_lang"); err == nil && c.Value == "hi" {
		v.Lang = "hi"
	}
	if c, err := r.Cookie("kf_theme"); err == nil && (c.Value == "light" || c.Value == "dark") {
		v.Theme = c.Value
	}
	if se, ok := r.Context().Value(ctxKey{}).(*Session); ok {
		v.Session = se
	}
	if r.URL.RawQuery != "" {
		v.Path += "?" + r.URL.RawQuery
	}
	return v
}

func safeNext(n string) string {
	if n == "" || !strings.HasPrefix(n, "/") || strings.HasPrefix(n, "//") || strings.ContainsAny(n, "\\\r\n") {
		return "/"
	}
	return n
}

func (s *Server) setPref(name string, allowed []string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		v := r.PathValue("lang")
		ok := false
		for _, a := range allowed {
			ok = ok || a == v
		}
		if ok {
			http.SetCookie(w, &http.Cookie{Name: name, Value: v, Path: "/", MaxAge: 365 * 24 * 3600, HttpOnly: true,
				SameSite: http.SameSiteLaxMode, Secure: s.SecureCookie})
		}
		http.Redirect(w, r, safeNext(r.URL.Query().Get("next")), http.StatusSeeOther)
	}
}

func (s *Server) auth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		c, _ := r.Cookie("kf_session")
		var id string
		if c != nil {
			id = c.Value
		}
		se, err := s.Store.Session(r.Context(), id)
		if err != nil {
			s.fail(w, r, http.StatusInternalServerError, "error.title")
			return
		}
		if se == nil {
			http.Redirect(w, r, "/login?next="+url.QueryEscape(r.URL.RequestURI()), http.StatusSeeOther)
			return
		}
		if r.Method == http.MethodPost {
			tok := r.Header.Get("X-CSRF-Token")
			if tok == "" {
				_ = r.ParseMultipartForm(32 << 20)
				tok = r.FormValue("csrf")
			}
			if tok != se.CSRF {
				s.fail(w, r, http.StatusForbidden, "error.forbidden")
				return
			}
		}
		next(w, r.WithContext(context.WithValue(r.Context(), ctxKey{}, se)))
	}
}

func clientIP(r *http.Request) string {
	h, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return h
}

// ---------- Rendering ----------

func (s *Server) render(w http.ResponseWriter, code int, name string, v *View) {
	t := s.tmpl[name]
	var buf bytes.Buffer
	if err := t.ExecuteTemplate(&buf, "layout", v); err != nil {
		s.logf("template %s: %v", name, err)
		http.Error(w, "template error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(code)
	_, _ = w.Write(buf.Bytes())
}

func (s *Server) fail(w http.ResponseWriter, r *http.Request, code int, msg string) {
	v := s.view(r, "", "error.title", nil)
	v.Error = msg
	s.render(w, code, "error", v)
}

func (s *Server) page(name, title string, data any) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Signed in or not, the page is the same; the header shows the session.
		if c, err := r.Cookie("kf_session"); err == nil {
			if se, _ := s.Store.Session(r.Context(), c.Value); se != nil {
				r = r.WithContext(context.WithValue(r.Context(), ctxKey{}, se))
			}
		}
		s.render(w, http.StatusOK, name, s.view(r, name, title, data))
	}
}

// ---------- Pages ----------

func (s *Server) loginPage(w http.ResponseWriter, r *http.Request) {
	s.render(w, http.StatusOK, "login", s.view(r, "", "login.title", nil))
}

func (s *Server) loginPost(w http.ResponseWriter, r *http.Request) {
	v := s.view(r, "", "login.title", nil)
	if !s.login.allow(clientIP(r)) {
		v.Error = "login.limited"
		s.render(w, http.StatusTooManyRequests, "login", v)
		return
	}
	id, ok, err := s.Store.Login(r.Context(), r.FormValue("name"), r.FormValue("password"))
	if err != nil {
		s.fail(w, r, http.StatusInternalServerError, "error.title")
		return
	}
	if !ok {
		v.Error = "login.wrong"
		s.render(w, http.StatusUnauthorized, "login", v)
		return
	}
	http.SetCookie(w, &http.Cookie{Name: "kf_session", Value: id, Path: "/", MaxAge: int(sessionLife.Seconds()), HttpOnly: true,
		SameSite: http.SameSiteLaxMode, Secure: s.SecureCookie})
	http.Redirect(w, r, safeNext(r.URL.Query().Get("next")), http.StatusSeeOther)
}

func (s *Server) logout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie("kf_session"); err == nil {
		_ = s.Store.Logout(r.Context(), c.Value)
	}
	http.SetCookie(w, &http.Cookie{Name: "kf_session", Value: "", Path: "/", MaxAge: -1, HttpOnly: true})
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

func period(r *http.Request) int {
	switch r.URL.Query().Get("days") {
	case "7":
		return 7
	case "90":
		return 90
	}
	return 30
}

// OverviewData is the schools page.
type OverviewData struct {
	*Overview
	Rows   []*SchoolView
	Period int
	Filter string
	Q      string
}

func (s *Server) overview(w http.ResponseWriter, r *http.Request) {
	p := period(r)
	ov, err := s.Overview(r.Context(), p, s.Today())
	if err != nil {
		s.logf("overview: %v", err)
		s.fail(w, r, http.StatusInternalServerError, "error.title")
		return
	}
	d := &OverviewData{Overview: ov, Period: p, Filter: r.URL.Query().Get("status"), Q: strings.TrimSpace(r.URL.Query().Get("q"))}
	q := strings.ToLower(d.Q)
	for _, sv := range ov.Schools {
		if d.Filter != "" && sv.Status.Level.String() != d.Filter {
			continue
		}
		if q != "" && !strings.Contains(strings.ToLower(sv.Row.Name+" "+sv.Row.Code+" "+sv.Row.Block+" "+sv.Row.District), q) {
			continue
		}
		d.Rows = append(d.Rows, sv)
	}
	s.render(w, http.StatusOK, "overview", s.view(r, "schools", "overview.title", d))
}

func (s *Server) schoolRow(r *http.Request) (SchoolRow, bool) {
	code := r.PathValue("code")
	rows, err := s.Store.Schools(r.Context())
	if err != nil {
		return SchoolRow{}, false
	}
	for _, row := range rows {
		if row.Code == code {
			return row, true
		}
	}
	return SchoolRow{}, false
}

// SchoolData is a school's page.
type SchoolData struct {
	*SchoolView
	Problems []ProblemRow
	Imports  []ImportRow
	Seats    map[string]string
}

func (s *Server) schoolData(w http.ResponseWriter, r *http.Request) (*SchoolData, bool) {
	row, ok := s.schoolRow(r)
	if !ok {
		s.fail(w, r, http.StatusNotFound, "error.notfound")
		return nil, false
	}
	v, err := s.School(r.Context(), row, period(r), s.Today())
	if err != nil {
		s.logf("school: %v", err)
		s.fail(w, r, http.StatusInternalServerError, "error.title")
		return nil, false
	}
	d := &SchoolData{SchoolView: v, Seats: map[string]string{}}
	for _, pc := range v.PCs {
		d.Seats[pc.Device.ID] = pc.Device.Seat
	}
	d.Problems, _ = s.Store.Problems(r.Context(), row.Code)
	d.Imports, _ = s.Store.Imports(r.Context(), row.Code, 12)
	return d, true
}

func (s *Server) school(w http.ResponseWriter, r *http.Request) {
	d, ok := s.schoolData(w, r)
	if !ok {
		return
	}
	v := s.view(r, "schools", "", d)
	v.Title = d.Row.Name
	s.render(w, http.StatusOK, "school", v)
}

// PCData is a computer's page.
type PCData struct {
	School *SchoolView
	PC     PCView
}

func (s *Server) pc(w http.ResponseWriter, r *http.Request) {
	d, ok := s.schoolData(w, r)
	if !ok {
		return
	}
	for _, pc := range d.PCs {
		if pc.Device.ID == r.PathValue("id") {
			v := s.view(r, "schools", "", &PCData{School: d.SchoolView, PC: pc})
			v.Title = pc.Device.Seat
			s.render(w, http.StatusOK, "pc", v)
			return
		}
	}
	s.fail(w, r, http.StatusNotFound, "error.notfound")
}

// ---------- Imports ----------

// ImportData is the import page and its result.
type ImportData struct {
	Result *ImportResult
	Err    string
	Seats  map[string]string
}

func (s *Server) importPage(w http.ResponseWriter, r *http.Request) {
	s.render(w, http.StatusOK, "import", s.view(r, "import", "import.title", &ImportData{}))
}

func (s *Server) importPost(w http.ResponseWriter, r *http.Request) {
	se := r.Context().Value(ctxKey{}).(*Session)
	var data []byte
	source := ""
	if f, hdr, err := r.FormFile("file"); err == nil {
		data, _ = io.ReadAll(io.LimitReader(f, record.MaxBundle))
		f.Close()
		source = "usb"
		if bytes.HasPrefix(data, []byte("%PDF-")) || strings.HasSuffix(strings.ToLower(hdr.Filename), ".pdf") {
			source = "pdf"
			if data, err = pdf.Extract(data); err != nil {
				s.importFailed(w, r, err.Error())
				return
			}
		}
	} else if frames := strings.TrimSpace(r.FormValue("frames")); frames != "" {
		var err error
		if data, err = qrseq.Join(strings.Split(frames, "\n")); err != nil {
			s.importFailed(w, r, err.Error())
			return
		}
		source = "qr"
	} else {
		s.importFailed(w, r, i18n.T(s.view(r, "", "", nil).Lang, "import.err.empty"))
		return
	}
	res, err := s.Store.Import(r.Context(), data, source, se.User, "")
	if err != nil {
		s.importFailed(w, r, err.Error())
		return
	}
	s.invalidate()
	s.logf("import %s by %s: %s, %d new, %d known, %d problems", source, se.User, res.School.Code, res.New, res.Known, len(res.Problems))
	d := &ImportData{Result: res, Seats: map[string]string{}}
	if devs, err := s.Store.Devices(r.Context(), res.School.Code); err == nil {
		for _, dv := range devs {
			d.Seats[dv.ID] = dv.Seat
		}
	}
	title := "import.done"
	if res.New == 0 {
		title = "import.nothing"
	}
	s.render(w, http.StatusOK, "imported", s.view(r, "import", title, d))
}

func (s *Server) importFailed(w http.ResponseWriter, r *http.Request, msg string) {
	s.render(w, http.StatusBadRequest, "import", s.view(r, "import", "import.title", &ImportData{Err: msg}))
}

// apiUpload takes a bundle from a school's hub: POST /api/v1/bundles with
// Authorization: Bearer <school token> and the bundle as the body.
func (s *Server) apiUpload(w http.ResponseWriter, r *http.Request) {
	if !s.uploads.allow(clientIP(r)) {
		w.Header().Set("Retry-After", "600")
		jsonErr(w, http.StatusTooManyRequests, "rate_limited")
		return
	}
	tok, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	if !ok || tok == "" {
		jsonErr(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	school, err := s.Store.SchoolForToken(r.Context(), tok)
	if err != nil {
		jsonErr(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	data, err := io.ReadAll(io.LimitReader(r.Body, record.MaxBundle+1))
	if err != nil || len(data) > record.MaxBundle {
		jsonErr(w, http.StatusRequestEntityTooLarge, "too_large")
		return
	}
	res, err := s.Store.Import(r.Context(), data, "upload", "", school)
	if errors.Is(err, ErrWrongSchool) {
		jsonErr(w, http.StatusForbidden, "wrong_school")
		return
	}
	if err != nil {
		jsonErr(w, http.StatusBadRequest, "bad_bundle")
		s.logf("upload for %s refused: %v", school, err)
		return
	}
	s.invalidate()
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintf(w, `{"new":%d,"known":%d,"problems":%d}`+"\n", res.New, res.Known, len(res.Problems))
}

func jsonErr(w http.ResponseWriter, code int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	fmt.Fprintf(w, `{"error":%q}`+"\n", msg)
}

// ---------- Template helpers ----------

var monthsEn = []string{"Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"}
var monthsHi = []string{"जन॰", "फ़र॰", "मार्च", "अप्रैल", "मई", "जून", "जुलाई", "अग॰", "सित॰", "अक्टू॰", "नव॰", "दिस॰"}

func dayLabel(lang, date string) string {
	t, err := time.Parse("2006-01-02", date)
	if err != nil {
		return date
	}
	m := monthsEn
	if lang == "hi" {
		m = monthsHi
	}
	return fmt.Sprintf("%d %s", t.Day(), m[t.Month()-1])
}

func (s *Server) parseTemplates() error {
	funcs := template.FuncMap{
		"asset":  func(p string) string { return s.assets[p] },
		"level":  func(lang string, l status.Level) string { return i18n.Level(lang, l) },
		"reason": func(lang string, r status.Reason) string { return i18n.Reason(lang, r) },
		"todo":   func(lang string, r status.Reason) string { return i18n.Todo(lang, r) },
		"plural": func(lang, key string, n int) string { return i18n.N(lang, key, n) },
		"verdict": func(lang string, l status.Level, rs []status.Reason) map[string]any {
			return map[string]any{"Lang": lang, "Level": l, "Reasons": rs, "Label": i18n.T(lang, "todo.label")}
		},
		"day": dayLabel,
		"hours": func(min int) string {
			h := float64(min) / 60
			if h >= 100 {
				return groupDigits(int(h + 0.5))
			}
			return strconv.FormatFloat(h, 'f', 1, 64)
		},
		"fp":    record.Fingerprint,
		"short": func(h string) string { return h[:min(len(h), 12)] },
		"ago": func(lang, today, date string) string {
			switch n := daysBetween(date, today); {
			case date == "":
				return i18n.T(lang, "school.never")
			case n <= 0:
				return i18n.T(lang, "school.today")
			case n == 1:
				return i18n.T(lang, "school.yesterday")
			default:
				return i18n.T(lang, "school.daysago", n)
			}
		},
		"trend":    trendSVG,
		"trendTop": func(pts []DayPoint) int { t, _ := trendScale(pts); return t },
		"pctfree":  func(f record.FS) int { return int(f.FreePct() + 0.5) },
		"gb":       func(mb int64) string { return strconv.FormatFloat(float64(mb)/1000, 'f', 0, 64) + " GB" },
		"duration": duration,
		"deref":    deref,
		"num":      groupDigits,
		"add":      func(a, b int) int { return a + b },
		"sub64":    func(a, b int64) int64 { return a - b },
		"pct": func(a, b int) int {
			if b == 0 {
				return 0
			}
			return a * 100 / b
		},
		"query": func(v url.Values, k, val string) string {
			q := url.Values{}
			for key, vs := range v {
				q[key] = append([]string(nil), vs...)
			}
			if val == "" {
				q.Del(k)
			} else {
				q.Set(k, val)
			}
			if e := q.Encode(); e != "" {
				return "?" + e
			}
			return "?"
		},
		"seat": func(m map[string]string, id string) string {
			if n := m[id]; n != "" {
				return n
			}
			if id == "" {
				return "?"
			}
			return record.Fingerprint(id)
		},
		"weekday": func(date string) int {
			t, _ := time.Parse("2006-01-02", date)
			return int(t.Weekday())
		},
		"statusKey": func(l status.Level) string { return l.String() },
		"min":       func(a, b int) int { return min(a, b) },
		"pct": func(n, of int) int {
			if of <= 0 {
				return 0
			}
			return min(100, n*100/of)
		},
		"levels":   func() []status.Level { return []status.Level{status.Green, status.Amber, status.Red} },
		"cat":      func(lang, c string) string { return i18n.T(lang, "cat."+c) },
		"problem":  func(lang, kind string) string { return i18n.T(lang, "problem."+kind) },
		"source":   func(lang, src string) string { return i18n.T(lang, "source."+src) },
		"int":      func(l status.Level) int { return int(l) },
		"register": registerHTML,
	}
	s.tmpl = map[string]*template.Template{}
	for _, name := range []string{"login", "overview", "school", "pc", "import", "imported", "verification", "error", "newschool", "joincode"} {
		t, err := template.New("layout.html").Funcs(funcs).ParseFS(templateFS, "templates/layout.html", "templates/"+name+".html")
		if err != nil {
			return fmt.Errorf("template %s: %w", name, err)
		}
		s.tmpl[name] = t
	}
	return nil
}

func deref(p *int) int {
	if p == nil {
		return 0
	}
	return *p
}

func daysBetween(a, b string) int {
	ta, err1 := time.Parse("2006-01-02", a)
	tb, err2 := time.Parse("2006-01-02", b)
	if err1 != nil || err2 != nil {
		return 0
	}
	return int(tb.Sub(ta).Hours() / 24)
}

func duration(lang string, sec int64) string {
	h, m := sec/3600, sec%3600/60
	if lang == "hi" {
		return fmt.Sprintf("%d घंटे %d मिनट", h, m)
	}
	return fmt.Sprintf("%d h %d min", h, m)
}

// groupDigits writes 12345 as 12,345.
func groupDigits(n any) string {
	s := fmt.Sprint(n)
	neg := strings.HasPrefix(s, "-")
	s = strings.TrimPrefix(s, "-")
	var b strings.Builder
	for i, c := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			b.WriteByte(',')
		}
		b.WriteRune(c)
	}
	if neg {
		return "-" + b.String()
	}
	return b.String()
}

// trendScale picks a round top for the axis, in hours, and its step.
func trendScale(pts []DayPoint) (top, step int) {
	maxMin := 60
	for _, p := range pts {
		maxMin = max(maxMin, p.Minutes)
	}
	step = 1
	for _, s := range []int{1, 2, 5, 10, 20, 50, 100, 200, 500} {
		step = s
		if maxMin/60/s < 4 {
			break
		}
	}
	return (maxMin/60/step + 1) * step, step
}

// trendSVG draws the daily use bars. Text alternatives are in the table
// next to it; the SVG is decoration for sighted readers.
func trendSVG(lang string, pts []DayPoint) template.HTML {
	if len(pts) == 0 {
		return ""
	}
	const w, h, top, bottom = 720.0, 160.0, 4.0, 0.0
	topH, step := trendScale(pts)
	plot := h - top - bottom
	slot := w / float64(len(pts))
	bw := slot * 0.62
	var b strings.Builder
	fmt.Fprintf(&b, `<svg class="trend-svg" viewBox="0 0 %.0f %.0f" preserveAspectRatio="none" aria-hidden="true" focusable="false">`, w, h)
	for v := 0; v <= topH; v += step {
		y := top + plot - plot*float64(v)/float64(topH)
		fmt.Fprintf(&b, `<line class="grid" x1="0" x2="%.0f" y1="%.1f" y2="%.1f"/>`, w, y, y)
	}
	for i, p := range pts {
		x := float64(i)*slot + (slot-bw)/2
		bh := plot * float64(p.Minutes) / float64(topH*60)
		if p.PCs == 0 {
			fmt.Fprintf(&b, `<rect class="bar-none" x="%.1f" y="%.1f" width="%.1f" height="2" rx="1"/>`, x, top+plot-2, bw)
			continue
		}
		fmt.Fprintf(&b, `<rect class="bar" x="%.1f" y="%.1f" width="%.1f" height="%.1f" rx="2"/>`, x, top+plot-bh, bw, max(bh, 1.5))
	}
	b.WriteString(`</svg>`)
	_ = lang
	return template.HTML(b.String())
}

// registerHTML draws a row of the lab register: one square per school day.
func registerHTML(lang string, cells []Cell) template.HTML {
	var b strings.Builder
	n := 0
	for _, c := range cells {
		if c.State == "use" {
			n++
		}
	}
	fmt.Fprintf(&b, `<span class="register" role="img" aria-label="%s">`,
		template.HTMLEscapeString(i18n.T(lang, "register.summary", n, len(cells))))
	for _, c := range cells {
		cls := "cell cell-" + c.State
		var title string
		switch c.State {
		case "use":
			cls += fmt.Sprintf(" s%d", c.Shade)
			title = i18n.T(lang, "register.use", dayLabel(lang, c.Date), c.Minutes)
		case "bad":
			title = i18n.T(lang, "register.bad", dayLabel(lang, c.Date))
		default:
			title = i18n.T(lang, "register.off", dayLabel(lang, c.Date))
		}
		if t, err := time.Parse("2006-01-02", c.Date); err == nil && t.Weekday() == time.Monday {
			cls += " wk"
		}
		fmt.Fprintf(&b, `<span class="%s" title="%s"></span>`, cls, template.HTMLEscapeString(title))
	}
	b.WriteString(`</span>`)
	return template.HTML(b.String())
}
