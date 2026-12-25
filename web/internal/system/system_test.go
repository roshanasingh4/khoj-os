package system

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

// fakeBus answers busctl and amixer commands from a table keyed by the arguments after the common flags.
type fakeBus struct {
	answers map[string]string
	calls   []string
}

func (f *fakeBus) run(_ context.Context, name string, args ...string) ([]byte, error) {
	var key string
	switch name {
	case "busctl":
		key = "busctl " + strings.Join(args[3:], " ") // drop --system --json=short --timeout=3
	case "amixer":
		key = "amixer " + strings.Join(args[3:], " ") // drop -c 0 -M
	default:
		return nil, fmt.Errorf("unexpected %s", name)
	}
	f.calls = append(f.calls, key)
	out, ok := f.answers[key]
	if !ok {
		return nil, errors.New("no such object")
	}
	return []byte(out), nil
}

func newFake(answers map[string]string) (*Linux, *fakeBus) {
	f := &fakeBus{answers: answers}
	return &Linux{Run: f.run}, f
}

const (
	nmState  = "busctl get-property org.freedesktop.NetworkManager /org/freedesktop/NetworkManager org.freedesktop.NetworkManager State PrimaryConnection PrimaryConnectionType"
	upower   = "busctl get-property org.freedesktop.UPower /org/freedesktop/UPower/devices/DisplayDevice org.freedesktop.UPower.Device IsPresent Type Percentage State TimeToEmpty"
	canOff   = "busctl call org.freedesktop.login1 /org/freedesktop/login1 org.freedesktop.login1.Manager CanPowerOff"
	canBoot  = "busctl call org.freedesktop.login1 /org/freedesktop/login1 org.freedesktop.login1.Manager CanReboot"
	devices  = "busctl call org.freedesktop.NetworkManager /org/freedesktop/NetworkManager org.freedesktop.NetworkManager GetDevices"
	amixerMa = "amixer sget Master"
)

var wifiAnswers = func() map[string]string {
	m := map[string]string{}
	m[nmState] = `{"type":"u","data":70}
{"type":"o","data":"/org/freedesktop/NetworkManager/ActiveConnection/3"}
{"type":"s","data":"802-11-wireless"}
`
	m["busctl get-property org.freedesktop.NetworkManager /org/freedesktop/NetworkManager/ActiveConnection/3 org.freedesktop.NetworkManager.Connection.Active SpecificObject"] = `{"type":"o","data":"/org/freedesktop/NetworkManager/AccessPoint/7"}`
	m["busctl get-property org.freedesktop.NetworkManager /org/freedesktop/NetworkManager/AccessPoint/7 org.freedesktop.NetworkManager.AccessPoint Ssid Strength"] = `{"type":"ay","data":[83,104,97,114,109,97,32,72,111,109,101]}
{"type":"y","data":64}`
	m[upower] = `{"type":"b","data":true}
{"type":"u","data":2}
{"type":"d","data":81.6}
{"type":"u","data":2}
{"type":"x","data":5400}`
	m[canOff] = `{"type":"s","data":["yes"]}`
	m[canBoot] = `{"type":"s","data":["challenge"]}`
	m[amixerMa] = `Simple mixer control 'Master',0
  Capabilities: pvolume pswitch
  Playback channels: Front Left - Front Right
  Limits: Playback 0 - 87
  Front Left: Playback 57 [65%] [-22.50dB] [on]
  Front Right: Playback 57 [65%] [-22.50dB] [on]
`
	m[devices] = `{"type":"ao","data":[["/org/freedesktop/NetworkManager/Devices/1","/org/freedesktop/NetworkManager/Devices/2"]]}`
	m["busctl get-property org.freedesktop.NetworkManager /org/freedesktop/NetworkManager/Devices/1 org.freedesktop.NetworkManager.Device DeviceType"] = `{"type":"u","data":1}`
	m["busctl get-property org.freedesktop.NetworkManager /org/freedesktop/NetworkManager/Devices/2 org.freedesktop.NetworkManager.Device DeviceType"] = `{"type":"u","data":2}`
	m["busctl call org.freedesktop.NetworkManager /org/freedesktop/NetworkManager/Devices/2 org.freedesktop.NetworkManager.Device.Wireless RequestScan a{sv} 0"] = ``
	m["busctl call org.freedesktop.NetworkManager /org/freedesktop/NetworkManager/Devices/2 org.freedesktop.NetworkManager.Device.Wireless GetAllAccessPoints"] = `{"type":"ao","data":[["/ap/1","/ap/2","/ap/3","/ap/4"]]}`
	m["busctl get-property org.freedesktop.NetworkManager /org/freedesktop/NetworkManager/Devices/2 org.freedesktop.NetworkManager.Device.Wireless ActiveAccessPoint"] = `{"type":"o","data":"/ap/2"}`
	m["busctl get-property org.freedesktop.NetworkManager /ap/1 org.freedesktop.NetworkManager.AccessPoint Ssid Strength Flags WpaFlags RsnFlags"] = `{"type":"ay","data":[83,99,104,111,111,108]}
{"type":"y","data":90}
{"type":"u","data":1}
{"type":"u","data":0}
{"type":"u","data":392}`
	m["busctl get-property org.freedesktop.NetworkManager /ap/2 org.freedesktop.NetworkManager.AccessPoint Ssid Strength Flags WpaFlags RsnFlags"] = `{"type":"ay","data":[72,111,109,101]}
{"type":"y","data":40}
{"type":"u","data":1}
{"type":"u","data":0}
{"type":"u","data":392}`
	m["busctl get-property org.freedesktop.NetworkManager /ap/3 org.freedesktop.NetworkManager.AccessPoint Ssid Strength Flags WpaFlags RsnFlags"] = `{"type":"ay","data":[83,99,104,111,111,108]}
{"type":"y","data":30}
{"type":"u","data":1}
{"type":"u","data":0}
{"type":"u","data":392}`
	m["busctl get-property org.freedesktop.NetworkManager /ap/4 org.freedesktop.NetworkManager.AccessPoint Ssid Strength Flags WpaFlags RsnFlags"] = `{"type":"ay","data":[67,97,102,101]}
{"type":"y","data":55}
{"type":"u","data":0}
{"type":"u","data":0}
{"type":"u","data":0}`
	return m
}()

