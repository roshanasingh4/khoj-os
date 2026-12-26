// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package enforce

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/roshanasingh4/khoj-os/policyd/internal/policy"
)

type recorder struct {
	mu   sync.Mutex
	cmds []string
	fail map[string]error
}

func (r *recorder) run(_ context.Context, name string, args ...string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	c := strings.Join(append([]string{name}, args...), " ")
	r.cmds = append(r.cmds, c)
	return r.fail[c]
}

func (r *recorder) take() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	c := r.cmds
	r.cmds = nil
	return c
}

func newSystem(t *testing.T) (*System, *recorder) {
	t.Helper()
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "etc/polkit-1/rules.d"), 0o755); err != nil {
		t.Fatal(err)
	}
	rec := &recorder{fail: map[string]error{}}
	return &System{Root: root, Run: rec.run, Log: slog.New(slog.NewTextHandler(io.Discard, nil))}, rec
}

func desired(p policy.Policy, blocked bool) Desired {
	return Desired{
		Browser:       ChromiumPolicy(p, blocked),
		Blocked:       blocked,
		InstallLocked: !p.InstallAllowed,
		FamilyDNS:     p.FamilyFilter,
	}
}

func readFile(t *testing.T, s *System, rel string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(s.Root, rel))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func exists(s *System, rel string) bool {
	_, err := os.Stat(filepath.Join(s.Root, rel))
	return err == nil
}

func TestSystemApplyDefault(t *testing.T) {
	s, rec := newSystem(t)
	ctx := context.Background()
	if err := s.Apply(ctx, desired(policy.Default(), false)); err != nil {
		t.Fatal(err)
	}
	var browser map[string]any
	if err := json.Unmarshal([]byte(readFile(t, s, BrowserPolicyPath)), &browser); err != nil {
		t.Fatal(err)
	}
	if browser["ForceGoogleSafeSearch"] != true || browser["DnsOverHttpsMode"] != "off" {
		t.Errorf("browser policy %v", browser)
	}
	if exists(s, KioskEnvPath) {
		t.Error("kiosk env written while allowed")
	}
	if !strings.Contains(readFile(t, s, PolkitRulePath), "polkit.Result.NO") {
		t.Error("install lock rule does not deny")
	}
	if !strings.Contains(readFile(t, s, ResolvedPath), "DNS=1.1.1.3#family.cloudflare-dns.com") {
		t.Error("resolved drop-in missing family DNS")
	}
	want := []string{"systemctl try-restart systemd-resolved.service", "nft -f " + filepath.Join(s.Root, NftPath),
		"nft -f " + filepath.Join(s.Root, ClassroomNftPath)}
	if got := rec.take(); !slices.Equal(got, want) {
		t.Errorf("commands %q, want %q", got, want)
	}
	// Nothing changed: nothing is run again.
	if err := s.Apply(ctx, desired(policy.Default(), false)); err != nil {
		t.Fatal(err)
	}
	if got := rec.take(); len(got) != 0 {
		t.Errorf("second apply ran %q", got)
	}
}

func TestSystemBlockedRestartsKioskOnce(t *testing.T) {
	s, rec := newSystem(t)
	ctx := context.Background()
	p := policy.Default()
	_ = s.Apply(ctx, desired(p, false))
	rec.take()

	_ = s.Apply(ctx, desired(p, true))
	if got := readFile(t, s, KioskEnvPath); got != "KHOJ_START_URL="+BlockedPage+"\n" {
		t.Errorf("kiosk env %q", got)
	}
	if got := rec.take(); !slices.Equal(got, []string{"systemctl try-restart " + strings.Join(SessionUnits, " ")}) {
		t.Errorf("block: %q", got)
	}
	_ = s.Apply(ctx, desired(p, true))
	if got := rec.take(); len(got) != 0 {
		t.Errorf("still blocked: %q", got)
	}
	_ = s.Apply(ctx, desired(p, false))
	if exists(s, KioskEnvPath) {
		t.Error("kiosk env left after unblock")
	}
	if got := rec.take(); !slices.Equal(got, []string{"systemctl try-restart " + strings.Join(SessionUnits, " ")}) {
		t.Errorf("unblock: %q", got)
	}
}

