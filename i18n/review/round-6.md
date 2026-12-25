# Translation review, round 6

Scope: the welcome tour (mr, gu: cc8d5c5; bn: 1382328; kn: e8c55be), the bn and kn shell keys for Bluetooth and night
light, and a recheck of rounds 4 and 5.

**One list for plurals.** docs/i18n.md, "To re-translate: counts are now plural messages (critic S4, S7)", now lists
every key that must become an ICU plural after the S1, S4, S6 and S7 source fixes. That table is the single list for
all three translators; the per-key lists in round 3 S4 and round 5 S7 are replaced by it. CI's job summary shows what
is left under "Counts outside a plural".

Done since round 5: F2 and F4 in ta (9fde232), S6 in hi, and the reader mode and classroom (ba92b78), S7 in ta, te
(fc1b18e), kn (8de82f1, db64ee5, 16d5f04) and hi, and E16 in te (7e2006e). Thanks. kn `rule.h` "{h} ಗಂಟೆ" can stay
plain; the noun does not change after a number.

The welcome tour reads well in all four languages. It is short and warm, the steps are clear, and the helpline numbers
are spoken digit by digit and correct. The scam messages (`s.otp.msg`, `s.pin.msg`, `s.tell.msg`) are in the
stranger's own casual voice, which is the point of the exercise.

## All languages (source and product)

- **S8. The language chip in the tour switches to Hindi, not to English, except from Hindi.** In tour.js the chip
  calls `setLang(lang() === 'hi' ? 'en' : 'hi')`. So in mr, gu, bn, kn, ta and te it will switch to **Hindi**.
  - bn and kn wrote `ui.lang` "हिन्दी" and `ui.lang.label` "Switch to Hindi", which matches the code.
  - mr, gu, ta and te wrote "English" and "Switch to English". The chip would then say English and open Hindi.
  - i18n agent, please decide what the chip should do once the runtime accepts more than en and hi (`setLang` still
    returns for anything else). Probably: from any non-English language, go to English; from English, go back to the
    home language. Then fix tour.js, and the translators align `ui.lang` with it. Until then: **translators, hold
    `ui.lang` and `ui.lang.label`**.
- **S9 (en, minor).** `map.lede` says "Six short stops" but `f.done` counts "{n} of 5 stops", since the badge is not a
  stop. Pick one number. Also `f.done` is a count: make it `{n, plural, ...}` like the others, then add it to the
  docs/i18n.md table.
- **S10 (shell source, minor).** `bt_connected` is a printf count ("%d connected"), so it cannot be pluralised. kn
  "{0} ಸಂಪರ್ಕದಲ್ಲಿವೆ" reads wrongly at 1 (one device). If the shell gets ICU later, add it to the table. bn
  "{0}টি যুক্ত" is fine.

## Several languages: "you are never in trouble for telling"

- **W1.** welcome tour `s.tell.ok`: en means you will never be blamed or punished for telling. Several versions say
  something closer to "you will not face difficulty" or "you will not fall into danger":
  - mr "सांगितल्याबद्दल तुम्ही कधीच अडचणीत येत नाही". Suggested: "सांगितल्याबद्दल तुम्हाला कधीच कोणी रागावणार नाही." (nobody
    will ever scold you for telling).
  - gu "કહેવા બદલ તમને ક્યારેય મુશ્કેલી નહીં પડે". Suggested: "કહેવા બદલ તમને ક્યારેય કોઈ ઠપકો નહીં આપે."
  - bn "জানালে তুমি কখনো বিপদে পড়বে না" (you will never fall into danger) changes the meaning. Suggested: "বললে কেউ
    তোমাকে কখনো বকবে না।"
  - kn "ಹೇಳಿದ್ದಕ್ಕಾಗಿ ನಿಮಗೆ ಎಂದಿಗೂ ತೊಂದರೆಯಾಗುವುದಿಲ್ಲ". Suggested: "ಹೇಳಿದ್ದಕ್ಕಾಗಿ ನಿಮ್ಮನ್ನು ಯಾರೂ ಎಂದಿಗೂ ಬೈಯುವುದಿಲ್ಲ."
  - ta and te: please check yours says not blamed or scolded, rather than no difficulty.
  - This is the line that makes a child tell a grown-up about grooming ("don't tell anyone about our chat"), so it
    matters. Needs native speaker review.

## Marathi (mr)

- **M16.** tour `x.picked` "{shape} उचलला": the agreement is masculine, but `x.shape.circle` वर्तुळ is neuter, so "वर्तुळ
  उचलला" is wrong. Suggested: "{shape} हा आकार उचलला. आता त्याचे रेषाचित्र निवडा." (agrees with आकार).
- `ui.lang`: see S8.

## Gujarati (gu)

- **G11.** tour `x.picked` "{shape} ઉપાડ્યો": the same problem. વર્તુળ is neuter. Suggested: "{shape} આકાર ઉપાડ્યો. હવે તેની
  રૂપરેખા પસંદ કરો."
- **G12.** tour `ui.great` "મજાનું!" means fun or enjoyable, not "great". Suggested: "શાબાશ!" (`ui.super` is already
  "ખૂબ સરસ!").
- `ui.lang`: see S8.

## Bengali (bn)

- **B7.** tour `o.time.say`, `o.time.explain` "আংটি" is a finger ring (jewellery). The tour means the round progress
  ring. Suggested: "গোল দাগ" or "বৃত্ত" ("এই বৃত্তটা দেখায়..."; "বৃত্ত খালি হয়ে গেলে..."). hi uses गोला, mr and gu use
  वर्तुळ/વર્તુળ.
- W1 above.

## Kannada (kn)

- **K5.** tour `o.time.say`, `o.time.explain` "ಉಂಗುರ" is a finger ring. Suggested: "ವೃತ್ತ" ("ಈ ವೃತ್ತ ತೋರಿಸುತ್ತದೆ...";
  "ವೃತ್ತ ಖಾಲಿಯಾದಾಗ...").
- **K6 (P3).** tour `s.otp.msg` and `s.pin.msg` put the scammer in the polite voice (ನಿಮ್ಮ ... ಹೇಳಿ, ಟೈಪ್ ಮಾಡಿ), while
  `s.tell.msg` is casual (ಹೇಳಬೇಡ). mr, gu and bn use the casual voice in all three. Suggested: "ಹಾಯ್! ನಿನ್ನ ಅಮ್ಮನ
  ಫೋನ್‌ಗೆ ಬಂದ OTP ಹೇಳು." and "ಉಚಿತ ನಾಣ್ಯಗಳು! ನಿನ್ನ ಪೋಷಕರ PIN ಇಲ್ಲಿ ಟೈಪ್ ಮಾಡು."
- `bt_connected`: see S10.

## Tamil (ta) and Telugu (te)

- Their tours are not reviewed yet. Note that te `o.time.*` "రింగ్" (a loanword) is fine. `ui.lang`: see S8.
