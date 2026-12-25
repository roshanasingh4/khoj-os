// Package lockdown locks a lab PC down for an exam and lifts it afterwards:
//
//   - nftables (table inet khoj_exam): the student's programs reach only the
//     exam page on this PC (127.0.0.1:8760), the local apps the profile
//     allows, and the profile's allowlisted sites. Nobody but root reaches
//     the tutor. Printing ports are closed unless the profile allows printing.
//   - USB storage: a runtime udev rule and modprobe rule, and every USB
//     mass-storage interface already plugged in is de-authorised (and checked
//     again every few seconds).
//   - khoj-policyd is asked to switch the browser and apps to exam mode
//     (POST /v1/exam on its admin socket, docs/contracts.md); its answer is
//     the acknowledgement shown to the invigilator.
//   - The kiosk is pointed at the exam page (/run/khoj-exam/kiosk.env, read by
//     a khoj-kiosk.service drop-in) and restarted.
//
// Everything is written under /run, so a reboot starts clean and the agent
// applies it again if the exam is still running.
package lockdown

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/roshanasingh4/khoj-os/exam/internal/model"
)

// ExamPort is the agent's exam page on loopback.
const ExamPort = 8760

// TutorPort is khoj-tutor's API, closed to everyone but root during an exam.
const TutorPort = 8733

// Options say where things are; tests point them into a scratch folder.
type Options struct {
	Nft         string // nft binary, "" to skip the firewall
	Sysfs       string // /sys
	RunDir      string // /run/khoj-exam
	UdevDir     string // /run/udev/rules.d
	ModprobeDir string // /run/modprobe.d
	Udevadm     string // udevadm, "" to skip
	Systemctl   string // systemctl, "" to skip
	KioskUnit   string // khoj-kiosk.service
	PolicydSock string // /run/khoj/policyd.sock, "" to skip
	StudentUID  int    // the kiosk user's uid
	ResolvConf  string // /etc/resolv.conf
	Log         *slog.Logger
}

// Lockdown holds what is applied.
type Lockdown struct {
	opt Options

	mu       sync.Mutex
	exam     string
	prof     model.Profile
	ruleset  string
	deauth   []string
	status   map[string]string
	lastPost time.Time
	v4, v6   []string
	resolved time.Time
}

// New makes a Lockdown.
func New(opt Options) *Lockdown {
	if opt.Log == nil {
		opt.Log = slog.Default()
	}
	if opt.KioskUnit == "" {
		opt.KioskUnit = "khoj-kiosk.service"
	}
	if opt.ResolvConf == "" {
		opt.ResolvConf = "/etc/resolv.conf"
	}
	return &Lockdown{opt: opt, status: map[string]string{}}
}

// Active returns the exam that is locked, or "".
func (l *Lockdown) Active() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.exam
}

// Status is a copy of the last status, for the invigilator.
func (l *Lockdown) Status() map[string]string {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := map[string]string{}
	for k, v := range l.status {
		out[k] = v
	}
	return out
}

// Apply locks the PC for an exam. Calling it again with the same exam and
// profile only refreshes what can drift (site addresses, USB, policyd).
func (l *Lockdown) Apply(exam string, p model.Profile) map[string]string {
	l.mu.Lock()
	defer l.mu.Unlock()
	fresh := l.exam != exam || !sameProfile(l.prof, p)
	l.exam, l.prof = exam, p
	if fresh {
		l.opt.Log.Info("exam lockdown on", "exam", exam, "profile", p.ID)
		l.status = map[string]string{"exam": exam, "profile": p.ID}
		l.resolved = time.Time{}
	}
	l.firewall()
	l.usb(!p.Devices.USBStorage)
	if fresh || time.Since(l.lastPost) > 30*time.Second {
		l.policyd(true)
		l.lastPost = time.Now()
	}
	if fresh {
		l.kiosk(true)
	}
	l.status["printing"] = onOff(p.Devices.Printing, "allowed", "blocked")
	l.status["clipboard"] = onOff(p.Devices.Clipboard, "allowed", "blocked")
	l.status["screenshots"] = onOff(p.Devices.Screenshots, "allowed", "blocked")
	out := map[string]string{}
	for k, v := range l.status {
		out[k] = v
	}
	return out
}

