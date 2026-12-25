# Bengali (bn) glossary

Translator's reference for every Bengali catalog in Khoj OS. Use these words everywhere, so that one idea has one
name in setup, the shell, Books, the dashboard and the apps. When a new word is needed, add it here first.

## Register

- Everyday standard Bengali (চলিত ভাষা) as written in West Bengal Board (WBBSE) textbooks and on phones. Not সাধু
  ভাষা (`করিতেছে`, `হইবে`), and not Bangladesh usage where West Bengal differs (`পানি` → `জল`, `দাওয়াত` → `নিমন্ত্রণ`).
- Where an English loanword is what people actually say (`কম্পিউটার`, `ড্যাশবোর্ড`, `অ্যাপ`, `সেভ`, `ব্যাটারি`), use it.
  Where a Bengali word is taught in school and used at home (`বই`, `অধ্যায়`, `শ্রেণি`, `নিয়ম`), use the Bengali
  word. Avoid coined Sanskrit words nobody says (`সংগণক` for computer, `প্রমাণপত্র` for certificate in UI text).
- Spelling follows the Paschimbanga Bangla Akademi rules that WBBSE books use: `শ্রেণি` (not `শ্রেণী`), `সরকারি`,
  `দেরি`, `বাড়ি`, `তৈরি`, `জিনিস`.
- **Adults** (setup, guardian, dashboard, anything a parent reads) are addressed with `আপনি` and polite imperatives:
  `দেখে নিয়ে আবার চেষ্টা করুন`. **Children** (time over, blocked page, Books, typing lessons, the tutor) are addressed
  with `তুমি`, as WBBSE textbooks address students: `যা করছ, শেষ করে নাও`. Never use `তুই`.
  This is a deliberate exception: the other languages use their polite plural on child screens (as Hindi uses
  `आप`), but in Bengali `আপনি` to a child sounds cold, and `তুমি` is the warm, respectful school register (review U4).
- Buttons are short polite imperatives (`সেভ করুন`, `বাতিল করুন`, `এগিয়ে যান`) on adult screens. On child screens a
  noun or `-ও` form (`শুরু করো`, `আবার চেষ্টা করো`).
- Numbers stay in Latin digits (0-9), as the catalog format requires by default. Bengali digits (০-৯) are not used.
  Unit words follow the number: `5 মিনিট`, `3 ঘণ্টা`. Counters: `4টি সংখ্যা`, `{n}টি সাইট` (the `টি` attaches
  directly to the number).
- Keep every placeholder (`{n}`, `{time}`, `{host}`, ...) and every helpline number exactly as in English, and
  translate only the words around them. Bengali case endings join the placeholder with a hyphen: `{host}-এর সঙ্গে`,
  `{date} তারিখে`. Where an ending after a placeholder reads badly (a time like `7:00 PM`), rephrase so the
  placeholder stands alone: "You can use it again {when}" = `তুমি {when} থেকে আবার ব্যবহার করতে পারবে`.
- Bengali plurals: CLDR `one` covers 0 and 1. Most messages need only `other`, because Bengali nouns do not change
  after a number (`1টি বই`, `5টি বই`).
- Gender: Bengali verbs and pronouns (`সে`, `তিনি`) do not mark gender, so most `select` messages can use one form in
  every branch.
- Keep the length close to the English. Bengali conjuncts are tall; if a button wraps, use the shorter synonym below.

## Product and brand

