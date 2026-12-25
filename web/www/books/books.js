// Offline NCERT books: pick a class, browse the shelf, search (BM25 + bge-small in the browser), read a page.
// Data is served by khoj-web under /books/data/ (built in CI by web/ci-prebuild.sh).
import { ClassIndex, QUERY_PREFIX, tokens } from './search.js';
import { mountGetBooks, onIndex } from './getbooks.js';
import { t, addStrings, onLang, esc, icon, getLang, applyI18n } from '/shared/khoj-os.js';

const DATA = '/books/data/';
const NO_MATCH = 0.62;   // best page cosine below this: say the books don't seem to cover it
const RESULTS = 5;

addStrings({
  en: {
    'books.title': 'Books', 'books.sub': 'Your NCERT textbooks, on this computer.',
    'books.english': 'The books are in English for now, so type your search in English.',
    'books.class': 'Your class', 'books.class.n': 'Class {n}', 'books.subject': 'Subject', 'books.all': 'All subjects',
    'books.search': 'Search your books', 'books.search.ph': 'For example: what is friction', 'books.go': 'Search',
    'books.try': 'Try:', 'books.shelf': 'Your books', 'books.chapters': 'Chapters', 'books.chapter': 'Chapter {n}',
    'books.appendix': 'Appendix', 'books.back.shelf': 'All books', 'books.pick': 'Pick your class to see your books.',
    'books.opening': 'Opening your Class {n} books…', 'books.ready': 'Class {n}: {b} books.',
    'books.nodata': 'The books are not installed on this computer yet.',
    'books.failed': 'Couldn\'t open the Class {n} books. Pick the class again.',
    'books.helper': 'Getting search ready (only the first time)…', 'books.looking': 'Looking through your books…',
    'books.results': 'Pages that match "{q}"', 'books.nothing': 'Nothing found. Try other words, or choose All subjects.',
    'books.far': 'These pages are the closest, but your books may not cover this. Check the class, or ask your teacher.',
    'books.type': 'Type what you want to find, then press Search.',
    'books.open': 'Open page {p}', 'books.openpdf': 'Open this page', 'books.where': '{book} ({subject}), {chapter}',
    'books.page': 'page {p}', 'books.wordsonly': 'Searching by words only on this computer.',
    'reader.back': 'Back', 'reader.prev': 'Previous page', 'reader.next': 'Next page', 'reader.page': 'Page {p} of {n}',
    'reader.loading': 'Opening the page…', 'reader.failed': 'Couldn\'t open this book page.',
    'reader.zoomin': 'Bigger', 'reader.zoomout': 'Smaller',
  },
  hi: {
    'books.title': 'किताबें', 'books.sub': 'आपकी NCERT किताबें, इसी कंप्यूटर पर।',
    'books.english': 'किताबें अभी अंग्रेज़ी में हैं, इसलिए खोज अंग्रेज़ी में लिखें।',
    'books.class': 'आपकी कक्षा', 'books.class.n': 'कक्षा {n}', 'books.subject': 'विषय', 'books.all': 'सभी विषय',
    'books.search': 'अपनी किताबों में खोजें', 'books.search.ph': 'जैसे: what is friction', 'books.go': 'खोजें',
    'books.try': 'आज़माएँ:', 'books.shelf': 'आपकी किताबें', 'books.chapters': 'अध्याय', 'books.chapter': 'अध्याय {n}',
    'books.appendix': 'परिशिष्ट', 'books.back.shelf': 'सभी किताबें', 'books.pick': 'अपनी किताबें देखने के लिए कक्षा चुनें।',
    'books.opening': 'कक्षा {n} की किताबें खुल रही हैं…', 'books.ready': 'कक्षा {n}: {b} किताबें।',
    'books.nodata': 'किताबें अभी इस कंप्यूटर पर नहीं हैं।',
    'books.failed': 'कक्षा {n} की किताबें नहीं खुल पाईं। कक्षा फिर से चुनें।',
    'books.helper': 'खोज तैयार हो रही है (सिर्फ़ पहली बार)…', 'books.looking': 'आपकी किताबों में ढूँढ रहे हैं…',
    'books.results': '"{q}" से मिलते पेज', 'books.nothing': 'कुछ नहीं मिला। दूसरे शब्दों में लिखें, या "सभी विषय" चुनें।',
    'books.far': 'ये सबसे पास के पेज हैं, पर शायद यह आपकी किताबों में नहीं है। कक्षा जाँचें, या शिक्षक से पूछें।',
    'books.type': 'जो ढूँढना है वह लिखें, फिर "खोजें" दबाएँ।',
    'books.open': 'पेज {p} खोलें', 'books.openpdf': 'यह पेज खोलें', 'books.where': '{book} ({subject}), {chapter}',
    'books.page': 'पेज {p}', 'books.wordsonly': 'इस कंप्यूटर पर सिर्फ़ शब्दों से खोज हो रही है।',
    'reader.back': 'वापस', 'reader.prev': 'पिछला पेज', 'reader.next': 'अगला पेज', 'reader.page': 'पेज {p} / {n}',
    'reader.loading': 'पेज खुल रहा है…', 'reader.failed': 'यह पेज नहीं खुल पाया।',
    'reader.zoomin': 'बड़ा करें', 'reader.zoomout': 'छोटा करें',
  },
});

