package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"io"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/roshanasingh4/khoj-os/beta/report"
	"github.com/roshanasingh4/khoj-os/beta/scrub"
)

// prepared is a report the person has been shown. Send and Save use these exact bytes, so what was shown is what
// leaves the computer.
type prepared struct {
	payload []byte
	sum     string
	at      time.Time
	// personal: the report holds the person's own words or a picture. Those leave the computer only after a guardian
	// (or the school admin) enters the PIN on the check step: consent at the moment of sending (compliance B1). The
	// category and the scrubbed system report need no PIN.
	personal bool
}

const (
	preparedTTL = 45 * time.Minute
	maxPrepared = 4
)

type prepareRequest struct {
	Category      string             `json:"category"`
	Role          string             `json:"role"`
	HowOften      string             `json:"how_often"`
	Language      string             `json:"language"`
	Description   string             `json:"description"`
	IncludeSystem bool               `json:"include_system"`
	Screenshot    *report.Screenshot `json:"screenshot"`
	// The person ticked "I have looked at this picture" (required with a screenshot).
	ScreenshotConsent bool `json:"screenshot_consent"`
}

func (s *Server) serveFeedback(w http.ResponseWriter, r *http.Request, rest string) {
	switch {
	case rest == "config" && r.Method == http.MethodGet:
		p := s.policy(r.Context())
		writeJSON(w, 200, map[string]any{
			"sending":           s.cfg.FeedbackURL != "",
			"exam_mode":         p.examMode(),
			"mode":              modeOf(p),
			"categories":        report.Categories,
			"max_description":   report.MaxDescription,
			"max_screenshot_px": report.MaxScreenshotPx,
		})
	case rest == "prepare" && r.Method == http.MethodPost:
		s.prepare(w, r)
	case rest == "send" && r.Method == http.MethodPost:
		s.send(w, r)
	case rest == "file" && r.Method == http.MethodPost:
		s.file(w, r)
	case rest == "send-file" && r.Method == http.MethodPost:
		s.sendFile(w, r)
	case rest == "discard" && r.Method == http.MethodPost:
		var req struct {
			ID string `json:"id"`
		}
		_ = decodeBody(r, 1<<10, &req)
		s.mu.Lock()
		delete(s.prepared, req.ID)
		s.mu.Unlock()
		w.WriteHeader(http.StatusNoContent)
	default:
		fail(w, http.StatusNotFound, "not_found")
	}
}

func modeOf(p *policyState) string {
	if p != nil && p.Mode == "school" {
		return "school"
	}
	return "home"
}

func newID() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	b[6] = b[6]&0x0f | 0x40
	b[8] = b[8]&0x3f | 0x80
	h := hex.EncodeToString(b[:])
	return h[:8] + "-" + h[8:12] + "-" + h[12:16] + "-" + h[16:20] + "-" + h[20:]
}

func (s *Server) prepare(w http.ResponseWriter, r *http.Request) {
	var req prepareRequest
	if err := decodeBody(r, report.MaxPayload, &req); err != nil {
		fail(w, http.StatusBadRequest, "bad_request")
		return
	}
	ctx := r.Context()
	p := s.policy(ctx)
	if p.examMode() {
		fail(w, http.StatusForbidden, "exam_mode")
		return
	}
	if req.Screenshot != nil && !req.ScreenshotConsent {
		fail(w, http.StatusBadRequest, "screenshot_consent")
		return
	}
	sc := s.scrubber(ctx, p)
	hidden := scrub.Counts{}
	desc, c := sc.UserText(strings.TrimSpace(req.Description))
	hidden.Add(c)
	if !slices.Contains(report.Languages, req.Language) {
		req.Language = "en"
	}
	f := &report.Feedback{
		Schema: report.Schema, Kind: report.KindFeedback, ID: newID(),
		Created:  s.now().Truncate(time.Minute).Format(time.RFC3339),
		Category: req.Category, Role: req.Role, HowOften: req.HowOften, Language: req.Language,
		Description: desc, Hidden: hidden,
	}
	if req.Screenshot != nil {
		shot, err := cleanImage(req.Screenshot)
		if err != nil {
			fail(w, http.StatusBadRequest, report.Code(err))
			return
		}
		f.Screenshot = shot
	}
	if req.IncludeSystem {
		f.System = s.systemReport(ctx, p, sc, hidden)
	}
	for k, v := range hidden {
		if v == 0 {
			delete(hidden, k)
		}
	}
	if err := f.Validate(); err != nil {
		fail(w, http.StatusBadRequest, report.Code(err))
		return
	}
	payload, err := json.Marshal(f)
	if err != nil {
		fail(w, http.StatusInternalServerError, "failed")
		return
	}
	sum := sha256.Sum256(payload)
	pr := &prepared{payload: payload, sum: hex.EncodeToString(sum[:]), at: s.now(),
		personal: strings.TrimSpace(f.Description) != "" || f.Screenshot != nil}
	s.mu.Lock()
	for id, old := range s.prepared {
		if s.now().Sub(old.at) > preparedTTL {
			delete(s.prepared, id)
		}
	}
	for len(s.prepared) >= maxPrepared {
		var oldest string
		for id, old := range s.prepared {
			if oldest == "" || old.at.Before(s.prepared[oldest].at) {
				oldest = id
			}
		}
		delete(s.prepared, oldest)
	}
	s.prepared[f.ID] = pr
	s.mu.Unlock()
	writeJSON(w, 200, map[string]any{"id": f.ID, "sha256": pr.sum, "bytes": len(payload),
		"payload": json.RawMessage(payload), "file_name": fileName(f), "needs_consent": pr.personal})
}

