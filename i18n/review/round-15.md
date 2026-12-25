# Translation review, round 15

Scope:
- the mr and gu privacy notice and consent documents (b0135fe);
- the consent wording change in en (53444eb, d9c56ce).

## P1: the consent notice changed in en, and the translations were removed

What goes to the dashboard changed:
- safety warnings now stay on the computer;
- the minutes are per app as well as in all;
- the clock-change count is sent.

53444eb and d9c56ce removed the old translations rather than leave a wrong consent text. **Until you add the new
ones, a Tamil, Telugu, Bengali or Kannada parent reads this consent line in English, and a Marathi or Gujarati parent
reads it in Hindi.** Please do these first:

| Catalog | Key | en |
|---|---|---|
| web/www/setup/i18n | `privacy.sent1` | Daily totals only: the minutes used each day (in all and per app), how many times your child asked for help, and how many times the clock was changed. |
| web/www/setup/i18n | `privacy.more1` | Khoj has no company server for your child's data. ... Ask them for their privacy notice. Only on a beta version of Khoj OS, a feedback report goes to the Khoj project when someone presses Send, after seeing all of it. |
| dashboard/i18n | `link.consent.sent` | This dashboard gets daily totals only: ... Safety warnings stay on the computer. Never which websites, the screen, typing or questions. |
| dashboard/i18n | `os.notice.clock.day` | (new key, replaces `os.notice.clock`) |

Keep every "only" and "never". The beta sentence has three conditions: only on a beta version, only when someone
presses Send, and only after seeing the whole report. Keep all three. hi is a good model. All of these are P1 [NR].

## The mr and gu compliance documents

**PRIVACY-NOTICE.mr.md and .gu.md are faithful.**
- They have all eight sections, the same tables (11 data rows, 8 retention rows) and the same rights list.
- Every `[PLACEHOLDER]` is kept in English, and every number and period matches en (35, 400, 24 hours, 30, [7] days,
  1 year).
- Consent (section 3), rights (section 5) and changes (section 8) say exactly what en says, including that
  withdrawing does not affect what was done before, and the complaint route to the Data Protection Board.

Thanks.

To fix:
- **C1 (both, required by round 12).** The first lines say "DRAFT, a template, not legal advice" and "keep both the
  same". They do not say that this is a **draft translation pending lawyer and native-speaker review [NR]**, or that
  **the English version governs if they differ**. Add both lines, in mr or gu and then in English.
- **C2 (CONSENT.md, mr and gu Layer 1).** These are now out of date with 53444eb. They still say the dashboard gets
  "how many times a safety warning was shown". Update them from your new `privacy.sent1` and `privacy.more1`, so the
  document and the screen stay word for word the same.
- **C3 (CONSENT.md, mr and gu Layer 2).** Compared with the en Layer 2, two parts are missing:
  - "Who is responsible": "Ask them for their privacy notice **and grievance contact**". The grievance contact is
    dropped. Under DPDP this is how a parent complains, so put it back. mr "...त्यांची गोपनीयता सूचना आणि तक्रार निवारणाचा
    संपर्क त्यांच्याकडे मागा." gu "...તેમની ગોપનીયતા સૂચના અને ફરિયાદ નિવારણનો સંપર્ક તેમની પાસે માગો."
  - "How long": "**On this computer: 35 days of daily totals.**" is dropped. Only the dashboard's 400 days is given. Add
    it.
  - Also keep the en bold labels (Who is responsible, Family filter, Searches, School computers, How long) and "a DNS
    service".
- **C4 (P3 [NR]).** Layer 1 "PIN (गुप्त स्वरूपात / ગુપ્ત રૂપમાં)" means "in secret form". en is "scrambled", meaning hashed,
  not readable. "बदललेल्या स्वरूपात (hash)" / "બદલેલા રૂપમાં (hash)" is more exact, and setup `pairing.hashnote` uses the
  same idea.

**bn, kn, ta, te:** documents still in progress. Start from the new `privacy.sent1` and `privacy.more1`.