// Subject names in Hindi (the books stay English medium).
const SUBJECT_HI = {
  'Mathematics': 'गणित', 'Science': 'विज्ञान', 'English': 'अंग्रेज़ी', 'Social Science': 'सामाजिक विज्ञान', 'Arts': 'कला',
  'Physical Education and Well Being': 'शारीरिक शिक्षा और कल्याण', 'Vocational Education': 'व्यावसायिक शिक्षा',
  'The World Around Us': 'हमारे आस-पास की दुनिया', 'Environmental Studies': 'पर्यावरण अध्ययन', 'History': 'इतिहास',
  'Geography': 'भूगोल', 'Political Science': 'राजनीति विज्ञान', 'Economics': 'अर्थशास्त्र', 'Physics': 'भौतिकी',
  'Chemistry': 'रसायन विज्ञान', 'Biology': 'जीव विज्ञान', 'Accountancy': 'लेखाशास्त्र', 'Business Studies': 'व्यवसाय अध्ययन',
  'Sociology': 'समाजशास्त्र', 'Psychology': 'मनोविज्ञान', 'Computer Science': 'कंप्यूटर विज्ञान', 'Home Science': 'गृह विज्ञान',
  'Health and Physical Education': 'स्वास्थ्य और शारीरिक शिक्षा', 'Fine Art': 'ललित कला', 'Informatics Practices': 'सूचना विज्ञान',
};
const subjectName = s => (getLang() === 'hi' && SUBJECT_HI[s]) || s;
const chapterName = c => Number.isInteger(c.chapter) ? t('books.chapter', { n: c.chapter }) + (c.title || c.chapter_title ? `: ${c.title || c.chapter_title}` : '') : t('books.appendix');

let ui = null;
const S = { getBooks: false, manifest: null, cls: null, index: null, subject: '', book: null, embedder: null, embedFailed: false,
  busy: false, query: '', results: null, far: false, status: '', loading: null };

