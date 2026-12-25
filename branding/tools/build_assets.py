#!/usr/bin/env python3
"""Builds every generated Khoj OS brand file from the vector sources in this script.

Run in CI only (branding/tools/build-all.sh, inside Debian trixie). Needs python3-fonttools, python3-uharfbuzz,
python3-pil, librsvg2-bin (rsvg-convert) and grub-common (grub-mkfont). Writes into branding/ itself:

  logo/        symbol, wordmarks and lockups (SVG, text as outlines, no fonts needed)
  icons/       app icon (hicolor PNG sizes, scalable and symbolic SVG), favicon.svg, favicon.ico, apple-touch-icon.png
  plymouth/    the boot splash (khoj = dark, khoj-light), its images at seven scales, and the script
  grub/khoj/   the GRUB menu theme
  wallpapers/  JPEG copies of the Sahyadri wallpapers (the SVGs come from extract-wallpapers.mjs)
  sheet/       logo-sheet.png, the one-page overview

The outputs are committed, so the image build only copies files (see install-into-rootfs.sh).
"""
import base64
import glob
import os
import shutil
import struct
import subprocess
import tempfile

import uharfbuzz as hb
from fontTools.pens.boundsPen import BoundsPen
from fontTools.pens.svgPathPen import SVGPathPen
from fontTools.pens.transformPen import TransformPen
from fontTools.ttLib import TTFont
from fontTools.varLib import instancer
from PIL import Image, ImageDraw

HERE = os.path.dirname(os.path.abspath(__file__))
BR = os.path.dirname(HERE)
REPO = os.path.dirname(BR)
FONTS = os.path.join(REPO, 'design', 'desktop', 'fonts')
WORK = tempfile.mkdtemp(prefix='khoj-brand-')

# ---------------------------------------------------------------- palette (Abhrak, design/desktop/2-abhrak/index.md)
NEEL = '#1446A0'
NEEL_DEEP = '#0B2A66'
NEEL_DARK = '#8DB2FF'      # Khoj Neel on dark surfaces
TEAL = '#0D9488'           # Sui (needle) teal
TEAL_DARK = '#2DD4BF'
TEAL_LIGHT = '#5EEAD4'
PAPER = '#E6EEF9'          # the south needle, as on the Khoj browser mark
MICA = '#EDF1F7'
INK, INK2, INK3 = '#141820', '#465063', '#6E7788'
DINK, DINK2, DINK3 = '#EEF1F6', '#B5BDCB', '#8A93A5'
NIGHT = '#0D1838'
NIGHT_TOP, NIGHT_BOTTOM = '#111D42', '#080D22'
DAY_TOP, DAY_BOTTOM = '#F3F6FB', '#E4EAF4'


def num(v):
    s = f'{v:.2f}'.rstrip('0').rstrip('.')
    return '0' if s in ('', '-0') else s


def write(rel, text, mode='w'):
    p = os.path.join(BR, rel)
    os.makedirs(os.path.dirname(p), exist_ok=True)
    with open(p, mode) as f:
        f.write(text)
    return p


def svg(w, h, body, vb=None):
    vb = vb or f'0 0 {num(w)} {num(h)}'
    return f'<svg xmlns="http://www.w3.org/2000/svg" width="{num(w)}" height="{num(h)}" viewBox="{vb}">{body}</svg>\n'


def rasterize(svg_text, out, w=None, h=None):
    """SVG text to a PNG with rsvg-convert, at its own size or at w x h pixels."""
    fd, tmp = tempfile.mkstemp(suffix='.svg', dir=WORK)
    with os.fdopen(fd, 'w') as f:
        f.write(svg_text)
    os.makedirs(os.path.dirname(out), exist_ok=True)
    cmd = ['rsvg-convert', '-o', out]
    if w:
        cmd += ['-w', str(w)]
    if h:
        cmd += ['-h', str(h)]
    subprocess.run(cmd + [tmp], check=True)
    # Strip metadata (rsvg writes none today, but keep the files byte-stable across tool versions).
    im = Image.open(out)
    im.load()
    im.save(out, optimize=True)
    return out


# ---------------------------------------------------------------- the symbol
# The Abhrak app tile (48 grid): a rounded square whose top-right corner is folded like a page in a notebook, the same
# path every app icon in the identity uses (design/desktop/2-abhrak/os.js). Inside it, the Khoj browser's compass needle,
# teal north and paper south, turned 35 degrees as on the browser mark and the launcher, so it points into the fold.
TILE = 'M13 3H32a3 3 0 0 1 2.1.9l10 10A3 3 0 0 1 45 16V35a10 10 0 0 1-10 10H13A10 10 0 0 1 3 35V13A10 10 0 0 1 13 3z'
FOLD = 'M33.2 3.3V11.2a3.6 3.6 0 0 0 3.6 3.6h7.9z'
CREASE = 'M33.2 3.3V11.2a3.6 3.6 0 0 0 3.6 3.6h7.9'
NEEDLE = {  # (north, south, hub radius, hub stroke)
    'full': ('M24 9.4L28.1 24H19.9z', 'M24 38.6L28.1 24H19.9z', 1.9, 0.9),
    'small': ('M24 8.4L29.4 24H18.6z', 'M24 39.6L29.4 24H18.6z', 2.3, 1.2),
}


