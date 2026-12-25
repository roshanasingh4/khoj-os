// Package ctl is the teacher side of Khoj OS hub mode, on 127.0.0.1:8736 only.
//
// It serves the teacher view (how many phones are connected, the Wi-Fi name and password, start and stop) and
// keeps khoj-hub.service in the state the policy and the teacher ask for. Starting and stopping needs the guardian
// PIN, which khoj-policyd checks. It counts phones; it never lists, names or logs them.
package ctl

import (
	"bufio"
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"math/big"
	"mime"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Config for the teacher service.
type Config struct {
	Listen    string // 127.0.0.1:8736
	Policyd   string // http://127.0.0.1:8731
	Web       string // http://127.0.0.1:8730 (system bar API for the teacher view)
	WWW       string // hub/www/teacher
	Shared    string // web/www/shared
	StateDir  string // /var/lib/khoj-hub-ctl: the teacher's switch and the Wi-Fi name and password
	RunDir    string // /run/khoj-hub: written by khoj-hub-net (hub.env, error)
	Systemctl string // "systemctl"
	Unit      string // khoj-hub.service
	Hostname  string // khoj.lan
	ARP       string // /proc/net/arp
	Every     time.Duration
}

const csp = "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; " +
	"connect-src 'self'; object-src 'none'; base-uri 'none'; form-action 'self'; frame-ancestors 'none'"

// Server is the teacher service.
type Server struct {
	cfg      Config
	client   *http.Client
	web      *httputil.ReverseProxy
	timePriv ed25519.PrivateKey // signs the hub time for lab computers (hubtime.go)
	now      func() time.Time
	mu       sync.Mutex // serialises start, stop and reconcile
	last     struct {
		policy     *policyState
		reachable  bool
		startedAt  time.Time
		failedAt   time.Time
		lastAction string
	}
}

type policyState struct {
	Onboarded bool   `json:"onboarded"`
	Mode      string `json:"mode"`
	Device    string `json:"device_id"`
	Name      string `json:"device_name"`
	Policy    struct {
		Hub      *string `json:"hub"`
		ExamMode bool    `json:"exam_mode"`
	} `json:"policy"`
}

// hubPolicy is the policy's "hub" field: off, teacher (the default) or on.
func (p *policyState) hubPolicy() string {
	if p == nil || p.Policy.Hub == nil {
		return "teacher"
	}
	switch *p.Policy.Hub {
	case "off", "on":
		return *p.Policy.Hub
	}
	return "teacher"
}

// New builds the service and makes sure the Wi-Fi name and password exist.
func New(cfg Config) (*Server, error) {
	if cfg.Systemctl == "" {
		cfg.Systemctl = "systemctl"
	}
	if cfg.Unit == "" {
		cfg.Unit = "khoj-hub.service"
	}
	if cfg.Hostname == "" {
		cfg.Hostname = "khoj.lan"
	}
	if cfg.ARP == "" {
		cfg.ARP = "/proc/net/arp"
	}
	if cfg.Every <= 0 {
		cfg.Every = 10 * time.Second
	}
	s := &Server{cfg: cfg, client: &http.Client{Timeout: 5 * time.Second}, now: time.Now}
	u, err := url.Parse(cfg.Web)
	if err != nil || u.Host == "" {
		return nil, fmt.Errorf("bad -web %q", cfg.Web)
	}
	s.web = &httputil.ReverseProxy{
		Rewrite: func(pr *httputil.ProxyRequest) {
			pr.SetURL(u)
			pr.Out.Host = u.Host
			pr.Out.Header.Del("Cookie")
			// The request passed this server's own same-origin check; khoj-web checks it again as its own page.
			if pr.In.Header.Get("Origin") != "" {
				pr.Out.Header.Set("Origin", "http://"+u.Host)
			}
		},
	}
	if err := os.MkdirAll(cfg.StateDir, 0o700); err != nil {
		return nil, err
	}
	if _, err := s.wifi(); err != nil {
		return nil, err
	}
	if s.timePriv, err = s.timeKey(); err != nil {
		return nil, err
	}
	// The switch file is there only while the switch is on (khoj-hub-ctl.path starts this service at boot when it
	// is); an "off" file from an older version is removed.
	if !s.switchOn() {
		if err := os.Remove(filepath.Join(cfg.StateDir, "switch")); err != nil && !errors.Is(err, os.ErrNotExist) {
			return nil, err
		}
	}
	return s, nil
}

/* ---------- Wi-Fi name and password ---------- */

type wifiCreds struct{ SSID, PSK string }

// wifi reads, or on first use makes, the hotspot's name and password. khoj-hub-net (root) reads the same file.
func (s *Server) wifi() (wifiCreds, error) {
	p := filepath.Join(s.cfg.StateDir, "wifi.env")
	if env, err := readEnv(p); err == nil && env["SSID"] != "" && len(env["PSK"]) >= 8 {
		return wifiCreds{env["SSID"], env["PSK"]}, nil
	}
	id, _ := os.ReadFile("/etc/machine-id")
	if len(bytes.TrimSpace(id)) == 0 {
		id = make([]byte, 16)
		_, _ = rand.Read(id)
	}
	sum := sha256.Sum256(append([]byte("khoj-hub:"), bytes.TrimSpace(id)...))
	ssid := "Khoj-" + strings.ToUpper(hex.EncodeToString(sum[:2]))
	// Ten digits: easy to read out in class and to type on any phone keyboard.
	var psk strings.Builder
	for i := 0; i < 10; i++ {
		n, err := rand.Int(rand.Reader, big.NewInt(10))
		if err != nil {
			return wifiCreds{}, err
		}
		psk.WriteByte(byte('0' + n.Int64()))
	}
	c := wifiCreds{ssid, psk.String()}
	tmp := p + ".tmp"
	if err := os.WriteFile(tmp, []byte("SSID="+c.SSID+"\nPSK="+c.PSK+"\n"), 0o600); err != nil {
		return wifiCreds{}, err
	}
	return c, os.Rename(tmp, p)
}

func readEnv(p string) (map[string]string, error) {
	f, err := os.Open(p)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	m := map[string]string{}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		k, v, ok := strings.Cut(strings.TrimSpace(sc.Text()), "=")
		if ok && !strings.HasPrefix(k, "#") {
			m[k] = strings.Trim(v, `"'`)
		}
	}
	return m, sc.Err()
}

