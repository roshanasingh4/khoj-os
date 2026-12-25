package lockdown

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/roshanasingh4/khoj-os/exam/internal/model"
)

func TestRuleset(t *testing.T) {
	strict := model.DefaultProfile()
	strict.ID, strict.Name = "strict", model.Text{En: "Strict"}
	strict.Apps = []string{"khoj-coding"}
	_ = strict.Validate()
	rs := Ruleset(strict, 1000, nil, nil, []string{"10.0.0.1"})
	for _, want := range []string{"table inet khoj_exam", "meta skuid != 1000 accept", "meta skuid 1000 ip daddr != 127.0.0.0/8 tcp dport 80 counter redirect to :8760", "ct status dnat ip daddr 127.0.0.1 tcp dport 8760 accept", "tcp dport { 8735, 8760 } accept",
		"tcp dport 8733 meta skuid != 0", "dport { 515, 631, 9100 }", "reject with tcp reset"} {
		if !strings.Contains(rs, want) {
			t.Errorf("strict ruleset lacks %q:\n%s", want, rs)
		}
	}
	if strings.Contains(rs, "udp dport 53") || strings.Contains(rs, "@sites4 tcp") {
		t.Errorf("internet off still opens DNS or sites:\n%s", rs)
	}

	open := strict
	open.Apps = []string{"khoj-wiki"}
	open.Internet = model.Internet{Mode: "allowlist", Sites: []string{"*.wikipedia.org"}}
	open.Devices.Printing = true
	rs = Ruleset(open, 1000, []string{"198.51.100.7"}, []string{"2001:db8::7"}, []string{"10.0.0.1", "fd00::1"})
	for _, want := range []string{"ip daddr != @sites4 tcp dport 80 counter redirect to :8760", "elements = { 198.51.100.7 }", "elements = { 2001:db8::7 }", "ip daddr 10.0.0.1 udp dport 53 accept",
		"ip6 daddr fd00::1 udp dport 53 accept", "ip daddr @sites4 tcp dport { 80, 443 } accept", "tcp dport { 631, 8734, 8760 } accept"} {
		if !strings.Contains(rs, want) {
			t.Errorf("open ruleset lacks %q:\n%s", want, rs)
		}
	}
	if strings.Contains(rs, "9100") || strings.Contains(rs, "8735") {
		t.Errorf("open ruleset blocks printing or opens coding:\n%s", rs)
	}
}

func TestHostsFor(t *testing.T) {
	h := hostsFor([]string{"*.wikipedia.org", "ncert.nic.in"})
	if len(h) != 7 || h[0] != "wikipedia.org" || h[1] != "www.wikipedia.org" || h[6] != "ncert.nic.in" {
		t.Errorf("%v", h)
	}
}

// Apply and Lift with no nft, udevadm or systemctl: the files still appear and go.
func TestApplyLiftFiles(t *testing.T) {
	d := t.TempDir()
	sys := filepath.Join(d, "sys")
	dev := filepath.Join(sys, "bus/usb/devices/1-1:1.0")
	_ = os.MkdirAll(dev, 0o755)
	_ = os.WriteFile(filepath.Join(dev, "bInterfaceClass"), []byte("08\n"), 0o644)
	_ = os.WriteFile(filepath.Join(dev, "authorized"), []byte("1\n"), 0o644)
	l := New(Options{Sysfs: sys, RunDir: filepath.Join(d, "run"), UdevDir: filepath.Join(d, "udev"), ModprobeDir: filepath.Join(d, "modprobe"),
		PolicydSock: filepath.Join(d, "none.sock"), StudentUID: 1000, ResolvConf: filepath.Join(d, "resolv.conf")})
	p := model.DefaultProfile()
	p.ID, p.Name = "strict", model.Text{En: "Strict"}
	_ = p.Validate()
	st := l.Apply("e1", p)
	if !strings.HasPrefix(st["usb"], "blocked") || st["policyd"] != "unreachable" {
		t.Errorf("status %v", st)
	}
	if b, _ := os.ReadFile(filepath.Join(dev, "authorized")); strings.TrimSpace(string(b)) != "0" {
		t.Errorf("usb storage still authorised: %q", b)
	}
	if _, err := os.Stat(filepath.Join(d, "udev", "70-khoj-exam-usb.rules")); err != nil {
		t.Error(err)
	}
	if b, _ := os.ReadFile(filepath.Join(d, "run", "kiosk.env")); !strings.Contains(string(b), "KHOJ_START_URL=http://127.0.0.1:8760/") {
		t.Errorf("kiosk.env %q", b)
	}
	l.Lift()
	if _, err := os.Stat(filepath.Join(d, "udev", "70-khoj-exam-usb.rules")); !os.IsNotExist(err) {
		t.Error("udev rule left behind")
	}
	if b, _ := os.ReadFile(filepath.Join(dev, "authorized")); strings.TrimSpace(string(b)) != "1" {
		t.Errorf("usb storage not restored: %q", b)
	}
	if _, err := os.Stat(filepath.Join(d, "run", "kiosk.env")); !os.IsNotExist(err) {
		t.Error("kiosk.env left behind")
	}
}
