# Translation review, round 5

Scope: the Kannada dashboard (51fd463), profiles (mr, gu), Help (all six), the plural messages that changed in en after
fc3e3bc (S4), and a recheck of the round 4 items.

The Kannada dashboard is good. The consent, deletion and privacy lines say exactly what en says: daily totals only,
never sites, the screen, typing or questions, and that deletion cannot be undone. `pairing.hashnote` says hashed
("ಬದಲಿಸಿದ (ಹ್ಯಾಶ್ ಮಾಡಿದ) ರೂಪ"), not encrypted. Its section name is "ಕಂಪ್ಯೂಟರ್‌ಗಳು". Round 4 F1, F3 and F5 are done (3edcfde,
454c7e9, 1d7b292, a0017b1). Thanks.

## Still open from round 4

- **F2 (ta).** safety `h.14416.when` still begins "சோர்வாக" (tired). Tele-MANAS is for feeling low or sad. Suggested:
  "நீங்கள் மனம் சோர்ந்து, கவலையாக, பயமாக, மன அழுத்தமாக அல்லது தனிமையாக உணர்கிறீர்கள்." ("மனம் சோர்ந்து" = low in spirit;
  bare "சோர்வாக" reads as physically tired.)
- **F4 (ta).** safety `h.1930.when` "யாராவது உங்களை மிரட்டுகிறார்கள்" reads as plain threats. en's case is blackmail
  (threatening to share photos or messages unless paid). Suggested: "...அல்லது பணம் கொடுக்காவிட்டால் உங்கள் படங்களையோ
  செய்திகளையோ பகிர்வதாக யாராவது மிரட்டுகிறார்கள்." Needs native speaker review for length.
- **S6 (hi, source).** safety `w.continue.body` still says "खोज 30 मिनट तक...". Rule 6: the product name stays "Khoj".
  Replace with "Khoj 30 मिनट तक इस साइट के बारे में फिर चेतावनी नहीं देगा।" (mr and gu fall back to this line.)

## All languages

- **S7. Counts that en now writes as plurals (fc3e3bc) are still plain `{n}` in the translations.** This passes CI,
  because placeholder names still match, but 1 then reads as a plural. Most important is the PIN line:
  - setup `err.pin_wrong_left`: kn "ಇನ್ನೂ {n} ಪ್ರಯತ್ನಗಳಿವೆ", ta "{n} முயற்சிகள் உள்ளன", te "{n} ప్రయత్నాలు మిగిలి ఉన్నాయి", mr
    "{n} प्रयत्न बाकी आहेत" all read wrongly at 1, which is the last try before the wait. Use
    `{n, plural, one {...} other {...}}` as hi does. For example te
    `{n, plural, one {ఇంకా # ప్రయత్నం మిగిలి ఉంది} other {ఇంకా # ప్రయత్నాలు మిగిలి ఉన్నాయి}}`, kn
    `{n, plural, one {ಇನ್ನೂ # ಪ್ರಯತ್ನವಿದೆ} other {ಇನ್ನೂ # ಪ್ರಯತ್ನಗಳಿವೆ}}`, ta `{n, plural, one {இன்னும் # முயற்சி உள்ளது}
    other {இன்னும் # முயற்சிகள் உள்ளன}}`, mr `{n, plural, one {# प्रयत्न बाकी आहे} other {# प्रयत्न बाकी आहेत}}`.
  - The same applies to setup `rule.h`, `rule.m` and `rule.blockedN`. For example te "{h} గంటలు" gives "1 గంటలు"; it should
    be `{h, plural, one {# గంట} other {# గంటలు}}`.
  - It also applies to the `@staged` keys in books (`books.ready`, `get.part`, `get.downloading`, `get.doneerr`,
    `get.imported`), dashboard (`ago.days`, `groups.members`, `chart.daily.title`, `chart.subjects.title`,
    `col.time.range`, `os.use.total`, `help.search.count`) and shared (`time.warn`). For example kn
    `help.search.count` "{n} ಮಾರ್ಗದರ್ಶಿಗಳು ಸಿಕ್ಕಿವೆ".
  - gu and bn: one `other` form is fine where the noun does not change (gu "{h} કલાક", bn "{h} ঘণ্টা"). You can still
    wrap them as `{h, plural, other {# ঘণ্টা}}` so the next en change does not drift.
  - hi, i18n agent: hi `rule.m` and books `get.downloading` are also still plain. hi dashboard `ago.days` and the other
    staged keys are plain too.
- **Product note (not a translation fix).** The Parent corner's Letters app offers Hindi and English letters only. So a
  gu, bn, ta, te or kn family gets the UI in its own script but no letters in it. Worth a follow-up issue.

## Marathi (mr)

- **M14.** help `intro`, `none`, `count`, `count1` use "माहितीपुस्तिका" for "guide". That is a booklet or manual, and
  formal. "मार्गदर्शक" is the usual word, or the plain "माहिती" ("वापरण्याबद्दल छोटी माहिती"). Needs native speaker
  review.
- **M15.** profiles: "Parent corner" as "पालकांचा कोपरा" is literal. It is fine if it is used consistently. Needs native
  speaker review (P3).

## Gujarati (gu)

- **G10.** profiles: "Parent corner" as "વાલીનો ખૂણો" is literal, the same as M15. Needs native speaker review (P3).
  Otherwise profiles is clean.

## Telugu (te)

- **E16.** help `results` "వెతుకులాట ఫలితాలు": the glossary noun for search is శోధన. Use "శోధన ఫలితాలు".

## Tamil (ta)

- F2 and F4 above.
