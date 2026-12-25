package server

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/roshanasingh4/khoj-os/exam/internal/model"
)

// The school dashboard's calls (school/, docs/contracts.md "What school/ reads from other components"), under
// /api/exam/v1/admin/. They use a token the school admin makes with the scope "school"; the dashboard acts as a
// school admin for profiles, papers and creating exams, and sees class figures only, never a student's marks.

const ScopeSchool = "school"

func (s *Server) schoolRoutes(m *http.ServeMux) {
	m.HandleFunc("GET /api/exam/v1/admin/profiles", s.schoolAuthed(s.listProfiles))
	m.HandleFunc("PUT /api/exam/v1/admin/profiles/{id}", s.schoolAuthed(s.putProfile))
	m.HandleFunc("GET /api/exam/v1/admin/papers", s.schoolAuthed(s.listPapers))
	m.HandleFunc("GET /api/exam/v1/admin/exams", s.schoolAuthed(s.listExams))
	m.HandleFunc("POST /api/exam/v1/admin/exams", s.schoolAuthed(s.schoolCreateExam))
	m.HandleFunc("GET /api/exam/v1/admin/exams/{id}/summary", s.schoolAuthed(s.schoolSummary))
}

// tokenFor returns the token named by the Authorization header. Callers hold s.mu.
func (s *Server) tokenFor(r *http.Request) *Token {
	tok, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	if !ok || len(tok) < 16 {
		return nil
	}
	sum := sha256.Sum256([]byte(tok))
	return s.cfg.Tokens[hex.EncodeToString(sum[:])]
}

func (s *Server) schoolAuthed(fn func(http.ResponseWriter, *http.Request, *User)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		defer s.mu.Unlock()
		t := s.tokenFor(r)
		if t == nil || t.Scope != ScopeSchool {
			jsonErr(w, http.StatusUnauthorized, "unauthorized")
			return
		}
		fn(w, r, &User{Name: "school:" + t.Name, Role: RoleAdmin})
	}
}

func (s *Server) schoolCreateExam(w http.ResponseWriter, r *http.Request, u *User) {
	var in struct {
		ID        string          `json:"id"`
		Title     json.RawMessage `json:"title"` // "text" or { "en", "hi" }
		PaperID   string          `json:"paper_id"`
		ProfileID string          `json:"profile_id"`
		Lab       string          `json:"lab"` // a seat plan id
		StartsAt  *time.Time      `json:"starts_at"`
		Seats     []model.Seat    `json:"seats"`
		Grading   string          `json:"grading"`
	}
	if readJSON(r, &in) != nil {
		jsonErr(w, 400, "bad_request")
		return
	}
	req := examReq{ID: in.ID, PaperID: in.PaperID, ProfileID: in.ProfileID, SeatPlanID: in.Lab, Grading: in.Grading,
		StartsAt: in.StartsAt, Seats: in.Seats}
	if len(in.Title) > 0 {
		var t string
		if json.Unmarshal(in.Title, &t) == nil {
			req.Title = model.Text{En: t}
		} else if json.Unmarshal(in.Title, &req.Title) != nil {
			jsonErr(w, 400, "bad_request", "message", "title is a string or { en, hi }")
			return
		}
	}
	if req.StartsAt != nil && req.StartsAt.Before(s.opt.Now().Add(-time.Minute)) {
		jsonErr(w, 400, "invalid", "message", "starts_at is in the past")
		return
	}
	if e := s.makeExam(w, u, req); e != nil {
		writeJSON(w, 201, map[string]any{"id": e.ID, "state": e.State, "starts_at": e.StartsAt})
	}
}

func (s *Server) schoolSummary(w http.ResponseWriter, r *http.Request, u *User) {
	e := s.exams[r.PathValue("id")]
	if e == nil {
		jsonErr(w, 404, "not_found")
		return
	}
	rep := s.buildReport(e, "none")
	out := map[string]any{"exam_id": e.ID, "title": e.Title, "state": e.State, "students": len(rep.Students), "submitted": 0,
		"mean_pct": nil, "median_pct": nil, "max_pct": nil, "unmarked": rep.Class.Unmarked,
		"bands": map[string]int{"0-33": 0, "33-60": 0, "60-80": 0, "80-100": 0}}
	var pcts []float64
	for _, st := range rep.Students {
		if st.State == "waiting" {
			continue
		}
		pcts = append(pcts, st.Percent)
	}
	for _, a := range e.attempts {
		if a.State == "submitted" {
			out["submitted"] = out["submitted"].(int) + 1
		}
	}
	if len(pcts) > 0 {
		sort.Float64s(pcts)
		out["mean_pct"], out["median_pct"], out["max_pct"] = rep.Class.Mean, rep.Class.Median, pcts[len(pcts)-1]
		bands := out["bands"].(map[string]int)
		for _, p := range pcts {
			switch {
			case p < 33:
				bands["0-33"]++
			case p < 60:
				bands["33-60"]++
			case p < 80:
				bands["60-80"]++
			default:
				bands["80-100"]++
			}
		}
	}
	writeJSON(w, 200, out)
}
