// Builds the search index on this computer, one chapter at a time, in a background worker:
// pdf.js reads the chapter's text, it is split into ~140-word passages (the same rules as books-pipeline/chunk.py),
// bge-small embeds each passage, and the chapter is sent to khoj-web, which merges it into the class index.
// Each finished chapter is saved, so a power cut only loses the chapter being worked on.
const DATA = new URL('/books/data/', location.href).href;   // absolute: pdf.js in a worker has no page URL to resolve against
let pdfjs = null, embed = null, stopped = false;

const NOISE = /^(Reprint\s*20\d\d[-–]\d\d|Rationalised.*|\d{4}-\d{2})$/i;
const sleep = ms => new Promise(r => setTimeout(r, ms));
const log = stage => postMessage({ type: 'log', stage });

async function tools() {
  if (!pdfjs) {
    log('loading pdf.js');
    pdfjs = await import(DATA + 'vendor/pdfjs/pdf.min.mjs');
    // Give pdf.js its own worker port. Left to itself in a worker it checks window.location, gives up on a worker and
    // runs its parser in this scope, where parts of it expect a document.
    pdfjs.GlobalWorkerOptions.workerPort = new Worker(DATA + 'vendor/pdfjs/pdf.worker.min.mjs', { type: 'module', name: 'khoj-books-pdfjs' });
  }
  if (!embed) {
    log('loading the search model');
    const { pipeline, env } = await import(DATA + 'vendor/transformers.min.js');
    env.allowRemoteModels = false;
    env.allowLocalModels = true;
    env.useBrowserCache = false;
    env.localModelPath = new URL(DATA + 'models/', location.href).href;
    env.backends.onnx.wasm.wasmPaths = new URL(DATA + 'vendor/', location.href).href;
    env.backends.onnx.wasm.numThreads = 1;   // low priority: leave the other cores to the student
    embed = await pipeline('feature-extraction', 'bge-small', { dtype: 'q8' });
  }
}

// Lines of a page from pdf.js text items (same baseline = same line).
function pageLines(items) {
  const lines = [];
  let cur = null;
  for (const it of items) {
    if (!it.str && !it.hasEOL) continue;
    const y = Math.round(it.transform[5]);
    const size = Math.hypot(it.transform[2], it.transform[3]) || it.height || 0;
    if (!cur || Math.abs(cur.y - y) > 2) { cur = { y, text: '', size: 0 }; lines.push(cur); }
    cur.text += (cur.text && !cur.text.endsWith(' ') && it.str && !it.str.startsWith(' ') ? ' ' : '') + it.str;
    cur.size = Math.max(cur.size, size);
    if (it.hasEOL) cur = null;
  }
  return lines.map(l => ({ ...l, text: l.text.replace(/\s+/g, ' ').trim() })).filter(l => l.text);
}

// Port of extract.py's clean_lines: drop running headers and noise, find the printed page number.
function cleanLines(lines) {
  const out = []; let printed = null;
  lines.forEach((l, i) => {
    const t = l.text;
    if (NOISE.test(t)) return;
    if (/^\d{1,3}$/.test(t) && printed === null && (i < 3 || i > lines.length - 4)) { printed = +t; return; }
    if (t.includes('│') || (t.includes('|') && t.includes('Class'))) return;
    out.push(t);
  });
  return { text: out.join(' ').replace(/\s+/g, ' ').trim().replace(/(\w)- (\w)/g, '$1$2'), printed };
}

