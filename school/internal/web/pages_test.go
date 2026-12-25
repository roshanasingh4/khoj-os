// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package web

import (
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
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
	verb := regexp.MustCompile(`%(\[\d\])?v`)
	for k := range used {
		m, ok := messages[k]
		if !ok {
			t.Errorf("missing message %q", k)
			continue
		}
		if m[0] == "" || m[1] == "" {
			t.Errorf("%q: empty English or Hindi", k)
		}
		if a, b := len(verb.FindAllString(m[0], -1)), len(verb.FindAllString(m[1], -1)); a != b {
			t.Errorf("%q: %d arguments in English, %d in Hindi", k, a, b)
		}
	}
	for k, m := range messages {
		if strings.Contains(m[1], "%") && !verb.MatchString(m[1]) {
			t.Errorf("%q: stray %% in Hindi", k)
		}
	}
}