| English | Bengali | Notes |
|---|---|---|
| Khoj OS, Khoj | Khoj OS, Khoj | Never translated or transliterated. `Khoj OS-এ স্বাগত`. |
| Books (app) | বই | |
| Ask (tutor) | প্রশ্ন করো (টিউটর) | The app name in a menu: `প্রশ্ন করো`. |
| tutor | টিউটর | In running text: `প্রশ্ন করো টিউটর`. `গৃহশিক্ষক` sounds like a person. |
| Coding (app) | কোডিং | |
| Khoj browser | Khoj ব্রাউজার | |
| Life skills | জীবনের দক্ষতা | |
| Parent corner | বাবা-মায়ের কর্নার | Plain word for parents (বাবা-মা), as hi माता-पिता का कोना; কর্নার is the everyday loanword (as in কিডস কর্নার); কোণ reads as a geometric corner. |
| resume | বায়োডেটা | What job seekers in West Bengal call it; রেজ্যুমে is office English. |
| government scheme | সরকারি প্রকল্প | As in কন্যাশ্রী প্রকল্প. |
| turn (taking turns) | পালা | "{name}-এর পালা". |
| grown-up (child screens) | বড় মানুষ / তোমার বড়রা | "a grown-up you trust" = `বিশ্বাস করো এমন কোনো বড় মানুষ`. |
| scam | ঠকানো, প্রতারণা | Child screens: ঠকানো; adult screens: প্রতারণা. |
| never in trouble for telling | বললে কেউ তোমাকে বকবে না | Means not blamed or scolded (review round 6, W1). Never বিপদে পড়বে না (danger). |
| time-left ring | বৃত্ত | Never আংটি (a finger ring; round 6, B7). |
| Files, "your bag" | ফাইল, তোমার ব্যাগ | The tour calls Files the child's bag (ব্যাগ). The app label stays ফাইল, as in the installer. |
| lab mode | ল্যাব মোড | Teacher screens: আপনি. Teacher cards: শিক্ষকের কার্ড; the "Say:" lines inside them are what the teacher tells the child, so they use তুমি. |
| Real-life tasks (tour) | রোজকার কাজ | The tour's name for the job. The app itself is জীবনের দক্ষতা. |
| My Documents | আমার ফাইল | `নথি` is official-sounding. |
| Typing and office skills | টাইপিং আর অফিসের কাজ | |
| dashboard | ড্যাশবোর্ড | |
| NCERT, SCERT, WBBSE | NCERT, SCERT, WBBSE | |

## People

| English | Bengali | Notes |
|---|---|---|
| guardian | অভিভাবক | "Guardian PIN" = `অভিভাবকের PIN`. "Guardian settings" = `অভিভাবক সেটিংস`. |
| parent | বাবা-মা | `মা-বাবা` is equally fine; use `বাবা-মা` everywhere. `পিতামাতা` is too formal. |
| parent or guardian | বাবা-মা বা অভিভাবক | |
| teacher | শিক্ষক | Not gendered in UI text (`শিক্ষিকা` only for a named woman). |
| student | ছাত্রছাত্রী | Singular in running text: `পড়ুয়া` or `ছাত্র/ছাত্রী`; prefer `ছাত্রছাত্রী`. |
| child, children | শিশু, ছোটরা | Legal text (consent): `শিশু`. Friendly text: `ছোটরা`, `ছেলেমেয়ে`. |
| your child | আপনার সন্তান | |
| family | পরিবার | |
| school | স্কুল | `বিদ্যালয়` only in formal names. |
| NGO | NGO | Known as is; `স্বেচ্ছাসেবী সংস্থা` if explained. |

## Computer and system

