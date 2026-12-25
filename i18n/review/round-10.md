# Translation review, round 10

Scope:
- fixes since round 9;
- requests (ta, te, mr, gu); profiles after the UX review (71bb1ce) in mr and gu;
- the safety wording change in en and hi (067a9c4);
- welcome tour v2 (b241ded).

**Done and checked:**
- **S8:** the tour chip now names the current language in its own script and opens the eight-language picker; it
  never toggles. `ui.lang` is now "Language" (mr भाषा, ta மொழி, bn ভাষা), and `ui.lang.label` is gone. Translators:
  S8 is closed, and the hold is over.
- **S11** in ta and te (ae186ea): "முதலில் உங்கள் வேலையைச் சேமியுங்கள்" / "ముందుగా మీ పనిని సేవ్ చేయండి", and Lock keeps apps
  open.
- **S13** in ta and te (a9b81de).
- **Profiles mr and gu** (448e08b): the new "why a child can't start" lines are short, warm and say whom to ask; the
  countdown and errors are plain. Good.
- **Requests in ta, te, mr and gu** (7d12f82, b1d46d8, 2bc30b2):
  - the consent line says only the site's name is sent and nothing else is shared;
  - there is no "we" voice;
  - "Not now" is consistent across the child screens, the inbox and the rules;
  - "Approved by {name}" reads naturally.

## Safety: hold until the en wording settles

067a9c4 rewrote these keys in en and hi: `s.ask`, `w.why.upi_pin`, `w.why.otp`, `w.why.card`, `w.why.aadhaar`,
`b.body.malware`, `b.body.phishing`, `b.body.unknown`, `c.v.unknown.body` and `h.lede`. All six translations are
stale. I have raised two points about the source with the coordinator:
- **SF1 (P1).** `h.lede` now ends "Ask a grown-up to call from their phone." for every helpline. Childline 1098 is for
  a child to call themselves, including when the grown-up at home is the problem. Suggested: "...at any time. You can
  call yourself, or ask a grown-up you trust to call with you."
- **SF2.** `c.v.unknown.body` "We can't tell if this site is real." brings back the "we" voice. Suggested: "This
  computer can't tell if this site is real."

Translators: retranslate these ten keys once en is final. The rest of the new en wording is good to follow: "Press 'Go
back'" and "You don't need to do anything" are clear, calm instructions.

## Welcome tour v2 (b241ded)

v2 adds about 190 keys per language: a 10-minute first day in the real apps, a lesson a day, tips, Explore Khoj and
lab mode. The 150 keys from v1 are kept. CI lists the missing keys. Keep the decisions from rounds 6 and 7:
- W1: not scolded for telling;
- a circle, not a finger ring;
- the scam voice is casual, the tour voice warm and polite (bn তুমি);
- helpline numbers spoken digit by digit.

## Notes

- 41dd9a9 and e015deb add on-screen and typing layouts (InScript and phonetic) for all six. These are layouts, not
  catalog text, and they need a native typist to check them, especially the phonetic mappings. I have added them to
  REVIEW.md.
