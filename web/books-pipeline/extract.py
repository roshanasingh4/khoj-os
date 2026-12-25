"""Extract the text of every page of the downloaded NCERT chapter PDFs.
  python extract.py <catalog.json> <work dir>
Reads <work>/pdf/<book>/*.pdf, writes <work>/pages.jsonl. Each record: book, file, cls, subject, title, chapter,
chapter_title, pdf_page, page (printed page number, if found), text."""
import json, os, re, sys
import pymupdf

catalog, work = sys.argv[1], sys.argv[2]
cat = {b['key']: b for b in json.load(open(catalog))}
NOISE = re.compile(r'^(Reprint\s*20\d\d[-–]\d\d|Rationalised.*|\d{4}-\d{2})$', re.I)


def clean_lines(text):
    lines = [l.strip() for l in text.split('\n')]
    out, printed = [], None
    for i, l in enumerate(lines):
        if not l or NOISE.match(l):
            continue
        if re.fullmatch(r'\d{1,3}', l) and printed is None and (i < 3 or i > len(lines) - 4):
            printed = int(l)
            continue
        if '│' in l or '|' in l and 'Class' in l:  # running header "Santoor │ Class 3"
            continue
        out.append(l)
    return out, printed


def chapter_title(page):
    """The largest-font lines on the chapter's first page, ignoring 'Chapter 3' labels, drop caps joined back to
    their word, shadow text de-duplicated, ALL-CAPS turned into Title Case."""
    lines = []
    for blk in page.get_text('dict')['blocks']:
        for l in blk.get('lines', []):
            spans = [sp for sp in l['spans'] if sp['text'].strip()]
            if not spans:
                continue
            t = spans[0]['text']
            for prev, sp in zip(spans, spans[1:]):
                gap = sp['bbox'][0] - prev['bbox'][2]
                t += (' ' if gap > 0.15 * sp['size'] and not t.endswith(' ') and not sp['text'].startswith(' ') else '') + sp['text']
            t = re.sub(r'\s+', ' ', t).strip()
            if not re.search(r'[A-Za-z]{2}', t) or NOISE.match(t):
                continue
            if re.fullmatch(r'(?i)(chapter|unit|lesson|part)\s*[\dIVX]*\.?', t):
                continue
            lines.append((max(round(sp['size']) for sp in spans), l['bbox'][1], t))
    if not lines:
        return None
    mx = max(x[0] for x in lines)
    big = sorted([x for x in lines if x[0] >= mx - 1], key=lambda x: x[1])
    out = []
    for _, _, t in big:
        if t not in out:
            out.append(t)
    t = ' '.join(out)
    w = t.split()
    h = len(w) // 2
    if len(w) >= 2 and len(w) % 2 == 0 and w[:h] == w[h:]:
        t = ' '.join(w[:h])
    t = re.sub(r'\b(\w+(?: \w+)*) - \1\b', r'\1', t)  # "Hundreds - Hundreds"
    t = re.sub(r'^(?:Chapter|CHAPTER|Unit|UNIT)\s*\d+\s*[.:]?\s*', '', t).strip()
    if t.isupper():
        t = t.title().replace("'S", "'s")
    return t[:90] or None


stats, skipped = {}, []
with open(os.path.join(work, 'pages.jsonl'), 'w') as out:
    for key in sorted(os.listdir(os.path.join(work, 'pdf'))):
        b = cat.get(key)
        d = os.path.join(work, 'pdf', key)
        if not b or not os.path.isdir(d):
            continue
        names = sorted(n for n in os.listdir(d) if n.lower().endswith('.pdf') and n.startswith(key))
        chapters = [n for n in names if n[len(key):-4].isdigit()]
        if len(chapters) < 0.5 * max(b['chapters'], 1):
            skipped.append((key, len(chapters), b['chapters']))  # withdrawn book, only scraps online
            continue
        npages = nempty = 0
        for n in names:
            stem = n[:-4]
            suffix = stem[len(key):].rstrip('.')
            if suffix.lower() == 'ps':
                continue  # prelims and contents
            if not re.fullmatch(r'[0-9a-z]{1,3}', suffix):
                continue
            ch = int(suffix) if suffix.isdigit() else suffix  # appendices like 'a1'
            try:
                doc = pymupdf.open(os.path.join(d, n))
            except Exception as e:
                print('bad pdf', n, e)
                continue
            ctitle = None
            for pi in range(doc.page_count):
                lines, printed = clean_lines(doc[pi].get_text())
                text = re.sub(r'\s+', ' ', ' '.join(lines)).strip()
                if 'GIGW' in text or 'मुख्य सामग्री' in text:  # NCERT website pages, not book text
                    nempty += 1
                    continue
                text = re.sub(r'(\w)- (\w)', r'\1\2', text)  # undo hyphenated line breaks
                if pi == 0:
                    ctitle = chapter_title(doc[0])
                npages += 1
                if len(text) < 40:
                    nempty += 1
                    continue
                out.write(json.dumps(dict(book=key, file=stem, cls=b['cls'], subject=b['subject'], title=b['title'],
                    chapter=ch, chapter_title=ctitle, pdf_page=pi + 1, page=printed, text=text), ensure_ascii=False) + '\n')
        stats[key] = (npages, nempty)
        print(key, b['title'], 'pages', npages, 'empty', nempty, flush=True)
print('skipped incomplete books:', skipped)
json.dump(stats, open(os.path.join(work, 'extract_stats.json'), 'w'), indent=1)
