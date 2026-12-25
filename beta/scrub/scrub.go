// Package scrub removes personal data from text before it leaves a Khoj OS computer: from journal lines and unit
// names in a feedback report, and from the words a student or guardian types. The device scrubs before it shows the
// report, and the feedback receiver scrubs again before it writes a GitHub issue.
//
// It is deliberately greedy: a version number that looks like an address, or a byte count that looks like a phone
// number, is hidden too. A report that is a little less useful is better than one that names a child.
//
// What it hides (the placeholder in brackets):
//   - values the device knows are personal: the computer's name, its ids, profile names, Wi-Fi names, the host name
//     ("<computer>", "<id>", "<name>", "<wifi>", whatever the caller chose);
//   - web addresses other than this computer ("<url>"), e-mail addresses ("<email>");
//   - secrets after words like password, token, psk or Bearer ("<secret>"), and long random-looking strings;
//   - Wi-Fi network names in NetworkManager and wpa_supplicant lines ("<wifi>");
//   - MAC addresses ("<mac>"), UUIDs ("<uuid>"), 32-digit hex ids such as the machine id ("<id>");
//   - IPv4 and IPv6 addresses other than loopback and the classroom hub ("<ip>");
//   - user names in home folders, removable drives and profile accounts ("/home/<user>", "kp-<profile>");
//   - Indian phone numbers ("<phone>"), Aadhaar-like 12-digit numbers and PANs ("<id-number>");
//   - in typed text only (UserText): every run of 9 or more digits ("<number>").
package scrub

import (
	"regexp"
	"sort"
	"strings"
)

// Counts says how many things of each kind were hidden, by placeholder kind ("email", "ip", ...).
type Counts map[string]int

// Add adds other's counts to c.
func (c Counts) Add(other Counts) {
	for k, v := range other {
		c[k] += v
	}
}

// Known is a value the device knows to be personal, and the kind it is reported as.
type Known struct {
	Value string
	Kind  string // placeholder name without brackets, for example "computer" or "wifi"
}

// Scrubber holds the known personal values for one computer.
type Scrubber struct {
	known []Known
	re    *regexp.Regexp // all known values, longest first, case-insensitive
}

// New returns a scrubber. Known values shorter than 3 characters, or that are common words of the OS itself
// ("student", "khoj"), are ignored: hiding them would hide the report.
func New(known []Known) *Scrubber {
	s := &Scrubber{}
	seen := map[string]bool{}
	for _, k := range known {
		v := strings.TrimSpace(k.Value)
		lv := strings.ToLower(v)
		if len([]rune(v)) < 3 || seen[lv] || commonWord[lv] {
			continue
		}
		seen[lv] = true
		if k.Kind == "" {
			k.Kind = "private"
		}
		s.known = append(s.known, Known{Value: v, Kind: k.Kind})
	}
	sort.SliceStable(s.known, func(i, j int) bool { return len(s.known[i].Value) > len(s.known[j].Value) })
	if len(s.known) > 0 {
		parts := make([]string, len(s.known))
		for i, k := range s.known {
			parts[i] = regexp.QuoteMeta(k.Value)
		}
		s.re = regexp.MustCompile(`(?i)` + strings.Join(parts, "|"))
	}
	return s
}

// Words of the OS that may also be a name someone gave a profile or a computer. Never hidden.
var commonWord = map[string]bool{
	"student": true, "parent": true, "khoj": true, "khoj os": true, "khoj os computer": true, "computer": true,
	"guardian": true, "teacher": true, "school": true, "home": true, "root": true, "admin": true, "user": true,
	"wifi": true, "wi-fi": true, "default": true, "stable": true, "beta": true, "canary": true,
}

type rule struct {
	kind string
	re   *regexp.Regexp
	// repl builds the replacement from the submatches; nil means "<kind>".
	repl func(m []string) (string, bool) // returns the text and whether something was hidden
}

