package server

import (
	"encoding/json"
	"errors"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
)

// A11y is the OS-wide high contrast and large text setting (docs/contracts.md "Reading layer"), one for everyone on
// the computer, like a screen setting. The reading layer's theme.js, its extension and the desktop's quick settings
// follow it.
type A11y struct {
	Contrast *bool `json:"contrast"`
	Large    *bool `json:"large"`
}

func (s *Server) readA11y() (A11y, error) {
	f, fa := false, false
	a := A11y{Contrast: &f, Large: &fa}
	if s.cfg.A11yState == "" {
		return a, nil
	}
	b, err := os.ReadFile(s.cfg.A11yState)
	if errors.Is(err, fs.ErrNotExist) {
		return a, nil
	}
	if err != nil {
		return a, err
	}
	var got A11y
	if json.Unmarshal(b, &got) == nil {
		if got.Contrast != nil {
			a.Contrast = got.Contrast
		}
		if got.Large != nil {
			a.Large = got.Large
		}
	}
	return a, nil
}

// serveA11y answers GET and PUT /api/system/a11y. PUT takes { "contrast"?: bool, "large"?: bool } and returns the
// whole setting. The file is written under a temporary name, then renamed.
func (s *Server) serveA11y(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet, http.MethodHead:
		a, err := s.readA11y()
		if err != nil {
			s.log.Printf("a11y: %v", err)
		}
		writeJSON(w, http.StatusOK, a)
	case http.MethodPut:
		if s.cfg.A11yState == "" {
			writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "unavailable"})
			return
		}
		var body A11y
		if !readJSON(w, r, &body) {
			return
		}
		s.a11yMu.Lock()
		defer s.a11yMu.Unlock()
		a, _ := s.readA11y()
		if body.Contrast != nil {
			a.Contrast = body.Contrast
		}
		if body.Large != nil {
			a.Large = body.Large
		}
		b, _ := json.Marshal(a)
		tmp := s.cfg.A11yState + ".tmp"
		if err := os.MkdirAll(filepath.Dir(s.cfg.A11yState), 0o755); err != nil {
			s.log.Printf("a11y: %v", err)
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "save_failed"})
			return
		}
		if err := os.WriteFile(tmp, append(b, '\n'), 0o644); err != nil || os.Rename(tmp, s.cfg.A11yState) != nil {
			s.log.Printf("a11y: save failed: %v", err)
			os.Remove(tmp)
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "save_failed"})
			return
		}
		writeJSON(w, http.StatusOK, a)
	default:
		w.Header().Set("Allow", "GET, HEAD, PUT")
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method_not_allowed"})
	}
}
