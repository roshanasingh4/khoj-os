import * as K from "/shared/khoj-os.js";
import { format } from "/shared/i18n/i18n.js";

// Strings for setup, guardian and the time-over screen. Every key exists in
// both English ("en") and Hindi ("hi"). tests-setup checks that the two match.

export const STRINGS = {
  en: {
    "app.name": "Khoj OS",
    "lang.switch": "हिन्दी",
    "lang.switchLabel": "हिन्दी में बदलें (Change language to Hindi)",
    "common.back": "Back",
    "common.continue": "Continue",
    "common.cancel": "Cancel",
    "common.tryAgain": "Try again",
    "common.home": "Go to home",
    "common.stepOf": "Step {n} of {total}",
    "common.showPin": "Show PIN",
    "common.hidePin": "Hide PIN",
    "common.minSec": "{m}:{ss}",

    "err.network": "Khoj couldn't reach its settings service on this computer. Wait a few seconds and try again.",
    "err.pin_wrong": "That PIN is not right. Check it and try again.",
    "err.pin_wrong_left": "That PIN is not right. {n, plural, one {# try} other {# tries}} left before a short wait.",
    "err.pin_wrong_last": "That PIN is not right. One more wrong try means a short wait.",
    "err.rate_limited": "Too many wrong tries. Please wait {time} before trying again.",
    "err.rate_limited_done": "You can try again now.",
    "err.code_invalid": "That code didn't work. A code works once and for 24 hours. Make a new one on the dashboard and type it here.",
    "err.dashboard_unreachable": "Couldn't reach the dashboard. Check the address and the internet connection, then try again.",
    "err.already_onboarded": "This computer is already set up.",
    "err.linked": "This computer is linked, so its rules are set on the dashboard.",
    "err.not_linked": "This computer is not linked to a dashboard.",
    "err.bad_request": "Something in the form isn't right. Check it and try again.",
    "err.generic": "Something went wrong (code: {code}). Try again.",

    "steps.language": "Language",
    "steps.welcome": "Welcome",
    "steps.place": "Home or school",
    "steps.wifi": "Internet",
    "steps.name": "Computer name",
    "steps.pin": "Guardian PIN",
    "steps.privacy": "Privacy",
    "steps.link": "Link a dashboard",
    "steps.ready": "Ready",

    "lang.title": "Choose your language",
    "lang.note": "You can change this later.",
    "lang.en.sub": "Continue in English",
    "lang.hi.sub": "हिन्दी में आगे बढ़ें",

    "welcome.title": "Welcome to Khoj OS",
    "welcome.body": "Khoj OS is a computer made for learning. NCERT books, search and practice work right here, even without the internet. A parent or teacher decides when and how it is used.",
    "welcome.p1": "Free, with no ads",
    "welcome.p2": "Works without the internet",
    "welcome.p3": "Your family or school sets the rules",
    "welcome.time": "Setup takes about 3 minutes.",
    "welcome.start": "Let's begin",

    "place.title": "Where will this computer be used?",
    "place.home": "At home",
    "place.home.sub": "For my child or children",
    "place.school": "In a school",
    "place.school.sub": "A lab or classroom computer",
    "place.required": "Choose home or school to continue.",

    "wifi.title": "Internet and Wi-Fi",
    "wifi.body": "You can connect to Wi-Fi later from Settings. Khoj OS works without the internet: books, search and practice are already on this computer.",
    "wifi.note": "The internet is needed only to link a dashboard and to get updates.",

    "name.title": "Give this computer a name",
    "name.body": "The name helps you find this computer on your dashboard.",
    "name.label": "Computer name",
    "name.example.home": "For example: Aarav's computer",
    "name.example.school": "For example: Lab PC 3",
    "name.err.empty": "Please type a name.",
    "name.err.long": "Keep the name under 64 letters.",

    "pin.title": "Set a guardian PIN",
    "pin.body": "With this PIN a parent or teacher can change the rules on this computer. Keep it secret from children.",
    "pin.label1": "New PIN (4 to 6 numbers)",
    "pin.label2": "Type the same PIN again",
    "pin.err.format": "Use 4 to 6 numbers only.",
    "pin.err.weak": "This PIN is easy to guess. Try different numbers.",
    "pin.err.mismatch": "The two PINs are different. Type them again.",

    "privacy.title": "Before your child uses this computer",
    "privacy.lead": "A parent or guardian should read this. It takes a minute.",
    "privacy.stays": "Stored on this computer",
    "privacy.stays1": "Computer time each day (kept 35 days), the computer's name, the rules and your PIN (scrambled).",
    "privacy.stays2": "Websites, searches, questions to the tutor and files stay here. Khoj never sends them anywhere.",
    "privacy.sent": "Sent to your dashboard, only if you link one",
    "privacy.sent1": "Daily totals only: the minutes used each day, and how many times a safety warning was shown or your child asked for help.",
    "privacy.sent2": "The computer's name. Never which websites, and never the screen, typing or questions.",
    "privacy.rights": "Your rights",
    "privacy.rights1": "You can see this data, correct it, delete it and withdraw your consent at any time.",
    "privacy.rights2": "In Guardian settings on this computer (Delete my child's data), or on your dashboard.",
    "privacy.more": "Read the full notice",
    "privacy.more1": "There is no Khoj company server. Whoever runs your dashboard (your family, school or NGO) is responsible for the data it holds. Ask them for their privacy notice.",
    "privacy.more2": "With the family filter on (it is on at first), the names of websites the browser opens are checked by Cloudflare for Families, to block adult sites. You can turn it off in the rules.",
    "privacy.more3": "Searches go to the search engine, as on any computer. SafeSearch is on.",
    "privacy.more4": "On a school computer, several children share the browser, so the next child can see its history.",
    "privacy.more5": "The dashboard keeps daily totals for as long as whoever runs it sets (400 days at first), or until you delete them.",
    "privacy.consent": "I am this child's parent or legal guardian, or I set this computer up for the school, and I agree.",
    "privacy.consent.err": "Tick the box to agree, or ask the child's parent or guardian to set up this computer.",
    "privacy.agree": "I agree, continue",
    "privacy.saving": "Saving…",

    "link.title.home": "Link with a parent dashboard",
    "link.title.school": "Link with your school dashboard",
    "link.lead": "Once linked, you choose from the dashboard whether new apps can be installed, the hours this computer may run, which apps may run and which sites are allowed.",
    "link.url.label": "Dashboard address",
    "link.url.hint": "Your family or school gives you this address. It starts with https://",
    "link.url.err.empty": "Type the dashboard address.",
    "link.url.err.invalid": "This doesn't look like a web address. Example: https://dashboard.myschool.in",
    "link.url.err.insecure": "The address must start with https:// so the link stays private.",
    "link.tabs": "How do you want to link?",
    "link.tab.qr": "Scan a QR code",
    "link.tab.code": "Type a pairing code",
    "link.qr.show": "Show QR code",
    "link.qr.making": "Making a QR code…",
    "link.qr.alt": "QR code to link this computer",
    "link.qr.s1": "Open the camera on your phone.",
    "link.qr.s2": "Point it at this code and open the link.",
    "link.qr.s3": "Sign in to your dashboard and approve this computer.",
    "link.qr.hint": "Your phone should show this code:",
    "link.qr.waiting": "Waiting for approval on your phone…",
    "link.qr.expires": "This QR code works for {time} more.",
    "link.qr.expired": "This QR code has expired.",
    "link.qr.failed": "The dashboard could not link this computer. Make a new QR code and try again.",
    "link.qr.new": "Make a new QR code",
    "link.code.label": "Pairing code",
    "link.code.hint": "Make a code on your dashboard, under Computers. It has 8 letters and numbers, like ABCD-2345.",
    "link.code.err.format": "The code has 8 letters and numbers, like ABCD-2345.",
    "link.code.submit": "Link this computer",
    "link.code.linking": "Linking…",
    "link.done": "Linked to {host}",
    "link.skip": "Skip for now",
    "link.skipNote": "You can link later from Guardian settings.",

    "ready.title": "You're ready",
    "ready.lead.linked": "“{name}” is linked to {host}. Rules come from your dashboard. These are on now:",
    "ready.lead.local": "“{name}” is set up. These rules are on now. A guardian can change them with the PIN:",
    "ready.start": "Start using Khoj",
    "ready.already.title": "This computer is already set up",
    "ready.already.body": "Rules can be changed in Guardian settings, with the PIN.",
    "ready.guardian": "Guardian settings",

    "rule.hours": "When it can be used",
    "rule.limit": "Time each day",
    "rule.installs": "New apps",
    "rule.apps": "Apps that can run",
    "rule.sites": "Websites",
    "rule.exam": "Exam mode",
    "rule.noLimit": "No daily limit",
    "rule.noHours": "No hours set",
    "rule.installs.no": "Can't be installed",
    "rule.installs.yes": "Can be installed",
    "rule.safe": "SafeSearch on",
    "rule.safeOff": "SafeSearch off",
    "rule.blockedN": "{n, plural, one {# site blocked} other {# sites blocked}}",
    "rule.on": "On",
    "rule.off": "Off",
    "rule.hm": "{h} h {m} min",
    "rule.h": "{h, plural, one {# hour} other {# hours}}",
    "rule.m": "{m, plural, one {# minute} other {# minutes}}",
    "rule.range": "{days}, {from} to {to}",

    "days.everyday": "Every day",
    "days.weekdays": "Mon to Fri",
    "days.weekend": "Sat and Sun",
    "day.mon": "Mon", "day.tue": "Tue", "day.wed": "Wed", "day.thu": "Thu", "day.fri": "Fri", "day.sat": "Sat", "day.sun": "Sun",
    "dayl.mon": "Monday", "dayl.tue": "Tuesday", "dayl.wed": "Wednesday", "dayl.thu": "Thursday", "dayl.fri": "Friday", "dayl.sat": "Saturday", "dayl.sun": "Sunday",

    "app.khoj-browser": "Khoj browser",
    "app.khoj-books": "Books",
    "app.khoj-tutor": "Ask (tutor)",
    "app.khoj-coding": "Coding",

    "time.am": "{t} AM",
    "time.pm": "{t} PM",
    "time.morning": "{t} AM",
    "time.afternoon": "{t} PM",
    "time.evening": "{t} PM",
    "time.night": "{t} PM",
    "time.lateNight": "{t} AM",

    "g.title": "Guardian settings",
    "g.lock.title": "Enter the guardian PIN",
    "g.lock.body": "Only a parent or teacher should open this.",
    "g.lock.label": "Guardian PIN",
    "g.lock.submit": "Unlock",
    "g.lock.checking": "Checking…",
    "g.lock.again": "Lock",
    "g.lock.auto": "Locked again after 5 minutes without use.",
    "g.link.title": "Dashboard",
    "g.link.linked": "Linked to {host}. Rules are set on the dashboard.",
    "g.link.unlinked": "Not linked. You set the rules here, on this computer.",
    "g.link.start": "Link with a dashboard",
    "g.link.unlink": "Unlink this computer",
    "g.link.confirmTitle": "Unlink this computer?",
    "g.link.confirmBody": "The dashboard will stop managing this computer and delete what it holds about it. You can then set the rules here.",
    "g.link.unlinked.done": "This computer is no longer linked.",
    "g.link.linked.done": "Linked. Rules now come from the dashboard.",
    "g.data.title": "Your child's data",
    "g.data.body": "This computer keeps the computer time for each day (35 days), its name and the rules. If it is linked, the dashboard gets daily totals only.",
    "g.data.consent": "You agreed to the privacy notice on {date}.",
    "g.data.noConsent": "No consent is recorded on this computer.",
    "g.data.erase": "Delete my child's data",
    "g.data.confirmTitle": "Delete your child's data?",
    "g.data.confirmBody": "This deletes the daily computer time and the consent record on this computer, resets its name and unlinks it. The dashboard is asked to delete its copy too. This cannot be undone. The PIN and the rules stay.",
    "g.data.erasing": "Deleting…",
    "g.data.erased": "Your child's data was deleted on this computer, and the dashboard was asked to delete its copy.",
    "g.data.erasedLocal": "Your child's data was deleted on this computer.",
    "g.exam.title": "Exam mode",
    "g.exam.body": "Exam mode turns off the Ask tutor and other help during a test.",
    "g.exam.on": "Turn on exam mode",
    "g.exam.off": "Turn off exam mode",
    "g.exam.isOn": "Exam mode is on.",
    "g.exam.isOff": "Exam mode is off.",
    "g.exam.linked": "This computer is linked, so exam mode is set on the dashboard.",
    "g.rules.title": "Rules on this computer",
    "g.rules.linkedTitle": "Rules from the dashboard",
    "g.hours.title": "When this computer can be used",
    "g.hours.from": "From",
    "g.hours.to": "To",
    "g.hours.days": "Days",
    "g.hours.add": "Add more hours",
    "g.hours.remove": "Remove these hours",
    "g.hours.err.days": "Choose at least one day.",
    "g.hours.err.order": "The end time must be after the start time.",
    "g.limit.title": "Time each day",
    "g.limit.none": "No daily limit",
    "g.installs.label": "Allow new apps to be installed",
    "g.apps.title": "Apps that can run",
    "g.apps.always": "Always on",
    "g.sites.title": "Websites",
    "g.sites.safe": "Keep SafeSearch on",
    "g.sites.label": "Block these websites, one on each line",
    "g.sites.hint": "For example: games.example.com",
    "g.sites.err": "This is not a website name: {site}",
    "g.save": "Save rules",
    "g.saving": "Saving…",
    "g.saved": "Rules saved.",

    "b.title": "Computer time is over",
    "b.next": "You can use it again {when}.",
    "b.none": "A guardian can give more time.",
    "b.today": "today at {time}",
    "b.tomorrow": "tomorrow at {time}",
    "b.weekday": "on {day} at {time}",
    "b.date": "on {date} at {time}",
    "b.rest": "Time to rest your eyes, play outside or read a book.",
    "b.grace": "This computer will turn off in",
    "b.graceIn": "This computer will turn off in {time}",
    "b.graceNote": "Finish what you are doing.",
    "b.off": "Turning off now…",
    "b.extend": "Guardian: add 30 minutes",
    "b.dialog.title": "Add 30 minutes",
    "b.dialog.body": "Enter the guardian PIN to give 30 more minutes today.",
    "b.dialog.submit": "Add 30 minutes",
    "b.added": "30 minutes added. Opening home…",
    "b.ask": "Ask for more time",
    "b.ask.q": "How much more time?",
    "b.ask.15": "15 minutes",
    "b.ask.30": "30 minutes",
    "b.ask.60": "1 hour",
    "b.ask.waiting": "Asked for {minutes} more minutes. Waiting for your guardian.",
    "b.ask.offline": "Asked. It will reach your guardian when this computer is online.",
    "b.ask.inPerson": "Ask a grown-up here. They can add time with the PIN.",
    "b.ask.approved": "Your guardian said yes. Opening home…",
    "b.ask.denied": "Your guardian said no this time.",
    "b.ask.expired": "No answer came. You can ask again.",
    "b.ask.tooMany": "You have asked a lot. Wait a little before asking again.",
    "b.ask.failed": "Couldn't send that. Try again in a minute."
  },

  hi: {
    "app.name": "Khoj OS",
    "lang.switch": "English",
    "lang.switchLabel": "Change language to English (अंग्रेज़ी में बदलें)",
    "common.back": "पीछे",
    "common.continue": "आगे बढ़ें",
    "common.cancel": "रद्द करें",
    "common.tryAgain": "फिर से कोशिश करें",
    "common.home": "होम पर जाएँ",
    "common.stepOf": "चरण {n} / {total}",
    "common.showPin": "PIN दिखाएँ",
    "common.hidePin": "PIN छिपाएँ",
    "common.minSec": "{m}:{ss}",

    "err.network": "Khoj इस कंप्यूटर पर अपनी सेटिंग सेवा तक नहीं पहुँच पाया। कुछ सेकंड रुककर फिर कोशिश करें।",
    "err.pin_wrong": "यह PIN सही नहीं है। जाँचकर फिर से कोशिश करें।",
    "err.pin_wrong_left": "यह PIN सही नहीं है। थोड़ी देर रुकने से पहले {n, plural, one {# कोशिश बाकी है} other {# कोशिशें बाकी हैं}}।",
    "err.pin_wrong_last": "यह PIN सही नहीं है। एक और गलत कोशिश पर थोड़ी देर रुकना होगा।",
    "err.rate_limited": "बहुत बार गलत PIN डाला गया। {time} रुककर फिर कोशिश करें।",
    "err.rate_limited_done": "अब आप फिर से कोशिश कर सकते हैं।",
    "err.code_invalid": "यह कोड नहीं चला। एक कोड एक ही बार और 24 घंटे तक चलता है। डैशबोर्ड पर नया कोड बनाकर यहाँ लिखें।",
    "err.dashboard_unreachable": "डैशबोर्ड तक नहीं पहुँच पाए। पता और इंटरनेट कनेक्शन जाँचें, फिर कोशिश करें।",
    "err.already_onboarded": "यह कंप्यूटर पहले से सेट है।",
    "err.linked": "यह कंप्यूटर डैशबोर्ड से जुड़ा है, इसलिए इसके नियम डैशबोर्ड पर तय होते हैं।",
    "err.not_linked": "यह कंप्यूटर किसी डैशबोर्ड से जुड़ा नहीं है।",
    "err.bad_request": "फ़ॉर्म में कुछ ठीक नहीं है। जाँचकर फिर कोशिश करें।",
    "err.generic": "कुछ गड़बड़ हुई (कोड: {code})। फिर से कोशिश करें।",

    "steps.language": "भाषा",
    "steps.welcome": "स्वागत",
    "steps.place": "घर या स्कूल",
    "steps.wifi": "इंटरनेट",
    "steps.name": "कंप्यूटर का नाम",
    "steps.pin": "अभिभावक PIN",
    "steps.privacy": "निजता",
    "steps.link": "डैशबोर्ड से जोड़ें",
    "steps.ready": "तैयार",

    "lang.title": "अपनी भाषा चुनें",
    "lang.note": "आप इसे बाद में बदल सकते हैं।",
    "lang.en.sub": "Continue in English",
    "lang.hi.sub": "हिन्दी में आगे बढ़ें",

    "welcome.title": "Khoj OS में आपका स्वागत है",
    "welcome.body": "Khoj OS पढ़ाई के लिए बना कंप्यूटर है। NCERT की किताबें, खोज और अभ्यास इसी कंप्यूटर पर चलते हैं, इंटरनेट के बिना भी। यह कब और कैसे चलेगा, यह माता-पिता या शिक्षक तय करते हैं।",
    "welcome.p1": "मुफ़्त, कोई विज्ञापन नहीं",
    "welcome.p2": "इंटरनेट के बिना भी चलता है",
    "welcome.p3": "नियम आपका परिवार या स्कूल तय करता है",
    "welcome.time": "सेटअप में लगभग 3 मिनट लगेंगे।",
    "welcome.start": "शुरू करें",

    "place.title": "यह कंप्यूटर कहाँ इस्तेमाल होगा?",
    "place.home": "घर पर",
    "place.home.sub": "मेरे बच्चे या बच्चों के लिए",
    "place.school": "स्कूल में",
    "place.school.sub": "लैब या कक्षा का कंप्यूटर",
    "place.required": "आगे बढ़ने के लिए घर या स्कूल चुनें।",

    "wifi.title": "इंटरनेट और Wi-Fi",
    "wifi.body": "Wi-Fi आप बाद में सेटिंग्स से जोड़ सकते हैं। Khoj OS इंटरनेट के बिना भी चलता है: किताबें, खोज और अभ्यास पहले से इसी कंप्यूटर पर हैं।",
    "wifi.note": "इंटरनेट सिर्फ़ डैशबोर्ड से जोड़ने और अपडेट पाने के लिए चाहिए।",

    "name.title": "इस कंप्यूटर को एक नाम दें",
    "name.body": "इस नाम से आप अपने डैशबोर्ड पर इस कंप्यूटर को पहचान पाएँगे।",
    "name.label": "कंप्यूटर का नाम",
    "name.example.home": "जैसे: आरव का कंप्यूटर",
    "name.example.school": "जैसे: लैब PC 3",
    "name.err.empty": "कृपया एक नाम लिखें।",
    "name.err.long": "नाम 64 अक्षरों से छोटा रखें।",

    "pin.title": "अभिभावक PIN बनाएँ",
    "pin.body": "इस PIN से माता-पिता या शिक्षक इस कंप्यूटर के नियम बदल सकते हैं। इसे बच्चों से छिपाकर रखें।",
    "pin.label1": "नया PIN (4 से 6 अंक)",
    "pin.label2": "वही PIN दोबारा लिखें",
    "pin.err.format": "सिर्फ़ 4 से 6 अंक इस्तेमाल करें।",
    "pin.err.weak": "इस PIN का अंदाज़ा आसानी से लग सकता है। दूसरे अंक चुनें।",
    "pin.err.mismatch": "दोनों PIN अलग हैं। फिर से लिखें।",

    "privacy.title": "आपका बच्चा इस कंप्यूटर का इस्तेमाल करे, उससे पहले",
    "privacy.lead": "माता-पिता या अभिभावक इसे पढ़ें। एक मिनट लगेगा।",
    "privacy.stays": "इस कंप्यूटर पर रखा जाता है",
    "privacy.stays1": "हर दिन का कंप्यूटर समय (35 दिन तक), कंप्यूटर का नाम, नियम और आपका PIN (बदले हुए रूप में)।",
    "privacy.stays2": "वेबसाइटें, खोज, ट्यूटर से पूछे सवाल और फ़ाइलें यहीं रहती हैं। Khoj इन्हें कभी कहीं नहीं भेजता।",
    "privacy.sent": "आपके डैशबोर्ड पर जाता है, सिर्फ़ तब जब आप उसे जोड़ें",
    "privacy.sent1": "सिर्फ़ रोज़ के कुल आँकड़े: हर दिन इस्तेमाल हुए मिनट, और कितनी बार सुरक्षा चेतावनी दिखी या आपके बच्चे ने मदद माँगी।",
    "privacy.sent2": "कंप्यूटर का नाम। कौन-सी वेबसाइटें खुलीं, स्क्रीन, टाइपिंग या सवाल, यह कभी नहीं जाता।",
    "privacy.rights": "आपके अधिकार",
    "privacy.rights1": "आप कभी भी यह डेटा देख, सुधार और मिटा सकते हैं, और अपनी सहमति वापस ले सकते हैं।",
    "privacy.rights2": "इस कंप्यूटर की अभिभावक सेटिंग में (मेरे बच्चे का डेटा मिटाएँ), या अपने डैशबोर्ड पर।",
    "privacy.more": "पूरी सूचना पढ़ें",
    "privacy.more1": "Khoj का कोई कंपनी सर्वर नहीं है। आपका डैशबोर्ड जो चलाता है (आपका परिवार, स्कूल या NGO), वही उसमें रखे डेटा का ज़िम्मेदार है। उनसे उनकी निजता सूचना माँगें।",
    "privacy.more2": "फ़ैमिली फ़िल्टर चालू होने पर (शुरू में यह चालू रहता है), ब्राउज़र जो वेबसाइटें खोलता है, उनके नाम Cloudflare for Families जाँचता है, ताकि वयस्क साइटें रुकें। आप इसे नियमों में बंद कर सकते हैं।",
    "privacy.more3": "खोज सर्च इंजन तक जाती है, जैसे किसी भी कंप्यूटर पर। SafeSearch चालू रहता है।",
    "privacy.more4": "स्कूल के कंप्यूटर पर कई बच्चे एक ही ब्राउज़र इस्तेमाल करते हैं, इसलिए अगला बच्चा उसका इतिहास देख सकता है।",
    "privacy.more5": "डैशबोर्ड रोज़ के कुल आँकड़े उतने दिन रखता है जितने उसे चलाने वाले तय करें (शुरू में 400 दिन), या जब तक आप उन्हें मिटा न दें।",
    "privacy.consent": "मैं इस बच्चे का/की माता-पिता या कानूनी अभिभावक हूँ, या स्कूल के लिए यह कंप्यूटर सेट कर रहा/रही हूँ, और मैं सहमत हूँ।",
    "privacy.consent.err": "सहमति के लिए बॉक्स पर टिक करें, या बच्चे के माता-पिता या अभिभावक से यह कंप्यूटर सेट करवाएँ।",
    "privacy.agree": "मैं सहमत हूँ, आगे बढ़ें",
    "privacy.saving": "सहेजा जा रहा है…",

    "link.title.home": "माता-पिता के डैशबोर्ड से जोड़ें",
    "link.title.school": "अपने स्कूल के डैशबोर्ड से जोड़ें",
    "link.lead": "जोड़ने के बाद आप डैशबोर्ड से तय करते हैं: नए ऐप इंस्टॉल हों या नहीं, कंप्यूटर किन घंटों में चले, कौन-से ऐप चलें और कौन-सी साइटें खुलें।",
    "link.url.label": "डैशबोर्ड का पता",
    "link.url.hint": "यह पता आपका परिवार या स्कूल देगा। यह https:// से शुरू होता है।",
    "link.url.err.empty": "डैशबोर्ड का पता लिखें।",
    "link.url.err.invalid": "यह सही वेब पता नहीं लगता। उदाहरण: https://dashboard.myschool.in",
    "link.url.err.insecure": "पता https:// से शुरू होना चाहिए, ताकि जुड़ाव निजी रहे।",
    "link.tabs": "आप कैसे जोड़ना चाहते हैं?",
    "link.tab.qr": "QR कोड स्कैन करें",
    "link.tab.code": "पेयरिंग कोड लिखें",
    "link.qr.show": "QR कोड दिखाएँ",
    "link.qr.making": "QR कोड बन रहा है…",
    "link.qr.alt": "इस कंप्यूटर को जोड़ने का QR कोड",
    "link.qr.s1": "अपने फ़ोन का कैमरा खोलें।",
    "link.qr.s2": "कैमरा इस कोड की ओर रखें और लिंक खोलें।",
    "link.qr.s3": "अपने डैशबोर्ड में साइन इन करें और इस कंप्यूटर को मंज़ूरी दें।",
    "link.qr.hint": "आपके फ़ोन पर यह कोड दिखना चाहिए:",
    "link.qr.waiting": "फ़ोन पर मंज़ूरी का इंतज़ार है…",
    "link.qr.expires": "यह QR कोड {time} और चलेगा।",
    "link.qr.expired": "इस QR कोड का समय खत्म हो गया।",
    "link.qr.failed": "डैशबोर्ड इस कंप्यूटर को नहीं जोड़ पाया। नया QR कोड बनाकर फिर कोशिश करें।",
    "link.qr.new": "नया QR कोड बनाएँ",
    "link.code.label": "पेयरिंग कोड",
    "link.code.hint": "डैशबोर्ड पर कंप्यूटर वाले हिस्से में कोड बनाएँ। इसमें 8 अक्षर और अंक होते हैं, जैसे ABCD-2345।",
    "link.code.err.format": "कोड में 8 अक्षर और अंक होते हैं, जैसे ABCD-2345।",
    "link.code.submit": "यह कंप्यूटर जोड़ें",
    "link.code.linking": "जोड़ा जा रहा है…",
    "link.done": "{host} से जुड़ गया",
    "link.skip": "अभी छोड़ें",
    "link.skipNote": "आप बाद में अभिभावक सेटिंग्स से जोड़ सकते हैं।",

    "ready.title": "सब तैयार है",
    "ready.lead.linked": "“{name}” {host} से जुड़ गया है। नियम आपके डैशबोर्ड से आते हैं। अभी ये नियम लागू हैं:",
    "ready.lead.local": "“{name}” सेट हो गया है। अभी ये नियम लागू हैं। अभिभावक PIN से इन्हें बदल सकते हैं:",
    "ready.start": "Khoj चलाना शुरू करें",
    "ready.already.title": "यह कंप्यूटर पहले से सेट है",
    "ready.already.body": "नियम अभिभावक सेटिंग्स में PIN से बदले जा सकते हैं।",
    "ready.guardian": "अभिभावक सेटिंग्स",

    "rule.hours": "कब चल सकता है",
    "rule.limit": "रोज़ का समय",
    "rule.installs": "नए ऐप",
    "rule.apps": "चलने वाले ऐप",
    "rule.sites": "वेबसाइटें",
    "rule.exam": "परीक्षा मोड",
    "rule.noLimit": "रोज़ की कोई सीमा नहीं",
    "rule.noHours": "कोई समय तय नहीं",
    "rule.installs.no": "इंस्टॉल नहीं हो सकते",
    "rule.installs.yes": "इंस्टॉल हो सकते हैं",
    "rule.safe": "SafeSearch चालू",
    "rule.safeOff": "SafeSearch बंद",
    "rule.blockedN": "{n, plural, one {# साइट बंद} other {# साइटें बंद}}",
    "rule.on": "चालू",
    "rule.off": "बंद",
    "rule.hm": "{h} घंटे {m} मिनट",
    "rule.h": "{h, plural, one {# घंटा} other {# घंटे}}",
    "rule.m": "{m} मिनट",
    "rule.range": "{days}, {from} से {to} तक",

    "days.everyday": "हर दिन",
    "days.weekdays": "सोम से शुक्र",
    "days.weekend": "शनि और रवि",
    "day.mon": "सोम", "day.tue": "मंगल", "day.wed": "बुध", "day.thu": "गुरु", "day.fri": "शुक्र", "day.sat": "शनि", "day.sun": "रवि",
    "dayl.mon": "सोमवार", "dayl.tue": "मंगलवार", "dayl.wed": "बुधवार", "dayl.thu": "गुरुवार", "dayl.fri": "शुक्रवार", "dayl.sat": "शनिवार", "dayl.sun": "रविवार",

    "app.khoj-browser": "Khoj ब्राउज़र",
    "app.khoj-books": "किताबें",
    "app.khoj-tutor": "पूछें (ट्यूटर)",
    "app.khoj-coding": "कोडिंग",

    "time.am": "सुबह {t}",
    "time.pm": "{t} PM",
    "time.morning": "सुबह {t}",
    "time.afternoon": "दोपहर {t}",
    "time.evening": "शाम {t}",
    "time.night": "रात {t}",
    "time.lateNight": "रात {t}",

    "g.title": "अभिभावक सेटिंग्स",
    "g.lock.title": "अभिभावक PIN डालें",
    "g.lock.body": "इसे सिर्फ़ माता-पिता या शिक्षक खोलें।",
    "g.lock.label": "अभिभावक PIN",
    "g.lock.submit": "खोलें",
    "g.lock.checking": "जाँच हो रही है…",
    "g.lock.again": "लॉक करें",
    "g.lock.auto": "5 मिनट तक इस्तेमाल न होने पर फिर से लॉक हो गया।",
    "g.link.title": "डैशबोर्ड",
    "g.link.linked": "{host} से जुड़ा है। नियम डैशबोर्ड पर तय होते हैं।",
    "g.link.unlinked": "किसी डैशबोर्ड से नहीं जुड़ा। नियम आप यहीं, इस कंप्यूटर पर तय करते हैं।",
    "g.link.start": "डैशबोर्ड से जोड़ें",
    "g.link.unlink": "इस कंप्यूटर का जुड़ाव हटाएँ",
    "g.link.confirmTitle": "इस कंप्यूटर का जुड़ाव हटाएँ?",
    "g.link.confirmBody": "डैशबोर्ड इस कंप्यूटर को संभालना बंद कर देगा और इसके बारे में रखा डेटा मिटा देगा। फिर आप नियम यहाँ तय कर सकते हैं।",
    "g.link.unlinked.done": "यह कंप्यूटर अब किसी डैशबोर्ड से नहीं जुड़ा है।",
    "g.link.linked.done": "जुड़ गया। अब नियम डैशबोर्ड से आएँगे।",
    "g.data.title": "आपके बच्चे का डेटा",
    "g.data.body": "यह कंप्यूटर हर दिन का कंप्यूटर समय (35 दिन तक), अपना नाम और नियम रखता है। जुड़ा हो, तो डैशबोर्ड को सिर्फ़ रोज़ के कुल आँकड़े मिलते हैं।",
    "g.data.consent": "आपने {date} को निजता सूचना पर सहमति दी।",
    "g.data.noConsent": "इस कंप्यूटर पर कोई सहमति दर्ज नहीं है।",
    "g.data.erase": "मेरे बच्चे का डेटा मिटाएँ",
    "g.data.confirmTitle": "अपने बच्चे का डेटा मिटाएँ?",
    "g.data.confirmBody": "इससे इस कंप्यूटर पर रोज़ का कंप्यूटर समय और सहमति का रिकॉर्ड मिट जाएगा, इसका नाम बदल जाएगा और यह डैशबोर्ड से अलग हो जाएगा। डैशबोर्ड से भी अपनी कॉपी मिटाने को कहा जाएगा। यह वापस नहीं हो सकता। PIN और नियम बने रहेंगे।",
    "g.data.erasing": "मिटाया जा रहा है…",
    "g.data.erased": "इस कंप्यूटर पर आपके बच्चे का डेटा मिट गया, और डैशबोर्ड से उसकी कॉपी मिटाने को कहा गया।",
    "g.data.erasedLocal": "इस कंप्यूटर पर आपके बच्चे का डेटा मिट गया।",
    "g.exam.title": "परीक्षा मोड",
    "g.exam.body": "परीक्षा मोड में टेस्ट के दौरान ‘पूछें’ ट्यूटर और दूसरी मदद बंद रहती है।",
    "g.exam.on": "परीक्षा मोड चालू करें",
    "g.exam.off": "परीक्षा मोड बंद करें",
    "g.exam.isOn": "परीक्षा मोड चालू है।",
    "g.exam.isOff": "परीक्षा मोड बंद है।",
    "g.exam.linked": "यह कंप्यूटर डैशबोर्ड से जुड़ा है, इसलिए परीक्षा मोड डैशबोर्ड पर तय होता है।",
    "g.rules.title": "इस कंप्यूटर के नियम",
    "g.rules.linkedTitle": "डैशबोर्ड से आए नियम",
    "g.hours.title": "यह कंप्यूटर कब चल सकता है",
    "g.hours.from": "से",
    "g.hours.to": "तक",
    "g.hours.days": "दिन",
    "g.hours.add": "और समय जोड़ें",
    "g.hours.remove": "यह समय हटाएँ",
    "g.hours.err.days": "कम से कम एक दिन चुनें।",
    "g.hours.err.order": "खत्म होने का समय शुरू होने के समय के बाद होना चाहिए।",
    "g.limit.title": "रोज़ का समय",
    "g.limit.none": "रोज़ की कोई सीमा नहीं",
    "g.installs.label": "नए ऐप इंस्टॉल करने दें",
    "g.apps.title": "चलने वाले ऐप",
    "g.apps.always": "हमेशा चालू",
    "g.sites.title": "वेबसाइटें",
    "g.sites.safe": "SafeSearch चालू रखें",
    "g.sites.label": "ये वेबसाइटें बंद करें, हर लाइन में एक",
    "g.sites.hint": "जैसे: games.example.com",
    "g.sites.err": "यह वेबसाइट का नाम नहीं है: {site}",
    "g.save": "नियम सहेजें",
    "g.saving": "सहेजा जा रहा है…",
    "g.saved": "नियम सहेज दिए गए।",

    "b.title": "कंप्यूटर का समय पूरा हुआ",
    "b.next": "आप इसे फिर से {when} चला सकते हैं।",
    "b.none": "अभिभावक और समय दे सकते हैं।",
    "b.today": "आज {time} बजे",
    "b.tomorrow": "कल {time} बजे",
    "b.weekday": "{day} को {time} बजे",
    "b.date": "{date} को {time} बजे",
    "b.rest": "अब आँखों को आराम दें, बाहर खेलें या कोई किताब पढ़ें।",
    "b.grace": "यह कंप्यूटर इतनी देर में बंद होगा",
    "b.graceIn": "यह कंप्यूटर {time} में बंद हो जाएगा",
    "b.graceNote": "जो कर रहे हैं, उसे पूरा कर लें।",
    "b.off": "अभी बंद हो रहा है…",
    "b.extend": "अभिभावक: 30 मिनट और दें",
    "b.dialog.title": "30 मिनट और दें",
    "b.dialog.body": "आज 30 मिनट और देने के लिए अभिभावक PIN डालें।",
    "b.dialog.submit": "30 मिनट जोड़ें",
    "b.added": "30 मिनट जोड़ दिए गए। होम खुल रहा है…",
    "b.ask": "और समय माँगें",
    "b.ask.q": "कितना और समय?",
    "b.ask.15": "15 मिनट",
    "b.ask.30": "30 मिनट",
    "b.ask.60": "1 घंटा",
    "b.ask.waiting": "{minutes} मिनट और माँगे। अभिभावक के जवाब का इंतज़ार है।",
    "b.ask.offline": "माँग लिया। कंप्यूटर ऑनलाइन होने पर यह अभिभावक तक पहुँचेगा।",
    "b.ask.inPerson": "यहाँ किसी बड़े से कहें। वे PIN से समय बढ़ा सकते हैं।",
    "b.ask.approved": "अभिभावक ने हाँ कहा। होम खुल रहा है…",
    "b.ask.denied": "अभिभावक ने इस बार मना किया।",
    "b.ask.expired": "कोई जवाब नहीं आया। आप फिर से माँग सकते हैं।",
    "b.ask.tooMany": "आपने कई बार माँगा है। फिर से माँगने से पहले थोड़ा रुकें।",
    "b.ask.failed": "भेजा नहीं जा सका। एक मिनट बाद फिर कोशिश करें।"
  }
};