func TestSystemInstallAllowedAndDNSOff(t *testing.T) {
	s, rec := newSystem(t)
	ctx := context.Background()
	_ = s.Apply(ctx, desired(policy.Default(), false))
	rec.take()
	p := policy.Default()
	p.InstallAllowed = true
	p.FamilyFilter = false
	if err := s.Apply(ctx, desired(p, false)); err != nil {
		t.Fatal(err)
	}
	if rule := readFile(t, s, PolkitRulePath); !strings.Contains(rule, "polkit.Result.YES") || strings.Contains(rule, "Result.NO;") {
		t.Errorf("rule when allowed:\n%s", rule)
	}
	if exists(s, ResolvedPath) || exists(s, NftPath) {
		t.Error("DNS filter files left")
	}
	want := []string{"systemctl try-restart systemd-resolved.service", "nft delete table inet " + NftTable}
	if got := rec.take(); !slices.Equal(got, want) {
		t.Errorf("commands %q, want %q", got, want)
	}
}

func TestSystemRetriesFailedCommand(t *testing.T) {
	s, rec := newSystem(t)
	ctx := context.Background()
	nft := "nft -f " + filepath.Join(s.Root, NftPath)
	rec.fail[nft] = errors.New("no nftables")
	if err := s.Apply(ctx, desired(policy.Default(), false)); err == nil {
		t.Error("nft failure not reported")
	}
	if !exists(s, BrowserPolicyPath) {
		t.Error("browser policy not written when DNS failed")
	}
	rec.take()
	delete(rec.fail, nft)
	if err := s.Apply(ctx, desired(policy.Default(), false)); err != nil {
		t.Fatal(err)
	}
	if got := rec.take(); !slices.Equal(got, []string{nft}) {
		t.Errorf("retry ran %q", got)
	}
}

func TestSystemWithoutPolkit(t *testing.T) {
	s, _ := newSystem(t)
	_ = os.RemoveAll(filepath.Join(s.Root, "etc/polkit-1"))
	if err := s.Apply(context.Background(), desired(policy.Default(), false)); err != nil {
		t.Fatal(err)
	}
	if exists(s, PolkitRulePath) {
		t.Error("polkit rule written without polkit")
	}
}

func TestSessionAndPowerOff(t *testing.T) {
	s, rec := newSystem(t)
	ctx := context.Background()
	if !s.SessionActive(ctx) {
		t.Error("session not active")
	}
	rec.fail["systemctl is-active --quiet "+strings.Join(SessionUnits, " ")] = errors.New("inactive")
	if s.SessionActive(ctx) {
		t.Error("session active")
	}
	_ = s.PowerOff(ctx)
	if got := rec.take(); got[len(got)-1] != "systemctl poweroff" {
		t.Errorf("power off ran %q", got)
	}
}

func TestSessionActiveFromRunDir(t *testing.T) {
	s, rec := newSystem(t)
	units := filepath.Join(s.Root, "run/systemd/units")
	if err := os.MkdirAll(units, 0o755); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if s.SessionActive(ctx) {
		t.Error("active without an invocation link")
	}
	if err := os.Symlink("0123abcd", filepath.Join(units, "invocation:"+KioskUnit)); err != nil {
		t.Fatal(err)
	}
	if !s.SessionActive(ctx) {
		t.Error("not active with an invocation link")
	}
	if got := rec.take(); len(got) != 0 {
		t.Errorf("ran %q", got)
	}
}

func TestNftRules(t *testing.T) {
	r := NftRules()
	for _, want := range []string{"table inet khoj_policyd {", "delete table inet khoj_policyd", "hook output",
		"ip daddr { 1.1.1.3, 1.0.0.3 }", "ip6 daddr { 2606:4700:4700::1113, 2606:4700:4700::1003 }",
		"th dport { 53, 853 } reject", `oifname "lo" accept`} {
		if !strings.Contains(r, want) {
			t.Errorf("nft rules missing %q:\n%s", want, r)
		}
	}
}

func list(t *testing.T, m map[string]any, key string) []string {
	t.Helper()
	v, ok := m[key].([]string)
	if !ok {
		t.Fatalf("%s is %T", key, m[key])
	}
	return v
}

func modes() map[string]policy.Policy {
	normal := policy.Default()
	only := policy.Default()
	only.AllowedSitesOnly = true
	exam := policy.Default()
	exam.ExamMode = true
	return map[string]policy.Policy{"normal": normal, "allowed only": only, "exam": exam}
}

