// Package system reads and changes the machine's state for the Khoj OS system bar: network (NetworkManager),
// battery (UPower), volume (ALSA) and power (logind).
//
// D-Bus is reached through busctl (part of systemd) so khoj-web stays a standard-library Go program.
package system

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"os/exec"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Status is GET /api/system/status.
type Status struct {
	Network Network  `json:"network"`
	Battery *Battery `json:"battery"`
	Volume  *Volume  `json:"volume"`
	Power   Power    `json:"power"`
}

// Network is the primary connection.
type Network struct {
	State    string  `json:"state"`    // connected, limited, connecting, disconnected, unavailable
	Kind     *string `json:"kind"`     // wifi, ethernet, other, or null
	SSID     *string `json:"ssid"`     // Wi-Fi name, or null
	Strength *int    `json:"strength"` // Wi-Fi signal 0-100, or null
}

// Battery is the laptop battery. It is null on desktop PCs.
type Battery struct {
	Percent     int  `json:"percent"`
	Charging    bool `json:"charging"`
	Plugged     bool `json:"plugged"`
	MinutesLeft *int `json:"minutes_left"`
}

// Volume is the main output volume.
type Volume struct {
	Percent int  `json:"percent"`
	Muted   bool `json:"muted"`
}

// Power says which power actions logind allows.
type Power struct {
	CanPowerOff bool `json:"can_poweroff"`
	CanReboot   bool `json:"can_reboot"`
}

// WiFi is GET /api/system/wifi.
type WiFi struct {
	Available bool          `json:"available"` // there is a Wi-Fi adapter
	Networks  []WiFiNetwork `json:"networks"`
}

// WiFiNetwork is one network in range.
type WiFiNetwork struct {
	SSID     string `json:"ssid"`
	Strength int    `json:"strength"`
	Secure   bool   `json:"secure"`
	Active   bool   `json:"active"`
	Saved    bool   `json:"saved"` // a "Khoj Wi-Fi: <ssid>" connection exists (Settings shows Forget)
}

// Errors the API maps to codes.
var (
	ErrUnavailable = errors.New("unavailable")
	ErrNotFound    = errors.New("not_found")
	ErrInvalid     = errors.New("invalid")
	ErrDenied      = errors.New("denied")
)

// Runner runs a command and returns its standard output.
type Runner func(ctx context.Context, name string, args ...string) ([]byte, error)

// StdinRunner runs a command with the given standard input (used to keep secrets off command lines).
type StdinRunner func(ctx context.Context, stdin []byte, name string, args ...string) ([]byte, error)

// ExecRunner runs real commands.
func ExecRunner(ctx context.Context, name string, args ...string) ([]byte, error) {
	return ExecRunnerIn(ctx, nil, name, args...)
}

// ExecRunnerIn runs real commands, writing stdin to their standard input.
func ExecRunnerIn(ctx context.Context, stdin []byte, name string, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	if stdin != nil {
		cmd.Stdin = bytes.NewReader(stdin)
	}
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		msg := strings.TrimSpace(stderr.String())
		if strings.Contains(msg, "Access denied") || strings.Contains(msg, "Interactive authentication required") ||
			strings.Contains(msg, "not authorized") {
			return out, fmt.Errorf("%w: %s", ErrDenied, msg)
		}
		return out, fmt.Errorf("%s %s: %w: %s", name, strings.Join(redact(args), " "), err, msg)
	}
	return out, nil
}

// redact hides Wi-Fi passwords in error messages.
func redact(args []string) []string {
	out := append([]string(nil), args...)
	for i := range out {
		if i > 1 && out[i-2] == "psk" && out[i-1] == "s" {
			out[i] = "***"
		}
	}
	return out
}

// Linux is the real system.
type Linux struct {
	Run      Runner
	RunIn    StdinRunner  // for nmcli with a password on stdin
	Async    func(func()) // runs a Wi-Fi join in the background; nil: a goroutine
	AlsaCard string       // amixer card, default "0"
	// Session sets the volume in the student's PipeWire session (khoj-policyd's /v1/volume, docs/contracts.md
	// "Sound"). nil, or ErrUnsupported from it: the card mixer with amixer.
	Session   VolumeBackend
	mu        sync.Mutex
	power     Power
	powerTime time.Time
}