| English | Bengali | Notes |
|---|---|---|
| computer | কম্পিউটার | |
| this computer | এই কম্পিউটার | |
| internet | ইন্টারনেট | "Internet connection" = `ইন্টারনেট সংযোগ`. |
| Wi-Fi | ওয়াই-ফাই | Latin `Wi-Fi` in tight labels. |
| website, site | ওয়েবসাইট, সাইট | |
| web address | ওয়েব ঠিকানা | |
| browser | ব্রাউজার | |
| app | অ্যাপ | Plural `অ্যাপ` (no `-গুলো` needed after a number). |
| install | ইনস্টল করা | "Can be installed" = `ইনস্টল করা যাবে`. |
| update | আপডেট | |
| download | ডাউনলোড | |
| settings | সেটিংস | |
| setup (first run) | সেট করা | "Setup takes 3 minutes" = `সেট করতে মোটামুটি 3 মিনিট লাগে`. |
| screen | স্ক্রিন | `পর্দা` is fine in child text. |
| home (start page) | হোম | "Go to home" = `হোমে যান`. |
| file | ফাইল | |
| folder | ফোল্ডার | |
| password | পাসওয়ার্ড | |
| PIN | PIN | |
| code | কোড | "Pairing code" = `জোড়ার কোড`. |
| QR code | QR কোড | |
| link (verb, to a dashboard) | যুক্ত করা | "Link this computer" = `এই কম্পিউটার যুক্ত করুন`. |
| linked | যুক্ত | "Linked to {host}" = `{host}-এর সঙ্গে যুক্ত`. |
| unlink | সংযোগ ছিন্ন করা | |
| link (a web link) | লিংক | |
| sign in / sign out | সাইন ইন / সাইন আউট | |
| lock / unlock | বন্ধ করা / খোলা | On the PIN screen: `খুলুন`, `বন্ধ করুন`. Screen lock: `লক`. |
| turn on / turn off | চালু করা / বন্ধ করা | |
| on / off (state) | চালু / বন্ধ | |
| shut down | বন্ধ করা | "Turning off now…" = `এখন বন্ধ হচ্ছে…`. |
| restart | আবার চালু করা | |
| battery | ব্যাটারি | "Charging" = `চার্জ হচ্ছে`. |
| volume | আওয়াজ | Slider label; `ভলিউম` is also understood. |
| brightness | উজ্জ্বলতা | |
| notification | বার্তা | `নোটিফিকেশন` is long. |
| keyboard | কিবোর্ড | |
| typing | টাইপিং | |
| language | ভাষা | |
| search | খোঁজা | Button `খুঁজুন` (adult), `খোঁজো` (child). |
| SafeSearch | SafeSearch | Feature name; explain once as `নিরাপদ খোঁজা`. |
| family filter | পারিবারিক ফিল্টার | |
| block / blocked | আটকানো / আটকানো আছে | |
| allow / allowed | অনুমতি দেওয়া / অনুমতি আছে | |
| device | ডিভাইস | |
| privacy | গোপনীয়তা | |
| privacy notice | গোপনীয়তা বিজ্ঞপ্তি | |
| consent | সম্মতি | "I agree" (legal tick) = `আমি সম্মতি দিচ্ছি`; `রাজি` is too casual for consent. |
| data, information | তথ্য | |
| delete | মুছে ফেলা | "Deleting…" = `মোছা হচ্ছে…`. |
| save | সেভ করা | "Saving…" = `সেভ হচ্ছে…`. `সংরক্ষণ` is formal. |
| error, something went wrong | কিছু একটা সমস্যা হয়েছে | |
| loading | লোড হচ্ছে… | |
| offline / without the internet | ইন্টারনেট ছাড়া | Avoid `অফলাইন` in child text. |
| safety warning | নিরাপত্তার সতর্কবার্তা | |
| helpline | হেল্পলাইন | Numbers unchanged: "Call 1098" = `1098 নম্বরে ফোন করুন`. |

## Time and rules