func TestLockdownInEveryMode(t *testing.T) {
	for name, p := range modes() {
		for _, blocked := range []bool{false, true} {
			m := ChromiumPolicy(p, blocked)
			if m["DeveloperToolsAvailability"] != 2 || m["IncognitoModeAvailability"] != 1 ||
				m["BrowserGuestModeEnabled"] != false || m["BrowserAddPersonEnabled"] != false {
				t.Errorf("%s (blocked %v): lockdown keys missing: %v", name, blocked, m)
			}
			bl := list(t, m, "URLBlocklist")
			for _, b := range BaseBlocklist {
				if !slices.Contains(bl, b) {
					t.Errorf("%s (blocked %v): %s not blocked", name, blocked, b)
				}
			}
			for _, a := range list(t, m, "URLAllowlist") {
				if strings.HasPrefix(a, "khoj://") || a == "chrome://*" {
					t.Errorf("%s: allowlist has %s", name, a)
				}
			}
		}
	}
}

func TestChromiumPolicy(t *testing.T) {
	p := policy.Default()
	p.BlockedSites = []string{"games.example.com", "*.social.example"}
	m := ChromiumPolicy(p, false)
	bl := list(t, m, "URLBlocklist")
	if !slices.Contains(bl, ".games.example.com") || !slices.Contains(bl, "social.example") || slices.Contains(bl, "*") {
		t.Errorf("blocklist %v", bl)
	}
	al := list(t, m, "URLAllowlist")
	for _, want := range append(append(slices.Clone(InternalAllowed), BookSources...), OwnPages...) {
		if !slices.Contains(al, want) {
			t.Errorf("allowlist misses %s: %v", want, al)
		}
	}
	if m["ForceYouTubeRestrict"] != 1 || m["ForceBingSafeSearch"] != 2 || m["DnsOverHttpsMode"] != "off" {
		t.Errorf("safe search %v", m)
	}

	p.SafeSearch, p.FamilyFilter = false, false
	m = ChromiumPolicy(p, false)
	for _, k := range []string{"ForceGoogleSafeSearch", "ForceYouTubeRestrict", "DnsOverHttpsMode"} {
		if _, ok := m[k]; ok {
			t.Errorf("%s set with safe search and family filter off", k)
		}
	}
}

func TestDisallowedAppsBlocked(t *testing.T) {
	for name, p := range modes() {
		p.AllowedApps = []string{"khoj-browser", "khoj-books", "khoj-wiki"}
		m := ChromiumPolicy(p, false)
		bl, al := list(t, m, "URLBlocklist"), list(t, m, "URLAllowlist")
		for _, pat := range []string{"http://127.0.0.1:8735", "http://127.0.0.1:8733", "http://127.0.0.1:8730/coding",
			"http://localhost:8735", "http://localhost.:8733", "http://[::1]:8735", "http://localhost:8730/coding"} {
			if !slices.Contains(bl, pat) || slices.Contains(al, pat) {
				t.Errorf("%s: %s not blocked", name, pat)
			}
		}
		if slices.Contains(bl, "http://127.0.0.1:8734") || slices.Contains(bl, "http://localhost:8734") ||
			slices.Contains(bl, "http://127.0.0.1:8730/books") {
			t.Errorf("%s: an allowed app is blocked: %v", name, bl)
		}
		if name != "normal" && !slices.Contains(al, "http://127.0.0.1:8734") {
			t.Errorf("%s: allowed wiki not on the allowlist: %v", name, al)
		}
	}
}

func TestChromiumPolicyAllowedOnly(t *testing.T) {
	p := policy.Default()
	p.AllowedSitesOnly = true
	p.AllowedSites = []string{"ncert.nic.in", "*.wikipedia.org"}
	m := ChromiumPolicy(p, false)
	if bl := list(t, m, "URLBlocklist"); !slices.Contains(bl, "*") {
		t.Errorf("blocklist %v", bl)
	}
	al := list(t, m, "URLAllowlist")
	for _, want := range []string{LocalPages, HubPages, "chrome://newtab", ".ncert.nic.in", "wikipedia.org", "http://127.0.0.1:8735"} {
		if !slices.Contains(al, want) {
			t.Errorf("allowlist %v lacks %s", al, want)
		}
	}
}

func TestChromiumPolicyExam(t *testing.T) {
	p := policy.Default()
	p.ExamMode = true
	p.ExamSites = []string{"*.forms.example.com"}
	p.AllowedSitesOnly = true
	p.AllowedSites = []string{"other.example.com"}
	m := ChromiumPolicy(p, false)
	allow := list(t, m, "URLAllowlist")
	if !slices.Contains(allow, "forms.example.com") || slices.Contains(allow, ".other.example.com") || !slices.Contains(allow, LocalPages) {
		t.Errorf("exam allowlist %v", allow)
	}
	if !slices.Contains(list(t, m, "URLBlocklist"), "http://127.0.0.1:8733") {
		t.Error("tutor open in exam mode")
	}
	if m["DownloadRestrictions"] != 3 {
		t.Errorf("exam lock %v", m)
	}
}