// NewLinux uses real commands.
func NewLinux() *Linux { return &Linux{Run: ExecRunner, RunIn: ExecRunnerIn, AlsaCard: "0"} }

const (
	nmDest  = "org.freedesktop.NetworkManager"
	nmPath  = "/org/freedesktop/NetworkManager"
	nmIface = "org.freedesktop.NetworkManager"
)

// dbusValue is busctl's JSON form of a D-Bus value: {"type":"u","data":70}.
type dbusValue struct {
	Type string          `json:"type"`
	Data json.RawMessage `json:"data"`
}

func (l *Linux) busctl(ctx context.Context, args ...string) ([]dbusValue, error) {
	ctx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	full := append([]string{"--system", "--json=short", "--timeout=3"}, args...)
	out, err := l.Run(ctx, "busctl", full...)
	if err != nil {
		return nil, err
	}
	dec := json.NewDecoder(bytes.NewReader(out))
	var vals []dbusValue
	for {
		var v dbusValue
		if err := dec.Decode(&v); err != nil {
			if errors.Is(err, io.EOF) {
				break
			}
			return nil, fmt.Errorf("busctl output: %w", err)
		}
		vals = append(vals, v)
	}
	return vals, nil
}

// props reads several properties of one object, in order.
func (l *Linux) props(ctx context.Context, dest, path, iface string, names ...string) ([]dbusValue, error) {
	vals, err := l.busctl(ctx, append([]string{"get-property", dest, path, iface}, names...)...)
	if err != nil {
		return nil, err
	}
	if len(vals) != len(names) {
		return nil, fmt.Errorf("busctl: got %d values for %d properties", len(vals), len(names))
	}
	return vals, nil
}

// call calls a method and returns its results (busctl prints {"type":"ao","data":[[...]]}).
func (l *Linux) call(ctx context.Context, dest, path, iface, method string, args ...string) ([]json.RawMessage, error) {
	vals, err := l.busctl(ctx, append([]string{"call", dest, path, iface, method}, args...)...)
	if err != nil {
		return nil, err
	}
	if len(vals) == 0 {
		return nil, nil
	}
	var res []json.RawMessage
	if err := json.Unmarshal(vals[0].Data, &res); err != nil {
		return nil, fmt.Errorf("busctl call result: %w", err)
	}
	return res, nil
}

func asUint(v dbusValue) (uint64, error) {
	var n uint64
	err := json.Unmarshal(v.Data, &n)
	return n, err
}

func asFloat(v dbusValue) (float64, error) {
	var n float64
	err := json.Unmarshal(v.Data, &n)
	return n, err
}

func asString(v dbusValue) (string, error) {
	var s string
	err := json.Unmarshal(v.Data, &s)
	return s, err
}

func asBool(v dbusValue) (bool, error) {
	var b bool
	err := json.Unmarshal(v.Data, &b)
	return b, err
}

func asBytes(v dbusValue) (string, error) {
	var b []byte
	var nums []int
	if err := json.Unmarshal(v.Data, &nums); err != nil {
		return "", err
	}
	for _, n := range nums {
		b = append(b, byte(n))
	}
	return string(b), nil
}

// Status reads everything the system bar shows. Parts that can't be read are reported as unavailable or null.
func (l *Linux) Status(ctx context.Context) Status {
	var st Status
	var wg sync.WaitGroup
	wg.Add(4)
	go func() { defer wg.Done(); st.Network = l.network(ctx) }()
	go func() { defer wg.Done(); st.Battery = l.battery(ctx) }()
	go func() {
		defer wg.Done()
		if v, err := l.volume(ctx); err == nil {
			st.Volume = &v
		}
	}()
	go func() { defer wg.Done(); st.Power = l.powerCaps(ctx) }()
	wg.Wait()
	return st
}

