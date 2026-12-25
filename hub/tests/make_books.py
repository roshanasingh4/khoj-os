"""A tiny made-up book index (our own text, not NCERT) in khoj-web's format, for CI only.
  python3 -I make_books.py <out dir>   -> <out>/index/{manifest.json,class6.json,class6.emb}"""
import json, os, sys

out = os.path.join(sys.argv[1], 'index')
os.makedirs(out, exist_ok=True)
books = {
    ('sci6', 'Science Around Us', 'Science'): [
        (1, 'Food from plants', 'Green plants make their own food from water, air and sunlight. This is called photosynthesis. '
            'The green colour of leaves comes from chlorophyll, which traps the energy of sunlight.'),
        (2, 'Light and shadows', 'Light travels in straight lines. When an opaque object blocks light, a shadow forms behind it. '
            'Light travels much faster than sound, so we see lightning before we hear thunder.'),
        (3, 'Water in our lives', 'Water evaporates from rivers and seas, rises as vapour, cools and condenses into clouds. '
            'This cycle brings rain back to the land.'),
    ],
    ('mat6', 'Number Play', 'Mathematics'): [
        (1, 'Patterns in numbers', 'A number is even if it can be split into two equal groups. Odd numbers leave one over. '
            'The sum of two odd numbers is always even.'),
        (2, 'Fractions', 'A fraction names a part of a whole. In three quarters, the whole is cut into four equal parts and three are taken.'),
    ],
    ('soc6', 'Our Earth and People', 'Social Science'): [
        (1, 'Maps', 'A map shows a place from above, drawn smaller. The scale tells how much smaller it is drawn.'),
    ],
}
chunks, shelf = [], []
for (key, title, subject), chapters in books.items():
    chs = []
    for n, ch_title, text in chapters:
        f = f'{key}{n:02d}'
        chs.append({'file': f, 'chapter': n, 'title': ch_title})
        for i, part in enumerate(text.split('. ')):
            chunks.append({'id': f'{f}-{i}', 'book': key, 'file': f, 'subject': subject, 'title': title, 'chapter': n,
                           'chapter_title': ch_title, 'page': 10 * n + i, 'pdf_page': i + 1, 'text': part.rstrip('.') + '.'})
    shelf.append({'key': key, 'title': title, 'subject': subject, 'chapters': chs})
json.dump(chunks, open(os.path.join(out, 'class6.json'), 'w'), separators=(',', ':'))
open(os.path.join(out, 'class6.emb'), 'wb').write(bytes(len(chunks) * 384))
manifest = [{'cls': 6, 'v': 'ci', 'n': len(chunks), 'books': len(shelf), 'subjects': sorted({b['subject'] for b in shelf}),
             'examples': ['why do we see lightning before thunder', 'how do plants make food'],
             'bytes': os.path.getsize(os.path.join(out, 'class6.json')) + len(chunks) * 384, 'shelf': shelf}]
json.dump(manifest, open(os.path.join(out, 'manifest.json'), 'w'), indent=1)
print(len(chunks), 'passages')
