#!/usr/bin/env python3
"""Writes the on-screen keyboard's layouts (CI only: osk/ci-prebuild.sh).

    gen-layouts.py <out dir>

Two kinds of layout for each Indian language, and English:
  <lang>-easy      child-friendly: the vowels on a shelf of their own (they turn into vowel signs after a consonant),
                   the consonants grouped by varga, a join key (halant) for conjuncts, the anusvara and friends
  <lang>-inscript  InScript, key for key as on a school keyboard, for students learning to type. Built from one
                   Devanagari table: InScript gives every script the same key for the same sound, and Unicode keeps
                   the scripts in the same order, so a fixed offset gives the other scripts (a key whose letter the
                   script lacks stays blank)
  en               QWERTY
Each layout also has a numbers and symbols page. index.json lists the languages in the order of docs/i18n.md and
maps layouts to Fcitx5 input methods (lang/ime/fcitx5/profile).

Key fields (layout JSON): id (the key's name for "khoj-osk --cmd press:<id>", default its text), t (text typed),
m (text typed on the vowel shelf after a consonant: the vowel sign), s (with Shift), g (the Latin key it sits on, for
InScript), nt (native digit), a (action), w (width in keys), end (pushed to the right edge), gap (an empty slot),
c (style class), n (spoken description: the Unicode name).
"""
import json
import os
import sys
import unicodedata

# docs/i18n.md: the order every picker uses, each language named in its own script.
LANGS = [
    # code, name, short (globe key), script class, font, offset from Devanagari, letters-page label
    ("en", "English", "EN", "latn", "Noto Sans", None, "abc"),
    ("hi", "हिन्दी", "हि", "deva", "Noto Sans Devanagari", 0x000, "अ आ"),
    ("mr", "मराठी", "म", "deva", "Noto Sans Devanagari", 0x000, "अ आ"),
    ("bn", "বাংলা", "বা", "beng", "Noto Sans Bengali", 0x080, "অ আ"),
    ("ta", "தமிழ்", "த", "taml", "Noto Sans Tamil", 0x280, "அ ஆ"),
    ("te", "తెలుగు", "తె", "telu", "Noto Sans Telugu", 0x300, "అ ఆ"),
    ("gu", "ગુજરાતી", "ગુ", "gujr", "Noto Sans Gujarati", 0x180, "અ આ"),
    ("kn", "ಕನ್ನಡ", "ಕ", "knda", "Noto Sans Kannada", 0x380, "ಅ ಆ"),
]

# Fcitx5 input methods, as lang/ime/fcitx5/profile names them: English (keyboard-us); phonetic GoVarnam for each
# language (hi, mr, bn, ta, te, gu, kn); InScript as XKB "in" and its variants. Choosing a layout on the keyboard
# selects its input method, so a physical keyboard types the same language and the indicator agrees; when the student
# changes the input method (Ctrl+Space), the keyboard follows. The keyboard's own text goes past the input method.
IM = {
    "en": "keyboard-us",
    "hi-easy": "hi", "mr-easy": "mr", "bn-easy": "bn", "ta-easy": "ta", "te-easy": "te", "gu-easy": "gu", "kn-easy": "kn",
    "hi-inscript": "keyboard-in",
    "mr-inscript": "keyboard-in-marathi",
    "bn-inscript": "keyboard-in-ben_inscript",
    "ta-inscript": "keyboard-in-tam",
    "te-inscript": "keyboard-in-tel",
    "gu-inscript": "keyboard-in-guj",
    "kn-inscript": "keyboard-in-kan",
}

