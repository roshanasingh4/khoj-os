"""Checks that every Layer 1 consent notice in compliance/ is the setup screen's consent text, word for word.
   CONSENT.md holds en, hi, mr and gu; CONSENT.<lang>.md holds a translated Layer 1 plus an English copy for comparison.
   Each Layer 1 must contain every privacy.* line of that language's web/www/setup/i18n/<lang>.json (bold marks and line
   wrapping ignored), so the notice cannot drift from the screen.
   python3 consent_match.py <repo root>"""
import json, os, re, sys

root = sys.argv[1]
KEYS = ['privacy.title', 'privacy.readFirst', 'privacy.stays', 'privacy.stays1', 'privacy.stays2', 'privacy.stays3',
        'privacy.sent', 'privacy.sent1', 'privacy.sent2', 'privacy.rights', 'privacy.rights1', 'privacy.rights2',
        'privacy.consent.home', 'privacy.consent.school']
# (file, heading of the Layer 1 section, catalog language)
SECTIONS = [
    ('CONSENT.md', '### Layer 1 (English)', 'en'),
    ('CONSENT.md', '### Layer 1 (हिन्दी)', 'hi'),
    ('CONSENT.md', '### Layer 1 (मराठी)', 'mr'),
    ('CONSENT.md', '### Layer 1 (ગુજરાતી)', 'gu'),
    ('CONSENT.ta.md', '### அடுக்கு 1 (தமிழ்)', 'ta'),
    ('CONSENT.ta.md', '### அடுக்கு 1 (English', 'en'),
    ('CONSENT.te.md', '### Layer 1 (తెలుగు)', 'te'),
    ('CONSENT.te.md', '### Layer 1 (English', 'en'),
    ('CONSENT.bn.md', '### স্তর 1 (বাংলা)', 'bn'),
    ('CONSENT.bn.md', '### স্তর 1 (English)', 'en'),
    ('CONSENT.kn.md', '### ಹಂತ 1 (ಕನ್ನಡ)', 'kn'),
    ('CONSENT.kn.md', '### ಹಂತ 1 (English)', 'en'),
]
STOPS = ['\n### ', '\n## ', '\nThe Marathi and Gujarati Layer 1']


def norm(s):
    return re.sub(r'\s+', ' ', s.replace('**', '')).strip()


bad = []
cats = {}
for name, head, lang in SECTIONS:
    path = f'{root}/compliance/{name}'
    if not os.path.exists(path):
        bad.append(f'{name}: file missing')
        continue
    doc = open(path, encoding='utf-8').read()
    at = doc.find(head)
    if at < 0:
        bad.append(f'{name}: no section starting "{head}"')
        continue
    start = doc.index('\n', at)
    end = len(doc)
    for s in STOPS:
        i = doc.find(s, start)
        if 0 <= i < end:
            end = i
    section = norm(doc[start:end])
    if lang not in cats:
        cats[lang] = json.load(open(f'{root}/web/www/setup/i18n/{lang}.json', encoding='utf-8'))
    cat = cats[lang]
    for k in KEYS:
        if k not in cat:
            bad.append(f'{lang}: {k} missing from web/www/setup/i18n/{lang}.json')
        elif norm(cat[k]) not in section:
            bad.append(f'{name} "{head}": {k} differs from the setup screen ({lang}): {cat[k]!r}')
for b in bad:
    print('::error::' + b)
print(f'{len(SECTIONS)} Layer 1 sections checked, {len(bad)} problems')
sys.exit(1 if bad else 0)
