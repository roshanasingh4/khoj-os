// Khoj OS welcome tour: a trail of short, hands-on stops for someone using a computer for the first time.
// Each step shows a picture of the gesture, says what to do (khoj-tts, silent if it isn't there), points at the
// target with the Khoj needle, and moves on by itself when the child has done it. Every step has a keyboard way
// through and a Skip button, so nobody gets stuck.
//
// URL: /tour/ (the trail), ?module=<id> (start a stop), ?from=setup (opened by first-boot setup; "Skip for now"
// and the end go to the home screen). Progress: localStorage['khoj.tour'] (stops done, finished). The names the
// child types stay in sessionStorage, so the next child on a shared lab computer doesn't see them.

import { t, addStrings, getLang, setLang, onLang, applyI18n, getState, onState, minutesLeft, formatDate, formatDuration, motionOK } from '/shared/khoj-os.js';
import { STRINGS } from './lib/strings.js';
import { say, stop, sfx, setVoice, setSound, voiceOn, soundOn, onVoice } from './lib/voice.js';
import { wallpaper, sprite, tile, needle, ic, pictogram, badge, SUN } from './lib/art.js';
import { pointerSteps } from './lib/mouse.js';
import { keyboardSteps } from './lib/keyboard.js';
import { osSteps } from './lib/desk.js';
import { safetySteps } from './lib/safety.js';

addStrings(STRINGS);
addStrings({
  en: { 'map.next.say': 'Well done! Press the big blue button for the next stop.', 'map.next': 'Next stop: {name}' },
  hi: { 'map.next.say': 'शाबाश! अगले पड़ाव के लिए बड़ा नीला बटन दबाओ।', 'map.next': 'अगला पड़ाव: {name}' },
});

const $ = id => document.getElementById(id);
const PROGRESS_KEY = 'khoj.tour';
const NAMES_KEY = 'khoj.tour.names';
const FROM_KEY = 'khoj.tour.from';

/* ---------- The stops ---------- */
const MODULES = [
  { id: 'mouse', tile: 'mouse', steps: () => pointerSteps('mouse') },
  { id: 'touchpad', tile: 'touchpad', steps: () => pointerSteps('pad'), note: 'map.laptops' },
  { id: 'keyboard', tile: 'keyboard', steps: () => keyboardSteps() },
  { id: 'os', tile: 'os', steps: () => osSteps() },
  { id: 'safety', tile: 'safety', steps: () => safetySteps() },
];
const STOPS = MODULES.map(m => m.id);
// Where each stop sits on the wallpaper (its 1366 × 768 frame): a path climbing the ridges to the sun.
const STOP_AT = { mouse: [560, 652], touchpad: [700, 586], keyboard: [842, 626], os: [930, 520], safety: [1150, 470], finish: [SUN.x, SUN.y] };

/* ---------- Progress ---------- */
function load() {
  try { const p = JSON.parse(localStorage.getItem(PROGRESS_KEY) || '{}'); return { done: [], finished: false, ...p }; } catch (_) { return { done: [], finished: false }; }
}
let progress = load();
function save() {
  progress.done = STOPS.filter(s => progress.done.includes(s));
  progress.finished = STOPS.every(s => progress.done.includes(s));
  if (progress.finished && !progress.finishedAt) progress.finishedAt = new Date().toISOString().slice(0, 10);
  localStorage.setItem(PROGRESS_KEY, JSON.stringify({ v: 1, done: progress.done, finished: progress.finished, finishedAt: progress.finishedAt || null }));
}
const names = (() => { try { return JSON.parse(sessionStorage.getItem(NAMES_KEY) || '{}'); } catch (_) { return {}; } })();
function setName(kind, v) { names[kind] = v; sessionStorage.setItem(NAMES_KEY, JSON.stringify(names)); }

const params = new URLSearchParams(location.search);
if (params.get('from') === 'setup') sessionStorage.setItem(FROM_KEY, 'setup');
const fromSetup = () => sessionStorage.getItem(FROM_KEY) === 'setup';

