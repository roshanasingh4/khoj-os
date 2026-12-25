# On-screen keyboard (`osk/`)

`khoj-osk` is the on-screen keyboard of the Khoj OS desktop (labwc). It has layouts for English and the seven Indian
languages, made for children. Keys can be pressed by touch, by resting the pointer on them, or with one or two
switches. The contract is in `docs/contracts.md`, "On-screen keyboard".

## The base: a new keyboard on the shell's stack, with a small Fcitx5 module

Three existing keyboards were checked against labwc 0.8 and Fcitx5 5.1 in Debian trixie. The input method,
Fcitx5 with GoVarnam and InScript (`lang/`), was already given.

| | squeekboard | wvkbd | Fcitx5 virtual keyboard |
|---|---|---|---|
| How it types | `input-method-v2`, plus `virtual-keyboard` | `virtual-keyboard` only | Fcitx5's `VirtualKeyboard1` D-Bus API, drawn by a separate UI app |
| With Fcitx5 running | Does not work: a seat has one input-method slot, and Fcitx5 already holds it | Types ASCII keysyms that Fcitx5 then re-interprets; Indic text needs a keymap per character | The UI app (`fcitx5-virtualkeyboard-ui`) is not in trixie. The keyboard engine does not commit a Unicode keysym, and `ProcessKeyEvent` needs keycodes |
| Shows itself on focus | Yes, through its own input-method slot | No | Yes |
| Screen reader | Keys are drawn in one widget, so no key has a name | Custom drawing, no AT-SPI | Depends on the UI app |
| Dwell, switch scanning | No | No | No |
| Layouts | YAML, GTK 3, Rust | Compiled C headers | Engine-specific |

None of them could be extended without forking it, and each fork would also have had to fix its Fcitx5 problem.
**So `khoj-osk` is new, built on the stack `khoj-shell` already uses:** GTK 4, gtk4-layer-shell, json-glib, librsvg
and ALSA. Every one of those comes with `desktop/`, and the keyboard adds no packages to the image. The one piece
that had to live inside Fcitx5 is **`khojosk`**, a small Fcitx5 module. It gives the keyboard a D-Bus API on
Fcitx5's own connection:

- `Commit` and `Key` type into the focused field over the same path as Fcitx5's own Hindi typing. GTK apps and the
  browser get the text over `text-input-v3`, and the exact Unicode arrives whatever input method is on.
- `FocusChanged` tells the keyboard when a field gets focus, and what kind of field it is (password, email, number).
- The keyboard follows Fcitx5 (`InputMethodChanged`): `<lang>-inscript` for a `keyboard-in*` method, `<lang>-easy` for
  GoVarnam, `en` for English. A language change alone changes only the keyboard's look; the shell picks the method
  (docs/contracts.md, "Typing follows the language"). A layout the student picks on the keyboard goes to the shell as
  `khoj-shell --cmd typing:<method>`, which also saves the style; `SetInputMethod` is only used without khoj-shell.
- `GrabSwitchKeys` lets switch boxes that send Space or Enter drive scanning.

D-Bus is used instead of a socket because `khoj-ime.service` runs Fcitx5 with `ProtectSystem=strict` and
`PrivateNetwork=yes`. Under those settings neither a file socket nor an abstract one would reach it. Without Fcitx5
(or before it starts), `khoj-osk` types through its own `zwp_virtual_keyboard_v1`. Its keymap has spare keycodes
that take whatever characters the text needs, as wtype does.

## Layouts (`layouts/gen-layouts.py`, generated in CI)

| Language | Easy (default) | InScript |
|---|---|---|
| English | QWERTY, with Shift (once, then locked) | |
| हिन्दी, मराठी, বাংলা, தமிழ், తెలుగు, ગુજરાતી, ಕನ್ನಡ | `<code>-easy` | `<code>-inscript` |

- **Easy layouts:**
  - The vowels are on a tinted shelf at the top. The consonants are grouped by varga: one row per varga pair, with
    the semivowels, the sibilants and the common conjuncts (क्ष त्र ज्ञ श्र) after them.
  - After a consonant, each vowel key shows the sign on that letter (का कि की …), and the अ key becomes ् (halant).
  - The **join key** (◌् with the word "Join" / "जोड़ें", haldi yellow) joins the next consonant. After it, the consonant keys show the joined letters (क्त, क्ष …).
  - The toolbar shows the letter being formed, large, with a short hint: "Add a vowel sign, or press Join for a joined letter".
  - The marks (ं ः ँ), the danda and the punctuation are on the bottom row; the rarer nukta (़, for क़ ज़ फ़) is on
    the symbols page.
- **InScript layouts** mirror the standard Indian keyboard printed on school keyboards. The other scripts are the
  Devanagari table moved by Unicode block, so every script has the same key positions. The shifted letter is shown
  small in each key's corner, and the Latin key name at the bottom.
- **Numbers and symbols** are on their own page (₹ included). The number row can also be turned on. Indian digits
  (०१२ …) are a setting, with a key on the symbols page to switch.
- **The globe key** switches between the last two layouts; its caption says what it switches to ("ABC", "अ आ"). The language button in the toolbar opens a picker with
  all eight languages, each written in its own script, and the easy or InScript choice for the current language.
- **The language stays in step everywhere:**
  - The shell's language sets the strings and the layout.
  - Choosing a layout chooses its Fcitx5 input method, so a physical keyboard types the same language.
  - Changing the input method (Ctrl+Space) changes the layout.
  - Email and web-address fields get English while they have focus.

## Accessibility

