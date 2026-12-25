package server

import (
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"

	"github.com/roshanasingh4/khoj-os/web/internal/books"
)

// serveBooks answers /api/books/*: getting NCERT books onto the device and storing the index built on it.
func (s *Server) serveBooks(w http.ResponseWriter, r *http.Request) {
	st := s.cfg.BookStore
	if st == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "unavailable"})
		return
	}
	switch r.Method + " " + r.URL.Path {
	case "GET /api/books/status":
		writeJSON(w, http.StatusOK, st.Status())
	case "POST /api/books/download":
		var body struct {
			Classes []int  `json:"classes"`
			Source  string `json:"source"`
		}
		if !readJSON(w, r, &body) {
			return
		}
		if len(body.Classes) == 0 {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid"})
			return
		}
		if err := st.Download(body.Classes, body.Source); err != nil {
			if errors.Is(err, books.ErrBusy) {
				writeJSON(w, http.StatusConflict, map[string]string{"error": "busy"})
			} else {
				writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid"})
			}
			return
		}
		writeJSON(w, http.StatusAccepted, st.Status())
	case "POST /api/books/cancel":
		st.Cancel()
		writeJSON(w, http.StatusOK, st.Status())
	case "POST /api/books/remove":
		var body struct {
			Classes []int `json:"classes"`
		}
		if !readJSON(w, r, &body) {
			return
		}
		if err := st.Remove(body.Classes); err != nil {
			s.log.Printf("books remove: %v", err)
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed"})
			return
		}
		writeJSON(w, http.StatusOK, st.Status())
	case "POST /api/books/import":
		// The body is the file itself. A custom header is required: a cross-site page can't send it without a
		// CORS preflight, which khoj-web never answers.
		if r.Header.Get("X-Khoj-Import") == "" {
			writeJSON(w, http.StatusForbidden, map[string]string{"error": "header_required"})
			return
		}
		name := r.URL.Query().Get("name")
		res, err := st.Import(http.MaxBytesReader(w, r.Body, 2<<30), name)
		if err != nil {
			s.log.Printf("books import: %v", err)
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed"})
			return
		}
		writeJSON(w, http.StatusOK, res)
	case "GET /api/books/pending":
		writeJSON(w, http.StatusOK, st.Pending())
	case "POST /api/books/indexed":
		mt, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
		if mt != "application/json" {
			writeJSON(w, http.StatusUnsupportedMediaType, map[string]string{"error": "json_required"})
			return
		}
		var ci books.ChapterIndex
		if err := json.NewDecoder(io.LimitReader(r.Body, 64<<20)).Decode(&ci); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "bad_json"})
			return
		}
		if err := st.SaveChapter(ci); err != nil {
			if books.IsInvalid(err) {
				writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid"})
			} else {
				s.log.Printf("books indexed: %v", err)
				writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed"})
			}
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"state": "ok"})
	default:
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "not_found"})
	}
}