# ---------------------------------------------------------------- the easy layouts
# vowels and their signs line up: the first vowel's "sign" is the halant (a consonant without its vowel).
# rows: consonant rows, each a list of groups (a varga, or the semivowels, sibilants and the conjuncts children
# learn as letters). marks: anusvara, visarga, chandrabindu, nukta. punct: the bottom row's right end.
EASY = {
    "hi": dict(
        vowels="अ आ इ ई उ ऊ ऋ ए ऐ ओ औ ऑ",
        signs="् ा ि ी ु ू ृ े ै ो ौ ॉ",
        rows=[["क ख ग घ ङ", "च छ ज झ ञ"], ["ट ठ ड ढ ण", "त थ द ध न"], ["प फ ब भ म", "य र ल व"],
              ["श ष स ह", "क्ष त्र ज्ञ श्र"]],
        marks="ं ः ँ ़", punct="। , ?"),
    "mr": dict(
        vowels="अ आ इ ई उ ऊ ऋ ए ऐ ओ औ ॲ ऑ",
        signs="् ा ि ी ु ू ृ े ै ो ौ ॅ ॉ",
        rows=[["क ख ग घ ङ", "च छ ज झ ञ"], ["ट ठ ड ढ ण", "त थ द ध न"], ["प फ ब भ म", "य र ल व"],
              ["श ष स ह ळ", "क्ष ज्ञ श्र"]],
        marks="ं ः ँ ़", punct="। , ?"),
    "bn": dict(
        vowels="অ আ ই ঈ উ ঊ ঋ এ ঐ ও ঔ",
        signs="্ া ি ী ু ূ ৃ ে ৈ ো ৌ",
        # ড় ঢ় য় as letter + nukta: the precomposed forms are composition exclusions, so text keeps them decomposed.
        rows=[["ক খ গ ঘ ঙ", "চ ছ জ ঝ ঞ"], ["ট ঠ ড ঢ ণ", "ত থ দ ধ ন"], ["প ফ ব ভ ম", "য র ল ক্ষ"],
              ["শ ষ স হ", "ড\u09bc ঢ\u09bc য\u09bc ৎ"]],
        marks="ং ঃ ঁ ়", punct="। , ?"),
    "ta": dict(
        vowels="அ ஆ இ ஈ உ ஊ எ ஏ ஐ ஒ ஓ ஔ",
        signs="் ா ி ீ ு ூ ெ ே ை ொ ோ ௌ",
        # Tamil's own groups: vallinam, mellinam, idaiyinam, and the grantha letters.
        rows=[["க ச ட த ப ற", "ங ஞ ண ந ம ன"], ["ய ர ல வ ழ ள", "ஜ ஷ ஸ ஹ க்ஷ ஸ்ரீ"]],
        marks="ஃ", punct=", . ?"),
    "te": dict(
        vowels="అ ఆ ఇ ఈ ఉ ఊ ఋ ఎ ఏ ఐ ఒ ఓ ఔ",
        signs="్ ా ి ీ ు ూ ృ ె ే ై ొ ో ౌ",
        rows=[["క ఖ గ ఘ ఙ", "చ ఛ జ ఝ ఞ"], ["ట ఠ డ ఢ ణ", "త థ ద ధ న"], ["ప ఫ బ భ మ", "య ర ల వ"],
              ["శ ష స హ ళ", "క్ష ఱ"]],
        marks="ం ః ఁ", punct=", . ?"),
    "gu": dict(
        vowels="અ આ ઇ ઈ ઉ ઊ ઋ એ ઐ ઓ ઔ ઑ",
        signs="્ ા િ ી ુ ૂ ૃ ે ૈ ો ૌ ૉ",
        rows=[["ક ખ ગ ઘ ઙ", "ચ છ જ ઝ ઞ"], ["ટ ઠ ડ ઢ ણ", "ત થ દ ધ ન"], ["પ ફ બ ભ મ", "ય ર લ વ"],
              ["શ ષ સ હ ળ", "ક્ષ જ્ઞ"]],
        marks="ં ઃ ઁ", punct=", . ?"),
    "kn": dict(
        vowels="ಅ ಆ ಇ ಈ ಉ ಊ ಋ ಎ ಏ ಐ ಒ ಓ ಔ",
        signs="್ ಾ ಿ ೀ ು ೂ ೃ ೆ ೇ ೈ ೊ ೋ ೌ",
        rows=[["ಕ ಖ ಗ ಘ ಙ", "ಚ ಛ ಜ ಝ ಞ"], ["ಟ ಠ ಡ ಢ ಣ", "ತ ಥ ದ ಧ ನ"], ["ಪ ಫ ಬ ಭ ಮ", "ಯ ರ ಲ ವ"],
              ["ಶ ಷ ಸ ಹ ಳ", "ಕ್ಷ ಜ್ಞ ಱ"]],
        marks="ಂ ಃ", punct=", . ?"),
}

