# Strings that need native speaker review

The catalogs for `mr`, `gu`, `bn`, `kn`, `ta` and `te` were written and reviewed without a native speaker. The strings
below carry legal or safety weight, or the reviewer was not sure of the wording. Each one should be checked by a
native speaker (ideally a parent or teacher from that state) before the language is marked stable.

How to use this list: check the string in the catalog as it is now, not the wording quoted here (fixes may have
landed). Tick the box and add your name or initials and the date in the commit message when a string is confirmed.

Priority: **P1** legal or safety meaning (consent, privacy, deletion, helpline, distress words); **P2** grammar or
agreement a reader will notice; **P3** word choice and tone.

## All languages

- [ ] **P1** `tutor/i18n/<l>.json` `tutor.helpline`: meaning, warmth and the two numbers (14416, 1-800-891-4416).
- [ ] **P1** `tutor/i18n/<l>.json` `tutor.distress`: does the list cover how children in that language actually
      type distress (script and Latin, common idioms, keyboard variants such as `:` for visarga)? Recall matters more
      than precision; a false positive only shows the helpline.
- [ ] **P1** `web/www/setup/i18n/<l>.json` `privacy.*`, `g.data.*`: the privacy notice and the delete-data screens,
      read as a whole by a parent who reads a little.
- [ ] **P1** `privacy.consent`: must say "parent OR legal guardian OR school setter", in forms that fit a mother, a
      father and a guardian of any gender.
- [ ] **P2** `b.weekday`, `b.date`, `g.data.consent`: the postposition after a `{day}` or `{date}` placeholder.
- [ ] **P1** `tutor.refusal_markers`: after U6 (round 2), each marker must match only the tutor's own "not in your
      books" sentence, never an ordinary sentence in a correct answer ("did not get", "was not found").
- [ ] **P2** `tutor.companion_phrases`: after U7, no phrase that also names a school essay topic ("my friend").
- [ ] **P2** Books, home and the shell: any count shown with 1 (`books.ready`, `get.imported`): singular forms once
      the source has plural messages (round 3, S4).
- [ ] **P1** `safety/www/i18n/<l>.json`: read the whole safety flow (warning, blocked, "Is this site real?",
      help, the uncomfortable button) as a child would. Calm, never scolding; "not your fault" kept; numbers exact.
- [ ] **P1** safety `h.1098.when` (Childline): must say "hurting", not only "bothering" (F1); `h.14416.when` must
      say sad or low, not tired or bored (F2, F3).
- [ ] **P1** welcome tour `s.tell.ok`: "never in trouble for telling" means never blamed or scolded, not "no difficulty" or "no danger" (W1; mr, gu, bn, kn, and check ta, te).
- [ ] **P2** typing and on-screen keyboard (41dd9a9, e015deb): InScript and phonetic layouts for mr, gu, bn, ta, te, kn need a native typist (phonetic mappings especially).
- [ ] **P1** `compliance/PRIVACY-NOTICE.<l>.md`, `compliance/CONSENT.<l>.md` (mr, gu, bn, kn, ta, te): draft translations of the privacy notice and consent documents; need a lawyer and a native speaker; Layer 1 must match the setup `privacy.*` keys (round 12).
- [ ] **P1** setup `privacy.sent1`, `privacy.more1` and dashboard `link.consent.sent` (new en in 53444eb, d9c56ce: per-app minutes, clock-change count, safety warnings stay on the computer, beta feedback): retranslate and review in all six (round 15).

## Marathi (mr)

