# Option 1: Disha (दिशा)

**Pitch:** the Khoj browser's compass, grown into a whole computer: calm Khoj blue, one clear list of places to go, and a teal needle that always points at what is next.

Disha is the sibling option. Someone who knows the Khoj browser should feel at home on the first screen, and the OS should still feel like an OS, not like the browser's new tab page made full screen.

## Palette

| Name | Hex | Use |
| --- | --- | --- |
| Khoj blue | `#1446A0` | Primary buttons, app icons, selected states |
| Night blue | `#0B2A66` | The shelf (system bar), the home field |
| Deep field | `#071C47` | Bottom of the home gradient, boot and lock |
| North teal | `#2DD4BF` | Focus, the needle, progress on night (text version `#0B7F73` on white) |
| Mist | `#E6EEF9` | Chips, citations, selected menu rows |
| Cloud | `#F4F5F7` | App backgrounds, insets |
| Ink / Ink 2 | `#14171C` / `#565D6B` | Text on light surfaces |
| Line | `#E2E5EA` | Dividers and card edges |

These are the browser's own tokens (`docs/design.md` in the browser repo) plus the two colours of the logo's needle, so the browser and the OS can share one token file.

## Type

Mukta (Ek Type, SIL OFL) for everything, Latin and Devanagari. It is one family drawn for both scripts, so a Hindi title and an English title have the same weight and colour on the page, which a Latin face plus a fallback Devanagari face never quite manage.

- Clock: Mukta Light 300, 4.3rem, tabular figures.
- Titles: SemiBold 600, letter spacing -0.015em.
- Body: Regular 400 at 1rem, line height 1.4; Hindi runs at 1.06x size with line height 1.5 so matras and conjuncts never touch the line above.
- The base size follows the screen height (`100vh / 48`), so a 1024x600 netbook gets the same layout, just smaller.

## Layout concept

The home is a calm night field with a large faint compass ring. Time and "how much is left" sit on the left inside a ring taken from the logo. Places to go sit on the right as one vertical list of lanes, with the book you were reading first.

```
+----------------------------------------------------------------+
|                                        ( faint compass ring )   |
|   .-------.        +-------------------------------------------+|
|  (  4:35   )       | [cover] Heat                [Continue    ]||
|  (   pm    )       |         Science, Class 7, Chapter 4      ||
|   '-------'        |  Maths ch 2 | Vasant ch 3 | Honeycomb ch 2||
|  Good afternoon    +-------------------------------------------+|
|  Monday, 13 July   |  (o) Books      NCERT textbooks ...      > |
|  [Class 7]      >> |  (o) Ask        Ask the tutor anything   > |  <- teal needle = focus
|  10 min left ====  |  (o) Wikipedia  Read offline ...         > |
|                    |  (o) Coding     Learn with blocks ...    > |
|                    |  (o) Settings   Wi-Fi, language ...      > |
|                                      [toast: 10 minutes left]   |
+----------------------------------------------------------------+
| (Khoj)  [Books] [Ask]          ( wifi vol 72% | English 4:35 ) (o)|  <- the shelf
+----------------------------------------------------------------+
```

- Left aligned text throughout; only boot and lock are centred.
- The shelf is solid Night blue at the bottom of every screen, including inside apps, so the OS frame never disappears.
- Apps (Books, Ask, Guardian settings) are light, like the browser's settings pages: white app bar, Cloud background, white cards with a 1px edge. That is the strongest family tie to the browser.
- Shape ranks: 20px panels and cards, 12px lanes and fields, pills for buttons, chips and the shelf's groups. Nothing else gets a radius of its own.

## Motion

- Boot: the logo's needle swings from 35 degrees to north once, while the teal ring around the logo fills. This is the only motion that plays on its own.
- Focus: when the keyboard or remote moves between lanes, the needle slides to the new lane in 120ms. No other hover or entrance effects.
- Panels (quick settings, toasts) appear in place with a 90ms fade, no slide. With reduced motion, the needle jumps instead of sliding.

## The one memorable element

The compass needle is the focus indicator. On the home screen a small teal needle sits in the gutter and points at the focused lane, on the lock screen the dial's south mark is teal (the day is done), and on boot the logo's own needle turns to north. The same shape is the logo, the cursor and the progress.

## Critique against the generic defaults

- **SaaS card kit (rounded cards, same radius, soft shadow, gradient washes).** The first plan was a grid of five equal glass tiles under a search pill, which is exactly the browser's new tab page and exactly the card kit. Changed: the destinations became one list of lanes with different weights (Settings is quieter and set apart), the reading panel is the only panel, and there are no drop shadows on the home except under the toast. The blue gradient is kept because it is the logo's own gradient, not decoration.
- **Near-black with one acid accent.** The field is a saturated blue, not near-black, and teal is used only for focus and progress, never for decoration.
- **Template chrome (all-caps eyebrows, dot-joined meta, arrows on buttons, monospace labels).** None used. "Continue reading" is the button, not a label above the panel. The recent books row uses plain commas.
- **Cream and terracotta, broadsheet hairlines.** Not used; this option stays in the browser's cool blue and white.
- **Risk that remains:** of the four options this is the safest and the closest to ChromeOS. Its identity rests on the compass and Khoj blue; if those are taken away it would look generic. That is the price of being the sibling.