# ---------------------------------------------------------------- InScript (Devanagari, as on Windows and in CBSE labs)
# Each physical key: (Latin key, unshifted, shifted). Digits are the script's own.
INSCRIPT_ROWS = [
    [("`", "ॊ", "ऒ"), ("1", "१", "ऍ"), ("2", "२", "ॅ"), ("3", "३", "्र"), ("4", "४", "र्"), ("5", "५", "ज्ञ"),
     ("6", "६", "त्र"), ("7", "७", "क्ष"), ("8", "८", "श्र"), ("9", "९", "("), ("0", "०", ")"), ("-", "-", "ः"),
     ("=", "ृ", "ऋ")],
    [("q", "ौ", "औ"), ("w", "ै", "ऐ"), ("e", "ा", "आ"), ("r", "ी", "ई"), ("t", "ू", "ऊ"), ("y", "ब", "भ"),
     ("u", "ह", "ङ"), ("i", "ग", "घ"), ("o", "द", "ध"), ("p", "ज", "झ"), ("[", "ड", "ढ"), ("]", "़", "ञ"),
     ("\\", "ॉ", "ऑ")],
    [("a", "ो", "ओ"), ("s", "े", "ए"), ("d", "्", "अ"), ("f", "ि", "इ"), ("g", "ु", "उ"), ("h", "प", "फ"),
     ("j", "र", "ऱ"), ("k", "क", "ख"), ("l", "त", "थ"), (";", "च", "छ"), ("'", "ट", "ठ")],
    [("z", "ॆ", "ऎ"), ("x", "ं", "ँ"), ("c", "म", "ण"), ("v", "न", "ऩ"), ("b", "व", "ऴ"), ("n", "ल", "ळ"),
     ("m", "स", "श"), (",", ",", "ष"), (".", ".", "।"), ("/", "य", "य़")],
]
SHARED = {"\u0964", "\u0965"}  # danda and double danda are shared by every Indian script


def shift_script(text, offset):
    """Devanagari text to another script, or None when the script lacks one of its letters."""
    out = []
    for ch in text:
        cp = ord(ch)
        if 0x0900 <= cp <= 0x097F and ch not in SHARED:
            cp += offset
            try:
                unicodedata.name(chr(cp))
            except ValueError:
                return None
        out.append(chr(cp))
    return "".join(out)


def describe(text):
    """The spoken description: Unicode names without the script, "letter ka", "vowel sign i"."""
    parts = []
    for ch in text:
        try:
            name = unicodedata.name(ch).lower()
        except ValueError:
            continue
        for script in ("devanagari ", "bengali ", "tamil ", "telugu ", "gujarati ", "kannada "):
            if name.startswith(script):
                name = name[len(script):]
        parts.append(name)
    return " + ".join(parts)


def char_key(text, **kw):
    k = {"t": text}
    n = describe(text)
    if n:
        k["n"] = n
    k.update(kw)
    return k


def fn(action, w=1.0, **kw):
    k = {"a": action, "id": action, "w": w}
    k.update(kw)
    return k


def numrow(digits):
    keys = []
    for i, d in enumerate("1234567890"):
        k = {"t": d, "id": d}
        if digits:
            k["nt"] = digits[(i + 1) % 10]
        keys.append(k)
    return {"numrow": True, "keys": keys}


def native_digits(offset):
    return "".join(chr(0x0966 + offset + i) for i in range(10)) if offset is not None else None


def symbols_page(lang, digits, letters_label, danda, rare=()):
    row1 = []
    for i, d in enumerate("1234567890"):
        k = {"t": d, "id": d}
        if digits:
            k["nt"] = digits[(i + 1) % 10]
        row1.append(k)
    row1.append(fn("backspace", 1.5, end=True))
    row2 = [char_key(c) for c in "@ # ₹ % & - + = ( )".split()] + [fn("enter", 1.5, end=True)]
    row3 = []
    if digits:
        row3.append(fn("digits", 1.5))
    # Rare signs (the nukta, for क़ ज़ फ़) live here, out of the letters' rows.
    row3 += [char_key(m, c="mark", l="\u25cc" + m) for m in rare]
    row3 += [char_key(c) for c in "* \" ' : ; ! ? / _".split()]
    row4 = [fn("page:main", 1.5, l=letters_label), fn("globe"), fn("left"), fn("space", 4.0), fn("right")]
    row4 += [char_key(c) for c in ([danda] if danda else []) + [",", "."]]
    return {"id": "sym", "rows": [{"keys": row1}, {"keys": row2}, {"keys": row3}, {"keys": row4}]}


