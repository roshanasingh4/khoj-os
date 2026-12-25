#!/usr/bin/env python3
"""Compares freshly built brand files with the committed ones (CI only, from build-all.sh).

Text files must match exactly and PNG and JPEG files pixel for pixel (within 2 levels, so a newer rsvg does not count
as a change). Ogg files are compared by length only, because the Ogg stream serial number is random. Prints the
files that differ; with --strict it fails, otherwise it writes a GitHub warning so the new files can be committed.
"""
import os
import sys

from PIL import Image, ImageChops

old, new = sys.argv[1], sys.argv[2]
strict = '--strict' in sys.argv
SKIP = {'tools', 'ci', 'src', 'README.md', 'install-into-rootfs.sh'}
changed, added = [], []
for root, dirs, files in os.walk(new):
    rel_root = os.path.relpath(root, new)
    if rel_root.split(os.sep)[0] in SKIP:
        continue
    for f in files:
        rel = os.path.normpath(os.path.join(rel_root, f))
        a, b = os.path.join(old, rel), os.path.join(new, rel)
        if rel.split(os.sep)[0] in SKIP:
            continue
        if not os.path.exists(a):
            added.append(rel)
            continue
        if f.endswith(('.png', '.jpg')):
            ia, ib = Image.open(a).convert('RGBA'), Image.open(b).convert('RGBA')
            if ia.size != ib.size:
                changed.append(rel)
                continue
            lo, hi = zip(*ImageChops.difference(ia, ib).getextrema())
            if max(hi) > 2:
                changed.append(rel)
        elif f.endswith('.oga'):
            if abs(os.path.getsize(a) - os.path.getsize(b)) > os.path.getsize(a) * 0.1:
                changed.append(rel)
        else:
            with open(a, 'rb') as x, open(b, 'rb') as y:
                if x.read() != y.read():
                    changed.append(rel)
for kind, items in (('changed', changed), ('new', added)):
    for rel in sorted(items):
        print(f'{kind}: branding/{rel}')
if changed or added:
    msg = f'{len(changed)} changed and {len(added)} new generated brand files: commit the branding-assets artifact'
    print(f'::warning::{msg}')
    sys.exit(1 if strict else 0)
print('generated brand files match the committed ones')
