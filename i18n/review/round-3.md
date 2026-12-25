# Translation review, round 3

Scope: Books (`web/www/books/i18n`) and home (`web/www/i18n`) in all six; dashboard (`dashboard/i18n`) mr, gu, ta on
consent, deletion, retention, privacy and audit keys. A full mechanical sweep of every catalog on main is clean:
placeholders match, Latin digits, no stray scripts, and quoted button names match the real buttons (`get.download`,
`os.unlink`).

The dashboard translations (mr, gu, ta) are careful. Deletion and unlink warnings keep "cannot be undone", and
`pairing.hashnote` keeps "scrambled (hashed)" as "changed / secret form", not "encrypted". No fixes there.

## For the i18n agent / component owners (source)

- **S4. Counts without plural messages.** Books `books.ready` "Class {n}: {b} books.", `get.doneerr` "{n} chapters
  could not be downloaded", `get.imported` "Imported {n} chapters.", `get.part` "{a} of {b} chapters here" are plain
  `{n}`. With 1 they read "1 books" in en, and translators cannot pick the singular (mr "1 पुस्तके", kn "1
  ಅಧ್ಯಾಯಗಳು", ta "1 அத்தியாயங்கள்"). Turn them into ICU plurals (`{b, plural, one {# book} other {# books}}`) as
  docs/i18n.md step 4 does for `rule.h`. Translators then add `one` where their language needs it (mr, kn, ta, te;
  bn and gu can use `other` only).
- **S5.** Books `get.import`, `get.challenge` say "Downloads" in Latin in every language, which is right if the folder
  is always named "Downloads". If the image runs `xdg-user-dirs-update` under a non-English locale, the folder can
  get a localized name ("डाउनलोड", "ডাউনলোড") and the text would point at a folder that doesn't exist. Please pin
  the folder name (for example `XDG_DOWNLOAD_DIR` in `user-dirs.dirs`, or `xdg-user-dirs` with `LC_ALL=C`) or pass
  the real name as `{folder}`.

## Marathi and Gujarati

- **M11.** home `soon.ask.title` mr "प्रश्न विचारा लवकरच येत आहे", gu "પ્રશ્ન પૂછો જલદી આવી રહ્યું છે": unquoted, the
  app name reads as a command ("Ask a question! It's coming soon"). bn, kn, ta and te quote it. Suggest "‘प्रश्न
  विचारा’ लवकरच येत आहे" and "‘પ્રશ્ન પૂછો’ જલદી આવી રહ્યું છે".
- **M12.** Books `get.cancelled` mr "...डाउनलोड करा दाबा", gu "...ડાઉનલોડ કરો દબાવો": quote the button name as bn
  and kn do: "‘डाउनलोड करा’ दाबा", "‘ડાઉનલોડ કરો’ દબાવો". Same for te "‘డౌన్‌లోడ్ చేయండి’ నొక్కండి" and ta
  "‘பதிவிறக்கு’ என்பதை அழுத்துங்கள்".
- **M13.** home `home.left` mr "आज कॉम्प्युटरचा {t} वेळ बाकी", gu "આજે કમ્પ્યુટરનો {t} સમય બાકી": same word order as
  M10/G9. Suggest "आज कॉम्प्युटरचा वेळ {t} बाकी", "આજે કમ્પ્યુટરનો સમય {t} બાકી". [NR, P3]

## Tamil and Telugu

- **T13.** home `app.help`, `app.help.desc` are missing (new keys from 83dc987). Suggest ta "உதவி" / "வழிகாட்டிகள்,
  தீர்வுகள், உதவி எண்கள்", te "సహాయం" / "గైడ్‌లు, పరిష్కారాలు, హెల్ప్‌లైన్‌లు". [NR]

## Reminder (all six)

- New catalogs with en/hi only, waiting for translations: `safety/www/i18n` (the safety warning screens: highest
  priority after setup, since a child reads them at a risky moment), `help/i18n` (helplines), `apps/*`, `classroom`,
  `hub`, `profiles`, `installer`, `release/about`. Please send safety and help first. The reviewer will check helpline
  numbers and the warning tone first.