def easy_layout(code, name, short, script, font, offset, letters):
    d = EASY[code]
    vowels, signs = d["vowels"].split(), d["signs"].split()
    assert len(vowels) == len(signs), code
    digits = native_digits(offset)
    rows = [numrow(digits)]
    shelf = [char_key(v, m=s, c="vowel", ml=("\u25cc" + s)) for v, s in zip(vowels, signs)]
    rows.append({"keys": shelf + [fn("backspace", 1.5, end=True)]})
    right = [fn("enter", 1.5, end=True), fn("join", 1.5, end=True, t=signs[0], l="\u25cc" + signs[0], c="join", n=describe(signs[0]))]
    consonants = set()
    for i, groups in enumerate(d["rows"]):
        keys = []
        for j, g in enumerate(groups):
            if j:
                keys.append({"gap": 0.5})
            for c in g.split():
                keys.append(char_key(c, c="cons"))
                consonants.add(c)
        if i < len(right):
            keys.append(right[i])
        rows.append({"keys": keys})
    danda = "।" if "।" in d["punct"].split() else None
    bottom = [fn("page:sym", 1.5, l="123", nl=(digits[1:4] if digits else None)), fn("globe")]
    marks = d["marks"].split()
    rare = [m for m in marks if ord(m) & 0x7F == 0x3C]   # the nukta (U+093C, U+09BC, ...)
    bottom += [char_key(m, c="mark", l="\u25cc" + m) for m in marks if m not in rare]
    bottom.append(fn("space", 4.0))
    bottom += [char_key(p) for p in d["punct"].split()]
    rows.append({"keys": bottom})
    return {
        "id": f"{code}-easy", "lang": code, "style": "easy", "name": name, "short": short, "script": script,
        "font": font, "halant": signs[0], "digits": digits, "letters": letters,
        "classes": classes(vowels, signs[1:] + d["marks"].split(), consonants, signs[0]),
        "pages": [{"id": "main", "rows": rows}, symbols_page(code, digits, letters, danda, rare)],
    }


def classes(vowels, marks, consonants, halant):
    """Codepoint classes the keyboard needs to know what comes next: the last codepoint of a consonant key that is
    a consonant letter (क्ष ends in ष), and the vowel signs and marks."""
    cons = set()
    for c in consonants:
        last = c[-1]
        if unicodedata.category(last) == "Lo":
            cons.add(last)
        elif unicodedata.category(last) == "Mn" and len(c) > 1 and unicodedata.category(c[-2]) == "Lo":
            cons.add(c[-2])  # letter + nukta
    # Khanda ta (ৎ) is a consonant without a vowel: nothing attaches to it.
    cons.discard("\u09ce")
    nukta = "".join(ch for ch in marks if "NUKTA" in unicodedata.name(ch, ""))
    return {"consonant": "".join(sorted(cons)), "sign": "".join(sorted(set("".join(marks)))), "nukta": nukta,
            "halant": halant}


