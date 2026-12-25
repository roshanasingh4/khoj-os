# Desktop shell research for Khoj OS

How real desktop operating systems build their shells, and what Khoj OS takes from each. Khoj OS runs on old 4 GB PCs, so every effect needs a cheap fallback. Figures come from official docs or source code linked under each section. Items marked "(unverified)" came from search snippets.

## ChromeOS (Material 3, Material You)

- **Materials:** shell bubbles (tray, launcher) use a 16 px radius, 8 px padding and elevation 12. Blur is on only when the colour is translucent and a blur radius is set. Otherwise the shell draws a solid rounded layer. The laptop shelf is not blurred: its 30 px blur is used only in tablet mode.
- **Depth by tone, not shadow.** Material 3 surface roles:

  | Role | Light tone | Dark tone |
  |---|---|---|
  | Surface | 98 | 6 |
  | Container lowest | 100 | 4 |
  | Container low | 96 | 10 |
  | Container | 94 | 12 |
  | Container high | 92 | 17 |
  | Container highest | 90 | 22 |

  Accent is tone 40 in light and 80 in dark.
- **Shelf:** 48 px tall on laptops. App buttons are 48 to 56 px with 36 to 44 px icons and 8 px spacing. Controls are pills. Dense mode is used under 600 px of height.
- **Shapes:** 4, 8, 12, 16 and 28 px.
- **Type:** body 14 to 16, label 11 to 14 (medium), title 14 to 22.
- **Motion:** 50 ms steps. The standard curve is `cubic-bezier(0.2,0,0,1)`.
- **Quick Settings (ChromeOS 117):**
  - a grid of rounded tiles, large for Wi-Fi and Bluetooth;
  - detail pages open inline;
  - volume and brightness sliders;
  - a bottom row with power, battery and Settings.

  Notifications have their own panel and the date sits on the shelf.
- **Dynamic colour:** the accent comes from the wallpaper, in four variants, and adapts to light and dark.

Sources:
- https://chromium.googlesource.com/chromium/src/+/HEAD/ash/shelf/shelf_config.cc
- https://chromium.googlesource.com/chromium/src.git/+/main/ash/bubble/bubble_constants.h
- https://chromium.googlesource.com/chromium/src.git/+/main/ash/style/blurred_background_shield.cc
- https://9to5google.com/2023/09/27/chromeos-117-material-you/
- https://raw.githubusercontent.com/material-components/material-components-android/master/docs/theming/Color.md
- https://raw.githubusercontent.com/material-components/material-components-android/master/docs/theming/Shape.md
- https://raw.githubusercontent.com/material-components/material-components-android/master/docs/theming/Typography.md
- https://raw.githubusercontent.com/material-components/material-components-android/master/docs/theming/Motion.md

## Windows 11 (Fluent)

- **Mica:**
  - It is opaque. It samples the wallpaper once and sits under long-lived windows, title bar included.
  - It turns solid when transparency is off, in Battery Saver, on low-end hardware and in inactive windows.
- **Acrylic:**
  - The recipe is blur, exclusion blend, tint and noise. It is used for transient surfaces such as menus and flyouts.
  - Microsoft calls it GPU-intensive. It has the same solid fallbacks as Mica.
  - Do not put accent-coloured text on it.
- **Elevation:** every surface has a 1 px stroke. Shadow depth by element:

  | Element | Elevation |
  |---|---|
  | Window | 128 |
  | Flyout | 32 |
  | Tooltip | 16 |
  | Card | 8 |
  | Control | 2 |

- **Radii:** 8 px for windows, flyouts and dialogs. 4 px for controls. 0 px when a window is maximised or snapped.
- **Type (Segoe UI Variable):**
  - Sizes: caption 12/16, body 14/20, subtitle 20/28, title 28/36.
  - Weights are Regular and Semibold only.
  - Minimums are 12 px Regular and 14 px Semibold, because smaller text "is illegible in some languages".
  - The Devanagari UI font is Nirmala UI.
- **Icons:** drawn on a 48 px grid with subtle 120° gradients and no text inside the icon.
- **Motion:** 167, 250 and 333 ms with `(0,0,0,1)`. Flyouts slide up from the taskbar.
- **Windows:** the title bar is 32 px with a 16 px icon and caption-size title. It fades when the window is inactive.

Sources:
- https://learn.microsoft.com/en-us/windows/apps/design/style/mica
- https://learn.microsoft.com/en-us/windows/apps/design/style/acrylic
- https://learn.microsoft.com/en-us/windows/apps/design/signature-experiences/geometry
- https://learn.microsoft.com/en-us/windows/apps/design/signature-experiences/layering
- https://learn.microsoft.com/en-us/windows/apps/design/signature-experiences/typography
- https://learn.microsoft.com/en-us/windows/apps/design/signature-experiences/motion
- https://learn.microsoft.com/en-us/windows/apps/design/iconography/app-icon-design
- https://learn.microsoft.com/en-us/windows/apps/design/basics/titlebar-design
- https://learn.microsoft.com/en-us/windows/apps/design/widgets/widgets-design-fundamentals

