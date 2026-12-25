package main

import (
	"bytes"
	"context"
	"encoding/json"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/roshanasingh4/khoj-os/beta/report"
	"github.com/roshanasingh4/khoj-os/beta/scrub"
)

// policyState is the part of khoj-policyd's GET /v1/state this service reads.
type policyState struct {
	Onboarded    bool           `json:"onboarded"`
	Mode         string         `json:"mode"`
	Language     string         `json:"language"`
	Linked       bool           `json:"linked"`
	DashboardURL *string        `json:"dashboard_url"`
	ServerName   *string        `json:"server_name"`
	DeviceID     string         `json:"device_id"`
	DeviceName   string         `json:"device_name"`
	Policy       map[string]any `json:"policy"`
}

func (p *policyState) str(k string) string {
	if p == nil || p.Policy == nil {
		return ""
	}
	v, _ := p.Policy[k].(string)
	return v
}

// flag returns a boolean policy field and whether it is set.
func (p *policyState) flag(k string) (bool, bool) {
	if p == nil || p.Policy == nil {
		return false, false
	}
	v, ok := p.Policy[k].(bool)
	return v, ok
}

func (p *policyState) examMode() bool { v, _ := p.flag("exam_mode"); return v }

// policy reads khoj-policyd's state (nil if it cannot be reached).
func (s *Server) policy(ctx context.Context) *policyState {
	b, status, err := s.localGet(ctx, s.cfg.Policyd+"/v1/state")
	if err != nil || status != 200 {
		return nil
	}
	var p policyState
	if json.Unmarshal(b, &p) != nil {
		return nil
	}
	return &p
}

// updateStatus is khoj-update's /run/khoj-update/status.json (docs/contracts.md, "OS updates"), with the fields
// asked of updates/ for the Software updates page.
type updateStatus struct {
	State          string  `json:"state"`
	Message        *string `json:"message"`
	UpdatedAt      string  `json:"updated_at"`
	Booted         string  `json:"booted"`
	BootedVersion  *string `json:"booted_version"`
	Staged         *string `json:"staged"`
	StagedVersion  *string `json:"staged_version"`
	Source         *string `json:"source"`
	RebootApproved bool    `json:"reboot_approved"`
	Channel        string  `json:"channel"`      // asked of updates/
	CheckedAt      *string `json:"checked_at"`   // asked of updates/: the last finished check
	CheckResult    *string `json:"check_result"` // asked of updates/: up_to_date, staged, no_source, error, ...
}

func (s *Server) updateStatus() (*updateStatus, bool) {
	b, err := os.ReadFile(s.cfg.StatusFile)
	if err != nil {
		return &updateStatus{State: "unknown"}, false
	}
	var u updateStatus
	if json.Unmarshal(b, &u) != nil || u.State == "" {
		return &updateStatus{State: "unknown"}, false
	}
	return &u, true
}

