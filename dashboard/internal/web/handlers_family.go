// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package web

// The parent screens, direction A "Aangan" (design/dashboard/A-aangan/):
// each computer is a card whose colour and words say whether it can be
// used now, with today's time as a ring around its mark; three actions
// (Lock now, Add time, Pause internet) that confirm first, saying what the
// child will see and how to undo it, and end on a receipt with the
// computer's own answer; and the Rules and Report tabs.

import (
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"math"
	"net/http"
	"sort"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/roshanasingh4/khoj-os/dashboard/internal/api"
	"github.com/roshanasingh4/khoj-os/dashboard/internal/policy"
	"github.com/roshanasingh4/khoj-os/dashboard/internal/store"
)

func (w *Web) registerFamily(mux *http.ServeMux) {
	mux.HandleFunc("GET /rules", w.withUser(w.pickFor("rules")))
	mux.HandleFunc("GET /report", w.withUser(w.pickFor("report")))
	mux.HandleFunc("GET /computers/{id}/rules", w.withUser(w.rulesPage))
	mux.HandleFunc("GET /computers/{id}/report", w.withUser(w.reportPage))
	mux.HandleFunc("GET /computers/{id}/do/{action}", w.withUser(w.confirmPage))
	mux.HandleFunc("GET /computers/{id}/sent/{cid}", w.withUser(w.receiptPage))
	mux.HandleFunc("POST /computers/{id}/routine", w.withUser(w.routineSave))
	mux.HandleFunc("GET /computers/{id}/pin", w.withUser(w.pinPage))
}

// Card tones: the card's colour, always with words.
const (
	toneGo   = "go"   // can be used now
	toneWarn = "warn" // can be used, 15 minutes or less left
	toneRest = "rest" // not now: time over, outside the hours, not linked yet
	toneStop = "stop" // locked from here
	toneExam = "exam" // exam mode
)

// childCard is one computer as the home and its own page show it.
type childCard struct {
	Device  store.OSDevice
	Status  computerStatus
	Remote  remoteView
	Tone    string
	Initial string // the mark in the ring: the name's first letter
	Live    string // whether the computer is on, or when it was last seen
	Say     string // the one sentence
	Big     string // the number: time left, or time used
	Small   string // what the number is
	Left    int    // minutes left today, -1 without a limit
	Ring    template.HTML
	Mini    template.HTML // the same ring, small, for a row

	// ShowGroup names the family group under the name: only when the
	// computers are in more than one, so the name says which. The group
	// name is the parent's own words, never translated.
	ShowGroup bool

	// PinAsk is set while the computer asks for a new PIN and none has
	// been sent yet: the card says so and links to the PIN page.
	PinAsk bool
}

// initialOf is the mark in the ring: the name's first letter.
func initialOf(name string) string {
	name = strings.TrimSpace(name)
	r, _ := utf8.DecodeRuneInString(name)
	if r == utf8.RuneError {
		return "?"
	}
	return string(unicode.ToUpper(r))
}

// ringSVG draws today's time as a ring: the coloured arc is what is left.
func ringSVG(frac float64, size int) template.HTML {
	const r = 58.0
	c := 2 * math.Pi * r
	frac = max(0, min(1, frac))
	arc := ""
	if frac > 0 {
		arc = fmt.Sprintf(`<circle class="left" cx="66" cy="66" r="58" stroke-dasharray="%.1f %.1f"/>`, c*frac, c)
	}
	return template.HTML(fmt.Sprintf(`<svg class="ring" width="%d" height="%d" viewBox="0 0 132 132" aria-hidden="true" focusable="false">`+
		`<circle class="track" cx="66" cy="66" r="58"/>%s</svg>`, size, size, arc))
}