var (
	reURL    = regexp.MustCompile(`(?i)\b(?:https?|wss?|ftp|file)://[^\s"'<>()\[\]{}]+`)
	reEmail  = regexp.MustCompile(`(?i)\b[a-z0-9._%+-]+@[a-z0-9.-]+\.[a-z]{2,}\b`)
	reSecret = regexp.MustCompile(`(?i)\b(password|passwd|pwd|passphrase|psk|secret|token|api[_-]?key|auth(?:orization)?|cookie|pin|otp)(\s*[=:]\s*|\s+is\s+)("[^"]*"|'[^']*'|[^\s,;]+)`)
	// "my pin 4821", "password hunter22": a value after the word, with no = or :.
	reSecretLoose = regexp.MustCompile(`(?i)(\bpassword|\bpasswd|\bpin|\botp|पिन|पासवर्ड)(\s*[=:]\s*|\s+is\s+|\s+)("[^"]*"|'[^']*'|[^\s,;]+)`)
	reBearer      = regexp.MustCompile(`(?i)\b(bearer|basic)\s+[A-Za-z0-9._~+/=-]{8,}`)
	reWifi        = regexp.MustCompile(`(?i)\b(ssid|essid|connection|network|wifi|wi-fi|hotspot|ap)\b(\s*[=:]?\s*)('[^']*'|"[^"]*")`)
	reWifiBare    = regexp.MustCompile(`(?i)\b(ssid|essid)(\s*[=:]\s*|\s+)([^\s'",;()]+)`)
	reMAC         = regexp.MustCompile(`(?i)\b[0-9a-f]{2}(?:[:-][0-9a-f]{2}){5}\b`)
	reUUID        = regexp.MustCompile(`(?i)\b[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}\b`)
	reHex32       = regexp.MustCompile(`(?i)\b[0-9a-f]{32}\b`)
	reIPv6        = regexp.MustCompile(`(?i)(?:\b|::)(?:[0-9a-f]{1,4}:){4,7}[0-9a-f]{1,4}\b|\b(?:[0-9a-f]{1,4}:){1,6}:(?:[0-9a-f]{1,4}(?::[0-9a-f]{1,4}){0,5})?(?:\b|$)`)
	reIPv4        = regexp.MustCompile(`\b(?:\d{1,3}\.){3}\d{1,3}\b`)
	reHome        = regexp.MustCompile(`/(?:var/)?home/([^/\s'":]+)(/[^'":\n]*)?`)
	reMedia       = regexp.MustCompile(`/(?:run/)?media/([^/\s'"]+)/([^'":\n]+)`)
	reProfile     = regexp.MustCompile(`\bkp-(?:[a-z][a-z0-9]{0,15}\b|<[a-z-]+>)`) // also after a known name was hidden
	reLoginFor    = regexp.MustCompile(`(?i)\b(for user|of user|by user|username|logname)(\s*[=:]\s*|\s+)'?([a-z_][a-z0-9_.-]{1,31})'?`)
	reLoginEq     = regexp.MustCompile(`(?i)\b(user|login|account|ruser|luser)(\s*[=:]\s*)'?([a-z_][a-z0-9_.-]{1,31})'?`)
	rePhone       = regexp.MustCompile(`(?:\+91[\s-]?|\b0)?\b[6-9]\d{4}[\s-]?\d{5}\b`)
	reAadhaar     = regexp.MustCompile(`\b[2-9]\d{3}[\s-]?\d{4}[\s-]?\d{4}\b`)
	rePAN         = regexp.MustCompile(`(?i)\b[a-z]{5}\d{4}[a-z]\b`)
	reLongTok     = regexp.MustCompile(`\b[A-Za-z0-9_-]{32,}={0,2}`)
	reDigits9     = regexp.MustCompile(`\d(?:[\s.\-_/]?\d){8,}`)
)

// Account names that are part of the OS, not people.
var systemUser = map[string]bool{
	"root": true, "student": true, "khoj-greeter": true, "gdm": true, "nobody": true, "messagebus": true,
	"systemd-network": true, "systemd-resolve": true, "systemd-timesync": true, "polkitd": true, "avahi": true,
	"pulse": true, "rtkit": true, "sddm": true, "lightdm": true, "dnsmasq": true, "_apt": true, "daemon": true,
	"khoj-beta": true, "khoj-web": true, "khoj-tutor": true, "khoj-policyd": true, "khoj-profiles": true,
	"session": true, "unit": true, "id": true,
}