def symbol_body(uid, variant='full', shadow=False):
    """The colour symbol as SVG elements on the 48 grid. uid keeps gradient ids unique when it is inlined."""
    north, south, hub_r, hub_w = NEEDLE[variant]
    d = (f'<defs><linearGradient id="{uid}t" x1="0" y1="0" x2="1" y2="1"><stop offset="0" stop-color="#2464CC"/>'
         f'<stop offset="1" stop-color="{NEEL_DEEP}"/></linearGradient>'
         f'<linearGradient id="{uid}n" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="#7AF0DD"/>'
         f'<stop offset="1" stop-color="#14A897"/></linearGradient>'
         f'<linearGradient id="{uid}s" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="#fff" stop-opacity=".2"/>'
         f'<stop offset=".5" stop-color="#fff" stop-opacity="0"/><stop offset="1" stop-color="#000" stop-opacity=".1"/>'
         f'</linearGradient><linearGradient id="{uid}f" x1="0" y1="0" x2="1" y2="1"><stop offset="0" stop-color="#E4ECFC"/>'
         f'<stop offset="1" stop-color="#A3C0F6"/></linearGradient></defs>')
    if shadow:
        d += f'<path d="{TILE}" transform="translate(0 1)" fill="#0A1430" fill-opacity=".18"/>'
    d += f'<path d="{TILE}" fill="url(#{uid}t)"/>'
    if variant == 'full':
        d += f'<path d="{TILE}" fill="url(#{uid}s)"/>'
    d += (f'<g transform="rotate(35 24 24)"><path d="{north}" fill="url(#{uid}n)"/><path d="{south}" fill="{PAPER}" fill-opacity=".8"/></g>'
          f'<circle cx="24" cy="24" r="{hub_r}" fill="{NEEL_DEEP}" stroke="#fff" stroke-width="{hub_w}"/>'
          f'<path d="{FOLD}" transform="translate(-.6 .8)" fill="#0A1430" fill-opacity=".22"/>'
          f'<path d="{FOLD}" fill="url(#{uid}f)"/>')
    return d


def symbol_mono(uid, colour, crease=1.5, outline=1.6, variant='full'):
    """One-colour symbol: the tile in `colour`, with the crease, the north needle and the hub cut out, and the
    south needle cut out as an outline (the way a compass is drawn in one ink)."""
    north, south, hub_r, _ = NEEDLE[variant]
    return (f'<defs><mask id="{uid}m" maskUnits="userSpaceOnUse" x="0" y="0" width="48" height="48">'
            f'<path d="{TILE}" fill="#fff"/>'
            f'<path d="{CREASE}" fill="none" stroke="#000" stroke-width="{crease}" stroke-linejoin="round"/>'
            f'<g transform="rotate(35 24 24)"><path d="{north}" fill="#000"/>'
            f'<path d="{south}" fill="none" stroke="#000" stroke-width="{outline}" stroke-linejoin="round"/></g>'
            f'<circle cx="24" cy="24" r="{hub_r}" fill="#000"/></mask></defs>'
            f'<rect width="48" height="48" fill="{colour}" mask="url(#{uid}m)"/>')


def symbol_svg(px=48, **kw):
    mono = kw.pop('mono', None)
    body = symbol_mono('k', mono, **kw) if mono else symbol_body('k', **kw)
    return svg(px, px, body, '0 0 48 48')


# ---------------------------------------------------------------- type (Noto Sans and Noto Sans Devanagari, as outlines)
def instance(fname, wght):
    out = os.path.join(WORK, f'{fname[:-7]}-{wght}.ttf')
    f = TTFont(os.path.join(FONTS, fname))
    loc = {}
    for a in f['fvar'].axes:
        loc[a.axisTag] = wght if a.axisTag == 'wght' else (100 if a.axisTag == 'wdth' else a.defaultValue)
    instancer.instantiateVariableFont(f, loc, inplace=True)
    f.save(out)
    return out


class Font:
    def __init__(self, path):
        self.path = path
        self.tt = TTFont(path)
        self.gs = self.tt.getGlyphSet()
        self.order = self.tt.getGlyphOrder()
        self.upem = self.tt['head'].unitsPerEm
        self.hb = hb.Font(hb.Face(hb.Blob.from_file_path(path)))
        self.cap = getattr(self.tt['OS/2'], 'sCapHeight', 0) or 0.714 * self.upem