/* ---------- Announcements ---------- */
function announce(msg, now = false) {
  const el = $(now ? 'live-now' : 'live');
  el.textContent = '';
  setTimeout(() => { el.textContent = msg; }, 30);
}
const lang = () => getLang();
function speak(text) { return say(text, lang()); }

/* ---------- Tool buttons (language, sounds, voice) ---------- */
function tools(host) {
  host.innerHTML = `
    <button class="t-chip" type="button" data-tool="lang" lang="${lang() === 'hi' ? 'en' : 'hi'}">${ic('globe')}<span></span></button>
    <button class="t-icon" type="button" data-tool="voice"></button>
    <button class="t-icon" type="button" data-tool="sound"></button>`;
  paintTools(host);
  host.addEventListener('click', e => {
    const b = e.target.closest('[data-tool]');
    if (!b) return;
    sfx.tick();
    if (b.dataset.tool === 'lang') setLang(lang() === 'hi' ? 'en' : 'hi');
    if (b.dataset.tool === 'voice') { setVoice(!voiceOn()); paintAllTools(); if (voiceOn()) replay(); }
    if (b.dataset.tool === 'sound') { setSound(!soundOn()); paintAllTools(); sfx.pop(); }
  });
}
function paintTools(host) {
  const l = host.querySelector('[data-tool="lang"]');
  l.querySelector('span').textContent = t('ui.lang');
  l.setAttribute('aria-label', t('ui.lang.label'));
  l.lang = lang() === 'hi' ? 'en' : 'hi';
  const v = host.querySelector('[data-tool="voice"]');
  v.innerHTML = ic(voiceOn() ? 'replay' : 'voiceoff');
  v.setAttribute('aria-label', t(voiceOn() ? 'ui.voice.on' : 'ui.voice.off'));
  v.setAttribute('aria-pressed', String(voiceOn()));
  const s = host.querySelector('[data-tool="sound"]');
  s.innerHTML = ic(soundOn() ? 'music' : 'musicoff');
  s.setAttribute('aria-label', t(soundOn() ? 'ui.sound.on' : 'ui.sound.off'));
  s.setAttribute('aria-pressed', String(soundOn()));
}
function paintAllTools() { paintTools($('map-tools')); paintTools($('play-tools')); }

/* ---------- Views ---------- */
let view = null;
let justDone = null;      // the stop finished just now, for its check mark's pop
function show(name) {
  for (const v of ['map', 'play', 'finish']) $(v).hidden = v !== name;
  view = name;
  document.documentElement.dataset.view = name;
}
function swap(fn) {
  if (document.startViewTransition && motionOK() && view) {
    const vt = document.startViewTransition(fn);
    vt.ready.catch(() => {});
    vt.finished.catch(() => {});
    return vt.updateCallbackDone.catch(() => {});
  }
  fn();
  return Promise.resolve();
}

/* ---------- The trail ---------- */
function nextStop() { return STOPS.find(s => !progress.done.includes(s)) || null; }

function renderMap({ cheer = false } = {}) {
  stopStep();
  const next = nextStop();
  const started = progress.done.length > 0;
  $('map-go').innerHTML = `${ic('play')}<span>${t(!started ? 'map.start' : next ? 'map.continue' : 'map.again')}</span>`;
  $('map-leave').innerHTML = `${ic('home')}<span>${t(fromSetup() ? 'map.skip' : 'map.home')}</span>`;
  $('map-meta').textContent = next && started ? t('map.next', { name: t(`mod.${next}`) }) : t('map.minutes');
  const stops = [...STOPS, 'finish'];
  $('map-stops').innerHTML = stops.map(s => {
    const done = s === 'finish' ? progress.finished : progress.done.includes(s);
    const current = s === (next || 'finish');
    const m = MODULES.find(x => x.id === s);
    return `<button type="button" class="stop ${done ? 'is-done' : ''} ${current ? 'is-current' : ''}" data-stop="${s}"
        ${current ? 'aria-current="step"' : ''} aria-label="${t(`mod.${s}`)}${done ? `, ${t('map.done')}` : ''}">
      <span class="stop-tile">${tile(s === 'finish' ? 'finish' : m.tile)}${done ? `<span class="stop-check">${ic('check')}</span>` : ''}</span>
      <span class="stop-name">${t(`mod.${s}`)}${m?.note ? `<small>${t(m.note)}</small>` : ''}</span>
    </button>`;
  }).join('');
  placeStops();
  drawTrail();
  if (cheer && justDone) $('map-stops').querySelector(`[data-stop="${justDone}"]`)?.classList.add('just-done');
}

