package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func notifyServer(t *testing.T, dir string) *httptest.Server {
	t.Helper()
	www := t.TempDir()
	write(t, filepath.Join(www, "index.html"), "home")
	pu, _ := url.Parse("http://127.0.0.1:1")
	// No System: /api/system/* is 503, but the notices are only files and still work.
	s, err := New(Config{WWW: www, Policyd: pu, NotifyDir: dir})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	srv := httptest.NewServer(s)
	t.Cleanup(srv.Close)
	return srv
}

func getNotices(t *testing.T, srv *httptest.Server) []Notice {
	t.Helper()
	res, err := http.Get(srv.URL + "/api/system/notifications")
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != 200 || res.Header.Get("Cache-Control") != "no-store" ||
		!strings.HasPrefix(res.Header.Get("Content-Type"), "application/json") {
		t.Fatalf("status %d, headers %v", res.StatusCode, res.Header)
	}
	var body struct {
		Notifications []Notice `json:"notifications"`
	}
	if err := json.NewDecoder(res.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if body.Notifications == nil {
		t.Fatal(`"notifications" is not a list`)
	}
	return body.Notifications
}

func TestNotifications(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "khoj-notify")
	srv := notifyServer(t, dir)

	// The folder is made by lab/'s tmpfiles entry; before that, there are no notices.
	if n := getNotices(t, srv); len(n) != 0 {
		t.Fatalf("no folder: %v", n)
	}
	// As lab/common.sh writes them: a temporary dot-file, then a rename.
	write(t, filepath.Join(dir, "usb-sync.json"), `{"id":"usb-sync","kind":"info","title":{"en":"My work is copied","hi":"My work कॉपी हो गया"},
		"body":{"en":"You can remove the USB stick now.","hi":"अब आप USB स्टिक निकाल सकते हैं।"},"created":"2026-12-26T10:05:00+05:30","timeout_ms":8000}`)
	write(t, filepath.Join(dir, "ups-power.json"), `{"id":"ups-power","kind":"warn","title":{"en":"Running on battery","hi":"बैटरी पर चल रहा है"},
		"body":{"en":"The power is off. Save your work now.","hi":""},"created":"2026-12-26T10:00:00+05:30","timeout_ms":0}`)
	// Half written (the writer was cut off), a temporary file, not JSON, no title, a bad id, not .json, a folder.
	write(t, filepath.Join(dir, "disk-check.json"), `{"id":"disk-check","kind":"info","title":{"en":"Check`)
	write(t, filepath.Join(dir, ".saving-work.tmp"), `{"id":"saving-work","title":{"en":"Saving"}}`)
	write(t, filepath.Join(dir, ".saving-work.json"), `{"id":"saving-work","title":{"en":"Saving"}}`)
	write(t, filepath.Join(dir, "garbage.json"), "\x00\x01")
	write(t, filepath.Join(dir, "empty.json"), "")
	write(t, filepath.Join(dir, "notitle.json"), `{"id":"notitle","title":{"en":"  "},"created":"2026-12-26T09:00:00Z"}`)
	write(t, filepath.Join(dir, "badid.json"), `{"id":"../x","title":{"en":"Bad"},"created":"2026-12-26T09:00:00Z"}`)
	write(t, filepath.Join(dir, "array.json"), `[1,2]`)
	write(t, filepath.Join(dir, "readme.txt"), `{"id":"txt","title":{"en":"Text"}}`)
	write(t, filepath.Join(dir, "big.json"), `{"id":"big","title":{"en":"`+strings.Repeat("a", maxNoticeSize)+`"}}`)
	if err := os.Mkdir(filepath.Join(dir, "dir.json"), 0o755); err != nil {
		t.Fatal(err)
	}
	// A link is never followed, even to a good notice.
	write(t, filepath.Join(filepath.Dir(dir), "elsewhere.json"), `{"id":"link","title":{"en":"Link"}}`)
	_ = os.Symlink(filepath.Join(filepath.Dir(dir), "elsewhere.json"), filepath.Join(dir, "link.json"))

	n := getNotices(t, srv)
	if len(n) != 2 {
		t.Fatalf("want ups-power and usb-sync, got %+v", n)
	}
	// Oldest first.
	if n[0].ID != "ups-power" || n[1].ID != "usb-sync" {
		t.Errorf("order: %s, %s", n[0].ID, n[1].ID)
	}
	if n[0].Kind != "warn" || n[0].TimeoutMS != 0 || n[0].Title["hi"] != "बैटरी पर चल रहा है" || n[0].Created != "2026-12-26T10:00:00+05:30" {
		t.Errorf("ups-power: %+v", n[0])
	}
	// An empty text is left out, so the shell falls back to English for it.
	if _, ok := n[0].Body["hi"]; ok || n[0].Body["en"] == "" {
		t.Errorf("ups-power body: %+v", n[0].Body)
	}
	if n[1].TimeoutMS != 8000 || n[1].Body["hi"] == "" {
		t.Errorf("usb-sync: %+v", n[1])
	}

	// The file goes when the notice is over.
	os.Remove(filepath.Join(dir, "ups-power.json"))
	if n := getNotices(t, srv); len(n) != 1 || n[0].ID != "usb-sync" {
		t.Errorf("after removing ups-power: %+v", n)
	}

	// Only GET and HEAD.
	req, _ := http.NewRequest("DELETE", srv.URL+"/api/system/notifications", nil)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusMethodNotAllowed {
		t.Errorf("DELETE: %d", res.StatusCode)
	}
	// The rest of /api/system/ still needs the system backend.
	if res, err := http.Get(srv.URL + "/api/system/status"); err != nil || res.StatusCode != http.StatusServiceUnavailable {
		t.Errorf("status without a system: %v %v", res, err)
	} else {
		res.Body.Close()
	}
}

