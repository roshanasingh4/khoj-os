"""Sanity check of the built index: run each class's example searches with the browser's q8 query model and print
the best page. Fails if a class has no passages or most examples find nothing close.
  python check_index.py <out dir> [--any]     (--any: one close example per class is enough, for partial test sets)"""
import json, os, sys
import numpy as np
from retrieve import QUERY_PREFIX, ClassIndex, Encoder

out = sys.argv[1]
need_any = '--any' in sys.argv[2:]
idx = os.path.join(out, 'index')
enc = Encoder(os.path.join(out, 'models', 'bge-small'), 'onnx/model_quantized.onnx')
bad = 0
for m in json.load(open(os.path.join(idx, 'manifest.json'))):
    chunks = json.load(open(os.path.join(idx, f"class{m['cls']}.json")))
    emb = np.fromfile(os.path.join(idx, f"class{m['cls']}.emb"), dtype=np.int8).reshape(len(chunks), 384)
    assert len(chunks) == m['n'] > 0, m['cls']
    ci = ClassIndex(chunks, emb)
    close = 0
    for q in m['examples']:
        (c, cos), *_ = ci.search(q, enc.encode([q], prefix=QUERY_PREFIX)[0])
        close += cos >= 0.62
        print(f"class {m['cls']}: {q!r} -> {c['title']} ch {c['chapter']} p {c['page']} (cos {cos:.2f})")
    if m['examples'] and (close < 1 if need_any else close < len(m['examples']) / 2):
        print(f"class {m['cls']}: only {close} of {len(m['examples'])} examples found a close page")
        bad += 1
sys.exit(1 if bad else 0)
