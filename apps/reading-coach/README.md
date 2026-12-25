# Reading coach (`apps/reading-coach/`)

"Read aloud" (पढ़कर सुनाओ): a child picks something to read and reads it out loud. The coach follows along word by word,
then says how it went, kindly. It runs entirely on the computer: speech recognition, stories, records. Served by
`khoj-reading.service` at `http://127.0.0.1:8749/` (docs/contracts.md).

- **Follows the page.** The current word is highlighted and the Abhrak needle sits under it. Words already read get a
  teal underline, a misread word a soft haldi mark ("practise"), a skipped word a dashed line. Nothing is ever red.
- **Tap a word to hear it** (khoj-tts with Piper voices, or eSpeak NG, through the reading layer in
  `apps/reader-mode/`). **Read to me** reads the page with the words lighting up as they are said. The microphone
  pieces stop while the coach speaks.
- **Gentle feedback.** After a reading: a short encouraging line chosen by accuracy, the number of words read well,
  for sentences and longer the words per minute, and up to eight "words to practise" chips (tap to hear).
- **Progress.** Words correct per minute (median per day over sentences, paragraphs and stories), days and minutes
  this week, a chart. One child's numbers are kept per family profile; they can be erased from the progress screen.
- **Levels** as in ASER: letters, words, sentences, paragraph, story. Content: 136 items, 17 per language, from
  Pratham Books StoryWeaver (CC BY 4.0), with the credits screen and `content/ATTRIBUTION.md`. **From my school
  books**: English and Hindi chapters of the NCERT books khoj-web has on this computer, split into pages. No NCERT
  text is in the repository or the image.

## Privacy (DPDP)

- The page records with an AudioWorklet at 16 kHz and posts quarter-second pieces of 16-bit PCM to the coach over
  loopback. The coach recognises them in memory and drops them. No audio is written anywhere.
- **Hear myself** (off by default) keeps the child's reading in the page's memory only, to play it back. It is
  dropped when the page changes or closes, and is never sent or saved.
- What is kept, per profile, in `/var/lib/khoj-reading/<profile>.json` (0700, the service's own state directory):
  date, language, level, word counts, seconds, words correct per minute and accuracy. Not the words of the page, not
  which words were hard, not audio. At most a year and 1000 readings.
- The guardian dashboard gets only daily totals (`GET /v1/usage`: readings, minutes, words, median wcpm and accuracy
  per day), for policyd's usage report. No profiling, no ranking of children.
- The profile is the owner of the browser's loopback socket (`kp-<id>` is profile `<id>`), as in
  `apps/skills-typing/`. A page cannot ask for another profile's records.

## Speech recognition

Vosk 0.3.45 (Kaldi), linked into the Go server with cgo. For each page the server builds a runtime grammar: the
page's words (and for letters their spoken names, "bee" for b, "का" for क) plus `[unk]`. The recogniser can only hear
those words or "something else", which is what makes a 40 MB model accurate enough on old CPUs. Heard words are
aligned to the page by a small dynamic program (`align.go`): skips, misreadings, repeats, self-corrections, stopping
early, and noise before the start are all handled; words the model cannot spell are taken as read and never marked
wrong (shown as read, counted as `u`).

| Language | Model (shipped) | Size | Status |
|---|---|---|---|
| English | `vosk-model-small-en-in-0.4` (Indian English); `en-us-0.15` compared in CI | 36 MB | listens |
| Hindi | `vosk-model-small-hi-0.22` | 42 MB | listens |
| Gujarati | `vosk-model-small-gu-0.42` | 100 MB | measured in CI; shipped when it passes |
| Telugu | `vosk-model-small-te-0.42` | 58 MB | measured in CI (the open-vocabulary WER is high; the grammar helps) |
| Marathi | the Hindi model (Devanagari) | | measured in CI for coverage and accuracy |
| Bengali, Tamil, Kannada | none yet | | practice only: read and tap words to hear them |

Gaps, honestly: there is no Kaldi model for Marathi, Bengali, Tamil or Kannada. The open models for them are AI4Bharat
IndicConformer (MIT; int8 ONNX CTC exports by OpenVoiceOS, 137,677,313 bytes each, sha256 in `LICENSES.md`). They have no runtime grammar, so following a page needs forced alignment of the CTC output
over the page's words (planned: onnxruntime is already in the image for khoj-tts). Meta MMS is non-commercial and
cannot be used. Whisper tiny and base are compared in CI; for Indian languages they are far behind.

Numbers (accuracy on Piper readings with deliberate skips and substitutions, real-time factor and memory on two CPUs)
are in the run summary of `.github/workflows/reading-coach.yml`.

## API (127.0.0.1:8749)

Writes need no Origin or the coach's own (or khoj-web's, 8730). Other hosts get 421.

| Method and path | What |
|---|---|
| `GET /api/v1/status` | `{version, engine, languages: [{code, listen, model, licence, quality}], levels, sample_rate, chunk_max, disabled}` |
| `POST /api/v1/sessions` | `{lang, level, text}` → 201 `{id, tokens: [{t, br?, oov?}], sample_rate}`; 409 `no_model`, 429 `busy` (3 at once), 413 `too_long` |
| `POST /api/v1/sessions/{id}/audio` | `application/octet-stream`, 16-bit mono 16 kHz, at most 2 s → `{current, marks, heard}` |
| `POST /api/v1/sessions/{id}/end` | `{save}` → `{current, marks, summary: {words, read, correct, misread, skipped, seconds, wcpm, accuracy, practice}, saved}` |
| `DELETE /api/v1/sessions/{id}` | drop a reading |
| `GET /api/v1/progress`, `DELETE /api/v1/progress` | this profile's records (last 60), daily totals (90 days); erase |
| `GET /v1/usage?since=YYYY-MM-DD` | for policyd only (no Origin): `{schema: 1, app: "khoj-reading", profiles: [{id, days: [{date, sessions, minutes, words, wcpm, accuracy}]}]}` |

Marks: one letter per word, `p` not reached, `c` read, `m` practise (misread), `s` skipped, `u` read (the model does
not know the word). The server also serves `/shared/`, `/reader-mode/`, a GET-only proxy to khoj-web for the system
bar and `/books/data/index/` (manifest and class files only), and `/api/tts/` to khoj-tts.

## Files

| Path | What |
|---|---|
| `server/` | Go server (stdlib only; `-tags vosk` links libvosk). `khoj-reading eval` and `coverage` are the CI tools |
| `www/` | the app: `js/app.js` screens, `mic.js` and `pcm-worklet.js` the microphone, `coach.js` the API, `voice.js` read-aloud, `chart.js` |
| `www/i18n/` | the eight catalogs (en and hi complete; the other six were written for the first release and want a native reader's pass) |
| `content/` | the stories and word lists, `ATTRIBUTION.md`, `GAPS.md`, and `tools/verify.py` (checks every licence against pb-source) |
| `models.tsv` | the Vosk library and models, pinned by sha256 |
| `ci-prebuild.sh`, `install-into-rootfs.sh` | the image hooks |
| `tests/` | `accuracy.py` (Piper readings with skips and substitutions, whisper.cpp comparison, speed on 2 CPUs), `ui.mjs` (Playwright screens and the real microphone path) |

Build and test only in CI (`.github/workflows/reading-coach.yml`).