func (w *Web) cardOf(r *http.Request, lang string, d store.OSDevice) (childCard, error) {
	s, err := w.statusOf(r, lang, d)
	if err != nil {
		return childCard{}, err
	}
	rv, err := w.remoteOf(r, d)
	if err != nil {
		return childCard{}, err
	}
	c := childCard{Device: d, Status: s, Remote: rv, Initial: initialOf(d.Nickname), Left: -1}
	used := max(s.TodayUsed, 0)
	if s.Limit > 0 {
		c.Left = max(0, s.Limit-used)
	}
	switch {
	case rv.Online:
		c.Live = T(lang, "os.card.on")
	case s.Waiting:
		c.Live = T(lang, "os.seen.never")
	default:
		c.Live = T(lang, "os.card.seen", formatAgo(lang, s.LastSeenAt, w.Now()))
	}
	usedLine := func() {
		c.Big, c.Small = formatMinutes(lang, used), T(lang, "os.card.used")
	}
	frac := 0.0
	switch {
	case s.Bad:
		c.Tone, c.Say = toneRest, T(lang, "os.state.bad")
	case s.Waiting:
		c.Tone, c.Say = toneRest, T(lang, "os.card.waiting")
	case rv.Locked:
		c.Tone, c.Say = toneStop, T(lang, "os.card.locked", d.Nickname)
		usedLine()
	case s.ExamMode:
		c.Tone, c.Say = toneExam, T(lang, "os.state.exam")
		usedLine()
	case s.Allowed:
		c.Tone, c.Say = toneGo, T(lang, "os.card.can", d.Nickname)
		frac = 1
		if c.Left >= 0 {
			c.Big, c.Small = formatMinutes(lang, c.Left), T(lang, "os.card.left")
			frac = float64(c.Left) / float64(s.Limit)
			if c.Left <= 15 {
				c.Tone = toneWarn
			}
		} else {
			usedLine()
		}
	default:
		c.Tone = toneRest
		switch {
		case s.Limit > 0 && used >= s.Limit:
			c.Say = T(lang, "os.card.over")
		case s.From != "":
			c.Say = T(lang, "os.card.opens", s.From)
		default:
			c.Say = T(lang, "os.card.closed")
		}
		usedLine()
	}
	c.Ring, c.Mini = ringSVG(frac, 132), ringSVG(frac, 60)
	pr, err := w.pinResetOf(r, d)
	if err != nil {
		return childCard{}, err
	}
	c.PinAsk = pr != nil && !pr.Sending
	return c, nil
}

// --- home ---

// homeData is the home tab: each computer's card, then the requests and
// the weekly report.
type homeData struct {
	Cards  []childCard
	Report *weekView // the first computer's week, when there is one
}

// --- Rules and Report without a computer in the path ---

// pickFor sends the Rules or Report tab to the one computer, or lists the
// computers to choose from.
func (w *Web) pickFor(tab string) func(http.ResponseWriter, *http.Request, *reqState) {
	return func(rw http.ResponseWriter, r *http.Request, st *reqState) {
		var uid int64
		if st.user.Role != store.RoleAdmin {
			uid = st.user.ID
		}
		ds, err := w.st.ListOSDevices(r.Context(), uid)
		if err != nil {
			w.internal(rw, r, "computers", err)
			return
		}
		switch len(ds) {
		case 0:
			http.Redirect(rw, r, "/computers", http.StatusSeeOther)
			return
		case 1:
			http.Redirect(rw, r, "/computers/"+ds[0].ID+"/"+tab, http.StatusSeeOther)
			return
		}
		var cards []childCard
		for _, d := range ds {
			c, err := w.cardOf(r, st.lang, d)
			if err != nil {
				w.internal(rw, r, "computer status", err)
				return
			}
			cards = append(cards, c)
		}
		w.render(rw, r, http.StatusOK, "pick", &Page{Title: "nav." + tab, Nav: tab, Data: pickData{Tab: tab, Cards: cards}})
	}
}

type pickData struct {
	Tab   string
	Cards []childCard
}

// --- the week ---

// weekView is the Report tab's week: a bar a day, oldest first, and the
// total against the week before.
type weekView struct {
	Days     []weekDay
	Total    int
	Previous int // the 7 days before, -1 with no report then
	Limit    int
	Top      int // the tallest bar, in minutes
	Reported int // days with a report

	// Practice is the week's maths practice; nil if no day of the week
	// reported it.
	Practice *practiceWeek
	// Reading is the week's reading coach totals; nil if no day of the
	// week reported them.
	Reading *readingWeek
}

// readingWeek is a week of reading coach totals, in plain words on Report.
type readingWeek struct {
	Days    int // days with a reading session
	Minutes int
	Words   int
}

func (r *readingWeek) add(x *store.Reading) {
	r.Days++
	r.Minutes += x.Minutes
	r.Words += x.Words
}

// practiceWeek is a week of maths practice totals, in plain words on
// Report: on how many days, how long in all, and how many new skills.
type practiceWeek struct {
	Days    int // days with at least a minute or a skill
	Minutes int
	Skills  int
}

type weekDay struct {
	Label   string // the weekday, short
	Date    string
	Minutes int // -1 if not reported
	Height  int // percent of the chart
	Over    bool
	Today   bool
}

