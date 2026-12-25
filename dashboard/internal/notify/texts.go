// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package notify

import "strings"

// Notification text, in English and Hindi. The same rules as the
// dashboard's messages: short, sentence case, no em dashes, अभिभावक for
// guardian. A notification names the computer and the kind of thing that
// happened, never a website, a page title or anything the child typed.
var texts = map[string]map[string]string{
	"en": {
		"time_warning.t": "{name}: 5 minutes left",
		"time_warning.b": "Computer time ends soon today.",
		"time_over.t":    "{name}: time is over",
		"time_over.b":    "Computer time for today has ended.",

		"more_time.t":    "More time asked on {name}",
		"more_time.b":    "{minutes} more minutes. Give them, or say no.",
		"extra_hours.t":  "Extra hours asked on {name}",
		"extra_hours.b":  "{minutes} extra minutes on a day. Open the dashboard to decide.",
		"app_install.t":  "An app install asked on {name}",
		"app_install.b":  "App: {app}. Open the dashboard to decide.",
		"app_install.b0": "Open the dashboard to decide.",
		"site.t":         "A website asked for on {name}",
		"site.b":         "Open the dashboard to see it and decide.",
		"request.t":      "A request on {name}",
		"request.b":      "Open the dashboard to decide.",

		"answered.approved":  "{name}: {minutes} more minutes given",
		"answered.yes":       "{name}: request allowed",
		"answered.denied":    "{name}: request turned down",
		"answered.expired":   "{name}: the request has expired",
		"answered.cancelled": "{name}: the request was taken back",
		"answered.b":         "The computer will show the answer.",
		"answered.already":   "{name}: already answered",
		"answered.failed":    "Could not send the answer",
		"answered.failed.b":  "Open the dashboard and try again.",

		"linked.t":   "{name} is linked",
		"linked.b":   "This computer now follows the rules you set.",
		"unlinked.t": "{name} was unlinked",
		"unlinked.b": "It no longer follows this dashboard's rules.",
		"safety.t":   "{name}: a safety alert",
		"safety.b":   "Your child may need you. What they saw is never sent.",
		"weekly.t":   "The weekly summary is ready",
		"weekly.b":   "See this week's computer time for {name}.",
		"update.t":   "{name} was updated",
		"update.b":   "A Khoj OS update was installed.",
		"clock.t":    "{name}: the clock was changed",
		"clock.b":    "The computer's clock was changed.",
		"test.t":     "Notifications are on",
		"test.b":     "This is how dashboard notifications will look.",

		"act.approve": "Give {minutes} min",
		"act.yes":     "Allow",
		"act.deny":    "Say no",
	},
	"hi": {
		"time_warning.t": "{name}: 5 मिनट बचे हैं",
		"time_warning.b": "आज का कंप्यूटर समय जल्द खत्म होगा।",
		"time_over.t":    "{name}: समय पूरा हुआ",
		"time_over.b":    "आज का कंप्यूटर समय खत्म हो गया है।",

		"more_time.t":    "{name} पर और समय माँगा गया",
		"more_time.b":    "{minutes} मिनट और। दें, या मना करें।",
		"extra_hours.t":  "{name} पर और घंटे माँगे गए",
		"extra_hours.b":  "किसी दिन के लिए {minutes} मिनट और। फ़ैसला करने के लिए डैशबोर्ड खोलें।",
		"app_install.t":  "{name} पर ऐप इंस्टॉल करने की माँग",
		"app_install.b":  "ऐप: {app}। फ़ैसला करने के लिए डैशबोर्ड खोलें।",
		"app_install.b0": "फ़ैसला करने के लिए डैशबोर्ड खोलें।",
		"site.t":         "{name} पर एक वेबसाइट खोलने की माँग",
		"site.b":         "देखने और फ़ैसला करने के लिए डैशबोर्ड खोलें।",
		"request.t":      "{name} पर एक माँग",
		"request.b":      "फ़ैसला करने के लिए डैशबोर्ड खोलें।",

		"answered.approved":  "{name}: {minutes} मिनट और दिए गए",
		"answered.yes":       "{name}: माँग मान ली गई",
		"answered.denied":    "{name}: माँग से मना किया गया",
		"answered.expired":   "{name}: माँग का समय निकल गया",
		"answered.cancelled": "{name}: माँग वापस ले ली गई",
		"answered.b":         "कंप्यूटर पर जवाब दिखेगा।",
		"answered.already":   "{name}: जवाब पहले ही दिया जा चुका है",
		"answered.failed":    "जवाब नहीं भेजा जा सका",
		"answered.failed.b":  "डैशबोर्ड खोलकर फिर से कोशिश करें।",

		"linked.t":   "{name} जुड़ गया",
		"linked.b":   "यह कंप्यूटर अब आपके तय किए नियम मानता है।",
		"unlinked.t": "{name} हटा दिया गया",
		"unlinked.b": "अब यह इस डैशबोर्ड के नियम नहीं मानता।",
		"safety.t":   "{name}: सुरक्षा सूचना",
		"safety.b":   "आपके बच्चे को आपकी ज़रूरत हो सकती है। उन्होंने क्या देखा, यह कभी नहीं भेजा जाता।",
		"weekly.t":   "हफ़्ते का सारांश तैयार है",
		"weekly.b":   "{name} का इस हफ़्ते का कंप्यूटर समय देखें।",
		"update.t":   "{name} अपडेट हुआ",
		"update.b":   "Khoj OS का अपडेट इंस्टॉल हो गया।",
		"clock.t":    "{name}: घड़ी बदली गई",
		"clock.b":    "कंप्यूटर की घड़ी बदली गई।",
		"test.t":     "सूचनाएँ चालू हैं",
		"test.b":     "डैशबोर्ड की सूचनाएँ ऐसी दिखेंगी।",

		"act.approve": "{minutes} मिनट दें",
		"act.yes":     "हाँ",
		"act.deny":    "मना करें",
	},
}

// text returns the message for key in lang with {placeholders} filled.
func text(lang, key string, vars map[string]string) string {
	s, ok := texts[lang][key]
	if !ok {
		s = texts["en"][key]
	}
	for k, v := range vars {
		s = strings.ReplaceAll(s, "{"+k+"}", v)
	}
	return s
}
