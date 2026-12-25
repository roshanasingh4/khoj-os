# Option 2: Copy (कॉपी)

**Pitch:** Khoj OS as the school notebook every Indian student already knows how to use: the index page is the launcher, the red margin keeps the time.

"Copy" is what students in India call their exercise notebook. Every child from Class 3 to 12 has opened hundreds of them, so the metaphor needs no teaching, and nothing else on a computer looks like it.

## Palette

| Name | Hex | Use |
| --- | --- | --- |
| Page | `#F6F9FD` | Ruled paper. Cool blue-white, deliberately not cream |
| Rule blue | `#BCD3EC` | Ruled lines, the baseline grid |
| Margin red | `#D7354B` | The double margin line and the header rule (text uses `#B8283D` for AA) |
| Pen blue | `#1F3A93` | Ink: primary buttons, headings, handwriting, focus outline |
| Graphite | `#3F444C` | Body text, pencil hatching (secondary text `#5B6470`) |
| Highlighter | `#FFE45C` | Selection: the current row, marked words, the time left |
| Cover navy | `#1B2B5E` | The notebook cover: boot, lock and the desk around the open notebook |

## Type

- **Hind** (Indian Type Foundry, OFL) for all interface text, Latin and Devanagari from one family, so Hindi has the same weight and rhythm as English. Titles 700, labels 600, body 400.
- **Kalam** (Indian Type Foundry, OFL) only for values written in by hand: the date and day in the header, "Class 7" on book labels, index remarks, run-hours times, the pairing code. Never for labels or buttons. Kalam also covers Devanagari, so सोमवार is handwritten too.
- Scale on a 16 px base: 13, 15, 16, 17, 20, 24, 28, 36. Line pitch is 32 px: the ruled lines are the baseline grid, and every text block sits on a line. Devanagari matras clear the rule because the type is set at half the pitch or less.

## Layout concept

The screen is an open notebook lying on its navy cover. The system bar is the header strip printed at the top of every page ("Day ____ Date ____"), filled in by hand, with Wi-Fi, volume, battery, language and power as ink stamps. The red double margin runs from the top edge down the left page, and the time lives in the margin.

```
+------------------------------------------------------------------------+
| [ख] ‖ Day Monday   Date 13/07/2026              [wifi][vol][72%][En][⏻]|
|=====‖==================================================================|
| 4:35‖ Index                     |  Good afternoon        +-----------+ |
|  pm ‖ +---+-------------+------+|  Monday, 13 July       | Name  ... | |
|     ‖ |S. | Contents    |Remark||                        | Class 7   | |
|     ‖ | 1 | [B] Books   |p. 46 ||  Continue reading      +-----------+ |
|     ‖ | 2 | [?] Ask     |3 tdy ||  [cover] Science, Class 7            |
|     ‖ | 3 | [W] Wiki    |Offln ||          Chapter 4: Heat  [Resume]   |
|     ‖ | 4 | [<>] Coding |Lvl 6 ||  Recent books (ribbon bookmarks)     |
|     ‖ | 5 | [*] Settings|      ||  Computer time today: ruler 0..2 hr  |
|     ‖ Search _______________   |                                      |
|     ‖   [taped slip: 10 minutes left]                                 |
+------------------------------------------------------------------------+
```

Left aligned throughout, as writing in a notebook is. Density is medium: the left page is a table, the right page is a page of notes. Apps (Books, Ask, Guardian settings) are single ruled pages with the same margin and header. Boot and lock are the closed cover with a name label; the lock screen adds the red elastic band of a closed notebook.

Shapes: 4 px corners on controls, 10 to 14 px on sticker labels, paper tabs for tabs, washi tape holding slips (toasts, the QR code, the citation). Flat colour; the only depth is the stacked page edge and a hard offset shadow on floating paper (quick settings, dialogs).

## Motion

- Boot: the pen line under the name label is drawn from left to right as the system starts. Nothing else moves.
- Opening an app turns the page: a 180 ms slide of the right page over the left, no fades.
- Selection moves as a highlighter swipe across the row title (120 ms, left to right).
- Toasts are taped on: they drop 4 px into place with no bounce. With reduced motion, everything appears in place.

## The memorable element

The notebook index table as the app launcher. S.No., Contents and Remarks are exactly the columns printed on the first page of a school copy; the remarks column is filled in by hand ("p. 46", "3 today", "Offline").

## Critique against the generic defaults

- **Cream and terracotta tell.** A notebook invites a warm cream page with a clay accent. Changed: the page is a cool blue-white (`#F6F9FD`), the accent is ballpoint pen blue, and the only red is the margin line, which is the crimson printed on real notebooks, not terracotta.
- **Kitsch and clip-art.** Notebooks invite doodles, stars and stickers everywhere. Changed: no doodles, no illustrations, no emoji. The metaphor is carried only by structure that real notebooks have (rules, margin, header fields, index table, labels), and handwriting is limited to filled-in values so the interface still reads as typeset and calm.
- **SaaS card kit.** Nothing is a rounded card with a soft grey shadow. Content sits on the page; floating paper uses a hard navy offset shadow, and corner radii differ by role (controls 4 px, stickers 10 px, tabs rounded on top only).
- **Template chrome.** No all-caps eyebrows, no middle-dot meta strings, no monospace labels, no arrows on buttons. Numbers appear only where they are a real sequence (setup steps, the index S.No. column that is part of the metaphor).
- **Broadsheet hairlines.** The rules here are functional: they are the baseline grid and the thing being imitated, not decoration over a newspaper layout.
- **Stock Linux.** No panel, no app grid, no window chrome. The bar is a printed header strip, so nothing reads as GNOME or KDE.

## Screens

`home-en.html`, `home-hi.html`, `boot.html`, `setup-link.html`, `lock.html`, `quick-settings.html`, `guardian-settings.html`, `components.html`, `books.html`, `ask.html`.
