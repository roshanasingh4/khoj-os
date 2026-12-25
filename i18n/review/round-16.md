# Translation review, round 16 (closing)

## Compliance documents, bn, kn, ta and te

`PRIVACY-NOTICE.{bn,kn,ta,te}.md` and `CONSENT.{bn,kn,ta,te}.md` (from 81b1aa7) pass the checks of round 12:

- **Banner:** "draft translation, pending a lawyer and a native speaker [NR]; the English version governs" is there in
  the language and in English, in all eight files.
- **Structure:** all eight sections; 13 data rows; 8 retention rows; 6 rights.
- **Placeholders and numbers:** every `[PLACEHOLDER]` is kept in English. Every number and period matches en: 35, 400,
  24 hours, [30], [7] days, [1 year], 2023.
- **Meaning, checked line by line:**
  - Rights: see, correct, delete, withdraw at any time, nominate, and complain to the Data Protection Board of India
    if not resolved.
  - "Withdrawing does not affect what was done before" is kept in all four.
  - "We answer within [7] days, grievances within the time the Rules set" is kept.
  - "Changes: we tell you first and ask for consent again for any new use" is kept.
- **CONSENT Layer 1** follows the new en (53444eb): help count and clock-change count are sent, and safety warning
  screens and blocked sites stay on the computer. **Layer 2** keeps "privacy notice and grievance contact" and "on this
  computer: 35 days".
- **te** writes the operator as "ఈ సంస్థ" (this organisation) instead of "we", consistently, defined in section 1. That
  is fine: the "no we" rule is for product screens, and in the operator's own notice either form works.

These are drafts, so all eight files stay P1 [NR] in REVIEW.md, for a lawyer and a native speaker.

## Next work for the translators (after this session)

UX round 2 changed the en and hi meaning of these. Retranslate them in all six:
- hub: the PIN errors and "Phones in class";
- classroom: `d.join` and `quiz.join`;
- skills-typing: `office.lede`;
- life skills: the trap text and the delete and undo text.

b4c8e3c writes the product name as Latin "Khoj OS" in Hindi too (settings, recovery menu, README, guide). Keep
"Khoj" and "Khoj OS" in Latin everywhere (rule 6). mr and gu fall back to hi, so they now get the Latin name on
untranslated keys too.