func TestParseNotice(t *testing.T) {
	for _, c := range []struct {
		name, in string
		ok       bool
		check    func(Notice) bool
	}{
		{"plain string title is English", `{"id":"a","title":"Hello"}`, true,
			func(n Notice) bool { return n.Title["en"] == "Hello" && n.Kind == "info" && len(n.Body) == 0 }},
		{"unknown kind is info", `{"id":"a","kind":"shout","title":{"hi":"नमस्ते"}}`, true,
			func(n Notice) bool { return n.Kind == "info" && n.Title["hi"] == "नमस्ते" }},
		{"error kind kept", `{"id":"a","kind":"error","title":{"en":"x"}}`, true, func(n Notice) bool { return n.Kind == "error" }},
		{"negative timeout is 0", `{"id":"a","title":{"en":"x"},"timeout_ms":-5}`, true, func(n Notice) bool { return n.TimeoutMS == 0 }},
		{"huge timeout is capped", `{"id":"a","title":{"en":"x"},"timeout_ms":1e30}`, true,
			func(n Notice) bool { return n.TimeoutMS == 86400000 }},
		{"odd language keys and non-strings dropped", `{"id":"a","title":{"en":"x","<b>":"y","hi":5}}`, true,
			func(n Notice) bool { return len(n.Title) == 1 }},
		{"long text clipped", `{"id":"a","title":{"en":"` + strings.Repeat("ab", 400) + `"}}`, true,
			func(n Notice) bool { return len([]rune(n.Title["en"])) == maxNoticeText }},
		{"body of the wrong type", `{"id":"a","title":{"en":"x"},"body":[1]}`, false, nil},
		{"no id", `{"title":{"en":"x"}}`, false, nil},
		{"id with a slash", `{"id":"a/b","title":{"en":"x"}}`, false, nil},
		{"timeout not a number", `{"id":"a","title":{"en":"x"},"timeout_ms":"5"}`, false, nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			n, ok := parseNotice([]byte(c.in))
			if ok != c.ok || (ok && !c.check(n)) {
				t.Errorf("got %+v, %v", n, ok)
			}
		})
	}
}
