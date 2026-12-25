// Read aloud: the reading coach. A child picks something to read, reads it out loud, and the coach on this computer
// follows along word by word, then says how it went, kindly. Screens: #/ (choose), #/read/<item> (read),
// #/book/<class>/<file> (a chapter of a school book on this computer), #/progress, #/credits.

import { t, uiLang, loadStrings, applyAll, langName, bcp47, LANGUAGES } from './i18n.js';
import * as coach from './coach.js';
import { Mic } from './mic.js';
import { say, hush, canSpeak } from './voice.js';
import { lineChart } from './chart.js';

let K = null; // the OS runtime (/shared/khoj-os.js), when it is there
try { K = await import('/shared/khoj-os.js'); } catch { /* the page still works on its own */ }

const LEVELS = ['letters', 'words', 'sentences', 'paragraph', 'story'];
const GRID_LEVELS = new Set(['letters', 'words']);
const PREFS = 'khoj.reading.v1';
const app = document.getElementById('app');
const live = document.getElementById('live');

const S = {
  ui: uiLang(),
  status: null,
  index: null,
  items: new Map(),
  prefs: loadPrefs(),
  shelf: null,
};

function loadPrefs() {
  try { return { lang: null, level: 'story', keep: false, ...JSON.parse(localStorage.getItem(PREFS) || '{}') }; } catch { return { lang: null, level: 'story', keep: false }; }
}
function savePrefs() { try { localStorage.setItem(PREFS, JSON.stringify(S.prefs)); } catch { /* private mode */ } }