class Text:
    """Shaped text as one SVG path. Baseline at y=0, starting at x=0, y grows downwards."""

    def __init__(self, runs, size):
        self.parts, self.size = [], size
        bp = None
        x = 0.0
        self.bounds = None
        for font, text, track in runs:
            buf = hb.Buffer()
            buf.add_str(text)
            buf.guess_segment_properties()
            hb.shape(font.hb, buf, {'kern': True, 'liga': True})
            s = size / font.upem
            pen = SVGPathPen(font.gs, ntos=num)
            bp = BoundsPen(font.gs)
            for info, pos in zip(buf.glyph_infos, buf.glyph_positions):
                name = font.order[info.codepoint]
                t = (s, 0, 0, -s, x + pos.x_offset * s, -pos.y_offset * s)
                font.gs[name].draw(TransformPen(pen, t))
                font.gs[name].draw(TransformPen(bp, t))
                x += pos.x_advance * s + track * size
            self.parts.append(pen.getCommands())
            if bp.bounds:
                b = bp.bounds
                self.bounds = b if not self.bounds else (min(self.bounds[0], b[0]), min(self.bounds[1], b[1]),
                                                          max(self.bounds[2], b[2]), max(self.bounds[3], b[3]))
        self.advance = x
        self.d = ''.join(self.parts)

    @property
    def width(self):
        return self.bounds[2] - self.bounds[0]

    def path(self, fill, dx=0, dy=0):
        return f'<path transform="translate({num(dx)} {num(dy)})" fill="{fill}" d="{self.d}"/>'


LAT_S = Font(instance('NotoSans-VF.ttf', 600))
LAT_R = Font(instance('NotoSans-VF.ttf', 400))
DEV_S = Font(instance('NotoSansDevanagari-VF.ttf', 540))
DEV_R = Font(instance('NotoSansDevanagari-VF.ttf', 400))
CAP = LAT_S.cap / LAT_S.upem          # cap height per unit of font size (Latin)
_j = Text([(DEV_S, 'ज', 0)], 100)
HEADLINE = -_j.bounds[1] / 100        # Devanagari headline (shirorekha) height per unit of font size
DEV_MATCH = CAP / HEADLINE * 0.97     # Devanagari size that sits level with Latin capitals


def wordmark(lang, size):
    """'Khoj OS' or 'खोज ओएस': the name in Semibold, OS in Regular. Latin is tracked in by 1.2%."""
    if lang == 'en':
        return Text([(LAT_S, 'Khoj', -0.012), (LAT_R, ' OS', -0.012)], size)
    return Text([(DEV_S, 'खोज', 0), (DEV_R, ' ओएस', 0)], size * DEV_MATCH)


def line(lang, text, size, bold=False):
    if lang == 'en':
        return Text([(LAT_S if bold else LAT_R, text, 0)], size)
    return Text([(DEV_S if bold else DEV_R, text, 0)], size * DEV_MATCH)


# ---------------------------------------------------------------- lockups
SCHEMES = {  # name: (symbol, text colour)
    'on-light': ('colour', INK),
    'on-dark': ('colour', '#FFFFFF'),
    'black': ('#000000', '#000000'),
    'white': ('#FFFFFF', '#FFFFFF'),
}


def place_symbol(scheme, uid, x, y, size):
    kind = SCHEMES[scheme][0]
    body = symbol_body(uid) if kind == 'colour' else symbol_mono(uid, kind)
    return f'<g transform="translate({num(x)} {num(y)}) scale({num(size / 48)})">{body}</g>'