def inscript_layout(code, name, short, script, font, offset, letters):
    digits = native_digits(offset)
    stagger = [0.0, 0.5, 0.75, 0.0]
    rows = []
    for r, keys in enumerate(INSCRIPT_ROWS):
        out = []
        if r == 3:
            out.append(fn("shift", 1.5))
        elif stagger[r]:
            out.append({"gap": stagger[r]})
        for latin, base, shifted in keys:
            b = shift_script(base, offset) if base not in "-,." else base
            s = shift_script(shifted, offset) if shifted not in "()" else shifted
            k = {"id": latin, "g": latin}
            if b:
                k["t"] = b
                k["n"] = describe(b)
            if s and s != b:
                k["s"] = s
                k["sn"] = describe(s)
            if not b and not s:
                k["blank"] = True
            out.append(k)
        if r == 0:
            out.append(fn("backspace", 1.5, end=True))
        elif r == 2:
            out.append(fn("enter", 1.5, end=True))
        elif r == 3:
            out.append(fn("shift", 1.5, end=True, id="shift-r"))
        rows.append({"keys": out})
    danda = "।" if code in ("hi", "mr", "bn") else "."
    rows.append({"keys": [fn("page:sym", 1.5, l="123", nl=(digits[1:4] if digits else None)), fn("globe"),
                          fn("space", 7.0),
                          # "." is on the letter rows already: scripts without a danda get "?" here
                          char_key(danda, id="danda") if danda != "." else char_key("?", id="question"),
                          fn("left"), fn("right")]})
    return {
        "id": f"{code}-inscript", "lang": code, "style": "inscript", "name": name, "short": short, "script": script,
        "font": font, "halant": shift_script("्", offset), "digits": digits, "letters": letters,
        "classes": None,
        "pages": [{"id": "main", "rows": rows}, symbols_page(code, digits, letters, danda if danda != "." else None)],
    }


def english_layout():
    rows = [numrow(None)]
    r1 = [char_key(c, s=c.upper(), n=c) for c in "qwertyuiop"] + [fn("backspace", 1.5, end=True)]
    r2 = [{"gap": 0.5}] + [char_key(c, s=c.upper(), n=c) for c in "asdfghjkl"] + [fn("enter", 1.5, end=True)]
    r3 = [fn("shift", 1.5)] + [char_key(c, s=c.upper(), n=c) for c in "zxcvbnm"]
    r3 += [char_key(",", s="!"), char_key(".", s="?"), fn("shift", 1.5, end=True, id="shift-r")]
    r4 = [fn("page:sym", 1.5, l="123"), fn("globe"), char_key("@"), fn("space", 5.0), char_key("'"),
          fn("left"), fn("right")]
    rows += [{"keys": r1}, {"keys": r2}, {"keys": r3}, {"keys": r4}]
    return {
        "id": "en", "lang": "en", "style": "qwerty", "name": "English", "short": "EN", "script": "latn",
        "font": "Noto Sans", "halant": None, "digits": None, "letters": "abc", "classes": None,
        "pages": [{"id": "main", "rows": rows}, symbols_page("en", None, "abc", None)],
    }


def check(layout):
    ids = set()
    for page in layout["pages"]:
        seen = set()
        for row in page["rows"]:
            for k in row["keys"]:
                if k.get("gap"):
                    continue
                if "id" not in k:
                    k["id"] = k.get("t", "")
                if not k["id"]:
                    sys.exit(f"{layout['id']}: a key without id or text")
                if k["id"] in seen:
                    print(f"warning: {layout['id']}/{page['id']}: two keys called {k['id']}", file=sys.stderr)
                    n = 2
                    while f"{k['id']}#{n}" in seen:
                        n += 1
                    k["id"] = f"{k['id']}#{n}"
                seen.add(k["id"])
        ids |= seen
    return layout


def main():
    out = sys.argv[1]
    os.makedirs(out, exist_ok=True)
    index = {"languages": [], "im": IM}
    total = 0
    for code, name, short, script, font, offset, letters in LANGS:
        layouts = []
        if code == "en":
            layouts.append(english_layout())
        else:
            layouts.append(easy_layout(code, name, short, script, font, offset, letters))
            layouts.append(inscript_layout(code, name, short, script, font, offset, letters))
        for lay in layouts:
            check(lay)
            with open(os.path.join(out, f"{lay['id']}.json"), "w", encoding="utf-8") as f:
                json.dump(lay, f, ensure_ascii=False, indent=1)
            keys = sum(len(r["keys"]) for p in lay["pages"] for r in p["rows"])
            print(f"layout {lay['id']}: {keys} keys")
            total += 1
        index["languages"].append({"code": code, "name": name, "short": short, "script": script, "font": font,
                                   "layouts": [lay["id"] for lay in layouts]})
    with open(os.path.join(out, "index.json"), "w", encoding="utf-8") as f:
        json.dump(index, f, ensure_ascii=False, indent=1)
    print(f"layouts: {total} for {len(LANGS)} languages")


if __name__ == "__main__":
    main()