func onOff(b bool, yes, no string) string {
	if b {
		return yes
	}
	return no
}

func sameProfile(a, b model.Profile) bool {
	x, _ := json.Marshal(a)
	y, _ := json.Marshal(b)
	return bytes.Equal(x, y)
}

// Lift undoes everything.
func (l *Lockdown) Lift() {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.exam == "" {
		return
	}
	l.opt.Log.Info("exam lockdown off", "exam", l.exam)
	if l.opt.Nft != "" {
		if err := run(l.opt.Nft, "table inet khoj_exam\ndelete table inet khoj_exam\n", "-f", "-"); err != nil {
			l.opt.Log.Error("nft", "err", err)
		}
	}
	l.ruleset = ""
	l.usb(false)
	l.policyd(false)
	l.kiosk(false)
	l.exam = ""
	l.status = map[string]string{}
}

// ---------- Firewall ----------

// Ruleset returns the nftables ruleset for a profile. sites are the
// addresses of the allowlisted sites, resolvers the DNS servers.
func Ruleset(p model.Profile, uid int, sites4, sites6, resolvers []string) string {
	var b strings.Builder
	ports := []int{ExamPort}
	for _, a := range p.Apps {
		if port, ok := model.AppPorts[a]; ok {
			ports = append(ports, port)
		}
	}
	if p.Devices.Printing {
		ports = append(ports, 631) // the local print service (CUPS), which then prints as its own user
	}
	slices.Sort(ports)
	ports = slices.Compact(ports)
	ps := make([]string, len(ports))
	for i, p := range ports {
		ps[i] = fmt.Sprint(p)
	}
	b.WriteString("table inet khoj_exam\ndelete table inet khoj_exam\n")
	b.WriteString("table inet khoj_exam {\n")
	fmt.Fprintf(&b, "\tset sites4 {\n\t\ttype ipv4_addr\n\t\tflags interval\n%s\t}\n", elements(sites4))
	fmt.Fprintf(&b, "\tset sites6 {\n\t\ttype ipv6_addr\n\t\tflags interval\n%s\t}\n", elements(sites6))
	b.WriteString("\tchain output {\n\t\ttype filter hook output priority 0; policy accept;\n")
	fmt.Fprintf(&b, "\t\toifname \"lo\" tcp dport %d meta skuid != 0 counter reject with tcp reset comment \"no tutor in exams\"\n", TutorPort)
	if !p.Devices.Printing {
		b.WriteString("\t\toifname != \"lo\" tcp dport { 515, 631, 9100 } counter reject with tcp reset comment \"no printing\"\n")
	}
	// Replies on loopback that the kernel sends without a socket (a closing connection to the exam page) carry no
	// user, so they would fall through to the rejects below.
	b.WriteString("\t\toifname \"lo\" ct state established,related accept\n")
	fmt.Fprintf(&b, "\t\tmeta skuid != %d accept\n", uid)
	fmt.Fprintf(&b, "\t\toifname \"lo\" tcp dport { %s } accept\n", strings.Join(ps, ", "))
	// Web requests the nat chain below sent to the "closed" page. The hooks still see the first interface they were
	// routed to, so this matches on the rewritten address rather than on lo.
	fmt.Fprintf(&b, "\t\tct status dnat ip daddr 127.0.0.1 tcp dport %d accept\n", ExamPort)
	if p.Internet.Mode == "allowlist" {
		for _, r := range resolvers {
			fam := "ip"
			if strings.Contains(r, ":") {
				fam = "ip6"
			}
			fmt.Fprintf(&b, "\t\t%s daddr %s udp dport 53 accept\n\t\t%s daddr %s tcp dport 53 accept\n", fam, r, fam, r)
		}
		b.WriteString("\t\tip daddr @sites4 tcp dport { 80, 443 } accept\n\t\tip daddr @sites4 udp dport 443 accept\n")
		b.WriteString("\t\tip6 daddr @sites6 tcp dport { 80, 443 } accept\n\t\tip6 daddr @sites6 udp dport 443 accept\n")
	}
	b.WriteString("\t\tmeta l4proto tcp counter reject with tcp reset comment \"exam lockdown\"\n")
	b.WriteString("\t\tcounter reject with icmpx admin-prohibited comment \"exam lockdown\"\n")
	b.WriteString("\t}\n")
	// Plain web requests to other sites go to the exam page's "closed during the exam" answer instead of a
	// browser error. (Secure sites can't be answered for; the browser policy shows its own blocked page.)
	b.WriteString("\tchain nat_output {\n\t\ttype nat hook output priority -100; policy accept;\n")
	allowed := ""
	if p.Internet.Mode == "allowlist" {
		allowed = " ip daddr != @sites4"
	}
	fmt.Fprintf(&b, "\t\tmeta skuid %d ip daddr != 127.0.0.0/8%s tcp dport 80 counter redirect to :%d comment \"closed page\"\n", uid, allowed, ExamPort)
	b.WriteString("\t}\n}\n")
	return b.String()
}