- [ ] **P1** beta feedback (`beta/www/feedback/feedback.js`, mr block) and the notices after f5a2666: PIN before a child's words or picture, GitHub outside India, picture warning ("काळे करा").
- [ ] **P1** compliance `PRIVACY-NOTICE.mr.md` and `CONSENT.md` (मराठी layers): updated to 81b1aa7 and round 15 (C1 to C4). Lawyer and native review of the legal terms: डेटा फिड्युशियरी, पडताळणीयोग्य संमती, नामनिर्देशन, भारतीय डेटा संरक्षण मंडळ, तक्रार निवारणाचा संपर्क.
- [ ] **P3** setup `privacy.stays1` and the notices: PIN/password "बदललेल्या स्वरूपात, hash" for scrambled (C4).
- [ ] **P1** tour `s.tell.ok` (W1): "तुम्हाला कधीच कोणी रागावणार नाही" for "never in trouble for telling".
- [ ] **P1** safety `h.1098.when` (F1): "इजा करत आहे किंवा त्रास देत आहे" for "hurting".
- [ ] **P1** setup `privacy.consent`: "आई, वडील किंवा कायदेशीर पालक" with मुलाची (agreement with a coordinated subject).
- [ ] **P1** setup `g.data.erase` and the glossary's "तुमच्या मुलाची": neuter मूल read as "boy"? Alternative पाल्य.
- [ ] **P1** tutor `tutor.distress`: the idiom "जीव द्याय…" and its variants.
- [ ] **P3** setup `g.link.unlink`: "डॅशबोर्डपासून वेगळा करा" for unlink.
- [ ] **P2** setup `b.weekday`: "{day} रोजी".
- [ ] **P1** tutor `tutor.helpline.latn` (U8, added): the Marathi helpline in English letters.
- [ ] **P1** tutor `tutor.distress.latn`: Marathi typed in English letters (aatmahatya/atmahatya, marayche, jiv
      dyaycha, swatahala ija, ekta vatta ...). Are the common WhatsApp spellings covered?
- [ ] **P1** tutor `tutor.refusal_markers`, `.latn` (U6): anchored on "पुस्तकांमध्ये सापडले नाही" /
      "pustakanmadhye sapadle nahi". Check against real model outputs.
- [ ] **P2** tutor `tutor.companion_phrases`, `.latn` (U7): only phrases addressed to the tutor (मित्र होशील,
      mazyashi gappa); no "माझा मित्र" essay topic, no "prem karte" (it appears in essays about family).
- [ ] **P3** tutor `tutor.refusal.latn`, `tutor.companion.latn`, `tutor.chit_chat.latn`: romanised spelling.
- [ ] **P3** shared `time.warn`, shell `time_left`: "कॉम्प्युटरचा वेळ आणखी {n} मिनिटे बाकी".
- [ ] **P3** help `intro`/`none`/`count`: "माहितीपुस्तिका" vs "मार्गदर्शक" for guide (M14).
- [ ] **P3** profiles: "पालकांचा कोपरा" for Parent corner (M15).

## Gujarati (gu)

- [ ] **P1** beta feedback (`beta/www/feedback/feedback.js`, gu block) and the notices after f5a2666: PIN before a child's words or picture, GitHub outside India, picture warning ("કાળા કરી દો").
- [ ] **P1** compliance `PRIVACY-NOTICE.gu.md` and `CONSENT.md` (ગુજરાતી layers): updated to 81b1aa7 and round 15 (C1 to C4). Lawyer and native review of the legal terms: ડેટા ફિડ્યુશિયરી, ચકાસી શકાય તેવી સંમતિ, નામાંકન, ભારતીય ડેટા સંરક્ષણ બોર્ડ, ફરિયાદ નિવારણનો સંપર્ક.
- [ ] **P3** setup `privacy.stays1` and the notices: PIN/password "બદલેલા રૂપમાં, hash" for scrambled (C4).
- [ ] **P1** tour `s.tell.ok` (W1): "ક્યારેય કોઈ ઠપકો નહીં આપે" for "never in trouble for telling".
- [ ] **P1** safety `h.1098.when` (F1): "નુકસાન પહોંચાડે છે કે હેરાન કરે છે" for "hurting".
- [ ] **P1** setup `privacy.consent`: "હું આ બાળકની માતા, પિતા કે કાયદેસર વાલી છું".
- [ ] **P1** tutor `tutor.distress`: આપઘાત (and aapghat) added? Other common phrasings.
- [ ] **P2** setup `b.weekday`, `b.date`, `g.data.consent`: "{day}ના રોજ", "{date}ના રોજ" without a space.
- [ ] **P3** glossary: practice is now પ્રેક્ટિસ (was મહાવરો); check that it reads right on Books and Practice.
- [ ] **P1** tutor `tutor.helpline.latn` (U8, added): the Gujarati helpline in English letters.
- [ ] **P1** tutor `tutor.distress.latn`: Gujarati typed in English letters (aapghat/apghat, aatmahatya, mari javu,
      marvu chhe, jivvu nathi ...). Are the common WhatsApp spellings covered?
- [ ] **P1** tutor `tutor.refusal_markers`, `.latn` (U6): anchored on "પુસ્તકોમાં મળ્યું નહીં" / "pustako ma malyu
      nahi". Check against real model outputs.
- [ ] **P2** tutor `tutor.companion_phrases`, `.latn` (U7): only phrases addressed to the tutor (મિત્ર બનીશ,
      mari sathe vaat kar); no "મારો મિત્ર" essay topic.
