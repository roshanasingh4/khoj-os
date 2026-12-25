// Ask the tutor from a phone. The question is matched to textbook passages here on the phone (by words, with the
// books' own index), then the hub sends the question and the passage ids to khoj-tutor on the classroom computer.
import { t, addStrings, getLang, esc, onLang } from '/shared/khoj-os.js';
import { ClassIndex } from '/books/search.js';
import { bindLang } from './strings.js';

addStrings({
  en: {
    'ask.title': 'Ask the tutor', 'ask.lede': 'The tutor answers from your NCERT books and shows the page it used.',
    'ask.class': 'Your class', 'ask.q': 'Your question', 'ask.q.ph': 'For example: why do we see lightning before thunder?',
    'ask.english': 'The books are in English, so a question in English finds the right pages best.',
    'ask.go': 'Ask', 'ask.pick': 'Pick your class first.', 'ask.opening': 'Opening the Class {n} books…',
    'ask.nobooks': 'The books are not installed on the classroom computer yet.',
    'ask.failed': 'Couldn\'t open the Class {n} books. Pick the class again.',
    'ask.searching': 'Finding the right pages…', 'ask.nopages': 'Your books don\'t seem to talk about this. Try other words, or ask your teacher.',
    'ask.sending': 'Asking the tutor…', 'ask.queued': 'Other students are asking too. Your question is next in line…',
    'ask.loading': 'The tutor is getting ready. The first answer takes a little longer…',
    'ask.sources': 'From your books', 'ask.page': '{book}, {chapter}, page {page}', 'ask.nopage': '{book}, {chapter}',
    'ask.open': 'Open page {p}', 'ask.open.chapter': 'Open the chapter',
    'ask.err.exam': 'The tutor is off during the exam.', 'ask.closed': 'Ask is closed during the exam',
    'ask.closed.body': 'You can ask the tutor again when the exam is over. Your books are still open.', 'ask.closed.books': 'Open the books', 'ask.err.not_allowed': 'The tutor is not turned on for this classroom.',
    'ask.err.busy': 'Many students are asking right now. Try again in {s} seconds.',
    'ask.err.down': 'The tutor isn\'t available right now. Try again in a minute, or ask your teacher.',
    'ask.err.failed': 'The tutor stopped before it finished. Ask again.',
  },
  hi: {
    'ask.title': 'ट्यूटर से पूछें', 'ask.lede': 'ट्यूटर आपकी NCERT किताबों से जवाब देता है और वह पेज दिखाता है जिससे जवाब लिया।',
    'ask.class': 'आपकी कक्षा', 'ask.q': 'आपका सवाल', 'ask.q.ph': 'जैसे: why do we see lightning before thunder?',
    'ask.english': 'किताबें अंग्रेज़ी में हैं, इसलिए सवाल अंग्रेज़ी में पूछेंगे तो सही पेज जल्दी मिलेगा।',
    'ask.go': 'पूछें', 'ask.pick': 'पहले अपनी कक्षा चुनें।', 'ask.opening': 'कक्षा {n} की किताबें खुल रही हैं…',
    'ask.nobooks': 'किताबें अभी कक्षा के कंप्यूटर पर नहीं हैं।',
    'ask.failed': 'कक्षा {n} की किताबें नहीं खुल पाईं। कक्षा फिर से चुनें।',
    'ask.searching': 'सही पेज ढूँढ रहे हैं…', 'ask.nopages': 'लगता है आपकी किताबों में यह नहीं है। दूसरे शब्दों में पूछें, या अपने शिक्षक से पूछें।',
    'ask.sending': 'ट्यूटर से पूछ रहे हैं…', 'ask.queued': 'दूसरे छात्र भी पूछ रहे हैं। आपका सवाल अगला है…',
    'ask.loading': 'ट्यूटर तैयार हो रहा है। पहला जवाब थोड़ा समय लेता है…',
    'ask.sources': 'आपकी किताबों से', 'ask.page': '{book}, {chapter}, पेज {page}', 'ask.nopage': '{book}, {chapter}',
    'ask.open': 'पेज {p} खोलें', 'ask.open.chapter': 'अध्याय खोलें',
    'ask.err.exam': 'परीक्षा के समय ट्यूटर बंद है।', 'ask.closed': 'परीक्षा के समय सवाल पूछना बंद है',
    'ask.closed.body': 'परीक्षा खत्म होने पर ट्यूटर से फिर पूछ सकते हैं। किताबें अभी भी खुली हैं।', 'ask.closed.books': 'किताबें खोलें', 'ask.err.not_allowed': 'इस कक्षा के लिए ट्यूटर चालू नहीं है।',
    'ask.err.busy': 'अभी बहुत छात्र पूछ रहे हैं। {s} सेकंड बाद फिर पूछें।',
    'ask.err.down': 'ट्यूटर अभी उपलब्ध नहीं है। एक मिनट बाद फिर कोशिश करें, या अपने शिक्षक से पूछें।',
    'ask.err.failed': 'ट्यूटर जवाब पूरा किए बिना रुक गया। फिर से पूछें।',
  },
});
bindLang(document.getElementById('lang'));

