"""Split pages into ~140-word passages that stay within one chapter, each tagged with the page it starts on.
  python chunk.py <work dir>      (reads pages.jsonl, writes chunks.jsonl)"""
import collections, json, os, re, sys

work = sys.argv[1]
pages = [json.loads(l) for l in open(os.path.join(work, 'pages.jsonl'))]
by_ch = collections.OrderedDict()
for p in pages:
    by_ch.setdefault((p['book'], p['file']), []).append(p)
TARGET, MAXW = 140, 200
chunks = []


def flush(buf):
    if buf:
        text = ' '.join(s for s, _ in buf)
        if len(text.split()) >= 12:
            p0 = buf[0][1]
            chunks.append(dict(id=len(chunks), book=p0['book'], file=p0['file'], cls=p0['cls'], subject=p0['subject'],
                title=p0['title'], chapter=p0['chapter'], chapter_title=p0['chapter_title'], page=p0['page'],
                pdf_page=p0['pdf_page'], text=text))


for _, ps in by_ch.items():
    units = []
    for p in ps:
        for s in re.split(r'(?<=[.?!।:])\s+', p['text']):
            if s.strip():
                units.append((s.strip(), p))
    buf, words = [], 0
    for s, p in units:
        w = len(s.split())
        if w > MAXW:  # very long run-on (tables etc.): hard split
            toks = s.split()
            for i in range(0, len(toks), TARGET):
                flush(buf)
                buf, words = [(' '.join(toks[i:i + TARGET]), p)], TARGET
            continue
        if words + w > TARGET and words > 60:
            flush(buf)
            buf, words = [], 0
        buf.append((s, p))
        words += w
    flush(buf)
with open(os.path.join(work, 'chunks.jsonl'), 'w') as f:
    for c in chunks:
        f.write(json.dumps(c, ensure_ascii=False) + '\n')
print(len(chunks), 'passages;', sorted(collections.Counter(c['cls'] for c in chunks).items()))