// Trend is the change against the week before, in minutes (0 without one).
func (v weekView) Trend() int {
	if v.Previous < 0 {
		return 0
	}
	return v.Total - v.Previous
}

// TrendAbs is the size of the change against the week before.
func (v weekView) TrendAbs() int { return max(v.Trend(), -v.Trend()) }

// HasPrevious reports whether the week before had any report.
func (v weekView) HasPrevious() bool { return v.Previous >= 0 }

// Bars draws the week as seven bars (SVG: the CSP allows no inline
// styles), with the daily limit as a dashed line. label is the chart's
// text for screen readers; the minutes are in the list below it too.
func (v weekView) Bars(label string) template.HTML {
	const w, h, gap = 700, 160, 16
	bw := (w - 6*gap) / 7
	var b strings.Builder
	fmt.Fprintf(&b, `<svg class="bars-svg" viewBox="0 0 %d %d" preserveAspectRatio="none" role="img" aria-label="%s">`, w, h, template.HTMLEscapeString(label))
	for i, d := range v.Days {
		x := i * (bw + gap)
		cls, bh := "bar", d.Height*h/100
		switch {
		case d.Minutes < 0:
			cls, bh = "bar bar-none", 6
		case d.Over:
			cls = "bar bar-over"
		}
		bh = max(bh, 4)
		fmt.Fprintf(&b, `<rect class="%s" x="%d" y="%d" width="%d" height="%d" rx="8"/>`, cls, x, h-bh, bw, bh)
	}
	if v.Limit > 0 && v.Top > 0 {
		y := h - v.Limit*h/v.Top
		fmt.Fprintf(&b, `<line class="bar-limit" x1="0" y1="%d" x2="%d" y2="%d" vector-effect="non-scaling-stroke"/>`, y, w, y)
	}
	b.WriteString(`</svg>`)
	return template.HTML(b.String())
}

func (w *Web) weekOf(r *http.Request, lang string, d store.OSDevice, limit int) (weekView, error) {
	now := w.localNow()
	days, err := w.st.Usage(r.Context(), d.ID, now.AddDate(0, 0, -13).Format(time.DateOnly), now.Format(time.DateOnly))
	if err != nil {
		return weekView{}, err
	}
	got := map[string]int{}
	weekFrom := now.AddDate(0, 0, -6).Format(time.DateOnly)
	var practice *practiceWeek
	var reading *readingWeek
	for _, u := range days {
		got[u.Date] = u.Minutes
		if p := u.Practice; p != nil && u.Date >= weekFrom {
			if practice == nil {
				practice = &practiceWeek{}
			}
			if p.Minutes > 0 || p.SkillsMastered > 0 {
				practice.Days++
			}
			practice.Minutes += p.Minutes
			practice.Skills += p.SkillsMastered
		}
		if x := u.Reading; x != nil && u.Date >= weekFrom {
			if reading == nil {
				reading = &readingWeek{}
			}
			reading.add(x)
		}
	}
	v := lastWeek(lang, now, got, limit)
	v.Practice, v.Reading = practice, reading
	for i := 7; i < 14; i++ {
		if m, ok := got[now.AddDate(0, 0, -i).Format(time.DateOnly)]; ok {
			v.Previous = max(v.Previous, 0) + m
		}
	}
	return v, nil
}

// lastWeek is the seven days up to now from minutes by date, with no week
// before.
func lastWeek(lang string, now time.Time, got map[string]int, limit int) weekView {
	v := weekView{Previous: -1, Limit: limit, Top: max(limit, 60)}
	for i := 6; i >= 0; i-- {
		t := now.AddDate(0, 0, -i)
		date := t.Format(time.DateOnly)
		day := weekDay{Label: T(lang, "os.wd."+dayKey(t)), Date: date, Minutes: -1, Today: i == 0}
		if m, ok := got[date]; ok {
			day.Minutes = m
			day.Over = limit > 0 && m > limit
			v.Total += m
			v.Reported++
			v.Top = max(v.Top, m)
		}
		v.Days = append(v.Days, day)
	}
	for i := range v.Days {
		if m := v.Days[i].Minutes; m > 0 {
			v.Days[i].Height = max(4, m*100/v.Top)
		}
	}
	return v
}

// kidWeek is one child profile's last seven days on a computer that more
// than one child uses.
type kidWeek struct {
	Name    string
	Initial string
	Week    weekView
	Reading int // days this child read with the reading coach
}

