#!/usr/bin/env python3
"""Build the Hindi-English glossary for the reader's word pop-up from Wiktionary data extracted by Kaikki.org.

Input: kaikki.org-dictionary-Hindi.jsonl(.gz), the Hindi entries of English Wiktionary (CC BY-SA 4.0 and GFDL).
Output, in OUT (served at /reader-mode/glossary/):
  meta.json            source, licence, download date and sha256, counts
  LICENSE.txt          the attribution and licence notice
  hi/<hex>.json        Hindi words starting with that code point: {"w": {word: [[pos, roman, [glosses]]]}, "f": {form: word}}
  en/<a-z|_>.json      English words: {"w": {english: [[hindi, roman]]}}
Shards keep each tap's download small on slow computers. Only the Python standard library is used.

Usage: build.py INPUT OUT --sha256 HEX --retrieved YYYY-MM-DD --url URL
"""
import argparse
import gzip
import json
import os
import re
import sys
import unicodedata

DEV = re.compile(r'^[\u0900-\u097F\u200c\u200d]+$')
DEV_PHRASE = re.compile(r'^[\u0900-\u097F\u200c\u200d ]+$')
EN_WORD = re.compile(r"^[a-z][a-z' -]*$")
MAX_GLOSSES = 3
MAX_GLOSS_LEN = 100
MAX_EN_TARGETS = 6
SKIP_POS = {'name', 'character', 'symbol', 'suffix', 'prefix', 'infix', 'affix', 'romanization', 'abbrev'}


def nfc(s):
    return unicodedata.normalize('NFC', s).strip()


def clean_gloss(g):
    g = re.sub(r'\s+', ' ', g).strip()
    if len(g) > MAX_GLOSS_LEN:
        g = g[:MAX_GLOSS_LEN - 1].rsplit(' ', 1)[0] + '…'
    return g


def english_keys(gloss):
    """Short English words or phrases in a gloss, for the English to Hindi direction."""
    g = re.sub(r'\([^)]*\)', '', gloss)
    out = []
    for piece in re.split(r'[,;/]', g):
        p = piece.strip().lower().rstrip('.')
        p = re.sub(r'^(to|a|an|the) ', '', p)
        if p and EN_WORD.match(p) and len(p.split()) <= 2 and len(p) <= 30:
            out.append(p)
    return out


def shard_hi(word):
    return '%04x' % ord(word[0])