export function init({ books, reader, navigate }) {
  ui = { root: books, readerRoot: reader, navigate };
  books.innerHTML = `<div class="bk">
    <header class="bk-head">
      <div><h1 class="k-h1" id="books-title" tabindex="-1" data-i18n="books.title"></h1>
      <p class="bk-sub"><span data-i18n="books.sub"></span> <span data-i18n="books.english"></span></p></div>
      <div class="bk-head-end">
        <div class="bk-class" id="bk-class"><span class="k-field-label" id="bk-class-label" data-i18n="books.class"></span>
          <div class="k-seg" role="radiogroup" aria-labelledby="bk-class-label" id="bk-classes"></div></div>
        <button type="button" class="k-btn" id="bk-get">${icon('books')}<span data-i18n="get.more"></span></button>
      </div>
    </header>
    <form class="bk-search" id="bk-form" role="search" autocomplete="off">
      <label for="bk-q" class="k-visually-hidden" data-i18n="books.search"></label>
      <span class="bk-search-field">${icon('search')}
        <input id="bk-q" class="k-input" type="search" maxlength="200" enterkeyhint="search" spellcheck="false" lang="en" data-i18n-attr="placeholder:books.search.ph"></span>
      <button class="k-btn k-btn--primary" id="bk-go" data-i18n="books.go"></button>
    </form>
    <div class="bk-subjects" id="bk-subjects" role="group" data-i18n-attr="aria-label:books.subject"></div>
    <div class="bk-status" id="bk-status" role="status"></div>
    <div id="bk-main"></div>
  </div>`;
  ui.$ = id => books.querySelector('#' + id);
  ui.$('bk-form').addEventListener('submit', e => { e.preventDefault(); search(ui.$('bk-q').value); });
  // The search model (100-300 MB of memory) loads only when the student starts to search.
  ui.$('bk-q').addEventListener('focus', () => { if (S.index && !S.embedder && !S.embedFailed) getEmbedder().catch(() => {}); });
  ui.$('bk-classes').addEventListener('keydown', classKeys);
  ui.$('bk-get').addEventListener('click', () => { S.getBooks = !S.getBooks; renderAll(); });
  onIndex(async ev => {
    if (ev.type !== 'chapter' && ev.type !== 'idle') return;
    const hadNone = !S.manifest?.length;
    if (ev.type === 'chapter' && !hadNone) return;
    const old = S.manifest?.find(x => x.cls === S.cls)?.v;
    S.manifest = null;
    await loadManifest();
    const cur = S.manifest.find(x => x.cls === S.cls);
    if (hadNone && S.manifest.length) { S.getBooks = false; await pickClass(S.manifest[0].cls); }
    else if (cur && cur.v !== old && !S.busy && !S.results) await pickClass(S.cls);
    else renderAll();
  });
  onLang(() => { renderAll(); if (!ui.readerRoot.hidden && reader.state) renderReaderChrome(); });
  initReader();
  applyI18n(books);
  applyI18n(reader);
}

async function loadManifest() {
  if (S.manifest) return S.manifest;
  try {
    const res = await fetch(DATA + 'index/manifest.json', { cache: 'no-cache' });
    if (!res.ok) throw new Error(res.status);
    S.manifest = await res.json();
  } catch { S.manifest = []; }
  return S.manifest;
}

export async function showBooks(params) {
  const m = await loadManifest();
  if (!m.length) { setStatus(''); renderAll(); return; }
  const want = +params.get('class') || S.cls || +localStorage.getItem('khoj.books.class') || (m.length === 1 ? m[0].cls : 0);
  if (want && m.some(x => x.cls === want) && want !== S.cls) await pickClass(want);
  else renderAll();
}

function setStatus(text, progress) {
  S.status = text || '';
  const el = ui.$('bk-status');
  el.innerHTML = S.status ? `<span>${esc(S.status)}</span>${progress != null ? `<span class="k-progress ${progress < 0 ? 'is-indeterminate' : ''}"><span style="--k-fill:${Math.round(Math.max(0, progress) * 100)}%"></span></span>` : ''}` : '';
}

function renderAll() {
  if (!ui) return;
  const m = S.manifest || [];
  const seg = ui.$('bk-classes');
  seg.innerHTML = m.map(x => `<button type="button" role="radio" aria-checked="${x.cls === S.cls}" tabindex="${x.cls === S.cls || (!S.cls && x === m[0]) ? 0 : -1}" data-cls="${x.cls}" aria-label="${esc(t('books.class.n', { n: x.cls }))}">${x.cls}</button>`).join('');
  seg.querySelectorAll('button').forEach(b => b.addEventListener('click', () => pickClass(+b.dataset.cls, true)));
  const cur = m.find(x => x.cls === S.cls);
  const subj = ui.$('bk-subjects');
  subj.hidden = !cur;
  if (cur) {
    subj.innerHTML = ['', ...cur.subjects].map(s => `<button type="button" class="k-chip" aria-pressed="${S.subject === s}" data-s="${esc(s)}">${esc(s ? subjectName(s) : t('books.all'))}</button>`).join('');
    subj.querySelectorAll('button').forEach(b => b.addEventListener('click', () => {
      S.subject = b.dataset.s; S.book = null;
      if (S.query) search(S.query); else renderAll();
    }));
  }
  ui.$('bk-q').disabled = ui.$('bk-go').disabled = !S.index;
  setStatus(S.status);
  renderMain(cur);
}

