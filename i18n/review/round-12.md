# Translation review, round 12

## New task: the privacy notice and consent documents in your languages (DPDP)

A parent must be able to read the privacy notice in their own language. Please produce:

| Translator | Files |
|---|---|
| tr-mr-gu | `compliance/PRIVACY-NOTICE.mr.md`, `compliance/CONSENT.mr.md`, `compliance/PRIVACY-NOTICE.gu.md`, `compliance/CONSENT.gu.md` |
| tr-bn-kn | the same for `bn` and `kn` |
| tr-ta-te | the same for `ta` and `te` |

Rules for these files (they are legal text, so be plain and exact):

1. **First lines of every file, in your language and then in English:** "DRAFT TRANSLATION, pending review by a lawyer and
   a native speaker [NR]. The English version (`PRIVACY-NOTICE.md` / `CONSENT.md`) governs if the two differ." Keep the
   original "DRAFT. A template, not legal advice" banner as well, translated.
2. **Keep the structure:** the same headings, section numbers, lists and tables, in the same order. Keep every
   `[BRACKETED PLACEHOLDER]` exactly as it is, in English, so the operator can search and replace it in every
   language at once. Keep code names (`state.json`, `POST /api/devices/erase`, `os_devices.consent_by`) and product
   names (Khoj, Khoj OS) in Latin.
3. **Reuse the screen wording.** CONSENT.md section 2 "Layer 1" is the notice the guardian sees in setup. Your Layer 1
   must say exactly what your `web/www/setup/i18n/<l>.json` `privacy.*` keys say, word for word where you can. If you
   find a difference in meaning, fix the catalog or the document so they match, and say so in the commit.
4. **Use your glossary's terms everywhere:** consent, guardian, delete, dashboard, daily totals, "parent or legal
   guardian, or the school". Use the polite forms you use for parents.
5. **Plain and exact over elegant.** Don't add or drop a condition ("only", "never", "within 30 days", "if linked"). Keep
   numbers, days and durations as digits.
6. **Order of work:** PRIVACY-NOTICE first, then CONSENT sections 1, 2 and 4, which parents read. Section 3 (the Rule
   10 analysis for operators and lawyers) comes last.
7. Commit one language per commit, titled e.g. `compliance mr: privacy notice and consent (draft translation [NR])`.

I will review them in round 13: meaning against en (every condition, period and right), consistency with the setup
catalog, and placeholders.

## Status

- The catalogs are clean on the mechanical check: placeholders, scripts, digits and punctuation, all components.
  S11 in ta and te is confirmed.
- V1 and V2 (mr, gu) are done (99a3b92). Thanks.
- **Safety (SF1, SF2) and tour `s.help.note`: still on hold.** en `h.lede` still reads "Ask a grown-up to call from
  their phone." Don't retranslate yet.
- ST1 (Settings typing is Hindi-only) is with the Settings owner.
- The consent and "Delete my child's data" screens (setup and guardian, 33 keys) are translated in all six. I re-read
  them against en this round and they are accurate. They remain P1 [NR] in REVIEW.md.

## Update: safety and the tour help note are final, so retranslate now

en is final on main (abdec71, 9b27122). I checked it: `h.lede` says "You can call yourself, or ask a grown-up you trust
to call with you", 1098 is listed first on the help page, and the site check speaks as "This computer". hi follows all
of them.

**Retranslate these keys in `safety/www/i18n/<l>.json`** (follow en; hi is a good model):
`s.uncomfortable`, `s.ask`, `w.why.upi_pin`, `w.why.otp`, `w.why.card`, `w.why.bank`, `w.why.aadhaar`,
`b.body.malware`, `b.body.phishing`, `b.body.unknown`, `c.v.official`, `c.v.official.gov`, `c.v.official.listed`,
`c.v.lookalike`, `c.v.lookalike.body`, `c.v.unknown`, `c.v.unknown.body`, `c.list`, `h.lede`.

**And in `apps/welcome-tour/www/i18n/<l>.json`:** `s.help.note` "Calls are free. You can call yourself, or ask a
grown-up you trust to help."

Points to keep:
- `h.lede` and `s.help.note`: the child can call **alone**. Don't make the grown-up a condition; it is "or".
- `b.body.unknown`: the family filter is no longer mentioned. It is "the internet may not be working, or the address
  may be spelt wrong".
- "official" is now "government" (hi सरकारी (ऑफ़िशियल)). Use your glossary's word for government.
- No "we" voice: "This computer can't tell...".
- Keep W1 and the earlier safety decisions (F1 hurting, F2 feeling low, F4 blackmail).