// kidsOf returns each child profile's week, from the usage report's
// profiles, when more than one child profile reported in the last seven
// days; otherwise nil (the computer's week is that child's). Each child is
// shown by the name the parent typed: in the dashboard's policy when it
// names the profile, else on the computer. Parent profiles are left out.
// Profiles have their own limits, which the dashboard does not hold, so
// the weeks have no limit line.
func (w *Web) kidsOf(r *http.Request, lang string, d store.OSDevice) ([]kidWeek, error) {
	now := w.localNow()
	rows, err := w.st.ProfileUsage(r.Context(), d.ID, now.AddDate(0, 0, -6).Format(time.DateOnly), now.Format(time.DateOnly))
	if err != nil {
		return nil, err
	}
	type kid struct {
		name    string
		got     map[string]int
		reading int
	}
	by := map[string]*kid{}
	var ids []string
	for _, u := range rows {
		if u.Kind != "student" {
			continue
		}
		k := by[u.ProfileID]
		if k == nil {
			k = &kid{got: map[string]int{}}
			by[u.ProfileID] = k
			ids = append(ids, u.ProfileID)
		}
		k.got[u.Date] = u.Minutes
		if u.Reading != nil {
			k.reading++
		}
		k.name = strings.TrimSpace(u.Name) // rows come by date: the latest name wins
	}
	if len(ids) < 2 {
		return nil, nil
	}
	typed := policyProfileNames(d.Policy)
	sort.Strings(ids)
	out := make([]kidWeek, 0, len(ids))
	for i, id := range ids {
		name := typed[id]
		if name == "" {
			name = by[id].name
		}
		k := kidWeek{Name: name, Initial: initialOf(name), Week: lastWeek(lang, now, by[id].got, 0), Reading: by[id].reading}
		if name == "" {
			k.Name, k.Initial = T(lang, "rp.kids.unnamed", i+1), fmt.Sprint(i+1)
		}
		out = append(out, k)
	}
	sort.SliceStable(out, func(a, b int) bool { return out[a].Name < out[b].Name })
	return out, nil
}

// policyProfileNames returns the names the parent gave profiles in the
// dashboard's policy (docs/contracts.md, "Family profiles"), by id.
func policyProfileNames(raw []byte) map[string]string {
	var p struct {
		Profiles []struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		} `json:"profiles"`
	}
	if json.Unmarshal(raw, &p) != nil {
		return nil
	}
	out := map[string]string{}
	for _, x := range p.Profiles {
		if n := strings.TrimSpace(x.Name); n != "" {
			out[x.ID] = n
		}
	}
	return out
}

// --- the computer's tabs ---

func (w *Web) rulesPage(rw http.ResponseWriter, r *http.Request, st *reqState) {
	d, ok := w.loadComputer(rw, r, st)
	if !ok {
		return
	}
	w.renderDevice(rw, r, st, d, nil, http.StatusOK, "", "rules")
}

func (w *Web) reportPage(rw http.ResponseWriter, r *http.Request, st *reqState) {
	d, ok := w.loadComputer(rw, r, st)
	if !ok {
		return
	}
	w.renderDevice(rw, r, st, d, nil, http.StatusOK, "", "report")
}

// --- routines ---

// Routines are whole sets of rules a parent picks with one tap. Each sets
// the daily limit, the hours on every day and exam mode; everything else
// (sites, apps) stays as it is.
type routine struct {
	Key   string // school, exam, holiday
	Limit int    // minutes a day; 0 keeps the current limit
	Start string
	End   string
	Exam  bool
}

var routines = []routine{
	{Key: "school", Limit: 180, Start: "06:00", End: "21:00"},
	{Key: "exam", Exam: true},
	{Key: "holiday", Limit: 240, Start: "08:00", End: "22:00"},
}

// apply returns p with the routine's rules.
func (rt routine) apply(p policy.Policy) policy.Policy {
	p.ExamMode = rt.Exam
	if rt.Limit > 0 {
		l := rt.Limit
		p.DailyLimitMinutes = &l
	}
	if rt.Start != "" {
		p.RunHours = []policy.Range{{Days: append([]string(nil), policy.Days...), Start: rt.Start, End: rt.End}}
	}
	return p
}

