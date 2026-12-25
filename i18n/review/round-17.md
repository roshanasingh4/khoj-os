# Round 17: overflow screenshots, runtime with all eight languages (run 51759915417, f948abb)

These are the first screenshots taken after the CI fix in bcd8c2b. One overflow row was reported, for ta.
Everything below comes from the harness, not from the catalogs.

1. **H1 (harness, P2). The six new languages are still rendered in English and then swapped.**
   `i18n/overflow/overflow.spec.js` sets `native` only for en and hi. For the other six it loads the page in English
   and replaces every text that matches an English message. Messages with placeholders stay in English. That is why
   time-over shows "You can use it again tomorrow at 10:37 AM." in kn, ta and the rest, and why te home shows
   "Friday, 25 December". Both are rendered correctly in hi, and `b.next`, `b.tomorrow` and `time.*` are present and
   correct in all six setup catalogs. The runtime has accepted all eight languages since 36d1592, so the spec can
   render every locale natively (`native = true`, with `language: loc` and `khoj.lang = loc`) and drop `swapToLocale`.
2. **H2 (harness). The ta setup-language overflow is not real.** The swap also changed the "English" tile to
   "ஆங்கிலம்", because en has a message "English". That widened the grid, and the tiles ran off both sides at
   390px (`span.choice-title.lang-name`). In the product the tile reads "English" (hi shot: no overflow). It goes
   away with H1.
3. **H3 (check after H1).** In the swapped ta shot, বাংলা and ગુજરાતી use a thin fallback face; in hi they are bold
   Noto. This is probably the page `lang=ta` set by the swap. Recheck once rendering is native. Each `.lang-name`
   should carry its own `lang` so it gets its script's font.
4. **Catalog-side the screens are clean.** Across all six at 390x844 and 1024x600, the translated text on
   setup-language, guardian-pin, books, home and time-over fits. No clipping, no ellipsis, no raw keys.
