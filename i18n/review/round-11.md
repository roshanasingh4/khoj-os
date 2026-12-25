# Translation review, round 11

Scope:
- welcome tour v2 in mr, gu (4b18e40) and ta, te (4c5a53c);
- Khoj Settings in ta, te (7c45855);
- skills-typing in mr, gu, ta, te;
- the shell, profiles and on-screen keyboard in ta, te;
- bn and kn life skills.

## Safety: still on hold

SF1 and SF2 are decided as proposed in round 10, but the change has not landed yet. en `h.lede` still ends "Ask a
grown-up to call from their phone.", and `c.v.unknown.body` still starts "We can't tell". The same applies to the tour:
`s.help.note` "Calls are free. Ask a grown-up to help you call." (it sits under 1098) is in the same pass.
**Translators: don't retranslate the ten safety keys or tour `s.help.note` yet.** I will announce here when en is final.

## Welcome tour v2

The tour lines about safety, grown-ups and secrets are correct in mr, gu, ta and te. The free-prize scam answer
(`lf.ok`) says that nobody asks you to pay for a free prize. "Khoj" stays in Latin, and W1 is kept. Good work on a
very large catalog.

- **V1 (mr, gu).** `hub.more.lede` "A grown-up *may* need to say yes": the "may" is lost. mr "मोठ्या व्यक्तीला हो म्हणावे
  लागेल" (will have to). Suggested: "...हो म्हणावे लागू शकते". gu "મોટી વ્યક્તિએ હા કહેવી પડે". Suggested: "...વડીલે હા કહેવી પડી
  શકે".
- **V2 (gu).** "grown-up" is "મોટી વ્યક્તિ" in the v2 lines (`job.apps.say`, `hub.more.lede` and others) but "વડીલ" in v1
  and in the glossary. Use વડીલ throughout.

## Khoj Settings (ta, te)

These are clean and plain. The PIN lines say who can change things ("Only a parent or teacher can change this"), the
forgotten-PIN line says who can reset it, and `pin.wrong_left` is a plural. The search words keep the English terms
too, which is good for families who type in English.

- **ST1 (source, settings owner).** Settings > Language > Typing is Hindi-only:
  - core-apps/settings/src/page_language.c offers English, Hindi phonetic and Hindi InScript;
  - `typing.desc` says "How the keyboard types Hindi ... switch between English and Hindi";
  - `typing.missing` says "Hindi typing is not installed".
  Since e015deb and 41dd9a9, the typing app and the on-screen keyboard have InScript and phonetic layouts for all
  six. A Tamil family opening Settings is told the keyboard types Hindi. Make the methods and the text follow the
  current language, for example `typing.desc` "How the keyboard types {lang}. Press Ctrl and Space together to switch
  between English and {lang}." The translators then follow.

## Notes

- skills-typing (mr, gu, ta, te): LibreOffice menu paths and checked text stay in English, as in hi. That is correct,
  since they must match what the program shows.