func deref(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

// channelOf is the channel this computer follows: the policy's update_channel, then khoj-update's own, then stable.
func channelOf(p *policyState, u *updateStatus) (string, string) {
	if c := report.NormalChannel(p.str("update_channel")); c != "" {
		return c, "policy"
	}
	if c := report.NormalChannel(u.Channel); c != "" {
		return c, "update"
	}
	return "stable", "default"
}

// scrubber knows this computer's personal values: its name and ids, the dashboard's name, profile names and the
// Wi-Fi networks it can see, so none of them can reach a report even inside a journal line.
func (s *Server) scrubber(ctx context.Context, p *policyState) *scrub.Scrubber {
	var known []scrub.Known
	add := func(v, kind string) { known = append(known, scrub.Known{Value: v, Kind: kind}) }
	if p != nil {
		add(p.DeviceName, "computer")
		add(p.DeviceID, "id")
		add(deref(p.ServerName), "dashboard")
		if u, err := url.Parse(deref(p.DashboardURL)); err == nil && u.Hostname() != "" {
			add(u.Hostname(), "dashboard")
		}
	}
	if b, err := os.ReadFile(s.cfg.MachineID); err == nil {
		add(strings.TrimSpace(string(b)), "id")
	}
	if h, err := os.Hostname(); err == nil && h != "localhost" {
		add(h, "computer")
	}
	if b, st, err := s.localGet(ctx, s.cfg.Profiles+"/v1/profiles"); err == nil && st == 200 {
		var pr struct {
			Profiles []struct{ ID, Name string } `json:"profiles"`
		}
		if json.Unmarshal(b, &pr) == nil {
			for _, x := range pr.Profiles {
				add(x.Name, "name")
				add(x.ID, "name")
			}
		}
	}
	if b, st, err := s.localGet(ctx, s.cfg.Web+"/api/system/wifi"); err == nil && st == 200 {
		var wf struct {
			Networks []struct{ SSID string } `json:"networks"`
		}
		if json.Unmarshal(b, &wf) == nil {
			for _, n := range wf.Networks {
				add(n.SSID, "wifi")
			}
		}
	}
	return scrub.New(known)
}

// systemReport builds the system report. Every text in it went through the scrubber.
func (s *Server) systemReport(ctx context.Context, p *policyState, sc *scrub.Scrubber, hidden scrub.Counts) *report.System {
	u, _ := s.updateStatus()
	ch, _ := channelOf(p, u)
	sys := &report.System{Version: "unknown", Channel: ch, UpdateState: u.State, FailedUnits: []string{},
		Journal: []report.JournalEntry{}}
	sys.Version = s.bootedVersion(u)
	if len(u.Booted) >= 12 && isHex(u.Booted[:12]) {
		sys.Commit = u.Booted[:12]
	}
	if v := deref(u.StagedVersion); versionOK(v) && v != "unknown" {
		sys.Staged = v
	}
	if !stateOK(sys.UpdateState) {
		sys.UpdateState = "unknown"
	}
	if p != nil {
		if p.Mode == "home" || p.Mode == "school" {
			sys.Mode = p.Mode
		}
		sys.Linked = p.Linked
	}
	sys.Session = "kiosk"
	if out, _ := run(ctx, 5*time.Second, "systemctl", "is-active", "khoj-desktop.service"); strings.TrimSpace(string(out)) == "active" {
		sys.Session = "desktop"
	}
	if b, err := os.ReadFile("/proc/uptime"); err == nil {
		if f := strings.Fields(string(b)); len(f) > 0 {
			if sec, err := strconv.ParseFloat(f[0], 64); err == nil {
				sys.Uptime = int(sec / 60)
			}
		}
	}
	sys.Hardware = s.hardware(ctx, sc, hidden)

	if out, err := run(ctx, 10*time.Second, "systemctl", "list-units", "--state=failed", "--plain", "--no-legend",
		"--no-pager", "--full"); err == nil {
		for _, line := range strings.Split(string(out), "\n") {
			f := strings.Fields(line)
			if len(f) == 0 || len(sys.FailedUnits) >= report.MaxFailedUnits {
				continue
			}
			name := strings.TrimPrefix(f[0], "●")
			if name == "" && len(f) > 1 {
				name = f[1]
			}
			clean, c := sc.Text(name)
			hidden.Add(c)
			if unitOK(clean) {
				sys.FailedUnits = append(sys.FailedUnits, clean)
			}
		}
	}
	// Errors and worse from the last two days (a failed update may have been followed by a rollback boot).
	if out, err := run(ctx, 20*time.Second, "journalctl", "--priority=3", "--since=-48h", "--output=json",
		"--no-pager", "--quiet", "--lines=400"); err == nil {
		sys.Journal = report.ParseJournal(bytes.NewReader(out), sc, report.MaxJournal, hidden)
	}
	return sys
}

// hardware is the hwreport summary (hardware/: /run/khoj/hwreport-summary.json, or `khoj-hwreport summary --json`),
// or, until that exists, a short summary of our own. Serial numbers and MAC addresses are never read.
func (s *Server) hardware(ctx context.Context, sc *scrub.Scrubber, hidden scrub.Counts) json.RawMessage {
	clean := func(b []byte) json.RawMessage {
		b = bytes.TrimSpace(b)
		if len(b) == 0 || len(b) > 8<<10 || !json.Valid(b) {
			return nil
		}
		t, c := sc.Text(string(b))
		hidden.Add(c)
		if !json.Valid([]byte(t)) {
			return nil
		}
		var buf bytes.Buffer
		if json.Compact(&buf, []byte(t)) != nil {
			return nil
		}
		return buf.Bytes()
	}
	if b, err := os.ReadFile(s.cfg.HWSummary); err == nil {
		if h := clean(b); h != nil {
			return h
		}
	}
	if out, err := run(ctx, 10*time.Second, "khoj-hwreport", "summary", "--json"); err == nil {
		if h := clean(out); h != nil {
			return h
		}
	}
	b, _ := json.Marshal(ownHardware())
	return clean(b)
}

func ownHardware() map[string]any {
	h := map[string]any{"schema": 1, "source": "khoj-beta", "cores": runtime.NumCPU()}
	if b, err := os.ReadFile("/proc/cpuinfo"); err == nil {
		for _, line := range strings.Split(string(b), "\n") {
			if k, v, ok := strings.Cut(line, ":"); ok && strings.TrimSpace(k) == "model name" {
				h["cpu"] = strings.Join(strings.Fields(v), " ")
				break
			}
		}
		h["avx2"] = bytes.Contains(b, []byte(" avx2"))
	}
	if b, err := os.ReadFile("/proc/meminfo"); err == nil {
		for _, line := range strings.Split(string(b), "\n") {
			if f := strings.Fields(line); len(f) >= 2 && f[0] == "MemTotal:" {
				if kb, err := strconv.ParseFloat(f[1], 64); err == nil {
					h["ram_gb"] = float64(int(kb/1024/1024*10+0.5)) / 10
				}
			}
		}
	}
	var st syscall.Statfs_t
	for _, p := range []string{"/sysroot", "/"} {
		if syscall.Statfs(p, &st) == nil {
			h["disk_gb"] = int(st.Blocks * uint64(st.Bsize) >> 30)
			h["disk_free_gb"] = int(st.Bavail * uint64(st.Bsize) >> 30)
			break
		}
	}
	if _, err := os.Stat("/sys/firmware/efi"); err == nil {
		h["firmware"] = "uefi"
	} else {
		h["firmware"] = "bios"
	}
	for _, k := range []string{"sys_vendor", "product_name"} { // the model, never the serial number
		if b, err := os.ReadFile("/sys/class/dmi/id/" + k); err == nil {
			h[k] = strings.TrimSpace(string(b))
		}
	}
	wifi, _ := filepath.Glob("/sys/class/net/*/wireless")
	h["wifi"] = len(wifi) > 0
	bat, _ := filepath.Glob("/sys/class/power_supply/BAT*")
	h["battery"] = len(bat) > 0
	snd, _ := filepath.Glob("/proc/asound/card[0-9]*")
	h["sound_cards"] = len(snd)
	return h
}

func isHex(s string) bool {
	for _, c := range s {
		if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'f') {
			return false
		}
	}
	return s != ""
}

