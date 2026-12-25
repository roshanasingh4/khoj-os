// Hybrid passage search: BM25 + int8 bge-small embeddings, fused by a weighted sum of scores
// (ALPHA * BM25 / max BM25 + (1 - ALPHA) * cosine).
// Must stay identical to books-pipeline/retrieve.py (same stop words, tokeniser, BM25 constants and fusion).

export const QUERY_PREFIX = 'Represent this sentence for searching relevant passages: ';
const BM25_K1 = 0.9, BM25_B = 0.5, ALPHA = 0.15; // = retrieve.py
const STOP = new Set(('a an the of to in on for and or is are was were be by with as at from that this it its what why how ' +
  'which who whom when where do does did can could should would will i me my we our you your they their he she his her ' +
  'them about into than then there these those also not no yes').split(' '));

export function tokens(s) {
  return (s.toLowerCase().match(/[a-z0-9]+/g) || []).filter(w => !STOP.has(w) && w.length > 1);
}

const f = Math.fround;
const DEQ = Float64Array.from({ length: 256 }, (_, j) => f((j - 128) / 127));

export class ClassIndex {
  constructor(chunks, embInt8, dim = 384) {
    this.chunks = chunks;
    this.dim = dim;
    this.emb = embInt8; // Int8Array, chunks.length * dim
    const k1 = BM25_K1, b = BM25_B;
    this.k1 = k1; this.b = b;
    this.post = new Map();
    this.dl = new Float32Array(chunks.length);
    const df = new Map();
    chunks.forEach((c, i) => {
      const tf = new Map();
      for (const w of tokens(`${c.title} ${c.chapter_title || ''} ${c.text}`)) tf.set(w, (tf.get(w) || 0) + 1);
      let n = 0;
      for (const [w, cnt] of tf) {
        n += cnt;
        df.set(w, (df.get(w) || 0) + 1);
        if (!this.post.has(w)) this.post.set(w, []);
        this.post.get(w).push(i, cnt);
      }
      this.dl[i] = n;
    });
    const N = chunks.length;
    // numpy: float(dl.mean()) with dl float32 -> the mean is rounded to float32 (sum is an exact integer)
    this.avg = N ? Math.fround(this.dl.reduce((a, x) => a + x, 0) / N) : 1;
    this.idf = new Map();
    for (const [w, n] of df) this.idf.set(w, Math.log(1 + (N - n + 0.5) / (n + 0.5)));
  }

  bm25(q) {
    const s = new Float32Array(this.chunks.length);
    for (const w of new Set(tokens(q))) {
      const idf = this.idf.get(w);
      if (idf === undefined) continue;
      const p = this.post.get(w);
      for (let j = 0; j < p.length; j += 2) {
        const i = p[j], c = p[j + 1];
        // Reproduce numpy 2 (NEP 50) float32 arithmetic of retrieve.py step by step: dl[i] is np.float32, so
        // every op touching it runs in float32 with the Python floats (k1, b, avg, the numerator) cast to float32.
        const t = f(f(this.k1) * f(f(1 - this.b) + f(f(f(this.b) * this.dl[i]) / f(this.avg))));
        s[i] += f(f(idf * c * (this.k1 + 1)) / f(c + t)); // Float32Array store rounds the sum like np float32 +=
      }
    }
    return s;
  }

  dense(qvec) {
    // Python: emb.astype(float32) / 127.0 (each entry rounded to float32), then a float32 matmul.
    // Use the same float32 entries (256-entry table, no extra memory), sum in double and round once:
    // the correctly-rounded dot product, within 1 ulp of numpy's BLAS result.
    const n = this.chunks.length, d = this.dim, s = new Float32Array(n), e = this.emb, L = DEQ;
    for (let i = 0; i < n; i++) {
      let acc = 0; const o = i * d;
      for (let k = 0; k < d; k++) acc += L[e[o + k] + 128] * qvec[k];
      s[i] = acc;
    }
    return s;
  }

  search(q, qvec, k = 3, subject = null, alpha = ALPHA) {
    const bm = this.bm25(q), dn = this.dense(qvec);
    let allowed = [...this.chunks.keys()];
    if (subject) allowed = allowed.filter(i => this.chunks[i].subject === subject);
    if (!allowed.length || k <= 0) return [];
    // Python: float64 score fusion, then numpy argsort(-s, kind='stable'): ties keep the lower position
    let mb = 0;
    for (const i of allowed) if (bm[i] > mb) mb = bm[i];
    // How close the best page is in meaning: the app refuses when nothing is close (see NO_MATCH in books.js).
    this.bestCos = -1;
    for (const i of allowed) if (dn[i] > this.bestCos) this.bestCos = dn[i];
    const top = []; // [score, chunk index], best first, at most k
    for (const i of allowed) {
      const s = alpha * (mb > 0 ? bm[i] / mb : bm[i]) + (1 - alpha) * dn[i];
      if (top.length === k && !(s > top[k - 1][0])) continue;
      let j = top.length;
      while (j > 0 && s > top[j - 1][0]) j--;
      top.splice(j, 0, [s, i]);
      if (top.length > k) top.pop();
    }
    return top.map(x => this.chunks[x[1]]);
  }
}