// Stops sit on the wallpaper, which is cropped to fill the screen, so place them through the SVG's own transform.
function placeStops() {
  const svg = $('map-trail');
  const m = svg.getScreenCTM();
  if (!m) return;
  const pt = svg.createSVGPoint();
  const box = $('map').getBoundingClientRect();
  for (const b of $('map-stops').querySelectorAll('.stop')) {
    const [x, y] = STOP_AT[b.dataset.stop];
    pt.x = x; pt.y = y;
    const p = pt.matrixTransform(m);
    b.style.left = `${p.x - box.left}px`;
    b.style.top = `${p.y - box.top}px`;
  }
}
function drawTrail() {
  const pts = [...STOPS, 'finish'].map(s => STOP_AT[s]);
  let d = `M${pts[0][0] - 220} ${pts[0][1] + 140} Q ${pts[0][0] - 120} ${pts[0][1] + 20} ${pts[0][0]} ${pts[0][1]}`;
  for (let i = 1; i < pts.length; i++) {
    const [x0, y0] = pts[i - 1], [x1, y1] = pts[i];
    const mx = (x0 + x1) / 2, my = Math.min(y0, y1) - 34;
    d += ` Q ${mx} ${my} ${x1} ${y1}`;
  }
  const doneCount = progress.done.length;
  $('map-trail').innerHTML = `<path d="${d}" class="trail-base"/><path d="${d}" class="trail-dash" pathLength="100"/>
    <path d="${d}" class="trail-done" pathLength="100" style="stroke-dasharray:${doneCount ? (doneCount / STOPS.length) * 100 : 0} 100"/>`;
}

async function openMap({ cheer = false } = {}) {
  await swap(() => { show('map'); renderMap({ cheer }); });
  history.replaceState(null, '', location.pathname);
  $('map-title').focus({ preventScroll: true });
  if (cheer) { sfx.ok(); speak(t('map.next.say')); } else speak(t('map.say'));
}

$('map-go').addEventListener('click', () => {
  sfx.tick();
  const next = nextStop();
  if (!next && progress.finished && progress.done.length) { progress.done = []; progress.finishedAt = null; save(); openModule(STOPS[0]); return; }
  openModule(next || 'finish');
});
$('map-leave').addEventListener('click', leave);
$('map-stops').addEventListener('click', e => {
  const b = e.target.closest('[data-stop]');
  if (!b) return;
  sfx.tick();
  openModule(b.dataset.stop);
});
addEventListener('resize', () => { if (view === 'map') placeStops(); });

function leave() {
  stop();
  sessionStorage.removeItem(FROM_KEY);
  location.assign('/');
}

/* ---------- Steps ---------- */
let mod = null;           // { id, steps }
let stepIx = 0;
let cleanup = [];
let stepDone = false;
let advanceTimer = 0;
let guideTarget = null;
let guideRaf = 0;

function openModule(id) {
  if (id === 'finish') { openFinish(); return; }
  const m = MODULES.find(x => x.id === id);
  if (!m) { openMap(); return; }
  mod = { id, tile: m.tile, steps: m.steps() };
  stepIx = 0;
  swap(() => { show('play'); renderStep(); }).then(() => focusStep());
}

