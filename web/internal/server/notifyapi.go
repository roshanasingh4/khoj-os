package server

import (
	"encoding/json"
	"io"
	"io/fs"
	"net/http"
	"os"
	"regexp"
	"sort"
	"strings"
	"time"
)

// Notice is one system notice from a root service (docs/contracts.md, "Lab mode, notices and recovery"): lab/ puts
// one JSON file per notice in /run/khoj-notify/ and removes it when the notice is over. Title and body are by
// language code ("en", "hi", ...); the shell picks the student's language and falls back to English. Kind is info,
// warn or error; TimeoutMS 0 means the notice stays until its file is removed.
type Notice struct {
	ID        string            `json:"id"`
	Kind      string            `json:"kind"`
	Title     map[string]string `json:"title"`
	Body      map[string]string `json:"body"`
	Created   string            `json:"created"`
	TimeoutMS int64             `json:"timeout_ms"`
}

const (
	maxNotices    = 32
	maxNoticeSize = 32 << 10
	maxNoticeText = 600 // characters, per language
)

var (
	noticeID   = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,63}$`)
	noticeLang = regexp.MustCompile(`^[a-z]{2,3}(-[A-Za-z0-9]{2,8})?$`)
)

// noticeText reads a title or body: an object of language -> text, or one plain string (taken as English). Empty
// texts and odd language codes are left out.
func noticeText(raw json.RawMessage) (map[string]string, bool) {
	out := map[string]string{}
	if len(raw) == 0 || string(raw) == "null" {
		return out, true
	}
	var one string
	if json.Unmarshal(raw, &one) == nil {
		if one = strings.TrimSpace(one); one != "" {
			out["en"] = clip(one)
		}
		return out, true
	}
	var by map[string]any
	if err := json.Unmarshal(raw, &by); err != nil {
		return nil, false
	}
	for l, v := range by {
		s, ok := v.(string)
		if !ok || !noticeLang.MatchString(l) {
			continue
		}
		if s = strings.TrimSpace(s); s != "" {
			out[l] = clip(s)
		}
	}
	return out, true
}

func clip(s string) string {
	if r := []rune(s); len(r) > maxNoticeText {
		return string(r[:maxNoticeText-1]) + "…"
	}
	return s
}

// parseNotice checks one file. Half-written or malformed files (bad JSON, no id, no title) are not notices.
func parseNotice(data []byte) (Notice, bool) {
	var raw struct {
		ID        string          `json:"id"`
		Kind      string          `json:"kind"`
		Title     json.RawMessage `json:"title"`
		Body      json.RawMessage `json:"body"`
		Created   string          `json:"created"`
		TimeoutMS *float64        `json:"timeout_ms"`
	}
	if err := json.Unmarshal(data, &raw); err != nil || !noticeID.MatchString(raw.ID) {
		return Notice{}, false
	}
	title, ok := noticeText(raw.Title)
	if !ok || len(title) == 0 {
		return Notice{}, false
	}
	body, ok := noticeText(raw.Body)
	if !ok {
		return Notice{}, false
	}
	n := Notice{ID: raw.ID, Kind: raw.Kind, Title: title, Body: body, Created: strings.TrimSpace(raw.Created)}
	if n.Kind != "warn" && n.Kind != "error" {
		n.Kind = "info"
	}
	if len(n.Created) > 64 {
		return Notice{}, false
	}
	if raw.TimeoutMS != nil && *raw.TimeoutMS > 0 {
		n.TimeoutMS = int64(min(*raw.TimeoutMS, float64(24*time.Hour/time.Millisecond)))
	}
	return n, true
}

// Notices lists the notices in dir, oldest first. A missing folder is no notices. Only regular *.json files are
// read: the writers' temporary files (".<id>.tmp", then renamed) and links are skipped, and so is anything else
// that does not parse.
func Notices(dir string) []Notice {
	out := []Notice{}
	if dir == "" {
		return out
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return out
	}
	defer root.Close()
	entries, err := fs.ReadDir(root.FS(), ".")
	if err != nil {
		return out
	}
	type found struct {
		n    Notice
		at   time.Time
		name string
	}
	var list []found
	for _, e := range entries {
		name := e.Name()
		if strings.HasPrefix(name, ".") || !strings.HasSuffix(name, ".json") || !e.Type().IsRegular() {
			continue
		}
		f, err := root.Open(name)
		if err != nil {
			continue
		}
		fi, err := f.Stat()
		var data []byte
		if err == nil && fi.Mode().IsRegular() && fi.Size() <= maxNoticeSize {
			data, err = io.ReadAll(io.LimitReader(f, maxNoticeSize+1))
		}
		f.Close()
		if err != nil || len(data) == 0 || len(data) > maxNoticeSize {
			continue
		}
		n, ok := parseNotice(data)
		if !ok {
			continue
		}
		at, err := time.Parse(time.RFC3339, n.Created)
		if err != nil {
			at = fi.ModTime()
		}
		list = append(list, found{n, at, name})
	}
	sort.SliceStable(list, func(i, j int) bool {
		if !list[i].at.Equal(list[j].at) {
			return list[i].at.Before(list[j].at)
		}
		return list[i].name < list[j].name
	})
	for i, f := range list {
		if i == maxNotices {
			break
		}
		out = append(out, f.n)
	}
	return out
}

// serveNotifications answers GET /api/system/notifications: { "notifications": [ ... ] }. It reads the folder on
// every request (the shell polls every 2 seconds; there are a handful of small files at most).
func (s *Server) serveNotifications(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "invalid"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"notifications": Notices(s.cfg.NotifyDir)})
}