- Keys are at least 48 px high: 48, 56 (default), 68 or 80 px, set in the keyboard's settings.
- **Resting the pointer** (dwell): a key fills from the bottom while the pointer rests on it, then presses itself
  (0.6, 1 or 1.6 s). The pointer must leave the key before it can press it again, so a shaky hand does not type a
  letter twice. Delete keeps deleting while the pointer rests on it.
- **Switch scanning**, with one switch (the highlight moves by itself, at 2, 1.4 or 0.9 s) or two (move and
  choose). The highlight moves over the rows, then over the keys of the chosen row. A switch is any of these:
  - a tap or click anywhere on the keyboard;
  - Space or Enter from a switch box, taken by Fcitx5 from the field while scanning is on (the `switch_keys`
    setting);
  - `khoj-osk --cmd select` or `next`.
- **The look:** light, dark and high contrast. The default, `auto`, follows the desktop's theme and the high-contrast
  switch.
- **Feedback:** a short click sound and a vibration (on devices with a rumble motor), each with an on/off switch.
- **Screen reader:** every key is a GTK button with the character as its name and its Unicode name ("DEVANAGARI
  LETTER KA") as its description. Orca reads them over AT-SPI, and every press is announced. In password fields only
  "key" is said.

## Behaviour

- **Shows itself** when a text field gets focus on a touch screen (`auto_show=touch`), and hides when focus leaves,
  unless the student opened it. `always` and `never` are the other settings.
- **The taskbar** has a keyboard button (lit while the keyboard is open). **Quick settings** has a tile that turns
  "opens by itself" on or off; its arrow opens the keyboard's settings. **Khoj Settings**, Accessibility, has both.
- **It never covers the field.** The keyboard has an exclusive zone, so labwc makes maximized windows smaller and the
  field stays above it. The move button in the toolbar docks it at the top instead. Keys stay at least 48 px, so on
  a 1024x600 screen the keyboard takes more than half the height; a field low on a long page is then scrolled back
  into view: the Khoj browser does it with `apps/reader-mode/extension/keep-in-view.js` (Chromium on Linux does not
  on a resize), and GTK apps with long pages do it themselves (the test window shows how). Both are checked at
  1024x600.
- **Works in GTK apps and in the Khoj browser's web apps.** Both get text from Fcitx5 over `text-input-v3`.

## Design

The Abhrak identity:

- Colours are roles in `theme/osk.css.in`, filled from the shared tokens (`web/www/shared/khoj-os.css`; high contrast
  from `apps/reader-mode/www/theme/tokens.css`) by `theme/gen-css.py`, which reads them with the desktop's own
  parser. An unknown role or a renamed token fails the build.
- The slab is the taskbar's colour, so the keyboard reads as part of the bar.
- Letter keys are raised caps with a lip. Function keys are a step darker. The vowel shelf is primary-soft.
- Enter is the primary colour, and the join key is the highlight yellow, turning haldi while a letter waits for its
  partner.
- No coloured side stripes, no shadows under keys.
- Every script is set in its own Noto face (Noto Sans Devanagari, Bengali, Tamil, Telugu, Gujarati, Kannada).
- Icons come from the identity's `icons.svg` (globe, gear, arrows, keyboard). The keyboard's own icons (Delete,
  Enter, Shift, hide, move, `osk`) use the same 24 grid with 1.6 px strokes.
- Strings: `i18n/en.json` and `hi.json`, in the shared catalog format. mr and gu fall back to hi; the others fall
  back to en.

## Files

| Path | What it is |
|---|---|
| `src/` | `khoj-osk` (C): `main.c` settings and control socket, `kbd.c` the surface, pages and letter state, `access.c` dwell and scanning, `backend.c` Fcitx5 and the virtual keyboard, `layout.c`, `feedback.c`, `icon.c`, `i18n.c`, `http.c` |
| `fcitx5/` | The `khojosk` Fcitx5 module (C++) and its addon file |
| `layouts/gen-layouts.py` | All 15 layouts and `index.json` (languages in the docs/i18n.md order, layout to input method) |
| `theme/` | The stylesheet template, the contrast additions, the generator and the keyboard's icons |
| `i18n/` | Strings (en, hi) |
| `session/khoj-osk-autostart` | Keeps `khoj-osk` running in the desktop session |
| `ci-prebuild.sh`, `ci/trixie-build.sh` | The CI build (debian:trixie container) |
| `install-into-rootfs.sh` | Installs into the image (`/usr` only) |
| `ci/headless-test.sh`, `ci/session-test.sh`, `tests/` | The end-to-end test (`osk.yml`) |

## The test (`.github/workflows/osk.yml`)

The workflow installs the desktop and the keyboard into a debian:trixie container. It runs the real desktop session
on labwc's headless backend with Fcitx5 and the `khojosk` module, then:

- types a test string in all 15 layouts, plus deleting, Indian digits and Enter, into a GTK text field and into a
  field in the Khoj browser, and compares the exact code points each one received;
- taps keys with a virtual pointer; types by dwell and by two-switch scanning (commands, and real Space and Enter
  keys through Fcitx5);
- checks showing and hiding on focus, the exclusive zone, password and email fields, the input-method and
  shell-language sync, and the keys as AT-SPI sees them;
- takes screenshots of every layout and state in light and dark (and some in high contrast). They are uploaded as
  the artifact `osk-shots`.

## Limits

- A touch screen is recognised from the seat's capabilities. `KHOJ_OSK_TOUCH=1` or `0` overrides that, and the test
  uses it.
- Fcitx5's phonetic methods keep a word in progress as preedit. Keys from the keyboard commit straight away, and
  Delete edits a word in progress through the engine.
- Only en and hi strings are complete. The other six fall back as described in Design.