function stopStep() {
  clearTimeout(advanceTimer);
  for (const fn of cleanup.splice(0)) { try { fn(); } catch (_) { /* keep going */ } }
  point(null);
  $('cheer').className = 'cheer';
  $('stage').className = 'stage';
}

function renderStep() {
  stopStep();
  const step = mod.steps[stepIx];
  stepDone = false;
  document.documentElement.dataset.step = `${mod.id}.${step.id}`;
  $('play').dataset.step = `${mod.id}.${step.id}`;
  $('play-tile').innerHTML = tile(mod.tile);
  $('play-mod').textContent = t(`mod.${mod.id}`);
  $('play-dots').innerHTML = mod.steps.map((_, i) => `<li class="${i < stepIx ? 'is-done' : i === stepIx ? 'is-now' : ''}" ${i === stepIx ? 'aria-current="step"' : ''}><span class="k-visually-hidden">${i === stepIx ? t('ui.step', { n: i + 1, total: mod.steps.length }) : ''}</span></li>`).join('');
  $('play-dots').setAttribute('aria-label', t('ui.step', { n: stepIx + 1, total: mod.steps.length }));
  $('play-pic').innerHTML = pictogram(step.pic);
  $('step-title').textContent = t(step.title);
  $('step-line').textContent = t(step.say);
  $('play-next').disabled = !step.free;
  $('play-back').hidden = stepIx === 0;
  const stage = $('stage');
  stage.innerHTML = '';
  stage.dataset.kind = step.kind || '';
  const ctx = makeCtx(stage, step);
  try {
    const off = step.run(ctx);
    if (typeof off === 'function') cleanup.push(off);
  } catch (err) {
    console.error('step failed', step.id, err);
  }
  applyI18n($('play'));
  announce(`${t(step.title)}. ${t(step.say)}`);
  speak(t(step.say));
}

function focusStep() {
  const step = mod?.steps[stepIx];
  if ($('stage').contains(document.activeElement)) return;   // a step focused its own field
  if (step?.focus === 'stage') $('stage').focus({ preventScroll: true });
  else $('step-title').focus({ preventScroll: true });
}

function makeCtx(stage, step) {
  const ctx = {
    stage, t, lang, sfx, names, setName, announce,
    on(el, type, fn, opts) { el.addEventListener(type, fn, opts); cleanup.push(() => el.removeEventListener(type, fn, opts)); },
    later(fn, ms) { const id = setTimeout(fn, ms); cleanup.push(() => clearTimeout(id)); return id; },
    every(fn, ms) { const id = setInterval(fn, ms); cleanup.push(() => clearInterval(id)); return id; },
    point,
    say: text => speak(text),
    good(el) { sfx.ok(); if (el) burst(el); },
    bad(el, text) {
      sfx.no();
      if (el) { el.classList.remove('is-shake'); void el.offsetWidth; el.classList.add('is-shake'); }
      if (text) { speak(text); announce(text, true); }
    },
    hint() {
      const p = $('play-pic').firstElementChild;
      if (!p) return;
      p.classList.remove('is-hint'); void p.offsetWidth; p.classList.add('is-hint');
    },
    done(opts = {}) { if (!stepDone) complete(step, opts); },
    get state() { return getState(); },
    minutesLeft: () => minutesLeft(getState()),
    formatDuration,
    onCleanup(fn) { cleanup.push(fn); },
  };
  return ctx;
}

const CHEERS = ['ui.well', 'ui.great', 'ui.super'];
function complete(step, { quiet = false, delay = 1500, words } = {}) {
  stepDone = true;
  point(null);
  $('stage').classList.add('is-done');
  const cheer = $('cheer');
  const word = t(words || CHEERS[stepIx % CHEERS.length]);
  cheer.innerHTML = `<span class="cheer-mark">${needle('cheer-needle', 0)}</span><span class="cheer-word">${word}</span>`;
  cheer.className = 'cheer is-on';
  $('play-next').disabled = false;
  const dots = $('play-dots').children;
  dots[stepIx]?.classList.add('is-done');
  sfx.step();
  announce(word, true);
  if (!quiet) speak(word);
  advanceTimer = setTimeout(next, delay);
}

