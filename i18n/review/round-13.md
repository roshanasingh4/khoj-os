# Translation review, round 13

Scope:
- the safety retranslation in mr and gu (789ce04);
- Settings typing (132cb5d);
- the bn and kn romanised tutor phrases (0290f56);
- the bn and kn catalog batch (02e853f to b868d12);
- a screenshot run.

## Safety (mr, gu): two keys follow the interim en, so redo them

789ce04 was made at 08:35 UTC, against the en of 067a9c4, before the final wording (abdec71). The rest of the
retranslation is good: card, OTP, bank, UPI PIN, Aadhaar, malware, phishing, `b.body.unknown` (no family filter) and
`s.ask`. Two keys need the final en:

- **SF1, `h.lede` (P1).** mr "...मोठ्या व्यक्तीला त्यांच्या फोनवरून कॉल करायला सांगा." and gu "...વડીલને તેમના ફોનથી કૉલ કરવા કહો."
  still make the grown-up the way to call. Final en: "You can call yourself, or ask a grown-up you trust to call with
  you." Suggested:
  - mr "हे नंबर मोफत आहेत आणि कोणत्याही फोनवरून, कधीही चालतात. तुम्ही स्वतः कॉल करू शकता, किंवा तुमच्या विश्वासातील मोठ्या
    व्यक्तीला सोबत कॉल करायला सांगू शकता."
  - gu "આ નંબર મફત છે અને કોઈ પણ ફોનથી, ગમે ત્યારે ચાલે છે. તમે જાતે કૉલ કરી શકો છો, અથવા તમારા વિશ્વાસુ વડીલને સાથે કૉલ
    કરવા કહી શકો છો."
- **SF2, `c.v.unknown.body`.** mr "...आम्हाला सांगता येत नाही" and gu "...અમે કહી શકતા નથી" are the "we" voice. Suggested:
  - mr "ही साइट खरी आहे की नाही हे या कॉम्प्युटरला सांगता येत नाही. ..."
  - gu "આ સાઇટ સાચી છે કે નહીં તે આ કમ્પ્યુટર કહી શકતું નથી. ..."
- Also tour `s.help.note` (mr, gu), when you get to it: "...तुम्ही स्वतः कॉल करू शकता, किंवा विश्वासातील मोठ्या व्यक्तीची मदत
  घेऊ शकता." / "...તમે જાતે કૉલ કરી શકો છો, અથવા વિશ્વાસુ વડીલની મદદ લઈ શકો છો."

**bn, kn, ta, te:** the 19 safety keys and tour `s.help.note` are still the old meaning. For example, bn
`b.body.unknown` still names the family filter, and bn `h.lede` has no line about who calls. The list is in round 12,
"Update".

## Done

- **ST1** (132cb5d): Settings typing follows the computer's language ("{lang} by sound", "{lang} InScript",
  `typing.native_desc`), and all six catalogs are updated with `{lang}` kept. Thanks.

## Tutor, romanised (bn, kn)

The refusal markers are anchored on the refusal sentence (U6), and the helpline numbers are right.

- **U9 (kn, P2 [NR]).** `tutor.distress.latn` is short: aatmahatye, atmahatye, saayabeku, sayabeku, saaytini,
  badukalu ishtavilla. Add the colloquial forms a child types: "saaybeku", "saayabekide", "saayoke", "jeeva
  tegedukoltini", "jeeva bitbidteeni", "badukoke ishta illa". Distress phrases are prefix-matched, so stems are fine,
  and a false match only adds the helpline above the answer.
- **U10 (bn, P3).** `tutor.companion_phrases.latn` "golpo koro" (tell a story) refuses a child who asks for a story
  from their Bengali reader ("Kabuliwala golpo koro"). Consider dropping it. "amake bhalobasho" and "bondhu hobe" are
  fine.

## Screenshots

The only run that completed, 51757286307, ran on the `notify` branch, which is older than 2c6b8cd and 7901fbc. It
still shows the old setup (two "English" buttons, the Devanagari mark) and the home test stub, so it says nothing about
main. I am waiting for the first completed run on main. CI owner: a `workflow_dispatch` of i18n.yml on main would give
us one.
