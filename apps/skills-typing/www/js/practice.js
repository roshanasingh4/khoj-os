// The practice screen: a moving tape of text, live speed and accuracy, and the on-screen keyboard.
import { boot, store, t, esc, icon, fmtTime, onLang, titleOf } from './app.js';
import { byId, lessonsFor, weakDrill, starterKeys } from './lessons.js';
import { Session, stars, weakKeys, mergeKeys } from './engine.js';
import { Keyboard } from './keyboard.js';
import { produced, FINGER, leftHand, layoutInfo, planKeys, scheme, transliterate } from './layouts.js';

const $ = (id) => document.getElementById(id);
const q = new URLSearchParams(location.search);
const seg = new Intl.Segmenter(undefined, { granularity: 'grapheme' });

let lesson, session, kb, timer = null, units2cluster = [], clusterEls = [], phon = null, lastCur = -1;
// Backspace does nothing here (a wrong key never moves on). The first press says so: 'no', then 'show', then 'done'.
let bksp = 'no';

function pickLesson(learner) {
  if (q.get('weak')) {
    const layout = q.get('weak');
    const weak = weakKeys(learner.keys[layout]).map(w => w.c);
    const d = weakDrill(layout, weak.length ? weak : starterKeys(layout));
    const base = { id: 'weak-' + layout, layout, kind: 'drill', stage: 'weak', title: { key: 'weak.title' } };
    if (typeof d === 'string') return { ...base, text: d };
    return { ...base, words: d.words, text: d.words.map(w => w.roman).join(' ') };
  }
  return byId(q.get('lesson')) || lessonsFor('en')[0];
}

function title(l) { return titleOf(l.title); }
const info = () => layoutInfo(lesson.layout);
/** The layout keys are read in: the lesson's own for InScript, English letters for English and phonetic. */
const keyLayout = () => (info().method === 'inscript' ? lesson.layout : 'en');

function build() {
  session = new Session({ layout: lesson.layout, text: lesson.text, minutes: lesson.minutes || 0 });
  // For the tests: the session, the lesson, the keys still to press, and the text the key presses made.
  window.__skills = { session, lesson, keysFor: () => keySequence(), typed: '' };
  lastCur = -1;
  $('tape').innerHTML = '';
  $('tape').className = 'sk-tape';
  $('result').hidden = true;
  $('stage').hidden = false;
  if (lesson.words) buildPhonetic(); else buildPlain();
  kb = new Keyboard($('kb'), keyLayout());
  $('kb').lang = info().method === 'inscript' ? info().lang : 'en';
  update();
  clearInterval(timer);
  timer = setInterval(() => { session.tick(); if (session.done) finish(); else updateStats(); }, 250);
}

// Clusters (what you see as one letter) for English and InScript; units are code points within them.
function buildPlain() {
  phon = null;
  units2cluster = [];
  const frag = document.createDocumentFragment();
  clusterEls = [];
  let u = 0;
  for (const { segment } of seg.segment(lesson.text)) {
    const span = document.createElement('span');
    span.className = segment === ' ' ? 'sk-c sk-sp' : 'sk-c';
    span.textContent = segment;
    const n = Array.from(segment.normalize('NFD')).length;
    for (let i = 0; i < n; i++) units2cluster[u++] = clusterEls.length;
    clusterEls.push(span);
    frag.append(span);
  }
  $('tape').append(frag);
  $('tape').classList.toggle('is-deva', info().method === 'inscript');
  $('tape').lang = info().method === 'inscript' ? info().lang : 'en';
}

// Phonetic: each word shows its Devanagari above the roman letters to type.
function buildPhonetic() {
  phon = { roman: [], words: [] };
  const frag = document.createDocumentFragment();
  lesson.words.forEach((w, wi) => {
    if (wi) {
      const sp = document.createElement('span');
      sp.className = 'sk-c sk-sp sk-ph-gap';
      sp.textContent = ' ';
      phon.roman.push(sp);
      frag.append(sp);
    }
    const box = document.createElement('span');
    box.className = 'sk-ph-word';
    box.innerHTML = `<span class="sk-ph-deva" lang="${w.lang || 'hi'}">${esc(w.deva)}</span><span class="sk-ph-roman"></span>`;
    const rom = box.lastChild;
    for (const ch of w.roman) {
      const c = document.createElement('span');
      c.className = 'sk-c';
      c.textContent = ch;
      rom.append(c);
      phon.roman.push(c);
      phon.words.push(box);
    }
    frag.append(box);
  });
  $('tape').append(frag);
  $('tape').classList.add('is-phonetic');
  clusterEls = phon.roman;
  units2cluster = phon.roman.map((_, i) => i);
}