function renderMain(cur) {
  const main = ui.$('bk-main');
  const none = !S.manifest?.length;
  ui.$('bk-form').hidden = none;
  ui.$('bk-class').hidden = none;
  ui.$('bk-get').hidden = none;
  ui.$('bk-get').setAttribute('aria-expanded', String(S.getBooks));
  if (none || S.getBooks) {
    if (!main.querySelector('.gb')) { main.innerHTML = '<div class="gb-root"></div>'; mountGetBooks(main.firstChild); }
    return;
  }
  if (!cur) { main.innerHTML = `<p class="bk-empty">${esc(t('books.pick'))}</p>`; return; }
  if (S.results) { main.innerHTML = resultsHTML(); bindResults(main); return; }
  const examples = (cur.examples || []).slice(0, 4);
  const shelf = (cur.shelf || []).filter(b => !S.subject || b.subject === S.subject);
  if (S.book) {
    const b = shelf.find(x => x.key === S.book) || cur.shelf.find(x => x.key === S.book);
    main.innerHTML = `<section class="bk-book" aria-labelledby="bk-book-title">
      <button class="k-btn k-btn--quiet" data-back>${icon('back')}<span>${esc(t('books.back.shelf'))}</span></button>
      <h2 class="k-h2" id="bk-book-title" tabindex="-1">${esc(b.title)} <span class="bk-dim">(${esc(subjectName(b.subject))})</span></h2>
      <ol class="bk-chapters">${b.chapters.map(c => `<li><a class="bk-chapter" href="${readerHref({ file: c.file, pdf_page: 1, book: b.key })}" data-route>
        <span>${esc(chapterName(c))}</span>${icon('chevron-right')}</a></li>`).join('')}</ol></section>`;
    main.querySelector('[data-back]').addEventListener('click', () => { S.book = null; renderAll(); });
    main.querySelector('h2').focus();
    return;
  }
  main.innerHTML = `${examples.length ? `<p class="bk-try"><span>${esc(t('books.try'))}</span> ${examples.map(q => `<button type="button" class="k-chip" lang="en" data-q="${esc(q)}">${esc(q)}</button>`).join(' ')}</p>` : ''}
    <section aria-labelledby="bk-shelf-title"><h2 class="k-h2" id="bk-shelf-title">${esc(t('books.shelf'))}</h2>
    <ul class="bk-shelf">${shelf.map(b => `<li><button type="button" class="bk-spine" data-subject="${esc(b.subject)}" data-book="${esc(b.key)}">
      <span class="bk-spine-title" lang="en">${esc(b.title)}</span><span class="bk-spine-sub">${esc(subjectName(b.subject))}</span>
      <span class="bk-spine-n">${b.chapters.length} ${esc(t('books.chapters'))}</span></button></li>`).join('')}</ul></section>`;
  main.querySelectorAll('[data-q]').forEach(b => b.addEventListener('click', () => { ui.$('bk-q').value = b.dataset.q; search(b.dataset.q); }));
  main.querySelectorAll('[data-book]').forEach(b => b.addEventListener('click', () => { S.book = b.dataset.book; renderAll(); }));
}

function readerHref(c) {
  const p = new URLSearchParams({ f: c.file, p: String(c.pdf_page || 1) });
  if (c.book) p.set('b', c.book);
  if (c.page && c.pdf_page) p.set('o', String(c.page - c.pdf_page)); // printed page = pdf page + offset
  return '/books/page?' + p.toString();
}

function highlight(text, q) {
  const keep = new Set(tokens(q).filter(w => w.length > 2));
  const e = esc(text);
  if (!keep.size) return e;
  return e.replace(/[A-Za-z0-9]+/g, w => keep.has(w.toLowerCase()) ? `<mark>${w}</mark>` : w);
}

function resultsHTML() {
  if (!S.results.length) return `<p class="bk-empty">${esc(t('books.nothing'))}</p>`;
  return `<h2 class="k-h2 bk-results-title" id="bk-results-title" tabindex="-1">${esc(t('books.results', { q: S.query }))}</h2>
    ${S.far ? `<p class="bk-note">${icon('info')}<span>${esc(t('books.far'))}</span></p>` : ''}
    <ol class="bk-results">${S.results.map(c => {
      const ch = Number.isInteger(c.chapter) ? t('books.chapter', { n: c.chapter }) + (c.chapter_title ? `: ${c.chapter_title}` : '') : t('books.appendix');
      const where = t('books.where', { book: c.title, subject: subjectName(c.subject), chapter: ch }) + (c.page ? `, ${t('books.page', { p: c.page })}` : '');
      const text = c.text.replace(/[\u0000-\u0008\u000b-\u001f]/g, ' ');
      return `<li class="bk-hit"><p class="bk-hit-where">${esc(where)}</p>
        <p class="bk-hit-text k-selectable" lang="en">${highlight(text.length > 600 ? text.slice(0, 600) + '…' : text, S.query)}</p>
        <a class="k-btn" href="${readerHref(c)}" data-route>${icon('books')}<span>${esc(c.page ? t('books.open', { p: c.page }) : t('books.openpdf'))}</span></a></li>`;
    }).join('')}</ol>`;
}
function bindResults() {}

