# Kannada (kn) glossary

Translator's reference for every Kannada catalog in Khoj OS. Use these words everywhere, so that one idea has one
name in setup, the shell, Books, the dashboard and the apps. When a new word is needed, add it here first.

## Register

- Everyday standard Kannada, the kind used in Karnataka state-board (KSEEB) textbooks and on phones. Not old or
  literary Kannada, and not heavy Sanskrit coinages nobody says (`ಗಣಕಯಂತ್ರ` for computer, `ಮಿಂಚಂಚೆ` for email in UI
  text).
- Where an English loanword is what people actually say (`ಕಂಪ್ಯೂಟರ್`, `ಡ್ಯಾಶ್‌ಬೋರ್ಡ್`, `ಆ್ಯಪ್`, `ಬ್ಯಾಟರಿ`, `ಆನ್`/`ಆಫ್`),
  use it. Where a Kannada word is taught in school and used at home (`ಪುಸ್ತಕ`, `ಅಧ್ಯಾಯ`, `ತರಗತಿ`, `ನಿಯಮ`, `ಉಳಿಸಿ`),
  use the Kannada word.
- Write loanwords with ZWNJ where Kannada phone keyboards do (`ಡ್ಯಾಶ್‌ಬೋರ್ಡ್`, `ಸೆಟ್ಟಿಂಗ್‌ಗಳು`, `ಇನ್‌ಸ್ಟಾಲ್`), so the
  halant shows and no unwanted conjunct forms. Write `ಆ್ಯ` for the English "a" in "app", "dashboard": `ಆ್ಯಪ್`.
- Address everyone, adults and children, with the respectful `ನೀವು` and polite imperatives in `-ಇ`/`-ಿರಿ`:
  `ಪರಿಶೀಲಿಸಿ ಮತ್ತೆ ಪ್ರಯತ್ನಿಸಿ`, `ಬರೆಯಿರಿ`. KSEEB textbooks address students this way too. Never use `ನೀನು` in UI
  text. Child screens (time over, Books, typing) use short, warm sentences with the same form.
- Buttons are short imperatives (`ಉಳಿಸಿ`, `ರದ್ದುಮಾಡಿ`, `ಮುಂದುವರಿಸಿ`), as Kannada phone interfaces do.
- Numbers stay in Latin digits (0-9), as the catalog format requires by default. Kannada digits (೦-೯) are not used.
- Keep every placeholder (`{n}`, `{time}`, `{host}`, ...) and every helpline number exactly as in English, and
  translate only the words around them. A case ending after a placeholder is written as a separate word, the way
  Kannada writes endings after digits and Latin names: `{host} ಗೆ`, `{date} ರಂದು`, `{time} ಕ್ಕೆ`, `https:// ನಿಂದ`.
- Kannada plurals: CLDR `one` covers 0 and 1. Nouns usually take the plural after numbers above one (`1 ಸೈಟ್`,
  `{n} ಸೈಟ್‌ಗಳು`), so `plural` messages need `one` and `other` where English has them. Time units stay singular
  after a number: `5 ನಿಮಿಷ`, `3 ಗಂಟೆ`.
- Gender: Kannada past and future verbs mark gender in the third person (`ಅವನು ಹೋದನು`, `ಅವಳು ಹೋದಳು`). Use the
  `select` branches for them, and the respectful plural (`ಅವರು ಹೋದರು`) for `other`.
- Kannada words are long. If a button would wrap, use the shorter synonym given below.

## Product and brand