function keySequence() {
  // One entry per key press from here on; a key may type several code points (len).
  const plan = planKeys(session.layout, session.units), out = [];
  for (let i = session.pos; i < plan.length; i += plan[i]?.len || 1) out.push(plan[i]);
  return out;
}

function update() {
  const cur = session.done ? clusterEls.length : units2cluster[session.pos] ?? clusterEls.length;
  // Only touch the clusters that changed since the last key.
  const from = Math.max(0, Math.min(lastCur, cur) - 1), to = Math.min(clusterEls.length - 1, Math.max(lastCur, cur) + 1);
  for (let i = lastCur < 0 ? 0 : from; i <= (lastCur < 0 ? clusterEls.length - 1 : to); i++) {
    const el = clusterEls[i];
    el.classList.toggle('is-done', i < cur);
    el.classList.toggle('is-cur', i === cur);
  }
  lastCur = cur;
  if (phon) {
    document.querySelectorAll('.sk-ph-word.is-cur').forEach(w => w.classList.remove('is-cur'));
    const w = phon.words[session.pos];
    if (w) w.classList.add('is-cur');
    for (let i = 0; i < session.pos; i++) phon.words[i]?.classList.add('is-done');
    const typed = currentWordTyped();
    $('preview').textContent = typed ? transliterate(typed, info().lang) : '';
    $('preview').lang = info().lang;
    $('preview').hidden = !typed;
  }
  // Keep the current letter at the caret: the tape slides left as you type.
  const el = clusterEls[Math.min(cur, clusterEls.length - 1)];
  if (el) {
    const box = $('tape-window').getBoundingClientRect();
    const x = el.offsetLeft; // #tape is the only positioned box, so this is the offset within the tape
    $('tape').style.transform = `translateX(${Math.round(box.width * 0.38 - x)}px)`;
  }
  const next = session.done ? null : session.nextKey;
  kb.show(next);
  const fh = $('finger');
  if (next) {
    const f = FINGER[next.code];
    fh.innerHTML = `<span class="sk-dot f-${f}"></span>${esc(t('practice.finger', { finger: t('finger.' + f) }))}`
      + (next.shift ? ` <span class="sk-sep"></span>${esc(t('practice.shift', { side: t(leftHand(next.code) ? 'side.right' : 'side.left') }))}` : '');
  } else fh.textContent = '';
  updateStats();
}

function currentWordTyped() {
  let i = session.pos, s = '';
  while (i > 0 && session.units[i - 1] !== ' ') { i--; s = session.units[i] + s; }
  return s;
}

function updateStats() {
  const st = session.stats();
  $('st-wpm').textContent = session.started === null ? '0' : Math.round(st.wpm);
  $('st-acc').textContent = Math.round(st.accuracy) + '%';
  if (lesson.minutes) {
    $('st-time-label').textContent = t('practice.left');
    $('st-time').textContent = fmtTime(session.remaining() / 1000);
    $('bar').style.setProperty('--k-fill', `${100 * (1 - session.remaining() / (lesson.minutes * 60000))}%`);
  } else {
    $('st-time-label').textContent = t('practice.time');
    $('st-time').textContent = fmtTime(st.seconds);
    $('bar').style.setProperty('--k-fill', `${(100 * session.pos) / session.units.length}%`);
  }
  $('hint').hidden = session.started !== null && bksp !== 'show';
}

function hintText() {
  return bksp === 'show' ? t('practice.nobksp') : t('practice.ready') + (info().method === 'inscript' ? ' ' + t('practice.ime.x', { language: t('lang.' + info().lang) }) : '');
}

function onKey(e) {
  if (session.done || e.ctrlKey || e.altKey || e.metaKey || document.querySelector('dialog[open]')) return;
  if (e.key === 'Tab' || e.key === 'Escape' || e.key === 'Shift' || e.key === 'CapsLock') return;
  if (e.key === 'Backspace') { // nothing to undo: a wrong key never moves on
    e.preventDefault();
    if (bksp === 'no') { bksp = 'show'; $('hint').textContent = hintText(); $('hint').hidden = false; }
    return;
  }
  const text = produced(keyLayout(), e);
  if (text == null) return;
  e.preventDefault();
  if (bksp === 'show') { bksp = 'done'; $('hint').textContent = hintText(); }
  const r = session.input(text);
  if (r === 'ok') window.__skills.typed += text;
  if (r === 'ignored') { if (session.done) finish(); return; }
  kb.flash(e.code, r === 'ok');
  if (r === 'wrong') {
    const el = clusterEls[units2cluster[session.pos]];
    if (el) { el.classList.remove('is-miss'); void el.offsetWidth; el.classList.add('is-miss'); }
  }
  update();
  if (session.done) finish();
}