function classKeys(e) {
  const btns = [...ui.$('bk-classes').querySelectorAll('button')];
  const i = btns.indexOf(document.activeElement);
  if (i < 0) return;
  const step = { ArrowLeft: -1, ArrowUp: -1, ArrowRight: 1, ArrowDown: 1 }[e.key];
  let j = step ? (i + step + btns.length) % btns.length : e.key === 'Home' ? 0 : e.key === 'End' ? btns.length - 1 : -1;
  if (j < 0) return;
  e.preventDefault();
  btns[j].focus();
  pickClass(+btns[j].dataset.cls, false).then(() => ui.$('bk-classes').querySelector(`[data-cls="${btns[j].dataset.cls}"]`)?.focus());
}

async function fetchBytes(url, onBytes, signal) {
  const res = await fetch(url, { signal });
  if (!res.ok) throw new Error(`${url}: ${res.status}`);
  const reader = res.body.getReader();
  // Known size (no compression): fill one buffer instead of keeping the file twice.
  const len = +res.headers.get('Content-Length');
  if (len > 0 && !res.headers.get('Content-Encoding')) {
    let buf = new Uint8Array(len), o = 0;
    for (;;) {
      const { done, value } = await reader.read();
      if (done) break;
      if (o + value.length > buf.length) { const b = new Uint8Array(Math.max(buf.length * 2, o + value.length)); b.set(buf.subarray(0, o)); buf = b; }
      buf.set(value, o); o += value.length; onBytes(value.length);
    }
    return o === buf.length ? buf : buf.slice(0, o);
  }
  const parts = []; let got = 0;
  for (;;) {
    const { done, value } = await reader.read();
    if (done) break;
    parts.push(value); got += value.length; onBytes(value.length);
  }
  const out = new Uint8Array(got); let o = 0;
  for (const p of parts) { out.set(p, o); o += p.length; }
  return out;
}

async function pickClass(cls, fromClick) {
  const m = S.manifest.find(x => x.cls === cls);
  if (!m) return;
  S.loading?.abort();
  const ctl = S.loading = new AbortController();
  S.cls = cls; S.index = null; S.results = null; S.query = ''; S.subject = ''; S.book = null;
  localStorage.setItem('khoj.books.class', cls);
  renderAll();
  let got = 0;
  setStatus(t('books.opening', { n: cls }), 0);
  try {
    const onBytes = n => { got += n; if (m.bytes) setStatus(t('books.opening', { n: cls }), got / m.bytes); };
    const meta = await fetchBytes(`${DATA}index/class${cls}.json?v=${m.v}`, onBytes, ctl.signal);
    const emb = await fetchBytes(`${DATA}index/class${cls}.emb?v=${m.v}`, onBytes, ctl.signal);
    await new Promise(r => setTimeout(r, 20));
    const index = new ClassIndex(JSON.parse(new TextDecoder().decode(meta)), new Int8Array(emb.buffer));
    if (ctl.signal.aborted) return;
    S.index = index;
    setStatus(t('books.ready', { n: cls, b: m.books }));
  } catch (e) {
    if (ctl.signal.aborted) return;
    console.error(e);
    setStatus(t('books.failed', { n: cls }));
  }
  S.loading = null;
  renderAll();
  if (fromClick && S.index) ui.$('bk-q').focus();
}

let embedderPromise = null;
function getEmbedder() {
  if (S.embedder) return Promise.resolve(S.embedder);
  embedderPromise ||= (async () => {
    const { pipeline, env } = await import(DATA + 'vendor/transformers.min.js');
    env.allowRemoteModels = false;
    env.allowLocalModels = true;
    env.useBrowserCache = false;
    env.localModelPath = new URL(DATA + 'models/', location.href).href;
    env.backends.onnx.wasm.wasmPaths = new URL(DATA + 'vendor/', location.href).href;
    env.backends.onnx.wasm.numThreads = self.crossOriginIsolated ? Math.min(4, navigator.hardwareConcurrency || 2) : 1;
    S.embedder = await pipeline('feature-extraction', 'bge-small', { dtype: 'q8' });
    return S.embedder;
  })().catch(e => { S.embedFailed = true; embedderPromise = null; throw e; });
  return embedderPromise;
}