| English | Kannada | Notes |
|---|---|---|
| Khoj OS, Khoj | Khoj OS, Khoj | Never translated or transliterated. `Khoj OS ಗೆ ಸ್ವಾಗತ`. |
| Books (app) | ಪುಸ್ತಕಗಳು | |
| Ask (tutor) | ಕೇಳಿ (ಟ್ಯೂಟರ್) | The app name in a menu: `ಕೇಳಿ`. In running text: `'ಕೇಳಿ' ಟ್ಯೂಟರ್`. |
| tutor | ಟ್ಯೂಟರ್ | `ಬೋಧಕ` is understood but bookish. |
| Coding (app) | ಕೋಡಿಂಗ್ | |
| Khoj browser | Khoj ಬ್ರೌಸರ್ | |
| Life skills | ಜೀವನ ಕೌಶಲ್ಯಗಳು | |
| Parent corner | ಪೋಷಕರ ವಿಭಾಗ | "Section" reads naturally; ಮೂಲೆ is a literal corner. |
| resume | ಬಯೋಡೇಟಾ | The everyday word for a job resume. |
| government scheme | ಸರ್ಕಾರಿ ಯೋಜನೆ | |
| turn (taking turns) | ಸರದಿ | "{name} ಅವರ ಸರದಿ". |
| grown-up | ದೊಡ್ಡವರು | "a grown-up you trust" = `ನೀವು ನಂಬುವ ದೊಡ್ಡವರು`. |
| scam | ಮೋಸ | |
| upset (by something seen) | ಗಾಬರಿ ಅಥವಾ ಕಸಿವಿಸಿ | Round 4. |
| feeling low | ದುಃಖ | Tele-MANAS wording, round 4. |
| never in trouble for telling | ಹೇಳಿದ್ದಕ್ಕಾಗಿ ನಿಮ್ಮನ್ನು ಯಾರೂ ಬೈಯುವುದಿಲ್ಲ | Not blamed or scolded (round 6, W1); not ತೊಂದರೆ (difficulty). |
| time-left ring | ವೃತ್ತ | Never ಉಂಗುರ (a finger ring; round 6, K5). |
| Files, "your bag" | ಫೈಲ್‌ಗಳು, ನಿಮ್ಮ ಚೀಲ | The tour calls Files the child's bag (ಚೀಲ). The app label stays ಫೈಲ್‌ಗಳು, as in the installer. |
| lab mode | ಲ್ಯಾಬ್ ಮೋಡ್ | Teacher cards: ಶಿಕ್ಷಕರ ಕಾರ್ಡ್. |
| Real-life tasks (tour) | ದಿನನಿತ್ಯದ ಕೆಲಸಗಳು | The tour's name for the job. The app itself is ಜೀವನ ಕೌಶಲ್ಯಗಳು. |
| tour voice | ನೀವು | The whole tour, v2 included, uses ನೀವು and -ಇ/-ಿರಿ imperatives. Only the scammer's lines (s.otp.msg, s.pin.msg, lf.msg) are casual, so the trick stands out (round 6, K6). In the tour, "chapter" is ಅಧ್ಯಾಯ, as the Books app shows it, and "lesson" is ಪಾಠ. |
| My Documents | ನನ್ನ ಫೈಲ್‌ಗಳು | `ದಾಖಲೆಗಳು` sounds like official records. |
| Typing and office skills | ಟೈಪಿಂಗ್ ಮತ್ತು ಆಫೀಸ್ ಕೆಲಸ | |
| dashboard | ಡ್ಯಾಶ್‌ಬೋರ್ಡ್ | |
| NCERT, SCERT, KSEEB | NCERT, SCERT, KSEEB | |

## People

| English | Kannada | Notes |
|---|---|---|
| guardian | ಪೋಷಕರು | Also the everyday word for "parents". "Guardian PIN" = `ಪೋಷಕರ PIN`. |
| parent | ಪೋಷಕರು | `ತಂದೆ/ತಾಯಿ` where the legal sense matters (consent). |
| parent or guardian | ಪೋಷಕರು | One word covers both in Kannada; do not write `ಪೋಷಕರು ಅಥವಾ ಪೋಷಕರು`. |
| teacher | ಶಿಕ್ಷಕರು | Respectful plural form, not gendered. |
| student | ವಿದ್ಯಾರ್ಥಿ | Plural `ವಿದ್ಯಾರ್ಥಿಗಳು`. |
| child, children | ಮಗು, ಮಕ್ಕಳು | |
| your child | ನಿಮ್ಮ ಮಗು | Genitive `ನಿಮ್ಮ ಮಗುವಿನ`. |
| family | ಕುಟುಂಬ | |
| school | ಶಾಲೆ | |
| NGO | NGO | `ಸ್ವಯಂಸೇವಾ ಸಂಸ್ಥೆ` if explained. |

