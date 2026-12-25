package teacher

import (
	"net/http"
	"strings"

	"github.com/roshanasingh4/khoj-os/classroom/internal/httpx"
	"github.com/roshanasingh4/khoj-os/classroom/internal/qr"
)

// The display is the teacher screen: the teacher PC's own kiosk (khoj-web proxies /api/classroom/teacher/ to it),
// or the hub's screen. It is on loopback only, because it shows the QR code that makes a phone the remote.

var displayOrigins = map[string]bool{
	"http://127.0.0.1:8730": true, "http://localhost:8730": true,
	"http://127.0.0.1:8745": true, "http://localhost:8745": true,
}

func qrSVG(s string) string {
	c, err := qr.Encode([]byte(s))
	if err != nil {
		return ""
	}
	return c.SVG()
}

// joinQR is the QR code a student's phone scans to join the live quiz: the join page with the code filled in.
func joinQR(live map[string]any) string {
	return qrSVG(live["join_url"].(string) + "?code=" + live["join_code"].(string))
}

// DisplayHandler serves the loopback API (and, for the CI and the hub's own screen, the static pages).
func (s *Server) DisplayHandler() http.Handler {
	m := http.NewServeMux()
	m.Handle("GET /classroom/", httpx.Static("/classroom/", s.cfg.WWW))
	m.Handle("GET /shared/", httpx.Static("/shared/", s.cfg.Shared))
	m.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/classroom/display/", http.StatusFound)
	})
	m.HandleFunc("GET /api/classroom/teacher/display", s.dDisplay)
	m.HandleFunc("POST /api/classroom/teacher/connect", s.dConnect)
	m.HandleFunc("POST /api/classroom/teacher/phones/forget", s.dForgetPhones)
	m.HandleFunc("POST /api/classroom/teacher/pairing", s.dPairing)
	m.HandleFunc("GET /api/classroom/teacher/quiz/print", func(w http.ResponseWriter, r *http.Request) { s.rQuizPrint(w, r, nil) })
	m.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) { httpx.Error(w, 404, "not_found") })
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !s.cfg.Dev {
			if !httpx.IsLoopbackHost(r.Host) {
				httpx.Error(w, 421, "forbidden_host")
				return
			}
			if o := r.Header.Get("Origin"); o != "" && !displayOrigins[o] {
				httpx.Error(w, 403, "forbidden_origin")
				return
			}
		}
		if r.Method == http.MethodPost && !httpx.IsJSON(r) {
			httpx.Error(w, 415, "unsupported_media_type")
			return
		}
		m.ServeHTTP(w, r)
	})
}

func (s *Server) displayLocked() map[string]any {
	if len(s.st.Phones) == 0 && (s.claim == nil || s.now().After(s.claim.until)) {
		s.newClaimLocked() // no phone yet: be ready to scan
	}
	var remote any
	if u := s.claimURLLocked(); u != "" {
		remote = map[string]any{"url": u, "qr_svg": qrSVG(u), "until": s.claim.until}
	}
	var quiz any
	if live := s.liveLocked(); live != nil {
		live["join_qr_svg"] = joinQR(live)
		quiz = live
	}
	seats := s.seatsLocked()
	on := 0
	for _, v := range seats {
		if v.Online {
			on++
		}
	}
	join := s.BaseURL() + "/classroom/join/"
	return map[string]any{"class_name": s.st.ClassName, "class_id": s.classID, "base_url": s.BaseURL(),
		"pairing": s.pairingViewLocked(), "phones": len(s.st.Phones), "seats": seats, "seats_online": on,
		"remote": remote, "quiz": quiz, "join_url": join, "host": strings.TrimPrefix(s.BaseURL(), "http://")}
}

func (s *Server) dDisplay(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	httpx.JSON(w, 200, s.displayLocked())
}

// POST connect: show a fresh QR code for another phone.
func (s *Server) dConnect(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.newClaimLocked()
	httpx.JSON(w, 200, s.displayLocked())
}

// POST phones/forget: disconnect every phone (for example when a QR code was seen by someone else).
func (s *Server) dForgetPhones(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.st.Phones = map[string]*Phone{}
	s.recent = map[string]map[uint64]bool{}
	s.claim = nil
	storeSave(s)
	httpx.JSON(w, 200, s.displayLocked())
}

func (s *Server) dPairing(w http.ResponseWriter, r *http.Request) {
	var req struct{ Open bool }
	if httpx.Decode(r, 1<<10, &req) != nil {
		httpx.Error(w, 400, "bad_request")
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if req.Open {
		s.openPairingLocked()
	} else {
		s.closePairingLocked()
	}
	httpx.JSON(w, 200, s.displayLocked())
}