func keepIPv4(ip string) bool {
	parts := strings.Split(ip, ".")
	for _, p := range parts {
		if len(p) > 1 && p[0] == '0' {
			return true // not an address (a version like 1.02.3.4)
		}
		n := 0
		for _, c := range p {
			n = n*10 + int(c-'0')
		}
		if n > 255 {
			return true // a version number, not an address
		}
	}
	return strings.HasPrefix(ip, "127.") || ip == "0.0.0.0" || ip == "10.42.0.1" || ip == "255.255.255.255"
}

func keepURL(u string) (string, bool) {
	l := strings.ToLower(u)
	for _, p := range []string{"http://127.0.0.1", "http://localhost", "http://[::1]", "http://khoj.lan", "http://10.42.0.1"} {
		if strings.HasPrefix(l, p) {
			// This computer: keep the place, drop any query (it can hold a search or a page address).
			if i := strings.IndexAny(u, "?#"); i >= 0 {
				return u[:i], true
			}
			return u, false
		}
	}
	return "<url>", true
}

var rules = []rule{
	{kind: "url", re: reURL, repl: func(m []string) (string, bool) { return keepURL(m[0]) }},
	{kind: "email", re: reEmail},
	{kind: "secret", re: reBearer, repl: func(m []string) (string, bool) { return m[1] + " <secret>", true }},
	{kind: "secret", re: reSecret, repl: secretRepl},
	{kind: "secret", re: reSecretLoose, repl: secretRepl},
	{kind: "wifi", re: reWifi, repl: func(m []string) (string, bool) {
		q := m[3][:1]
		inner := m[3][1 : len(m[3])-1]
		if inner == "" || strings.HasPrefix(inner, "<") {
			return m[0], false
		}
		return m[1] + m[2] + q + "<wifi>" + q, true
	}},
	{kind: "wifi", re: reWifiBare, repl: func(m []string) (string, bool) {
		if strings.HasPrefix(m[3], "<") {
			return m[0], false
		}
		return m[1] + m[2] + "<wifi>", true
	}},
	{kind: "mac", re: reMAC},
	{kind: "uuid", re: reUUID},
	{kind: "id", re: reHex32},
	{kind: "ip", re: reIPv6, repl: func(m []string) (string, bool) {
		// Clock times (12:30:45) have at most 3 groups and no "::"; the pattern needs 5 groups or a "::".
		if v := strings.Trim(m[0], ":"); v == "1" || v == "" {
			return m[0], false // ::1, loopback
		}
		return "<ip>", true
	}},
	{kind: "ip", re: reIPv4, repl: func(m []string) (string, bool) {
		if keepIPv4(m[0]) {
			return m[0], false
		}
		return "<ip>", true
	}},
	{kind: "user", re: reMedia, repl: func(m []string) (string, bool) {
		pre := m[0][:strings.Index(m[0], "media/")+len("media/")]
		if m[1] == "<user>" {
			return m[0], false
		}
		return pre + "<user>/<drive>", true
	}},
	{kind: "user", re: reHome, repl: func(m []string) (string, bool) {
		if m[1] == "<user>" {
			return m[0], false
		}
		pre := m[0][:strings.Index(m[0], "home/")+len("home/")]
		if strings.TrimSpace(m[2]) == "" || m[2] == "/" {
			return pre + "<user>" + m[2], true
		}
		return pre + "<user>/<path>", true
	}},
	{kind: "profile", re: reProfile, repl: func(m []string) (string, bool) { return "kp-<profile>", true }},
	{kind: "user", re: reLoginFor, repl: userRepl},
	{kind: "user", re: reLoginEq, repl: userRepl},
	{kind: "phone", re: rePhone},
	{kind: "id-number", re: reAadhaar},
	{kind: "id-number", re: rePAN, repl: func(m []string) (string, bool) {
		// PANs are upper case; "abcde1234f" in a log is more likely a name of something. Hide both: cheap.
		return "<id-number>", true
	}},
	{kind: "secret", re: reLongTok, repl: func(m []string) (string, bool) {
		v := m[0]
		if !(hasAny(v, "ABCDEFGHIJKLMNOPQRSTUVWXYZ") && hasAny(v, "abcdefghijklmnopqrstuvwxyz") && hasAny(v, "0123456789")) {
			return v, false // a long lower-case hex commit checksum, or a long word: keep
		}
		return "<secret>", true
	}},
}

