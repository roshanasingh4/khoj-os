# Translation review, round 7

Scope:
- the welcome tour in ta and te;
- the romanised tutor phrases for ta and te (4bac12e);
- the new ta and te shell, shared and installer keys (7ec5dcf);
- reader mode, About this computer and Coding in bn and kn;
- the Learn letters sets in the Parent corner (fa1e159).

The round 5 product note (Letters in Hindi and English only) is closed by fa1e159. Thanks.

Checked and fine:
- installer `erase.khoj` (ta, te) says the guardian's settings and the student's files will be erased too, with
  "maybe" kept;
- the ta and te `.latn` refusal markers are anchored on the refusal template, as U6 asked;
- the ta and te tour scam messages are in the stranger's casual voice;
- the ta and te tour helpline numbers are spoken digit by digit.

## All languages

- **R1. reader mode `rm.unit.syllable`.** en is "Syllable (अक्षर)": the Devanagari gloss is there for English readers of
  Hindi text. bn "অক্ষর (अक्षर)", kn "ಅಕ್ಷರ (अक्षर)", ta "அசை (अक्षर)" and te "అక్షరం (अक्षर)" copied the Hindi
  gloss. Drop it: "অক্ষর", "ಅಕ್ಷರ", "அசை", "అక్షరం". (hi already writes only "अक्षर".)
- **R2. About `about.debian.count`.** bn and kn made it a plural message, and en, ta and te keep it plain. Either is
  fine, since the count is always in the hundreds. No action unless CI complains.
- **W1, ta and te.** tour `s.tell.ok` ta "சிக்கலில் மாட்ட மாட்டீர்கள்" and te "ఇబ్బందిలో పడరు" mean "you won't get
  into trouble". Both are close to en. Keep them unless a native speaker feels they read as "difficulty" and not
  "blame". Needs native speaker review.

## Learn letters (`profiles/www/p/letters-data.js`; items for i18n/REVIEW.md's letters section)

- **L1 (hi, mr, gu; P2).** The example word for क्ष / ક્ષ is "क्षत्रिय / ક્ષત્રિય", a caste name. Old primers used it,
  but a product for every family should not teach a letter with a caste. Suggested: hi "कक्षा" (classroom,
  `kaksha`), mr "कक्षा" or "क्षितिज" (horizon, `kshitij`), gu "કક્ષા". Needs native speaker review.
- **L2 (kn).** ಷ "ಷಟ್ಕೋನ": the usual Kannada spelling is "ಷಟ್ಕೋಣ" (ಣ), as in te "షట్కోణం" and gu "ષટ્કોણ".
  Needs native speaker review.
- **L3 (hi; P3).** ठ "ठठेरा" (a metalsmith) is old-fashioned and hard to picture. Current primers use it, so keep it
  unless a reviewer has a better word.
- **L4 (te, kn).** The digits question in REVIEW.md: most state-board Class 1 books in AP, TS and Karnataka teach 1 to
  10 in international digits, with the native digits as a side lesson. The native digits are fine as long as the
  word and the international digit sit beside them, as `'1 okati'` does. Needs native speaker review.

## Tamil (ta)

- The tour is good. `ui.lang` and `ui.lang.label`: hold for S8 (round 6).

## Telugu (te)

- **E17.** tour `s.h.14416` "బాధలు, భావాల గురించి": బాధలు means sorrows or pains. en says worries. Suggested:
  "ఆందోళనలు, భావాల గురించి మాట్లాడటానికి" (also `s.h.14416.say`). Needs native speaker review.
- **E18 (P3).** tutor `tutor.distress.latn`: "chanipoyi" is a prefix of "chanipoyina" (who died) in history questions
  ("Gandhi chanipoyina roju"). That shows the helpline above a normal answer. It is harmless, since the answer is still
  given (server.go only adds the helpline), but a little alarming. Consider dropping "chanipoyi" and keeping the
  first-person forms (chanipota, chanipovalani). ta "sethu poga" is fine.
- `ui.lang`: hold for S8.

## Bengali (bn) and Kannada (kn)

- Reader mode, About and Coding: clean apart from R1.