func strp(s string) *string { return &s }
func intp(n int) *int       { return &n }

func (l *Linux) network(ctx context.Context) Network {
	vals, err := l.props(ctx, nmDest, nmPath, nmIface, "State", "PrimaryConnection", "PrimaryConnectionType")
	if err != nil {
		return Network{State: "unavailable"}
	}
	state, _ := asUint(vals[0])
	primary, _ := asString(vals[1])
	ctype, _ := asString(vals[2])
	n := Network{}
	switch {
	case state >= 70:
		n.State = "connected"
	case state >= 50:
		n.State = "limited"
	case state >= 40:
		n.State = "connecting"
	default:
		n.State = "disconnected"
	}
	if n.State == "disconnected" || primary == "" || primary == "/" {
		return n
	}
	switch ctype {
	case "802-11-wireless":
		n.Kind = strp("wifi")
	case "802-3-ethernet":
		n.Kind = strp("ethernet")
	default:
		n.Kind = strp("other")
	}
	if *n.Kind == "wifi" {
		ap, err := l.props(ctx, nmDest, primary, nmIface+".Connection.Active", "SpecificObject")
		if err != nil {
			return n
		}
		apPath, _ := asString(ap[0])
		if apPath == "" || apPath == "/" {
			return n
		}
		v, err := l.props(ctx, nmDest, apPath, nmIface+".AccessPoint", "Ssid", "Strength")
		if err != nil {
			return n
		}
		if ssid, err := asBytes(v[0]); err == nil {
			n.SSID = strp(ssid)
		}
		if s, err := asUint(v[1]); err == nil {
			n.Strength = intp(int(s))
		}
	}
	return n
}

func (l *Linux) battery(ctx context.Context) *Battery {
	vals, err := l.props(ctx, "org.freedesktop.UPower", "/org/freedesktop/UPower/devices/DisplayDevice",
		"org.freedesktop.UPower.Device", "IsPresent", "Type", "Percentage", "State", "TimeToEmpty")
	if err != nil {
		return nil
	}
	present, _ := asBool(vals[0])
	typ, _ := asUint(vals[1])
	if !present || typ != 2 { // 2 = battery
		return nil
	}
	pct, _ := asFloat(vals[2])
	state, _ := asUint(vals[3]) // 1 charging, 2 discharging, 3 empty, 4 full, 5 pending charge, 6 pending discharge
	tte, _ := asFloat(vals[4])  // seconds
	b := &Battery{Percent: int(pct + 0.5), Charging: state == 1, Plugged: state == 1 || state == 4 || state == 5}
	if state == 2 && tte > 0 {
		b.MinutesLeft = intp(int(tte / 60))
	}
	return b
}

var (
	amixerPct = regexp.MustCompile(`\[(\d{1,3})%\]`)
	amixerSw  = regexp.MustCompile(`\[(on|off)\]`)
)

// parseAmixer reads the first channel's volume and switch from `amixer sget` output.
func parseAmixer(out string) (Volume, error) {
	m := amixerPct.FindStringSubmatch(out)
	if m == nil {
		return Volume{}, ErrUnavailable
	}
	p, _ := strconv.Atoi(m[1])
	v := Volume{Percent: p}
	if s := amixerSw.FindStringSubmatch(out); s != nil {
		v.Muted = s[1] == "off"
	}
	return v, nil
}

func (l *Linux) card() string {
	if l.AlsaCard == "" {
		return "0"
	}
	return l.AlsaCard
}

func (l *Linux) amixer(ctx context.Context, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	out, err := l.Run(ctx, "amixer", append([]string{"-c", l.card(), "-M"}, args...)...)
	return string(out), err
}

// VolumeBackend is a volume control other than the card mixer.
type VolumeBackend interface {
	Volume(ctx context.Context) (Volume, error)
	SetVolume(ctx context.Context, percent *int, muted *bool) (Volume, error)
}