def lockup(kind, scheme, F=100.0):
    """Symbol and name side by side. kind: en, hi, or bi (English over Hindi). Returns SVG text."""
    ink = SCHEMES[scheme][1]
    cap = CAP * F
    if kind == 'bi':
        en = wordmark('en', F)
        hi = wordmark('hi', F * 0.58)
        hl = HEADLINE * F * 0.58 * DEV_MATCH
        block = cap + 0.68 * cap + hl
        body_h = block
    else:
        body_h = 1.95 * cap
    S = body_h * 48 / 42                  # symbol box, so the tile body (42 of 48) is body_h tall
    pad = S * 3 / 48                      # the box's inner margin around the tile
    cy = S / 2
    tx = S - pad + 0.52 * cap
    parts = [place_symbol(scheme, 'k', 0, 0, S)]
    if kind == 'en':
        t = wordmark('en', F)
        parts.append(t.path(ink, tx - t.bounds[0], cy + cap / 2))
        right = tx + t.width
        top, bottom = min(pad, cy + cap / 2 + t.bounds[1]), max(S - pad, cy + cap / 2 + t.bounds[3])
    elif kind == 'hi':
        t = wordmark('hi', F)
        hl = HEADLINE * F * DEV_MATCH
        base = cy + hl / 2
        parts.append(t.path(ink, tx - t.bounds[0], base))
        right = tx + t.width
        top, bottom = min(pad, base + t.bounds[1]), max(S - pad, base + t.bounds[3])
    else:
        b1 = cy - block / 2 + cap
        b2 = b1 + 0.68 * cap + hl
        parts.append(en.path(ink, tx - en.bounds[0], b1))
        parts.append(hi.path(ink, tx - hi.bounds[0], b2))
        right = tx + max(en.width, hi.width)
        top, bottom = min(pad, b1 + en.bounds[1]), max(S - pad, b2 + hi.bounds[3])
    w, h = right - pad, bottom - top
    return svg(w, h, ''.join(parts), f'{num(pad)} {num(top)} {num(w)} {num(h)}')


def wordmark_svg(lang, scheme, F=100.0):
    t = wordmark(lang, F)
    b = t.bounds
    return svg(b[2] - b[0], b[3] - b[1], t.path(SCHEMES[scheme][1]), f'{num(b[0])} {num(b[1])} {num(b[2] - b[0])} {num(b[3] - b[1])}')


def build_logo():
    out = {}
    write('logo/khoj-os-symbol.svg', symbol_svg(256))
    write('logo/khoj-os-symbol-small.svg', symbol_svg(24, variant='small'))
    write('logo/khoj-os-symbol-black.svg', symbol_svg(256, mono='#000000'))
    write('logo/khoj-os-symbol-white.svg', symbol_svg(256, mono='#FFFFFF'))
    for scheme in SCHEMES:
        for kind, name in (('en', 'lockup'), ('hi', 'lockup-hi'), ('bi', 'lockup-bilingual')):
            out[(kind, scheme)] = write(f'logo/khoj-os-{name}-{scheme}.svg', lockup(kind, scheme))
        write(f'logo/khoj-os-wordmark-{scheme}.svg', wordmark_svg('en', scheme))
        write(f'logo/khoj-os-wordmark-hi-{scheme}.svg', wordmark_svg('hi', scheme))
    return out


# ---------------------------------------------------------------- icons
HICOLOR = [16, 22, 24, 32, 48, 64, 96, 128, 256, 512]


def build_icons():
    app = symbol_svg(48, shadow=True)
    small = symbol_svg(48, variant='small')
    write('icons/hicolor/scalable/apps/khoj-os.svg', app)
    # Symbolic: GTK recolours #2e3436 to the text colour. Thicker cuts so they survive at 16 px.
    write('icons/hicolor/symbolic/apps/khoj-os-symbolic.svg',
          svg(16, 16, symbol_mono('k', '#2e3436', crease=3, outline=3, variant='small'), '0 0 48 48'))
    for px in HICOLOR:
        rasterize(small if px <= 24 else app, os.path.join(BR, f'icons/hicolor/{px}x{px}/apps/khoj-os.png'), px, px)
    write('icons/favicon.svg', small)
    rasterize(app, os.path.join(BR, 'icons/apple-touch-icon.png'), 180, 180)
    frames = [Image.open(os.path.join(BR, f'icons/hicolor/{px}x{px}/apps/khoj-os.png')) for px in (16, 32, 48)]
    frames[2].save(os.path.join(BR, 'icons/favicon.ico'), sizes=[(16, 16), (32, 32), (48, 48)],
                   append_images=frames[:2])


# ---------------------------------------------------------------- Plymouth
SCALES = {'75': 0.75, '100': 1.0, '125': 1.25, '150': 1.5, '200': 2.0, '250': 2.5, '300': 3.0}
PLY_THEMES = {  # theme: text, secondary text, icon ink, field fill, field edge, focus, teal, bullets
    'dark': dict(ink=DINK, ink2=DINK2, ink3=DINK3, field='#FFFFFF', field_a=0.07, edge=NEEL_DARK, teal=TEAL_DARK, track='#FFFFFF'),
    'light': dict(ink=INK, ink2=INK2, ink3=INK3, field='#FFFFFF', field_a=1.0, edge=NEEL, teal=TEAL, track=INK),
}
CAPTIONS = {
    'shutdown': ('Shutting down', 'बंद हो रहा है'),
    'reboot': ('Restarting', 'फिर से शुरू हो रहा है'),
    'updates': ('Installing an update. Keep the computer on.', 'अपडेट इंस्टॉल हो रहा है। कंप्यूटर चालू रखें।'),
    'password': ('Enter the password to start Khoj OS', 'खोज ओएस शुरू करने के लिए पासवर्ड डालें'),
}
SYMBOL_PX = 88       # the splash symbol at scale 1 (1366 x 768)
FIELD_W, FIELD_H = 300, 40
LOCK = ('<rect x="5" y="10.5" width="14" height="10" rx="2.2"/><path d="M8 10.5V7.8a4 4 0 0 1 8 0v2.7"/>'
        '<circle cx="12" cy="15.5" r="1.3" fill="{c}" stroke="none"/>')