// consent checks the guardian (or school admin) PIN with khoj-policyd when a report holds words or a picture.
// It writes the error itself and returns false when the report may not leave the computer.
func (s *Server) consent(w http.ResponseWriter, r *http.Request, personal bool, pin string) bool {
	if !personal {
		return true
	}
	if strings.TrimSpace(pin) == "" {
		fail(w, http.StatusForbidden, "consent_required")
		return false
	}
	status, body, err := s.localPost(r.Context(), http.MethodPost, s.cfg.Policyd+"/v1/pin/check",
		map[string]string{"guardian_pin": pin})
	if err != nil {
		fail(w, http.StatusServiceUnavailable, "policyd_unavailable")
		return false
	}
	if status != 204 && status != 200 {
		passThrough(w, status, body) // pin_wrong (attempts_left), rate_limited (retry_after)
		return false
	}
	return true
}

func personalPayload(payload []byte) bool {
	f, err := report.DecodeFeedback(payload)
	return err != nil || strings.TrimSpace(f.Description) != "" || f.Screenshot != nil
}

func fileName(f *report.Feedback) string {
	day := f.Created
	if len(day) >= 10 {
		day = day[:10]
	}
	return fmt.Sprintf("khoj-feedback-%s-%s.json", day, f.ID[:8])
}

// cleanImage decodes the picture and encodes it again, so nothing but pixels is sent (no EXIF, no text chunks,
// no camera or place data).
func cleanImage(in *report.Screenshot) (*report.Screenshot, error) {
	raw, err := in.Bytes()
	if err != nil {
		return nil, err
	}
	cfg, format, err := image.DecodeConfig(bytes.NewReader(raw))
	if err != nil || cfg.Width > report.MaxScreenshotPx || cfg.Height > report.MaxScreenshotPx {
		return nil, report.ErrBad("bad_screenshot")
	}
	img, _, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		return nil, report.ErrBad("bad_screenshot")
	}
	var buf bytes.Buffer
	typ := "image/png"
	if format == "jpeg" {
		typ = "image/jpeg"
		err = jpeg.Encode(&buf, img, &jpeg.Options{Quality: 85})
	} else {
		err = (&png.Encoder{CompressionLevel: png.BestCompression}).Encode(&buf, img)
	}
	if err != nil || buf.Len() > report.MaxScreenshot {
		return nil, report.ErrBad("screenshot_too_large")
	}
	b := img.Bounds()
	return &report.Screenshot{Type: typ, Width: b.Dx(), Height: b.Dy(),
		Data: base64.StdEncoding.EncodeToString(buf.Bytes())}, nil
}

func (s *Server) takePrepared(id, sum string) *prepared {
	s.mu.Lock()
	defer s.mu.Unlock()
	pr := s.prepared[id]
	if pr == nil || pr.sum != sum || s.now().Sub(pr.at) > preparedTTL {
		return nil
	}
	return pr
}

func (s *Server) send(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID     string `json:"id"`
		SHA256 string `json:"sha256"`
		PIN    string `json:"guardian_pin"`
	}
	if err := decodeBody(r, 1<<10, &req); err != nil {
		fail(w, http.StatusBadRequest, "bad_request")
		return
	}
	if s.policy(r.Context()).examMode() {
		fail(w, http.StatusForbidden, "exam_mode")
		return
	}
	pr := s.takePrepared(req.ID, req.SHA256)
	if pr == nil {
		fail(w, http.StatusNotFound, "not_prepared")
		return
	}
	if !s.consent(w, r, pr.personal, req.PIN) {
		return
	}
	status, body := s.forward(r.Context(), "/v1/feedback", "device", pr.payload)
	if status == 200 || status == 201 {
		s.mu.Lock()
		delete(s.prepared, req.ID)
		s.mu.Unlock()
	}
	passThrough(w, status, body)
}