// ErrUnsupported means the backend is not there (an older policyd): use the card mixer.
var ErrUnsupported = errors.New("unsupported")

func (l *Linux) volume(ctx context.Context) (Volume, error) {
	if l.Session != nil {
		if v, err := l.Session.Volume(ctx); !errors.Is(err, ErrUnsupported) {
			return v, err
		}
	}
	for _, ctl := range []string{"Master", "PCM", "Speaker"} {
		out, err := l.amixer(ctx, "sget", ctl)
		if err != nil {
			continue
		}
		if v, err := parseAmixer(out); err == nil {
			return v, nil
		}
	}
	return Volume{}, ErrUnavailable
}

// SetVolume changes the volume and/or mute, then returns the new state.
func (l *Linux) SetVolume(ctx context.Context, percent *int, muted *bool) (Volume, error) {
	if percent != nil && (*percent < 0 || *percent > 100) {
		return Volume{}, ErrInvalid
	}
	if l.Session != nil {
		if v, err := l.Session.SetVolume(ctx, percent, muted); !errors.Is(err, ErrUnsupported) {
			return v, err
		}
	}
	var ctl string
	for _, c := range []string{"Master", "PCM", "Speaker"} {
		if out, err := l.amixer(ctx, "sget", c); err == nil && amixerPct.MatchString(out) {
			ctl = c
			break
		}
	}
	if ctl == "" {
		return Volume{}, ErrUnavailable
	}
	args := []string{"-q", "sset", ctl}
	if percent != nil {
		args = append(args, strconv.Itoa(*percent)+"%")
	}
	if muted != nil {
		if *muted {
			args = append(args, "mute")
		} else {
			args = append(args, "unmute")
		}
	}
	if len(args) > 3 {
		if _, err := l.amixer(ctx, args...); err != nil {
			return Volume{}, err
		}
	}
	return l.volume(ctx)
}

const (
	ldDest  = "org.freedesktop.login1"
	ldPath  = "/org/freedesktop/login1"
	ldIface = "org.freedesktop.login1.Manager"
)

func (l *Linux) powerCaps(ctx context.Context) Power {
	l.mu.Lock()
	if !l.powerTime.IsZero() && time.Since(l.powerTime) < 5*time.Minute {
		p := l.power
		l.mu.Unlock()
		return p
	}
	l.mu.Unlock()
	can := func(method string) bool {
		res, err := l.call(ctx, ldDest, ldPath, ldIface, method)
		if err != nil || len(res) == 0 {
			return false
		}
		var s string
		_ = json.Unmarshal(res[0], &s)
		return s == "yes" || s == "challenge"
	}
	p := Power{CanPowerOff: can("CanPowerOff"), CanReboot: can("CanReboot")}
	l.mu.Lock()
	l.power, l.powerTime = p, time.Now()
	l.mu.Unlock()
	return p
}

// PowerAction turns the computer off ("poweroff") or restarts it ("reboot") through logind.
func (l *Linux) PowerAction(ctx context.Context, action string) error {
	method := map[string]string{"poweroff": "PowerOff", "reboot": "Reboot"}[action]
	if method == "" {
		return ErrInvalid
	}
	_, err := l.call(ctx, ldDest, ldPath, ldIface, method, "b", "false")
	return err
}

func (l *Linux) wifiDevice(ctx context.Context) (string, error) {
	res, err := l.call(ctx, nmDest, nmPath, nmIface, "GetDevices")
	if err != nil {
		return "", ErrUnavailable
	}
	if len(res) == 0 {
		return "", ErrNotFound
	}
	var devs []string
	if err := json.Unmarshal(res[0], &devs); err != nil {
		return "", err
	}
	for _, d := range devs {
		v, err := l.props(ctx, nmDest, d, nmIface+".Device", "DeviceType")
		if err != nil {
			continue
		}
		if t, _ := asUint(v[0]); t == 2 { // NM_DEVICE_TYPE_WIFI
			return d, nil
		}
	}
	return "", ErrNotFound
}

type apInfo struct {
	path string
	WiFiNetwork
}