## Computer and system

| English | Kannada | Notes |
|---|---|---|
| computer | ಕಂಪ್ಯೂಟರ್ | |
| this computer | ಈ ಕಂಪ್ಯೂಟರ್ | Locative `ಈ ಕಂಪ್ಯೂಟರ್‌ನಲ್ಲಿ`. |
| internet | ಇಂಟರ್ನೆಟ್ | "Internet connection" = `ಇಂಟರ್ನೆಟ್ ಸಂಪರ್ಕ`. |
| Wi-Fi | ವೈ-ಫೈ | Latin `Wi-Fi` in tight labels. |
| website, site | ವೆಬ್‌ಸೈಟ್, ಸೈಟ್ | |
| web address | ವೆಬ್ ವಿಳಾಸ | |
| browser | ಬ್ರೌಸರ್ | |
| app | ಆ್ಯಪ್ | Plural `ಆ್ಯಪ್‌ಗಳು`. |
| install | ಇನ್‌ಸ್ಟಾಲ್ ಮಾಡು | "Can be installed" = `ಇನ್‌ಸ್ಟಾಲ್ ಮಾಡಬಹುದು`. |
| update | ಅಪ್‌ಡೇಟ್ | |
| download | ಡೌನ್‌ಲೋಡ್ | |
| settings | ಸೆಟ್ಟಿಂಗ್‌ಗಳು | |
| setup (first run) | ಸಿದ್ಧಪಡಿಸು | "Setup takes 3 minutes" = `ಸಿದ್ಧಪಡಿಸಲು ಸುಮಾರು 3 ನಿಮಿಷ ಬೇಕು`. "Set (a PIN)" = `ಹೊಂದಿಸಿ`. |
| screen | ಪರದೆ | `ಸ್ಕ್ರೀನ್` also fine. |
| home (start page) | ಹೋಮ್ | "Go to home" = `ಹೋಮ್‌ಗೆ ಹೋಗಿ`. |
| file | ಫೈಲ್ | |
| folder | ಫೋಲ್ಡರ್ | |
| password | ಪಾಸ್‌ವರ್ಡ್ | |
| PIN | PIN | Plural `PIN ಗಳು`. |
| code | ಕೋಡ್ | "Pairing code" = `ಜೋಡಣೆ ಕೋಡ್`. |
| QR code | QR ಕೋಡ್ | |
| link (verb, to a dashboard) | ಜೋಡಿಸು | "Link this computer" = `ಈ ಕಂಪ್ಯೂಟರ್ ಜೋಡಿಸಿ`. |
| linked | ಜೋಡಿಸಲಾಗಿದೆ, ಜೋಡಣೆಯಾಗಿದೆ | |
| unlink | ಜೋಡಣೆ ತೆಗೆ | |
| link (a web link) | ಲಿಂಕ್ | |
| sign in / sign out | ಸೈನ್ ಇನ್ / ಸೈನ್ ಔಟ್ | |
| lock / unlock | ಲಾಕ್ ಮಾಡು / ತೆರೆ | PIN screen: `ತೆರೆಯಿರಿ`, `ಲಾಕ್ ಮಾಡಿ`. |
| turn on / turn off | ಆನ್ ಮಾಡು / ಆಫ್ ಮಾಡು | |
| on / off (state) | ಆನ್ / ಆಫ್ | |
| shut down | ಆಫ್ ಮಾಡು | "Turning off now…" = `ಈಗ ಆಫ್ ಆಗುತ್ತಿದೆ…`. |
| restart | ಮರುಪ್ರಾರಂಭಿಸು | Button `ಮರುಪ್ರಾರಂಭಿಸಿ`. |
| battery | ಬ್ಯಾಟರಿ | "Charging" = `ಚಾರ್ಜ್ ಆಗುತ್ತಿದೆ`. |
| volume | ಧ್ವನಿ | Slider label; `ವಾಲ್ಯೂಮ್` also understood. |
| brightness | ಪ್ರಕಾಶ | |
| notification | ಸೂಚನೆ | |
| keyboard | ಕೀಬೋರ್ಡ್ | |
| typing | ಟೈಪಿಂಗ್ | |
| language | ಭಾಷೆ | |
| search | ಹುಡುಕಾಟ | Button `ಹುಡುಕಿ`. |
| SafeSearch | SafeSearch | Feature name; explain once as `ಸುರಕ್ಷಿತ ಹುಡುಕಾಟ`. |
| family filter | ಕುಟುಂಬ ಫಿಲ್ಟರ್ | |
| block / blocked | ತಡೆ / ತಡೆಯಲಾಗಿದೆ | |
| allow / allowed | ಅನುಮತಿಸು / ಅನುಮತಿ ಇದೆ | |
| device | ಸಾಧನ | |
| privacy | ಗೌಪ್ಯತೆ | "Privacy notice" = `ಗೌಪ್ಯತಾ ಸೂಚನೆ`. |
| consent | ಒಪ್ಪಿಗೆ | "I agree" = `ನಾನು ಒಪ್ಪುತ್ತೇನೆ`. |
| data, information | ಮಾಹಿತಿ | |
| delete | ಅಳಿಸು | Button `ಅಳಿಸಿ`; "Deleting…" = `ಅಳಿಸಲಾಗುತ್ತಿದೆ…`. |
| save | ಉಳಿಸು | Button `ಉಳಿಸಿ`; "Saving…" = `ಉಳಿಸಲಾಗುತ್ತಿದೆ…`. |
| error, something went wrong | ಏನೋ ತಪ್ಪಾಗಿದೆ | |
| loading | ಲೋಡ್ ಆಗುತ್ತಿದೆ… | |
| offline / without the internet | ಇಂಟರ್ನೆಟ್ ಇಲ್ಲದೆ | Avoid `ಆಫ್‌ಲೈನ್` in child text. |
| safety warning | ಸುರಕ್ಷತಾ ಎಚ್ಚರಿಕೆ | |
| helpline | ಸಹಾಯವಾಣಿ | Numbers unchanged: "Call 1098" = `1098 ಗೆ ಕರೆ ಮಾಡಿ`. |

