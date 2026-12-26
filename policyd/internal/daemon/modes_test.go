// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package daemon

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/roshanasingh4/khoj-os/policyd/internal/dashboard"
	"github.com/roshanasingh4/khoj-os/policyd/internal/pin"
	"github.com/roshanasingh4/khoj-os/policyd/internal/school"
	"github.com/roshanasingh4/khoj-os/policyd/internal/state"
)

const (
	adminPIN     = "5791"
	stuPIN       = "3816"
	schoolToken  = "school-token-0123456789abcdefghijkl"
	enrolCode    = "KMNP2345"
	cardSecret   = "card-secret-0123456789"
	enrolFileTok = "file-token-0123456789abcdef"
)

// fakeSchool is a school dashboard with the device endpoints of
// docs/contracts.md ("School dashboard device endpoints").
type fakeSchool struct {
	t    *testing.T
	srv  *httptest.Server
	pub  string
	priv ed25519.PrivateKey

	mu         sync.Mutex
	config     map[string]any
	etag       string
	released   bool
	pairState  string
	pairSource string
	pairKey    string // the school key the approval carries
	fileAdmin  string // admin_pin_hash in enrolment files
	enrolled   []map[string]any
	unenrols   int
	updates    []map[string]any // update-status reports
	takeNotice bool             // answers factory-reset notices (else 404)
	notices    []map[string]any
}

func newFakeSchool(t *testing.T) *fakeSchool {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	f := &fakeSchool{t: t, pub: base64.StdEncoding.EncodeToString(pub), priv: priv, etag: `"c1"`, pairState: "waiting"}
	adminHash, _ := pin.Hash(adminPIN)
	stuHash, _ := pin.Hash(stuPIN)
	sum := sha256.Sum256([]byte(cardSecret))
	f.config = map[string]any{
		"school": map[string]any{"id": "sch-1", "name": "Sunrise School"},
		"policy": map[string]any{"version": 1, "allowed_apps": []string{"khoj-browser", "khoj-books", "khoj-tutor"},
			"install_allowed": false, "daily_limit_minutes": 600},
		"school_hours": []map[string]any{{"days": []string{"mon", "tue", "wed", "thu", "fri"}, "start": "08:00", "end": "14:00"}},
		"roster": []map[string]any{
			{"id": "s-asha", "name": "Asha Kumari", "class": "7", "section": "B", "pin_hash": stuHash, "card_hash": hex.EncodeToString(sum[:])},
			{"id": "s-ravi", "name": "Ravi Verma", "class": "7", "section": "B"},
		},
		"admin_pin_hash": adminHash,
	}
	f.srv = httptest.NewServer(http.HandlerFunc(f.serve))
	t.Cleanup(f.srv.Close)
	return f
}

func (f *fakeSchool) sign(ctx string, msg []byte) string {
	return base64.StdEncoding.EncodeToString(ed25519.Sign(f.priv, append([]byte(ctx), msg...)))
}

func (f *fakeSchool) set(fn func(f *fakeSchool)) {
	f.mu.Lock()
	defer f.mu.Unlock()
	fn(f)
}

func (f *fakeSchool) serve(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	reply := func(status int, v any) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_ = json.NewEncoder(w).Encode(v)
	}
	authed := r.Header.Get("Authorization") == "Bearer "+schoolToken
	switch r.Method + " " + r.URL.Path {
	case "POST /api/school/v1/devices/enrol":
		// As school/ does, unknown fields are refused.
		var req map[string]any
		body, _ := io.ReadAll(r.Body)
		if err := strictEnrol(body); err != nil {
			reply(400, map[string]string{"error": "bad_request"})
			return
		}
		_ = json.Unmarshal(body, &req)
		if req["code"] != enrolCode && req["token"] != enrolFileTok {
			reply(404, map[string]string{"error": "code_invalid"})
			return
		}
		f.enrolled = append(f.enrolled, req)
		reply(201, map[string]any{"device_token": schoolToken, "school": map[string]string{"id": "sch-1", "name": "Sunrise School"},
			"device_name": "Lab 2 PC 07", "ownership": req["ownership"], "school_key": f.pub})
	case "GET /api/school/v1/devices/config":
		if f.released {
			reply(410, map[string]string{"error": "released"})
			return
		}
		if !authed {
			reply(401, map[string]string{"error": "unauthorized"})
			return
		}
		if r.Header.Get("If-None-Match") == f.etag {
			w.WriteHeader(http.StatusNotModified)
			return
		}
		w.Header().Set("ETag", f.etag)
		reply(200, f.config)
	case "POST /api/school/v1/devices/pair/start":
		var req struct {
			DeviceID   string `json:"device_id"`
			DeviceName string `json:"device_name"`
			Ownership  string `json:"ownership"`
			Source     string `json:"source"`
		}
		dec := json.NewDecoder(r.Body)
		dec.DisallowUnknownFields()
		if err := dec.Decode(&req); err != nil || (req.Source != "qr" && req.Source != "lan") {
			reply(400, map[string]string{"error": "bad_request"})
			return
		}
		f.pairSource = req.Source
		reply(201, map[string]any{"pair_token": "pair-1", "qr_url": f.srv.URL + "/pair?c=code-77", "match": "418203",
			"expires_at": time.Now().Add(10 * time.Minute).UTC().Format(time.RFC3339), "lab": "Lab 2"})
	case "GET /api/school/v1/devices/pair/status":
		if r.URL.Query().Get("t") != "pair-1" {
			reply(404, map[string]string{"error": "not_found"})
			return
		}
		out := map[string]any{"state": f.pairState}
		if f.pairState == "approved" {
			out["enrolment"] = map[string]any{"device_token": schoolToken, "ownership": "school_lab", "device_name": "Lab 2 PC 07",
				"school": map[string]string{"id": "sch-1", "name": "Sunrise School"}, "school_key": f.pairKey}
			f.pairState = "expired" // the enrolment is given once
		}
		reply(200, out)
	case "POST /api/school/v1/devices/unenrol":
		f.unenrols++
		w.WriteHeader(204)
	case "POST /api/school/v1/devices/factory-reset":
		if !f.takeNotice {
			reply(404, map[string]string{"error": "not_found"})
			return
		}
		if !authed {
			reply(401, map[string]string{"error": "unauthorized"})
			return
		}
		var m map[string]any
		_ = json.NewDecoder(r.Body).Decode(&m)
		f.notices = append(f.notices, m)
		w.WriteHeader(204)
	case "POST /api/school/v1/devices/update-status":
		if !authed {
			reply(401, map[string]string{"error": "unauthorized"})
			return
		}
		var m map[string]any
		_ = json.NewDecoder(r.Body).Decode(&m)
		f.updates = append(f.updates, m)
		w.WriteHeader(204)
	default:
		reply(404, map[string]string{"error": "not_found"})
	}
}