func (l *Linux) accessPoints(ctx context.Context, dev string) ([]apInfo, error) {
	res, err := l.call(ctx, nmDest, dev, nmIface+".Device.Wireless", "GetAllAccessPoints")
	if err != nil || len(res) == 0 {
		return nil, ErrUnavailable
	}
	var paths []string
	if err := json.Unmarshal(res[0], &paths); err != nil {
		return nil, err
	}
	active := ""
	if v, err := l.props(ctx, nmDest, dev, nmIface+".Device.Wireless", "ActiveAccessPoint"); err == nil {
		active, _ = asString(v[0])
	}
	var aps []apInfo
	for _, p := range paths {
		v, err := l.props(ctx, nmDest, p, nmIface+".AccessPoint", "Ssid", "Strength", "Flags", "WpaFlags", "RsnFlags")
		if err != nil {
			continue
		}
		ssid, _ := asBytes(v[0])
		str, _ := asUint(v[1])
		flags, _ := asUint(v[2])
		wpa, _ := asUint(v[3])
		rsn, _ := asUint(v[4])
		if ssid == "" {
			continue // hidden network
		}
		aps = append(aps, apInfo{path: p, WiFiNetwork: WiFiNetwork{SSID: ssid, Strength: int(str),
			Secure: flags&1 != 0 || wpa != 0 || rsn != 0, Active: p == active}})
	}
	return aps, nil
}

// WiFiNetworks lists networks in range, one entry per name, the connected one first, then by signal.
func (l *Linux) WiFiNetworks(ctx context.Context) (WiFi, error) {
	dev, err := l.wifiDevice(ctx)
	if errors.Is(err, ErrNotFound) {
		return WiFi{Available: false, Networks: []WiFiNetwork{}}, nil
	}
	if err != nil {
		return WiFi{}, err
	}
	// Ask for a fresh scan; the results arrive over the next seconds, so the UI polls.
	_, _ = l.call(ctx, nmDest, dev, nmIface+".Device.Wireless", "RequestScan", "a{sv}", "0")
	aps, err := l.accessPoints(ctx, dev)
	if err != nil {
		return WiFi{}, err
	}
	nets := dedupe(aps)
	if saved, err := l.savedWiFi(ctx); err == nil {
		for i := range nets {
			nets[i].Saved = saved[nets[i].SSID]
		}
	}
	return WiFi{Available: true, Networks: nets}, nil
}