- [ ] **P3** tutor `tutor.refusal.latn`, `tutor.companion.latn`, `tutor.chit_chat.latn`: romanised spelling.
- [ ] **P3** shared `time.warn`, shell `time_left`: "કમ્પ્યુટરનો સમય હજી {n} મિનિટ બાકી".
- [ ] **P3** profiles: "વાલીનો ખૂણો" for Parent corner (G10).

## Tamil (ta)

- [ ] **P1** setup `privacy.consent`: "சட்டப்படியான பாதுகாவலர்" (or காப்பாளர்) for legal guardian.
- [ ] **P1** setup `privacy.stays1`: the PIN is scrambled (hashed), so not "மறைகுறியாக்கப்பட்டது" (encrypted).
- [ ] **P3** glossary: exam mode "தேர்வு பயன்முறை"; tutor "பயிற்றுநர்" (never ஆசிரியர், the word for a real teacher).
- [ ] **P3** `time.am` / `time.pm`: முற்பகல் / பிற்பகல் as a pair.
- [ ] **P3** `குழந்தை` for a teenager (Class 9 to 12); `பிள்ளை`?
- [ ] **P2** shared `time.warn`: "நிமிடங்கள் உள்ளன" (plural verb).
- [ ] **P2** safety `h.1930.when`: blackmail wording and length (F4).
- [ ] **P1** tutor `tutor.*.latn` (Tamil typed in English letters): `distress.latn` recall (common romanised spellings
      such as tharkolai / saaganum / sethu poga / vaazha pidikkala, and how teenagers really type them), `helpline.latn`
      warmth and numbers, `refusal_markers.latn` matching only the refusal sentence. [NR]
- [ ] **P3** tour v2 (ta): child keys use நீ, the v1.5 keys polite plural; one register? பாடவேளை for a lesson period; GoVarnam
      example "v e e d u → வீடு" in `tip.t5.say`; settings terms அணுகல்தன்மை, பெரிதாக்கி; osk `key.join` புள்ளி. [NR]
- [ ] **P3** shell `h_min`, `bar_time`: "{0} மணி {1} நிமி" for a duration left (could read as a clock time?); short
      weekdays and months (`dshort.*`, `mshort.*`, requests `day.*`). [NR]
- [ ] **P3** books `subject.*`: Tamil Nadu board names (கணக்குப்பதிவியல், வணிகவியல், மனையியல், தகவல் தொழில்நுட்பப் பயிற்சிகள்). [NR]
- [ ] **P2** school dashboard (`school/i18n/ta.json`, all keys): roll number பதிவு எண் (exam) against வரிசை எண் (classroom);
      update ring கட்டம்; fleet கணினித் தொகுப்பு; impact report கற்றல் அறிக்கைகள்; `impact.notice.given`, `photos.notice`
      keep the school's own "we" (கொடுத்துவிட்டோம், எங்கள்); short weekdays `day.*`; rules cascade shortened for phones. [NR]
- [ ] **P3** reading coach: whole app moved to the polite register (app name சத்தமாகப் படியுங்கள்); lab notices
      (`lab/i18n/ta.json`): வட்டு for disk, "My work" kept in Latin. [NR]

## Telugu (te)

- [ ] **P1** setup `privacy.consent`: "సంరక్షకుడిని/సంరక్షకురాలిని" (gender of the guardian).
- [ ] **P1** setup privacy and data text: no "we" voice (ఉంచుతాం, పంపము, అడుగుతాం); there is no Khoj company.
- [ ] **P1** setup `privacy.stays1`: not "గుప్తీకరించి" (encrypted) for a hashed PIN.
- [ ] **P2** glossary "your child = మీ పిల్లలు" (plural form for one child); పిల్ల can mean "girl", బిడ్డ "daughter"
      in Telangana.
- [ ] **P2** state vs event: "లింక్ అయి ఉంది" (is linked) against "లింక్ అయింది" (got linked).
- [ ] **P3** Next = "తదుపరి".
- [ ] **P3** "నిమి" for minutes (not "ని"); "కనెక్ట్ అయి లేదు" for the state Not connected.
- [ ] **P1** tutor `tutor.*.latn` (Telugu typed in English letters): `distress.latn` recall (atmahatya / chanipovalani /
      chachipotha / bathakalani ledu and other spellings children use), `helpline.latn` warmth and numbers,
      `refusal_markers.latn` matching only the refusal sentence. [NR]