// strictEnrol checks an enrol request as school/ does: unknown fields
// are refused.
func strictEnrol(b []byte) error {
	var req struct {
		Code        string `json:"code"`
		Token       string `json:"token"`
		DeviceID    string `json:"device_id"`
		DeviceName  string `json:"device_name"`
		Ownership   string `json:"ownership"`
		KhojVersion string `json:"khoj_version"`
	}
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	return dec.Decode(&req)
}

// approve approves the pairing; forge makes the approval carry another
// school's key, as a fake hub would.
func (f *fakeSchool) approve(forge bool) {
	f.set(func(f *fakeSchool) {
		f.pairState = "approved"
		f.pairKey = f.pub
		if forge {
			pub, _, _ := ed25519.GenerateKey(rand.Reader)
			f.pairKey = base64.StdEncoding.EncodeToString(pub)
		}
	})
}

// writeEnrolFile writes an enrolment file for f as school/ makes it,
// signed by signer (nil: the school's own key).
func (f *fakeSchool) writeEnrolFile(t *testing.T, path, ownership string, signer ed25519.PrivateKey) {
	t.Helper()
	if signer == nil {
		signer = f.priv
	}
	expires := time.Now().Add(30 * 24 * time.Hour).UTC().Format(time.RFC3339)
	msg := school.FileMessage(f.srv.URL, enrolFileTok, ownership, expires, f.fileAdmin)
	sig := base64.StdEncoding.EncodeToString(ed25519.Sign(signer, append([]byte(school.CtxEnrolment), msg...)))
	data, _ := json.Marshal(map[string]any{"khoj_enrolment": 1, "school_url": f.srv.URL, "school_name": "Sunrise School",
		"lab_name": "Lab 2", "enrolment_token": enrolFileTok, "ownership": ownership, "language": "hi", "admin_pin_hash": f.fileAdmin,
		"expires_at": expires, "school_key": f.pub, "signature": sig})
	_ = os.MkdirAll(filepath.Dir(path), 0o755)
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
}

// menv is env with the school-mode configuration.
type menv struct {
	*env
	preseed, usb string
	hubs         []school.Hub
	keysDir      string
}

func newModesEnv(t *testing.T) *menv {
	e := newEnv(t)
	m := &menv{env: e, preseed: filepath.Join(t.TempDir(), "etc", "school-enrolment.json"),
		usb: filepath.Join(t.TempDir(), "media", "stick", "khoj-enrol.json"), keysDir: t.TempDir()}
	m.restart()
	return m
}

func (m *menv) restart() {
	m.t.Helper()
	d, err := New(Config{
		StateDir:     m.dir,
		Location:     m.loc,
		Enforcer:     m.fake,
		Dashboard:    dashboard.New("test"),
		School:       school.New("test"),
		Log:          slog.New(slog.NewTextHandler(io.Discard, nil)),
		Now:          m.clock.Now,
		ClaimPoll:    5 * time.Millisecond,
		PreseedFiles: []string{m.preseed},
		USBFiles:     []string{m.usb},
		TrustedKeys:  []string{filepath.Join(m.keysDir, "*.pub")},
		Discover: func(context.Context) ([]school.Hub, error) {
			return m.hubs, nil
		},
	})
	if err != nil {
		m.t.Fatal(err)
	}
	m.d, m.api, m.admin = d, d.Handler(), d.AdminHandler()
}

func (m *menv) state() map[string]any {
	m.t.Helper()
	return m.do("GET", "/v1/state", nil).body
}

func (m *menv) enrolCode(f *fakeSchool, ownership string) result {
	m.t.Helper()
	return m.do("POST", "/v1/school/enrol", map[string]any{"method": "code", "ownership": ownership, "language": "hi",
		"school_url": f.srv.URL, "code": "kmnp-2345"})
}

func (m *menv) poll() {
	m.t.Helper()
	if err := m.d.Poll(context.Background()); err != nil {
		m.t.Fatal(err)
	}
	m.d.Tick(context.Background())
}