func elements(addrs []string) string {
	if len(addrs) == 0 {
		return ""
	}
	return "\t\telements = { " + strings.Join(addrs, ", ") + " }\n"
}

// hostsFor turns site patterns into names to resolve. A wildcard opens its
// base name and the www, en and hi names at the firewall; the browser policy
// matches every subdomain by name.
func hostsFor(sites []string) []string {
	var out []string
	for _, s := range sites {
		if base, ok := strings.CutPrefix(s, "*."); ok {
			out = append(out, base, "www."+base, "en."+base, "hi."+base, "en.m."+base, "hi.m."+base)
		} else {
			out = append(out, s)
		}
	}
	return out
}

func resolve(hosts []string) (v4, v6 []string) {
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	seen := map[string]bool{}
	for _, h := range hosts {
		ips, err := net.DefaultResolver.LookupIPAddr(ctx, h)
		if err != nil {
			continue
		}
		for _, ip := range ips {
			s := ip.IP.String()
			if seen[s] || ip.IP.IsLoopback() || ip.IP.IsUnspecified() {
				continue
			}
			seen[s] = true
			if ip.IP.To4() != nil {
				v4 = append(v4, s)
			} else {
				v6 = append(v6, s)
			}
		}
	}
	sort.Strings(v4)
	sort.Strings(v6)
	return v4, v6
}

func (l *Lockdown) resolvers() []string {
	b, err := os.ReadFile(l.opt.ResolvConf)
	if err != nil {
		return nil
	}
	var out []string
	for _, line := range strings.Split(string(b), "\n") {
		f := strings.Fields(line)
		if len(f) >= 2 && f[0] == "nameserver" && net.ParseIP(f[1]) != nil {
			out = append(out, f[1])
		}
	}
	return out
}

func (l *Lockdown) firewall() {
	if l.opt.Nft == "" {
		l.status["firewall"] = "skipped"
		return
	}
	var v4, v6, res []string
	if l.prof.Internet.Mode == "allowlist" {
		if time.Since(l.resolved) > time.Minute {
			l.v4, l.v6 = resolve(hostsFor(l.prof.Internet.Sites))
			l.resolved = time.Now()
		}
		v4, v6 = l.v4, l.v6
		res = l.resolvers()
	}
	rs := Ruleset(l.prof, l.opt.StudentUID, v4, v6, res)
	if rs == l.ruleset {
		return
	}
	if err := run(l.opt.Nft, rs, "-f", "-"); err != nil {
		l.opt.Log.Error("nft", "err", err)
		l.status["firewall"] = "failed: " + firstLine(err.Error())
		return
	}
	l.ruleset = rs
	l.status["firewall"] = "on"
	if l.prof.Internet.Mode == "allowlist" {
		l.status["sites"] = fmt.Sprintf("%d addresses", len(v4)+len(v6))
	} else {
		l.status["sites"] = "none"
	}
}

func firstLine(s string) string {
	s, _, _ = strings.Cut(strings.TrimSpace(s), "\n")
	if len(s) > 120 {
		s = s[:120]
	}
	return s
}