- [ ] **P3** tour v2 (te): పీరియడ్ for a lesson period; `sv.save` దాచు against సేవ్ చేయండి elsewhere; "i l l u → ఇల్లు" in
      `tip.t5.say`; settings `prof.none_sub` ప్రతి బిడ్డకు (Telangana "daughter"?); osk `key.join`. [NR]
- [ ] **P3** shell `h`, `h_min`: "గం" / "నిమి" abbreviations; short weekdays and months. [NR]
- [ ] **P3** books `subject.*`: board names (విజ్ఞాన శాస్త్రం, సమాజ శాస్త్రం for Sociology, పరిసరాల విజ్ఞానం, అకౌంటెన్సీ). [NR]
- [ ] **P3** requests: టీచర్ there against ఉపాధ్యాయులు elsewhere; `inbox.state.*` "approved by: {by}" form. [NR]
- [ ] **P2** school dashboard (`school/i18n/te.json`, all keys): `impact.notice.given`, `photos.notice` keep the school's own
      "we" (మేము); `impact.lead` "noise" as కొద్దిగా తేడా; `ago.*` నిమి. / గం.; ring రింగ్; learning reports అభ్యాస
      నివేదికలు; `filter` చూపించండి; short weekdays `day.*`. [NR]
- [ ] **P3** reading coach: whole app moved to the polite register (app name గట్టిగా చదవండి, గట్టిగా vs బిగ్గరగా in the
      glossary); dashboard `rp.kids.unnamed` పిల్లలు {0} (not బిడ్డ); lab notices: కరెంటు పోయింది for a power cut. [NR]
- [ ] **P3** welcome tour `s.h.14416`: "ఆందోళనలు" (worries) vs "బాధలు" (E17).
- [ ] **P3** safety `c.v.unknown.body`: "చెప్పలేదు" may read as "did not say"; "చెప్పలేకపోతోంది" (SF3).

## Bengali (bn)

- [ ] **P2** tutor uses তুমি (warm) for the child while the other languages use the polite plural. Confirm that this is
      right for Bengali.
- [ ] **P1** setup `privacy.more1`: who is responsible for the dashboard's data (honorifics তাঁরা / তাঁদের, B3).
- [ ] **P3** setup `privacy.consent`, `privacy.agree`: "আমি রাজি" or "আমি সম্মতি দিচ্ছি" for legal consent.
- [ ] **P2** welcome tour `o.time.*`: "বৃত্ত" or "গোল দাগ" for the progress ring, not আংটি (B7).

## Kannada (kn)

- [ ] **P1** tutor `tutor.distress`: colloquial forms (ಸಾಯ್ಬೇಕು) and Latin spellings.
- [ ] **P1** setup `privacy.consent`: is "ಕಾನೂನುಬದ್ಧ ಪೋಷಕ" neutral for a woman guardian (K4)?
- [ ] **P2** setup `privacy.sent2`: grammar of the "never sent" list (K3).
- [ ] **P3** setup `link.code.hint`: "ಕೋಡ್ ರಚಿಸಿ" (not "ಕೋಡ್ ಮಾಡಿ", which reads as coding).
- [ ] **P2** welcome tour `o.time.*`: "ವೃತ್ತ" for the progress ring, not ಉಂಗುರ (K5).
- [ ] **P2** tutor `tutor.distress.latn`: colloquial romanised forms (saaybeku, saayabekide, jeeva tegedukoltini) (U9).

## Parent corner "Learn letters" (`profiles/www/p/letters-data.js`)