func versionOK(v string) bool { return report.VersionOK(v) }

// bootedVersion is the running version: khoj-update's booted_version, else os-release's IMAGE_VERSION (written by
// release/; images that never updated have only that one).
func (s *Server) bootedVersion(u *updateStatus) string {
	if v := deref(u.BootedVersion); v != "" && versionOK(v) {
		return v
	}
	if s.cfg.OSRelease == "" {
		return "unknown"
	}
	b, err := os.ReadFile(s.cfg.OSRelease)
	if err != nil {
		return "unknown"
	}
	for _, line := range strings.Split(string(b), "\n") {
		if v, ok := strings.CutPrefix(line, "IMAGE_VERSION="); ok {
			v = strings.Trim(strings.TrimSpace(v), `"'`)
			if versionOK(v) {
				return v
			}
		}
	}
	return "unknown"
}

func stateOK(s string) bool {
	if s == "" || len(s) > 20 {
		return false
	}
	for _, c := range s {
		if !(c >= 'a' && c <= 'z' || c == '_') {
			return false
		}
	}
	return true
}

func unitOK(u string) bool {
	if u == "" || len(u) > 100 {
		return false
	}
	for _, c := range u {
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || strings.ContainsRune(":_.@<>\\-", c)) {
			return false
		}
	}
	return true
}
