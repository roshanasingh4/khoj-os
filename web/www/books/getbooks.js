// "Get books": download NCERT books on this computer's own connection, or import them from a USB stick, the
// Downloads folder or a school copy. Then the background indexer prepares them for search.
import { t, addCatalog, esc, icon, api, toast, onLang } from '/shared/khoj-os.js';

await addCatalog('/books/i18n/');

/* ---------- Background indexer (one per shell) ---------- */
let worker = null;
const listeners = new Set();
export let indexState = { running: false, done: 0, left: 0 };
export function onIndex(fn) { listeners.add(fn); return () => listeners.delete(fn); }
function emit(ev) { listeners.forEach(fn => fn(ev)); }

export async function startIndexer() {
  if (worker) return;
  let pending;
  try { pending = await api('/api/books/pending'); } catch { return; }
  if (!pending.length) return;
  worker = new Worker('/books/indexer.js', { type: 'module', name: 'khoj-books-indexer' });
  indexState = { running: true, done: 0, left: pending.length };
  emit({ type: 'progress', ...indexState });
  worker.onerror = e => console.error('indexer worker failed:', e.message || e);
  worker.onmessage = e => {
    const m = e.data;
    if (m.type === 'log') { console.info('indexer:', m.stage); return; }
    if (m.type === 'progress') { indexState = { running: true, done: m.done, left: m.left }; emit({ type: 'progress', ...indexState }); }
    if (m.type === 'chapter') emit({ type: 'chapter', cls: m.cls });
    if (m.type === 'idle' || m.type === 'error') {
      if (m.type === 'error') console.error('indexer', m.message, m.file?.name || '');
      worker.terminate(); worker = null;
      indexState = { running: false, done: 0, left: 0 };
      emit({ type: m.type });
      if (m.type === 'idle') readyToasts();
      else setTimeout(startIndexer, 60000);
    }
  };
  worker.postMessage('start');
}

let announced = new Set(JSON.parse(localStorage.getItem('khoj.books.announced') || '[]'));
async function readyToasts() {
  try {
    const st = await api('/api/books/status');
    for (const c of st.classes) {
      if (c.indexed > 0 && c.indexed === c.downloaded && !announced.has(c.cls)) {
        announced.add(c.cls);
        toast({ title: t('get.ready', { n: c.cls }), iconName: 'books' });
      }
    }
    localStorage.setItem('khoj.books.announced', JSON.stringify([...announced]));
  } catch {}
}

/* ---------- The panel ---------- */
let root = null, chosen = new Set(), poll = 0, status = null, note = '', noteKind = '';

// The NCERT list (codes, titles, sizes; no content): friendly names while downloading, and size estimates.
let catalog = null;
async function loadCatalog() {
  if (catalog) return catalog;
  try { const r = await fetch('/books/data/books-manifest.json'); if (r.ok) catalog = await r.json(); } catch {}
  catalog ||= { books: [] };
  const sized = catalog.books.flatMap(b => b.files).filter(f => f.size > 0);
  catalog.avg = sized.length ? sized.reduce((a, f) => a + f.size, 0) / sized.length : 0;
  return catalog;
}
// About how many bytes a class still needs: exact when every size is known, else known sizes plus the average.
function classBytes(c) {
  if (c.bytes) return c.bytes * (1 - c.downloaded / Math.max(1, c.files));
  if (!catalog?.avg) return 0;
  const files = catalog.books.filter(b => b.cls === c.cls).flatMap(b => b.files);
  if (!files.length) return 0;
  const all = files.reduce((a, f) => a + (f.size || catalog.avg), 0);
  return all * (1 - c.downloaded / Math.max(1, c.files));
}
const roundMB = bytes => { const mb = bytes / 1e6; return mb < 100 ? Math.max(5, Math.round(mb / 5) * 5) : Math.round(mb / 10) * 10; };
function fileName(name) {
  for (const b of catalog?.books || []) {
    if (!b.files.some(f => f.name === name)) continue;
    const n = +name.replace(/\.pdf$/, '').slice(b.key.length);
    return Number.isInteger(n) && n > 0 ? t('get.now.chapter', { book: b.title, n }) : t('get.now.book', { book: b.title });
  }
  return '';
}
// The system bar's Wi-Fi panel (absent in a desktop-session window, where the desktop shell has its own).
const wifiButton = () => document.querySelector('.k-bar [data-k="wifi"]');