// matches reports whether p is what the routine would make of it.
func (rt routine) matches(p policy.Policy) bool {
	if p.ExamMode != rt.Exam {
		return false
	}
	if rt.Exam {
		return true
	}
	if p.DailyLimitMinutes == nil || *p.DailyLimitMinutes != rt.Limit || len(p.RunHours) != 1 {
		return false
	}
	h := p.RunHours[0]
	return h.Start == rt.Start && h.End == rt.End && len(h.Days) == len(policy.Days)
}

// routineView is one routine card on the Rules tab.
type routineView struct {
	Key string
	On  bool
}

func routinesOf(p policy.Policy) []routineView {
	out := make([]routineView, 0, len(routines))
	for _, rt := range routines {
		out = append(out, routineView{Key: rt.Key, On: rt.matches(p)})
	}
	return out
}

func (w *Web) routineSave(rw http.ResponseWriter, r *http.Request, st *reqState) {
	d, ok := w.loadComputer(rw, r, st)
	if !ok {
		return
	}
	var rt *routine
	for i := range routines {
		if routines[i].Key == r.PostFormValue("routine") {
			rt = &routines[i]
		}
	}
	p, err := policy.Parse(d.Policy)
	if rt == nil || err != nil {
		w.renderDevice(rw, r, st, d, nil, http.StatusBadRequest, "os.err.form", "rules")
		return
	}
	np := rt.apply(p)
	if err := np.Validate(); err != nil {
		w.renderDevice(rw, r, st, d, nil, http.StatusBadRequest, "os.err.form", "rules")
		return
	}
	_, err = w.st.SaveDevicePolicy(r.Context(), d.ID, np.JSON(), d.Revision, st.user.Email, w.Now())
	switch {
	case errors.Is(err, store.ErrConflict):
		fresh, err := w.st.OSDevice(r.Context(), d.ID)
		if err != nil {
			w.internal(rw, r, "computer", err)
			return
		}
		w.renderDevice(rw, r, st, fresh, nil, http.StatusConflict, "os.err.conflict", "rules")
		return
	case errors.Is(err, store.ErrNotFound):
		w.notFound(rw, r)
		return
	case err != nil:
		w.internal(rw, r, "save policy", err)
		return
	}
	w.audit(r, "device.policy", fmt.Sprintf("%s (%s)", d.Nickname, d.GroupName))
	redirect(rw, r, "/computers/"+d.ID+"/rules", "os_routine_"+rt.Key)
}

// --- confirm, then the receipt ---

// Confirm sheets, by the action in the path.
var confirmActions = map[string]string{
	"lock": store.CommandLock, "unlock": store.CommandUnlock, "time": store.CommandAddTime,
	"pause": store.CommandPauseInternet, "resume": store.CommandResumeInternet,
}

type confirmData struct {
	Card   childCard
	Action string // lock, unlock, time, pause, resume
	Type   string // the command
}

func (w *Web) confirmPage(rw http.ResponseWriter, r *http.Request, st *reqState) {
	d, ok := w.loadComputer(rw, r, st)
	if !ok {
		return
	}
	action := r.PathValue("action")
	typ, ok := confirmActions[action]
	if !ok {
		w.notFound(rw, r)
		return
	}
	c, err := w.cardOf(r, st.lang, d)
	if err != nil {
		w.internal(rw, r, "computer status", err)
		return
	}
	w.render(rw, r, http.StatusOK, "confirm", &Page{Title: "os.cf." + action + ".h", Nav: "computer",
		Data: confirmData{Card: c, Action: action, Type: typ}})
}

// receiptData is the screen after an action: what was sent, and the
// computer's own answer.
type receiptData struct {
	Device  store.OSDevice
	Command api.CommandStatus
	Online  bool
	Kind    string // done, wait (sent, not answered yet), failed, expired
	Refresh bool   // reload in a few seconds: the answer may come
	SentAt  time.Time
	Until   time.Time // when a command not yet taken expires
}

func (w *Web) receiptPage(rw http.ResponseWriter, r *http.Request, st *reqState) {
	d, ok := w.loadComputer(rw, r, st)
	if !ok {
		return
	}
	cid := r.PathValue("cid")
	if !api.ValidUUID(cid) {
		w.notFound(rw, r)
		return
	}
	c, err := w.st.OSCommand(r.Context(), d.ID, cid)
	if errors.Is(err, store.ErrNotFound) {
		w.notFound(rw, r)
		return
	}
	if err != nil {
		w.internal(rw, r, "command", err)
		return
	}
	rv, err := w.remoteOf(r, d)
	if err != nil {
		w.internal(rw, r, "remote state", err)
		return
	}
	cs := api.StatusOf(c, w.Now())
	data := receiptData{Device: d, Command: cs, Online: rv.Online, SentAt: c.IssuedAt, Until: c.ExpiresAt}
	switch cs.State {
	case store.ResultDone:
		data.Kind = "done"
	case store.ResultFailed:
		data.Kind = "failed"
	case store.ResultExpired:
		data.Kind = "expired"
	default:
		data.Kind, data.Refresh = "wait", true
	}
	w.render(rw, r, http.StatusOK, "receipt", &Page{Title: "os.rc.title", Nav: "computer", Data: data})
}