// savedWiFi lists the networks khoj-web has a saved connection for (its "Khoj Wi-Fi: <ssid>" profiles).
func (l *Linux) savedWiFi(ctx context.Context) (map[string]bool, error) {
	if l.RunIn == nil {
		return nil, ErrUnavailable
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	out, err := l.RunIn(ctx, nil, "nmcli", "-t", "-f", "NAME,TYPE", "connection", "show")
	if err != nil {
		return nil, err
	}
	saved := map[string]bool{}
	for _, line := range strings.Split(string(out), "\n") {
		f := splitTerse(line)
		if len(f) != 2 || f[1] != "802-11-wireless" {
			continue
		}
		if ssid, ok := strings.CutPrefix(f[0], WiFiProfile("")); ok && ssid != "" {
			saved[ssid] = true
		}
	}
	return saved, nil
}

// splitTerse splits one line of `nmcli -t` output: fields are separated by ':', and ':' and '\' inside a field are
// escaped with '\'.
func splitTerse(line string) []string {
	var f []string
	var b strings.Builder
	for i := 0; i < len(line); i++ {
		switch c := line[i]; {
		case c == '\\' && i+1 < len(line):
			i++
			b.WriteByte(line[i])
		case c == ':':
			f = append(f, b.String())
			b.Reset()
		default:
			b.WriteByte(c)
		}
	}
	if line != "" {
		f = append(f, b.String())
	}
	return f
}

// WiFiForget deletes khoj-web's saved connection for a network. ErrNotFound when there is none.
func (l *Linux) WiFiForget(ctx context.Context, ssid string) error {
	if ssid == "" || len(ssid) > 32 {
		return ErrInvalid
	}
	saved, err := l.savedWiFi(ctx)
	if err != nil {
		return err
	}
	if !saved[ssid] {
		return ErrNotFound
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	if _, err := l.RunIn(ctx, nil, "nmcli", "connection", "delete", "id", WiFiProfile(ssid)); err != nil {
		log.Printf("wifi forget: %v", err)
		return ErrUnavailable
	}
	return nil
}

func dedupe(aps []apInfo) []WiFiNetwork {
	best := map[string]WiFiNetwork{}
	for _, a := range aps {
		cur, ok := best[a.SSID]
		if !ok || a.Active || (!cur.Active && a.Strength > cur.Strength) {
			n := a.WiFiNetwork
			n.Active = n.Active || cur.Active
			best[a.SSID] = n
		}
	}
	out := make([]WiFiNetwork, 0, len(best))
	for _, n := range best {
		out = append(out, n)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Active != out[j].Active {
			return out[i].Active
		}
		if out[i].Strength != out[j].Strength {
			return out[i].Strength > out[j].Strength
		}
		return out[i].SSID < out[j].SSID
	})
	return out
}

// WiFiConnect joins a network. NetworkManager saves it, so it reconnects on its own next time.
func (l *Linux) WiFiConnect(ctx context.Context, ssid, password string) error {
	if ssid == "" || len(ssid) > 32 {
		return ErrInvalid
	}
	if password != "" && (len(password) < 8 || len(password) > 64) {
		return ErrInvalid
	}
	dev, err := l.wifiDevice(ctx)
	if err != nil {
		return err
	}
	aps, err := l.accessPoints(ctx, dev)
	if err != nil {
		return err
	}
	var ap *apInfo
	for i := range aps {
		if aps[i].SSID == ssid && (ap == nil || aps[i].Strength > ap.Strength) {
			ap = &aps[i]
		}
	}
	if ap == nil {
		return ErrNotFound
	}
	if ap.Secure && password == "" {
		return ErrInvalid // a password is needed
	}
	join := func() {
		ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
		defer cancel()
		if err := l.join(ctx, ssid, ap.Secure, password); err != nil {
			log.Printf("wifi: joining %q failed: %v", ssid, err)
		}
	}
	if l.Async != nil {
		l.Async(join)
	} else {
		go join()
	}
	return nil
}

// WiFiProfile is the name of the saved NetworkManager connection khoj-web keeps for a network.
func WiFiProfile(ssid string) string { return "Khoj Wi-Fi: " + ssid }

// join makes a fresh saved connection for the network (dropping an older one, so a wrong password never sticks) and
// activates it. The password goes to nmcli on stdin (passwd-file), never on a command line. If the join fails, the new
// connection is deleted, so failed attempts leave nothing behind.
func (l *Linux) join(ctx context.Context, ssid string, secure bool, password string) error {
	if l.RunIn == nil {
		return ErrUnavailable
	}
	name := WiFiProfile(ssid)
	_, _ = l.RunIn(ctx, nil, "nmcli", "connection", "delete", "id", name) // none yet is fine
	add := []string{"connection", "add", "type", "wifi", "con-name", name, "ifname", "*", "ssid", ssid,
		"connection.autoconnect", "yes"}
	var stdin []byte
	up := []string{"--wait", "45", "connection", "up", "id", name}
	if secure {
		add = append(add, "wifi-sec.key-mgmt", "wpa-psk", "wifi-sec.psk-flags", "0")
		stdin = []byte("802-11-wireless-security.psk:" + password + "\n")
		up = append(up, "passwd-file", "/dev/stdin")
	}
	if _, err := l.RunIn(ctx, nil, "nmcli", add...); err != nil {
		return err
	}
	if _, err := l.RunIn(ctx, stdin, "nmcli", up...); err != nil {
		_, _ = l.RunIn(context.Background(), nil, "nmcli", "connection", "delete", "id", name)
		return err
	}
	return nil
}