function finish() {
  clearInterval(timer);
  if (!$('result').hidden) return;
  const st = session.stats();
  const s = stars(st, lesson.kind);
  if (lesson.stage !== 'weak') store.recordLesson(lesson, st, s);
  else store.update(l => { l.keys[lesson.layout] = mergeKeys(l.keys[lesson.layout] || {}, st.keys); });
  const cert = lesson.kind === 'timed' && st.accuracy >= 90 && st.seconds >= 55;
  const missed = Object.entries(st.keys).filter(([c, v]) => v.e > 0 && c !== ' ').sort((a, b) => b[1].e - a[1].e).slice(0, 8);
  const list = lessonsFor(lesson.layout);
  const next = list[list.findIndex(l => l.id === lesson.id) + 1];
  const r = $('result');
  r.dataset.wpm = st.wpm.toFixed(3);
  r.dataset.accuracy = st.accuracy.toFixed(3);
  r.dataset.correct = st.correct;
  r.dataset.wrong = st.wrong;
  r.dataset.ms = Math.round(st.seconds * 1000);
  r.innerHTML = `<div class="sk-result">
      <p class="sk-result-kicker">${esc(lesson.kind === 'timed' ? t('result.timed') : t('result.title'))}</p>
      <div class="sk-result-nums">
        <p><span class="sk-big" data-out="wpm">${Math.round(st.wpm)}</span><span class="sk-big-unit">${esc(t('result.wpm'))}</span></p>
        <p><span class="sk-big" data-out="acc">${Math.round(st.accuracy)}%</span><span class="sk-big-unit">${esc(t('result.acc'))}</span></p>
      </div>
      <p class="sk-stars" aria-label="${esc(t('lesson.stars', { n: s }))}">${[1, 2, 3].map(i => `<span class="${i <= s ? 'on' : ''}">★</span>`).join('')}</p>
      <p class="sk-result-meta">${esc(t('result.errors', { n: st.wrong }))}, ${esc(t('result.time', { t: fmtTime(st.seconds) }))}</p>
      ${st.accuracy < 90 ? `<p class="sk-result-note">${esc(t('result.low'))}</p>` : ''}
      ${missed.length ? `<div class="sk-missed"><span>${esc(t('result.missed'))}</span>${missed.map(([c]) => `<kbd class="sk-kbd" lang="${info().method === 'inscript' ? info().lang : 'en'}">${esc(c)}</kbd>`).join('')}</div>` : ''}
      ${cert ? `<p class="sk-result-cert">${icon('check')} ${esc(t('result.cert'))} · <a href="certificate.html?layout=${lesson.layout}">${esc(t('result.cert.view'))}</a></p>` : ''}
      <div class="sk-result-actions">
        <a class="k-btn" href="./?layout=${lesson.layout}">${esc(t('result.home'))}</a>
        <button class="k-btn" id="again">${esc(t('result.again'))}</button>
        ${next && st.accuracy >= 90 ? `<a class="k-btn k-btn--primary" id="next" href="practice.html?lesson=${next.id}">${esc(t('result.next'))}</a>` : ''}
      </div></div>`;
  $('stage').hidden = true;
  r.hidden = false;
  $('again').addEventListener('click', () => build());
  (document.getElementById('next') || $('again')).focus();
}

function chart() {
  const { lang } = info();
  const s = scheme(lang);
  // Tamil n is ந or ன by place in the word: the chart shows both.
  const shown = (r, d) => (s.tamil && r === 'n' ? 'ந ன' : Array.isArray(d) ? d[0] : d);
  const row = (o) => Object.entries(o).map(([r, d]) => `<span class="sk-chart-cell"><b lang="${lang}">${esc(shown(r, d))}</b>${esc(r)}</span>`).join('');
  return `<div class="sk-chart">${row(s.vow)}${row(s.cons)}${row(s.mark)}</div>`;
}

function draw() {
  $('title').textContent = title(lesson);
  $('back').textContent = t('practice.back');
  $('back').href = `./?layout=${lesson.layout}`;
  $('hint').textContent = hintText();
  $('lbl-wpm').textContent = t('practice.wpm');
  $('lbl-acc').textContent = t('practice.acc');
  $('restart').textContent = t('practice.restart');
  const ch = $('chart');
  ch.hidden = info().method !== 'phonetic';
  if (!ch.hidden) ch.innerHTML = `<summary>${esc(t('practice.phonetic.chart'))}</summary>${chart()}`;
  if (session) update();
}

(async () => {
  const learner = await boot('typing');
  lesson = pickLesson(learner);
  document.title = title(lesson);
  build();
  draw();
  onLang(draw);
  addEventListener('keydown', onKey);
  $('restart').addEventListener('click', (e) => { build(); e.currentTarget.blur(); });
  addEventListener('resize', () => session && update());
})();
