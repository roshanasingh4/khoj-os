// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package web

import (
	"encoding/json"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/roshanasingh4/khoj-os/school/internal/auth"
	"github.com/roshanasingh4/khoj-os/school/internal/policy"
	"github.com/roshanasingh4/khoj-os/school/internal/store"
)

// TestPagesRender opens every page as each role, in English and Hindi,
// and checks that no message key or template error shows.
func TestPagesRender(t *testing.T) {
	e := newEnv(t)
	f := e.fixture("North School")
	tok := auth.Token(18)
	home, err := e.st.EnrolDevice(f.org, 0, "hw-take-home-1", "Take-home 1", store.OwnIssued, auth.HashToken(auth.Token(24)))
	if err != nil {
		t.Fatal(err)
	}
	e.st.UpdateDevice(f.org, home, "Take-home 1", 0, f.student)
	e.st.SetParentLink(f.org, home, parentHash(tok))
	pages := []string{"/", "/school", "/people", "/account", "/classes", "/classes/" + itoa(f.class), "/students/" + itoa(f.student),
		"/labs", "/labs/" + itoa(f.lab), "/enrolment", "/devices", "/devices/" + itoa(f.device), "/rules", "/rules/school/0",
		"/rules/lab/" + itoa(f.lab), "/rules/class/" + itoa(f.class) + "?period=" + itoa(f.period), "/rules/device/" + itoa(f.device), "/devices/" + itoa(home),
		"/timetable", "/exams", "/updates", "/reports", "/teach"}
	leak := regexp.MustCompile(`\b(nav|err|ok|f|field|role|level|own|cmd|rules?|dev|enrol|labs?|day|app|teach|reports|exams|updates|school|people|roster|student|classes|login)\.[a-z_.]+\b`)
	for _, lang := range []string{"en", "hi"} {
		for _, role := range []string{"admin", "head", "teacher", "lab"} {
			b := e.browser()
			u, _ := url.Parse(e.ts.URL)
			b.c.Jar.SetCookies(u, []*http.Cookie{{Name: cookieLang, Value: lang}})
			b.login(f.emails[role])
			for _, p := range pages {
				req, _ := http.NewRequest("GET", e.ts.URL+p, nil)
				code, body, _ := b.do(req)
				if code == 404 || (code == 303 && role == "teacher" && p == "/") {
					continue // not for this role (TestRolePermissions); a teacher's overview is /teach
				}
				if code != 200 {
					t.Errorf("%s %s %s: %d", lang, role, p, code)
					continue
				}
				text := stripTags(body)
				if m := leak.FindString(text); m != "" {
					t.Errorf("%s %s %s: message key %q on the page", lang, role, p, m)
				}
				if strings.Contains(body, "<no value>") || strings.Contains(body, "%!") {
					t.Errorf("%s %s %s: template output error", lang, role, p)
				}
				if lang == "hi" && !strings.Contains(body, `lang="hi"`) {
					t.Errorf("%s %s: not marked as Hindi", role, p)
				}
			}
		}
	}
	// Public pages.
	b := e.browser()
	for _, p := range []string{"/login", "/join", "/enrol?code=ABCD-EFGH", "/parent/" + tok} {
		if code, body := b.get(p); code != 200 || strings.Contains(body, "<no value>") {
			t.Errorf("%s: %d", p, code)
		}
	}
	if code, _ := b.get("/parent/wrong-token"); code != 404 {
		t.Errorf("bad parent link: %d", code)
	}
}

var (
	auditRe = regexp.MustCompile(`St\.Audit\([^,]+, [^,]+, "([a-z.]+)"`)
	atKeyRe = regexp.MustCompile(`"@([a-z_]+\.[a-z_.]+)"`)
)

var tagRe = regexp.MustCompile(`(?s)<script.*?</script>|<style.*?</style>|<[^>]+>`)

func stripTags(s string) string { return tagRe.ReplaceAllString(s, " ") }