func TestStatus(t *testing.T) {
	l, _ := newFake(wifiAnswers)
	st := l.Status(context.Background())
	n := st.Network
	if n.State != "connected" || n.Kind == nil || *n.Kind != "wifi" || n.SSID == nil || *n.SSID != "Sharma Home" || n.Strength == nil || *n.Strength != 64 {
		t.Fatalf("network: %+v", n)
	}
	b := st.Battery
	if b == nil || b.Percent != 82 || b.Charging || b.Plugged || b.MinutesLeft == nil || *b.MinutesLeft != 90 {
		t.Fatalf("battery: %+v", b)
	}
	if st.Volume == nil || st.Volume.Percent != 65 || st.Volume.Muted {
		t.Fatalf("volume: %+v", st.Volume)
	}
	if !st.Power.CanPowerOff || !st.Power.CanReboot {
		t.Fatalf("power: %+v", st.Power)
	}
}

func TestStatusWithNothing(t *testing.T) {
	l, _ := newFake(map[string]string{})
	st := l.Status(context.Background())
	if st.Network.State != "unavailable" || st.Battery != nil || st.Volume != nil || st.Power.CanPowerOff {
		t.Fatalf("got %+v", st)
	}
}

func TestDesktopHasNoBattery(t *testing.T) {
	a := map[string]string{upower: `{"type":"b","data":false}
{"type":"u","data":0}
{"type":"d","data":0}
{"type":"u","data":0}
{"type":"x","data":0}`}
	l, _ := newFake(a)
	if b := l.battery(context.Background()); b != nil {
		t.Fatalf("got %+v", b)
	}
}

func TestEthernet(t *testing.T) {
	l, _ := newFake(map[string]string{nmState: `{"type":"u","data":70}
{"type":"o","data":"/org/freedesktop/NetworkManager/ActiveConnection/1"}
{"type":"s","data":"802-3-ethernet"}`})
	n := l.network(context.Background())
	if n.State != "connected" || *n.Kind != "ethernet" || n.SSID != nil {
		t.Fatalf("got %+v", n)
	}
}

func TestDisconnected(t *testing.T) {
	l, _ := newFake(map[string]string{nmState: `{"type":"u","data":20}
{"type":"o","data":"/"}
{"type":"s","data":""}`})
	if n := l.network(context.Background()); n.State != "disconnected" || n.Kind != nil {
		t.Fatalf("got %+v", n)
	}
}

