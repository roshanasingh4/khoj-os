package main

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/roshanasingh4/khoj-os/beta/report"
)

// Units this service may start (polkit rule 50-khoj-beta.rules, start only):
//   - khoj-update.service: look for an update now (khoj-update check);
//   - khoj-update-approve.service: a guardian approved the restart (khoj-update approve-reboot), started only after
//     this service checked the PIN with khoj-policyd.
const (
	unitCheck   = "khoj-update.service"
	unitApprove = "khoj-update-approve.service"
)

// UpdatesStatus is GET /api/updates/v1/status.
type UpdatesStatus struct {
	Available     bool    `json:"available"` // khoj-update's status file exists
	Version       string  `json:"version"`
	Commit        string  `json:"commit"`
	Channel       string  `json:"channel"`        // canary, beta or stable
	ChannelSource string  `json:"channel_source"` // policy, update or default
	State         string  `json:"state"`
	Message       *string `json:"message"`
	CheckedAt     *string `json:"checked_at"`
	CheckResult   *string `json:"check_result"`
	UpdatedAt     string  `json:"updated_at"`
	StagedVersion *string `json:"staged_version"`
	Source        *string `json:"source"`
	RebootOK      bool    `json:"reboot_approved"`
	Paused        bool    `json:"paused"`
	NightOnly     bool    `json:"night_only"`
	Mode          string  `json:"mode"`        // home or school
	Linked        bool    `json:"linked"`      // the channel is then set on the dashboard
	ServerName    *string `json:"server_name"` // the linked dashboard's name
	ChangeWith    string  `json:"change_with"` // "guardian_pin", "admin_pin" or "dashboard"
	PolicydOK     bool    `json:"policyd"`     // policyd answered
}

func (s *Server) serveUpdates(w http.ResponseWriter, r *http.Request, rest string) {
	switch {
	case rest == "status" && r.Method == http.MethodGet:
		writeJSON(w, 200, s.updatesStatus(r))
	case rest == "check" && r.Method == http.MethodPost:
		s.checkNow(w, r)
	case rest == "channel" && r.Method == http.MethodPost:
		s.setChannel(w, r)
	case rest == "restart" && r.Method == http.MethodPost:
		s.approveRestart(w, r)
	default:
		fail(w, http.StatusNotFound, "not_found")
	}
}

func (s *Server) updatesStatus(r *http.Request) UpdatesStatus {
	p := s.policy(r.Context())
	u, ok := s.updateStatus()
	ch, src := channelOf(p, u)
	st := UpdatesStatus{Available: ok, Version: "unknown", Channel: ch, ChannelSource: src, State: u.State,
		Message: u.Message, CheckedAt: u.CheckedAt, CheckResult: u.CheckResult, UpdatedAt: u.UpdatedAt,
		StagedVersion: u.StagedVersion, Source: u.Source, RebootOK: u.RebootApproved, Mode: modeOf(p),
		ChangeWith: "guardian_pin", PolicydOK: p != nil}
	st.Version = s.bootedVersion(u)
	if len(u.Booted) >= 12 && isHex(u.Booted[:12]) {
		st.Commit = u.Booted[:12]
	}
	st.Paused, _ = p.flag("updates_paused")
	st.NightOnly, _ = p.flag("update_night_only")
	if p != nil {
		st.Linked, st.ServerName = p.Linked, p.ServerName
	}
	switch {
	case st.Linked:
		st.ChangeWith = "dashboard"
	case st.Mode == "school":
		st.ChangeWith = "admin_pin"
	}
	return st
}

func busy(state string) bool {
	return state == "checking" || state == "downloading" || state == "staging" || state == "rebooting"
}

func (s *Server) startUnit(r *http.Request, unit string) error {
	_, err := run(r.Context(), 15*time.Second, "systemctl", "start", "--no-block", "--no-ask-password", unit)
	return err
}

// checkNow: anyone at the computer may ask for a check. It costs nothing on a stick or a LAN mirror, and khoj-update
// itself keeps off metered connections and honours a guardian's pause.
func (s *Server) checkNow(w http.ResponseWriter, r *http.Request) {
	u, ok := s.updateStatus()
	if !ok {
		fail(w, http.StatusServiceUnavailable, "unavailable")
		return
	}
	if p := s.policy(r.Context()); p != nil {
		if paused, _ := p.flag("updates_paused"); paused {
			fail(w, http.StatusConflict, "paused")
			return
		}
	}
	if busy(u.State) {
		fail(w, http.StatusConflict, "busy")
		return
	}
	if err := s.startUnit(r, unitCheck); err != nil {
		fail(w, http.StatusBadGateway, "failed")
		return
	}
	writeJSON(w, http.StatusAccepted, map[string]string{"state": "checking"})
}