// Language state lives in the shared design system (/shared/khoj-os.js), so
// the system bar's language button and these screens always agree.
K.addStrings(STRINGS);

export function getLang() { return K.getLang(); }

export function initialLang(stateLang) {
  let saved = null;
  try { saved = localStorage.getItem("khoj.lang"); } catch (_) { /* storage off */ }
  if (saved === "en" || saved === "hi") return saved;
  if (stateLang === "en" || stateLang === "hi") return stateLang;
  return "en";
}

export function setLang(lang) {
  const l = lang === "hi" ? "hi" : "en";
  if (l !== K.getLang() || document.documentElement.lang !== l) K.setLang(l);
  document.documentElement.lang = l;
  applyI18n();
}

// Called when the language changes anywhere (system bar, another screen).
export function onLangChange(fn) { return K.onLang(fn); }

export function t(key, vars) {
  const lang = K.getLang();
  let s = STRINGS[lang] && STRINGS[lang][key];
  if (s === undefined) s = STRINGS.en[key];
  if (s === undefined) return K.t(key, vars || {});
  // ICU MessageFormat (docs/i18n.md): {x}, plurals, selects. Digits stay Latin.
  return format(s, vars || {}, STRINGS[lang] && STRINGS[lang][key] !== undefined ? lang : "en");
}