func TestChromiumPolicyBlocked(t *testing.T) {
	p := policy.Default()
	p.AllowedSitesOnly = true
	p.AllowedSites = []string{"ncert.nic.in"}
	m := ChromiumPolicy(p, true)
	if bl := list(t, m, "URLBlocklist"); !slices.Contains(bl, "*") {
		t.Errorf("blocklist %v", bl)
	}
	if got := list(t, m, "URLAllowlist"); !slices.Equal(got, []string{BlockedPage, LocalAPI}) {
		t.Errorf("allowlist %v", got)
	}
	if m["ForceGoogleSafeSearch"] != true {
		t.Error("safe search dropped while blocked")
	}
}

// lab/'s lab.conf is written only when a lab setting is given.
func TestSystemLabConf(t *testing.T) {
	s, _ := newSystem(t)
	p := filepath.Join(s.Root, LabConfPath)
	if err := s.Apply(context.Background(), Desired{}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(p); !os.IsNotExist(err) {
		t.Fatalf("lab.conf written without a lab setting: %v", err)
	}
	if err := s.Apply(context.Background(), Desired{Lab: &LabConf{Mode: true}}); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(p); string(b) != "LAB_MODE=on\nMY_WORK=usb\n" {
		t.Errorf("lab.conf %q", b)
	}
	if err := s.Apply(context.Background(), Desired{Lab: &LabConf{MyWork: "hub"}}); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(p); string(b) != "LAB_MODE=off\nMY_WORK=hub\n" {
		t.Errorf("lab.conf %q", b)
	}
	if fi, _ := os.Stat(p); fi.Mode().Perm() != 0o644 {
		t.Errorf("lab.conf mode %v", fi.Mode().Perm())
	}
}

// Security review P9: in normal mode every local port is closed except
// Khoj's own services and the allowed apps, under every loopback name.
func TestUnknownLoopbackPortsClosed(t *testing.T) {
	p := policy.Default()
	p.AllowedApps = slices.DeleteFunc(slices.Clone(p.AllowedApps), func(a string) bool { return a == "khoj-wiki" })
	m := ChromiumPolicy(p, false)
	bl, al := list(t, m, "URLBlocklist"), list(t, m, "URLAllowlist")
	for _, h := range LoopbackHosts {
		if !slices.Contains(bl, h) {
			t.Errorf("blocklist misses %s", h)
		}
	}
	for _, want := range []string{"http://127.0.0.1:8730", "http://localhost:8730", "http://[::1]:8740", "http://127.0.0.1:8733", "http://localhost.:8735"} {
		if !slices.Contains(al, want) {
			t.Errorf("allowlist misses %s", want)
		}
	}
	for _, not := range []string{"http://127.0.0.1:8731", "http://127.0.0.1:8734", "http://localhost:8734", "http://127.0.0.1:8000"} {
		if slices.Contains(al, not) {
			t.Errorf("allowlist has %s", not)
		}
	}
	if !slices.Contains(bl, "http://127.0.0.1:8734") {
		t.Error("the wiki, not allowed, is not blocked")
	}
}

// HUB_URL goes in lab.conf as the hub's origin, only for a plain http
// address.
func TestSystemLabConfHubURL(t *testing.T) {
	s, _ := newSystem(t)
	p := filepath.Join(s.Root, LabConfPath)
	for in, want := range map[string]string{
		"http://10.42.0.1:8753":            "HUB_URL=http://10.42.0.1:8753\n",
		"http://khoj-hub.local:8753/x?y=1": "HUB_URL=http://khoj-hub.local:8753\n",
		"https://school.example":           "",
		"http://u:p@10.0.0.1":              "",
		"http://10.0.0.1;reboot":           "",
		"":                                 "",
	} {
		if err := s.Apply(context.Background(), Desired{Lab: &LabConf{MyWork: "hub", HubURL: in}}); err != nil {
			t.Fatal(err)
		}
		if b, _ := os.ReadFile(p); string(b) != "LAB_MODE=off\nMY_WORK=hub\n"+want {
			t.Errorf("%q: lab.conf %q", in, b)
		}
	}
}