const h = (s) => String(s ?? '').replace(/[&<>"']/g, c => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[c]));
const icon = (name, cls = '') => `<svg class="rc-ic ${cls}" aria-hidden="true"><use href="img/icons.svg#${name}"/></svg>`;
const announce = msg => { live.textContent = ''; requestAnimationFrame(() => { live.textContent = msg; }); };
const num = n => new Intl.NumberFormat(bcp47(S.ui) + '-u-nu-latn', { maximumFractionDigits: 0 }).format(n);
const readLang = () => S.prefs.lang || (LANGUAGES.some(l => l.code === S.ui) ? S.ui : 'en');
const listens = lang => !!S.status?.languages?.find(l => l.code === lang)?.listen;
const listensWell = lang => (S.status?.languages?.find(l => l.code === lang)?.quality || 'good') === 'good';

async function loadItem(id) {
  if (S.items.has(id)) return S.items.get(id);
  const lang = id.split('-')[0];
  const res = await fetch(`content/${lang}/${id}.json`, { cache: 'no-cache' });
  if (!res.ok) throw new Error('not_found');
  const item = await res.json();
  S.items.set(id, item);
  return item;
}

// ---------------------------------------------------------------- home

function levelGlyph(level, lang) {
  const g = {
    letters: { en: 'a', hi: 'क', mr: 'क', bn: 'ক', ta: 'க', te: 'క', gu: 'ક', kn: 'ಕ' },
    words: { en: 'cat', hi: 'घर', mr: 'घर', bn: 'ঘর', ta: 'வீடு', te: 'ఇల్లు', gu: 'ઘર', kn: 'ಮನೆ' },
  }[level];
  return g ? g[lang] || g.en : '';
}

async function home() {
  const lang = readLang();
  const level = S.prefs.level;
  const ids = S.index?.languages?.[lang]?.[level] || [];
  const items = await Promise.all(ids.map(id => loadItem(id).catch(() => null)));
  const canListen = listens(lang);
  app.innerHTML = `
    <section class="rc-home">
      <header class="rc-hello">
        <img class="rc-mark" src="img/app.svg" alt="" width="56" height="56">
        <div>
          <h1 class="rc-title">${h(t('home.title'))}</h1>
          <p class="rc-lede">${h(t('home.lede'))}</p>
        </div>
        <a class="k-btn rc-progress-link" href="#/progress">${icon('chart')}<span>${h(t('home.progress'))}</span></a>
      </header>

      <div class="rc-row">
        <h2 class="rc-h2" id="lang-h">${h(t('home.language'))}</h2>
        <div class="rc-langs" role="radiogroup" aria-labelledby="lang-h">
          ${LANGUAGES.map(l => `<button class="rc-lang" role="radio" aria-checked="${l.code === lang}" data-lang="${l.code}" lang="${l.code}">${h(l.name)}${listens(l.code) ? '' : `<span class="k-visually-hidden"> ${h(t('home.lang.nolisten'))}</span>`}</button>`).join('')}
        </div>
        <p class="rc-note ${canListen ? 'is-ok' : ''}">${icon(canListen ? 'ear' : 'speaker')}<span>${h(t(canListen ? (listensWell(lang) ? 'home.listen.yes' : 'home.listen.beta') : 'home.listen.no', { lang: langName(lang) }))}</span></p>
      </div>

      <div class="rc-row">
        <h2 class="rc-h2" id="level-h">${h(t('home.level'))}</h2>
        <ol class="rc-path" aria-labelledby="level-h">
          ${LEVELS.map((lv, i) => `<li><button class="rc-step" aria-pressed="${lv === level}" data-level="${lv}">
            <span class="rc-step-dot" aria-hidden="true">${i + 1}</span>
            <span class="rc-step-name">${h(t('level.' + lv))}</span>
            <span class="rc-step-hint">${h(t('level.' + lv + '.hint'))}</span></button></li>`).join('')}
        </ol>
      </div>

      <div class="rc-shelf" lang="${lang}">
        ${items.filter(Boolean).map(it => card(it)).join('') || `<p class="rc-empty">${h(t('home.empty'))}</p>`}
      </div>

      <div class="rc-books" id="books"></div>

      <footer class="rc-foot">
        <a href="#/credits">${h(t('home.credits'))}</a>
        <span>${h(t('home.privacy'))}</span>
      </footer>
    </section>`;
  app.querySelectorAll('[data-lang]').forEach(b => b.addEventListener('click', () => { S.prefs.lang = b.dataset.lang; savePrefs(); render(); }));
  app.querySelectorAll('[data-level]').forEach(b => b.addEventListener('click', () => { S.prefs.level = b.dataset.level; savePrefs(); render(); }));
  roving(app.querySelector('.rc-langs'), '[role=radio]');
  booksShelf(lang);
}

/** The first letter of a title as the reader sees it (a whole akshara: क्ष, not क). */
function firstLetter(s) {
  const t = String(s || '').replace(/^[^\p{L}]+/u, '');
  try { return [...new Intl.Segmenter(undefined, { granularity: 'grapheme' }).segment(t)][0]?.segment || ''; } catch { return t[0] || ''; }
}

function card(it) {
  const pages = it.pages.length;
  const words = it.pages.reduce((a, p) => a + p.text.split(/\s+/).filter(Boolean).length, 0);
  const glyph = levelGlyph(it.level, it.lang) || firstLetter(it.title);
  const meta = it.level === 'story' || it.level === 'sentences'
    ? t('card.pages', { n: pages }) : t('card.words', { n: words });
  return `<a class="rc-card rc-card--${it.level}" href="#/read/${encodeURIComponent(it.id)}">
    <span class="rc-card-glyph" aria-hidden="true">${h(glyph)}</span>
    <span class="rc-card-text"><span class="rc-card-title">${h(it.title)}</span>
    <span class="rc-card-meta" lang="${S.ui}">${h(meta)}</span></span></a>`;
}

/** Keyboard arrows inside a group of radio buttons. */
function roving(group, sel) {
  if (!group) return;
  group.addEventListener('keydown', e => {
    const all = [...group.querySelectorAll(sel)];
    const i = all.indexOf(document.activeElement);
    if (i < 0) return;
    const d = { ArrowRight: 1, ArrowDown: 1, ArrowLeft: -1, ArrowUp: -1 }[e.key];
    if (!d) return;
    e.preventDefault();
    const n = all[(i + d + all.length) % all.length];
    n.focus(); n.click();
    requestAnimationFrame(() => app.querySelector(`${sel}[aria-checked="true"]`)?.focus());
  });
}

/** School books downloaded on this computer: the language books (English and Hindi), chapter by chapter. */
async function booksShelf(lang) {
  if (lang !== 'en' && lang !== 'hi') return;
  if (!S.shelf) S.shelf = await coach.bookShelf();
  const books = [];
  for (const c of S.shelf) {
    for (const b of c.shelf || []) {
      if ((lang === 'en' && /english/i.test(b.subject)) || (lang === 'hi' && /hindi/i.test(b.subject))) books.push({ cls: c.cls, ...b });
    }
  }
  const box = document.getElementById('books');
  if (!box || !books.length) return;
  box.innerHTML = `<h2 class="rc-h2">${h(t('books.title'))}</h2>
    <p class="rc-lede">${h(t('books.lede'))}</p>
    <div class="rc-booklist">${books.map(b => `<details class="rc-book"><summary><span class="rc-book-cls">${h(t('books.class', { n: b.cls }))}</span> ${h(b.title)}</summary>
      <ul>${(b.chapters || []).map(ch => `<li><a href="#/book/${b.cls}/${encodeURIComponent(ch.file)}">${h(ch.title || t('books.chapter', { n: ch.chapter }))}</a></li>`).join('')}</ul></details>`).join('')}</div>`;
}

// ---------------------------------------------------------------- reading

/** Split a long passage into pages of about max words, at sentence ends. */
function pagesOf(text, max = 55) {
  const sentences = text.replace(/\s+/g, ' ').match(/[^.!?।॥]+[.!?।॥]*["'”’)]*\s*/g) || [text];
  const pages = [];
  let cur = '';
  for (const s of sentences) {
    const n = (cur + s).split(/\s+/).filter(Boolean).length;
    if (cur && n > max) { pages.push(cur.trim()); cur = ''; }
    cur += s;
  }
  if (cur.trim()) pages.push(cur.trim());
  return pages.map(text => ({ text }));
}

function localTokens(text) {
  const out = [];
  text.split('\n').forEach((line, li, lines) => {
    const ws = line.split(/\s+/).filter(Boolean);
    ws.forEach(w => out.push({ t: w }));
    if (li < lines.length - 1 && ws.length && out.length) out[out.length - 1].br = true;
  });
  return out;
}

const R = { item: null, page: 0, tokens: [], reading: null, mic: null, marks: '', current: 0, recUrl: null, state: 'idle', silent: 0 };

async function readScreen(item, page = 0) {
  stopAll();
  R.item = item;
  R.page = Math.max(0, Math.min(page, item.pages.length - 1));
  R.tokens = localTokens(item.pages[R.page].text);
  R.marks = 'p'.repeat(R.tokens.length);
  R.current = -1;
  R.state = 'idle';
  const canListen = listens(item.lang) && Mic.supported();
  const grid = GRID_LEVELS.has(item.level);
  app.innerHTML = `
    <section class="rc-read" data-state="idle">
      <header class="rc-readbar">
        <a class="k-btn k-btn--quiet rc-back" href="#/">${icon('back')}<span>${h(t('read.back'))}</span></a>
        <h1 class="rc-read-title" lang="${item.lang}">${h(item.title)}</h1>
        <span class="rc-pageno k-num">${item.pages.length > 1 ? h(t('read.page', { n: R.page + 1, total: item.pages.length })) : ''}</span>
      </header>
      <div class="rc-sheet">
        <article class="rc-page ${grid ? 'is-grid' : ''} rc-level-${item.level}" lang="${item.lang}" aria-describedby="rc-hint"></article>
      </div>
      <p class="rc-hint" id="rc-hint">${h(t(canListen ? 'read.hint' : 'read.hint.nolisten'))}</p>
      <div class="rc-dock">
        <button class="k-btn rc-tool" data-act="model">${icon('speaker')}<span>${h(t('read.model'))}</span></button>
        <button class="rc-go" data-act="go" ${canListen ? '' : 'hidden'}>
          <span class="rc-go-ring" aria-hidden="true"></span>${icon('mic', 'rc-go-ic')}<span class="rc-go-label">${h(t('read.start'))}</span></button>
        <label class="rc-keep" ${canListen ? '' : 'hidden'}><input type="checkbox" class="k-check" data-act="keep" ${S.prefs.keep ? 'checked' : ''}>
          <span>${h(t('read.keep'))}<small>${h(t('read.keep.note'))}</small></span></label>
      </div>
      <nav class="rc-pager" aria-label="${h(t('read.pages'))}">
        <button class="k-btn k-btn--quiet" data-act="prev" ${R.page === 0 ? 'disabled' : ''}>${icon('chevron-left')}<span>${h(t('read.prev'))}</span></button>
        <button class="k-btn k-btn--quiet" data-act="next" ${R.page >= item.pages.length - 1 ? 'disabled' : ''}><span>${h(t('read.next'))}</span>${icon('chevron-right')}</button>
      </nav>
      <div class="rc-result" hidden></div>
    </section>`;
  drawPage();
  const root = app.querySelector('.rc-read');
  root.querySelector('[data-act=go]').addEventListener('click', () => (R.state === 'listening' ? finish() : begin()));
  root.querySelector('[data-act=model]').addEventListener('click', modelReading);
  root.querySelector('[data-act=keep]')?.addEventListener('change', e => { S.prefs.keep = e.target.checked; savePrefs(); });
  root.querySelector('[data-act=prev]').addEventListener('click', () => go(R.page - 1));
  root.querySelector('[data-act=next]').addEventListener('click', () => go(R.page + 1));
  canSpeak(item.lang).then(ok => { if (!ok) root.querySelector('[data-act=model]').hidden = true; });
}

function go(page) {
  if (R.item.ncert) location.hash = `#/book/${R.item.cls}/${encodeURIComponent(R.item.file)}/${page + 1}`;
  else location.hash = `#/read/${encodeURIComponent(R.item.id)}/${page + 1}`;
}

/** Draw the words of the page. Each word is a button: tap it to hear it. */
function drawPage() {
  const page = app.querySelector('.rc-page');
  page.innerHTML = R.tokens.map((tk, i) => `<button class="rc-w" data-i="${i}" data-m="p">${h(tk.t)}</button>${tk.br ? '<br>' : ' '}`).join('')
    + '<span class="rc-needle" aria-hidden="true"></span>';
  page.querySelectorAll('.rc-w').forEach(b => b.addEventListener('click', () => sayWord(+b.dataset.i)));
  paint();
}

/** Show the marks and move the needle to the word being read. */
function paint() {
  const page = app.querySelector('.rc-page');
  if (!page) return;
  const ws = page.querySelectorAll('.rc-w');
  ws.forEach((w, i) => {
    const m = R.marks[i] || 'p';
    if (w.dataset.m !== m) w.dataset.m = m;
    w.classList.toggle('is-now', i === R.current);
    const tap = t('word.say');
    const lab = { c: t('word.read'), u: t('word.read'), m: t('word.practise'), s: t('word.skipped') }[m];
    w.setAttribute('aria-label', lab ? `${R.tokens[i].t}, ${lab}. ${tap}` : `${R.tokens[i].t}. ${tap}`);
  });
  const needle = page.querySelector('.rc-needle');
  const cur = ws[R.current];
  if (cur && R.state !== 'idle') {
    // Rects, not offsets: a word is an inline box, and its offsetTop can belong to the wrong line.
    const pr = page.getBoundingClientRect(), wr = cur.getClientRects()[0] || cur.getBoundingClientRect();
    const to = `translate(${wr.left - pr.left + wr.width / 2}px, ${wr.bottom - pr.top + 4}px)`;
    if (!needle.classList.contains('is-on')) { // appear under the word, do not glide in from the corner
      needle.style.transition = 'none';
      needle.style.transform = to;
      void needle.offsetWidth;
      needle.style.transition = '';
    } else needle.style.transform = to;
    needle.classList.add('is-on');
    const r = cur.getBoundingClientRect();
    if (r.bottom > innerHeight - 180 || r.top < 80) cur.scrollIntoView({ block: 'center', behavior: matchMedia('(prefers-reduced-motion: reduce)').matches ? 'auto' : 'smooth' });
  } else needle.classList.remove('is-on');
}

async function sayWord(i) {
  const word = R.tokens[i]?.t;
  if (!word) return;
  if (R.mic) R.mic.muted = true; // the coach's own voice is not the child reading
  try { await say(word.replace(/[^\p{L}\p{M}\p{N}'’-]/gu, ''), R.item.lang, { rate: 0.85 }); } catch { announce(t('voice.none')); }
  if (R.mic) setTimeout(() => { if (R.mic) R.mic.muted = false; }, 250);
}

async function modelReading() {
  const btn = app.querySelector('[data-act=model]');
  if (btn.getAttribute('aria-pressed') === 'true') { hush(); return; }
  if (R.state === 'listening') await finish(false);
  const text = R.tokens.map(tk => tk.t).join(' ');
  const starts = [];
  let o = 0;
  for (const tk of R.tokens) { starts.push(o); o += tk.t.length + 1; }
  btn.setAttribute('aria-pressed', 'true');
  btn.querySelector('span').textContent = t('read.model.stop');
  R.state = 'model';
  setState('model');
  try {
    await say(text, R.item.lang, {
      rate: R.item.level === 'story' || R.item.level === 'paragraph' ? 0.9 : 0.8,
      onMark: start => {
        let k = starts.findIndex((s, i) => start >= s && (i === starts.length - 1 || start < starts[i + 1]));
        if (k >= 0) { R.current = k; paint(); }
      },
    });
  } catch { announce(t('voice.none')); }
  btn.setAttribute('aria-pressed', 'false');
  btn.querySelector('span').textContent = t('read.model');
  R.state = 'idle';
  R.current = -1;
  setState('idle');
  paint();
}

function setState(st) {
  const root = app.querySelector('.rc-read');
  if (!root) return;
  root.dataset.state = st;
  const label = root.querySelector('.rc-go-label');
  const go = root.querySelector('[data-act=go]');
  if (label) label.textContent = t(st === 'listening' ? 'read.stop' : st === 'starting' ? 'read.starting' : 'read.start');
  if (go) go.disabled = st === 'starting' || st === 'ending';
  const hint = root.querySelector('.rc-hint');
  if (hint && st === 'listening') hint.textContent = t('read.listening');
}

async function begin() {
  hush();
  R.state = 'starting';
  setState('starting');
  hideResult();
  try {
    const text = R.item.pages[R.page].text;
    R.reading = await coach.Reading.start({ lang: R.item.lang, level: R.item.ncert ? 'paragraph' : R.item.level, text, onLive });
    R.tokens = R.reading.tokens;
    R.marks = 'p'.repeat(R.tokens.length);
    R.current = 0;
    drawPage();
    R.mic = new Mic();
    R.silent = Date.now();
    await R.mic.start({ keep: S.prefs.keep, onPiece: p => R.reading?.push(p), onLevel: level });
    R.state = 'listening';
    setState('listening');
    paint();
    announce(t('read.listening'));
  } catch (e) {
    await stopAll();
    R.state = 'idle';
    setState('idle');
    const key = e?.name === 'NotAllowedError' ? 'error.mic.denied' : e?.name === 'NotFoundError' ? 'error.mic.none'
      : e?.code === 'busy' ? 'error.busy' : e?.code === 'no_model' ? 'error.nomodel' : 'error.start';
    showHint(t(key), true);
  }
}

let lastHeard = 0;
function onLive(l) {
  if (l.error) { finish(); return; }
  if (R.state !== 'listening') return;
  R.marks = l.marks;
  R.current = Math.min(l.current, R.tokens.length - 1);
  if (l.heard !== lastHeard) { lastHeard = l.heard; R.silent = Date.now(); }
  paint();
  if (l.current >= R.tokens.length) setTimeout(() => { if (R.state === 'listening') finish(); }, 700);
  else if (Date.now() - R.silent > 12000) showHint(t('read.stuck'));
}

function level(v) {
  const ring = app.querySelector('.rc-go-ring');
  if (ring) ring.style.setProperty('--lv', v.toFixed(2));
}

function showHint(msg, error = false) {
  const hint = app.querySelector('.rc-hint');
  if (!hint) return;
  hint.textContent = msg;
  hint.classList.toggle('is-error', error);
  announce(msg);
}

async function finish(show = true) {
  if (R.state !== 'listening') return;
  R.state = 'ending';
  setState('ending');
  const mic = R.mic, reading = R.reading;
  R.mic = null;
  await mic?.stop();
  let res = null;
  try { res = await reading?.end(!R.item.practiceOnly); } catch { /* the coach went away */ }
  R.reading = null;
  if (R.recUrl) URL.revokeObjectURL(R.recUrl);
  R.recUrl = mic?.recording() || null;
  mic?.forget();
  R.state = 'idle';
  setState('idle');
  if (res) { R.marks = res.marks; R.current = -1; }
  paint();
  if (show && res) showResult(res.summary);
}

function praise(s) {
  if (s.read === 0) return 'done.none';
  if (s.accuracy >= 0.95) return 'done.great';
  if (s.accuracy >= 0.8) return 'done.good';
  if (s.accuracy >= 0.6) return 'done.ok';
  return 'done.try';
}

function showResult(s) {
  const box = app.querySelector('.rc-result');
  if (!box) return;
  const key = praise(s);
  // The word itself, without the quotes and stops around it ("do…." is practised as "do").
  const bare = w => String(w || '').replace(/^[^\p{L}\p{M}\p{N}]+|[^\p{L}\p{M}\p{N}]+$/gu, '');
  const practise = [...new Set(s.practice.map(i => bare(R.tokens[i]?.t)).filter(Boolean))].slice(0, 8);
  const more = R.page < R.item.pages.length - 1;
  const fluent = !GRID_LEVELS.has(R.item.level) && s.read >= 5;
  box.innerHTML = `
    <div class="rc-done" role="dialog" aria-modal="false" aria-labelledby="rc-done-h">
      <div class="rc-done-sun" aria-hidden="true">${icon('sun-big')}</div>
      <h2 class="rc-done-h" id="rc-done-h">${h(t(key))}</h2>
      ${s.read ? `<p class="rc-done-p">${h(t('done.words', { n: s.correct }))}${fluent ? ' ' + h(t('done.speed', { n: Math.round(s.wcpm) })) : ''}</p>` : `<p class="rc-done-p">${h(t('done.none.p'))}</p>`}
      ${practise.length ? `<div class="rc-practise"><h3 class="rc-h3">${h(t('done.practise'))}</h3>
        <div class="rc-chips" lang="${R.item.lang}">${practise.map(w => `<button class="rc-chip" data-word="${h(w)}">${icon('speaker')}<span>${h(w)}</span></button>`).join('')}</div></div>` : ''}
      <div class="rc-done-acts">
        ${R.recUrl ? `<button class="k-btn" data-act="hear">${icon('headphones')}<span>${h(t('done.hear'))}</span></button>` : ''}
        <button class="k-btn ${more ? '' : 'k-btn--primary'}" data-act="again">${icon('again')}<span>${h(t('done.again'))}</span></button>
        ${more ? `<button class="k-btn k-btn--primary" data-act="on"><span>${h(t('done.next'))}</span>${icon('chevron-right')}</button>`
          : `<a class="k-btn" href="#/">${h(t('done.another'))}</a>`}
      </div>
    </div>`;
  box.hidden = false;
  app.querySelector('.rc-read').classList.add('has-result');
  box.scrollIntoView({ block: 'nearest', behavior: matchMedia('(prefers-reduced-motion: reduce)').matches ? 'auto' : 'smooth' });
  box.querySelectorAll('[data-word]').forEach(b => b.addEventListener('click', async () => {
    try { await say(b.dataset.word, R.item.lang, { rate: 0.8 }); } catch { announce(t('voice.none')); }
  }));
  box.querySelector('[data-act=again]').addEventListener('click', () => { hideResult(); R.marks = 'p'.repeat(R.tokens.length); paint(); begin(); });
  box.querySelector('[data-act=on]')?.addEventListener('click', () => go(R.page + 1));
  box.querySelector('[data-act=hear]')?.addEventListener('click', e => {
    const a = new Audio(R.recUrl);
    e.currentTarget.disabled = true;
    a.onended = () => { e.currentTarget && (e.currentTarget.disabled = false); };
    a.play();
  });
  box.querySelector('.rc-done-h').focus?.();
  announce(t(key));
}

function hideResult() {
  const box = app.querySelector('.rc-result');
  if (box) { box.hidden = true; box.innerHTML = ''; }
  app.querySelector('.rc-read')?.classList.remove('has-result');
}

async function stopAll() {
  hush();
  const mic = R.mic, reading = R.reading;
  R.mic = R.reading = null;
  await mic?.stop();
  reading?.cancel();
  if (R.recUrl) { URL.revokeObjectURL(R.recUrl); R.recUrl = null; } // "Hear myself" is gone when the page changes
}

// ---------------------------------------------------------------- progress

async function progressScreen() {
  stopAll();
  let p;
  try { p = await coach.progress(); } catch { p = null; }
  const recs = p?.records || [];
  const days = p?.days || [];
  const fluent = days.filter(d => d.wcpm > 0);
  const week = new Date(Date.now() - 7 * 864e5).toISOString().slice(0, 10);
  const thisWeek = days.filter(d => d.date >= week);
  const minutes = thisWeek.reduce((a, d) => a + d.minutes, 0);
  const words = days.reduce((a, d) => a + d.words, 0);
  const latest = fluent.length ? fluent[fluent.length - 1].wcpm : null;
  const first = fluent.length > 1 ? fluent[0].wcpm : null;
  const fmtDate = d => new Date(d + 'T12:00:00').toLocaleDateString(bcp47(S.ui) + '-u-nu-latn', { day: 'numeric', month: 'short' });
  app.innerHTML = `
    <section class="rc-prog">
      <header class="rc-readbar">
        <a class="k-btn k-btn--quiet rc-back" href="#/">${icon('back')}<span>${h(t('read.back'))}</span></a>
        <h1 class="rc-read-title">${h(t('prog.title'))}</h1><span></span>
      </header>
      ${recs.length ? `
      <div class="rc-hero-num">
        <p class="rc-hero-v k-num">${latest != null ? num(latest) : '—'}</p>
        <p class="rc-hero-l">${h(t('prog.speed'))}</p>
        ${first != null && latest > first ? `<p class="rc-hero-up">${icon('up')}<span>${h(t('prog.up', { n: num(first) }))}</span></p>` : ''}
      </div>
      <div class="rc-stats">
        <div class="rc-stat"><span class="rc-stat-v k-num">${num(thisWeek.length)}</span><span class="rc-stat-l">${h(t('prog.days', { n: thisWeek.length }))}</span></div>
        <div class="rc-stat"><span class="rc-stat-v k-num">${num(minutes)}</span><span class="rc-stat-l">${h(t('prog.minutes', { n: minutes }))}</span></div>
        <div class="rc-stat"><span class="rc-stat-v k-num">${num(words)}</span><span class="rc-stat-l">${h(t('prog.words', { n: words }))}</span></div>
      </div>
      <div class="rc-chart-box"><h2 class="rc-h2">${h(t('prog.chart'))}</h2><div id="chart"></div></div>
      <p class="rc-lede">${h(t('prog.explain'))}</p>
      <div class="rc-erase"><button class="k-btn k-btn--quiet" data-act="erase">${icon('trash')}<span>${h(t('prog.erase'))}</span></button></div>`
    : `<div class="rc-empty-big"><img src="img/app.svg" alt="" width="72" height="72"><h2 class="rc-h2">${h(t('prog.empty'))}</h2><p class="rc-lede">${h(t('prog.empty.p'))}</p><a class="k-btn k-btn--primary" href="#/">${h(t('prog.start'))}</a></div>`}
    </section>`;
  if (fluent.length) {
    document.getElementById('chart').append(lineChart(fluent.map(d => ({ date: d.date, value: d.wcpm })), {
      fmtDate, fmtValue: v => num(v), label: t('prog.chart.label'), tableCaption: t('prog.chart'),
    }));
  } else if (recs.length) {
    document.getElementById('chart').innerHTML = `<p class="rc-lede">${h(t('prog.chart.none'))}</p>`;
  }
  app.querySelector('[data-act=erase]')?.addEventListener('click', async () => {
    const ok = K?.confirm ? await K.confirm({ title: t('prog.erase.title'), body: t('prog.erase.body'), ok: t('prog.erase.ok'), cancel: t('cancel'), danger: true })
      : window.confirm(t('prog.erase.body'));
    if (!ok) return;
    try { await coach.eraseProgress(); announce(t('prog.erased')); } catch { announce(t('error.start')); }
    render();
  });
}

// ---------------------------------------------------------------- credits

async function credits() {
  stopAll();
  const lang = readLang();
  const ids = Object.values(S.index?.languages?.[lang] || {}).flat();
  const items = (await Promise.all(ids.map(id => loadItem(id).catch(() => null)))).filter(Boolean);
  const seen = new Map();
  for (const it of items) for (const s of it.attribution?.sources || (it.attribution?.url ? [it.attribution] : [])) if (s.url && !seen.has(s.url)) seen.set(s.url, s);
  app.innerHTML = `
    <section class="rc-credits">
      <header class="rc-readbar">
        <a class="k-btn k-btn--quiet rc-back" href="#/">${icon('back')}<span>${h(t('read.back'))}</span></a>
        <h1 class="rc-read-title">${h(t('credits.title'))}</h1><span></span>
      </header>
      <p class="rc-lede">${h(t('credits.lede'))}</p>
      <ul class="rc-credit-list" lang="${lang}">${[...seen.values()].map(s => `<li><b>${h(s.title)}</b>
        <span lang="${S.ui}">${h(t('credits.by', { names: (s.authors || []).join(', ') }))}${s.illustrators?.length ? '; ' + h(t('credits.art', { names: s.illustrators.join(', ') })) : ''}${s.translators?.length ? '; ' + h(t('credits.tr', { names: s.translators.join(', ') })) : ''}.
        ${h(s.publisher || 'Pratham Books')}, ${h(s.licence || 'CC BY 4.0')} (${h((s.licence_url || 'https://creativecommons.org/licenses/by/4.0/').replace(/^https?:\/\//, ''))}). ${h((s.url || '').replace(/^https?:\/\//, ''))}</span></li>`).join('')}</ul>
      <p class="rc-lede">${h(t('credits.letters'))}</p>
    </section>`;
}

// ---------------------------------------------------------------- NCERT chapter

async function bookScreen(cls, file, page) {
  let entries;
  try { entries = await coach.bookChapter(cls, file); } catch { entries = []; }
  const text = entries.map(e => e.text).join(' ').trim();
  if (!text) { app.innerHTML = `<section class="rc-home"><p class="rc-empty">${h(t('books.missing'))}</p><a class="k-btn" href="#/">${h(t('read.back'))}</a></section>`; return; }
  const lang = /[\u0900-\u097F]/.test(text) ? 'hi' : 'en';
  const title = entries[0]?.chapter_title || entries[0]?.title || file;
  readScreen({ ncert: true, cls, file, id: `book-${cls}-${file}`, lang, level: 'paragraph', title, pages: pagesOf(text) }, page);
}

// ---------------------------------------------------------------- router

async function render() {
  const parts = location.hash.replace(/^#\/?/, '').split('/').map(decodeURIComponent);
  try {
    if (parts[0] === 'read' && parts[1]) await readScreen(await loadItem(parts[1]), (+parts[2] || 1) - 1);
    else if (parts[0] === 'book' && parts[1] && parts[2]) await bookScreen(+parts[1], parts[2], (+parts[3] || 1) - 1);
    else if (parts[0] === 'progress') await progressScreen();
    else if (parts[0] === 'credits') await credits();
    else { await stopAll(); await home(); }
  } catch {
    app.innerHTML = `<section class="rc-home"><p class="rc-empty">${h(t('error.notfound'))}</p><a class="k-btn" href="#/">${h(t('read.back'))}</a></section>`;
  }
  applyAll(app);
  document.title = t('app.name');
  K?.setTitle?.(t('app.name'));
  if (!location.hash.startsWith('#/read') && !location.hash.startsWith('#/book')) window.scrollTo(0, 0);
}

async function start() {
  await loadStrings(S.ui);
  try { S.status = await coach.status(); } catch { S.status = null; }
  try { S.index = await (await fetch('content/index.json', { cache: 'no-cache' })).json(); } catch { S.index = { languages: {} }; }
  K?.onLang?.(async l => { if (l !== S.ui) { S.ui = l; await loadStrings(l); render(); } });
  addEventListener('hashchange', render);
  addEventListener('pagehide', () => { stopAll(); });
  addEventListener('keydown', e => {
    if (e.key === ' ' && e.target === document.body && app.querySelector('[data-act=go]:not([hidden])')) { e.preventDefault(); app.querySelector('[data-act=go]').click(); }
  });
  document.body.classList.add('is-ready');
  render();
}

start();