def two_lines(en_text, hi_text, colour, s, bold=False):
    """English over Hindi, centred, as one image: 14 px Latin, Hindi to match, 24 px apart (at scale s)."""
    en = line('en', en_text, 14 * s, bold)
    hi = line('hi', hi_text, 14 * s, bold)
    pad = 3 * s
    w = max(en.advance, hi.advance) + 2 * pad
    top = -(CAP * 14 * s) - 6 * s
    b1 = pad - top
    b2 = b1 + 24 * s
    h = b2 + 7 * s + pad
    body = en.path(colour, (w - en.advance) / 2, b1) + hi.path(colour, (w - hi.advance) / 2, b2)
    return svg(round(w), round(h), body)


def diamond(px, colour):
    c = px / 2
    return svg(px, px, f'<path d="M{num(c)} 0L{num(px)} {num(c)}L{num(c)} {num(px)}L0 {num(c)}z" fill="{colour}"/>')


def solid_px(path, colour):
    Image.new('RGBA', (1, 1), colour).save(path)


def build_plymouth():
    d = os.path.join(BR, 'plymouth', 'khoj')
    for f in glob.glob(os.path.join(d, '*.png')):
        os.remove(f)
    for ks, s in SCALES.items():
        rasterize(symbol_svg(48, shadow=True), os.path.join(d, f'symbol-{ks}.png'), round(SYMBOL_PX * s), round(SYMBOL_PX * s))
        for theme, T in PLY_THEMES.items():
            wm = wordmark('en', 18 * s)
            b = wm.bounds
            p = 2 * s
            rasterize(svg(round(b[2] - b[0] + 2 * p), round(b[3] - b[1] + 2 * p), wm.path(T['ink'], p - b[0], p - b[1])),
                      os.path.join(d, f'wordmark-{theme}-{ks}.png'))
            for mode, (en, hi) in CAPTIONS.items():
                bold = mode == 'password'
                rasterize(two_lines(en, hi, T['ink'] if bold else T['ink2'], s, bold), os.path.join(d, f'caption-{mode}-{theme}-{ks}.png'))
            fw, fh, r, sw = FIELD_W * s, FIELD_H * s, 6 * s, 1.5 * s
            rasterize(svg(round(fw), round(fh), f'<rect x="{num(sw / 2)}" y="{num(sw / 2)}" width="{num(fw - sw)}" height="{num(fh - sw)}" '
                          f'rx="{num(r)}" fill="{T["field"]}" fill-opacity="{T["field_a"]}" stroke="{T["edge"]}" stroke-width="{num(sw)}"/>'),
                      os.path.join(d, f'field-{theme}-{ks}.png'))
            lp = round(18 * s)
            rasterize(svg(lp, lp, f'<g fill="none" stroke="{T["ink3"]}" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round">'
                          + LOCK.format(c=T['ink3']) + '</g>', '0 0 24 24'), os.path.join(d, f'lock-{theme}-{ks}.png'))
            rasterize(diamond(round(7 * s), T['ink']), os.path.join(d, f'bullet-{theme}-{ks}.png'))
            rasterize(diamond(round(8 * s) | 1, T['teal']), os.path.join(d, f'head-{theme}-{ks}.png'))
    for theme, T in PLY_THEMES.items():
        solid_px(os.path.join(d, f'px-track-{theme}.png'), T['track'])
        solid_px(os.path.join(d, f'px-fill-{theme}.png'), T['teal'])

    with open(os.path.join(BR, 'plymouth', 'src', 'khoj.script.in')) as f:
        tmpl = f.read()
    def hexf(c):
        return ', '.join(f'{int(c[i:i + 2], 16) / 255:.3f}' for i in (1, 3, 5))
    for name, theme in (('khoj', 'dark'), ('khoj-light', 'light')):
        top, bottom = (NIGHT_TOP, NIGHT_BOTTOM) if theme == 'dark' else (DAY_TOP, DAY_BOTTOM)
        script = (tmpl.replace('@THEME@', theme).replace('@TOP@', hexf(top)).replace('@BOTTOM@', hexf(bottom))
                  .replace('@TRACK_ALPHA@', '0.16' if theme == 'dark' else '0.13'))
        write(f'plymouth/{name}/{name}.script', '# Generated from branding/plymouth/src/khoj.script.in by branding/tools/build_assets.py.\n' + script)
        desc = 'dark, the default' if theme == 'dark' else 'light; boot with plymouth.splash=khoj-light'
        write(f'plymouth/{name}/{name}.plymouth', f'''[Plymouth Theme]
Name=Khoj OS ({theme})
Description=Khoj OS start-up, shutdown, update and disk-unlock screen ({desc})
ModuleName=script

[script]
ImageDir=/usr/share/plymouth/themes/khoj
ScriptFile=/usr/share/plymouth/themes/{name}/{name}.script
''')


