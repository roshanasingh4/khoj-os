// "Get books": download NCERT books on this computer's own connection, or import them from a USB stick, the
// Downloads folder or a school copy. Then the background indexer prepares them for search.
import { t, addStrings, esc, icon, api, toast, onLang } from '/shared/khoj-os.js';

addStrings({
  en: {
    'get.title': 'Get your books',
    'get.why': 'NCERT books are not included with Khoj OS. Download them once from ncert.nic.in on your internet, or import a copy. After that they work without internet.',
    'get.pick': 'Choose classes', 'get.class': 'Class {n}', 'get.size': 'about {mb} MB',
    'get.have': 'On this computer', 'get.part': '{a} of {b} chapters here',
    'get.download': 'Download', 'get.import': 'Import from USB or Downloads', 'get.cancel': 'Stop',
    'get.downloading': 'Downloading {file}: {a} of {b} chapters', 'get.done': 'Download finished.',
    'get.doneerr': 'Download finished, but {n} chapters could not be downloaded. Try again later.',
    'get.offline': 'This computer is not connected to the internet. Connect to Wi-Fi, or import the books from a USB stick.',
    'get.challenge': 'The NCERT website wants to check that a person is downloading. Open the website, download the class\'s books there, then import them from Downloads.',
    'get.open': 'Open the NCERT website', 'get.error': 'The download didn\'t work. Try again later, or import the books.',
    'get.cancelled': 'Download stopped. Press Download to go on from where it stopped.',
    'get.importing': 'Importing {name}…', 'get.imported': 'Imported {n} chapters.',
    'get.importnone': 'No NCERT chapters were found in {name}.',
    'get.indexing': 'Getting your books ready for search: {a} done, {b} to go. You can keep using the computer.',
    'get.ready': 'Class {n} books are ready to search.',
    'get.none': 'Choose at least one class.', 'get.more': 'Get more books',
    'get.unavailable': 'Getting books is not available on this computer.',
  },
  hi: {
    'get.title': 'अपनी किताबें लाएँ',
    'get.why': 'NCERT किताबें Khoj OS के साथ नहीं आतीं। इन्हें एक बार अपने इंटरनेट से ncert.nic.in से डाउनलोड करें, या कहीं से कॉपी लाएँ। उसके बाद ये बिना इंटरनेट के चलती हैं।',
    'get.pick': 'कक्षाएँ चुनें', 'get.class': 'कक्षा {n}', 'get.size': 'लगभग {mb} MB',
    'get.have': 'इस कंप्यूटर पर है', 'get.part': '{b} में से {a} अध्याय यहाँ हैं',
    'get.download': 'डाउनलोड करें', 'get.import': 'USB या डाउनलोड फ़ोल्डर से लाएँ', 'get.cancel': 'रोकें',
    'get.downloading': '{file} डाउनलोड हो रहा है: {b} में से {a} अध्याय', 'get.done': 'डाउनलोड पूरा हुआ।',
    'get.doneerr': 'डाउनलोड पूरा हुआ, पर {n} अध्याय नहीं आ पाए। बाद में फिर कोशिश करें।',
    'get.offline': 'यह कंप्यूटर इंटरनेट से नहीं जुड़ा है। वाई-फ़ाई से जोड़ें, या किताबें USB से लाएँ।',
    'get.challenge': 'NCERT वेबसाइट जाँचना चाहती है कि डाउनलोड कोई व्यक्ति कर रहा है। वेबसाइट खोलें, वहाँ से कक्षा की किताबें डाउनलोड करें, फिर उन्हें डाउनलोड फ़ोल्डर से लाएँ।',
    'get.open': 'NCERT वेबसाइट खोलें', 'get.error': 'डाउनलोड नहीं हो पाया। बाद में कोशिश करें, या किताबें कॉपी से लाएँ।',
    'get.cancelled': 'डाउनलोड रुक गया। जहाँ रुका था वहीं से चलाने के लिए "डाउनलोड करें" दबाएँ।',
    'get.importing': '{name} ला रहे हैं…', 'get.imported': '{n} अध्याय आ गए।',
    'get.importnone': '{name} में कोई NCERT अध्याय नहीं मिला।',
    'get.indexing': 'किताबें खोज के लिए तैयार हो रही हैं: {a} हो गए, {b} बाकी। आप कंप्यूटर चलाते रहें।',
    'get.ready': 'कक्षा {n} की किताबें खोज के लिए तैयार हैं।',
    'get.none': 'कम से कम एक कक्षा चुनें।', 'get.more': 'और किताबें लाएँ',
    'get.unavailable': 'इस कंप्यूटर पर किताबें लाने की सुविधा नहीं है।',
  },
});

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