// --- a new PIN for a computer that asks for one ---

// pinData is the PIN page: the form, or the confirm step with the hash
// the parent's browser made (never the PIN itself).
type pinData struct {
	Card        childCard
	Reset       *pinResetView // nil when the computer asks for nothing
	Confirm     bool
	Hash        string
	RequestedAt string
}

func (w *Web) pinPage(rw http.ResponseWriter, r *http.Request, st *reqState) {
	d, ok := w.loadComputer(rw, r, st)
	if !ok {
		return
	}
	w.renderPin(rw, r, st, d, http.StatusOK, "", "", "")
}

// renderPin renders the PIN page; with a hash, its confirm step.
func (w *Web) renderPin(rw http.ResponseWriter, r *http.Request, st *reqState, d store.OSDevice, status int, errKey, hash, at string) {
	c, err := w.cardOf(r, st.lang, d)
	if err != nil {
		w.internal(rw, r, "computer status", err)
		return
	}
	pr, err := w.pinResetOf(r, d)
	if err != nil {
		w.internal(rw, r, "pin reset", err)
		return
	}
	w.render(rw, r, status, "pin", &Page{Title: "os.pin.page", Nav: "computer", Error: errKey,
		Data: pinData{Card: c, Reset: pr, Confirm: hash != "", Hash: hash, RequestedAt: at}})
}

// pinConfirm checks what the browser sent, as IssueSetPIN will, and shows
// the confirm step.
func (w *Web) pinConfirm(rw http.ResponseWriter, r *http.Request, st *reqState, d store.OSDevice, hash, at string) {
	if !api.ValidPinHash(hash) {
		w.renderPin(rw, r, st, d, http.StatusBadRequest, "os.pin.err.script", "", "")
		return
	}
	p, ok, err := w.Commands.WaitingPinReset(r.Context(), d.ID)
	if err != nil {
		w.internal(rw, r, "pin reset", err)
		return
	}
	if !ok || p.RequestedAt != at {
		w.renderPin(rw, r, st, d, http.StatusConflict, "os.pin.err.gone", "", "")
		return
	}
	w.renderPin(rw, r, st, d, http.StatusOK, "", hash, at)
}

// --- software updates ---

// updateView is the computer's OS version and update state in plain
// words, from its last report.
type updateView struct {
	Reported   bool
	Version    string
	Say        string // i18n key: os.upd.s.*
	Tone       string // go, warn, rest
	Staged     string // the version that starts at the next restart
	Channel    string // canary, beta or stable
	ReceivedAt time.Time
	CheckedAt  time.Time // zero if the computer did not say
}

func updateViewOf(us store.UpdateStatus, paused bool) updateView {
	v := updateView{Reported: !us.ReceivedAt.IsZero(), Version: us.Version, Channel: us.Channel, ReceivedAt: us.ReceivedAt,
		CheckedAt: us.CheckedAt}
	switch {
	case !v.Reported:
		v.Say, v.Tone = "os.upd.none", toneRest
	case paused || us.State == "paused":
		v.Say, v.Tone = "os.upd.s.paused", toneRest
	case us.State == "staged":
		v.Say, v.Tone, v.Staged = "os.upd.s.staged", toneWarn, us.StagedVersion
	case us.State == "checking" || us.State == "downloading" || us.State == "staging":
		v.Say, v.Tone = "os.upd.s.busy", toneGo
	case us.State == "rebooting" || us.State == "booting":
		v.Say, v.Tone = "os.upd.s.restart", toneWarn
	case us.State == "rolled_back":
		v.Say, v.Tone = "os.upd.s.rolled_back", toneWarn
	case us.State == "error":
		v.Say, v.Tone = "os.upd.s.error", toneWarn
	default:
		v.Say, v.Tone = "os.upd.s.idle", toneGo
	}
	return v
}
