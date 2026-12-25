"""Checks that compliance/CONSENT.md Layer 1 (English and Hindi) is the setup screen's consent text, word for word.
   python3 consent_match.py <repo root>"""
import json, re, sys

root = sys.argv[1]
doc = open(f'{root}/compliance/CONSENT.md', encoding='utf-8').read()
KEYS = ['privacy.title', 'privacy.readFirst', 'privacy.stays', 'privacy.stays1', 'privacy.stays2', 'privacy.stays3',
        'privacy.sent', 'privacy.sent1', 'privacy.sent2', 'privacy.rights', 'privacy.rights1', 'privacy.rights2',
        'privacy.consent.home', 'privacy.consent.school']
bad = []
for lang, head in (('en', '### Layer 1 (English)'), ('hi', '### Layer 1 (हिन्दी)')):
    start = doc.index(head) + len(head)
    end = doc.index('\n### ', start) if '\n### ' in doc[start:] else len(doc)
    nxt = doc.find('\nThe Marathi and Gujarati Layer 1', start)
    if 0 <= nxt < end:
        end = nxt
    section = re.sub(r'\s+', ' ', doc[start:end].replace('**', ''))
    cat = json.load(open(f'{root}/web/www/setup/i18n/{lang}.json', encoding='utf-8'))
    for k in KEYS:
        if k not in cat:
            bad.append(f'{lang}: {k} missing from the catalog')
        elif re.sub(r'\s+', ' ', cat[k]) not in section:
            bad.append(f'{lang}: {k} differs from CONSENT.md Layer 1: {cat[k]!r}')
for b in bad:
    print('::error::' + b)
sys.exit(1 if bad else 0)
