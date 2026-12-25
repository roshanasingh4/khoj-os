// Package report defines what a Khoj OS computer sends to the feedback receiver: a feedback report (what the person
// wrote, an optional screenshot and an optional system report) and the opt-in daily health counts. The device and
// the receiver share these types and checks, so a report saved to a USB stick is read the same way on both sides.
// The formats are in docs/contracts.md, "Beta programme".
package report

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/roshanasingh4/khoj-os/beta/scrub"
)

// Schema is the version of the feedback and health formats.
const Schema = 1

// Kinds of document.
const (
	KindFeedback = "khoj-feedback"      // the payload
	KindFile     = "khoj-feedback-file" // the payload as saved to a USB stick
	KindHealth   = "khoj-health"
)

// Limits.
const (
	MaxDescription  = 2000 // characters
	MaxJournal      = 40   // journal entries in one report
	MaxMessage      = 300  // characters of one journal message
	MaxFailedUnits  = 30
	MaxScreenshot   = 3 << 20 // bytes of image, before base64
	MaxScreenshotPx = 2400    // width or height
	MaxPayload      = 6 << 20 // bytes of JSON
)

// Languages a report may be written in: the eight Khoj OS languages (docs/i18n.md).
var Languages = []string{"en", "hi", "mr", "bn", "ta", "te", "gu", "kn"}

// Categories a person can choose, with the label the receiver writes on the issue.
var Categories = []string{"books", "ask", "wifi", "sound", "screen", "slow", "updates", "rules", "linking", "typing",
	"other", "idea"}

// CategoryTitle is the English name of each category, for issue titles.
var CategoryTitle = map[string]string{
	"books": "Books", "ask": "Ask the tutor", "wifi": "Wi-Fi and internet", "sound": "Sound", "screen": "Screen",
	"slow": "Slow or stuck", "updates": "Updates", "rules": "Time and rules", "linking": "Linking with a dashboard",
	"typing": "Typing in Hindi", "other": "Something else", "idea": "Idea",
}

// Channels a computer can follow. "dev" is the old name of canary.
var Channels = []string{"canary", "beta", "stable"}

// NormalChannel maps a channel from the policy or update status to its current name ("" if unknown).
func NormalChannel(c string) string {
	switch c {
	case "canary", "dev":
		return "canary"
	case "beta", "stable":
		return c
	}
	return ""
}

// Feedback is one report.
type Feedback struct {
	Schema      int          `json:"schema"`
	Kind        string       `json:"kind"`
	ID          string       `json:"id"`      // random, made for this report only (so a report sent twice makes one issue)
	Created     string       `json:"created"` // RFC 3339, to the minute
	Category    string       `json:"category"`
	Role        string       `json:"role,omitempty"`      // student, guardian or teacher
	HowOften    string       `json:"how_often,omitempty"` // once, sometimes, always
	Language    string       `json:"language"`            // en or hi: the language of the app when it was written
	Description string       `json:"description"`
	System      *System      `json:"system"`
	Screenshot  *Screenshot  `json:"screenshot"`
	Hidden      scrub.Counts `json:"hidden"` // what the scrubber took out, by kind (counts only)
}

// System is the system report: no names, no addresses, no ids.
type System struct {
	Version     string          `json:"version"`           // the running OS version, or "unknown"
	Commit      string          `json:"commit,omitempty"`  // first 12 hex digits of the running OSTree commit
	Channel     string          `json:"channel"`           // canary, beta or stable
	UpdateState string          `json:"update_state"`      // khoj-update's state
	Staged      string          `json:"staged,omitempty"`  // a staged version waiting for a restart
	Mode        string          `json:"mode,omitempty"`    // home or school
	Linked      bool            `json:"linked"`            // linked to a dashboard
	Session     string          `json:"session,omitempty"` // kiosk or desktop
	Uptime      int             `json:"uptime_minutes"`
	Hardware    json.RawMessage `json:"hardware"` // the hwreport summary (hardware/), or the device's own short one
	FailedUnits []string        `json:"failed_units"`
	Journal     []JournalEntry  `json:"journal"`
}

// JournalEntry is one error from the journal, scrubbed. Repeats are folded into Count.
type JournalEntry struct {
	Time     string `json:"time"` // RFC 3339, to the minute (UTC)
	Unit     string `json:"unit"`
	Priority int    `json:"priority"`
	Message  string `json:"message"`
	Count    int    `json:"count"`
}

