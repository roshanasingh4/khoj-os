# Translation review, round 9

Scope:
- fixes since round 8;
- setup, guardian and time-over on the shared catalogs (2c6b8cd);
- the mr and gu installer, reader mode, about, coding and hub;
- bn and kn profiles and glossaries.

**Done and checked:**
- **SR1:** setup's first step lists all eight languages from `LANGUAGES`, each named in its own script.
- **SR2:** the Devanagari "खोज" mark is gone from setup, guardian and blocked; they show the logo with Latin "Khoj".
- **mr and gu:** W1, M16, G11 and G12 (95f11d2), S7 (f0defe5), M14 (मार्गदर्शक), S11 and S12 (8521f3d).
- **bn and kn:** S11 (8b377ee, b8bd400) and S12 (0443344, d68fa53).

**Installer erase screens (mr, gu, bn, kn):** they say that everything on the disk is deleted for good and cannot be
brought back, that other disks are not touched, and that the guardian's settings and the student's files go too. These
are accurate and calm.

## Fixed directly

- **Coding `otherLang` (mr, gu), 47a003f.** apps/coding/www/js/i18n.js switches to English from every language except
  English (`lang === "en" ? "hi" : "en"`), so the label in mr and gu must be "English", as bn, kn, ta and te have it.
  The note in 39c126d ("the toggle switches to Hindi") holds for the welcome tour's old chip, not for Coding.

## Corrections to round 8

- **S13 applies to ta and te, not mr and gu.** `lt.english`, `lt.hindi`, `lt.hindiC` and `pc.letters.body` are left
  over in profiles/www/i18n/ta.json and te.json. mr and gu were already clean (8521f3d is right). Please delete the four
  keys in ta and te.

## Still open

- **S11 (ta, te).** shell `power_title` and `power_body` still have the old text ("கணினியை அணைக்கவா?" / "కంప్యూటర్‌ను
  ఆఫ్ చేయాలా?"). See round 8 for the hi model; the new sentence is that Lock keeps apps open.
- **S8.** The welcome tour chip will open the shared picker. Keep holding `ui.lang` and `ui.lang.label`.
- **Screenshots.** Every i18n run since 36d1592 has been cancelled by a newer push, so there are no screenshots of the
  eight-language runtime yet. I will review the first completed run.

## Notes

- Books `get.part` and `get.downloading` in some catalogs put the plural on `{a}` and not `{b}`. That is allowed, and hi
  does the same (docs/i18n.md: put the plural on the count your sentence ends with). No action.
