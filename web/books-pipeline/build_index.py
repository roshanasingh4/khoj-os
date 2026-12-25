"""Embed every passage with bge-small and write the per-class browser index.
  python build_index.py <work dir> <model dir> <out dir>
Writes <out>/index/class<N>.json (passages), class<N>.emb (int8 vectors) and manifest.json."""
import collections, hashlib, json, os, sys, time
import numpy as np
from retrieve import Encoder, quantize

work, model_dir, out = sys.argv[1:4]
chunks = [json.loads(l) for l in open(os.path.join(work, 'chunks.jsonl'))]
if not chunks:
    sys.exit('no passages: did the book download fail?')
enc = Encoder(model_dir, 'onnx/model.onnx')  # full-precision model for passages; the browser uses q8 for queries
t0 = time.time()
emb = np.zeros((len(chunks), 384), np.float32)
B = 256
for i in range(0, len(chunks), B):
    emb[i:i + B] = enc.encode([c['text'] for c in chunks[i:i + B]])
    print(f'embedded {min(i + B, len(chunks))}/{len(chunks)} in {time.time() - t0:.0f} s', flush=True)
q8 = quantize(emb)
idx = os.path.join(out, 'index')
os.makedirs(idx, exist_ok=True)
by = collections.defaultdict(list)
for i, c in enumerate(chunks):
    by[c['cls']].append(i)
FIELDS = ('id', 'book', 'file', 'subject', 'title', 'chapter', 'chapter_title', 'page', 'pdf_page', 'text')
manifest = []
for cls, ids in sorted(by.items()):
    meta = [{k: chunks[i][k] for k in FIELDS} for i in ids]
    jp, ep = os.path.join(idx, f'class{cls}.json'), os.path.join(idx, f'class{cls}.emb')
    with open(jp, 'w') as f:
        json.dump(meta, f, ensure_ascii=False, separators=(',', ':'))
    q8[ids].tofile(ep)
    # The shelf: each book with its chapters in order, for browsing without searching.
    books = collections.OrderedDict()
    for i in ids:
        c = chunks[i]
        b = books.setdefault(c['book'], dict(key=c['book'], title=c['title'], subject=c['subject'], chapters={}))
        b['chapters'].setdefault(c['file'], dict(file=c['file'], chapter=c['chapter'], title=c['chapter_title']))
    shelf = []
    for b in books.values():
        chs = sorted(b['chapters'].values(), key=lambda x: (not isinstance(x['chapter'], int), str(x['chapter']).zfill(3)))
        shelf.append(dict(key=b['key'], title=b['title'], subject=b['subject'], chapters=chs))
    shelf.sort(key=lambda b: (b['subject'], b['title']))
    v = hashlib.sha1(open(jp, 'rb').read() + open(ep, 'rb').read()).hexdigest()[:10]
    manifest.append(dict(cls=cls, v=v, n=len(ids), books=len(shelf), subjects=sorted({b['subject'] for b in shelf}),
        examples=[], bytes=os.path.getsize(jp) + os.path.getsize(ep), shelf=shelf))
with open(os.path.join(idx, 'manifest.json'), 'w') as f:
    json.dump(manifest, f, ensure_ascii=False, indent=1)
for m in manifest:
    print('class', m['cls'], m['n'], 'passages', m['books'], 'books', round(m['bytes'] / 1e6, 1), 'MB')
