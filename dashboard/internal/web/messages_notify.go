// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package web

// Strings for guardian notifications and the installable app. Same rules
// as messages.go: both languages, no em dashes, अभिभावक for guardian. The
// notification texts themselves are in internal/notify/texts.go.
var notifyMessages = map[string]map[string]string{
	"en": {
		"nav.notifications":      "Notifications",
		"nt.title":               "Notifications",
		"nt.intro":               "Get a message on this phone when something needs you, such as a request for more time.",
		"nt.device.h":            "On this phone or computer",
		"nt.device.nojs":         "Notifications need JavaScript in this browser.",
		"nt.state.checking":      "Checking this browser…",
		"nt.state.on":            "Notifications are on for this browser.",
		"nt.state.off":           "Notifications are off for this browser.",
		"nt.state.denied":        "This browser blocks notifications from the dashboard. Allow them in the browser's site settings, then try again.",
		"nt.state.unsupported":   "This browser cannot show notifications. On an iPhone, add the dashboard to the home screen first.",
		"nt.state.unset":         "Notifications are not set up on this dashboard yet. Ask its administrator.",
		"nt.state.failed":        "That did not work. Try again.",
		"nt.state.sent":          "Test sent. It can take a few seconds.",
		"nt.on":                  "Turn on notifications",
		"nt.off":                 "Turn off on this browser",
		"nt.test":                "Send a test",
		"nt.install":             "Add the dashboard to the home screen",
		"nt.install.hint":        "It opens like an app and works with a weak connection.",
		"nt.kinds.h":             "What to tell you",
		"nt.kinds.intro":         "These choices are for your account, on every browser where notifications are on.",
		"nt.k.time":              "Computer time is almost over or over",
		"nt.k.time.hint":         "5 minutes before the end, and at the end.",
		"nt.k.time_request":      "Your child asks for more time",
		"nt.k.time_request.hint": "Give the minutes your child asked for, or say no, from the notification.",
		"nt.k.install_request":   "Your child asks to install an app",
		"nt.k.site_request":      "Your child asks to open a blocked website",
		"nt.k.site_request.hint": "The website is shown only in the dashboard, never in the notification.",
		"nt.k.link":              "A computer is linked or unlinked",
		"nt.k.safety":            "A safety alert",
		"nt.k.safety.hint":       "When your child presses \"Something made me uncomfortable\". What they saw is never sent.",
		"nt.k.weekly":            "The weekly summary is ready",
		"nt.k.weekly.hint":       "Sunday evening.",
		"nt.k.update":            "An update was installed",
		"nt.k.clock":             "The computer's clock was changed",
		"nt.quiet.h":             "Quiet hours",
		"nt.quiet.on":            "Turn on quiet hours",
		"nt.quiet.hint":          "Notifications arrive without sound. Time warnings, the weekly summary and updates wait or are skipped.",
		"nt.quiet.from":          "From",
		"nt.quiet.to":            "To",
		"nt.save":                "Save",
		"nt.err.quiet":           "Choose both times for quiet hours, and make them different.",
		"nt.privacy":             "A notification says which computer and what happened. It never shows a website, a page title or anything your child typed. It travels through your browser's push service, encrypted so that service cannot read it.",
		"flash.notify_saved":     "Notification choices saved",

		"off.title": "No connection",
		"off.h":     "You are offline",
		"off.body":  "The dashboard needs the internet to show your family's computers. The rules on each computer keep working.",
		"off.retry": "Try again",
	},
	"hi": {
		"nav.notifications":      "सूचनाएँ",
		"nt.title":               "सूचनाएँ",
		"nt.intro":               "जब आपकी ज़रूरत हो, जैसे और समय की माँग, तो इस फ़ोन पर संदेश पाएँ।",
		"nt.device.h":            "इस फ़ोन या कंप्यूटर पर",
		"nt.device.nojs":         "सूचनाओं के लिए इस ब्राउज़र में JavaScript चाहिए।",
		"nt.state.checking":      "इस ब्राउज़र को जाँचा जा रहा है…",
		"nt.state.on":            "इस ब्राउज़र पर सूचनाएँ चालू हैं।",
		"nt.state.off":           "इस ब्राउज़र पर सूचनाएँ बंद हैं।",
		"nt.state.denied":        "यह ब्राउज़र डैशबोर्ड की सूचनाएँ रोक रहा है। ब्राउज़र की साइट सेटिंग में इन्हें अनुमति दें, फिर कोशिश करें।",
		"nt.state.unsupported":   "यह ब्राउज़र सूचनाएँ नहीं दिखा सकता। iPhone पर पहले डैशबोर्ड को होम स्क्रीन पर जोड़ें।",
		"nt.state.unset":         "इस डैशबोर्ड पर अभी सूचनाएँ चालू नहीं की गई हैं। इसके एडमिन से पूछें।",
		"nt.state.failed":        "यह नहीं हुआ। फिर से कोशिश करें।",
		"nt.state.sent":          "जाँच की सूचना भेज दी गई। इसमें कुछ सेकंड लग सकते हैं।",
		"nt.on":                  "सूचनाएँ चालू करें",
		"nt.off":                 "इस ब्राउज़र पर बंद करें",
		"nt.test":                "जाँच की सूचना भेजें",
		"nt.install":             "डैशबोर्ड को होम स्क्रीन पर जोड़ें",
		"nt.install.hint":        "यह ऐप की तरह खुलता है और कमज़ोर कनेक्शन पर भी चलता है।",
		"nt.kinds.h":             "किन बातों की सूचना दें",
		"nt.kinds.intro":         "ये विकल्प आपके खाते के हैं, हर उस ब्राउज़र पर जहाँ सूचनाएँ चालू हैं।",
		"nt.k.time":              "कंप्यूटर का समय लगभग या पूरा खत्म",
		"nt.k.time.hint":         "खत्म होने से 5 मिनट पहले, और खत्म होने पर।",
		"nt.k.time_request":      "बच्चा और समय माँगे",
		"nt.k.time_request.hint": "सूचना से ही बच्चे के माँगे मिनट दें, या मना करें।",
		"nt.k.install_request":   "बच्चा कोई ऐप इंस्टॉल करना चाहे",
		"nt.k.site_request":      "बच्चा कोई रोकी गई वेबसाइट खोलना चाहे",
		"nt.k.site_request.hint": "वेबसाइट सिर्फ़ डैशबोर्ड में दिखती है, सूचना में कभी नहीं।",
		"nt.k.link":              "कोई कंप्यूटर जोड़ा या हटाया गया",
		"nt.k.safety":            "सुरक्षा सूचना",
		"nt.k.safety.hint":       "जब बच्चा \"किसी चीज़ से मुझे असहज लगा\" दबाए। उसने क्या देखा, यह कभी नहीं भेजा जाता।",
		"nt.k.weekly":            "हफ़्ते का सारांश तैयार है",
		"nt.k.weekly.hint":       "रविवार शाम।",
		"nt.k.update":            "अपडेट इंस्टॉल हुआ",
		"nt.k.clock":             "कंप्यूटर की घड़ी बदली गई",
		"nt.quiet.h":             "शांत समय",
		"nt.quiet.on":            "शांत समय चालू करें",
		"nt.quiet.hint":          "सूचनाएँ बिना आवाज़ के आती हैं। समय की चेतावनी, हफ़्ते का सारांश और अपडेट नहीं भेजे जाते।",
		"nt.quiet.from":          "से",
		"nt.quiet.to":            "तक",
		"nt.save":                "सहेजें",
		"nt.err.quiet":           "शांत समय के दोनों समय चुनें, और दोनों अलग हों।",
		"nt.privacy":             "सूचना में बस यह होता है कि कौन-सा कंप्यूटर और क्या हुआ। इसमें कभी कोई वेबसाइट, पेज का शीर्षक या बच्चे का लिखा कुछ नहीं होता। यह आपके ब्राउज़र की पुश सेवा से होकर आती है, ऐसे एन्क्रिप्ट होकर कि वह सेवा इसे पढ़ नहीं सकती।",
		"flash.notify_saved":     "सूचनाओं के विकल्प सहेजे गए",

		"off.title": "कनेक्शन नहीं है",
		"off.h":     "आप ऑफ़लाइन हैं",
		"off.body":  "परिवार के कंप्यूटर दिखाने के लिए डैशबोर्ड को इंटरनेट चाहिए। हर कंप्यूटर पर नियम चलते रहते हैं।",
		"off.retry": "फिर से कोशिश करें",
	},
}

func init() {
	for lang, m := range notifyMessages {
		for k, v := range m {
			messages[lang][k] = v
		}
	}
}