function next() {
  clearTimeout(advanceTimer);
  if (!mod) return;
  if (stepIx < mod.steps.length - 1) {
    stepIx++;
    swap(renderStep).then(focusStep);
    return;
  }
  // Stop finished
  if (!progress.done.includes(mod.id)) progress.done.push(mod.id);
  justDone = mod.id;
  save();
  const after = nextStop();
  stopStep();
  mod = null;
  if (!after) openFinish();
  else openMap({ cheer: true });
}
function back() {
  if (!mod || stepIx === 0) return;
  stepIx--;
  sfx.tick();
  swap(renderStep).then(focusStep);
}

$('play-next').addEventListener('click', () => { sfx.tick(); next(); });
$('play-skip').addEventListener('click', () => { sfx.tick(); next(); });
$('play-back').addEventListener('click', back);
$('play-exit').addEventListener('click', () => { sfx.tick(); stopStep(); mod = null; openMap(); });
$('play-replay').addEventListener('click', replay);
function replay() {
  sfx.tick();
  if (view === 'play' && mod) { speak(t(mod.steps[stepIx].say)); hintNow(); }
  else if (view === 'map') speak(t('map.say'));
  else if (view === 'finish') speak(t('f.say'));
}
function hintNow() {
  const p = $('play-pic').firstElementChild;
  if (p) { p.classList.remove('is-hint'); void p.offsetWidth; p.classList.add('is-hint'); }
  const g = $('guide');
  g.classList.remove('is-hint'); void g.offsetWidth; g.classList.add('is-hint');
}
onVoice(s => {
  const b = $('play-replay');
  b.classList.toggle('is-speaking', s === 'speaking');
});

// Escape leaves a step for the trail, unless a step's own menu is open (it stops the event itself).
addEventListener('keydown', e => {
  if (e.key === 'Escape' && view === 'play' && !e.defaultPrevented) { stopStep(); mod = null; openMap(); }
});

/* ---------- The guide: a ring around the target and the needle pointing at it ---------- */
function point(el) {
  guideTarget = el || null;
  const g = $('guide');
  if (!guideTarget) { g.classList.remove('is-on'); cancelAnimationFrame(guideRaf); return; }
  g.classList.add('is-on');
  let last = '';
  const tick = () => {
    if (!guideTarget || !guideTarget.isConnected) { g.classList.remove('is-on'); return; }
    const wrap = $('stage').parentElement.getBoundingClientRect();
    const r = guideTarget.getBoundingClientRect();
    const vis = r.width > 0 && r.height > 0;
    const key = `${r.left - wrap.left}|${r.top - wrap.top}|${r.width}|${r.height}|${vis}`;
    if (key !== last) {
      last = key;
      const pad = Math.max(6, Math.min(14, r.width * .08));
      const x = r.left - wrap.left - pad, y = r.top - wrap.top - pad, w = r.width + pad * 2, h = r.height + pad * 2;
      g.style.setProperty('--gx', `${x}px`); g.style.setProperty('--gy', `${y}px`);
      g.style.setProperty('--gw', `${w}px`); g.style.setProperty('--gh', `${h}px`);
      g.style.setProperty('--gr', `${Math.min(w, h) / 2 > 40 ? 20 : Math.min(w, h) / 2}px`);
      // The needle sits up and to the left, pointing at the target; below it when there's no room above.
      const above = y > 56;
      const left = x > 56;
      g.dataset.side = `${above ? 't' : 'b'}${left ? 'l' : 'r'}`;
      g.classList.toggle('is-hidden', !vis);
    }
    guideRaf = requestAnimationFrame(tick);
  };
  cancelAnimationFrame(guideRaf);
  tick();
}