// Screenshot is a PNG or JPEG the person chose, looked at and agreed to send.
type Screenshot struct {
	Type   string `json:"type"` // image/png or image/jpeg
	Width  int    `json:"width"`
	Height int    `json:"height"`
	Data   string `json:"data"` // base64 (standard, padded)
}

// File is a report saved to a USB stick, to be sent later by a school or a volunteer.
type File struct {
	Schema  int             `json:"schema"`
	Kind    string          `json:"kind"`
	Note    string          `json:"note"`
	SHA256  string          `json:"sha256"`  // of Payload's bytes as they are in the file
	Payload json.RawMessage `json:"payload"` // a Feedback
}

// FileNote is written into every saved file, for whoever finds the stick.
const FileNote = "A Khoj OS feedback report. Upload it at the address the Khoj OS beta guide gives " +
	"(docs/beta/README.md), or open Send feedback on a Khoj OS computer with internet and choose Send a saved report. " +
	"It holds what the person wrote, a system report without names or addresses, and a picture only if they agreed."

// NewFile wraps payload bytes for a USB stick.
func NewFile(payload []byte) ([]byte, error) {
	if !json.Valid(payload) {
		return nil, ErrBad("bad_payload")
	}
	sum := sha256.Sum256(payload)
	// Written by hand: json.Marshal would re-encode the payload (indent it, escape < and >), and the checksum is of
	// the exact bytes that are sent. Unmarshalling into a json.RawMessage gives those bytes back unchanged.
	note, _ := json.Marshal(FileNote)
	var b bytes.Buffer
	fmt.Fprintf(&b, "{\n \"schema\": %d,\n \"kind\": %q,\n \"note\": %s,\n \"sha256\": %q,\n \"payload\": ",
		Schema, KindFile, note, hex.EncodeToString(sum[:]))
	b.Write(payload)
	b.WriteString("\n}\n")
	return b.Bytes(), nil
}

// ReadFile checks a saved file and returns the payload bytes.
func ReadFile(b []byte) ([]byte, error) {
	var f File
	if err := json.Unmarshal(b, &f); err != nil {
		return nil, ErrBad("bad_file")
	}
	if f.Kind != KindFile || f.Schema != Schema || len(f.Payload) == 0 {
		return nil, ErrBad("bad_file")
	}
	sum := sha256.Sum256(f.Payload)
	if !strings.EqualFold(hex.EncodeToString(sum[:]), f.SHA256) {
		return nil, ErrBad("bad_checksum")
	}
	return f.Payload, nil
}

// Error is a validation error with a stable code for the API.
type Error struct{ Code string }

func (e Error) Error() string { return e.Code }

// ErrBad makes an Error.
func ErrBad(code string) error { return Error{Code: code} }

// Code returns the API code of err ("bad_request" for any other error).
func Code(err error) string {
	var e Error
	if errors.As(err, &e) {
		return e.Code
	}
	return "bad_request"
}

var (
	reID = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)
	// Versions: khoj-update's YYYY.MM.DD.<run>, and os-release's IMAGE_VERSION (YYYY.MM.patch, -beta or -dev, or
	// YYYY.MM.0-unreleased.<commit> for builds that are not releases; docs/contracts.md, "Releases and licences").
	reVersion = regexp.MustCompile(`^(\d{4}\.\d{2}\.\d{1,3}(\.\d{1,6})?(-(beta|dev|canary))?|\d{4}\.\d{2}\.\d{1,3}-unreleased\.[0-9a-f]{7,12}|unknown)$`)
	reCommit  = regexp.MustCompile(`^[0-9a-f]{12}$`)
	reUnit    = regexp.MustCompile(`^[A-Za-z0-9:_.@<>\\-]{1,100}$`)
	reState   = regexp.MustCompile(`^[a-z_]{1,20}$`)
)

func oneOf(v string, set ...string) bool {
	for _, s := range set {
		if v == s {
			return true
		}
	}
	return false
}