async function search(q) {
  q = (q || '').trim();
  if (!S.index) return;
  if (!q) { setStatus(t('books.type')); ui.$('bk-q').focus(); return; }
  if (S.busy) return;
  S.busy = true; ui.$('bk-go').disabled = true;
  try {
    let qv = null;
    if (!S.embedFailed) {
      if (!S.embedder) setStatus(t('books.helper'), -1);
      try {
        const emb = await getEmbedder();
        setStatus(t('books.looking'), -1);
        qv = (await emb(QUERY_PREFIX + q, { pooling: 'cls', normalize: true })).data;
      } catch (e) { console.error('search model failed, using words only', e); }
    }
    const dense = !!qv;
    if (!qv) qv = new Float32Array(384);
    const hits = S.index.search(q, qv, RESULTS, S.subject || null);
    S.query = q; S.book = null;
    S.results = hits;
    const qw = new Set(tokens(q)), pw = new Set(tokens(hits.map(p => p.text).join(' ')));
    const overlap = qw.size ? [...qw].filter(w => pw.has(w)).length / qw.size : 1;
    S.far = hits.length > 0 && ((dense && S.index.bestCos < NO_MATCH) || overlap <= 0.34);
    setStatus(dense ? '' : t('books.wordsonly'));
    renderAll();
    ui.$('bk-main').querySelector('h2')?.focus();
  } finally {
    S.busy = false; ui.$('bk-go').disabled = !S.index;
  }
}

/* ---------- Reader: one book page at a time, drawn by pdf.js ---------- */
const reader = { pdfjs: null, doc: null, file: null, page: 1, scale: 1, offset: null, book: null, state: null, rendering: null };

function initReader() {
  ui.readerRoot.innerHTML = `<div class="rd">
    <div class="rd-bar">
      <button class="k-btn k-btn--quiet" id="rd-back">${icon('back')}<span data-i18n="reader.back"></span></button>
      <h1 class="rd-title" id="reader-title" tabindex="-1"></h1>
      <div class="rd-tools">
        <button class="k-btn k-btn--icon k-btn--quiet" id="rd-out" data-i18n-attr="aria-label:reader.zoomout">${icon('zoom-out')}</button>
        <button class="k-btn k-btn--icon k-btn--quiet" id="rd-in" data-i18n-attr="aria-label:reader.zoomin">${icon('zoom-in')}</button>
        <button class="k-btn k-btn--icon" id="rd-prev" data-i18n-attr="aria-label:reader.prev">${icon('chevron-left')}</button>
        <span class="rd-page" id="rd-page" aria-live="polite"></span>
        <button class="k-btn k-btn--icon" id="rd-next" data-i18n-attr="aria-label:reader.next">${icon('chevron-right')}</button>
      </div>
    </div>
    <div class="rd-desk" id="rd-desk"><canvas id="rd-canvas" aria-labelledby="reader-title"></canvas><p class="rd-status" id="rd-status"></p></div>
  </div>`;
  const $ = id => ui.readerRoot.querySelector('#' + id);
  $('rd-back').addEventListener('click', () => history.length > 1 ? history.back() : ui.navigate('/books/'));
  $('rd-prev').addEventListener('click', () => turn(-1));
  $('rd-next').addEventListener('click', () => turn(1));
  $('rd-in').addEventListener('click', () => { reader.scale = Math.min(2.5, reader.scale + 0.25); draw(); });
  $('rd-out').addEventListener('click', () => { reader.scale = Math.max(0.5, reader.scale - 0.25); draw(); });
  addEventListener('keydown', e => {
    if (ui.readerRoot.hidden || e.target.closest('input, textarea')) return;
    if (e.key === 'ArrowRight' || e.key === 'PageDown') { e.preventDefault(); turn(1); }
    if (e.key === 'ArrowLeft' || e.key === 'PageUp') { e.preventDefault(); turn(-1); }
  });
  addEventListener('resize', () => { if (!ui.readerRoot.hidden) draw(); });
}