## macOS Sonoma and Sequoia

- **Materials:** semantic materials blend either behind the window or within it. Thick materials are for text-heavy areas. Labels on materials use vibrant colours. With the graphite accent, window backgrounds take a subtle tint from the wallpaper.
- **Fallbacks:** "Reduce transparency" makes surfaces solid, and "Increase contrast" strengthens borders.
- **Type:** SF Pro, body 13 pt, minimum 10 pt, titles 15 to 26.
- **Icons:** a 1024 px canvas masked by the system to a rounded rectangle. Layered, with light, dark and tinted variants.
- **Shell:**
  - The menu bar is 24 pt, with template status icons that the system recolours.
  - Control Centre modules are sliders, toggles or items that expand.
  - The Dock shows a running dot under open apps.
- **Dark mode:** semantic colours, not inverted ones. At least 4.5:1 contrast, and 7:1 for small text.

Sources:
- https://developer.apple.com/tutorials/data/design/human-interface-guidelines/materials.json
- https://developer.apple.com/tutorials/data/design/human-interface-guidelines/typography.json
- https://developer.apple.com/tutorials/data/design/human-interface-guidelines/the-menu-bar.json
- https://developer.apple.com/tutorials/data/design/human-interface-guidelines/app-icons.json
- https://developer.apple.com/tutorials/data/design/human-interface-guidelines/dark-mode.json
- https://support.apple.com/guide/mac-help/quickly-change-settings-mchl50f94f8f/mac
- https://support.apple.com/guide/mac-help/change-desktop-dock-settings-mchlp1119/mac

## HarmonyOS PC and Huawei tablets

- **Blur:** ArkUI has component and background blur styles from ultra thin to ultra thick. Live blur re-renders every frame and is costly, so the docs recommend a static blur when the content does not change.
- **Fallbacks:** on low-power devices the system may switch blur to cheaper effects. Blur can also turn off when a window is unfocused, using a solid inactive colour instead.
- **Units and type:** layout uses vp and type uses fp; type follows the system font size. The font is HarmonyOS Sans.
- **Shell:** status icons sit at the top right and the Dock at the bottom (a leaked PC guide, unverified). MatePad has a multi-window dock you swipe in from the edge.

Sources:
- https://raw.githubusercontent.com/openharmony/docs/master/en/application-dev/reference/apis-arkui/arkui-ts/ts-universal-attributes-background.md
- https://gitcode.com/openharmony/docs/blob/master/en/design/ux-design/design-checklist.md
- https://www.huaweicentral.com/harmonyos-pc-ui-design-allegedly-surfaced-on-huawei-developer-website/
- https://consumer.huawei.com/ph/support/content/en-us15960168

## deepin 23 and UOS

- **Toolkit metrics:** frame radius 6 px (compact) or 8 px (normal), top-level window radius 18 px. Minimum button height 24 px (compact) or 36 px (normal). A system-wide compact mode.
- **Performance:** window shadows are pre-rendered nine-patch textures that are reused. The window manager history shows a lighter compositor for weak machines. Control Center has a performance mode and a transparency slider.
- **Shell:** the taskbar is rebuilt in QML. The launcher has a windowed mode with category and alphabetical sorting.

Sources:
- https://raw.githubusercontent.com/linuxdeepin/dtkwidget/master/src/widgets/dstyle.cpp
- https://deepin.org/en/dde-treeland
- https://www.deepin.org/en/deepin-23-1-release
- https://www.deepin.org/en/deepin-25-dde

## elementary OS 8

- **Radii and spacing scale with the text size:** window radius 1em, control radius half of that. Maximised, tiled and fullscreen windows lose their corners.
- **Depth:** five surface levels, three shadow levels. Focused windows sit at shadow level 3, background windows at level 1. A 1 px top highlight and a 1 px border.
- **Type:** Inter with greyscale anti-aliasing, which avoids colour fringes over transparency.
- **Icons:** each size is drawn separately (16 to 128 px), with a 1 px outline, a 1 px inner highlight and a small pictogram shadow.
- **Motion:** 100 to 300 ms with `(0.4,0,0.2,1)`.
- **Shell:** the Dock, Quick Settings with dark mode, and a Multitasking View over a blurred copy of the wallpaper. Ten accent colours, or one taken from the wallpaper.

Sources:
- https://blog.elementary.io/os-8-available-now/
- https://blog.elementary.io/look-and-feel-changes-elementary-os-6/
- https://docs.elementary.io/hig/reference/iconography.md
- https://docs.elementary.io/hig/reference/text.md
- https://raw.githubusercontent.com/elementary/granite/main/lib/Styles/Common/_lighting.scss
- https://raw.githubusercontent.com/elementary/granite/main/lib/Styles/Gtk/Window.scss

## Pop!_OS COSMIC