# ---------------------------------------------------------------- GRUB
def pf2_name(path):
    """The font name GRUB's theme.txt has to use, read from the PF2 header (NAME section)."""
    with open(path, 'rb') as f:
        data = f.read(512)
    i = 0
    while i < len(data):
        tag, ln = data[i:i + 4], struct.unpack('>I', data[i + 4:i + 8])[0]
        if tag == b'NAME':
            return data[i + 8:i + 8 + ln].rstrip(b'\0').decode()
        i += 8 + ln
    raise ValueError(f'{path}: no NAME')


def nine_slice(dirpath, prefix, fill, r=6, edge=None):
    """GRUB pixmap style: <prefix>_{nw,n,ne,w,c,e,sw,s,se}.png from a rounded rectangle (drawn at 4x, then reduced)."""
    k, size = 4, 3 * r
    im = Image.new('RGBA', (size * k, size * k), (0, 0, 0, 0))
    dr = ImageDraw.Draw(im)
    dr.rounded_rectangle([0, 0, size * k - 1, size * k - 1], radius=r * k, fill=fill, outline=edge, width=k if edge else 0)
    im = im.resize((size, size), Image.LANCZOS)
    boxes = {'nw': (0, 0, r, r), 'n': (r, 0, 2 * r, r), 'ne': (2 * r, 0, 3 * r, r), 'w': (0, r, r, 2 * r), 'c': (r, r, 2 * r, 2 * r),
             'e': (2 * r, r, 3 * r, 2 * r), 'sw': (0, 2 * r, r, 3 * r), 's': (r, 2 * r, 2 * r, 3 * r), 'se': (2 * r, 2 * r, 3 * r, 3 * r)}
    for n, b in boxes.items():
        im.crop(b).save(os.path.join(dirpath, f'{prefix}_{n}.png'))


def build_grub():
    d = os.path.join(BR, 'grub', 'khoj')
    shutil.rmtree(d, ignore_errors=True)
    os.makedirs(d)
    rasterize(symbol_svg(48, shadow=True), os.path.join(d, 'logo.png'), 80, 80)
    wm = wordmark('en', 26)
    b = wm.bounds
    wpx, hpx = round(b[2] - b[0] + 4), round(b[3] - b[1] + 4)
    rasterize(svg(wpx, hpx, wm.path(DINK, 2 - b[0], 2 - b[1])), os.path.join(d, 'wordmark.png'))
    names = {}
    chars = ['-r', '0x20-0x7E,0x2022-0x2022,0x2191-0x2191,0x2193-0x2193']
    for key, font, size in (('item', LAT_R, 16), ('selected', LAT_S, 16), ('small', LAT_R, 14), ('term', LAT_R, 16)):
        out = os.path.join(d, f'khoj-{key}-{size}.pf2')
        subprocess.run(['grub-mkfont', '-s', str(size), '-n', 'Khoj Sans', *chars, '-o', out, font.path], check=True)
        names[key] = pf2_name(out)
    nine_slice(d, 'select', (20, 70, 160, 255))
    nine_slice(d, 'menu', (255, 255, 255, 10), edge=(255, 255, 255, 30))
    write('grub/khoj/theme.txt', f'''# Khoj OS GRUB theme. The menu stays hidden; it shows only when someone presses Esc while the computer starts,
# or after a start-up that did not finish. Generated by branding/tools/build_assets.py.
title-text: ""
desktop-color: "{NIGHT}"
terminal-font: "{names['term']}"
terminal-box: "menu_*.png"
terminal-left: "10%"
terminal-top: "10%"
terminal-width: "80%"
terminal-height: "80%"

+ image {{
  left = 50%-40
  top = 20%-40
  file = "logo.png"
}}
+ image {{
  left = 50%-{wpx // 2}
  top = 20%+64
  file = "wordmark.png"
}}
+ boot_menu {{
  left = 50%-260
  top = 20%+{64 + hpx + 40}
  width = 520
  height = 300
  menu_pixmap_style = "menu_*.png"
  item_font = "{names['item']}"
  selected_item_font = "{names['selected']}"
  item_color = "{DINK2}"
  selected_item_color = "#FFFFFF"
  selected_item_pixmap_style = "select_*.png"
  item_height = 40
  item_padding = 14
  item_spacing = 6
  icon_width = 0
  icon_height = 0
  item_icon_space = 0
  scrollbar = false
}}
+ label {{
  left = 0
  top = 100%-72
  width = 100%
  align = "center"
  color = "{DINK3}"
  font = "{names['small']}"
  text = "Use the arrow keys to choose, then press Enter"
}}
+ label {{
  id = "__timeout__"
  left = 0
  top = 100%-44
  width = 100%
  align = "center"
  color = "{DINK3}"
  font = "{names['small']}"
  text = "Starting the highlighted entry in %d s"
}}
''')
    return names