| English | Bengali | Notes |
|---|---|---|
| rule, rules | নিয়ম | |
| computer time | কম্পিউটারের সময় | "Computer time is over" = `কম্পিউটারের সময় শেষ`. |
| screen time | স্ক্রিনের সময় | |
| time each day | রোজ কতক্ষণ | |
| daily limit | রোজের সীমা | |
| hours (allowed hours) | সময় | "When it can be used" = `কখন ব্যবহার করা যাবে`. |
| time is over | সময় শেষ | |
| break | বিরতি | |
| minute(s), hour(s) | মিনিট, ঘণ্টা | `{m} মিনিট`, `{h} ঘণ্টা`. |
| today, tomorrow | আজ, আগামীকাল | Not `কাল` alone: it also means yesterday. |
| AM / PM | সকাল / PM | The catalog has one AM key and one PM key. `{t} AM` = `সকাল {t}`; `{t} PM` stays `{t} PM`, because Bengali splits PM into `দুপুর`, `বিকেল`, `সন্ধ্যা` and `রাত`, and a single word would be wrong for most of the day. Same choice as Hindi. |
| Mon ... Sun | সোম, মঙ্গল, বুধ, বৃহস্পতি, শুক্র, শনি, রবি | Long: `সোমবার` ... `রবিবার`. Short Thursday: `বৃহঃ`. |
| every day, weekdays, weekend | রোজ, সোম থেকে শুক্র, শনি আর রবি | |
| exam mode | পরীক্ষা মোড | |
| exam, test | পরীক্ষা | |
| Quiet hours | চুপ থাকার সময় | Dashboard notifications. |
| Routine | রুটিন | Everyday loanword. |

## School and Books

| English | Bengali | Notes |
|---|---|---|
| book | বই | |
| textbook | পাঠ্যবই | |
| class (Class 6) | শ্রেণি | `ষষ্ঠ শ্রেণি` in titles; `শ্রেণি 6` in compact labels. |
| subject | বিষয় | |
| chapter | অধ্যায় | |
| lesson | পাঠ | |
| page | পৃষ্ঠা | |
| question | প্রশ্ন | |
| answer | উত্তর | |
| practice | অনুশীলন | |
| exercise | অনুশীলনী | The exercise section at a chapter's end, as in WBBSE books. |
| marks, score | নম্বর | |
| read aloud | পড়ে শোনাও | Button. "Stop reading" = `থামাও`. |
| science, maths, social science | বিজ্ঞান, গণিত, সমাজবিজ্ঞান | WBBSE: `পরিবেশ`, `ভৌতবিজ্ঞান`, `জীবনবিজ্ঞান`, `ইতিহাস`, `ভূগোল` for its own book titles. |
| English, Hindi, Bengali | ইংরেজি, হিন্দি, বাংলা | |
| meaning | মানে | `অর্থ` in a dictionary heading. |
| example | উদাহরণ | "For example:" = `যেমন:`. |
| certificate | সার্টিফিকেট | |
| Enrol (a computer in a school) | স্কুলে যুক্ত করা | Enrolment code = এনরোলমেন্ট কোড. |
| School key | স্কুলের চাবি | |
| Lab in-charge | ল্যাবের দায়িত্বে থাকা মানুষ | |
| Guest | অতিথি | |
| Report (weekly, dashboard) | হিসাব | Matches সাপ্তাহিক হিসাব. |

## Common buttons

| English | Adult screens | Child screens |
|---|---|---|
| Continue | এগিয়ে যান | এগিয়ে চলো |
| Back | পিছনে | পিছনে |
| Next | পরের | পরের |
| Cancel | বাতিল করুন | বাতিল |
| OK | ঠিক আছে | ঠিক আছে |
| Yes / No | হ্যাঁ / না | হ্যাঁ / না |
| Try again | আবার চেষ্টা করুন | আবার চেষ্টা করো |
| Done | হয়ে গেছে | হয়ে গেছে |
| Close | বন্ধ করুন | বন্ধ করো |
| Skip for now | এখন থাক | এখন থাক |
| Show / Hide | দেখান / লুকান | দেখাও / লুকাও |
| Open | খুলুন | খোলো |
| Help | সাহায্য | সাহায্য |
| Save | সেভ করুন | সেভ করো |
| Delete | মুছে ফেলুন | মুছে ফেলো |

## Typing and read-aloud (for lang/)

These are recommendations for `lang/`, which owns the input methods and voices. Coordination goes through
`docs/contracts.md` ("Indian languages"); nothing here changes the image by itself.