// forward posts a payload to the receiver and turns its answer into ours:
// 200 { "sent": true, "issue": n|null, "duplicate": bool }, or an error code the page explains.
func (s *Server) forward(ctx context.Context, path, via string, payload []byte) (int, []byte) {
	errBody := func(code string) []byte { b, _ := json.Marshal(map[string]string{"error": code}); return b }
	if s.cfg.FeedbackURL == "" {
		return http.StatusServiceUnavailable, errBody("not_configured")
	}
	ctx, cancel := context.WithTimeout(ctx, 90*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.cfg.FeedbackURL+path, bytes.NewReader(payload))
	if err != nil {
		return http.StatusServiceUnavailable, errBody("not_configured")
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Khoj-Via", via)
	req.Header.Set("User-Agent", "khoj-beta/1")
	res, err := s.out.Do(req)
	if err != nil {
		return http.StatusBadGateway, errBody("offline")
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(io.LimitReader(res.Body, 64<<10))
	var ans struct {
		Issue     *int   `json:"issue"`
		Duplicate bool   `json:"duplicate"`
		Error     string `json:"error"`
	}
	_ = json.Unmarshal(b, &ans)
	switch {
	case res.StatusCode == 200 || res.StatusCode == 201:
		out, _ := json.Marshal(map[string]any{"sent": true, "issue": ans.Issue, "duplicate": ans.Duplicate})
		return 200, out
	case res.StatusCode == 429:
		return 429, errBody("rate_limited")
	case res.StatusCode >= 400 && res.StatusCode < 500 && ans.Error != "":
		return 422, errBody("rejected_" + safeCode(ans.Error))
	default:
		return http.StatusBadGateway, errBody("receiver_error")
	}
}

func safeCode(c string) string {
	var b strings.Builder
	for _, r := range c {
		if r >= 'a' && r <= 'z' || r == '_' {
			b.WriteRune(r)
		}
		if b.Len() >= 30 {
			break
		}
	}
	return b.String()
}

// file returns the prepared report as a file for a USB stick. POST, so the PIN is never in an address.
func (s *Server) file(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID     string `json:"id"`
		SHA256 string `json:"sha256"`
		PIN    string `json:"guardian_pin"`
	}
	if err := decodeBody(r, 1<<10, &req); err != nil {
		fail(w, http.StatusBadRequest, "bad_request")
		return
	}
	if s.policy(r.Context()).examMode() {
		fail(w, http.StatusForbidden, "exam_mode")
		return
	}
	pr := s.takePrepared(req.ID, req.SHA256)
	if pr == nil {
		fail(w, http.StatusNotFound, "not_prepared")
		return
	}
	if !s.consent(w, r, pr.personal, req.PIN) {
		return
	}
	f, err := report.DecodeFeedback(pr.payload)
	if err != nil {
		fail(w, http.StatusInternalServerError, "failed")
		return
	}
	b, err := report.NewFile(pr.payload)
	if err != nil {
		fail(w, http.StatusInternalServerError, "failed")
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Disposition", `attachment; filename="`+fileName(f)+`"`)
	_, _ = w.Write(b)
}

// sendFile sends a report saved earlier (from a USB stick): the page has already shown it to the person. Body:
// { "file": <the file's text>, "guardian_pin"? }. Words or a picture need this computer's PIN too.
func (s *Server) sendFile(w http.ResponseWriter, r *http.Request) {
	var req struct {
		File string `json:"file"`
		PIN  string `json:"guardian_pin"`
	}
	if err := decodeBody(r, 2*(report.MaxPayload+64<<10), &req); err != nil {
		fail(w, http.StatusBadRequest, "bad_request")
		return
	}
	payload, err := report.ReadFile([]byte(req.File))
	if err != nil {
		fail(w, http.StatusBadRequest, report.Code(err))
		return
	}
	if _, err := report.DecodeFeedback(payload); err != nil {
		fail(w, http.StatusBadRequest, report.Code(err))
		return
	}
	if s.policy(r.Context()).examMode() {
		fail(w, http.StatusForbidden, "exam_mode")
		return
	}
	if !s.consent(w, r, personalPayload(payload), req.PIN) {
		return
	}
	status, body := s.forward(r.Context(), "/v1/feedback", "usb", payload)
	passThrough(w, status, body)
}