/* ---------- The teacher's switch ---------- */

func (s *Server) switchOn() bool {
	b, err := os.ReadFile(filepath.Join(s.cfg.StateDir, "switch"))
	return err == nil && strings.TrimSpace(string(b)) == "on"
}

// setSwitch keeps the switch file only while the switch is on, so khoj-hub-ctl.path (PathExists=) starts this
// service at boot exactly when the teacher left the hub on.
func (s *Server) setSwitch(on bool) error {
	p := filepath.Join(s.cfg.StateDir, "switch")
	if !on {
		if err := os.Remove(p); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
		return nil
	}
	if err := os.WriteFile(p+".tmp", []byte("on\n"), 0o600); err != nil {
		return err
	}
	return os.Rename(p+".tmp", p)
}

/* ---------- policyd ---------- */

func (s *Server) policy(ctx context.Context) (*policyState, error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimSuffix(s.cfg.Policyd, "/")+"/v1/state", nil)
	res, err := s.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("policyd: %s", res.Status)
	}
	var st policyState
	if err := json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(&st); err != nil {
		return nil, err
	}
	return &st, nil
}

// checkPIN asks policyd. It returns nil, or the policyd status and body to pass on to the teacher view.
func (s *Server) checkPIN(ctx context.Context, pin string) (int, []byte, http.Header) {
	body, _ := json.Marshal(map[string]string{"guardian_pin": pin})
	req, _ := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimSuffix(s.cfg.Policyd, "/")+"/v1/pin/check", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	res, err := s.client.Do(req)
	if err != nil {
		return http.StatusServiceUnavailable, []byte(`{"error":"policy_unavailable"}`), nil
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(io.LimitReader(res.Body, 64<<10))
	return res.StatusCode, b, res.Header
}

/* ---------- systemd ---------- */

func (s *Server) unitState(ctx context.Context) string {
	out, _ := exec.CommandContext(ctx, s.cfg.Systemctl, "is-active", s.cfg.Unit).Output()
	st := strings.TrimSpace(string(out))
	if st == "" {
		return "unknown"
	}
	return st
}

func (s *Server) unit(ctx context.Context, verb string) error {
	cmd := exec.CommandContext(ctx, s.cfg.Systemctl, "--no-block", verb, s.cfg.Unit)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("systemctl %s: %v: %s", verb, err, bytes.TrimSpace(out))
	}
	return nil
}

/* ---------- Reconcile ---------- */

// allowed says whether the hub may run, and why not.
func allowed(p *policyState, reachable bool) (bool, string) {
	switch {
	case !reachable:
		return false, "policy_unavailable"
	case p.Policy.ExamMode:
		return false, "exam_mode"
	case p.hubPolicy() == "off":
		return false, "policy_off"
	}
	return true, ""
}

