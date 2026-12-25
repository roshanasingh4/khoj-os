# Translation review, round 1

Scope: `web/www/setup/i18n` (mr, gu, ta, te) and `tutor/i18n` (all six), checked against main at 9f276dc.

Mechanics pass everywhere: keys 244/244, placeholders match, Latin digits, and the helpline numbers 14416 and
1-800-891-4416 are intact in every tutor catalog. Items marked **[NR]** need native speaker review (also listed in
`i18n/REVIEW.md`). Round 0 (glossaries; X1 to X3, M1 to M3, G1 to G3, T1 to T5, E1 to E4) went through the coordinator.

## For the setup owner / i18n agent (source, en)

- **S1.** setup `link.code.hint`: en says "Make a code on your dashboard, under Devices", but the dashboard nav is
  "Computers" (`dashboard/i18n/en.json` `nav.computers`). Hindi kept "Devices" in Latin, and mr/gu/ta/te translated
  "Devices" ('डिव्हाइस', 'ડિવાઇસ', சாதனங்கள், పరికరాలు), so a parent looks for a menu that doesn't exist. Fix en to
  "under Computers" and hi to "कंप्यूटर वाले हिस्से में". Translators then use their own `nav.computers` word (below).

## Marathi (`web/www/setup/i18n/mr.json`)

- **M4.** `privacy.consent` (legal): "मी या मुलाचा पालक किंवा कायदेशीर पालक आहे" says "parent or legal parent" because
  पालक covers both, so the parent / legal-guardian distinction the consent depends on is lost. Suggest: "मी या मुलाची
  आई, वडील किंवा कायदेशीर पालक आहे, किंवा मी शाळेसाठी हा कॉम्प्युटर सेट करत आहे, आणि मला हे मान्य आहे." [NR:
  agreement of मुलाची with the coordinated subject]
- **M5.** `link.code.hint`: replace 'डिव्हाइस' with the dashboard's mr nav word for Computers (कॉम्प्युटर), after S1.
- **M6.** `place.school.sub`: "प्रयोगशाळेतील" means a science laboratory. The glossary prefers loanwords, and
  `name.example.school` already says "लॅब PC 3". Suggest "लॅबमधील किंवा वर्गातील कॉम्प्युटर".
- **M7.** `g.link.linked` "{host} शी जोडलेले." and `g.link.unlinked` "जोडलेले नाही.": neuter, but the glossary makes
  कॉम्प्युटर masculine (`err.linked` already says जोडलेला). Suggest "{host}शी जोडलेला आहे. नियम डॅशबोर्डवर ठरतात." and
  "जोडलेला नाही. नियम तुम्ही इथे, या कॉम्प्युटरवर ठरवता."
- **M8.** `g.link.unlink` / `g.link.confirmTitle` "हा कॉम्प्युटर वेगळा करा" can read as physically detaching the
  computer. Suggest "हा कॉम्प्युटर डॅशबोर्डपासून वेगळा करा" and "...वेगळा करायचा?". [NR]
- **M9.** `b.weekday` "{day} {time} वाजता": with a full day name this gives "सोमवार 7:00 वाजता"; the grammatical form
  is the locative सोमवारी, which a placeholder can't produce. Suggest "{day} रोजी {time} वाजता". [NR]

## Gujarati (`web/www/setup/i18n/gu.json`)

- **G4.** `privacy.consent` (legal): "હું આ બાળકનો માતા-પિતા ... છું" is a grammar error: માતા-પિતા is plural
  ("બાળકનાં માતા-પિતા"), and one person cannot be "mother-father". Suggest: "હું આ બાળકની માતા, પિતા કે કાયદેસર વાલી
  છું, અથવા શાળા માટે આ કમ્પ્યુટર સેટ કરું છું, અને હું સંમત છું." [NR]
- **G5.** `link.code.hint`: replace 'ડિવાઇસ' with the dashboard's gu word for Computers (કમ્પ્યુટર), after S1.
- **G6.** `privacy.stays2` "Khoj તેને ક્યારેય ક્યાંય મોકલતું નથી": the object is plural (websites, searches,
  questions, files), so use "તેમને".
- **G7.** `b.weekday` "{day} એ" and `b.date` / `g.data.consent` "{date} ના રોજ": Gujarati attaches the postposition
  ("સોમવારે", "25 ડિસેમ્બરના રોજ"). Suggest "{day}ના રોજ {time} વાગ્યે" and "{date}ના રોજ" with no space. [NR]
- **G8.** `g.link.unlink` "આ કમ્પ્યુટરને અલગ કરો": same as M8. Suggest "આ કમ્પ્યુટરને ડેશબોર્ડથી અલગ કરો". [NR]

## Tamil (`web/www/setup/i18n/ta.json`)

- **T6.** `g.exam.body` "...Ask பயிற்றுநரையும்...": the app name is left in English. The child sees "கேளுங்கள்" in the
  menu (`app.khoj-tutor`). Suggest "தேர்வு பயன்முறை, தேர்வின்போது ‘கேளுங்கள்’ பயிற்றுநரையும் மற்ற உதவிகளையும்
  அணைத்துவிடும்."
- **T7.** `privacy.stays1` "(மறைகுறியாக்கப்பட்டது)" means "encrypted". The PIN is scrambled (hashed), not encrypted.
  In a privacy notice, "encrypted" implies it can be decrypted, which is a different and stronger claim. Match
  Hindi's "changed form": "(மாற்றப்பட்ட வடிவில்)". [NR]
