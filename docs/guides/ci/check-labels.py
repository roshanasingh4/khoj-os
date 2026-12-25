#!/usr/bin/env python3
# Every [[button]] in the guides should be a string some screen really shows: every component's i18n catalogs, plus
# the dashboard templates and the web code's string tables. A label that no
# screen has any more is a warning: the screen's words changed, so requote the guide. Run from the repo root.
import glob
import os
import re
import sys

SOURCES = [
    # Every component's catalogs (safety/www/i18n, hub/www/teacher/i18n, core-apps/settings/i18n, ...), not only code.
    '**/i18n/*.json', '**/i18n/*.po',
    'dashboard/i18n/*.json', 'dashboard/internal/web/templates/*.html', 'web/www/**/*.js', 'web/www/**/i18n/*.json',
    'web/www/**/*.html', 'installer/**/*.js', 'installer/**/*.json', 'profiles/www/**/*.json', 'safety/www/**/*.js',
    'apps/**/i18n/*.json', 'apps/**/www/**/*.js', 'classroom/www/**/*.js', 'classroom/www/**/*.json',
    'hub/www/**/*.js', 'hub/www/**/*.json', 'beta/www/**/*.js', 'beta/www/**/*.json', 'desktop/shell/i18n/*.json',
]
values = set()
for pat in SOURCES:
    for f in glob.glob(pat, recursive=True):
        if not os.path.isfile(f) or 'node_modules' in f or '/testdata/' in f:
            continue
        text = open(f, encoding='utf-8', errors='ignore').read()
        for m in re.findall(r'"((?:[^"\\\n]|\\.)*)"|\'((?:[^\'\\\n]|\\.)*)\'|>([^<>{}\n]+)<', text):
            v = (m[0] or m[1] or m[2]).replace("\\'", "'").replace('\\"', '"').strip()
            if v:
                values.add(v)
                # Templates such as "+{0} min" match the label with the number in it.
                values.add(re.sub(r'\{[^}]*\}', '#', v))

stale = 0
for f in sorted(glob.glob('docs/guides/*/*.md')):
    for n, line in enumerate(open(f, encoding='utf-8'), 1):
        for label in re.findall(r'\[\[([^\]]+)\]\]', line):
            alts = {label, label.replace("'", '\u2019'), label.replace('\u2019', "'"), re.sub(r'\d+', '#', label)}
            if not alts & values:
                stale += 1
                print(f'::warning file={f},line={n}::[[{label}]] is not on any screen now: requote it from the screen')
print(f'{stale} button labels not found on a screen')
sys.exit(0)