export function mountGetBooks(el) {
  root = el;
  render();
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
  else if (j && ['done', 'error', 'challenge', 'offline', 'cancelled'].includes(j.state) && lastState === 'downloading') startIndexer();
  lastState = j?.state;
  if (root?.isConnected) render();
}
let lastState = null;

function jobText(j) {
  switch (j?.state) {
    case 'downloading': return [t('get.downloading', { file: (j.file || '').replace('.pdf', ''), a: j.done, b: j.total }), ''];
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
        const mb = c.bytes ? Math.round(c.bytes / 1e6) : 0;
        const have = c.downloaded === c.files && c.files > 0 ? t('get.have') : c.downloaded ? t('get.part', { a: c.downloaded, b: c.files }) : mb ? t('get.size', { mb }) : '';
        return `<label class="gb-class ${chosen.has(c.cls) ? 'is-on' : ''}"><input type="checkbox" value="${c.cls}" ${chosen.has(c.cls) ? 'checked' : ''}>
          <span class="gb-class-n">${esc(t('get.class', { n: c.cls }))}</span><span class="gb-class-s">${esc(have)}</span></label>`;
      }).join('')}
    </fieldset>
    <div class="gb-actions">
      ${busy ? `<button class="k-btn" data-cancel>${icon('close')}<span>${esc(t('get.cancel'))}</span></button>`
             : `<button class="k-btn k-btn--primary" data-download>${icon('books')}<span>${esc(t('get.download'))}</span></button>`}
      <label class="k-btn gb-import">${icon('chevron-down')}<span>${esc(t('get.import'))}</span>
        <input type="file" accept=".pdf,.zip,application/pdf,application/zip" multiple class="k-visually-hidden" data-import></label>
      ${j?.state === 'challenge' && j.open_url ? `<a class="k-btn" href="${esc(j.open_url)}">${icon('wiki')}<span>${esc(t('get.open'))}</span></a>` : ''}
    </div>
    <div class="gb-status" role="status">
      ${jt ? `<p class="${jk === 'warn' ? 'gb-warn' : ''}">${esc(jt)}</p>` : ''}
      ${busy ? `<span class="k-progress"><span style="--k-fill:${Math.round(100 * (j.bytes ? j.bytes_done / j.bytes : j.done / Math.max(1, j.total)))}%"></span></span>` : ''}
      ${note ? `<p class="${noteKind === 'warn' ? 'gb-warn' : ''}">${esc(note)}</p>` : ''}
      ${indexState.running ? `<p>${esc(t('get.indexing', { a: indexState.done, b: indexState.left }))}</p><span class="k-progress is-indeterminate"><span></span></span>` : ''}
    </div></section>`;
  root.querySelectorAll('.gb-classes input').forEach(cb => cb.addEventListener('change', () => {
    if (cb.checked) chosen.add(+cb.value); else chosen.delete(+cb.value);
    cb.closest('label').classList.toggle('is-on', cb.checked);
  }));
  root.querySelector('[data-download]')?.addEventListener('click', download);
  root.querySelector('[data-cancel]')?.addEventListener('click', async () => { await api('/api/books/cancel', { method: 'POST', body: {} }).catch(() => {}); refresh(); });
  root.querySelector('[data-import]').addEventListener('change', e => importFiles([...e.target.files]));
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
  if (total) { note = t('get.imported', { n: total }); noteKind = ''; startIndexer(); }
  refresh();
}
