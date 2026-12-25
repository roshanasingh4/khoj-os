// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package web

// Strings for the help pages (handlers_help.go), added to messages at
// start-up. The guides' own text and labels come from docs/guides.
var helpMessages = map[string]map[string]string{
	"en": {
		"nav.help":                "Help",
		"help.title":              "Help",
		"help.intro":              "Short guides for parents, teachers and lab admins. Each one is a few steps, with a picture of the screen.",
		"help.search.label":       "Search the guides",
		"help.search.placeholder": "Search, for example Wi-Fi or PIN",
		"help.search.button":      "Search",
		"help.search.none":        "No guides match “{q}”.",
		"help.search.hint":        "Try one word, like hours, exam or books. Or look through the sections below.",
		"help.search.count":       "{n} guides found",
		"help.search.count1":      "1 guide found",
		"help.search.results":     "Search results",
		"help.crumbs":             "You are here",
		"help.onpage":             "On this page",
		"help.inos":               "Also on every Khoj OS computer, without internet",
		"help.prev":               "Previous",
		"help.next":               "Next",
		"help.all":                "All guides",
	},
	"hi": {
		"nav.help":                "मदद",
		"help.title":              "मदद",
		"help.intro":              "अभिभावकों, शिक्षकों और लैब एडमिन के लिए छोटी गाइड। हर गाइड में कुछ चरण हैं, और स्क्रीन की तस्वीर।",
		"help.search.label":       "गाइड में खोजें",
		"help.search.placeholder": "खोजें, जैसे वाई-फ़ाई या PIN",
		"help.search.button":      "खोजें",
		"help.search.none":        "“{q}” से कोई गाइड नहीं मिली।",
		"help.search.hint":        "एक शब्द लिखकर देखें, जैसे समय, परीक्षा या किताबें। या नीचे के हिस्से देखें।",
		"help.search.count":       "{n} गाइड मिलीं",
		"help.search.count1":      "1 गाइड मिली",
		"help.search.results":     "खोज के नतीजे",
		"help.crumbs":             "आप यहाँ हैं",
		"help.onpage":             "इस पेज पर",
		"help.inos":               "हर Khoj OS कंप्यूटर पर भी है, बिना इंटरनेट के",
		"help.prev":               "पिछली",
		"help.next":               "अगली",
		"help.all":                "सभी गाइड",
	},
}

func init() {
	for lang, m := range helpMessages {
		for k, v := range m {
			messages[lang][k] = v
		}
	}
}