export function mountGetBooks(el) {
  root = el;
  render();
  loadCatalog().then(() => { if (root?.isConnected) render(); });
  refresh();
}
onLang(() => { if (root?.isConnected) render(); });
onIndex(() => { if (root?.isConnected) render(); });

async function refresh() {
  try { status = await api('/api/books/status'); } catch (e) { status = e.status === 503 ? 'off' : null; }
  if (status && status !== 'off' && !chosen.size) {
    const saved = +localStorage.getItem('khoj.books.class');
    for (const c of status.classes) if (c.downloaded) chosen.add(c.cls);
    if (!chosen.size && saved) chosen.add(saved);
  }
  const j = status?.job;
  clearTimeout(poll);
  if (j?.state === 'downloading') poll = setTimeout(refresh, 1000);
  else if (j && ['done', 'error', 'challenge', 'offline', 'cancelled'].includes(j.state) && lastState === 'downloading') { emit({ type: 'books' }); startIndexer(); }
  lastState = j?.state;
  if (root?.isConnected) render();
}
let lastState = null;

function jobText(j) {
  switch (j?.state) {
    case 'downloading': return [t('get.downloading.n', { a: j.done, b: j.total }), ''];
    case 'done': return [j.failed ? t('get.doneerr', { n: j.failed }) : t('get.done'), j.failed ? 'warn' : ''];
    case 'offline': return [t('get.offline'), 'warn'];
    case 'challenge': return [t('get.challenge'), 'warn'];
    case 'error': return [t('get.error'), 'warn'];
    case 'cancelled': return [t('get.cancelled'), ''];
    default: return ['', ''];
  }
}