func run(bin, stdin string, args ...string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	c := exec.CommandContext(ctx, bin, args...)
	c.Stdin = strings.NewReader(stdin)
	out, err := c.CombinedOutput()
	if err != nil {
		return fmt.Errorf("%s: %v: %s", filepath.Base(bin), err, out)
	}
	return nil
}

// ---------- USB storage ----------

const udevRule = `# Khoj OS exam mode: USB storage is off while the exam runs (written by khoj-exam-agent, removed after the exam).
ACTION=="add|change", SUBSYSTEM=="usb", ENV{DEVTYPE}=="usb_interface", ATTR{bInterfaceClass}=="08", ATTR{authorized}="0"
ACTION=="add", SUBSYSTEM=="block", ENV{ID_BUS}=="usb", ENV{UDISKS_IGNORE}="1"
`

const modprobeRule = "# Khoj OS exam mode: no USB storage drivers while the exam runs.\ninstall usb-storage /bin/false\ninstall uas /bin/false\n"

func (l *Lockdown) usb(block bool) {
	rule := filepath.Join(l.opt.UdevDir, "70-khoj-exam-usb.rules")
	mod := filepath.Join(l.opt.ModprobeDir, "khoj-exam-usb.conf")
	if !block {
		_ = os.Remove(rule)
		_ = os.Remove(mod)
		for _, p := range l.deauth {
			_ = os.WriteFile(p, []byte("1"), 0o644)
		}
		l.deauth = nil
		// After a power cut the list above is gone: turn every mass-storage interface back on.
		matches, _ := filepath.Glob(filepath.Join(l.opt.Sysfs, "bus/usb/devices/*/bInterfaceClass"))
		for _, m := range matches {
			if b, err := os.ReadFile(m); err == nil && strings.TrimSpace(string(b)) == "08" {
				auth := filepath.Join(filepath.Dir(m), "authorized")
				if cur, err := os.ReadFile(auth); err == nil && strings.TrimSpace(string(cur)) == "0" {
					_ = os.WriteFile(auth, []byte("1"), 0o644)
				}
			}
		}
		l.udevReload()
		if l.exam != "" {
			l.status["usb"] = "allowed"
		}
		return
	}
	var errs []string
	for _, f := range []struct{ path, body string }{{rule, udevRule}, {mod, modprobeRule}} {
		if err := os.MkdirAll(filepath.Dir(f.path), 0o755); err != nil {
			errs = append(errs, err.Error())
			continue
		}
		if b, _ := os.ReadFile(f.path); string(b) != f.body {
			if err := os.WriteFile(f.path, []byte(f.body), 0o644); err != nil {
				errs = append(errs, err.Error())
			} else if f.path == rule {
				l.udevReload()
			}
		}
	}
	n := l.sweepUSB()
	switch {
	case len(errs) > 0:
		l.status["usb"] = "failed: " + firstLine(errs[0])
	case n > 0:
		l.status["usb"] = fmt.Sprintf("blocked (%d removed)", len(l.deauth))
	default:
		l.status["usb"] = "blocked"
	}
}

// sweepUSB de-authorises every USB mass-storage interface. It returns how
// many it turned off now.
func (l *Lockdown) sweepUSB() int {
	matches, _ := filepath.Glob(filepath.Join(l.opt.Sysfs, "bus/usb/devices/*/bInterfaceClass"))
	n := 0
	for _, m := range matches {
		b, err := os.ReadFile(m)
		if err != nil || strings.TrimSpace(string(b)) != "08" {
			continue
		}
		auth := filepath.Join(filepath.Dir(m), "authorized")
		if cur, err := os.ReadFile(auth); err == nil && strings.TrimSpace(string(cur)) == "0" {
			continue
		}
		if err := os.WriteFile(auth, []byte("0"), 0o644); err != nil {
			l.opt.Log.Error("usb", "interface", filepath.Dir(m), "err", err)
			continue
		}
		if !slices.Contains(l.deauth, auth) {
			l.deauth = append(l.deauth, auth)
		}
		n++
	}
	return n
}

func (l *Lockdown) udevReload() {
	if l.opt.Udevadm != "" {
		_ = run(l.opt.Udevadm, "", "control", "--reload")
	}
}

