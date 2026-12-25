package server

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"

	"github.com/roshanasingh4/khoj-os/web/internal/system"
)

// System is what /api/system/* needs. system.Linux is the real one; tests use a fake.
type System interface {
	Status(ctx context.Context) system.Status
	WiFiNetworks(ctx context.Context) (system.WiFi, error)
	WiFiConnect(ctx context.Context, ssid, password string) error
	WiFiForget(ctx context.Context, ssid string) error
	SetVolume(ctx context.Context, percent *int, muted *bool) (system.Volume, error)
	PowerAction(ctx context.Context, action string) error
}

func (s *Server) serveSystem(w http.ResponseWriter, r *http.Request) {
	if s.cfg.System == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "unavailable"})
		return
	}
	sys := s.cfg.System
	route := r.Method + " " + r.URL.Path
	switch route {
	case "GET /api/system/status", "HEAD /api/system/status":
		writeJSON(w, http.StatusOK, sys.Status(r.Context()))
	case "GET /api/system/wifi", "HEAD /api/system/wifi":
		wifi, err := sys.WiFiNetworks(r.Context())
		if err != nil {
			s.systemError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, wifi)
	case "POST /api/system/wifi/connect":
		var body struct {
			SSID     string `json:"ssid"`
			Password string `json:"password"`
		}
		if !readJSON(w, r, &body) {
			return
		}
		if err := sys.WiFiConnect(r.Context(), body.SSID, body.Password); err != nil {
			s.systemError(w, err)
			return
		}
		writeJSON(w, http.StatusAccepted, map[string]string{"state": "connecting"})
	case "POST /api/system/wifi/forget":
		var body struct {
			SSID string `json:"ssid"`
		}
		if !readJSON(w, r, &body) {
			return
		}
		if err := sys.WiFiForget(r.Context(), body.SSID); err != nil {
			s.systemError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"state": "forgotten"})
	case "POST /api/system/volume":
		var body struct {
			Percent *int  `json:"percent"`
			Muted   *bool `json:"muted"`
		}
		if !readJSON(w, r, &body) {
			return
		}
		v, err := sys.SetVolume(r.Context(), body.Percent, body.Muted)
		if err != nil {
			s.systemError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, v)
	case "POST /api/system/power":
		var body struct {
			Action string `json:"action"`
		}
		if !readJSON(w, r, &body) {
			return
		}
		if body.Action != "poweroff" && body.Action != "reboot" {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid"})
			return
		}
		if err := sys.PowerAction(r.Context(), body.Action); err != nil {
			s.systemError(w, err)
			return
		}
		writeJSON(w, http.StatusAccepted, map[string]string{"state": "ok"})
	default:
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "not_found"})
	}
}

// readJSON needs Content-Type: application/json. Besides being correct, a cross-site form can't send that type
// without a CORS preflight, which khoj-web never answers.
func readJSON(w http.ResponseWriter, r *http.Request, v any) bool {
	mt, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if mt != "application/json" {
		writeJSON(w, http.StatusUnsupportedMediaType, map[string]string{"error": "json_required"})
		return false
	}
	dec := json.NewDecoder(io.LimitReader(r.Body, 4096))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "bad_json"})
		return false
	}
	return true
}

func (s *Server) systemError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, system.ErrInvalid):
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid"})
	case errors.Is(err, system.ErrNotFound):
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "not_found"})
	case errors.Is(err, system.ErrDenied):
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "denied"})
	case errors.Is(err, system.ErrUnavailable):
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "unavailable"})
	default:
		s.log.Printf("system: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed"})
	}
}