function burst(el) {
  const wrap = $('stage').parentElement.getBoundingClientRect();
  const r = el.getBoundingClientRect();
  const b = document.createElement('span');
  b.className = 'burst';
  b.style.left = `${r.left - wrap.left + r.width / 2}px`;
  b.style.top = `${r.top - wrap.top + r.height / 2}px`;
  $('stage').parentElement.append(b);
  setTimeout(() => b.remove(), 700);
}

/* ---------- The badge ---------- */
async function openFinish() {
  stopStep();
  mod = null;
  save();
  await swap(() => {
    show('finish');
    renderFinish();
  });
  history.replaceState(null, '', location.pathname);
  $('finish-title').focus({ preventScroll: true });
  const all = progress.finished;
  if (all) { sfx.badge(); $('finish-badge').classList.add('is-new'); }
  speak(all ? t('f.say') : t('f.missing'));
}
function renderFinish() {
  const name = names.hi || names.en || '';
  $('finish-badge').innerHTML = badge({ done: progress.done, stops: STOPS });
  $('finish-kicker').textContent = t('f.badge');
  $('finish-title').textContent = name ? t('f.title', { name }) : t('f.title.anon');
  if (!progress.finished) $('finish-title').textContent = t('mod.finish');
  $('finish-line').textContent = progress.finished ? t('f.say') : t('f.missing');
  const n = progress.done.length;
  $('finish-meta').textContent = progress.finished && progress.finishedAt
    ? t('f.date', { date: formatDate(new Date(progress.finishedAt + 'T12:00:00'), { day: 'numeric', month: 'long', year: 'numeric' }) })
    : t('f.done', { n });
  $('finish-home').innerHTML = `${ic('home')}<span>${t('f.home')}</span>`;
  $('finish-again').innerHTML = `<span>${t(progress.finished ? 'f.again' : 'map.trail')}</span>`;
}
$('finish-home').addEventListener('click', () => { sfx.tick(); leave(); });
$('finish-again').addEventListener('click', () => {
  sfx.tick();
  if (progress.finished) { progress.done = []; progress.finishedAt = null; save(); }
  openMap();
});

/* ---------- Static chrome ---------- */
function paintChrome() {
  $('play-exit').innerHTML = ic('back');
  $('play-exit').setAttribute('aria-label', t('ui.exit'));
  $('play-replay').innerHTML = `${ic('replay')}<span class="say-bars" aria-hidden="true"><i></i><i></i><i></i></span>`;
  $('play-replay').setAttribute('aria-label', t('ui.replay'));
  $('play-back').innerHTML = `${ic('back')}<span>${t('ui.back')}</span>`;
  $('play-skip').innerHTML = `<span>${t('ui.skip')}</span>${ic('skip')}`;
  $('play-next').innerHTML = `<span>${t('ui.next')}</span>${ic('next')}`;
  $('brand-needle').innerHTML = needle('brand-mark', 35);
  document.title = t('app.title');
}

function boot() {
  $('sprite').innerHTML = sprite();
  $('map-wall').innerHTML = wallpaper({ id: 'mw' });
  $('finish-wall').innerHTML = wallpaper({ id: 'fw' });
  tools($('map-tools'));
  tools($('play-tools'));
  paintChrome();
  applyI18n(document);
  onLang(() => {
    paintChrome();
    paintAllTools();
    if (view === 'map') renderMap();
    if (view === 'play' && mod) renderStep();
    if (view === 'finish') renderFinish();
  });
  onState(() => {});
  const want = params.get('module');
  if (want && (STOPS.includes(want) || want === 'finish')) openModule(want);
  else openMap();
  document.documentElement.classList.add('is-ready');
}
boot();

// For tests and the setup hook: what the tour has done (no names).
window.KhojTour = { progress: () => ({ ...progress }), stops: STOPS };