func userRepl(m []string) (string, bool) {
	if systemUser[strings.ToLower(m[3])] || strings.HasPrefix(m[3], "kp-") || isDigits(m[3]) ||
		strings.HasPrefix(m[3], "systemd-") || strings.HasPrefix(m[3], "khoj-") {
		return m[0], false
	}
	return m[1] + m[2] + "<user>", true
}

func secretRepl(m []string) (string, bool) {
	v := strings.Trim(m[3], `"'`)
	if v == "" || strings.HasPrefix(v, "<") || len(v) < 3 && !isDigits(v) {
		return m[0], false
	}
	switch strings.ToLower(v) {
	case "required", "wrong", "check", "for", "was", "not", "changed", "incorrect", "the", "screen", "expired",
		"set", "is", "a", "an", "request", "prompt", "and", "or", "to", "of", "in", "on", "screen.", "dialog",
		"field", "box", "bearer", "basic", "kya", "hai", "nahi", "galat", "bhul", "forgot", "forgotten", "reset", "lock", "locked":
		return m[0], false // "PIN wrong", "password required": the word, not a value
	}
	return m[1] + m[2] + "<secret>", true
}

func isDigits(s string) bool {
	if s == "" {
		return false
	}
	for _, c := range s {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}

func hasAny(s, chars string) bool { return strings.ContainsAny(s, chars) }

func apply(r rule, in string, c Counts) string {
	return replaceAllSubmatch(r.re, in, func(m []string) string {
		if r.repl == nil {
			c[r.kind]++
			return "<" + r.kind + ">"
		}
		out, hid := r.repl(m)
		if hid {
			c[r.kind]++
		}
		return out
	})
}

// replaceAllSubmatch is regexp.ReplaceAllStringFunc with the submatches.
func replaceAllSubmatch(re *regexp.Regexp, in string, f func([]string) string) string {
	idx := re.FindAllStringSubmatchIndex(in, -1)
	if idx == nil {
		return in
	}
	var b strings.Builder
	last := 0
	for _, loc := range idx {
		m := make([]string, len(loc)/2)
		for i := range m {
			if loc[2*i] >= 0 {
				m[i] = in[loc[2*i]:loc[2*i+1]]
			}
		}
		b.WriteString(in[last:loc[0]])
		b.WriteString(f(m))
		last = loc[1]
	}
	b.WriteString(in[last:])
	return b.String()
}

// Text scrubs a log line, a unit name or any machine-written text.
func (s *Scrubber) Text(in string) (string, Counts) {
	c := Counts{}
	return s.text(in, c), c
}

func (s *Scrubber) text(in string, c Counts) string {
	out := strings.Map(func(r rune) rune {
		if r < 0x20 && r != '\n' && r != '\t' || r == 0x7f {
			return ' '
		}
		return r
	}, in)
	if s != nil && s.re != nil {
		out = s.re.ReplaceAllStringFunc(out, func(v string) string {
			for _, k := range s.known {
				if strings.EqualFold(k.Value, v) {
					c[k.Kind]++
					return "<" + k.Kind + ">"
				}
			}
			c["private"]++
			return "<private>"
		})
	}
	for _, r := range rules {
		out = apply(r, out, c)
	}
	return out
}

// UserText scrubs words a person typed: as Text, and every run of 9 or more digits too (ID, account and phone
// numbers in any layout). Names a person types cannot be found by a program: the app asks them to check.
func (s *Scrubber) UserText(in string) (string, Counts) {
	c := Counts{}
	out := s.text(in, c)
	out = apply(rule{kind: "number", re: reDigits9}, out, c)
	return out, c
}

// Placeholders lists every placeholder the scrubber can write, for the UI and the tests.
var Placeholders = []string{"<url>", "<email>", "<secret>", "<wifi>", "<mac>", "<uuid>", "<id>", "<ip>", "<user>",
	"<drive>", "<path>", "kp-<profile>", "<phone>", "<id-number>", "<number>", "<computer>", "<name>", "<private>"}