func TestEnrolWithCodeMakesALabComputer(t *testing.T) {
	m := newModesEnv(t)
	f := newFakeSchool(t)
	m.want(m.do("POST", "/v1/school/enrol", map[string]any{"method": "code", "school_url": f.srv.URL, "code": "nope"}), 400, "bad_code")
	m.want(m.do("POST", "/v1/school/enrol", map[string]any{"method": "code", "school_url": f.srv.URL, "code": "ZZZZ-ZZZZ"}), 404, "code_invalid")
	r := m.enrolCode(f, "school_lab")
	m.want(r, 200, "")
	st := m.state()
	if st["onboarded"] != true || st["ownership"] != "school_lab" || st["mode"] != "school" || st["device_name"] != "Lab 2 PC 07" ||
		st["language"] != "hi" || st["policy_context"] != "lab" {
		t.Fatalf("state %v", st)
	}
	sc := st["school"].(map[string]any)
	if sc["name"] != "Sunrise School" || sc["fingerprint"] != school.Fingerprint(f.pub) {
		t.Errorf("school %v", sc)
	}
	enr, err := state.Store{Dir: m.dir}.Enrolment()
	if err != nil || enr == nil || enr.SchoolKey != f.pub || enr.DeviceToken != schoolToken {
		t.Fatalf("enrolment %+v %v: the school key must be pinned", enr, err)
	}
	if fi, _ := os.Stat(filepath.Join(m.dir, state.SchoolFile)); fi.Mode().Perm() != 0o600 {
		t.Error("enrolment file not 0600")
	}
	m.want(m.enrolCode(f, "school_lab"), 409, "already_enrolled")
	m.poll()
	if sc := m.state()["school"].(map[string]any); sc["admin_set"] != true {
		t.Error("admin PIN from the school not applied")
	}
	// lab/'s offline PIN check reads the admin PIN hash at the top level.
	var saved map[string]any
	data, _ := os.ReadFile(filepath.Join(m.dir, state.StateFile))
	_ = json.Unmarshal(data, &saved)
	if h, _ := saved["admin_pin_hash"].(string); !strings.HasPrefix(h, "pbkdf2-sha256$") {
		t.Errorf("state.json admin_pin_hash %q", h)
	}
	// No parent link and no guardian PIN on a lab computer.
	m.want(m.do("POST", "/v1/link/code", map[string]string{"guardian_pin": adminPIN, "dashboard_url": "https://d.example", "pairing_code": "ABCD-EFGH"}), 409, "school_managed")
	m.want(m.do("POST", "/v1/link/start", map[string]string{"guardian_pin": adminPIN, "dashboard_url": "https://d.example"}), 409, "school_managed")
	m.want(m.putPolicy(map[string]any{"install_allowed": true}), 409, "school_managed")
	m.want(m.do("POST", "/v1/pin/check", map[string]string{"guardian_pin": testPIN}), 403, "pin_wrong")
	m.want(m.do("POST", "/v1/pin/check", map[string]string{"guardian_pin": adminPIN}), 204, "")
	// Lab mode is on by default and the student must sign in.
	if d, _ := m.fake.Last(); !d.SignIn || d.Lab == nil || !d.Lab.Mode {
		t.Errorf("desired %+v: want the sign-in screen and lab mode", d)
	}
	if st := m.state(); st["lab"].(map[string]any)["restore_on_reboot"] != true || st["policy"].(map[string]any)["hub"] != "teacher" {
		t.Errorf("lab defaults %v", st)
	}
}

func TestStudentCannotTurnASchoolComputerIntoAFamilyOne(t *testing.T) {
	m := newModesEnv(t)
	f := newFakeSchool(t)
	m.want(m.enrolCode(f, "school_lab"), 200, "")
	m.poll()

	// Family setup is refused, before and after the state file goes.
	onboard := map[string]string{"mode": "home", "language": "en", "device_name": "Mine", "guardian_pin": "8642"}
	m.want(m.do("POST", "/v1/onboarding", onboard), 409, "school_managed")
	m.want(m.do("POST", "/v1/ownership", map[string]string{"ownership": "family", "guardian_pin": adminPIN}), 409, "school_managed")
	if err := os.Remove(filepath.Join(m.dir, state.StateFile)); err != nil {
		t.Fatal(err)
	}
	m.restart()
	if st := m.state(); st["ownership"] != "school_lab" || st["onboarded"] != true {
		t.Fatalf("after removing state.json: %v", st)
	}
	m.want(m.do("POST", "/v1/onboarding", onboard), 409, "school_managed")

	// Factory reset is only on the admin socket, and keeps the school.
	m.want(m.do("POST", "/v1/factory-reset", map[string]any{}), 404, "")
	r := m.call(m.admin, "POST", "/v1/factory-reset", map[string]any{})
	m.want(r, 200, "")
	if r.body["ownership"] != "school_lab" || r.body["onboarded"] != true {
		t.Fatalf("factory reset freed the computer: %s", r.raw)
	}
	// Moving to another school: refused while enrolled.
	m.want(m.enrolCode(f, "school_issued"), 409, "already_enrolled")
	// An unreadable enrolment file fails closed.
	_ = os.WriteFile(filepath.Join(m.dir, state.SchoolFile), []byte("{oops"), 0o600)
	m.restart()
	if st := m.state(); st["now_allowed"] != false || st["blocked_reason"] != "state_error" {
		t.Errorf("unreadable enrolment: %v", st)
	}
}

func TestModeChangeNeedsSchoolAdmin(t *testing.T) {
	m := newModesEnv(t)
	f := newFakeSchool(t)
	m.want(m.enrolCode(f, "school_lab"), 200, "")
	m.poll()
	m.want(m.do("POST", "/v1/ownership", map[string]string{"ownership": "school_issued"}), 401, "pin_required")
	m.want(m.do("POST", "/v1/ownership", map[string]string{"ownership": "school_issued", "guardian_pin": "8642"}), 403, "pin_wrong")
	r := m.do("POST", "/v1/ownership", map[string]string{"ownership": "school_issued", "guardian_pin": adminPIN})
	m.want(r, 200, "")
	if r.body["ownership"] != "school_issued" {
		t.Errorf("ownership %s", r.raw)
	}
	// Release with the admin PIN: back to first-boot setup.
	r = m.do("POST", "/v1/school/release", map[string]string{"guardian_pin": adminPIN})
	m.want(r, 200, "")
	if r.body["onboarded"] != false || r.body["ownership"] != "family" {
		t.Errorf("after release %s", r.raw)
	}
	if enr, _ := (state.Store{Dir: m.dir}).Enrolment(); enr != nil {
		t.Error("enrolment kept after release")
	}
}