# ---------------------------------------------------------------- wallpapers
def build_wallpapers():
    for theme in ('light', 'dark'):
        src = os.path.join(BR, 'wallpapers', f'sahyadri-{theme}.svg')
        with open(src) as f:
            text = f.read()
        for w, h in ((1920, 1080), (2560, 1440)):
            png = os.path.join(WORK, f'wp-{theme}-{w}.png')
            rasterize(text, png, w, h)
            Image.open(png).convert('RGB').save(os.path.join(BR, 'wallpapers', f'sahyadri-{theme}-{w}x{h}.jpg'),
                                                quality=90, optimize=True, progressive=True, subsampling=0)
    write('wallpapers/khoj-os.xml', '''<?xml version="1.0"?>
<!DOCTYPE wallpapers SYSTEM "gnome-wp-list.dtd">
<!-- Khoj OS wallpapers, for GNOME-style background pickers. Light and dark are one pair. -->
<wallpapers>
  <wallpaper deleted="false">
    <name>Sahyadri</name>
    <filename>/usr/share/backgrounds/khoj-os/sahyadri-light.svg</filename>
    <filename-dark>/usr/share/backgrounds/khoj-os/sahyadri-dark.svg</filename-dark>
    <options>zoom</options>
    <shade_type>solid</shade_type>
    <pcolor>#9DBEEB</pcolor>
    <scolor>#163A80</scolor>
  </wallpaper>
</wallpapers>
''')


# ---------------------------------------------------------------- logo sheet
def data_uri(path):
    with open(path, 'rb') as f:
        return 'data:image/png;base64,' + base64.b64encode(f.read()).decode()


def inner(svg_text):
    """The contents and viewBox of a generated SVG, to nest it in the sheet."""
    vb = svg_text.split('viewBox="', 1)[1].split('"', 1)[0]
    body = svg_text.split('>', 1)[1].rsplit('</svg>', 1)[0]
    return vb, body


def nest(svg_text, x, y, w=None, h=None):
    vb, body = inner(svg_text)
    vw, vh = [float(v) for v in vb.split()[2:]]
    if w and not h:
        h = w * vh / vw
    if h and not w:
        w = h * vw / vh
    return f'<svg x="{num(x)}" y="{num(y)}" width="{num(w)}" height="{num(h)}" viewBox="{vb}">{body}</svg>', w, h


def label(x, y, text, size=22, colour=INK2, weight=400, anchor='start', lang='en'):
    fam = 'Noto Sans Devanagari' if lang == 'hi' else 'Noto Sans'
    return (f'<text x="{num(x)}" y="{num(y)}" font-family="{fam}" font-size="{size}" font-weight="{weight}" '
            f'fill="{colour}" text-anchor="{anchor}">{text}</text>')