func (s *Server) desired(p *policyState, reachable bool) bool {
	ok, _ := allowed(p, reachable)
	return ok && (p.hubPolicy() == "on" || s.switchOn())
}

// Reconcile starts or stops khoj-hub.service to match the policy and the teacher's switch.
func (s *Server) Reconcile(ctx context.Context) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.reconcileLocked(ctx)
}

func (s *Server) reconcileLocked(ctx context.Context) {
	p, err := s.policy(ctx)
	s.last.policy, s.last.reachable = p, err == nil
	want := s.desired(p, err == nil)
	st := s.unitState(ctx)
	switch {
	case want && (st == "inactive" || st == "unknown"):
		s.do(ctx, "start")
	case want && st == "failed":
		// Don't hammer a hub that can't start (no Wi-Fi adapter, say): try again every two minutes.
		if time.Since(s.last.failedAt) > 2*time.Minute {
			s.last.failedAt = time.Now()
			s.do(ctx, "start")
		}
	case !want && (st == "active" || st == "activating" || st == "reloading"):
		s.do(ctx, "stop")
	}
}

func (s *Server) do(ctx context.Context, verb string) {
	if err := s.unit(ctx, verb); err != nil {
		log.Printf("hub %s failed: %v", verb, err)
		return
	}
	if verb == "start" {
		s.last.startedAt = time.Now()
	}
	s.last.lastAction = verb
	log.Printf("hub %s", verb)
}

// MayExit reports whether the service may exit for being idle (socket activation): only while nothing needs it to
// run. Not while the hub unit runs or is starting or stopping, the teacher's switch is on, the last policy check
// failed (it may be on), or the policy turns the hub on (khoj-policyd starts this service again for that, but it
// must not stop and start every few minutes). Exam mode pauses a policy of "on"; it is still "on" here.
func (s *Server) MayExit(ctx context.Context) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.switchOn() || !s.last.reachable || s.last.policy == nil || s.last.policy.hubPolicy() == "on" {
		return false
	}
	switch s.unitState(ctx) {
	case "inactive", "failed":
		return true
	}
	return false
}

