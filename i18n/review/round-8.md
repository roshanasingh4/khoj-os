# Translation review, round 8

Scope:
- fixes since round 7;
- the shell in eight languages (3781131);
- the Learn letters changes (e955b5c);
- the first overflow screenshots I could download: run 51751066594 on 8af4a4e, 07:55 UTC. That run is from before the
  eight-language runtime (36d1592), so most of what it shows is fallback.

Done since round 7:
- W1 in bn, kn (8b65c31, 1930cea), ta and te (090477a);
- B7 and K5 (time circle), K6 (casual scam voice);
- R1 in all four (c8d9e6f, a51f616, 7fa8e4c);
- E17 and E18 (7fa8e4c);
- L1 and L2 (e955b5c): the examples now use no caste, religion, god or person names in any language;
- S10 in the source: `bt_connected` is a plural message now.

Thanks.

S8: the coordinator's decision is that the tour's chip opens the shared eight-language picker. I will check it when
that lands. Translators: keep holding `ui.lang` and `ui.lang.label`; they will probably change meaning.

## Screenshots (run 51751066594)

- `overflow-<locale>.tsv` is empty for every locale: no text overflowed on any screen.
- `home-*` shows a test stub ("Khoj home (test stub)"), and `books-1024x600` is "not found" in kn. So those two
  screens were not really tested. CI owner: point the Playwright pass at the real pages.
- **SR1 (source, setup, P1 for the new languages).** `setup-language` offers only English and Hindi. In te, both
  buttons show "English", and the title is half Telugu, half Hindi ("మీ భాషను ఎంచుకోండి / अपनी भाषा चुनें"). The cause
  is web/www/setup/index.html: the first step is hard-coded as a two-button en/hi screen (lines 31 to 41). A Tamil
  parent's first screen should offer all eight, each in its own script. The coordinator's shared picker (S8) is the
  natural fix.
- **SR2 (design question).** The wordmark "खोज" in Devanagari (`brand-mark` in setup, guardian and blocked; `hero-mark`
  in setup) shows on Tamil, Telugu, Kannada, Bengali and Gujarati screens. Rule 6 keeps the name "Khoj". If the
  Devanagari mark is the logo, keep it, but then it is a picture, not text: it needs `aria-hidden`, which it already
  has. Owner: please confirm it is the logo. If it is not, show "Khoj" in Latin for the non-Devanagari languages.
- `time-over` in ta showed "You can use it again tomorrow at 9:44 AM." in English, and "1:44 pm" in the bar, although
  `b.next` and `b.tomorrow` are translated. That is the pre-36d1592 runtime. I will recheck on the next run that has
  screenshots.

## All languages

- **S11. shell `power_title` and `power_body` changed in en (3781131) and all six are stale.** en now says "Save your
  work first" / "Shutting down or restarting closes your apps. Locking keeps them open." The translations still say
  "Turn the computer off?" / "Save your work first. Open apps will close." Retranslate both, following hi: "पहले अपना
  काम सहेज लें" / "बंद करने या फिर से चालू करने पर ऐप बंद हो जाते हैं। लॉक करने पर वे खुले रहते हैं।" The lock sentence is
  new and matters: it tells the child that Lock does not lose their work.
- **S12.** 3781131 also adds new shell keys: `min`, `h`, `h_min`, `bar_time`, `bar_time_min`, `date_short`,
  `date_long`, `language_page`, `high_contrast`, `large_text`, `dshort.*`, and `bt_connected` as a plural. Keep the
  `{0}`, `{1}` order rules from round 2: put the day part and the number where your language wants them, and don't
  reorder the placeholders unless the sentence needs it.
- **S13 (mr, gu).** profiles catalogs still have `lt.english`, `lt.hindi`, `lt.hindiC` and `pc.letters.body`, which en
  removed in fa1e159. Delete them; CI reports them as extra keys.
- **Letters, low priority.** gu ઐ "ઐક્ય" and bn ঐ "ঐক্য" (unity) are abstract and hard to picture. A primer often uses
  ઐરાવત/ঐরাবত, but that is mythological, so a native speaker should choose. The sword words (hi and mr तलवार, te ఖడ్గం,
  kn ಖಡ್ಗ, gu તલવાર) are unusual in a first-letters book for children. Consider a different word. Needs native speaker
  review.

## Marathi (mr) and Gujarati (gu): still open from round 6

- **W1.** tour `s.tell.ok`: mr "...तुम्ही कधीच अडचणीत येत नाही", gu "...ક્યારેય મુશ્કેલી નહીં પડે". See round 6 for suggestions.
  ta, te, bn and kn have already done it.
- **M16, G11.** tour `x.picked`: gender agreement with वर्तुळ/વર્તુળ.
- **G12.** tour `ui.great` "મજાનું!" should be "શાબાશ!".