## Time and rules

| English | Kannada | Notes |
|---|---|---|
| rule, rules | ನಿಯಮ, ನಿಯಮಗಳು | |
| computer time | ಕಂಪ್ಯೂಟರ್ ಸಮಯ | "Computer time is over" = `ಕಂಪ್ಯೂಟರ್ ಸಮಯ ಮುಗಿದಿದೆ`. |
| screen time | ಪರದೆ ಸಮಯ | |
| time each day | ದಿನಕ್ಕೆ ಎಷ್ಟು ಸಮಯ | |
| daily limit | ದಿನದ ಮಿತಿ | |
| hours (allowed hours) | ಸಮಯ | "When it can be used" = `ಯಾವಾಗ ಬಳಸಬಹುದು`. |
| time is over | ಸಮಯ ಮುಗಿದಿದೆ | |
| break | ವಿರಾಮ | |
| minute(s), hour(s) | ನಿಮಿಷ, ಗಂಟೆ | `{m} ನಿಮಿಷ`, `{h} ಗಂಟೆ`; compact `{h} ಗಂ`. |
| today, tomorrow | ಇಂದು, ನಾಳೆ | |
| AM / PM | ಬೆಳಿಗ್ಗೆ / PM | One AM key and one PM key. `{t} AM` = `ಬೆಳಿಗ್ಗೆ {t}`; `{t} PM` stays `{t} PM`, because Kannada splits PM into `ಮಧ್ಯಾಹ್ನ`, `ಸಂಜೆ` and `ರಾತ್ರಿ`. Same choice as Hindi. |
| Mon ... Sun | ಸೋಮ, ಮಂಗಳ, ಬುಧ, ಗುರು, ಶುಕ್ರ, ಶನಿ, ಭಾನು | Long: `ಸೋಮವಾರ` ... `ಭಾನುವಾರ`. |
| every day, weekdays, weekend | ಪ್ರತಿದಿನ, ಸೋಮ ರಿಂದ ಶುಕ್ರ, ಶನಿ ಮತ್ತು ಭಾನು | |
| exam mode | ಪರೀಕ್ಷಾ ಮೋಡ್ | |
| exam, test | ಪರೀಕ್ಷೆ | |
| Quiet hours | ಶಾಂತ ಸಮಯ |
| Routine | ದಿನಚರಿ |