// DecodeFeedback parses and checks a payload. It does not scrub; the caller scrubs (Scrub).
func DecodeFeedback(b []byte) (*Feedback, error) {
	if len(b) > MaxPayload {
		return nil, ErrBad("too_large")
	}
	dec := json.NewDecoder(strings.NewReader(string(b)))
	dec.DisallowUnknownFields()
	var f Feedback
	if err := dec.Decode(&f); err != nil {
		return nil, ErrBad("bad_request")
	}
	return &f, f.Validate()
}

// Validate checks every field.
func (f *Feedback) Validate() error {
	switch {
	case f.Schema != Schema || f.Kind != KindFeedback:
		return ErrBad("bad_schema")
	case !reID.MatchString(f.ID):
		return ErrBad("bad_id")
	case !oneOf(f.Category, Categories...):
		return ErrBad("bad_category")
	case f.Role != "" && !oneOf(f.Role, "student", "guardian", "teacher"):
		return ErrBad("bad_role")
	case f.HowOften != "" && !oneOf(f.HowOften, "once", "sometimes", "always"):
		return ErrBad("bad_how_often")
	case !oneOf(f.Language, Languages...):
		return ErrBad("bad_language")
	case !utf8.ValidString(f.Description) || utf8.RuneCountInString(f.Description) > MaxDescription:
		return ErrBad("bad_description")
	case strings.TrimSpace(f.Description) == "" && f.Screenshot == nil && f.System == nil:
		return ErrBad("empty")
	}
	if t, err := time.Parse(time.RFC3339, f.Created); err != nil || t.After(time.Now().Add(48*time.Hour)) {
		return ErrBad("bad_created")
	}
	for k, v := range f.Hidden {
		if len(k) > 20 || v < 0 || v > 100000 {
			return ErrBad("bad_hidden")
		}
	}
	if len(f.Hidden) > 30 {
		return ErrBad("bad_hidden")
	}
	if s := f.System; s != nil {
		switch {
		case !reVersion.MatchString(s.Version):
			return ErrBad("bad_version")
		case s.Commit != "" && !reCommit.MatchString(s.Commit):
			return ErrBad("bad_commit")
		case s.Staged != "" && !reVersion.MatchString(s.Staged):
			return ErrBad("bad_version")
		case NormalChannel(s.Channel) != s.Channel:
			return ErrBad("bad_channel")
		case !reState.MatchString(s.UpdateState):
			return ErrBad("bad_state")
		case s.Mode != "" && !oneOf(s.Mode, "home", "school"):
			return ErrBad("bad_mode")
		case s.Session != "" && !oneOf(s.Session, "kiosk", "desktop"):
			return ErrBad("bad_session")
		case s.Uptime < 0 || s.Uptime > 10*365*24*60:
			return ErrBad("bad_uptime")
		case len(s.FailedUnits) > MaxFailedUnits || len(s.Journal) > MaxJournal:
			return ErrBad("too_large")
		case len(s.Hardware) > 8<<10 || len(s.Hardware) > 0 && !json.Valid(s.Hardware):
			return ErrBad("bad_hardware")
		}
		for _, u := range s.FailedUnits {
			if !reUnit.MatchString(u) {
				return ErrBad("bad_unit")
			}
		}
		for _, j := range s.Journal {
			if _, err := time.Parse(time.RFC3339, j.Time); err != nil || !reUnit.MatchString(j.Unit) ||
				j.Priority < 0 || j.Priority > 7 || j.Count < 1 || j.Count > 100000 ||
				!utf8.ValidString(j.Message) || utf8.RuneCountInString(j.Message) > MaxMessage+1 {
				return ErrBad("bad_journal")
			}
		}
	}
	if s := f.Screenshot; s != nil {
		if err := s.Check(); err != nil {
			return err
		}
	}
	return nil
}

// Check checks the picture's header, size and dimensions. It returns the image bytes.
func (s *Screenshot) Check() error {
	_, err := s.Bytes()
	return err
}