def build_sheet():
    W, H = 2400, 3220
    p = [f'<rect width="{W}" height="{H}" fill="{MICA}"/>',
         '<defs><linearGradient id="night" x1="0" y1="0" x2="0" y2="1">'
         f'<stop offset="0" stop-color="{NIGHT_TOP}"/><stop offset="1" stop-color="{NIGHT_BOTTOM}"/></linearGradient>'
         '<pattern id="grid" width="20" height="20" patternUnits="userSpaceOnUse">'
         '<path d="M20 0H0V20" fill="none" stroke="#1446A0" stroke-opacity=".12" stroke-width="1"/></pattern></defs>']
    # Hero: the bilingual lockup on the boot screen's night.
    p.append(f'<rect width="{W}" height="900" fill="url(#night)"/>')
    _, w, h = nest(lockup('bi', 'on-dark'), 0, 0, h=300)
    p.append(nest(lockup('bi', 'on-dark'), (W - w) / 2, 450 - h / 2, h=300)[0])
    p.append(label(120, 840, 'Khoj OS identity, Abhrak family', 22, DINK3))
    p.append(label(W - 120, 840, 'Noto Sans Semibold and Regular, Noto Sans Devanagari, set as outlines', 22, DINK3, anchor='end'))

    # Construction: the symbol on its 48 grid, with the clear space.
    y0 = 1000
    p.append(label(120, y0 + 30, 'Symbol', 34, INK, 600))
    p.append(label(120, y0 + 76, 'The Abhrak app tile, folded like a page, carrying the Khoj compass needle.', 24, INK2))
    p.append(label(120, y0 + 110, 'North is teal, south is paper, turned 35 degrees so it points into the fold.', 24, INK2))
    p.append(label(120, y0 + 144, 'Keep clear space of a quarter of the symbol on every side.', 24, INK2))
    gx, gy, gs = 120, y0 + 200, 480
    p.append(f'<rect x="{gx}" y="{gy}" width="{gs}" height="{gs}" fill="url(#grid)"/>')
    p.append(nest(symbol_svg(48), gx, gy, gs, gs)[0])
    # Variants
    vx = 720
    for i, (name, sv, bg) in enumerate((('Colour', symbol_svg(48), '#FFFFFF'), ('Colour on night', symbol_svg(48), NIGHT),
                                        ('One colour', symbol_svg(48, mono='#000000'), '#FFFFFF'),
                                        ('Reversed', symbol_svg(48, mono='#FFFFFF'), NEEL))):
        x = vx + i * 410
        p.append(f'<rect x="{x}" y="{gy}" width="370" height="370" rx="16" fill="{bg}"/>')
        p.append(nest(sv, x + 85, gy + 70, 200, 200)[0])
        p.append(label(x, gy + 410, name, 24, INK2))

    # Lockups
    y1 = 1800
    p.append(label(120, y1, 'Lockups', 34, INK, 600))
    p.append(label(120, y1 + 46, 'English, Hindi and both. The name is Semibold, OS is Regular. Never retype the name: use these files.', 24, INK2))
    cells = (('en', 'on-light', '#FFFFFF'), ('hi', 'on-light', '#FFFFFF'), ('bi', 'on-light', '#FFFFFF'),
             ('en', 'on-dark', NIGHT), ('hi', 'white', NEEL), ('bi', 'black', '#FFFFFF'))
    for i, (kind, scheme, bg) in enumerate(cells):
        cx, cy = 120 + (i % 3) * 730, y1 + 100 + (i // 3) * 330
        p.append(f'<rect x="{cx}" y="{cy}" width="690" height="290" rx="16" fill="{bg}"/>')
        svgt = lockup(kind, scheme)
        el, w, h = nest(svgt, 0, 0, h=96 if kind != 'bi' else 120)
        if w > 560:
            el, w, h = nest(svgt, 0, 0, w=560)
        p.append(nest(svgt, cx + (690 - w) / 2, cy + (290 - h) / 2, w, h)[0])

    # App icon at its real pixel sizes, and colours.
    y2 = 2580
    p.append(label(120, y2, 'App icon', 34, INK, 600))
    p.append(label(120, y2 + 46, 'Rendered sizes from icons/hicolor. 24 px and below use the small drawing, with a wider needle.', 24, INK2))
    x = 120
    for px in (256, 128, 64, 48, 32, 24, 16):
        path = os.path.join(BR, f'icons/hicolor/{px}x{px}/apps/khoj-os.png')
        p.append(f'<image x="{x}" y="{y2 + 100 + 256 - px}" width="{px}" height="{px}" href="{data_uri(path)}"/>')
        p.append(label(x, y2 + 400, f'{px}', 22, INK3))
        x += px + 56
    sw = [('Khoj Neel', NEEL), ('Deep Neel', NEEL_DEEP), ('Sui teal', TEAL), ('Teal on dark', TEAL_DARK), ('Night', NIGHT), ('Ink', INK)]
    for i, (name, c) in enumerate(sw):
        sx = 1300 + (i % 3) * 330
        sy = y2 + 90 + (i // 3) * 170
        p.append(f'<rect x="{sx}" y="{sy}" width="96" height="96" rx="12" fill="{c}"/>')
        p.append(label(sx + 116, sy + 42, name, 24, INK, 600))
        p.append(label(sx + 116, sy + 76, c, 22, INK2))
    sheet = svg(W, H, ''.join(p))
    write('sheet/logo-sheet.svg', sheet)
    rasterize(sheet, os.path.join(BR, 'sheet', 'logo-sheet.png'))


def main():
    build_logo()
    build_icons()
    build_plymouth()
    names = build_grub()
    print('GRUB fonts:', names)
    if os.path.exists(os.path.join(BR, 'wallpapers', 'sahyadri-light.svg')):
        build_wallpapers()
    build_sheet()
    shutil.rmtree(WORK, ignore_errors=True)
    print('brand assets built')


if __name__ == '__main__':
    main()