## School and Books

| English | Kannada | Notes |
|---|---|---|
| book | ಪುಸ್ತಕ | |
| textbook | ಪಠ್ಯಪುಸ್ತಕ | |
| class (Class 6) | ತರಗತಿ | `6ನೇ ತರಗತಿ`. |
| subject | ವಿಷಯ | |
| chapter | ಅಧ್ಯಾಯ | KSEEB also uses `ಪಾಠ` (lesson) for language books; keep `ಅಧ್ಯಾಯ` for NCERT chapters. |
| lesson | ಪಾಠ | |
| page | ಪುಟ | |
| question | ಪ್ರಶ್ನೆ | |
| answer | ಉತ್ತರ | |
| practice | ಅಭ್ಯಾಸ | |
| exercise | ಅಭ್ಯಾಸ | Chapter-end exercises: `ಅಭ್ಯಾಸಗಳು`. |
| marks, score | ಅಂಕಗಳು | |
| read aloud | ಓದಿ ಹೇಳು | Button `ಓದಿ ಹೇಳಿ`; "Stop reading" = `ನಿಲ್ಲಿಸಿ`. |
| science, maths, social science | ವಿಜ್ಞಾನ, ಗಣಿತ, ಸಮಾಜ ವಿಜ್ಞಾನ | |
| English, Hindi, Kannada | ಇಂಗ್ಲಿಷ್, ಹಿಂದಿ, ಕನ್ನಡ | |
| meaning | ಅರ್ಥ | |
| example | ಉದಾಹರಣೆ | "For example:" = `ಉದಾಹರಣೆಗೆ:`; compact `ಉದಾ.`. |
| certificate | ಪ್ರಮಾಣಪತ್ರ | Everyday word in Karnataka schools. |
| Enrol (a computer in a school) | ನೋಂದಾಯಿಸಿ; enrolment code = ನೋಂದಣಿ ಕೋಡ್ |
| School key | ಶಾಲೆಯ ಕೀಲಿ (ಕೀಲಿ, not ಕೀ, so it is not read as a keyboard key) |
| Lab in-charge | ಲ್ಯಾಬ್ ಉಸ್ತುವಾರಿಯವರು |
| Classroom hub | ತರಗತಿ ಹಬ್ |
| Guest | ಅತಿಥಿ |

## Common buttons

| English | Kannada |
|---|---|
| Continue | ಮುಂದುವರಿಸಿ |
| Back | ಹಿಂದೆ |
| Next | ಮುಂದೆ |
| Cancel | ರದ್ದುಮಾಡಿ |
| OK | ಸರಿ |
| Yes / No | ಹೌದು / ಇಲ್ಲ |
| Try again | ಮತ್ತೆ ಪ್ರಯತ್ನಿಸಿ |
| Done | ಆಯಿತು |
| Close | ಮುಚ್ಚಿ |
| Skip for now | ಈಗ ಬೇಡ |
| Show / Hide | ತೋರಿಸಿ / ಮರೆಮಾಡಿ |
| Open | ತೆರೆಯಿರಿ |
| Help | ಸಹಾಯ |
| Save | ಉಳಿಸಿ |
| Delete | ಅಳಿಸಿ |