// Bytes decodes and checks the picture.
func (s *Screenshot) Bytes() ([]byte, error) {
	if s.Width < 1 || s.Height < 1 || s.Width > MaxScreenshotPx || s.Height > MaxScreenshotPx {
		return nil, ErrBad("bad_screenshot")
	}
	if len(s.Data) > base64.StdEncoding.EncodedLen(MaxScreenshot) {
		return nil, ErrBad("screenshot_too_large")
	}
	b, err := base64.StdEncoding.DecodeString(s.Data)
	if err != nil || len(b) < 16 {
		return nil, ErrBad("bad_screenshot")
	}
	switch s.Type {
	case "image/png":
		if string(b[:8]) != "\x89PNG\r\n\x1a\n" {
			return nil, ErrBad("bad_screenshot")
		}
	case "image/jpeg":
		if b[0] != 0xFF || b[1] != 0xD8 || b[2] != 0xFF {
			return nil, ErrBad("bad_screenshot")
		}
	default:
		return nil, ErrBad("bad_screenshot")
	}
	return b, nil
}

// Scrub runs every text field through the scrubber again (the receiver does this, whatever the device did).
// It adds what it hid to f.Hidden.
func (f *Feedback) Scrub(sc *scrub.Scrubber) {
	if f.Hidden == nil {
		f.Hidden = scrub.Counts{}
	}
	var c scrub.Counts
	f.Description, c = sc.UserText(f.Description)
	f.Hidden.Add(c)
	if s := f.System; s != nil {
		for i, u := range s.FailedUnits {
			s.FailedUnits[i], c = sc.Text(u)
			f.Hidden.Add(c)
		}
		for i := range s.Journal {
			s.Journal[i].Message, c = sc.Text(s.Journal[i].Message)
			f.Hidden.Add(c)
			s.Journal[i].Unit, c = sc.Text(s.Journal[i].Unit)
			f.Hidden.Add(c)
		}
		if len(s.Hardware) > 0 {
			h, c := sc.Text(string(s.Hardware))
			if json.Valid([]byte(h)) {
				s.Hardware = json.RawMessage(h)
			} else {
				s.Hardware = json.RawMessage(`{"scrubbed":true}`)
			}
			f.Hidden.Add(c)
		}
	}
	for k, v := range f.Hidden {
		if v == 0 {
			delete(f.Hidden, k)
		}
	}
}

// ---------- the journal ----------

// Programs whose log lines may hold what a child did (pages, typed text, commands), never put in a report.
var dropIdents = map[string]bool{
	"chromium": true, "chrome": true, "khoj-browser": true, "fcitx5": true, "sudo": true, "su": true,
	"bash": true, "sh": true, "python3": true, "libreoffice": true, "soffice.bin": true, "kiwix-serve": true,
	"pkexec": true, "sshd": true, "cupsd": true,
}

// ParseJournal reads `journalctl -o json` lines and returns the newest errors, scrubbed and folded, at most max.
func ParseJournal(r io.Reader, sc *scrub.Scrubber, max int, hidden scrub.Counts) []JournalEntry {
	type key struct{ unit, msg string }
	idx := map[key]int{}
	var out []JournalEntry
	br := bufio.NewReaderSize(r, 64<<10)
	for {
		line, err := br.ReadBytes('\n')
		if len(line) > 0 {
			if e, ok := parseJournalLine(line, sc, hidden); ok {
				k := key{e.Unit, e.Message}
				if i, seen := idx[k]; seen {
					out[i].Count++
					if e.Time > out[i].Time {
						out[i].Time = e.Time
					}
				} else {
					idx[k] = len(out)
					out = append(out, e)
				}
			}
		}
		if err != nil {
			break
		}
	}
	if len(out) > max {
		out = out[len(out)-max:] // the newest
	}
	return out
}