- **Phonetic typing (GoVarnam):** Debian trixie's `varnam-schemes` (1.8.0-4) builds only `-hi`, `-ml` and `-ta`;
  there is **no Bengali package**. Upstream `varnamproject/schemes` release `v1.8.0` (2022-02-09, **MPL-2.0**, the
  same source as `varnam-schemes-hi`) has `bn.zip`: 3,443,136 bytes, sha256
  `ebeb7383b4e06bf54080643cea19ed2a5e5f76653cf3211aac53c1b87b12939e`, holding `bn/bn.vst` (12.6 MB, scheme plus
  a word list). `lang/` can pin and install it into GoVarnam's scheme directory the way the Debian package installs
  `hi.vst`. Type `ami`, then Space, to get আমি.
- **InScript:** XKB `in(ben_inscript)`, "Bangla (India, Baishakhi InScript)", in `xkb-data` (Fcitx5
  `keyboard-in-ben_inscript`). It follows the government InScript standard taught in West Bengal computer classes.
  Its number row types Bengali digits (০-৯), and XKB has no Bengali InScript with Latin digits; tell `skills-typing`
  so lessons accept both, or ask `lang/` for an Fcitx5 override of the number row.
- **Other layouts:** `in(ben_probhat)` (Probhat) is widely used in West Bengal offices and by Linux users; worth
  offering as a third method. Avro-style phonetic typing is covered by GoVarnam.
- **Voice (Piper):** `bn_BD-google-medium` in `rhasspy/piper-voices` at the revision `lang/voices.tsv` already pins
  (`6f75de497640247e030d7607ac2a5fe335b6f8e9`), path `bn/bn_BD/google/medium`. It is the only Bengali Piper voice.
  - **Licence:** trained on Google's crowdsourced Bengali TTS data, OpenSLR 37, **CC BY-SA 4.0** (attribution,
    share-alike; commercial use allowed), plus CMU Indic (CMU licence: free use with notice kept). Attribution:
    "Crowdsourced high-quality Bangladeshi and Indian Bengali multi-speaker speech data set, Google, OpenSLR 37,
    CC BY-SA 4.0" and "CMU Indic speech databases, Carnegie Mellon University, CMU licence".
  - **Accent:** the voice is labelled `bn_BD` and mixes Bangladeshi and Indian speakers (16 speaker ids, one of them
    `rm` from CMU Indic). `lang/` should listen and pin one speaker id whose accent sounds West Bengali, and record
    it in `voices.tsv`.
  - Needs Piper 1.5 or later; espeak-ng phonemes, voice `bn`; 22,050 Hz. onnx sha256
    `825dd8c2315957e0287a14b9744eca1852a688bc369ae33cf8d005b28d9e4ab1` (76,782,515 bytes), json sha256
    `d33f871f293f8351498884ee61b23eba39daf92e760e997d7532d819258788fb`. Suggested `voices.tsv` licence column:
    `CC-BY-SA-4.0`, `default=yes`.
- **AI4Bharat:** Indic-TTS (FastPitch + HiFi-GAN, code MIT) has Bengali, but its checkpoints are trained on IIT Madras
  Indic TTS data (its own EULA) and need PyTorch and Coqui TTS: a second runtime, too heavy for the computers Khoj
  targets. Indic Parler-TTS (Apache-2.0) speaks Bengali but has 0.9 billion parameters: far too slow on a low-end
  CPU. Neither is recommended. AI4Bharat IndicVoices-R (CC BY 4.0) is a good source to train an Indian-accent Bengali
  Piper voice later.
- **Fallback:** eSpeak NG has Bengali (`bn`), already inside the piper-tts wheel and in Debian `espeak-ng`
  (GPL-3.0-or-later). Robotic but always available.
- **Fonts:** Noto Sans Bengali and Noto Serif Bengali are in `fonts-noto-core`, already installed.
- **Locale:** `bn_IN.UTF-8`.