## Typing and read-aloud (for lang/)

These are recommendations for `lang/`, which owns the input methods and voices. Coordination goes through
`docs/contracts.md` ("Indian languages"); nothing here changes the image by itself.

- **Phonetic typing (GoVarnam):** Debian trixie's `varnam-schemes` (1.8.0-4) builds only `-hi`, `-ml` and `-ta`;
  there is **no Kannada package**. Upstream `varnamproject/schemes` release `v1.8.0` (2022-02-09, **MPL-2.0**, the
  same source as `varnam-schemes-hi`) has `kn.zip`: 65,555 bytes, sha256
  `229ac857b67543606f44915533d331f3bd0f6f4d2a8eeea4e45da2c4dd8f145c`, holding `kn/kn.vst` (225 KB). It is the
  scheme only, with no word list, so suggestions are weaker than for Hindi or Bengali until words are learnt or
  imported. Type `namaskara`, then Space, to get ನಮಸ್ಕಾರ.
- **Phonetic typing (KaGaPa):** XKB `in(kan-kagapa)`, "Kannada (KaGaPa, phonetic)", in `xkb-data` (Fcitx5
  `keyboard-in-kan-kagapa`). The Nudi/Baraha-style phonetic layout is how most people in Karnataka type Kannada,
  and Nudi (the Karnataka government's software) uses the same KaGaPa scheme. Recommended as the second phonetic
  method, or the first if GoVarnam Kannada is not packaged.
- **InScript:** XKB `in(kan)`, "Kannada", in `xkb-data` (Fcitx5 `keyboard-in-kan`). Its number row types Kannada
  digits (೦-೯), and XKB has no Kannada InScript with Latin digits; tell `skills-typing` so lessons accept both, or ask
  `lang/` for an Fcitx5 override of the number row.
- **Voice (Piper):** `kn_IN-google-medium` in `rhasspy/piper-voices` at the revision `lang/voices.tsv` already pins
  (`6f75de497640247e030d7607ac2a5fe335b6f8e9`), path `kn/kn_IN/google/medium`. It is the only Kannada Piper voice.
  - **Licence:** trained on Google's crowdsourced Kannada speech, OpenSLR 79, **CC BY-SA 4.0** (attribution,
    share-alike; commercial use allowed). Attribution: "Crowdsourced high-quality Kannada multi-speaker speech data
    set, Google, OpenSLR 79, CC BY-SA 4.0" (He et al., LREC 2020).
  - 45 speakers (`knf_*` female, `knm_*` male); `lang/` should listen and pin one speaker id in `voices.tsv`.
  - Needs Piper 1.5 or later; espeak-ng phonemes, voice `kn`; 22,050 Hz. onnx sha256
    `f64afb21c0545537f03606f86ea9870235184da53947b4f7c3d4286fb5a9a7b3` (76,841,907 bytes), json sha256
    `f9f94a32811703e658f19fa0d7cfa3a11301be6d145922fcecc0427b38bfc7b4`. Suggested `voices.tsv` licence column:
    `CC-BY-SA-4.0`, `default=yes`.
- **AI4Bharat:** Indic-TTS (FastPitch + HiFi-GAN, code MIT) has Kannada, but its checkpoints are trained on IIT Madras
  Indic TTS data (its own EULA) and need PyTorch and Coqui TTS: a second runtime, too heavy for the computers Khoj
  targets. Indic Parler-TTS (Apache-2.0) speaks Kannada but has 0.9 billion parameters: far too slow on a low-end
  CPU. Neither is recommended. AI4Bharat IndicVoices-R (CC BY 4.0) is a good source to train a Kannada Piper voice
  later.
- **Fallback:** eSpeak NG has Kannada (`kn`), already inside the piper-tts wheel and in Debian `espeak-ng`
  (GPL-3.0-or-later). Robotic but always available.
- **Fonts:** Noto Sans Kannada and Noto Serif Kannada are in `fonts-noto-core`, already installed.
- **Locale:** `kn_IN.UTF-8`.