func parseJournalLine(line []byte, sc *scrub.Scrubber, hidden scrub.Counts) (JournalEntry, bool) {
	var m map[string]json.RawMessage
	if json.Unmarshal(line, &m) != nil {
		return JournalEntry{}, false
	}
	str := func(k string) string {
		raw, ok := m[k]
		if !ok {
			return ""
		}
		var s string
		if json.Unmarshal(raw, &s) == nil {
			return s
		}
		var bs []byte // journalctl writes non-UTF-8 fields as arrays of numbers
		var nums []int
		if json.Unmarshal(raw, &nums) == nil {
			for _, n := range nums {
				bs = append(bs, byte(n))
			}
			return strings.ToValidUTF8(string(bs), "?")
		}
		return ""
	}
	ident := str("SYSLOG_IDENTIFIER")
	comm := str("_COMM")
	if dropIdents[ident] || dropIdents[comm] {
		hidden["dropped_line"]++
		return JournalEntry{}, false
	}
	msg := str("MESSAGE")
	if strings.TrimSpace(msg) == "" {
		return JournalEntry{}, false
	}
	unit := str("_SYSTEMD_UNIT")
	if unit == "" {
		unit = str("UNIT")
	}
	if unit == "" {
		unit = ident
	}
	if unit == "" {
		unit = "unknown"
	}
	prio, _ := strconv.Atoi(str("PRIORITY"))
	t := time.Time{}
	if us, err := strconv.ParseInt(str("__REALTIME_TIMESTAMP"), 10, 64); err == nil {
		t = time.UnixMicro(us).UTC().Truncate(time.Minute)
	}
	c := scrub.Counts{}
	clean, cc := sc.Text(msg)
	c.Add(cc)
	if r := []rune(clean); len(r) > MaxMessage {
		clean = string(r[:MaxMessage]) + "…"
	}
	u, cc := sc.Text(unit)
	c.Add(cc)
	if !reUnit.MatchString(u) {
		u = "unknown"
	}
	hidden.Add(c)
	return JournalEntry{Time: t.Format(time.RFC3339), Unit: u, Priority: prio, Message: clean, Count: 1}, true
}

// ---------- health counts ----------

// VersionOK says whether v looks like a Khoj OS version (or "unknown").
func VersionOK(v string) bool { return reVersion.MatchString(v) }

// Health is one computer's counts for one past day. No id, no time of day, no address: the receiver adds it to
// the totals for its channel and version and keeps nothing else.
type Health struct {
	Schema    int            `json:"schema"`
	Kind      string         `json:"kind"`
	Day       string         `json:"day"` // YYYY-MM-DD, a whole day that has ended
	Channel   string         `json:"channel"`
	Version   string         `json:"version"`    // the version running at the end of the day
	Boots     int            `json:"boots"`      // boots started that day
	BootsGood int            `json:"boots_good"` // boots that reached the student's session (khoj-update marked them good)
	Trials    map[string]int `json:"trials"`     // first boots of a new version, by version
	Rollbacks map[string]int `json:"rollbacks"`  // versions that failed to boot and were rolled back, by version
	Crashes   map[string]int `json:"crashes"`    // khoj-* services that crashed or failed, by service
}

var reComponent = regexp.MustCompile(`^khoj-[a-z0-9-]{1,40}$`)

// DecodeHealth parses and checks a health report.
func DecodeHealth(b []byte, now time.Time) (*Health, error) {
	if len(b) > 16<<10 {
		return nil, ErrBad("too_large")
	}
	dec := json.NewDecoder(strings.NewReader(string(b)))
	dec.DisallowUnknownFields()
	var h Health
	if err := dec.Decode(&h); err != nil {
		return nil, ErrBad("bad_request")
	}
	return &h, h.Validate(now)
}

// Validate checks a health report.
func (h *Health) Validate(now time.Time) error {
	if h.Schema != Schema || h.Kind != KindHealth {
		return ErrBad("bad_schema")
	}
	d, err := time.Parse("2006-01-02", h.Day)
	if err != nil || d.After(now.Add(24*time.Hour)) || d.Before(now.AddDate(0, 0, -15)) {
		return ErrBad("bad_day")
	}
	if NormalChannel(h.Channel) != h.Channel {
		return ErrBad("bad_channel")
	}
	if !reVersion.MatchString(h.Version) {
		return ErrBad("bad_version")
	}
	if h.Boots < 0 || h.Boots > 200 || h.BootsGood < 0 || h.BootsGood > h.Boots {
		return ErrBad("bad_counts")
	}
	for _, m := range []map[string]int{h.Trials, h.Rollbacks} {
		if len(m) > 5 {
			return ErrBad("bad_counts")
		}
		for v, n := range m {
			if !reVersion.MatchString(v) || n < 0 || n > 50 {
				return ErrBad("bad_counts")
			}
		}
	}
	if len(h.Crashes) > 40 {
		return ErrBad("bad_counts")
	}
	for c, n := range h.Crashes {
		if !reComponent.MatchString(c) || n < 0 || n > 1000 {
			return ErrBad("bad_counts")
		}
	}
	return nil
}

// String is a short description, for logs (no counts that could single anyone out).
func (h *Health) String() string { return fmt.Sprintf("%s %s %s", h.Day, h.Channel, h.Version) }