// TestMessages: every key a template or handler uses exists, in both
// languages, with the same arguments.
func TestMessages(t *testing.T) {
	keyRe := regexp.MustCompile(`\.T "([^"]+)"`)
	files, _ := fs.Glob(templateFS, "templates/*.html")
	used := map[string]bool{}
	for _, f := range files {
		b, _ := fs.ReadFile(templateFS, f)
		for _, m := range keyRe.FindAllStringSubmatch(string(b), -1) {
			used[m[1]] = true
		}
	}
	// Keys built from data.
	for _, a := range policy.KnownApps {
		used["app."+a] = true
	}
	for _, d := range policy.Days {
		used["day."+d] = true
	}
	for _, f := range policy.Fields {
		used["field."+f] = true
	}
	for _, c := range policy.Channels {
		used["channel."+c] = true
	}
	for _, k := range []string{"role.admin", "role.head", "role.teacher", "role.lab", "own.school_lab", "own.school_issued", "src.qr", "src.lan",
		"level.school", "level.lab", "level.class", "level.device", "state.pending", "state.delivered", "state.done", "state.failed", "state.expired",
		"state.cancelled", "cmd.lock", "cmd.unlock", "cmd.add_time", "cmd.pause_internet", "cmd.resume_internet", "cmd.message", "cmd.restart",
		"mywork.off", "mywork.usb", "mywork.hub", "hub.teacher", "hub.on", "hub.off", "ring.1", "ring.2", "ring.3", "ring.1.help", "ring.2.help",
		"ring.3.help", "calc.none", "calc.basic", "calc.scientific", "results.release", "results.immediate", "results.never", "examlang.both",
		"examlang.en", "examlang.hi", "mail.subject", "mail.body", "ago.now", "ago.min", "ago.hour", "ago.day", "never", "import.empty",
		"rules.default", "rules.always", "field.updates", "nolab", "on", "off", "none", "anytime", "nolimit", "minutes", "paused"} {
		used[k] = true
	}
	// Errors and confirmations named in the Go code.
	goKey := regexp.MustCompile(`"((?:err|ok)\.[a-z]+)"`)
	flash := regexp.MustCompile(`done\(w, r, [^,]+, "([a-z]+)"\)|flash :?= "([a-z]+)"`)
	gos, _ := filepath.Glob("*.go")
	for _, f := range gos {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		b, _ := os.ReadFile(f)
		for _, m := range goKey.FindAllStringSubmatch(string(b), -1) {
			used[m[1]] = true
		}
		for _, m := range flash.FindAllStringSubmatch(string(b), -1) {
			used["ok."+m[1]+m[2]] = true
		}
		// Audit lines: each action has a message, and each "@key" argument exists.
		for _, m := range auditRe.FindAllStringSubmatch(string(b), -1) {
			used["audit."+m[1]] = true
		}
		for _, m := range atKeyRe.FindAllStringSubmatch(string(b), -1) {
			if !strings.HasSuffix(m[1], ".") {
				used[m[1]] = true
			}
		}
	}
	en, hi := catalogJSON(t, "en"), catalogJSON(t, "hi")
	for k := range used {
		if en[k] == "" {
			t.Errorf("missing message %q", k)
		} else if hi[k] == "" {
			t.Errorf("%q: missing from hi.json", k)
		}
	}
	// Every catalog: no key English lacks, and the same placeholders as English.
	ph := regexp.MustCompile(`\{(\d+)\}`)
	set := func(s string) string {
		var out []string
		for _, m := range ph.FindAllStringSubmatch(s, -1) {
			if !slices.Contains(out, m[1]) {
				out = append(out, m[1])
			}
		}
		slices.Sort(out)
		return strings.Join(out, ",")
	}
	for _, l := range Languages {
		c := catalogJSON(t, l.Code)
		for k, v := range c {
			if _, ok := en[k]; !ok {
				t.Errorf("%s.json: %q is not in en.json", l.Code, k)
			} else if set(v) != set(en[k]) {
				t.Errorf("%s.json: %q has placeholders {%s}, English {%s}", l.Code, k, set(v), set(en[k]))
			}
		}
	}
}

// catalogJSON reads school/i18n/<locale>.json without its "@" metadata.
func catalogJSON(t *testing.T, locale string) map[string]string {
	t.Helper()
	b, err := os.ReadFile("../../i18n/" + locale + ".json")
	if err != nil {
		t.Fatal(err)
	}
	var raw map[string]any
	if err := json.Unmarshal(b, &raw); err != nil {
		t.Fatalf("%s.json: %v", locale, err)
	}
	out := map[string]string{}
	for k, v := range raw {
		if strings.HasPrefix(k, "@") {
			continue
		}
		s, ok := v.(string)
		if !ok {
			t.Fatalf("%s.json: %q is not a string", locale, k)
		}
		out[k] = s
	}
	return out
}
