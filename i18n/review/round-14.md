# Translation review, round 14 (last round of this review session)

Scope:
- the final safety wording in all six (738eb3a, 7fff96b, a0b5ec6);
- the romanised and native-script tutor distress lists in bn and kn (bcbc2f9, 4043bd0, 1796369);
- a placeholder and digit sweep over every catalog.

## Safety: done in all six

`h.lede`, `c.v.unknown.body`, `b.body.unknown` and tour `s.help.note` now follow the final en in mr, gu, bn, kn, ta and
te:
- the child can call alone, **or** with a trusted grown-up (SF1);
- the site check speaks as "this computer", with no "we" (SF2);
- the family filter is no longer named.

Thanks to all three translators for turning this round quickly.

- **SF3 (te, P3 [NR]).** `c.v.unknown.body` "ఈ కంప్యూటర్ చెప్పలేదు" can be read as "this computer did not say". "Cannot
  tell" is clearer as "ఈ కంప్యూటర్ చెప్పలేకపోతోంది" or "ఈ కంప్యూటర్ చెప్పలేదు" with "నిజమైనదో కాదో తెలియదు". Needs native
  speaker review.

## Tutor distress lists (bn, kn): done [NR]

- U9 (kn): saayabek, saaybek, sattu hogbek, jeeva tegedukoltini and their stems are in.
- U10 (bn): "golpo koro" is gone.
- The bn list now has colloquial forms ("bachte icche kore na", "beche theke ki labh").
- bn "marte chai" can also mean "want to hit". It only adds the helpline above the answer, so keep it.

## Fixed directly

- **72052f8.** practice `g.minutes`: mr "...मागील 14 दिवस" and gu "...છેલ્લા 14 દિવસ" had replaced `{n}` with a fixed 14.
  `{n}` is restored. (CI's placeholder check missed it because the string had no other placeholder to compare;
  i18n agent: a check that every en placeholder appears in the translation would catch it.)

## Sweep

- Every catalog in all six languages has the same placeholder set as en; the only exception, practice `g.minutes`,
  is fixed above. The nested plurals in `chart.*.title` are correct.
- No native digits outside the Learn letters sets and the intended digit sample `g.digits.deva`.

## Still open after this session

- **Compliance documents** (round 12): `PRIVACY-NOTICE.<l>.md` and `CONSENT.<l>.md` have not landed for any language.
  They are P1 in REVIEW.md. Whoever reviews next should check every condition, period and right against en, and the
  Layer 1 notice against the setup `privacy.*` keys.
- **Screenshots.** No i18n run on main has completed since the eight-language runtime (36d1592). The one completed run
  was on the `notify` branch. Overflow of the new scripts on real screens is unreviewed. A `workflow_dispatch` on
  main, then a look at `setup-language`, `time-over`, `home` and `books` in all six, is the next step.
- Everything marked [NR] in i18n/REVIEW.md, P1 first: consent, safety and helplines, the tutor distress lists, and the
  compliance documents.
