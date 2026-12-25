# Option 4: Akshar (अक्षर)

**Pitch:** a computer that reads like a good book: grey e-ink calm, big words instead of icons, and a home screen that is a sentence you finish.

Akshar means "letter" (of an alphabet), and also "that which does not wear away". This direction is a bold departure from the browser: it drops photos, glass and tiles for type on a quiet page, the way an e-reader feels different from a tablet.

## Palette

| Name | Hex | Use |
| --- | --- | --- |
| Slate Paper | `#ECEDE9` | The field everywhere. A cool e-ink grey, deliberately not cream. |
| Sheet | `#F7F7F5` | Raised surfaces: fields, book covers, quick settings, dialogs. |
| Ink | `#1C1D1F` | All text and strong marks; also the toast and selected segments. |
| Graphite | `#5E6166` | Secondary text (5.4:1 on Slate Paper). Nothing lighter is ever text. |
| Hairline | `#C5C7C2` | Rules, edges and empty meter tracks. Never text. |
| Neel Ink | `#2F3E9E` | The only colour: focus, selection and the one primary action per screen. |

Night reading (the dark switch in quick settings) swaps the field to Ink and the text to Slate Paper; Neel lightens to `#9AA6F0`.

## Type

- **Anek Latin** and **Anek Devanagari** (Ek Type, SIL OFL). One family drawn for both scripts, with a variable width axis, so English and Hindi share weight and colour on the page.
- Width is the expressive axis: launcher phrases and titles are semibold at 76 to 85% width, so long words like "Wikipedia" and "विकिपीडिया" stay big without wrapping. Body text is regular at normal width.
- Scale (at 768 px high, 1rem = 16 px): body 1rem and 1.15rem for reading, titles 1.35 to 2.9rem, launcher phrases 3.7rem, lock title 5rem, boot letter 56rem.
- Hindi phrases get 1.12 line height and slightly wider set (85%) so matras and the shirorekha never collide.

## Layout concept

The home is a sentence, not a grid. A quiet prompt ("Good afternoon. What will you do now?" / "नमस्ते। अब क्या करूँ?") is followed by four huge verb phrases and one small one. The narrow right column holds what the student was doing: continue reading, recent chapters, and time left in words.

```
+--------------------------------------------------------------------+
| 4:35 pm  Monday, 13 July          Wi-Fi JioFiber  vol  72%  हिंदी  ⏻ |
+-----------------------------------------------------+--------------+
|  Good afternoon. What will you do now?              | Continue     |
|                                                     | Heat         |
| | Read a book                (focus: Neel)          | Science, 7   |
|   NCERT textbooks, Class 3 to 12                    | ======---    |
|   Ask a question                                    |              |
|   Ask the tutor anything                            | Recent       |
|   Look it up on Wikipedia                           |  Fractions   |
|   Read offline, in Hindi and English                |  हिमालय की...  |
|   Write some code                                   |  A Gift of.. |
|   Learn with blocks and Python                      |              |
|   Settings  Wi-Fi, language and screen              | 10 min left  |
|                                                     | [toast]      |
+-----------------------------------------------------+--------------+
```

- Everything is left aligned to one 5rem gutter. No centred layouts except the boot mark.
- The system bar is one row of words on a hairline: clock and date on the left; network name, volume, battery, language and power on the right. Inside apps the left side reads "ख Home | Books".
- Apps (Books, Ask, guardian settings) keep the same gutter and hairline grammar: one reading column, a narrow side column, rules instead of boxes.
- Density is the lowest of the four options: about five things on the home, each with room around it.

## Shape language

Almost no boxes. Hairline rules separate groups; 6 px radius only on buttons, fields and segments; 10 px on the quick settings panel and dialogs, which are the only things with a shadow (one crisp edge plus one soft drop). Book covers are flat sheets with an ink spine and one large letter.

## Motion

E-reader calm: almost none. Screens swap instantly. The one moment is the launcher focus: moving between phrases slides the Neel marker down the left gutter (120 ms, ease out) while the underline appears under the new phrase. The boot line fills once from left to right. With reduced motion, the marker jumps.

## The one memorable element

The sentence launcher. "What will you do now? Read a book." Students pick an action in their own language instead of hunting for an icon, and the Hindi version reads as natural Hindi ("किताब पढ़ूँ", "सवाल पूछूँ", "विकिपीडिया पर खोजूँ", "कोड लिखूँ"), not translated labels. The boot screen echoes it with one huge cropped ख, like an e-reader's sleep screen.

## Critique against the generic defaults

- **Cream background with a serif display and terracotta accent.** The calm-paper idea pulls toward this. Changed: the field is a cool grey (`#ECEDE9`), the type is a sans with a width axis, and the only accent is a deep indigo (Neel), the colour of fountain-pen ink in Indian schools.
- **Broadsheet layout with hairlines and dense columns.** Hairlines are the main structural device, so this was the biggest risk. Changed: one column of very large type on the home, never dense multi-column text, generous whitespace, and rules used only to group, not as decoration.
- **SaaS card kit.** Avoided entirely on the home: no tiles, no cards, no icons. Settings use rows with rules, not floating cards.
- **Template chrome.** No all-caps eyebrows, no middle-dot meta strings, no monospace labels, no arrows on buttons. Section labels are plain sentence-case words in Graphite.
- **Near-black with one acid accent.** Night reading uses Ink `#1C1D1F` with grey text and a softened Neel, not a neon accent.
- **Risk that remains:** big type can read as a poster or a website hero. The system bar, the focus marker and the toast are what keep it reading as a device; the owner should judge whether that is enough.

## Screens

`home-en.html`, `home-hi.html`, `boot.html`, `setup-link.html`, `lock.html`, `quick-settings.html`, `guardian-settings.html`, `components.html`, `books.html`, `ask.html`.