function render() {
  if (!root) return;
  if (status === 'off') { root.innerHTML = `<p class="bk-empty">${esc(t('get.unavailable'))}</p>`; return; }
  const j = status?.job;
  const busy = j?.state === 'downloading';
  const [jt, jk] = jobText(j);
  const classes = status?.classes || [];
  root.innerHTML = `<section class="gb" aria-labelledby="gb-title">
    <h2 class="k-h2" id="gb-title" tabindex="-1">${esc(t('get.title'))}</h2>
    <p class="gb-why">${esc(t('get.why'))}</p>
    <fieldset class="gb-classes" ${busy ? 'disabled' : ''}><legend class="k-field-label">${esc(t('get.pick'))}</legend>
      ${classes.map(c => {
        const bytes = classBytes(c), mb = bytes ? roundMB(bytes) : 0;
        const have = c.downloaded === c.files && c.files > 0 ? t('get.have') : c.downloaded ? t('get.part', { a: c.downloaded, b: c.files }) + (mb ? ` · ${t('get.size.more', { mb })}` : '') : mb ? t('get.size', { mb }) : '';
        return `<label class="gb-class ${chosen.has(c.cls) ? 'is-on' : ''}"><input type="checkbox" value="${c.cls}" ${chosen.has(c.cls) ? 'checked' : ''}>
          <span class="gb-class-n">${esc(t('get.class', { n: c.cls }))}</span><span class="gb-class-s">${esc(have)}</span></label>`;
      }).join('')}
    </fieldset>
    <div class="gb-actions">
      ${busy ? `<button class="k-btn" data-cancel>${icon('close')}<span>${esc(t('get.cancel'))}</span></button>`
             : `<button class="k-btn k-btn--primary" data-download>${icon('books')}<span>${esc(downloadLabel(classes))}</span></button>`}
      <label class="k-btn gb-import">${icon('chevron-down')}<span>${esc(t('get.import'))}</span>
        <input type="file" accept=".pdf,.zip,application/pdf,application/zip" multiple class="k-visually-hidden" data-import></label>
      ${j?.state === 'offline' && wifiButton() ? `<button class="k-btn" data-wifi>${icon('wifi')}<span>${esc(t('get.wifi'))}</span></button>` : ''}
      ${j?.state === 'challenge' && j.open_url ? `<a class="k-btn" href="${esc(j.open_url)}">${icon('wiki')}<span>${esc(t('get.open'))}</span></a>` : ''}
    </div>
    <div class="gb-status" role="status">
      ${jt ? `<p class="${jk === 'warn' ? 'gb-warn' : ''}">${jk === 'warn' ? icon('alert') : ''}<span>${esc(jt)}</span></p>` : ''}
      ${busy && fileName(j.file) ? `<p class="gb-now">${esc(fileName(j.file))}</p>` : ''}
      ${busy ? `<span class="k-progress"><span style="--k-fill:${Math.round(100 * (j.bytes ? j.bytes_done / j.bytes : j.done / Math.max(1, j.total)))}%"></span></span>` : ''}
      ${note ? `<p class="${noteKind === 'warn' ? 'gb-warn' : ''}">${noteKind === 'warn' ? icon('alert') : ''}<span>${esc(note)}</span></p>` : ''}
      ${indexState.running ? `<p>${esc(t('get.indexing', { a: indexState.done, b: indexState.left }))}</p><span class="k-progress is-indeterminate"><span></span></span>` : ''}
    </div></section>`;
  root.querySelectorAll('.gb-classes input').forEach(cb => cb.addEventListener('change', () => {
    if (cb.checked) chosen.add(+cb.value); else chosen.delete(+cb.value);
    cb.closest('label').classList.toggle('is-on', cb.checked);
    const d = root.querySelector('[data-download] span');
    if (d) d.textContent = downloadLabel(classes);
  }));
  root.querySelector('[data-wifi]')?.addEventListener('click', e => {
    e.stopPropagation();
    const w = wifiButton();
    setTimeout(() => w?.click(), 0);   // after this click, so the panel is not closed as an outside click
  });
  root.querySelector('[data-download]')?.addEventListener('click', download);
  root.querySelector('[data-cancel]')?.addEventListener('click', async () => { await api('/api/books/cancel', { method: 'POST', body: {} }).catch(() => {}); refresh(); });
  root.querySelector('[data-import]').addEventListener('change', e => importFiles([...e.target.files]));
}

function downloadLabel(classes) {
  const pick = classes.filter(c => chosen.has(c.cls) && c.downloaded < c.files);
  const bytes = pick.reduce((a, c) => a + classBytes(c), 0);
  return pick.length && bytes && pick.every(c => classBytes(c) > 0) ? t('get.download.size', { mb: roundMB(bytes) }) : t('get.download');
}

async function download() {
  if (!chosen.size) { note = t('get.none'); noteKind = 'warn'; render(); return; }
  note = '';
  try { await api('/api/books/download', { method: 'POST', body: { classes: [...chosen].sort((a, b) => a - b) } }); }
  catch (e) { if (e.code !== 'busy') { note = t('get.error'); noteKind = 'warn'; } }
  lastState = 'downloading';
  refresh();
}

async function importFiles(files) {
  let total = 0;
  for (const f of files) {
    note = t('get.importing', { name: f.name }); noteKind = ''; render();
    try {
      const res = await fetch('/api/books/import?name=' + encodeURIComponent(f.name), {
        method: 'POST', body: f, headers: { 'X-Khoj-Import': '1', 'Content-Type': 'application/octet-stream' } });
      const r = await res.json();
      total += r.imported?.length || 0;
      if (!r.imported?.length) { note = t('get.importnone', { name: f.name }); noteKind = 'warn'; render(); await new Promise(r => setTimeout(r, 1500)); }
    } catch { note = t('get.importnone', { name: f.name }); noteKind = 'warn'; }
  }
  if (total) { note = t('get.imported', { n: total }); noteKind = ''; emit({ type: 'books' }); startIndexer(); }
  refresh();
}