// setChannel changes the policy's update_channel with the guardian (or school admin) PIN. On a linked computer the
// channel is the dashboard's to set (policyd answers 409 linked). Canary needs accept_risk: the page has shown its
// warning and the person ticked it.
func (s *Server) setChannel(w http.ResponseWriter, r *http.Request) {
	var req struct {
		PIN        string `json:"guardian_pin"`
		Channel    string `json:"channel"`
		AcceptRisk bool   `json:"accept_risk"`
	}
	if err := decodeBody(r, 4<<10, &req); err != nil {
		fail(w, http.StatusBadRequest, "bad_request")
		return
	}
	if report.NormalChannel(req.Channel) != req.Channel {
		fail(w, http.StatusBadRequest, "bad_channel")
		return
	}
	if req.Channel == "canary" && !req.AcceptRisk {
		fail(w, http.StatusBadRequest, "canary_not_accepted")
		return
	}
	if req.PIN == "" {
		fail(w, http.StatusUnauthorized, "pin_required")
		return
	}
	p := s.policy(r.Context())
	if p == nil {
		fail(w, http.StatusServiceUnavailable, "policyd_unavailable")
		return
	}
	if p.Linked {
		fail(w, http.StatusConflict, "linked")
		return
	}
	// Preferred: policyd's PUT /v1/update, which changes only the update settings (docs/contracts.md, "OS updates").
	status, body, err := s.localPost(r.Context(), http.MethodPut, s.cfg.Policyd+"/v1/update",
		map[string]any{"guardian_pin": req.PIN, "channel": req.Channel})
	if err == nil && (status == 404 || status == 405) {
		// Until then: the whole policy, as policyd returned it, with the channel changed.
		pol := map[string]any{}
		for k, v := range p.Policy {
			pol[k] = v
		}
		pol["update_channel"] = req.Channel
		status, body, err = s.localPost(r.Context(), http.MethodPut, s.cfg.Policyd+"/v1/policy",
			map[string]any{"guardian_pin": req.PIN, "policy": pol})
	}
	if err != nil {
		fail(w, http.StatusServiceUnavailable, "policyd_unavailable")
		return
	}
	if status/100 != 2 {
		passThrough(w, status, body)
		return
	}
	// Look on the new channel at once (a slower channel never installs an older version: khoj-update waits).
	if u, ok := s.updateStatus(); ok && !busy(u.State) {
		_ = s.startUnit(r, unitCheck)
	}
	st := s.updatesStatus(r)
	if c := report.NormalChannel(st.Channel); c != req.Channel {
		// policyd took the PIN but did not keep the field (an older policyd): say so instead of pretending.
		fail(w, http.StatusConflict, "not_kept")
		return
	}
	writeJSON(w, 200, st)
}

// approveRestart: a staged version starts at the next boot; with the PIN the guardian can let khoj-update restart
// the computer now (it still never restarts in exam mode).
func (s *Server) approveRestart(w http.ResponseWriter, r *http.Request) {
	var req struct {
		PIN string `json:"guardian_pin"`
	}
	if err := decodeBody(r, 1<<10, &req); err != nil {
		fail(w, http.StatusBadRequest, "bad_request")
		return
	}
	if u, _ := s.updateStatus(); u.State != "staged" {
		fail(w, http.StatusConflict, "nothing_staged")
		return
	}
	if req.PIN == "" {
		fail(w, http.StatusUnauthorized, "pin_required")
		return
	}
	status, body, err := s.localPost(r.Context(), http.MethodPost, s.cfg.Policyd+"/v1/pin/check",
		map[string]string{"guardian_pin": req.PIN})
	if err != nil {
		fail(w, http.StatusServiceUnavailable, "policyd_unavailable")
		return
	}
	if status != 204 && status != 200 {
		passThrough(w, status, body)
		return
	}
	if err := s.startUnit(r, unitApprove); err != nil {
		fail(w, http.StatusBadGateway, "failed")
		return
	}
	b, _ := json.Marshal(map[string]bool{"approved": true})
	passThrough(w, http.StatusAccepted, b)
}
