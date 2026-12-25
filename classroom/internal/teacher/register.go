package teacher

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"math"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/roshanasingh4/khoj-os/classroom/internal/httpx"
	"github.com/roshanasingh4/khoj-os/classroom/internal/proto"
)

func jsonUnmarshal(b []byte, v any) error { return json.Unmarshal(b, v) }

// The register is about students only. It is built from who signs in at the lab PCs and who answers on a phone,
// and the teacher corrects it. Nothing records what the teacher does or when.

func (s *Server) rRoster(w http.ResponseWriter, r *http.Request, _ []byte) {
	s.mu.Lock()
	defer s.mu.Unlock()
	httpx.JSON(w, 200, map[string]any{"students": nonNilRoster(s.st.Roster), "version": s.st.RosterVersion})
}

// POST /classroom/api/remote/roster {students: [{id?, roll, name}]} replaces the class list, keeping students' IDs.
func (s *Server) rRosterSet(w http.ResponseWriter, r *http.Request, body []byte) {
	var req struct{ Students []proto.Student }
	if !decodeBody(body, &req) || len(req.Students) > 200 {
		httpx.Error(w, 400, "bad_request")
		return
	}
	s.mu.Lock()
	// A student keeps their ID (and so their attendance) when the list is edited: the ID the phone sent if it is
	// one of ours, else the old student with the same roll number, else the one with the same name.
	old, byRoll, byName := map[string]bool{}, map[string]string{}, map[string]string{}
	for _, st := range s.st.Roster {
		old[st.ID] = true
		if st.Roll != "" {
			byRoll[st.Roll] = st.ID
		}
		byName[strings.ToLower(st.Name)] = st.ID
	}
	var out []proto.Student
	used := map[string]bool{}
	var clean []proto.Student
	for _, st := range req.Students {
		st.Name = cleanName(st.Name, 60)
		st.Roll = cleanName(st.Roll, 12)
		if st.Name != "" {
			clean = append(clean, st)
		}
	}
	// Explicit IDs first, so a match by roll or name can't take an ID another line asked for.
	for i, st := range clean {
		if old[st.ID] && !used[st.ID] {
			used[st.ID] = true
		} else {
			clean[i].ID = ""
		}
	}
	for _, st := range clean {
		if st.ID == "" {
			if id := byRoll[st.Roll]; st.Roll != "" && id != "" && !used[id] {
				st.ID = id
			} else if id := byName[strings.ToLower(st.Name)]; id != "" && !used[id] {
				st.ID = id
			} else {
				st.ID = "s-" + proto.RandomHex(4)
			}
			used[st.ID] = true
		}
		out = append(out, st)
	}
	sort.SliceStable(out, func(i, j int) bool { return naturalLess(out[i].Roll, out[j].Roll) })
	s.st.Roster = out
	s.st.RosterVersion++
	ps := s.pushesLocked(nil)
	storeSave(s)
	students := nonNilRoster(s.st.Roster)
	s.mu.Unlock()
	s.send(ps)
	httpx.JSON(w, 200, map[string]any{"students": students, "version": s.st.RosterVersion})
}

func validDate(d string) bool {
	_, err := time.Parse("2006-01-02", d)
	return err == nil
}

type regRow struct {
	ID      string `json:"id"`
	Roll    string `json:"roll"`
	Name    string `json:"name"`
	Seen    bool   `json:"seen"`
	Mark    string `json:"mark"`
	Present bool   `json:"present"`
}

func (s *Server) presentLocked(day, id string) (bool, bool, string) {
	seen := s.st.Seen[day][id]
	mark := s.st.Register[day][id]
	return mark == "P" || (mark == "" && seen), seen, mark
}

func (s *Server) rRegister(w http.ResponseWriter, r *http.Request, _ []byte) {
	day := r.URL.Query().Get("date")
	s.mu.Lock()
	defer s.mu.Unlock()
	if day == "" {
		day = s.today()
	}
	if !validDate(day) {
		httpx.Error(w, 400, "bad_date")
		return
	}
	rows := []regRow{}
	present := 0
	for _, st := range s.st.Roster {
		p, seen, mark := s.presentLocked(day, st.ID)
		if p {
			present++
		}
		rows = append(rows, regRow{ID: st.ID, Roll: st.Roll, Name: st.Name, Seen: seen, Mark: mark, Present: p})
	}
	httpx.JSON(w, 200, map[string]any{"date": day, "today": s.today(), "students": rows, "present": present, "total": len(rows)})
}

