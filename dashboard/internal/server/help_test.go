// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package server

import (
	"encoding/json"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"testing"
)

func TestHelpPages(t *testing.T) {
	e := newEnv(t)
	for _, lang := range []string{"en", "hi"} {
		hdr := []string{"Cookie", "khoj_lang=" + lang}
		idx := e.do(nil, http.MethodGet, "/help", "", hdr...)
		e.want(idx, http.StatusOK, lang+" help index")
		if !strings.Contains(idx.body, `lang="`+lang+`"`) || !strings.Contains(idx.body, `href="/help/link-a-computer"`) {
			t.Fatalf("%s: the index does not list the guides", lang)
		}
		// Every guide on the index opens, and every link inside it to /help goes somewhere.
		links := regexp.MustCompile(`href="(/help/[a-z0-9-]+)"`).FindAllStringSubmatch(idx.body, -1)
		if len(links) < 20 {
			t.Fatalf("%s: only %d guides on the index", lang, len(links))
		}
		seen := map[string]bool{}
		for _, l := range links {
			if seen[l[1]] {
				continue
			}
			seen[l[1]] = true
			g := e.do(nil, http.MethodGet, l[1], "", hdr...)
			e.want(g, http.StatusOK, lang+" "+l[1])
			if !strings.Contains(g.body, `class="guide"`) {
				t.Fatalf("%s %s: no guide body", lang, l[1])
			}
			for _, in := range regexp.MustCompile(`href="(/help/[a-z0-9-]+)(?:#[a-z0-9-]+)?"`).FindAllStringSubmatch(g.body, -1) {
				if !seen[in[1]] && e.do(nil, http.MethodGet, in[1], "", hdr...).code != http.StatusOK {
					t.Fatalf("%s %s links to %s, which does not open", lang, l[1], in[1])
				}
			}
		}
		// Search works without JavaScript, and the index for search-as-you-type is JSON.
		q := "wifi"
		if lang == "hi" {
			q = "वाई-फ़ाई"
		}
		s := e.do(nil, http.MethodGet, "/help?q="+url.QueryEscape(q), "", hdr...)
		e.want(s, http.StatusOK, lang+" search")
		if !strings.Contains(s.body, `href="/help/no-wifi"`) {
			t.Fatalf("%s: searching %q does not find the Wi-Fi guide", lang, q)
		}
		j := e.do(nil, http.MethodGet, "/help/index.json?lang="+lang, "")
		e.want(j, http.StatusOK, lang+" search index")
		var entries []struct{ Slug, URL, Title string }
		if err := json.Unmarshal([]byte(j.body), &entries); err != nil || len(entries) != len(seen) {
			t.Fatalf("%s: index.json has %d entries (%v), the page lists %d", lang, len(entries), err, len(seen))
		}
	}
	// Student guides are only in the OS Help app; unknown guides are 404.
	e.want(e.do(nil, http.MethodGet, "/help/helplines", ""), http.StatusNotFound, "OS-only guide")
	e.want(e.do(nil, http.MethodGet, "/help/nope", ""), http.StatusNotFound, "unknown guide")
	e.want(e.do(nil, http.MethodGet, "/help/assets/guide.css", ""), http.StatusOK, "guide.css")
	e.want(e.do(nil, http.MethodGet, "/help/assets/web.go", ""), http.StatusNotFound, "unknown asset")
	e.want(e.do(nil, http.MethodGet, "/help/shots/x.png", ""), http.StatusNotFound, "no screenshots folder")
}