function turn(d) {
  if (!reader.doc) return;
  const p = Math.min(reader.doc.numPages, Math.max(1, reader.page + d));
  if (p === reader.page) return;
  reader.page = p;
  const u = new URL(location.href); u.searchParams.set('p', p);
  history.replaceState(null, '', u.pathname + u.search);
  draw();
}

function renderReaderChrome() {
  const $ = id => ui.readerRoot.querySelector('#' + id);
  const st = reader.state;
  let title = '';
  if (st?.chunk) {
    const c = st.chunk;
    title = `${c.title}, ${Number.isInteger(c.chapter) ? t('books.chapter', { n: c.chapter }) : t('books.appendix')}`;
  }
  $('reader-title').textContent = title;
  if (reader.doc) {
    const printed = reader.offset != null ? reader.page + reader.offset : null;
    $('rd-page').textContent = t('reader.page', { p: printed > 0 ? printed : reader.page, n: reader.offset != null ? reader.doc.numPages + reader.offset : reader.doc.numPages });
    $('rd-prev').disabled = reader.page <= 1;
    $('rd-next').disabled = reader.page >= reader.doc.numPages;
  } else $('rd-page').textContent = '';
}

export async function showReader(params) {
  const $ = id => ui.readerRoot.querySelector('#' + id);
  const file = params.get('f') || '';
  if (!/^[a-z0-9]{2,12}$/i.test(file)) { ui.navigate('/books/', { replace: true }); return; }
  reader.page = Math.max(1, +params.get('p') || 1);
  reader.offset = params.has('o') ? +params.get('o') : null;
  // Look up the book and chapter title from the class index if we have it, else from the shelf.
  const book = params.get('b');
  let chunk = null;
  for (const m of (await loadManifest())) {
    const b = (m.shelf || []).find(x => x.key === book || x.chapters.some(c => c.file === file));
    if (b) { const c = b.chapters.find(x => x.file === file); chunk = { title: b.title, chapter: c?.chapter }; break; }
  }
  reader.state = { chunk };
  renderReaderChrome();
  $('rd-status').textContent = t('reader.loading');
  try {
    if (!reader.pdfjs) {
      reader.pdfjs = await import(DATA + 'vendor/pdfjs/pdf.min.mjs');
      reader.pdfjs.GlobalWorkerOptions.workerSrc = DATA + 'vendor/pdfjs/pdf.worker.min.mjs';
    }
    if (reader.file !== file) {
      reader.doc?.destroy();
      reader.doc = null;
      reader.doc = await reader.pdfjs.getDocument({ url: `${DATA}pdf/${file}.pdf`, isEvalSupported: false,
        cMapUrl: DATA + 'vendor/pdfjs/cmaps/', cMapPacked: true, standardFontDataUrl: DATA + 'vendor/pdfjs/standard_fonts/' }).promise;
      reader.file = file;
    }
    reader.page = Math.min(reader.page, reader.doc.numPages);
    $('rd-status').textContent = '';
    await draw();
  } catch (e) {
    console.error(e);
    $('rd-status').textContent = t('reader.failed');
  }
}

async function draw() {
  if (!reader.doc) return;
  renderReaderChrome();
  const canvas = ui.readerRoot.querySelector('#rd-canvas');
  const desk = ui.readerRoot.querySelector('#rd-desk');
  const page = await reader.doc.getPage(reader.page);
  const base = page.getViewport({ scale: 1 });
  const fit = Math.min((desk.clientWidth - 32) / base.width, Math.max(1, (innerHeight - 140) / base.height));
  const vp = page.getViewport({ scale: Math.max(0.3, fit * reader.scale) });
  const dpr = Math.min(2, devicePixelRatio || 1);
  reader.rendering?.cancel();
  canvas.width = Math.floor(vp.width * dpr); canvas.height = Math.floor(vp.height * dpr);
  canvas.style.width = `${Math.floor(vp.width)}px`; canvas.style.height = `${Math.floor(vp.height)}px`;
  const task = reader.rendering = page.render({ canvasContext: canvas.getContext('2d'), viewport: vp, transform: dpr !== 1 ? [dpr, 0, 0, dpr, 0, 0] : null });
  try { await task.promise; } catch (e) { if (e?.name !== 'RenderingCancelledException') throw e; }
}