// Run reconciles until ctx ends.
func (s *Server) Run(ctx context.Context) {
	t := time.NewTicker(s.cfg.Every)
	defer t.Stop()
	for {
		s.Reconcile(ctx)
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

/* ---------- Status ---------- */

// Status is GET /v1/status.
type Status struct {
	State      string  `json:"state"` // off | starting | on | stopping | failed
	Allowed    bool    `json:"allowed"`
	Reason     *string `json:"reason"` // policy_unavailable | exam_mode | policy_off | no_adapter | no_ap_support | network_failed | no_firewall
	Policy     string  `json:"policy"` // off | teacher | on
	Switch     bool    `json:"switch"`
	Clients    int     `json:"clients"`
	MaxClients *int    `json:"max_clients"`
	Adapter    *string `json:"adapter"` // usb-wifi | onboard-wifi | ethernet
	SSID       string  `json:"ssid"`
	Password   string  `json:"password"`
	Address    string  `json:"address"`
	IP         *string `json:"ip"`
	Device     string  `json:"device_name"`
	TimeKey    string  `json:"time_key"` // base64 Ed25519 public key of the hub time, for /etc/khoj/hub-time.conf
}

func strp(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func (s *Server) status(ctx context.Context) Status {
	p, err := s.policy(ctx)
	reachable := err == nil
	ok, why := allowed(p, reachable)
	st := Status{Allowed: ok, Reason: strp(why), Policy: p.hubPolicy(), Switch: s.switchOn(),
		Address: "http://" + s.cfg.Hostname + "/", TimeKey: s.TimePublicKey()}
	if p != nil {
		st.Device = p.Name
	}
	if c, err := s.wifi(); err == nil {
		st.SSID, st.Password = c.SSID, c.PSK
	}
	env, _ := readEnv(filepath.Join(s.cfg.RunDir, "hub.env"))
	switch s.unitState(ctx) {
	case "active":
		st.State = "on"
		if env["IFACE"] == "" {
			st.State = "starting"
		}
	case "activating", "reloading":
		st.State = "starting"
	case "deactivating":
		st.State = "stopping"
	case "failed":
		st.State = "failed"
	default:
		st.State = "off"
	}
	if e, err := os.ReadFile(filepath.Join(s.cfg.RunDir, "error")); err == nil && st.State != "on" && why == "" {
		if code := strings.TrimSpace(string(e)); code != "" {
			st.Reason = &code
			if st.State == "off" && s.desired(p, reachable) {
				st.State = "failed"
			}
		}
	}
	if st.State == "on" {
		st.Adapter, st.IP = strp(env["KIND"]), strp(env["ADDR"])
		if n, err := strconv.Atoi(env["MAX_CLIENTS"]); err == nil {
			st.MaxClients = &n
		}
		st.Clients = countClients(s.cfg.ARP, env["IFACE"])
	}
	return st
}

// countClients counts the devices the hub's network interface has talked to recently (complete ARP entries).
// Only the number is used.
func countClients(arp, iface string) int {
	if iface == "" {
		return 0
	}
	f, err := os.Open(arp)
	if err != nil {
		return 0
	}
	defer f.Close()
	n := 0
	sc := bufio.NewScanner(f)
	sc.Scan() // header
	for sc.Scan() {
		// IP address, HW type, Flags, HW address, Mask, Device
		fs := strings.Fields(sc.Text())
		if len(fs) >= 6 && fs[5] == iface && fs[2] != "0x0" && fs[3] != "00:00:00:00:00:00" {
			n++
		}
	}
	return n
}

/* ---------- HTTP ---------- */

func (s *Server) hostOK(r *http.Request) bool {
	h, port, err := net.SplitHostPort(r.Host)
	if err != nil {
		return false
	}
	_, lport, _ := net.SplitHostPort(s.cfg.Listen)
	return (h == "127.0.0.1" || h == "localhost") && port == lport
}

func (s *Server) sameOrigin(r *http.Request) bool {
	o := r.Header.Get("Origin")
	if o == "" {
		// Not a browser (or a very old one): only allowed when the browser says nothing about the site either.
		return r.Header.Get("Sec-Fetch-Site") == ""
	}
	return o == "http://"+r.Host
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func errJSON(w http.ResponseWriter, status int, code string) {
	writeJSON(w, status, map[string]string{"error": code})
}

// ServeHTTP handles the teacher view and its API.
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h := w.Header()
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Referrer-Policy", "no-referrer")
	if !s.hostOK(r) {
		http.Error(w, "misdirected request", http.StatusMisdirectedRequest)
		return
	}
	write := r.Method != http.MethodGet && r.Method != http.MethodHead
	if write {
		if !s.sameOrigin(r) {
			errJSON(w, http.StatusForbidden, "forbidden_origin")
			return
		}
		if mt, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type")); mt != "application/json" {
			errJSON(w, http.StatusUnsupportedMediaType, "bad_request")
			return
		}
	}
	p := r.URL.Path
	switch {
	case p == "/time/v1" && !write:
		s.serveTime(w, r)
	case p == "/v1/status" && !write:
		writeJSON(w, http.StatusOK, s.status(r.Context()))
	case (p == "/v1/start" || p == "/v1/stop") && r.Method == http.MethodPost:
		s.startStop(w, r, p == "/v1/start")
	case p == "/api/policyd/v1/state" && !write:
		// For the shared runtime's lock screen and time warnings; read only.
		s.web.ServeHTTP(w, r)
	case strings.HasPrefix(p, "/api/system/"):
		s.web.ServeHTTP(w, r)
	case write:
		errJSON(w, http.StatusMethodNotAllowed, "method_not_allowed")
	case p == "/":
		s.file(w, r, s.cfg.WWW, "index.html", pageTypes)
	case strings.HasPrefix(p, "/shared/i18n/") && catalogName(strings.TrimPrefix(p, "/shared/i18n/")):
		// The shared runtime's string catalogs: .json from that one folder (its loader, i18n.js, is a page file).
		s.file(w, r, s.cfg.Shared, strings.TrimPrefix(p, "/shared/"), catalogTypes)
	case strings.HasPrefix(p, "/shared/"):
		s.file(w, r, s.cfg.Shared, strings.TrimPrefix(p, "/shared/"), pageTypes)
	case strings.HasPrefix(p, "/i18n/"):
		// The teacher view's own catalogs (hub/www/teacher/i18n/<code>.json), so it shows in all eight languages.
		if rel := strings.TrimPrefix(p, "/i18n/"); catalogName(rel) {
			s.file(w, r, s.cfg.WWW, "i18n/"+rel, catalogTypes)
		} else {
			http.NotFound(w, r)
		}
	case p == "/classroom/hook.js":
		// The shared runtime imports the classroom hook on every screen; the teacher view has none (khoj-web
		// answers the same way without the classroom component).
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		w.Header().Set("Cache-Control", "no-cache")
		_, _ = io.WriteString(w, "// no classroom hook in the teacher view\nexport {};\n")
	case strings.HasPrefix(p, "/reader-mode/") && s.cfg.Shared != "":
		// The reading layer (contrast and text size), beside the design system as khoj-web serves it; without it,
		// theme.js is an empty module, which every shared screen imports.
		dir, rel := filepath.Join(filepath.Dir(filepath.Clean(s.cfg.Shared)), "reader-mode"), strings.TrimPrefix(p, "/reader-mode/")
		if st, err := os.Stat(filepath.Join(dir, "theme.js")); rel == "theme.js" && (err != nil || !st.Mode().IsRegular()) {
			w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
			w.Header().Set("Cache-Control", "no-cache")
			_, _ = io.WriteString(w, "// the reading layer is not installed\nexport {};\n")
			return
		}
		s.file(w, r, dir, rel, pageTypes)
	case len(p) > 1 && !strings.Contains(p[1:], "/"):
		s.file(w, r, s.cfg.WWW, p[1:], pageTypes)
	default:
		http.NotFound(w, r)
	}
}

func (s *Server) startStop(w http.ResponseWriter, r *http.Request, start bool) {
	var in struct {
		PIN string `json:"guardian_pin"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 4<<10)).Decode(&in); err != nil || in.PIN == "" {
		errJSON(w, http.StatusUnauthorized, "pin_required")
		return
	}
	code, body, hdr := s.checkPIN(r.Context(), in.PIN)
	if code != http.StatusNoContent && code != http.StatusOK {
		if ra := hdr.Get("Retry-After"); ra != "" {
			w.Header().Set("Retry-After", ra)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(code)
		_, _ = w.Write(body)
		return
	}
	s.mu.Lock()
	p, err := s.policy(r.Context())
	if ok, why := allowed(p, err == nil); start && !ok {
		s.mu.Unlock()
		writeJSON(w, http.StatusConflict, map[string]string{"error": "not_allowed", "reason": why})
		return
	}
	if !start && p.hubPolicy() == "on" {
		s.mu.Unlock()
		writeJSON(w, http.StatusConflict, map[string]string{"error": "policy_on"})
		return
	}
	if err := s.setSwitch(start); err != nil {
		s.mu.Unlock()
		errJSON(w, http.StatusInternalServerError, "failed")
		return
	}
	if start {
		_ = os.Remove(filepath.Join(s.cfg.RunDir, "error")) // best effort; khoj-hub-net writes it again if it fails
		s.last.failedAt = time.Time{}
	}
	s.reconcileLocked(r.Context())
	s.mu.Unlock()
	writeJSON(w, http.StatusOK, s.status(r.Context()))
}

// What the teacher view serves: its pages and the design system, and string catalogs from the two i18n folders only.
var (
	pageTypes    = map[string]bool{".html": true, ".css": true, ".js": true, ".svg": true, ".woff2": true}
	catalogTypes = map[string]bool{".json": true}
)

// catalogName: "<code>.json" with a two-letter language code, nothing else (no folders, no other files).
func catalogName(rel string) bool {
	code, ok := strings.CutSuffix(rel, ".json")
	return ok && len(code) == 2 && code[0] >= 'a' && code[0] <= 'z' && code[1] >= 'a' && code[1] <= 'z'
}

func (s *Server) file(w http.ResponseWriter, r *http.Request, dir, rel string, types map[string]bool) {
	ext := path.Ext(rel)
	if rel == "" || strings.HasPrefix(rel, ".") || strings.Contains(rel, "..") || !types[ext] {
		http.NotFound(w, r)
		return
	}
	f, err := os.Open(filepath.Join(dir, filepath.FromSlash(rel)))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil || st.IsDir() {
		http.NotFound(w, r)
		return
	}
	h := w.Header()
	if ext == ".js" {
		h.Set("Content-Type", "text/javascript; charset=utf-8")
	}
	h.Set("Cache-Control", "no-cache")
	h.Set("Content-Security-Policy", csp)
	h.Set("Cross-Origin-Opener-Policy", "same-origin")
	h.Set("Cross-Origin-Resource-Policy", "same-origin")
	http.ServeContent(w, r, rel, st.ModTime(), f)
}

// ErrLoopback is returned for a listen address that isn't loopback.
var ErrLoopback = errors.New("the teacher view listens on loopback only")

// CheckListen refuses non-loopback listen addresses.
func CheckListen(addr string) error {
	h, _, err := net.SplitHostPort(addr)
	if err != nil {
		return err
	}
	if ip := net.ParseIP(h); h != "localhost" && (ip == nil || !ip.IsLoopback()) {
		return ErrLoopback
	}
	return nil
}