const $ = id => document.getElementById(id);
const DATA = '/books/data/';
const S = { manifest: [], cls: 0, index: null, busy: false, hits: [], exam: false };

function status(text, progress) {
  $('status').innerHTML = text ? `<span>${esc(text)}</span>${progress ? '<span class="k-progress is-indeterminate"><span></span></span>' : ''}` : '';
}

function renderClasses() {
  $('classes').innerHTML = S.manifest.map(m => `<button type="button" role="radio" aria-checked="${m.cls === S.cls}"
    data-cls="${m.cls}">${m.cls}</button>`).join('');
  $('classes').querySelectorAll('button').forEach(b => b.addEventListener('click', () => pick(+b.dataset.cls)));
  $('q').disabled = $('go').disabled = !S.index || S.busy || S.exam;
  $('classes').querySelectorAll('button').forEach(b => { b.disabled = S.exam; });
}

async function pick(cls) {
  const m = S.manifest.find(x => x.cls === cls);
  if (!m) return;
  S.cls = cls; S.index = null;
  localStorage.setItem('khoj.books.class', cls);
  renderClasses();
  status(t('ask.opening', { n: cls }), true);
  try {
    const res = await fetch(`${DATA}index/class${cls}.json?v=${m.v ?? ''}`);
    if (!res.ok) throw new Error(res.status);
    const chunks = await res.json();
    if (S.cls !== cls) return;
    // Word search only: the embeddings are left on the computer, so a blank vector stands in for them.
    S.index = new ClassIndex(chunks, new Int8Array(chunks.length * 384));
    status('');
  } catch {
    if (S.cls === cls) status(t('ask.failed', { n: cls }));
  }
  renderClasses();
}

function chapterOf(c) { return c.chapter_title || (Number.isInteger(c.chapter) ? `${c.chapter}` : ''); }
function pageHref(c) {
  const p = new URLSearchParams({ f: c.file, p: String(c.pdf_page || 1) });
  if (c.book) p.set('b', c.book);
  if (c.page && c.pdf_page) p.set('o', String(c.page - c.pdf_page));
  return '/books/page?' + p;
}

function showAnswer(text, { refused = false, citations = null, helpline = '' } = {}) {
  const box = $('answer');
  box.hidden = false;
  box.classList.toggle('is-refused', refused);
  const byIndex = new Map((citations || []).map(c => [c.index, c]));
  const hitFor = c => S.hits.find(h => String(h.id) === String(c.id));
  // [1] in the answer points to source 1 below, whose button opens the page (a big target, not a tiny link).
  const body = esc(text).replace(/\[(\d+)\]/g, (m, n) => {
    const c = byIndex.get(+n); const h = c && hitFor(c);
    return h ? `<b class="ph-cite">[${n}]</b>` : m;
  });
  const sources = [...byIndex.values()].map(c => {
    const h = hitFor(c); if (!h) return '';
    const where = h.page ? t('ask.page', { book: h.title, chapter: chapterOf(h), page: h.page }) : t('ask.nopage', { book: h.title, chapter: chapterOf(h) });
    const open = h.page ? t('ask.open', { p: h.page }) : t('ask.open.chapter');
    return `<li><p class="ph-source"><b>[${c.index}]</b><span lang="en">${esc(where)}</span></p>
      <a class="k-btn ph-open" href="${pageHref(h)}"><svg class="k-icon" aria-hidden="true"><use href="/shared/icons.svg#book"></use></svg>${esc(open)}</a></li>`;
  }).join('');
  box.innerHTML = `${helpline ? `<p class="ph-help">${esc(helpline)}</p>` : ''}
    <p class="ph-answer-text k-selectable">${body}</p>
    ${sources ? `<h2 class="k-field-label">${esc(t('ask.sources'))}</h2><ol class="ph-sources">${sources}</ol>` : ''}`;
}

