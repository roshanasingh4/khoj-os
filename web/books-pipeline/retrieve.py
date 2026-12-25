"""Hybrid search over NCERT passages: BM25 + bge-small embeddings, fused by a weighted sum of scores
(ALPHA * BM25 / max BM25 + (1 - ALPHA) * cosine).
Mirrors www/books/search.js exactly (same stop words, tokeniser, int8 embeddings, BM25 constants and fusion)."""
import collections, math, re
import numpy as np

QUERY_PREFIX = 'Represent this sentence for searching relevant passages: '
BM25_K1, BM25_B, ALPHA = 0.9, 0.5, 0.15
STOP = set('a an the of to in on for and or is are was were be by with as at from that this it its what why how which who whom when where do does did can could should would will i me my we our you your they their he she his her them about into than then there these those also not no yes'.split())


def tokens(s):
    return [w for w in re.findall(r'[a-z0-9]+', s.lower()) if w not in STOP and len(w) > 1]


def quantize(emb):
    """int8 per vector: emb is L2-normalised float32 [n, 384]; store round(x * 127)."""
    return np.clip(np.round(emb * 127), -127, 127).astype(np.int8)


class BM25:
    def __init__(self, docs, k1=BM25_K1, b=BM25_B):
        self.k1, self.b = k1, b
        self.tf = [collections.Counter(tokens(d)) for d in docs]
        self.dl = np.array([sum(t.values()) for t in self.tf], dtype=np.float32)
        self.avg = float(self.dl.mean()) if len(docs) else 1.0
        df = collections.Counter(w for t in self.tf for w in t)
        n = len(docs)
        self.idf = {w: math.log(1 + (n - c + 0.5) / (c + 0.5)) for w, c in df.items()}
        self.post = collections.defaultdict(list)
        for i, t in enumerate(self.tf):
            for w, c in t.items():
                self.post[w].append((i, c))

    def scores(self, q):
        s = np.zeros(len(self.tf), dtype=np.float32)
        for w in set(tokens(q)):
            idf = self.idf.get(w)
            if idf is None:
                continue
            for i, c in self.post[w]:
                s[i] += idf * c * (self.k1 + 1) / (c + self.k1 * (1 - self.b + self.b * self.dl[i] / self.avg))
        return s


class ClassIndex:
    def __init__(self, chunks, emb_int8):
        self.chunks = chunks
        self.bm25 = BM25([c['title'] + ' ' + str(c.get('chapter_title') or '') + ' ' + c['text'] for c in chunks])
        self.emb = emb_int8.astype(np.float32) / 127.0

    def search(self, q, qvec, k=3, alpha=ALPHA):
        bm = self.bm25.scores(q).astype(np.float64)
        dn = (self.emb @ qvec).astype(np.float64)
        mb = float(bm.max()) if len(bm) else 0.0
        s = alpha * (bm / mb if mb > 0 else bm) + (1 - alpha) * dn
        top = np.argsort(-s, kind='stable')[:k]
        return [(self.chunks[int(i)], float(dn[i])) for i in top]


class Encoder:
    """bge-small with CLS pooling and L2 normalisation, run by onnxruntime (no PyTorch needed)."""

    def __init__(self, model_dir, onnx_file):
        import onnxruntime as ort
        from tokenizers import Tokenizer
        self.tok = Tokenizer.from_file(f'{model_dir}/tokenizer.json')
        self.tok.enable_truncation(512)
        self.tok.enable_padding(pad_id=0, pad_token='[PAD]')
        so = ort.SessionOptions()
        self.s = ort.InferenceSession(f'{model_dir}/{onnx_file}', so, providers=['CPUExecutionProvider'])
        self.inputs = {i.name for i in self.s.get_inputs()}

    def encode(self, texts, batch_size=32, prefix=''):
        out = []
        for i in range(0, len(texts), batch_size):
            enc = self.tok.encode_batch([prefix + t for t in texts[i:i + batch_size]])
            ids = np.array([e.ids for e in enc], dtype=np.int64)
            feed = {'input_ids': ids, 'attention_mask': np.array([e.attention_mask for e in enc], dtype=np.int64)}
            if 'token_type_ids' in self.inputs:
                feed['token_type_ids'] = np.zeros_like(ids)
            h = self.s.run(None, {k: v for k, v in feed.items() if k in self.inputs})[0][:, 0, :]
            out.append(h / np.linalg.norm(h, axis=1, keepdims=True))
        return np.concatenate(out).astype(np.float32) if out else np.zeros((0, 384), np.float32)
