# Option 3: Jharokha (झरोखा)

**Pitch:** every app is a window you step through: flat Indian colour, arched doorways and big Devanagari type. You could not mistake it for any other computer.

A jharokha is the arched window of Indian buildings, from forts and havelis to railway stations. Here the arch is the one shape the whole system is built from. It is a bold break from the Khoj browser: the logo keeps its colours and nothing else.

## Palette

| Name | Hex | Use |
| --- | --- | --- |
| Neel | #1E2160 | The field behind everything, the system band, primary buttons on light |
| Marigold | #F4A300 | Wordmark, band rule, Books, primary buttons on Neel, focus of attention |
| Peacock | #00716F | Ask, "on" toggles, linked status, success |
| Sindoor | #D7263D | Coding, power, danger buttons, errors, the last minutes of time |
| Haldi light | #FFE7A8 | App backgrounds, Settings, chips and highlights |
| Chalk | #FFFFFF | Panels, Wikipedia, text on Neel, Peacock and Sindoor |
| Ink | #14152E | Text on Marigold, Haldi and Chalk |

All colour is flat. No gradients, no blur, no soft grey shadows. The only shadow is a hard offset block of Marigold under sheets and dialogs, like a print offset. Ink text is used on Marigold and Haldi; white text only on Neel, Peacock and Sindoor (each over 4.5:1).

## Type

- **Rozha One** (Devanagari and Latin, OFL): the wordmark खोज, tile titles, screen headings, the clock and big numbers. Its tall, high-contrast Devanagari is the star, so headings get a line height of 1.3 to 1.4 to give the matras room.
- **Martel Sans** (Devanagari and Latin, OFL), 400 to 800: every control, label and sentence, including the system band. Body 16 px with a line height of 1.6, Hindi 1.7.
- Hindi leads where both scripts appear, the way Indian public signs put Hindi above English: tiles show किताबें large with "Books" beneath, and setup and lock screens set the Hindi line first.

## Layout

The home is low density. A thick Neel band with a Marigold rule holds the wordmark and the system status. Five arched windows stand across the screen, each a flat colour. Settings is a narrower arch, so it reads as part of the row but not as a peer of the learning apps. Under the arches, one Haldi strip holds what the student needs next: continue reading, recent books and the time-left ring.

```
+--------------------------------------------------------------------+
| KHOJ wordmark                 lang (W) (V) [72%] 4:35 pm (P)       |
|=========================== marigold rule ==========================|
| Good afternoon                     (clock) 10 minutes ... left     |
|   .----.      .----.      .----.      .----.     .--.              |
|  /      \    /      \    /      \    /      \   /    \             |
| |  (ic)  |  |  (ic)  |  |  (ic)  |  |  (ic)  | | (ic) |            |
| | Hindi  |  | Hindi  |  | Hindi  |  | Hindi  | | Hindi|            |
| | Books  |  |  Ask   |  |  Wiki  |  | Coding | | Sett.|            |
| +--------+  +--------+  +--------+  +--------+ +------+            |
| [cover] Continue: Science, Heat | Recent books x3 | (ring) 10 min  |
+--------------------------------------------------------------------+
```
- Content inside arches is centred, because an arch is symmetric. Everything else (copy, lists, settings rows) is left aligned.
- Apps (Books, Ask, Guardian settings) keep the Neel band, with a Marigold arch-shaped home button, and sit on Haldi with Chalk panels. Wide panels use a shallow segmental arch top; tall things (tiles, the QR card, the lock window, the cited book page) use a full semicircle.
- Buttons, tabs and chips have arch-topped corners. Status is always a circle: Wi-Fi, volume, power, the PIN keys, setup steps, icon wells.

## Motion

One moment per screen, all answering an action or the clock:

- Boot: the arch outline draws upward from both feet and meets at the top, then the five beads fill as services start.
- Opening an app: its arch grows to fill the screen, keeping its colour, and the band changes to the app title. Going home reverses it. This is the only transition, and it lasts 180 ms so it feels instant on old PCs.
- The toast slides down from the band rule and stays until dismissed.
- With reduced motion, everything cuts.

## The memorable element

The arch. Five coloured doorways on the home, and the same shape repeated in the boot mark, the QR card, the lock-screen window and the arch-topped buttons, so even a single button looks like Khoj.

## Critique against the generic defaults

- **SaaS-card kit (identical rounded cards, one radius, grey shadow).** The first sketch had five equal arches with soft shadows. Changed: Settings is narrower, every tile has its own colour, there are three distinct shape tiers (semicircle, segmental arch, circle) and the only shadow is a flat Marigold offset.
- **High-contrast serif display.** Rozha One is high contrast, which is close to the cream-and-serif tell. Kept on purpose because it is chosen for its Devanagari, not its Latin, and it sits on saturated indigo, never cream. Latin body text is always Martel Sans.
- **Terracotta accent.** The red is Sindoor #D7263D, a crimson, and it means only danger, power and the last minutes. Marigold is the main accent.
- **Kitsch risk.** "Bold Indian" easily becomes truck art, paisley or mandalas. Removed all ornament: only geometry (arches, circles, a sun) and four flat colours. The lock screen's night view is three shapes and six dots.
- **Template chrome.** No all-caps labels, no tracked eyebrows, no middle-dot meta strings, no arrows on buttons, no monospace. Numbers appear only on real sequences (setup steps).
- **Web page tells.** No page scroll, no hyperlinks styled as links except Edit and Dismiss actions, a persistent band with real system state, and app chrome that is the band itself, not a browser toolbar.

## Theme

Jharokha has one theme. The Neel field is already dark and calm for evening study, so the quick settings panel has no dark and light switch.

## Screens

home-en, home-hi, boot, setup-link, lock, quick-settings, guardian-settings, components, books, ask.