// During an exam the form goes away and the page says Ask is closed, before anyone types a question.
function examOn() {
  S.exam = true;
  document.body.classList.add('is-exam');
  $('answer').hidden = $('form').hidden = $('cls-field').hidden = true;
  $('closed').hidden = false;
  status('');
  renderClasses();
}

async function examMode() {
  try {
    const res = await fetch('/tutor/v1/status', { cache: 'no-store' });
    return res.ok && !!(await res.json())?.exam_mode;
  } catch { return false; }
}

function errorText(code, retry) {
  if (code === 'exam_mode') return t('ask.err.exam');
  if (code === 'not_allowed') return t('ask.err.not_allowed');
  if (code === 'busy' || code === 'rate_limited') return t('ask.err.busy', { s: retry || 10 });
  return t('ask.err.down');
}

async function ask(q) {
  if (!S.index || S.busy || S.exam) return;
  q = q.trim();
  if (!q) { $('q').focus(); return; }
  S.busy = true; renderClasses();
  $('answer').hidden = true;
  status(t('ask.searching'), true);
  try {
    S.hits = S.index.search(q, new Float32Array(384), 4);
    if (!S.hits.length || S.hits.every(h => !h)) { status(t('ask.nopages')); return; }
    status(t('ask.sending'), true);
    const res = await fetch('/tutor/v1/ask', {
      method: 'POST', headers: { 'Content-Type': 'application/json' }, cache: 'no-store',
      body: JSON.stringify({ class: S.cls, question: q, language: getLang(), passages: S.hits.map(h => ({ id: h.id })) }),
    });
    if (!res.ok || !res.body) {
      const e = await res.json().catch(() => ({}));
      if (e.error === 'exam_mode') examOn();
      else status(errorText(e.error, e.retry_after || +res.headers.get('Retry-After')));
      return;
    }
    let text = '', helpline = '', buf = '';
    const reader = res.body.pipeThrough(new TextDecoderStream()).getReader();
    for (;;) {
      const { done, value } = await reader.read();
      if (done) break;
      buf += value;
      let nl;
      while ((nl = buf.indexOf('\n')) >= 0) {
        const line = buf.slice(0, nl).trim(); buf = buf.slice(nl + 1);
        if (!line) continue;
        let m; try { m = JSON.parse(line); } catch { continue; }
        if (m.type === 'start') { helpline = m.helpline || ''; }
        else if (m.type === 'status') status(t(m.state === 'loading' ? 'ask.loading' : 'ask.queued'), true);
        else if (m.type === 'delta') { text += m.text; status(''); showAnswer(text, { helpline }); }
        else if (m.type === 'done') { status(''); showAnswer(m.answer, { refused: m.refused, citations: m.citations, helpline: m.helpline || helpline }); return; }
        else if (m.type === 'error') { if (m.error === 'exam_mode') examOn(); else status(t('ask.err.failed')); return; }
      }
    }
    status(t('ask.err.failed'));
  } catch {
    status(t('ask.err.down'));
  } finally {
    S.busy = false; renderClasses();
  }
}

$('form').addEventListener('submit', e => { e.preventDefault(); ask($('q').value); });
$('q').addEventListener('keydown', e => { if (e.key === 'Enter' && !e.shiftKey) { e.preventDefault(); ask($('q').value); } });
onLang(renderClasses);

(async () => {
  if (await examMode()) { examOn(); return; }
  try {
    const res = await fetch(DATA + 'index/manifest.json', { cache: 'no-cache' });
    S.manifest = res.ok ? await res.json() : [];
  } catch { S.manifest = []; }
  if (!S.manifest.length) { status(t('ask.nobooks')); return; }
  renderClasses();
  const saved = +localStorage.getItem('khoj.books.class');
  const first = S.manifest.find(m => m.cls === saved) || (S.manifest.length === 1 ? S.manifest[0] : null);
  if (first) pick(first.cls); else status(t('ask.pick'));
})();
