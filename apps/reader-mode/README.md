# Reading layer (`apps/reader-mode/`)

Reading help for the Books reader and any page `khoj-web` serves, in English and Hindi:

- **Read aloud** with the word, or in Hindi the syllable (akshara), lit up as it is spoken. Highlights use the CSS
  Custom Highlight API, so the page's markup never changes and screen readers are not disturbed.
- **Line focus**, a reading ruler that follows the spoken line or the pointer; **spacing** (normal, more, most) and
  **text size** (100 to 200%).
- **Reader view** of a book page: the text of the pdf.js page as plain paragraphs, with the same tools.
- **Word help**: tap or press Enter on a word for its meaning, Hindi to English and English to Hindi, from Wiktionary.
- **High contrast and large text** for the whole OS: tokens for the design system, and a browser extension for every
  other page (Chromium ignores the system's high contrast setting).

Everything works offline. No text leaves the computer.

## Use it in a page

Installed at `/usr/share/khoj-os/www/reader-mode/`, served by `khoj-web` at `/reader-mode/`.

```html
<link rel="stylesheet" href="/shared/khoj-os.css">
<link rel="stylesheet" href="/reader-mode/reader-mode.css">
<script type="module" src="/reader-mode/theme.js"></script>   <!-- high contrast and large text on this page -->
```

```js
import { ReaderMode, openReaderView } from '/reader-mode/reader-mode.js';

// Tools for text already on the page: a toolbar docked at the bottom, word help on tap, keyboard keys on the text.
const rm = ReaderMode.attach(document.querySelector('article'), { glossary: true });

// The Books reader: a reader view of the page on screen (pdf.js PDFPageProxy), closed with Esc or its Close button.
openReaderView({ pdfPage: await reader.doc.getPage(reader.page), title: book.title, lang: 'hi' });
// or from what you already have: { textContent }, { textLayer: element }, or { paragraphs: [{ text, lang, heading }] }
```

Options for `attach(root, opts)`: `toolbar` (true; false for none, or an element to put it in), `glossary` (true),
`onOpenView` (adds a "Reader view" button), `lang` (`en`|`hi`, else from the text), `engines` (TTS engines in order).
Events on `root`: `rm:start`, `rm:mark` (`{ start, end, text, unit, ms, engine, chunk }`), `rm:chunk`, `rm:end`,
`rm:error`, `rm:gloss`. `rm.play(from)`, `rm.pause()`, `rm.resume()`, `rm.stop()`, `rm.set({ spacing, size, ruler, rate, unit })`,
`rm.destroy()`.

**Keys on the text** (it is focusable): Space reads or pauses, Left and Right move a word at a time (and read from
there when reading), Enter shows the word's meaning, `+` and `-` change the size, Esc stops or closes. The toolbar is
one Tab stop (`role=toolbar`, arrow keys inside). Settings and word help are dialogs that keep focus inside and return
it on close. Progress is announced in a polite `role=status` region; failures in `role=alert`. Everything has English
and Hindi names, following `localStorage['khoj.lang']`.

Reading settings are kept in `localStorage['khoj.reader']`, high contrast and large text in
`localStorage['khoj.a11y']` (and see "OS-wide" below).

## Voices

In order, the first that can speak the language:

1. **khoj-tts** (`lang/`, Piper voices), through khoj-web's `/api/tts/` or directly at `http://127.0.0.1:8738/`. Its v1
   API returns audio only, so word times are found from the pauses in the audio (`www/lib/align.js`): good enough to
   follow, not exact. If its status lists `"marks": ["word", "syllable"]`, the layer asks for exact marks instead
   (proposed in `docs/contracts.md`, "Reading layer").
   While khoj-tts answers with `X-Khoj-Better-Voice-State: queued` or `downloading` (it is still getting the Piper
   voice for that language), a small note above the toolbar says "A better voice is downloading. Until then the
   computer uses a simpler voice." (`rm.voice.better` in `www/i18n/`).
2. **eSpeak NG 1.52** compiled to WebAssembly (`www/espeak/`, built by `espeak/build-espeak.sh`), Hindi and English,
   in a worker. Exact word marks from the engine.
3. The browser's speech synthesis, if it has voices.

Hindi syllables are whole aksharas: a consonant with its nukta, conjuncts joined by virama (and ZWJ/ZWNJ), the vowel
sign and anusvara, candrabindu or visarga stay together (`www/lib/segment.js`). Marks from any engine are snapped to
these boundaries, so a highlight never splits a cluster.

## OS-wide high contrast and large text

- **Khoj's own pages**: `theme.js` sets `<html data-k-contrast>` and `<html data-k-text="large">`, which switch the
  `--k-*` tokens of `/shared/khoj-os.css` (`www/theme/tokens.css`: white, yellow and cyan on black, every text pair at
  least 7:1; `--k-t-m`, which sizes the page, at 125%, so all text and controls grow together).
- **Every other page**: the extension "Khoj OS contrast and text size" (`extension/`, MV3) adds the same tokens to
  Khoj's pages and a plain white-on-black style sheet and 125% zoom to other sites, in a cascade layer that
  page styles cannot beat. It is packed and signed at prebuild (`tools/crx3/`) and force-installed from local files
  through the `ExtensionSettings` policy owned by `safety/` (see `docs/contracts.md`).
- **Quick settings**: `quick-settings.js` gives two tiles, "High contrast" and "Large text", for the system bar
  (`tiles()`, `mountTiles(el)`). `setTheme()` updates the page, the extension and khoj-web's `/api/system/a11y`, so
  one toggle changes the whole OS; the desktop's quick settings set the same endpoint.

## Build and tests

`ci-prebuild.sh` (on the GitHub Actions runner only) builds eSpeak NG for WebAssembly in the `emscripten/emsdk`
container, the glossary from Kaikki.org's Hindi Wiktionary extract (`tools/glossary/build.py`, about 18 MB download),
and the extension. `install-into-rootfs.sh` copies `www/` and the extension into the image.

`.github/workflows/reader-mode.yml` runs Playwright against a stand-in for khoj-web with the same CSP, a mocked TTS
service (exact marks, and khoj-tts v1 audio-only), the real eSpeak NG build, a small glossary fixture and the real
glossary, axe-core checks (WCAG 2.0 to 2.2 A and AA, best practices), the extension in Chromium, and screenshots of every screen.

## Licences

- Code: the repository's licence.
- eSpeak NG: GPL-3.0-or-later (`www/espeak/LICENSE.espeak-ng.txt`, source and version in `www/espeak/SOURCE.txt`).
  It runs as a separate program in a worker.
- Glossary: from English Wiktionary, by its contributors, via Kaikki.org (Wiktextract, Tatu Ylonen). CC BY-SA 4.0 and
  GFDL; the attribution and the date retrieved are in `www/glossary/LICENSE.txt` and `meta.json`, and the word pop-up
  credits Wiktionary.
- Test texts: Rabindranath Tagore, "The Postmaster" (English, 1918) and Premchand, "पंच परमेश्वर" (1917), both in
  the public domain, from Wikisource. The test glossary fixture is written for the tests (CC0).

## Limits

- Word times for khoj-tts v1 are estimated; a fast reader may see the highlight a little ahead or behind.
- Reader view gets text only from pages that have a text layer. Scanned pages without one say so. Many PDFs
  (Chrome's own among them) draw ि and the nasal marks with glyphs that have no Unicode, so their Hindi text comes out
  without those signs; the view then says that the text may have mistakes and the page itself is correct.
- The glossary has the words Wiktionary has: good for common Hindi words, thin for subject terms.
- The extension does not change pages inside other extensions or the browser's own pages.