// Port of extract.py's chapter_title: the largest-font lines of the first page.
function chapterTitle(lines) {
  const cand = lines.filter(l => /[A-Za-z]{2}/.test(l.text) && !NOISE.test(l.text) && !/^(chapter|unit|lesson|part)\s*[\dIVX]*\.?$/i.test(l.text));
  if (!cand.length) return null;
  const mx = Math.max(...cand.map(l => Math.round(l.size)));
  const big = [];
  for (const l of cand.filter(l => Math.round(l.size) >= mx - 1)) if (!big.includes(l.text)) big.push(l.text);
  let t = big.join(' ').replace(/^(?:Chapter|CHAPTER|Unit|UNIT)\s*\d+\s*[.:]?\s*/, '').trim();
  if (t === t.toUpperCase()) t = t.toLowerCase().replace(/\b\w/g, c => c.toUpperCase()).replace(/'S\b/g, "'s");
  return t.slice(0, 90) || null;
}

// Port of chunk.py.
function chunk(pages, chapterTitleText) {
  const TARGET = 140, MAXW = 200, out = [];
  const units = [];
  for (const p of pages) for (const s of p.text.split(/(?<=[.?!।:])\s+/)) if (s.trim()) units.push([s.trim(), p]);
  let buf = [], words = 0;
  const flush = () => {
    if (buf.length) {
      const text = buf.map(x => x[0]).join(' ');
      if (text.split(/\s+/).length >= 12) out.push({ chapter_title: chapterTitleText, page: buf[0][1].printed, pdf_page: buf[0][1].pdf_page, text });
    }
    buf = []; words = 0;
  };
  for (const [s, p] of units) {
    const w = s.split(/\s+/).length;
    if (w > MAXW) {
      const toks = s.split(/\s+/);
      for (let i = 0; i < toks.length; i += TARGET) { flush(); buf = [[toks.slice(i, i + TARGET).join(' '), p]]; words = TARGET; }
      continue;
    }
    if (words + w > TARGET && words > 60) flush();
    buf.push([s, p]); words += w;
  }
  flush();
  return out;
}

function toBase64(bytes) {
  let s = '';
  for (let i = 0; i < bytes.length; i += 0x8000) s += String.fromCharCode.apply(null, bytes.subarray(i, i + 0x8000));
  return btoa(s);
}

async function indexOne(f) {
  // The bytes, not a URL: pdf.js resolves URLs against window.location, which a worker doesn't have.
  const res = await fetch(`${DATA}pdf/${f.name}`);
  if (!res.ok) throw new Error(`read ${f.name}: ${res.status}`);
  const doc = await pdfjs.getDocument({ data: new Uint8Array(await res.arrayBuffer()), isEvalSupported: false, disableFontFace: true,
    // Set, so pdf.js doesn't look at document.baseURI to decide (a worker has no document); the URLs are absolute.
    useWorkerFetch: true,
    cMapUrl: DATA + 'vendor/pdfjs/cmaps/', cMapPacked: true, standardFontDataUrl: DATA + 'vendor/pdfjs/standard_fonts/' }).promise;
  log(`reading ${f.name} (${doc.numPages} pages)`);
  const pages = []; let title = null;
  try {
    for (let i = 1; i <= doc.numPages; i++) {
      const page = await doc.getPage(i);
      const lines = pageLines((await page.getTextContent()).items);
      if (i === 1) title = chapterTitle(lines);
      const { text, printed } = cleanLines(lines);
      page.cleanup();
      if (text.includes('GIGW') || text.includes('मुख्य सामग्री') || text.length < 40) continue;   // website pages, empty pages
      pages.push({ text, printed, pdf_page: i });
    }
  } finally { doc.destroy(); }
  const chunks = chunk(pages, title);
  log(`embedding ${chunks.length} passages of ${f.name}`);
  const emb = new Int8Array(chunks.length * 384);
  for (let i = 0; i < chunks.length; i++) {
    if (stopped) throw new Error('stopped');
    const v = (await embed(chunks[i].text, { pooling: 'cls', normalize: true })).data;
    for (let k = 0; k < 384; k++) emb[i * 384 + k] = Math.max(-127, Math.min(127, Math.round(v[k] * 127)));
    if (i % 4 === 3) await sleep(20);   // stay gentle on old computers
  }
  if (!chunks.length) chunks.push({ chapter_title: title, page: null, pdf_page: 1, text: f.title + (title ? ': ' + title : '') });
  // A chapter with no readable text keeps one placeholder passage (its title), so it isn't tried again and again.
  const vec = emb.length === chunks.length * 384 ? new Uint8Array(emb.buffer) : new Uint8Array(chunks.length * 384);
  const body = { name: f.name, chunks, emb: toBase64(vec) };
  const saved = await fetch('/api/books/indexed', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body) });
  if (!saved.ok) throw new Error(`save ${f.name}: ${saved.status}`);
}

async function run() {
  let done = 0;
  for (;;) {
    if (stopped) return;
    const pending = await (await fetch('/api/books/pending', { cache: 'no-store' })).json();
    if (!pending.length) { postMessage({ type: 'idle', done }); return; }
    postMessage({ type: 'progress', done, left: pending.length, file: pending[0] });
    await tools();
    try { await indexOne(pending[0]); }
    catch (e) {
      postMessage({ type: 'error', file: pending[0], message: String(e?.message || e) + (e?.stack ? ' | ' + e.stack.split('\n').slice(0, 3).join(' | ') : '') });
      if (stopped) return;
      // Skip this chapter for now; try the rest, then this one again next time.
      await sleep(5000);
      return;
    }
    done++;
    postMessage({ type: 'chapter', done, file: pending[0], cls: pending[0].cls });
    await sleep(200);
  }
}

onmessage = e => {
  if (e.data === 'stop') { stopped = true; return; }
  if (e.data === 'start') run().catch(err => postMessage({ type: 'error', message: String(err?.message || err) }));
};