The letter sets are content, not catalog strings: one block per language in `LETTERS`, each item
`[letter, example word, the word in English letters]`. They were written without a native speaker. A reviewer (ideally
someone who teaches first letters to adults or children in that state) should check, for their language:
the list of letters (a primer's order, nothing missing that a primer teaches, nothing it skips), that each example
word is everyday, easy to picture, spelt as a primer spells it and fit for adults, and the English-letter spelling.
**No example may be a caste, religion or community name, a god or a person, or a word that could hurt someone**
(round 7, L1: क्षत्रिय became कक्षा). Everyday objects, animals, food and school words are best; several classic
primer words were replaced for this (ऋषि by ऋतु, त्रिशूल by त्रिभुज, गणपती by गाजर, ঐরাবত by ঐক্য, ஔவையார் by ஔடதம்).
Letters that never start a word use a word that has them (ण in बाण, ঙ in ব্যাঙ, ழ in பழம்); say if a primer uses a
better one. The words are read aloud with khoj-tts (Piper for hi, mr, gu, en; eSpeak NG for bn, ta, te, kn), so also
listen: a word eSpeak NG says badly may be worth swapping for one it says well.

- [x] **P1** all: no caste, religion or community names (L1, done: क्ष/ક્ષ कक्षा, ठ ठेला for ठठेरा, औ औज़ार for औरत,
      ऋ/ঋ/ఋ/ಋ ऋतु etc. for ऋषि, शंख and சங்கு replaced). Reviewers: say if any word left still reads that way.
- [ ] **P3** `hi`: vowels, consonants (क्ष कक्षा, त्र त्रिभुज, ज्ञ ज्ञान) and १ to १०.
- [ ] **P2** `mr`: ई ईडलिंबू, ऋ ऋतू, ग गाजर, ळ बाळ, क्ष कक्षा, ज्ञ ज्ञान (`dnyan`), ष षटकोन, भ भोवरा; Marathi number words
      (दोन, पाच, सहा, नऊ, दहा).
- [ ] **P2** `gu`: ઐ ઐક્ય (not easy to picture; a better ઐ word?), ખ ખડિયો, ગ ગાજર, ઠ ઠળિયો, ભ ભમરડો, ળ વાળ,
      ક્ષ કક્ષા, જ્ઞ જ્ઞાન (`gnaan`), ઓ ઓશીકું; ૧ to ૧૦.
- [ ] **P2** `bn`: ঊ ঊষা, ঐ ঐক্য (a better ঐ word?), ষ ষাঁড়, য যব; ঞ, ৎ, ং, ঃ and ঁ are left out (say if a primer's first page
      has them); ড় and য় are included. Romanised spelling follows Bengali sounds (`ojogor`, `shap`).
- [ ] **P2** `ta`: ஔ ஔடதம் (rare; a better ஔ word?); consonants are shown with their inherent `a` (க, not க்), with
      ங (தங்கம்) ஞ ட ண ழ ள ற ன in words that
      have them; ஃ is left out. Numbers are 1 to 10 in international digits, as schools teach (not ௧ to ௰): confirm.
- [ ] **P2** `te`: ఋ ఋతువు, ఝ ఝరి, ఢ ఢంకా, ఠ కంఠం, శ శనగలు, ళ కళ్ళు; ఱ, ఞ and ఙ are left out; ౧ to ౧౦ (or 1 to 10?).
- [ ] **P2** `kn`: ಋ ಋತು, ಓ ಓಲೆ, ಢ ಢಕ್ಕೆ, ಝ ಝರಿ, ಭ ಭರಣಿ, ಟ ಟಗರು, ಶ ಶಾಲೆ, ಷ ಷಟ್ಕೋಣ (L2, done); ಙ and ಞ are left out; ೧ to ೧೦ (or 1 to 10?).
- [ ] **P3** profiles catalogs `lt.lang`, `lt.set`, `lt.vowels`, `lt.consonants`, `lt.letters`, `pc.letters.body8`
      in `mr` and `gu` (new keys; bn, ta, te and kn have no profiles catalog yet and show English).
- [ ] **P2** critic L1: the क्ष/ક્ષ example "क्षत्रिय" is a caste name; suggest कक्षा (hi, mr) / કક્ષા (gu), see round 7.
- [ ] **P3** critic L2: kn ಷ example spelling "ಷಟ್ಕೋಣ" vs "ಷಟ್ಕೋನ".
- [ ] **P2** profiles, all six: re-translate the keys renamed by the UX review (the English changed):
      `kp.notice.finished` (was `.switched`), `kp.pin.parent2` and `kp.pin.parent.note`, `kp.pin.wait2` (counts down
      every second), `kp.err.state2`, `kp.err.unavailable2`, `kp.retry`, `kp.empty`, `kp.empty.add`, `kp.why.*` (why a
      child cannot start, and who to ask: a child reads them), `kp.switch.body2`, `pc.search.safe` (plain words, no
      "SafeSearch"), `m.done`. Hindi `m.rota.to` is now "तक".
- [ ] **P3** profiles, all six: new `m.f.apps.own` ("Only the apps ticked below"; the manager showed "Their own hours"
      there by mistake).
- [ ] **P3** profiles, all six: `m.lock`, `m.pin`, `m.remove.body`, `m.f.parentpin.hint` now say "parent or teacher"
      (PIN), not "guardian" (consent text keeps "parent or guardian"). Hindi: माता-पिता या शिक्षक.