func TestSchoolReleaseAndRevokedToken(t *testing.T) {
	m := newModesEnv(t)
	f := newFakeSchool(t)
	m.want(m.enrolCode(f, "school_lab"), 200, "")
	m.poll()
	// A 401 does not free the computer.
	m.d.mu.Lock()
	m.d.schoolToken = "stolen"
	m.d.mu.Unlock()
	_ = m.d.Poll(context.Background())
	if m.state()["ownership"] != "school_lab" {
		t.Fatal("a 401 freed the computer")
	}
	m.d.mu.Lock()
	m.d.schoolToken = schoolToken
	m.d.mu.Unlock()
	f.set(func(f *fakeSchool) { f.released = true })
	m.poll()
	if st := m.state(); st["onboarded"] != false {
		t.Errorf("410 released did not free the computer: %v", st)
	}
}

func TestSignedUSBFileEnrolsOffline(t *testing.T) {
	m := newModesEnv(t)
	f := newFakeSchool(t)
	// Nothing on the stick.
	if r := m.do("GET", "/v1/school/enrolment-file", nil); r.body["found"] != false {
		t.Errorf("found %s", r.raw)
	}
	m.want(m.do("POST", "/v1/school/enrol", map[string]any{"method": "file"}), 404, "no_file")
	// A file signed by someone else is refused.
	_, other, _ := ed25519.GenerateKey(rand.Reader)
	f.writeEnrolFile(t, m.usb, "school_lab", other)
	if r := m.do("GET", "/v1/school/enrolment-file", nil); r.body["found"] != false || r.body["error"] != "file_unverified" {
		t.Errorf("forged file %s", r.raw)
	}
	m.want(m.do("POST", "/v1/school/enrol", map[string]any{"method": "file"}), 403, "file_unverified")
	// The school's file works with no network: the computer is pending.
	f.writeEnrolFile(t, m.usb, "school_lab", nil)
	r := m.do("GET", "/v1/school/enrolment-file", nil)
	if r.body["found"] != true || r.body["school_name"] != "Sunrise School" || r.body["fingerprint"] != school.Fingerprint(f.pub) {
		t.Errorf("file %s", r.raw)
	}
	f.srv.Close()
	r = m.do("POST", "/v1/school/enrol", map[string]any{"method": "file"})
	m.want(r, 200, "")
	st := r.body["state"].(map[string]any)
	if st["ownership"] != "school_lab" || st["onboarded"] != true || st["school"].(map[string]any)["enrolled"] != false {
		t.Fatalf("offline enrolment %v", st)
	}
	if err := m.d.Poll(context.Background()); err == nil {
		t.Error("poll with the school down succeeded")
	}
	// Family setup stays refused offline.
	m.want(m.do("POST", "/v1/onboarding", map[string]string{"mode": "home", "language": "en", "device_name": "X", "guardian_pin": "8642"}), 409, "school_managed")
}

func TestImagingTokenEnrolsAtStart(t *testing.T) {
	m := newModesEnv(t)
	f := newFakeSchool(t)
	f.writeEnrolFile(t, m.preseed, "school_lab", nil)
	m.restart()
	st := m.state()
	if st["onboarded"] != true || st["ownership"] != "school_lab" || st["language"] != "hi" {
		t.Fatalf("preseeded state %v", st)
	}
	m.poll() // redeems the token, then fetches the configuration
	f.set(func(f *fakeSchool) {
		if len(f.enrolled) != 1 || f.enrolled[0]["token"] != enrolFileTok {
			t.Errorf("enrolments %v", f.enrolled)
		}
	})
	m.poll()
	if sc := m.state()["school"].(map[string]any); sc["enrolled"] != true || sc["admin_set"] != true {
		t.Errorf("after redeeming %v", sc)
	}
	// A forged imaging file is ignored.
	m2 := newModesEnv(t)
	_, other, _ := ed25519.GenerateKey(rand.Reader)
	f.writeEnrolFile(t, m2.preseed, "school_lab", other)
	m2.restart()
	if m2.state()["onboarded"] != false {
		t.Error("a forged imaging file enrolled the computer")
	}
}