// POST /classroom/api/remote/register {date, id, mark: "P"|"A"|""} ("" goes back to what the lab PCs saw).
func (s *Server) rRegisterMark(w http.ResponseWriter, r *http.Request, body []byte) {
	var req struct{ Date, ID, Mark string }
	if !decodeBody(body, &req) || !validDate(req.Date) || (req.Mark != "P" && req.Mark != "A" && req.Mark != "") {
		httpx.Error(w, 400, "bad_request")
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.rosterName(req.ID) == "" {
		httpx.Error(w, 404, "not_found")
		return
	}
	if s.st.Register[req.Date] == nil {
		s.st.Register[req.Date] = map[string]string{}
	}
	if req.Mark == "" {
		delete(s.st.Register[req.Date], req.ID)
	} else {
		s.st.Register[req.Date][req.ID] = req.Mark
	}
	s.dayLocked(req.Date).Active = true
	s.dirty()
	p, seen, mark := s.presentLocked(req.Date, req.ID)
	httpx.JSON(w, 200, map[string]any{"id": req.ID, "present": p, "seen": seen, "mark": mark})
}

// POST /classroom/api/remote/register/all {date}: everyone not present that day is marked present, in one call.
// The answer lists the marks it replaced (id -> "" or "A") so the phone can undo it with register/restore.
func (s *Server) rRegisterAll(w http.ResponseWriter, r *http.Request, body []byte) {
	var req struct{ Date string }
	if !decodeBody(body, &req) || !validDate(req.Date) {
		httpx.Error(w, 400, "bad_request")
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.st.Register[req.Date] == nil {
		s.st.Register[req.Date] = map[string]string{}
	}
	prev := map[string]string{}
	present := 0
	for _, st := range s.st.Roster {
		if p, _, mark := s.presentLocked(req.Date, st.ID); !p {
			prev[st.ID] = mark
			s.st.Register[req.Date][st.ID] = "P"
		}
		present++
	}
	if len(prev) > 0 {
		s.dayLocked(req.Date).Active = true
		s.dirty()
	}
	httpx.JSON(w, 200, map[string]any{"date": req.Date, "previous": prev, "present": present, "total": len(s.st.Roster)})
}

// POST /classroom/api/remote/register/restore {date, marks: {id: "P"|"A"|""}} puts marks back (the undo of register/all).
func (s *Server) rRegisterRestore(w http.ResponseWriter, r *http.Request, body []byte) {
	var req struct {
		Date  string
		Marks map[string]string
	}
	if !decodeBody(body, &req) || !validDate(req.Date) || len(req.Marks) > 200 {
		httpx.Error(w, 400, "bad_request")
		return
	}
	for _, m := range req.Marks {
		if m != "P" && m != "A" && m != "" {
			httpx.Error(w, 400, "bad_request")
			return
		}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.st.Register[req.Date] == nil {
		s.st.Register[req.Date] = map[string]string{}
	}
	for id, m := range req.Marks {
		if s.rosterName(id) == "" {
			continue
		}
		if m == "" {
			delete(s.st.Register[req.Date], id)
		} else {
			s.st.Register[req.Date][id] = m
		}
	}
	s.dirty()
	present := 0
	for _, st := range s.st.Roster {
		if p, _, _ := s.presentLocked(req.Date, st.ID); p {
			present++
		}
	}
	httpx.JSON(w, 200, map[string]any{"date": req.Date, "present": present, "total": len(s.st.Roster)})
}

// classDaysLocked lists the days in [from, to] when the class met (the PCs were used, or the register was marked).
func (s *Server) classDaysLocked(from, to time.Time) []string {
	var out []string
	for d := from; !d.After(to); d = d.AddDate(0, 0, 1) {
		k := d.Format("2006-01-02")
		if (s.st.Days[k] != nil && s.st.Days[k].Active) || len(s.st.Register[k]) > 0 {
			out = append(out, k)
		}
	}
	return out
}

func csvBytes(rows [][]string) []byte {
	var b bytes.Buffer
	b.WriteString("\ufeff") // so spreadsheet programs read Hindi names as UTF-8
	cw := csv.NewWriter(&b)
	cw.UseCRLF = true
	for _, r := range rows {
		// Guard against formula injection in spreadsheet programs.
		for i, c := range r {
			if c != "" && strings.ContainsRune("=+-@\t\r", rune(c[0])) {
				r[i] = "'" + c
			}
		}
		cw.Write(r)
	}
	cw.Flush()
	return b.Bytes()
}

func sendCSV(w http.ResponseWriter, name string, data []byte) {
	httpx.Secure(w)
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="`+name+`"`)
	w.Header().Set("Cache-Control", "no-store")
	w.Write(data)
}

func safeFile(s string) string {
	s = strings.Map(func(r rune) rune {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-' {
			return r
		}
		if r == ' ' || r == '_' {
			return '-'
		}
		return -1
	}, s)
	if s == "" {
		return "class"
	}
	return strings.ToLower(s)
}

// GET /classroom/api/remote/register.csv?month=YYYY-MM: one row per student, one column per class day (P or A).
func (s *Server) rRegisterCSV(w http.ResponseWriter, r *http.Request, _ []byte) {
	month := r.URL.Query().Get("month")
	s.mu.Lock()
	defer s.mu.Unlock()
	if month == "" {
		month = s.today()[:7]
	}
	start, err := time.ParseInLocation("2006-01", month, s.now().Location())
	if err != nil {
		httpx.Error(w, 400, "bad_month")
		return
	}
	days := s.classDaysLocked(start, start.AddDate(0, 1, -1))
	head := []string{"Roll", "Name"}
	head = append(head, days...)
	head = append(head, "Days present", "Class days")
	rows := [][]string{head}
	for _, st := range s.st.Roster {
		row := []string{st.Roll, st.Name}
		n := 0
		for _, d := range days {
			if p, _, _ := s.presentLocked(d, st.ID); p {
				row = append(row, "P")
				n++
			} else {
				row = append(row, "A")
			}
		}
		row = append(row, itoa(n), itoa(len(days)))
		rows = append(rows, row)
	}
	sendCSV(w, "register-"+safeFile(s.st.ClassName)+"-"+month+".csv", csvBytes(rows))
}

func itoa(n int) string { return strconv.Itoa(n) }

// ---- the weekly summary for the head teacher: class totals only, no names ----

type daySummary struct {
	Date       string   `json:"date"`
	Met        bool     `json:"met"`
	PresentPct *float64 `json:"present_pct"`
	Shows      int      `json:"shows"`
	Quizzes    int      `json:"quizzes"`
	ScorePct   *float64 `json:"score_pct"`
}

func round1(f float64) float64 { return math.Round(f*10) / 10 }

func (s *Server) summaryLocked(week string) (map[string]any, string) {
	ref, err := time.ParseInLocation("2006-01-02", week, s.now().Location())
	if week == "" {
		ref, err = s.now(), nil
	}
	if err != nil {
		return nil, "bad_date"
	}
	off := (int(ref.Weekday()) + 6) % 7 // Monday is the first day
	mon := time.Date(ref.Year(), ref.Month(), ref.Day()-off, 0, 0, 0, 0, ref.Location())
	var days []daySummary
	met, shows, quizzes := 0, 0, 0
	var presSum, scoreSum float64
	presN, scoreN := 0, 0
	lessons := []string{}
	for i := 0; i < 7; i++ {
		k := mon.AddDate(0, 0, i).Format("2006-01-02")
		ds := daySummary{Date: k}
		d := s.st.Days[k]
		if (d != nil && d.Active) || len(s.st.Register[k]) > 0 {
			ds.Met = true
			met++
			if len(s.st.Roster) > 0 {
				p := 0
				for _, st := range s.st.Roster {
					if ok, _, _ := s.presentLocked(k, st.ID); ok {
						p++
					}
				}
				v := round1(100 * float64(p) / float64(len(s.st.Roster)))
				ds.PresentPct = &v
				presSum += v
				presN++
			}
		}
		if d != nil {
			ds.Shows, ds.Quizzes = d.Shows, d.Quizzes
			shows += d.Shows
			quizzes += d.Quizzes
			if d.ScoreN > 0 {
				v := round1(d.ScorePctSum / float64(d.ScoreN))
				ds.ScorePct = &v
				scoreSum += d.ScorePctSum
				scoreN += d.ScoreN
			}
			for _, l := range d.Lessons {
				if !contains(lessons, l) {
					lessons = append(lessons, l)
				}
			}
		}
		days = append(days, ds)
	}
	var avgPres, avgScore any
	if presN > 0 {
		avgPres = round1(presSum / float64(presN))
	}
	if scoreN > 0 {
		avgScore = round1(scoreSum / float64(scoreN))
	}
	return map[string]any{"class_name": s.st.ClassName, "week_start": mon.Format("2006-01-02"),
		"week_end": mon.AddDate(0, 0, 6).Format("2006-01-02"), "students": len(s.st.Roster), "days_met": met,
		"shows": shows, "quizzes": quizzes, "avg_present_pct": avgPres, "avg_score_pct": avgScore,
		"lessons": lessons, "days": days, "pcs": len(s.st.Agents)}, ""
}

func (s *Server) rSummary(w http.ResponseWriter, r *http.Request, _ []byte) {
	s.mu.Lock()
	defer s.mu.Unlock()
	sum, msg := s.summaryLocked(r.URL.Query().Get("week"))
	if msg != "" {
		httpx.Error(w, 400, msg)
		return
	}
	httpx.JSON(w, 200, sum)
}

func (s *Server) rSummaryCSV(w http.ResponseWriter, r *http.Request, _ []byte) {
	s.mu.Lock()
	defer s.mu.Unlock()
	sum, msg := s.summaryLocked(r.URL.Query().Get("week"))
	if msg != "" {
		httpx.Error(w, 400, msg)
		return
	}
	f := func(p *float64) string {
		if p == nil {
			return ""
		}
		return jsonFloat(*p)
	}
	rows := [][]string{{"Date", "Class met", "Present %", "Pages shown", "Quizzes", "Average quiz score %"}}
	for _, d := range sum["days"].([]daySummary) {
		met := "no"
		if d.Met {
			met = "yes"
		}
		rows = append(rows, []string{d.Date, met, f(d.PresentPct), itoa(d.Shows), itoa(d.Quizzes), f(d.ScorePct)})
	}
	sendCSV(w, "summary-"+safeFile(s.st.ClassName)+"-"+sum["week_start"].(string)+".csv", csvBytes(rows))
}

func jsonFloat(f float64) string { b, _ := json.Marshal(f); return string(b) }