def shard_en(word):
    c = word[0]
    return c if 'a' <= c <= 'z' else '_'


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument('input')
    ap.add_argument('out')
    ap.add_argument('--sha256', default='')
    ap.add_argument('--retrieved', default='')
    ap.add_argument('--url', default='')
    a = ap.parse_args()

    opener = gzip.open if a.input.endswith('.gz') else open
    hi = {}       # word -> list of [pos, roman, glosses]
    forms = {}    # inflected form -> word
    en = {}       # english -> list of (rank, hindi, roman)
    lines = 0
    with opener(a.input, 'rt', encoding='utf-8') as f:
        for line in f:
            lines += 1
            try:
                d = json.loads(line)
            except ValueError:
                continue
            if d.get('lang_code') != 'hi':
                continue
            word = nfc(d.get('word', ''))
            pos = d.get('pos', '')
            if not word or not DEV_PHRASE.match(word) or pos in SKIP_POS:
                continue
            roman = ''
            for fm in d.get('forms', []):
                if 'romanization' in (fm.get('tags') or []):
                    roman = fm.get('form', '')
                    break
            glosses = []
            for s in d.get('senses', []):
                if s.get('form_of') or s.get('alt_of'):
                    target = (s.get('form_of') or s.get('alt_of'))[0].get('word', '')
                    target = nfc(target)
                    if DEV.match(word) and target and DEV_PHRASE.match(target) and target != word:
                        forms.setdefault(word, target)
                    continue
                gs = s.get('glosses') or []
                if not gs:
                    continue
                g = clean_gloss(gs[-1])
                if g and g not in glosses:
                    glosses.append(g)
                if len(glosses) >= MAX_GLOSSES:
                    break
            if glosses:
                hi.setdefault(word, []).append([pos, roman, glosses])
                if ' ' not in word:
                    for gi, g in enumerate(glosses):
                        for pi, k in enumerate(english_keys(g)):
                            en.setdefault(k, []).append((gi * 10 + pi, word, roman))
            for fm in d.get('forms', []):
                if fm.get('source') not in ('declension', 'conjugation', 'inflection'):
                    continue
                form = nfc(fm.get('form', ''))
                if form and form != word and DEV.match(form) and DEV.match(word):
                    forms.setdefault(form, word)

    # Forms that are words of their own keep their own entry.
    forms = {k: v for k, v in forms.items() if k not in hi and v in hi}

    os.makedirs(os.path.join(a.out, 'hi'), exist_ok=True)
    os.makedirs(os.path.join(a.out, 'en'), exist_ok=True)
    shards = {}
    for w, entries in hi.items():
        shards.setdefault(shard_hi(w), {'w': {}, 'f': {}})['w'][w] = entries
    for fm, w in forms.items():
        shards.setdefault(shard_hi(fm), {'w': {}, 'f': {}})['f'][fm] = w
    for k, v in shards.items():
        with open(os.path.join(a.out, 'hi', k + '.json'), 'w', encoding='utf-8') as f:
            json.dump(v, f, ensure_ascii=False, separators=(',', ':'), sort_keys=True)
    en_shards = {}
    for k, targets in en.items():
        seen, best = set(), []
        for _, w, r in sorted(targets, key=lambda t: t[0]):
            if w in seen:
                continue
            seen.add(w)
            best.append([w, r])
            if len(best) >= MAX_EN_TARGETS:
                break
        en_shards.setdefault(shard_en(k), {'w': {}})['w'][k] = best
    for k, v in en_shards.items():
        with open(os.path.join(a.out, 'en', k + '.json'), 'w', encoding='utf-8') as f:
            json.dump(v, f, ensure_ascii=False, separators=(',', ':'), sort_keys=True)

    meta = {
        'source': 'Wiktionary, the free dictionary (English edition), Hindi entries, extracted by Kaikki.org (Wiktextract)',
        'url': a.url,
        'licence': 'CC BY-SA 4.0 and GFDL (the licences of Wiktionary)',
        'licence_url': 'https://creativecommons.org/licenses/by-sa/4.0/',
        'attribution': 'Wiktionary contributors; extracted by Tatu Ylonen, Wiktextract, kaikki.org',
        'retrieved': a.retrieved,
        'sha256': a.sha256,
        'hindi_words': len(hi),
        'hindi_forms': len(forms),
        'english_words': len(en),
        'shards': sorted(shards),
        'en_shards': sorted(en_shards),
    }
    with open(os.path.join(a.out, 'meta.json'), 'w', encoding='utf-8') as f:
        json.dump(meta, f, ensure_ascii=False, indent=1)
    with open(os.path.join(a.out, 'LICENSE.txt'), 'w', encoding='utf-8') as f:
        f.write(LICENSE.format(**meta))
    print(f'glossary: {lines} lines read, {len(hi)} Hindi words, {len(forms)} forms, {len(en)} English words', file=sys.stderr)
    if len(hi) < 1000:
        sys.exit('glossary: too few Hindi words; is the input right?')


LICENSE = """Hindi-English glossary used by the Khoj OS reader

Source: {source}
Download: {url}
Retrieved: {retrieved}, sha256 {sha256}

The text of the definitions comes from Wiktionary (https://en.wiktionary.org/), written by Wiktionary contributors,
and was extracted into machine-readable form by Kaikki.org using Wiktextract (Tatu Ylonen, "Wiktextract: Wiktionary
as Machine-Readable Structured Data", LREC 2022). It is available under the Creative Commons Attribution-ShareAlike
4.0 International licence (https://creativecommons.org/licenses/by-sa/4.0/) and the GNU Free Documentation License.

Changes made for Khoj OS: only Hindi entries were kept; each word keeps its part of speech, romanisation and at most
three short definitions; an English-to-Hindi index was made from those definitions; inflected forms point to their
dictionary word; the result was split into small files by first letter. These changed files are shared under the
same licence, CC BY-SA 4.0.
"""

if __name__ == '__main__':
    main()