func TestWiFiList(t *testing.T) {
	l, _ := newFake(wifiAnswers)
	w, err := l.WiFiNetworks(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if !w.Available || len(w.Networks) != 3 {
		t.Fatalf("got %+v", w)
	}
	if w.Networks[0].SSID != "Home" || !w.Networks[0].Active || !w.Networks[0].Secure {
		t.Fatalf("connected network should be first: %+v", w.Networks)
	}
	if w.Networks[1].SSID != "School" || w.Networks[1].Strength != 90 {
		t.Fatalf("strongest School AP should win: %+v", w.Networks)
	}
	if w.Networks[2].SSID != "Cafe" || w.Networks[2].Secure {
		t.Fatalf("open network: %+v", w.Networks)
	}
}

type nmcliCall struct {
	args  string
	stdin string
}

func TestWiFiConnect(t *testing.T) {
	l, _ := newFake(wifiAnswers)
	var calls []nmcliCall
	failUp := false
	l.RunIn = func(_ context.Context, stdin []byte, name string, args ...string) ([]byte, error) {
		a := name + " " + strings.Join(args, " ")
		calls = append(calls, nmcliCall{a, string(stdin)})
		if failUp && strings.Contains(a, " up ") {
			return nil, errors.New("activation failed")
		}
		return nil, nil
	}
	l.Async = func(f func()) { f() }
	if err := l.WiFiConnect(context.Background(), "School", "secret123"); err != nil {
		t.Fatalf("connect: %v", err)
	}
	if len(calls) != 3 || !strings.Contains(calls[0].args, "connection delete id Khoj Wi-Fi: School") ||
		!strings.Contains(calls[1].args, "connection add type wifi con-name Khoj Wi-Fi: School") ||
		!strings.HasSuffix(calls[2].args, "passwd-file /dev/stdin") || calls[2].stdin != "802-11-wireless-security.psk:secret123\n" {
		t.Fatalf("calls %+v", calls)
	}
	for _, c := range calls {
		if strings.Contains(c.args, "secret123") {
			t.Fatalf("password on a command line: %s", c.args)
		}
	}
	// A failed join deletes the connection it made.
	calls, failUp = nil, true
	if err := l.WiFiConnect(context.Background(), "School", "wrongpass"); err != nil {
		t.Fatal(err)
	}
	if last := calls[len(calls)-1].args; !strings.Contains(last, "connection delete id Khoj Wi-Fi: School") {
		t.Fatalf("not cleaned up: %+v", calls)
	}
	if err := l.WiFiConnect(context.Background(), "School", ""); !errors.Is(err, ErrInvalid) {
		t.Fatalf("secure network without password: %v", err)
	}
	if err := l.WiFiConnect(context.Background(), "Nowhere", "secret123"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("unknown network: %v", err)
	}
	if err := l.WiFiConnect(context.Background(), "School", "short"); !errors.Is(err, ErrInvalid) {
		t.Fatalf("short password: %v", err)
	}
}

func TestNoWiFiAdapter(t *testing.T) {
	l, _ := newFake(map[string]string{devices: `{"type":"ao","data":[[]]}`})
	w, err := l.WiFiNetworks(context.Background())
	if err != nil || w.Available || w.Networks == nil {
		t.Fatalf("got %+v %v", w, err)
	}
}

func TestParseAmixer(t *testing.T) {
	v, err := parseAmixer("  Mono: Playback 31 [100%] [0.00dB] [off]\n")
	if err != nil || v.Percent != 100 || !v.Muted {
		t.Fatalf("got %+v %v", v, err)
	}
	if _, err := parseAmixer("Simple mixer control 'Master',0\n  Capabilities: pswitch\n"); err == nil {
		t.Fatal("no volume should be an error")
	}
}

func TestSetVolume(t *testing.T) {
	a := map[string]string{amixerMa: wifiAnswers[amixerMa], "amixer -q sset Master 40% unmute": ""}
	l, f := newFake(a)
	p, m := 40, false
	if _, err := l.SetVolume(context.Background(), &p, &m); err != nil {
		t.Fatalf("set: %v (%v)", err, f.calls)
	}
	bad := 140
	if _, err := l.SetVolume(context.Background(), &bad, nil); !errors.Is(err, ErrInvalid) {
		t.Fatalf("140%%: %v", err)
	}
}

func TestPowerAction(t *testing.T) {
	a := map[string]string{"busctl call org.freedesktop.login1 /org/freedesktop/login1 org.freedesktop.login1.Manager PowerOff b false": ""}
	l, _ := newFake(a)
	if err := l.PowerAction(context.Background(), "poweroff"); err != nil {
		t.Fatal(err)
	}
	if err := l.PowerAction(context.Background(), "reboot"); err == nil {
		t.Fatal("reboot should fail: no answer in the table")
	}
	if err := l.PowerAction(context.Background(), "halt"); !errors.Is(err, ErrInvalid) {
		t.Fatalf("halt: %v", err)
	}
}

func TestRedact(t *testing.T) {
	got := strings.Join(redact([]string{"x", "psk", "s", "hunter22", "y"}), " ")
	if strings.Contains(got, "hunter22") {
		t.Fatalf("password leaked: %s", got)
	}
}

func TestSessionVolumeFirst(t *testing.T) {
	var got []string
	pol := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		got = append(got, r.Method+" "+r.URL.Path+" "+string(b))
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"percent":40,"muted":false}`)
	}))
	defer pol.Close()
	u, _ := url.Parse(pol.URL)
	amixerRan := false
	l := &Linux{AlsaCard: "0", Session: &PolicydVolume{Base: u}, Run: func(ctx context.Context, name string, args ...string) ([]byte, error) {
		if name == "amixer" {
			amixerRan = true
		}
		return nil, errors.New("no")
	}}
	p := 40
	v, err := l.SetVolume(context.Background(), &p, nil)
	if err != nil || v.Percent != 40 || amixerRan {
		t.Fatalf("%+v %v amixer=%v", v, err, amixerRan)
	}
	if len(got) != 1 || got[0] != `POST /v1/volume {"percent":40}` {
		t.Fatalf("%q", got)
	}
	if v, err := l.volume(context.Background()); err != nil || v.Percent != 40 || amixerRan {
		t.Fatalf("get: %+v %v", v, err)
	}
}

func TestSessionVolumeFallsBackToAmixer(t *testing.T) {
	pol := httptest.NewServer(http.NotFoundHandler()) // an older policyd
	defer pol.Close()
	u, _ := url.Parse(pol.URL)
	var calls []string
	l := &Linux{AlsaCard: "0", Session: &PolicydVolume{Base: u}, Run: func(ctx context.Context, name string, args ...string) ([]byte, error) {
		calls = append(calls, name+" "+strings.Join(args, " "))
		return []byte("  Front Left: Playback 26 [50%] [on]\n"), nil
	}}
	v, err := l.volume(context.Background())
	if err != nil || v.Percent != 50 || len(calls) == 0 || !strings.HasPrefix(calls[0], "amixer -c 0") {
		t.Fatalf("%+v %v %q", v, err, calls)
	}
}

const savedList = "Wired connection 1:802-3-ethernet\n" +
	"Khoj Wi-Fi\\: Home:802-11-wireless\n" +
	"Khoj Wi-Fi\\: Cafe\\:2:802-11-wireless\n" +
	"School:802-11-wireless\n" // saved by someone else: not khoj-web's to forget

func TestWiFiSavedAndForget(t *testing.T) {
	l, _ := newFake(wifiAnswers)
	var calls []string
	l.RunIn = func(_ context.Context, stdin []byte, name string, args ...string) ([]byte, error) {
		calls = append(calls, name+" "+strings.Join(args, " "))
		if strings.Join(args, " ") == "-t -f NAME,TYPE connection show" {
			return []byte(savedList), nil
		}
		return nil, nil
	}
	saved, err := l.savedWiFi(context.Background())
	if err != nil || !saved["Home"] || !saved["Cafe:2"] || saved["School"] || len(saved) != 2 {
		t.Fatalf("%v %v", saved, err)
	}
	w, err := l.WiFiNetworks(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range w.Networks {
		if n.Saved != (n.SSID == "Home") {
			t.Fatalf("saved flags: %+v", w.Networks)
		}
	}
	calls = nil
	if err := l.WiFiForget(context.Background(), "Home"); err != nil {
		t.Fatal(err)
	}
	if len(calls) != 2 || calls[1] != "nmcli connection delete id Khoj Wi-Fi: Home" {
		t.Fatalf("%q", calls)
	}
	calls = nil
	if err := l.WiFiForget(context.Background(), "School"); !errors.Is(err, ErrNotFound) || len(calls) != 1 {
		t.Fatalf("not ours: %v %q", err, calls)
	}
	if err := l.WiFiForget(context.Background(), ""); !errors.Is(err, ErrInvalid) {
		t.Fatalf("empty: %v", err)
	}
}

func TestSplitTerse(t *testing.T) {
	got := splitTerse(`a\:b:c\\d:`)
	if len(got) != 3 || got[0] != "a:b" || got[1] != `c\d` || got[2] != "" {
		t.Fatalf("%q", got)
	}
}