// Refresh re-checks what can drift while an exam runs: USB, site addresses.
// It returns the number of USB devices it turned off.
func (l *Lockdown) Refresh() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.exam == "" {
		return 0
	}
	n := 0
	if !l.prof.Devices.USBStorage {
		n = l.sweepUSB()
	}
	return n
}

// ---------- khoj-policyd ----------

// PolicydExam is the body of POST /v1/exam on policyd's admin socket.
type PolicydExam struct {
	Active      bool     `json:"active"`
	ExamID      string   `json:"exam_id"`
	StartURL    string   `json:"start_url,omitempty"`
	Sites       []string `json:"sites"`
	Apps        []string `json:"apps"`
	Printing    bool     `json:"printing"`
	Screenshots bool     `json:"screenshots"`
	Clipboard   bool     `json:"clipboard"`
	USBStorage  bool     `json:"usb_storage"`
	Downloads   bool     `json:"downloads"`
}

func (l *Lockdown) policyd(active bool) {
	if l.opt.PolicydSock == "" {
		l.status["policyd"] = "skipped"
		return
	}
	body := PolicydExam{Active: active, ExamID: l.exam, Sites: []string{}, Apps: []string{}}
	if active {
		body.StartURL = fmt.Sprintf("http://127.0.0.1:%d/", ExamPort)
		if l.prof.Internet.Mode == "allowlist" {
			body.Sites = l.prof.Internet.Sites
		}
		body.Apps = l.prof.Apps
		body.Printing, body.Screenshots, body.Clipboard, body.USBStorage = l.prof.Devices.Printing, l.prof.Devices.Screenshots, l.prof.Devices.Clipboard, l.prof.Devices.USBStorage
	}
	b, _ := json.Marshal(body)
	hc := &http.Client{Timeout: 5 * time.Second, Transport: &http.Transport{
		DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
			var d net.Dialer
			return d.DialContext(ctx, "unix", l.opt.PolicydSock)
		},
	}}
	req, _ := http.NewRequest(http.MethodPost, "http://policyd/v1/exam", bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	res, err := hc.Do(req)
	if err != nil {
		l.status["policyd"] = "unreachable"
		l.opt.Log.Warn("policyd", "err", err)
		return
	}
	defer res.Body.Close()
	var ack struct {
		Exam *struct {
			Active    bool   `json:"active"`
			ExamID    string `json:"exam_id"`
			AppliedAt string `json:"applied_at"`
		} `json:"exam"`
	}
	_ = json.NewDecoder(res.Body).Decode(&ack)
	switch {
	case res.StatusCode == 200 && ack.Exam != nil && ack.Exam.Active == active && (!active || ack.Exam.ExamID == l.exam):
		l.status["policyd"] = "acknowledged"
	case res.StatusCode == 404 || res.StatusCode == 405:
		// An older policyd without exam profiles: the firewall and USB rules still hold.
		l.status["policyd"] = "unsupported"
	default:
		l.status["policyd"] = fmt.Sprintf("refused (%d)", res.StatusCode)
	}
}

// ---------- Kiosk ----------

func (l *Lockdown) kiosk(on bool) {
	env := filepath.Join(l.opt.RunDir, "kiosk.env")
	if on {
		if err := os.MkdirAll(l.opt.RunDir, 0o755); err != nil {
			l.status["kiosk"] = "failed"
			return
		}
		if err := os.WriteFile(env, []byte(fmt.Sprintf("KHOJ_START_URL=http://127.0.0.1:%d/\n", ExamPort)), 0o644); err != nil {
			l.status["kiosk"] = "failed"
			return
		}
		l.status["kiosk"] = "exam page"
	} else {
		if err := os.Remove(env); err != nil && !errors.Is(err, os.ErrNotExist) {
			l.opt.Log.Error("kiosk", "err", err)
		}
	}
	if l.opt.Systemctl != "" {
		if err := run(l.opt.Systemctl, "", "try-restart", l.opt.KioskUnit); err != nil {
			l.opt.Log.Warn("kiosk restart", "err", err)
		}
	}
}
