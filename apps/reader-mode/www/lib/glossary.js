// Hindi-English glossary lookups. Data: Wiktionary via Kaikki.org (CC BY-SA 4.0 and GFDL), built by
// tools/glossary/build.py into small shards that are fetched on the first tap of a word starting with that letter.

const DEV = /[\u0900-\u097F]/;

// Common Hindi endings, tried when a word is not in the glossary as written (किताबें -> किताब, लड़कियों -> लड़की).
const HI_ENDINGS = [
  ['ियाँ', 'ी'], ['ियां', 'ी'], ['ियों', 'ी'], ['ाओं', 'ा'], ['ाएँ', 'ा'], ['ाएं', 'ा'], ['ुओं', 'ु'], ['ूओं', 'ू'],
  ['ों', ''], ['ों', 'ा'], ['ें', ''], ['ें', 'ा'], ['ीं', 'ी'], ['ाँ', 'ा'], ['े', 'ा'], ['ी', 'ा'], ['ो', 'ा'],
  ['ता', 'ना'], ['ती', 'ना'], ['ते', 'ना'], ['कर', 'ना'], ['ने', 'ना'], ['या', 'ना'], ['ा', 'ना'],
];

export class Glossary {
  constructor(base = new URL('../glossary/', import.meta.url)) {
    this.base = String(base);
    this.cache = new Map();
    this.meta = null;
  }

  async loadMeta() {
    if (this.meta !== null) return this.meta;
    try {
      const r = await fetch(this.base + 'meta.json');
      this.meta = r.ok ? await r.json() : false;
    } catch { this.meta = false; }
    return this.meta;
  }

  async shard(dir, key) {
    const id = `${dir}/${key}`;
    if (!this.cache.has(id)) {
      this.cache.set(id, fetch(`${this.base}${dir}/${key}.json`).then(r => (r.ok ? r.json() : { w: {}, f: {} })).catch(() => ({ w: {}, f: {} })));
    }
    return this.cache.get(id);
  }

  /**
   * Look a word up. Resolves null when nothing is found, else
   * { from: 'hi'|'en', query, word, entries: [{ pos, roman, glosses }] }   (Hindi word: English meanings)
   * { from: 'en', query, word, targets: [{ word, roman }] }               (English word: Hindi words)
   */
  async lookup(raw) {
    const q = String(raw || '').normalize('NFC').replace(/^[^\p{L}\p{M}]+|[^\p{L}\p{M}]+$/gu, '');
    if (!q) return null;
    if (DEV.test(q)) return this.lookupHi(q);
    return this.lookupEn(q.toLowerCase());
  }

  async lookupHi(q) {
    const tries = [q, q.replace(/\u093C/g, '')];
    for (const [end, rep] of HI_ENDINGS) if (q.endsWith(end) && q.length > end.length + 1) tries.push(q.slice(0, -end.length) + rep);
    for (const w of tries) {
      const s = await this.shard('hi', w.codePointAt(0).toString(16).padStart(4, '0'));
      const lemma = s.w?.[w] ? w : s.f?.[w];
      if (!lemma) continue;
      const s2 = lemma === w ? s : await this.shard('hi', lemma.codePointAt(0).toString(16).padStart(4, '0'));
      const e = s2.w?.[lemma];
      if (e) return { from: 'hi', query: q, word: lemma, entries: e.map(([pos, roman, glosses]) => ({ pos, roman, glosses })) };
    }
    return null;
  }

  async lookupEn(q) {
    const tries = [q];
    if (q.endsWith('ies')) tries.push(q.slice(0, -3) + 'y');
    if (q.endsWith('es')) tries.push(q.slice(0, -2));
    if (q.endsWith('s')) tries.push(q.slice(0, -1));
    if (q.endsWith('ing')) tries.push(q.slice(0, -3), q.slice(0, -3) + 'e');
    if (q.endsWith('ed')) tries.push(q.slice(0, -2), q.slice(0, -1));
    if (q.endsWith("'s")) tries.push(q.slice(0, -2));
    for (const w of tries) {
      const c = w[0] >= 'a' && w[0] <= 'z' ? w[0] : '_';
      const s = await this.shard('en', c);
      const t = s.w?.[w];
      if (t?.length) return { from: 'en', query: q, word: w, targets: t.map(([word, roman]) => ({ word, roman })) };
    }
    return null;
  }
}