// data-i18n="key" sets textContent; data-i18n-attr="attr:key,attr2:key2" sets attributes.
export function applyI18n(root = document) {
  root.querySelectorAll("[data-i18n]").forEach((el) => { el.textContent = t(el.dataset.i18n); });
  root.querySelectorAll("[data-i18n-attr]").forEach((el) => {
    el.dataset.i18nAttr.split(/[;,]/).forEach((pair) => {
      const [attr, key] = pair.split(":");
      if (attr && key) el.setAttribute(attr.trim(), t(key.trim()));
    });
  });
}

export function mmss(totalSeconds) {
  const s = Math.max(0, Math.ceil(totalSeconds));
  const m = Math.floor(s / 60);
  return t("common.minSec", { m, ss: String(s % 60).padStart(2, "0") });
}

// "06:00" -> "6:00 AM" / "सुबह 6:00" (time.morning, time.afternoon, time.evening, time.night, time.lateNight)
export function clock(hhmm) {
  const [h, m] = hhmm.split(":").map(Number);
  const h12 = ((h + 11) % 12) + 1;
  const tt = `${h12}:${String(m).padStart(2, "0")}`;
  // One key per part of the day, so each language words it its own way ("सुबह 6:00", "6:00 AM").
  const part = h < 4 ? "lateNight" : h < 12 ? "morning" : h < 16 ? "afternoon" : h < 20 ? "evening" : "night";
  return t("time." + part, { t: tt });
}

export const DAY_KEYS = ["mon", "tue", "wed", "thu", "fri", "sat", "sun"];

export function daysLabel(days) {
  const set = new Set(days);
  if (DAY_KEYS.every((d) => set.has(d))) return t("days.everyday");
  if (set.size === 5 && ["mon", "tue", "wed", "thu", "fri"].every((d) => set.has(d))) return t("days.weekdays");
  if (set.size === 2 && set.has("sat") && set.has("sun")) return t("days.weekend");
  return DAY_KEYS.filter((d) => set.has(d)).map((d) => t("day." + d)).join(", ");
}

export function minutesLabel(n) {
  if (n === null || n === undefined) return t("rule.noLimit");
  const h = Math.floor(n / 60), m = n % 60;
  if (h === 0) return t("rule.m", { m });
  if (m === 0) return t("rule.h", { h });
  return t("rule.hm", { h, m });
}