- **T8.** `g.lock.auto` "...மீண்டும் பூட்டிக்கொள்ளும்" is future ("will lock"). en is a status shown after it has
  locked. Suggest "5 நிமிடங்கள் பயன்படுத்தாததால் மீண்டும் பூட்டப்பட்டது."
- **T9.** `link.code.hint` "சாதனங்கள் பகுதியில்": after S1, use the dashboard's ta word for Computers ("கணினிகள்
  பகுதியில்").
- **T10.** `time.am` "காலை {t}" next to the new `time.pm` "பிற்பகல் {t}": for a matched pair, use "முற்பகல் {t}"
  (1 AM as "காலை 1" is also odd). [NR]
- **T11.** `ready.start` "Khoj-ஐப் பயன்படுத்தத் தொடங்கு": a sentence-like primary button for the parent; per T5 use
  "Khoj-ஐப் பயன்படுத்தத் தொடங்குங்கள்".

## Telugu (`web/www/setup/i18n/te.json`)

- **E5.** `g.exam.body` "పరీక్ష మోడ్ పరీక్ష సమయంలో అడగండి ట్యూటర్‌ను, ..." changes the meaning: without quotes,
  అడగండి reads as the verb, i.e. "during the exam, ask the tutor". Suggest "పరీక్ష మోడ్ పరీక్ష సమయంలో ‘అడగండి’
  ట్యూటర్‌ను, ఇతర సహాయాన్ని ఆఫ్ చేస్తుంది."
- **E6.** `privacy.consent` (legal): "చట్టపరమైన సంరక్షకుడిని" is masculine only. Match the slash already used for
  తల్లి/తండ్రి: "చట్టపరమైన సంరక్షకుడిని/సంరక్షకురాలిని". [NR]
- **E7.** "We" voice in privacy and data text: `privacy.stays1` "(35 రోజులు ఉంచుతాం)", `privacy.sent2` "ఎప్పుడూ
  పంపము", `g.data.confirmBody` "అడుగుతాం", `g.data.erased` "అడిగాం", `err.dashboard_unreachable` "చేరుకోలేకపోయాం",
  `b.added` "జోడించాం". `privacy.more1` says there is no Khoj company, so "we keep / we never send" suggests a company
  that holds the data. Use the computer as subject, or the passive. stays1 "(35 రోజుల వరకు ఉంటుంది)"; sent2
  "...ఎప్పుడూ పంపబడవు"; confirmBody "ఈ కంప్యూటర్ డాష్‌బోర్డ్‌ను కూడా దాని కాపీ తొలగించమని అడుగుతుంది"; erased
  "...డాష్‌బోర్డ్‌ను కూడా దాని కాపీ తొలగించమని అడిగింది"; unreachable "డాష్‌బోర్డ్‌ను చేరుకోలేకపోయింది"; b.added
  "30 నిమిషాలు జోడించబడ్డాయి". [NR on wording]
- **E8.** `privacy.stays1` "(గుప్తీకరించి)" means "encrypted"; same problem as T7. Suggest "(మార్చిన రూపంలో)". [NR]
- **E9.** `g.lock.auto` "...మళ్ళీ లాక్ అవుతుంది" is future; same as T8. Suggest "5 నిమిషాలు వాడకపోవడంతో మళ్ళీ లాక్
  అయింది."
- **E10.** `link.code.hint` "పరికరాలు విభాగంలో": after S1, use "కంప్యూటర్‌లు విభాగంలో" (or the te dashboard nav
  word).
- **E11.** `privacy.more4` "తర్వాతి పిల్లలు": plural for "the next child", in a school context. Suggest "తర్వాత వచ్చే
  విద్యార్థి దాని హిస్టరీ చూడగలరు". [NR]
- **E12.** Linked state vs event: `g.link.linked` / `err.linked` / `g.exam.linked` / `ready.lead.linked` use "లింక్
  అయింది" ("got linked") for a standing state, and `g.link.unlinked` "లింక్ కాలేదు" reads as "linking failed".
  Suggest "లింక్ అయి ఉంది" and "లింక్ చేయలేదు" respectively. [NR]

## Tutor (`tutor/i18n`, owned by the tutor agent)

- **U1.** te `tutor.refusal` "మీ ఉపాధ్యాయుడిని అడగండి" uses a masculine singular teacher. Use the honorific,
  gender-neutral form from the glossary: "మీ ఉపాధ్యాయులను అడగండి".
- **U2.** gu `tutor.distress` is missing આપઘાત, the most common everyday Gujarati word for suicide (and the Latin
  "aapghat", "apghat"). This is a recall gap in the safety trigger; please add them.
- **U3.** mr `tutor.distress`: there are no Latin entries for suicide (gu, bn, ta and te have them). Add "aatmahatya",
  "atmahatya". Also add the idiom "जीव द्याय" (covers जीव द्यायचा / द्यायचंय) and the colon spelling "स्वत:ला इजा",
  since many keyboards type ':' for visarga. [NR on the idiom list]
- **U4.** bn `tutor.*` uses তুমি while every other language uses the polite plural. **Agreed by the coordinator:**
  Bengali keeps তুমি on child screens as the deliberate exception; it goes into the bn glossary.
- **U5.** Distress lists in every language are short, and recall matters more than precision here (a false positive
  only shows the helpline). A native speaker pass on each list is needed before stable; logged in `i18n/REVIEW.md`.