func waitPair(t *testing.T, m *menv, want string) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for {
		s := m.do("GET", "/v1/school/pair/status", nil).body["state"]
		if s == want {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("pair state %v, want %s", s, want)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func TestQRPairing(t *testing.T) {
	m := newModesEnv(t)
	f := newFakeSchool(t)
	r := m.do("POST", "/v1/school/pair/start", map[string]any{"ownership": "school_lab", "school_url": f.srv.URL})
	m.want(r, 200, "")
	if r.body["qr_payload"] != f.srv.URL+"/pair?c=code-77" || r.body["match"] != "418203" || r.body["lab"] != "Lab 2" || f.pairSource != "qr" {
		t.Errorf("pair start %s", r.raw)
	}
	f.approve(false)
	waitPair(t, m, PairEnrolled)
	st := m.state()
	if st["ownership"] != "school_lab" || st["device_name"] != "Lab 2 PC 07" ||
		st["school"].(map[string]any)["fingerprint"] != school.Fingerprint(f.pub) {
		t.Errorf("after QR pairing %v", st)
	}
	// Denied.
	m2 := newModesEnv(t)
	f2 := newFakeSchool(t)
	m2.want(m2.do("POST", "/v1/school/pair/start", map[string]any{"school_url": f2.srv.URL}), 200, "")
	f2.set(func(f *fakeSchool) { f.pairState = "denied" })
	waitPair(t, m2, PairDenied)
	if m2.state()["onboarded"] != false {
		t.Error("a denied pairing enrolled the computer")
	}
}

// Over the school network the approval must carry the key the hub
// announced: a fake hub (or a student's laptop) cannot enrol the computer
// into another school.
func TestLANPairingNeedsTheHubsKey(t *testing.T) {
	for _, forge := range []bool{false, true} {
		m := newModesEnv(t)
		f := newFakeSchool(t)
		m.hubs = []school.Hub{{Name: "Lab 2 hub", URL: f.srv.URL, SchoolName: "Sunrise School", SchoolKey: f.pub, Pairing: true}}
		// Only a hub that discovery found.
		m.want(m.do("POST", "/v1/school/pair/start", map[string]any{"school_url": f.srv.URL, "lan": true}), 400, "unknown_hub")
		r := m.do("GET", "/v1/school/discover", nil)
		hubs := r.body["hubs"].([]any)
		if len(hubs) != 1 || hubs[0].(map[string]any)["fingerprint"] != school.Fingerprint(f.pub) ||
			hubs[0].(map[string]any)["pinned"] != false || hubs[0].(map[string]any)["pairing"] != true {
			t.Fatalf("hubs %s", r.raw)
		}
		m.want(m.do("POST", "/v1/school/pair/start", map[string]any{"school_url": "http://8.8.8.8", "lan": true}), 400, "bad_school_url")
		r = m.do("POST", "/v1/school/pair/start", map[string]any{"school_url": f.srv.URL, "lan": true})
		m.want(r, 200, "")
		if r.body["fingerprint"] != school.Fingerprint(f.pub) || r.body["school_name"] != "Sunrise School" || f.pairSource != "lan" {
			t.Errorf("LAN pair start %s", r.raw)
		}
		f.approve(forge)
		if forge {
			waitPair(t, m, PairError)
			if m.state()["onboarded"] != false {
				t.Error("a forged approval enrolled the computer")
			}
			continue
		}
		waitPair(t, m, PairEnrolled)
		if hubs := m.do("GET", "/v1/school/discover", nil).body["hubs"].([]any); hubs[0].(map[string]any)["pinned"] != true {
			t.Error("the pinned school's hub is not marked")
		}
	}
}

func TestLabSignIn(t *testing.T) {
	m := newModesEnv(t)
	f := newFakeSchool(t)
	m.want(m.enrolCode(f, "school_lab"), 200, "")
	m.poll()
	r := m.do("GET", "/v1/lab/roster", nil)
	studs := r.body["students"].([]any)
	if len(studs) != 2 || studs[0].(map[string]any)["initials"] != "AK" || studs[0].(map[string]any)["class"] != "7 B" ||
		strings.Contains(r.raw, "pbkdf2") || strings.Contains(r.raw, "card_hash") {
		t.Fatalf("roster %s", r.raw)
	}
	if a, _ := m.do("GET", "/v1/apps/allowed?app=khoj-books", nil).body["reason"].(string); a != "signed_out" {
		t.Errorf("apps before sign-in: %v", a)
	}
	m.want(m.do("POST", "/v1/lab/signin", map[string]string{"student_id": "s-asha"}), 401, "pin_required")
	r = m.do("POST", "/v1/lab/signin", map[string]string{"student_id": "s-asha", "pin": "1111"})
	m.want(r, 403, "pin_wrong")
	if r.body["attempts_left"] != 4.0 {
		t.Errorf("attempts %s", r.raw)
	}
	m.want(m.do("POST", "/v1/lab/signin", map[string]string{"student_id": "nobody", "pin": stuPIN}), 404, "unknown_student")
	r = m.do("POST", "/v1/lab/signin", map[string]string{"student_id": "s-asha", "pin": stuPIN})
	m.want(r, 200, "")
	if s := r.body["lab"].(map[string]any)["session"].(map[string]any); s["name"] != "Asha Kumari" || s["guest"] != false {
		t.Errorf("session %v", s)
	}
	m.d.Tick(context.Background())
	if d, _ := m.fake.Last(); d.SignIn {
		t.Error("still on the sign-in screen after signing in")
	}
	m.want(m.do("POST", "/v1/lab/signin", map[string]any{"guest": true}), 409, "signed_in")
	// Sign out wipes the session.
	m.want(m.do("POST", "/v1/lab/signout", map[string]any{}), 200, "")
	m.d.Tick(context.Background())
	if d, _ := m.fake.Last(); !d.SignIn || m.fake.Ends() != 1 {
		t.Errorf("sign out: sign-in %v, wipes %d", d.SignIn, m.fake.Ends())
	}
	// A QR card, a wrong card, a student with no PIN, a guest.
	m.want(m.do("POST", "/v1/lab/signin", map[string]string{"card": "KHOJCARD1:s-asha:wrong-secret-0123456"}), 403, "card_invalid")
	m.want(m.do("POST", "/v1/lab/signin", map[string]string{"card": "KHOJCARD1:s-asha:" + cardSecret}), 200, "")
	m.want(m.do("POST", "/v1/lab/signout", map[string]any{}), 200, "")
	m.want(m.do("POST", "/v1/lab/signin", map[string]string{"student_id": "s-ravi"}), 200, "")
	m.want(m.do("POST", "/v1/lab/signout", map[string]any{}), 200, "")
	r = m.do("POST", "/v1/lab/signin", map[string]any{"guest": true})
	m.want(r, 200, "")
	if r.body["lab"].(map[string]any)["session"].(map[string]any)["guest"] != true {
		t.Errorf("guest %s", r.raw)
	}
	m.want(m.do("POST", "/v1/lab/signout", map[string]any{}), 200, "")
	f.set(func(f *fakeSchool) {
		f.config["lab"] = map[string]any{"guest": false, "restore_on_reboot": true}
		f.etag = `"c2"`
	})
	m.poll()
	m.want(m.do("POST", "/v1/lab/signin", map[string]any{"guest": true}), 403, "guest_off")
	// Sign-in is lab only.
	fam := newModesEnv(t)
	fam.onboard()
	fam.want(fam.do("GET", "/v1/lab/roster", nil), 409, "not_lab")
}

func TestTakeHomeMergesSchoolAndParent(t *testing.T) {
	m := newModesEnv(t)
	f := newFakeSchool(t)
	f.set(func(f *fakeSchool) {
		f.config["policy"] = map[string]any{"version": 1, "install_allowed": true, "daily_limit_minutes": 600,
			"allowed_apps": []string{"khoj-browser", "khoj-books", "khoj-tutor", "khoj-wiki"}}
	})
	m.want(m.enrolCode(f, "school_issued"), 200, "")
	m.poll()
	// Friday 10:00 is school hours: the school's policy.
	st := m.state()
	if st["policy_context"] != "school_hours" || st["school"].(map[string]any)["in_school_hours"] != true {
		t.Fatalf("state %v", st)
	}
	// A parent sets a PIN (no PIN yet: anyone may) and stricter rules.
	m.want(m.do("POST", "/v1/parent/pin", map[string]string{"new_pin": testPIN}), 200, "")
	m.want(m.do("POST", "/v1/parent/pin", map[string]string{"new_pin": "8642"}), 401, "pin_required")
	m.want(m.putPolicy(map[string]any{"install_allowed": true, "daily_limit_minutes": 30,
		"allowed_apps": []string{"khoj-browser", "khoj-books"},
		"run_hours":    []map[string]any{{"days": []string{"fri"}, "start": "16:00", "end": "20:00"}}}), 200, "")
	// In school hours the parent's rules do not apply.
	st = m.state()
	if st["now_allowed"] != true || st["policy"].(map[string]any)["daily_limit_minutes"] != 600.0 {
		t.Errorf("school hours %v", st)
	}
	// 17:00 at home: the stricter of both, the school's install rule.
	m.clock.Advance(7 * time.Hour)
	st = m.state()
	pol := st["policy"].(map[string]any)
	if st["policy_context"] != "home" || pol["daily_limit_minutes"] != 30.0 || pol["install_allowed"] != true ||
		len(pol["allowed_apps"].([]any)) != 2 || st["now_allowed"] != true {
		t.Errorf("home %v", st)
	}
	// 21:00: outside the parent's hours.
	m.clock.Advance(4 * time.Hour)
	if st := m.state(); st["now_allowed"] != false || st["blocked_reason"] != "run_hours" {
		t.Errorf("21:00 %v", st)
	}
	// A school exam overrides everything, the parent's hours included.
	f.set(func(f *fakeSchool) {
		f.config["exam"] = map[string]any{"active": true, "sites": []string{"exam.example"}}
		f.etag = `"c3"`
	})
	m.poll()
	st = m.state()
	pol = st["policy"].(map[string]any)
	if st["policy_context"] != "exam" || st["now_allowed"] != true || pol["exam_mode"] != true {
		t.Errorf("exam %v", st)
	}
	if d, _ := m.fake.Last(); !d.HubOff {
		t.Error("the hub runs during a school exam")
	}
	// The guardian PIN cannot change the mode; the parent can still link.
	m.want(m.do("POST", "/v1/ownership", map[string]string{"ownership": "school_lab", "guardian_pin": testPIN}), 403, "pin_wrong")
}

func TestFamilySafeguards(t *testing.T) {
	m := newModesEnv(t)
	// An older setup may still send a mobile number: it is accepted and not kept (DATA-MAP C17).
	r := m.do("POST", "/v1/onboarding", map[string]string{"mode": "home", "language": "en", "device_name": "PC",
		"guardian_pin": testPIN, "guardian_phone": "+91 98765-43210"})
	m.want(r, 200, "")
	if r.body["link_reminder"] != true || strings.Contains(r.raw, "guardian_phone") || strings.Contains(r.raw, "43210") {
		t.Errorf("onboarded %s", r.raw)
	}
	data, _ := os.ReadFile(filepath.Join(m.dir, state.StateFile))
	if strings.Contains(string(data), "phone") || strings.Contains(string(data), "43210") {
		t.Error("the mobile number was kept")
	}
	// The reminder goes after 7 days and never blocks.
	if r.body["now_allowed"] != true {
		t.Error("reminder blocks the student")
	}
	m.clock.Advance(7*24*time.Hour + time.Minute)
	if m.state()["link_reminder"] != false {
		t.Error("reminder after 7 days")
	}
	// Turning the clock back is covered by the clock's own tests
	// (khoj-policyd's own clock, docs/contracts.md "Time").
	// Family setup is refused when a signed school file is on a USB stick.
	m2 := newModesEnv(t)
	f := newFakeSchool(t)
	f.writeEnrolFile(t, m2.usb, "school_lab", nil)
	m2.want(m2.do("POST", "/v1/onboarding", map[string]string{"mode": "home", "language": "en", "device_name": "PC", "guardian_pin": testPIN}), 409, "school_managed")
}

func TestDashboardResetsAChildsPIN(t *testing.T) {
	m := newModesEnv(t)
	dash := newFakeDashboard(t)
	m.onboard()
	m.want(m.do("POST", "/v1/link/code", map[string]string{"guardian_pin": testPIN, "dashboard_url": dash.srv.URL, "pairing_code": "ABCD-EFGH"}), 200, "")
	newHash, _ := pin.Hash("8642")
	dash.set(func(f *fakeDashboard) {
		f.policy = `{"version":1,"guardian_pin_hash":"` + newHash + `"}`
		f.etag = `"p2"`
	})
	if err := m.d.Poll(context.Background()); err != nil {
		t.Fatal(err)
	}
	m.want(m.do("POST", "/v1/pin/check", map[string]string{"guardian_pin": testPIN}), 403, "pin_wrong")
	m.want(m.do("POST", "/v1/pin/check", map[string]string{"guardian_pin": "8642"}), 204, "")
	// Factory reset (recovery menu, admin socket) frees a family computer.
	m.want(m.do("POST", "/v1/factory-reset", map[string]any{}), 404, "")
	r := m.call(m.admin, "POST", "/v1/factory-reset", map[string]any{})
	if r.body["onboarded"] != false || r.body["linked"] != false {
		t.Errorf("factory reset %s", r.raw)
	}
}

// A file from a school key the image does not carry needs the file's admin
// PIN; with the key in the image it does not.
func TestEnrolmentFileFromAnUnknownKeyNeedsTheAdminPIN(t *testing.T) {
	m := newModesEnv(t)
	f := newFakeSchool(t)
	f.fileAdmin, _ = pin.Hash(adminPIN)
	f.writeEnrolFile(t, m.usb, "school_lab", nil)
	r := m.do("GET", "/v1/school/enrolment-file", nil)
	if r.body["trusted"] != false || r.body["admin_pin_needed"] != true {
		t.Fatalf("file %s", r.raw)
	}
	m.want(m.do("POST", "/v1/school/enrol", map[string]any{"method": "file"}), 401, "pin_required")
	m.want(m.do("POST", "/v1/school/enrol", map[string]any{"method": "file", "admin_pin": "1357"}), 403, "pin_wrong")
	m.want(m.do("POST", "/v1/school/enrol", map[string]any{"method": "file", "admin_pin": adminPIN}), 200, "")

	m2 := newModesEnv(t)
	if err := os.WriteFile(filepath.Join(m2.keysDir, "sunrise.pub"), []byte(f.pub+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	f.writeEnrolFile(t, m2.usb, "school_lab", nil)
	r = m2.do("GET", "/v1/school/enrolment-file", nil)
	if r.body["trusted"] != true || r.body["admin_pin_needed"] != false {
		t.Fatalf("file with the key in the image %s", r.raw)
	}
	m2.want(m2.do("POST", "/v1/school/enrol", map[string]any{"method": "file"}), 200, "")
}

// Lab mode comes with a lab computer and follows the school's lab_mode, on
// lab and take-home computers alike.
func TestSchoolSetsLabMode(t *testing.T) {
	m := newModesEnv(t)
	f := newFakeSchool(t)
	m.want(m.enrolCode(f, "school_lab"), 200, "")
	m.poll()
	if d, _ := m.fake.Last(); d.Lab == nil || !d.Lab.Mode {
		t.Fatalf("lab computer: lab conf %+v", d.Lab)
	}
	if m.state()["lab_mode"] != true {
		t.Error("state lab_mode on a lab computer")
	}
	f.set(func(f *fakeSchool) {
		f.config["policy"].(map[string]any)["lab_mode"] = false
		f.config["policy"].(map[string]any)["lab_my_work"] = "hub"
		f.etag = `"c2"`
	})
	m.poll()
	if d, _ := m.fake.Last(); d.Lab == nil || d.Lab.Mode || d.Lab.MyWork != "hub" {
		t.Errorf("school turned lab mode off: %+v", d.Lab)
	}
	if m.state()["lab_mode"] != false {
		t.Error("state lab_mode after the school turned it off")
	}

	m2 := newModesEnv(t)
	f2 := newFakeSchool(t)
	m2.want(m2.enrolCode(f2, "school_issued"), 200, "")
	m2.poll()
	if d, _ := m2.fake.Last(); d.Lab != nil {
		t.Errorf("take-home computer without lab_mode: %+v", d.Lab)
	}
	f2.set(func(f *fakeSchool) {
		f.config["policy"].(map[string]any)["lab_mode"] = true
		f.etag = `"c2"`
	})
	m2.poll()
	if d, _ := m2.fake.Last(); d.Lab == nil || !d.Lab.Mode {
		t.Errorf("school turned lab mode on: %+v", d.Lab)
	}
}

// The school sends a lab computer only the classes booked into it now
// (compliance K2). Students missing from the latest config, and the whole
// roster once valid_until passes, are deleted: names, hashes and photos.
func TestRosterFollowsTheLatestConfig(t *testing.T) {
	m := newModesEnv(t)
	f := newFakeSchool(t)
	jpeg := []byte{0xff, 0xd8, 0xff, 0xd9}
	until := m.clock.Now().Add(time.Hour).UTC().Format(time.RFC3339)
	f.set(func(f *fakeSchool) {
		f.config["roster"].([]map[string]any)[1]["photo"] = base64.StdEncoding.EncodeToString(jpeg)
		f.config["valid_until"] = until
	})
	m.want(m.enrolCode(f, "school_lab"), 200, "")
	m.poll()
	saved := func() string {
		data, err := os.ReadFile(filepath.Join(m.dir, state.StateFile))
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	if r := m.do("GET", "/v1/lab/photo?id=s-ravi", nil); r.code != 200 {
		t.Fatalf("photo %d", r.code)
	}
	if s := saved(); !strings.Contains(s, "Ravi Verma") || !strings.Contains(s, "Asha Kumari") {
		t.Fatal("roster not saved")
	}

	// The next period's config no longer lists Ravi.
	f.set(func(f *fakeSchool) {
		f.config["roster"] = f.config["roster"].([]map[string]any)[:1]
		f.etag = `"c2"`
	})
	m.poll()
	r := m.do("GET", "/v1/lab/roster", nil)
	if studs := r.body["students"].([]any); len(studs) != 1 || strings.Contains(r.raw, "Ravi") {
		t.Fatalf("roster after the new config %s", r.raw)
	}
	if r := m.do("GET", "/v1/lab/photo?id=s-ravi", nil); r.code == 200 {
		t.Error("removed student's photo still served")
	}
	if s := saved(); strings.Contains(s, "Ravi") || strings.Contains(s, base64.StdEncoding.EncodeToString(jpeg)) {
		t.Error("removed student still in state.json")
	}

	// The booking ends and the school can't be reached: the roster goes
	// at valid_until anyway.
	f.srv.Close()
	m.clock.Advance(time.Hour + time.Second)
	m.d.Tick(context.Background())
	r = m.do("GET", "/v1/lab/roster", nil)
	if studs, _ := r.body["students"].([]any); len(studs) != 0 {
		t.Fatalf("roster after valid_until %s", r.raw)
	}
	if s := saved(); strings.Contains(s, "Asha") || strings.Contains(s, "s-asha") || strings.Contains(s, "card_hash") {
		t.Error("roster still in state.json after valid_until")
	}
	// Guest sign-in still works with no roster.
	m.want(m.do("POST", "/v1/lab/signin", map[string]any{"guest": true}), 200, "")
}

// A number an older setup stored is gone once khoj-policyd has started:
// the state is saved at start, without the field.
func TestOldGuardianPhoneDeletedAtStart(t *testing.T) {
	e := newEnv(t)
	e.onboard()
	path := filepath.Join(e.dir, state.StateFile)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	data = []byte(strings.Replace(string(data), "{", `{"guardian_phone":"9876543210",`, 1))
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	e.start()
	if data, _ := os.ReadFile(path); strings.Contains(string(data), "9876543210") {
		t.Errorf("old number kept: %s", data)
	}
	if r := e.state(); r.body["onboarded"] != true {
		t.Errorf("state %s", r.raw)
	}
}

// A school computer sends its update report, with checked_at, to the school.
func TestUpdateReportToTheSchool(t *testing.T) {
	useUpdateStatus(t, `{"state":"idle","updated_at":"2026-12-25T10:00:00Z","booted":"abc","booted_version":"2026.12.1",`+
		`"staged_version":null,"channel":"stable","checked_at":"2026-12-25T09:58:00Z"}`)
	m := newModesEnv(t)
	f := newFakeSchool(t)
	m.want(m.enrolCode(f, "school_lab"), 200, "")
	m.poll()
	f.mu.Lock()
	defer f.mu.Unlock()
	if len(f.updates) != 1 || f.updates[0]["checked_at"] != "2026-12-25T09:58:00Z" || f.updates[0]["version"] != "2026.12.1" {
		t.Errorf("school update reports %v", f.updates)
	}
}

// A lab computer whose school dashboard is on the school network (the
// hub) gives lab/ that address as HUB_URL.
func TestLabConfHasTheHub(t *testing.T) {
	m := newModesEnv(t)
	f := newFakeSchool(t)
	m.want(m.enrolCode(f, "school_lab"), 200, "")
	m.d.Tick(context.Background())
	if d, _ := m.fake.Last(); d.Lab == nil || d.Lab.HubURL != "" {
		t.Fatalf("a loopback school is not a hub: %+v", d.Lab)
	}
	m.d.mu.Lock()
	m.d.st.School.URL = "http://10.42.0.1:8753"
	m.d.mu.Unlock()
	m.d.Tick(context.Background())
	if d, _ := m.fake.Last(); d.Lab == nil || d.Lab.HubURL != "http://10.42.0.1:8753" {
		t.Errorf("hub url: %+v", d.Lab)
	}
}

// Before the recovery menu's factory reset, the school is told (nothing
// about students) and a linked parent dashboard is asked to erase.
func TestFactoryResetNotify(t *testing.T) {
	m := newModesEnv(t)
	f := newFakeSchool(t)
	// The student session cannot reach it.
	m.want(m.do("POST", "/v1/factory-reset/notify", map[string]any{}), 404, "")
	r := m.call(m.admin, "POST", "/v1/factory-reset/notify", map[string]any{})
	m.want(r, 200, "")
	if r.body["dashboard"] != "none" || r.body["school"] != "none" {
		t.Errorf("nothing to tell: %s", r.raw)
	}
	m.want(m.enrolCode(f, "school_issued"), 200, "")
	r = m.call(m.admin, "POST", "/v1/factory-reset/notify", map[string]any{})
	if r.body["school"] != "not_supported" {
		t.Errorf("a school without the endpoint: %s", r.raw)
	}
	f.set(func(f *fakeSchool) { f.notices = []map[string]any{}; f.takeNotice = true })
	r = m.call(m.admin, "POST", "/v1/factory-reset/notify", map[string]any{})
	if r.body["school"] != "sent" {
		t.Errorf("school: %s", r.raw)
	}
	f.mu.Lock()
	n := f.notices
	f.mu.Unlock()
	if len(n) != 1 || n[0]["schema"] != 1.0 || n[0]["ownership"] != "school_issued" || len(n[0]) != 3 {
		t.Errorf("notice %v", n)
	}

	// A linked parent dashboard: erased and unlinked.
	var erased []string
	var mu sync.Mutex
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		erased = append(erased, r.Method+" "+r.URL.Path)
		mu.Unlock()
		w.WriteHeader(204)
	}))
	defer srv.Close()
	m.linkTo(srv.URL)
	r = m.call(m.admin, "POST", "/v1/factory-reset/notify", map[string]any{})
	if r.body["dashboard"] != "sent" || m.state()["linked"] != false {
		t.Errorf("dashboard: %s", r.raw)
	}
	mu.Lock()
	defer mu.Unlock()
	if len(erased) != 1 || erased[0] != "POST /api/devices/erase" {
		t.Errorf("dashboard calls %v", erased)
	}
}