- **Tokens:** everything is a token. User colours are converted to OKLCH and only their lightness changes, which protects contrast.
- **Radii:** xs 4, s 8, m 16, l 32 px, with "slightly round" and "square" presets.
- **Spacing:** a 4 px base, with compact, standard and spacious sets.
- **Blur:** frosted panels and windows are off by default and opt in. Modal shade is 0.32 alpha in dark and 0.08 in light.
- **Windows and panels:** the focused window gets a 3 px accent "active hint". Panels are built from applets.

Sources:
- https://system76.com/blog/post/customizing-cosmic-theming-and-applications
- https://system76.com/cosmic/ux
- https://raw.githubusercontent.com/pop-os/libcosmic/master/cosmic-theme/src/model/corner.rs
- https://raw.githubusercontent.com/pop-os/libcosmic/master/cosmic-theme/src/model/spacing.rs
- https://raw.githubusercontent.com/pop-os/libcosmic/master/cosmic-theme/src/model/theme.rs

## KDE Plasma 6 (Breeze)

- **Units:** grid unit 18 px, spacing 4, 6 and 8 px, corner radius 5 px. Durations 50 to 400 ms, which drop to 0 when reduced motion is on.
- **Icons:** symbolic at 16 and 22 px, full colour from 32 px.
- **Panels:** they float by default. Blur and background contrast are separate effects, and background contrast is off by default.

Sources:
- https://develop.kde.org/hig/
- https://develop.kde.org/hig/icons/
- https://invent.kde.org/frameworks/kirigami/-/raw/master/src/platform/units.cpp
- https://invent.kde.org/plasma/breeze/-/raw/master/kstyle/breezemetrics.h
- https://kde.org/announcements/megarelease/6/

## Education: Endless OS and Kano

- **Endless OS:**
  - Its user tests led it to replace a Windows-style taskbar with a top panel and a bottom dash. The app grid with search stays the home screen.
  - Version 6 pairs light and dark wallpapers and lets low-end PCs keep more apps open.
  - Version 7 adds a blur behind the app grid so names stay legible on any wallpaper, status lines under Quick Settings toggles, and badges on dash icons.
- **Kano OS:** a console-like dashboard, one-click launch, sounds on launch, and desktop icons that show live status.

Sources:
- https://support.endlessos.org/en/endless-os/release-notes/5
- https://support.endlessos.org/en/endless-os/release-notes/6
- https://support.endlessos.org/en/endless-os/release-notes/7
- https://raw.githubusercontent.com/KanoComputing/kano-desktop/master/README.md
- https://raw.githubusercontent.com/KanoComputing/kano-desktop/master/kdesk/.kdeskrc

## Takeaways for Khoj OS

1. **Solid is the default and frosted is the extra.** Choose at session start: use solid surfaces with 4 GB or less, a software renderer, Battery Saver or "Reduce transparency". This is what Windows, HarmonyOS and COSMIC do.
2. **Use a fake Mica.** Blur and tint a small copy of the wallpaper once, when the wallpaper changes. Use it behind the shelf, launcher, Quick Settings and lock screen. The mockups show this as wallpaper-tinted solid surfaces.
3. **Show depth with tone.** Use the Material 3 surface ladder, lighter as surfaces rise in dark mode. Keep only three shadow levels (control, flyout, window), drawn as pre-rendered nine-patch textures.
4. **Radius scale.** 4 px for controls, 8 px for windows and menus, 12 to 16 px for launcher, Quick Settings and notification bubbles. Pills for shelf controls. 0 px when maximised.
5. **Bilingual type.** Noto Sans with Noto Sans Devanagari, a pairing designed together and shipped in Debian (fonts-noto-core).
   - Body 14 px in English and 15 px in Hindi, line height about 1.5. Captions no smaller than 12 px in English and 13 px in Hindi.
   - Regular and Semibold weights only.
6. **Text on solid fills only.** Never put body text on translucent surfaces. Use greyscale anti-aliasing.
7. **Shelf.** 48 px tall, 40 px buttons with 28 to 32 px icons, a dot under running apps, and the tray at the trailing end.
8. **Launcher.** An app grid with search on top, and English and Hindi names.
9. **Quick Settings.** A grid of rounded tiles with a status line on each, sliders for volume and brightness, and toggles for language, night light and dark mode. Notifications live in a separate panel.
10. **Windows.** A 32 to 40 px title bar and a 1 px border. Inactive windows turn flat, with a lighter shadow and dimmed title.
11. **Motion budget.** 100 to 250 ms with one decelerate curve, and flyouts slide up from the shelf. Reduce Motion becomes an 83 ms fade, and is on automatically in solid mode.
12. **Icons.** Drawn on a 48 px grid. Symbolic at 24 px and below, full colour from 32 px. No letters inside icons, so one icon works in both languages. Each icon must pass 3:1 contrast in light and dark.
13. **Light and dark.** Use semantic tokens, not inverted colours, and a paired light and dark wallpaper. Dark mode is dark grey, not black. Aim for 7:1 contrast on small Hindi text.
14. **Accent from one hue.** Change only the OKLCH lightness of the accent between light and dark, so contrast holds.
15. **Child-friendly feedback.** Single-click launch, launching an open app focuses its window, badges on shelf icons, and offline first.
