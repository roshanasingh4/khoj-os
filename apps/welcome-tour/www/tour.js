// Khoj OS welcome tour (docs/contracts.md, "Welcome tour"), built to the onboarding brief:
//
// - Language first, by voice and picture. Then a day-1 trail of about ten minutes where the child does real
//   things: wake the guide, point and click, scroll, type their name, find a chapter (in the real Books app when
//   it has books), ask a doubt, find Help. It ends with a "Now I can…" card, not a score.
// - After day 1: one short lesson a day (today.js puts it on the home screen), tips at the moment of need
//   (tips.js), and the help hub "Explore Khoj OS" with every app and every lesson, re-openable any time.
// - Lab mode for school labs: voice off by default, the teacher shows a stop and starts it on every computer,
//   "Swap the mouse" between stops, a "wait for your teacher" screen, printable teacher cards, counts only.
// - Every step: a picture of the move, a short caption, the same words spoken (never voice alone), the Khoj needle
//   pointing at the target, and Back, Skip and "Show me". After 3 misses or 20 seconds it offers to show the move,
//   then gives control back. Every step also works with the keyboard alone.
//
// URL: /tour/ (language, then the trail), ?lesson=<id> (or ?module=), ?view=hub|lab|map|cando, ?from=setup|tip,
// ?lab=1 (this computer is in a lab), ?real=0|1 (practice home or the real Books app for "Find a chapter").
import { getState, formatDuration } from '/shared/khoj-os.js';
import { initI18n, t, lang, langInfo, setLang, onLang, spoken, voiceFor, LANGUAGES } from './lib/i18n.js';
import { say, stop as stopVoice, sfx, setVoice, setSound, setVoiceDefault, voiceOn, soundOn, onVoice } from './lib/voice.js';
import { wallpaper, sprite, tile, needle, disc, ic, pictogram, SUN } from './lib/art.js';
import { DAY1, DAY1_IDS, DAYS, LATER, find, titleOf } from './lib/lessons.js';
import { progress, markDone, finishDay1, count, bucket, names as readNames, setName, isLab, setLab, isShared, setShared, tipState, touchDay } from './lib/store.js';
import { APPS, STORE_URL, HOME_URL } from './lib/links.js';
import { todayLesson, news, markNewsSeen } from './today.js';
import { helpOpened } from './tips.js';

const $ = id => document.getElementById(id);
const esc = s => String(s).replace(/[&<>"]/g, c => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;' }[c]));
const params = new URLSearchParams(location.search);
if (params.get('from')) sessionStorage.setItem('khoj.tour.from', params.get('from'));
if (params.get('lab') === '1') setLab(true);
const from = () => sessionStorage.getItem('khoj.tour.from') || '';
const motionOK = () => !matchMedia('(prefers-reduced-motion: reduce)').matches;

// Trail positions on the wallpaper's 1366 × 768 frame: up the ridges to the sun.
const STOP_AT = { hello: [372, 688], point: [508, 646], scroll: [640, 604], type: [760, 646], chapter: [872, 572], ask: [990, 530], help: [1120, 488], cando: [SUN.x, SUN.y] };

/* ---------- Speech and announcements ---------- */
function sayKey(key, vars) { const s = spoken(key, vars); return s.voice ? say(s.text, s.voice) : Promise.resolve(); }
function announce(msg, now = false) {
  const el = $(now ? 'live-now' : 'live');
  el.textContent = '';
  setTimeout(() => { el.textContent = msg; }, 30);
}
const locale = () => `${langInfo().bcp47}-u-nu-latn`;
const dev = () => sessionStorage.getItem('khoj.tour.dev') || 'mouse';

function paintWords(root = document) {
  for (const el of root.querySelectorAll('[data-k]')) el.textContent = t(el.dataset.k);
  document.title = t('app.title');
}

/* ---------- Tools: language, voice, sounds ---------- */
const TOOL_HOSTS = ['map-tools', 'play-tools', 'hub-tools', 'lab-tools'];
function tools(host) {
  host.innerHTML = `
    <button class="t-chip" type="button" data-tool="lang" aria-haspopup="dialog">${ic('globe')}<span></span></button>
    <button class="t-icon" type="button" data-tool="voice"></button>
    <button class="t-icon" type="button" data-tool="sound"></button>`;
  host.addEventListener('click', e => {
    const b = e.target.closest('[data-tool]');
    if (!b) return;
    sfx.tick();
    if (b.dataset.tool === 'lang') openLangDialog(b);
    if (b.dataset.tool === 'voice') { setVoice(!voiceOn()); paintTools(); if (voiceOn()) replay(); }
    if (b.dataset.tool === 'sound') { setSound(!soundOn()); paintTools(); sfx.pop(); }
  });
}
function paintTools() {
  for (const id of TOOL_HOSTS) {
    const host = $(id);
    const l = host.querySelector('[data-tool="lang"]');
    if (!l) continue;
    // The chip names the current language in its own script and opens the picker of all eight: it never toggles.
    l.querySelector('span').textContent = langInfo().name;
    l.setAttribute('aria-label', `${t('ui.lang')}: ${langInfo().name}`);
    const v = host.querySelector('[data-tool="voice"]');
    v.innerHTML = ic(voiceOn() ? 'replay' : 'voiceoff');
    v.setAttribute('aria-label', t(voiceOn() ? 'ui.voice.on' : 'ui.voice.off'));
    v.setAttribute('aria-pressed', String(voiceOn()));
    const s = host.querySelector('[data-tool="sound"]');
    s.innerHTML = ic(soundOn() ? 'music' : 'musicoff');
    s.setAttribute('aria-label', t(soundOn() ? 'ui.sound.on' : 'ui.sound.off'));
    s.setAttribute('aria-pressed', String(soundOn()));
  }
}

/* ---------- The language picker (the shared list: every language in its own script) ---------- */
function langButtons(grid, onPick) {
  grid.innerHTML = LANGUAGES.map(l => `<button type="button" class="lang-opt${l.code === lang() ? ' is-current' : ''}" role="radio" data-code="${l.code}" aria-checked="${l.code === lang()}" tabindex="${l.code === lang() ? 0 : -1}">
    <span class="lang-name" lang="${l.bcp47}">${esc(l.name)}</span><span class="lang-en" lang="en">${esc(l.english)}</span>${l.code === lang() ? `<span class="lang-on">${ic('check')}</span>` : ''}</button>`).join('');
  const btns = [...grid.querySelectorAll('.lang-opt')];
  for (const b of btns) {
    const hear = () => { const v = voiceFor(b.dataset.code); if (v) say(LANGUAGES.find(l => l.code === b.dataset.code).name, v); };
    b.addEventListener('pointerenter', hear);
    b.addEventListener('focus', hear);
    b.addEventListener('click', () => onPick(b.dataset.code));
  }
  grid.onkeydown = e => {
    const i = btns.indexOf(document.activeElement);
    if (i < 0) return;
    const step = { ArrowRight: 1, ArrowDown: 1, ArrowLeft: -1, ArrowUp: -1 }[e.key];
    if (step) { e.preventDefault(); btns[(i + step + btns.length) % btns.length].focus(); }
  };
  return btns;
}
async function pickLang(code) {
  sfx.pop();
  count(`lang.${code}`);
  await setLang(code);
}
function openLangDialog(opener) {
  const d = $('lang-dialog');
  $('lang-dialog-title').textContent = t('lang.title');
  $('lang-dialog-close').innerHTML = ic('close');
  $('lang-dialog-close').setAttribute('aria-label', t('ui.close'));
  $('lang-dialog-grid').setAttribute('aria-labelledby', 'lang-dialog-title');
  const btns = langButtons($('lang-dialog-grid'), async code => { d.close(); await pickLang(code); opener?.focus(); });
  d.showModal();
  (btns.find(b => b.dataset.code === lang()) || btns[0]).focus();
  $('lang-dialog-close').onclick = () => { d.close(); opener?.focus(); };
}
$('lang-dialog').addEventListener('click', e => { if (e.target === $('lang-dialog')) $('lang-dialog').close(); });
async function openLang() {
  stopStep();
  await swap(() => show('lang'));
  $('lang-title').textContent = t('lang.title');
  $('lang-mark').innerHTML = disc('lang-disc');
  $('lang-grid').setAttribute('aria-labelledby', 'lang-title');
  const btns = langButtons($('lang-grid'), async code => { sessionStorage.setItem('khoj.tour.langPicked', '1'); await pickLang(code); if (view === 'lang') openMap(); });
  (btns.find(b => b.dataset.code === lang()) || btns[0]).focus({ preventScroll: true });
  sayKey('lang.say');
}

/* ---------- Views ---------- */
const VIEWS = ['lang', 'map', 'play', 'swap', 'wait', 'cando', 'hub', 'lab'];
let view = null;
function show(name) {
  for (const v of VIEWS) $(v).hidden = v !== name;
  view = name;
  document.documentElement.dataset.view = name;
}
function swap(fn) {
  if (document.startViewTransition && motionOK() && view) {
    const vt = document.startViewTransition(fn);
    vt.ready.catch(() => {}); vt.finished.catch(() => {});
    return vt.updateCallbackDone.catch(() => {});
  }
  fn();
  return Promise.resolve();
}

/* ---------- The trail ---------- */
const skippedStops = () => new Set(JSON.parse(sessionStorage.getItem('khoj.tour.skipped') || '[]'));
const nextStop = () => {
  const done = progress().done, sk = skippedStops();
  return DAY1_IDS.find(s => !done.includes(s) && !sk.has(s)) || DAY1_IDS.find(s => !done.includes(s)) || null;
};
let justDone = null;
function renderMap({ cheer = false } = {}) {
  const p = progress();
  const next = nextStop();
  const started = DAY1_IDS.some(s => p.done.includes(s));
  $('map-go').innerHTML = `${ic('play')}<span>${esc(t(!started ? 'map.start' : next ? 'map.continue' : 'map.again'))}</span>`;
  $('map-leave').innerHTML = from() === 'setup' && !p.day1 ? `${ic('home')}<span>${esc(t('map.skip'))}</span>` : `${ic('help')}<span>${esc(t('app.hub'))}</span>`;
  $('map-meta').textContent = next && started ? t('map.next', { name: t(`stop.${next}`) }) : t('map.minutes');
  $('map-stops').setAttribute('aria-label', t('map.trail'));
  $('map-stops').innerHTML = [...DAY1_IDS, 'cando'].map(s => {
    const done = s === 'cando' ? p.day1 : p.done.includes(s);
    const current = s === (next || 'cando');
    const m = DAY1.find(x => x.id === s);
    return `<button type="button" class="stop${done ? ' is-done' : ''}${current ? ' is-current' : ''}" data-stop="${s}"
        ${current ? 'aria-current="step"' : ''} aria-label="${esc(t(`stop.${s}`))}${done ? `, ${esc(t('map.done'))}` : ''}">
      <span class="stop-tile">${tile(s === 'cando' ? 'finish' : m.tile)}${done ? `<span class="stop-check">${ic('check')}</span>` : ''}</span>
      <span class="stop-name">${esc(t(`stop.${s}`))}</span></button>`;
  }).join('');
  placeStops();
  drawTrail();
  if (cheer && justDone) $('map-stops').querySelector(`[data-stop="${justDone}"]`)?.classList.add('just-done');
}
function placeStops() {
  const svg = $('map-trail');
  const m = svg.getScreenCTM();
  if (!m) return;
  const pt = svg.createSVGPoint();
  const box = $('map').getBoundingClientRect();
  for (const b of $('map-stops').querySelectorAll('.stop')) {
    [pt.x, pt.y] = STOP_AT[b.dataset.stop];
    const q = pt.matrixTransform(m);
    b.style.left = `${q.x - box.left}px`;
    b.style.top = `${q.y - box.top}px`;
  }
}
function drawTrail() {
  const pts = [...DAY1_IDS, 'cando'].map(s => STOP_AT[s]);
  let d = `M${pts[0][0] - 220} ${pts[0][1] + 140} Q ${pts[0][0] - 120} ${pts[0][1] + 20} ${pts[0][0]} ${pts[0][1]}`;
  for (let i = 1; i < pts.length; i++) {
    const [x0, y0] = pts[i - 1], [x1, y1] = pts[i];
    d += ` Q ${(x0 + x1) / 2} ${Math.min(y0, y1) - 34} ${x1} ${y1}`;
  }
  const n = DAY1_IDS.filter(s => progress().done.includes(s)).length;
  $('map-trail').innerHTML = `<path d="${d}" class="trail-base"/><path d="${d}" class="trail-dash" pathLength="100"/>
    <path d="${d}" class="trail-done" pathLength="100" style="stroke-dasharray:${(n / DAY1_IDS.length) * 100} 100"/>`;
}
async function openMap({ cheer = false } = {}) {
  stopStep();
  mod = null;
  await swap(() => { show('map'); renderMap({ cheer }); });
  history.replaceState(null, '', location.pathname);
  $('map-title').focus({ preventScroll: true });
  if (cheer) { sfx.ok(); sayKey('map.next.say'); } else sayKey('map.say');
}
$('map-go').addEventListener('click', () => {
  sfx.tick();
  const next = nextStop();
  if (!next && progress().day1) { openModule(DAY1_IDS[0]); return; }
  if (!next) { openCando(); return; }
  openModule(next);
});
$('map-leave').addEventListener('click', () => {
  sfx.tick();
  if (from() === 'setup' && !progress().day1) { count('tour.skipped'); leave(); } else openHub();
});
$('map-stops').addEventListener('click', e => {
  const b = e.target.closest('[data-stop]');
  if (!b) return;
  sfx.tick();
  if (b.dataset.stop === 'cando') openCando(); else openModule(b.dataset.stop);
});
addEventListener('resize', () => { if (view === 'map') placeStops(); });
function leave() { stopVoice(); sessionStorage.removeItem('khoj.tour.from'); location.assign(HOME_URL); }

/* ---------- Playing a stop ---------- */
let mod = null;           // { id, tile, steps, memo }
let stepIx = 0;
let cleanup = [];
let stepDone = false;
let advanceTimer = 0;
let guideTarget = null;
let guideRaf = 0;
let stepStarted = 0;
let misses = 0;
let offered = false;
let afterStop = null;     // what to do when the stop ends instead of going back to the trail
let canListen = false;    // speech-to-text on this computer (asked of lang/: GET /api/stt/v1/status)

async function openModule(id, { then, at = 0 } = {}) {
  const m = find(id);
  if (!m) { openMap(); return; }
  stopStep();
  afterStop = then || null;
  const memo = {};
  const steps = await m.steps(makeCtx(null, null, memo));
  mod = { id, tile: m.tile, steps, memo };
  stepIx = Math.max(0, Math.min(steps.length - 1, at | 0));
  count(`stop.${id}.started`);
  if (id === DAY1_IDS[0] && !progress().done.length) count('tour.started');
  history.replaceState(null, '', `${location.pathname}?lesson=${id}`);
  await swap(() => { show('play'); renderStep(); });
  focusStep();
}

function stopStep() {
  clearTimeout(advanceTimer);
  for (const fn of cleanup.splice(0)) { try { fn(); } catch (_) { /* keep going */ } }
  point(null);
  $('cheer').className = 'cheer';
  $('ghost').className = 'ghost';
  $('stage').className = 'stage';
}

const stepKeys = step => {
  const pad = step.dev && dev() === 'pad';
  return { title: (pad && step.padTitle) || step.title, say: (pad && step.padSay) || step.say, pic: (pad && step.padPic) || step.pic };
};
function renderStep() {
  stopStep();
  const step = mod.steps[stepIx];
  const k = stepKeys(step);
  stepDone = false; misses = 0; offered = false; stepStarted = performance.now();
  const sid = `${mod.id}.${step.id}`;
  document.documentElement.dataset.step = sid;
  $('play').dataset.step = sid;
  $('play').dataset.kind = step.kind || '';
  $('play-tile').innerHTML = tile(mod.tile);
  $('play-mod').textContent = t(titleOf(mod.id));
  $('play-dots').innerHTML = mod.steps.map((_, i) => `<li class="${i < stepIx ? 'is-done' : i === stepIx ? 'is-now' : ''}"${i === stepIx ? ' aria-current="step"' : ''}></li>`).join('');
  $('play-dots').setAttribute('aria-label', t('ui.step', { n: stepIx + 1, total: mod.steps.length }));
  $('play-dots').hidden = mod.steps.length < 2;
  $('play-pic').innerHTML = pictogram(k.pic);
  $('step-title').textContent = t(k.title, step.sayVars);
  $('step-line').textContent = t(k.say, step.sayVars);
  $('play-next').disabled = !step.free;
  $('play-back').hidden = stepIx === 0;
  $('play-show').hidden = !!step.noShowMe;
  $('play-show').classList.remove('is-offer');
  $('play-hand').classList.remove('is-sent');
  paintDev(step);
  const stage = $('stage');
  stage.innerHTML = '';
  stage.setAttribute('aria-label', t('ui.stage'));
  stage.dataset.kind = step.kind || '';
  count(`step.${sid}.started`);
  try {
    const off = step.run(makeCtx(stage, step, mod.memo));
    if (typeof off === 'function') cleanup.push(off);
  } catch (err) { console.error('step failed', sid, err); }
  const idle = setTimeout(() => offer(), 20000);       // offer "Show me" after 20 seconds without success
  cleanup.push(() => clearTimeout(idle));
  announce(`${t(k.title, step.sayVars)}. ${t(k.say, step.sayVars)}`);
  sayKey(k.say, step.sayVars);
}
function focusStep() {
  const step = mod?.steps[stepIx];
  if ($('stage').contains(document.activeElement)) return;
  if (step?.focus === 'stage') ($('stage').querySelector('[tabindex="0"]') || $('stage')).focus({ preventScroll: true });
  else $('step-title').focus({ preventScroll: true });
}
function paintDev(step) {
  const box = $('play-dev');
  box.hidden = !step.dev;
  if (!step.dev) return;
  box.setAttribute('aria-label', t('ui.dev'));
  box.innerHTML = ['mouse', 'pad'].map(d => `<button type="button" class="dev-opt" data-dev="${d}" aria-pressed="${dev() === d}">${tile(d === 'mouse' ? 'mouse' : 'touchpad')}<span>${esc(t(`ui.dev.${d}`))}</span></button>`).join('');
  for (const b of box.querySelectorAll('.dev-opt')) b.onclick = () => { if (dev() === b.dataset.dev) return; sessionStorage.setItem('khoj.tour.dev', b.dataset.dev); count(`dev.${b.dataset.dev}`); sfx.tick(); renderStep(); };
}

function makeCtx(stage, step, memo) {
  const ctx = {
    stage, t, sfx, memo, announce, canListen, count,
    lang, locale, script: () => langInfo().script, langName: () => langInfo().name,
    get names() { return readNames(); },
    setName,
    on(el, type, fn, opts) { el.addEventListener(type, fn, opts); cleanup.push(() => el.removeEventListener(type, fn, opts)); },
    later(fn, ms) { const id = setTimeout(fn, ms); cleanup.push(() => clearTimeout(id)); return id; },
    every(fn, ms) { const id = setInterval(fn, ms); cleanup.push(() => clearInterval(id)); return id; },
    point,
    say: text => say(text, voiceFor(lang()) || 'en'),
    sayKey,
    caption(text) { $('step-line').textContent = text; announce(text, true); },
    retitle(title, sayK) { $('step-title').textContent = t(title); $('step-line').textContent = t(sayK); announce(`${t(title)}. ${t(sayK)}`); sayKey(sayK); misses = 0; },
    good(el) { sfx.ok(); if (el) burst(el); },
    miss() { misses++; if (misses >= 3) offer(); },
    bad(el, text) {
      sfx.no();
      ctx.miss();
      if (el) { el.classList.remove('is-shake'); void el.offsetWidth; el.classList.add('is-shake'); }
      if (text) { say(text, voiceFor(lang()) || 'en'); announce(text, true); }
    },
    hint: hintNow,
    done(opts = {}) { if (!stepDone && step) complete(step, opts); },
    markDone: () => mod && markDone(mod.id),
    get state() { return getState(); },
    minutesLeft: () => { const s = getState(); return s && Number.isFinite(s.time_left_minutes) ? s.time_left_minutes : NaN; },
    formatDuration,
    onCleanup(fn) { cleanup.push(fn); },
  };
  return ctx;
}

const CHEERS = ['ui.well', 'ui.great', 'ui.super'];
function complete(step, { quiet = false, delay = 1500, words } = {}) {
  stepDone = true;
  point(null);
  const sid = `${mod.id}.${step.id}`;
  count(`step.${sid}.done`);
  count(`step.${sid}.t.${bucket(performance.now() - stepStarted)}`);
  $('stage').classList.add('is-done');
  const key = words || CHEERS[stepIx % CHEERS.length];
  $('cheer').innerHTML = `<span class="cheer-mark">${disc('cheer-disc')}</span><span class="cheer-word">${esc(t(key))}</span>`;
  $('cheer').className = 'cheer is-on';
  $('play-next').disabled = false;
  $('play-dots').children[stepIx]?.classList.add('is-done');
  sfx.step();
  announce(t(key), true);
  if (!quiet) sayKey(key);
  advanceTimer = setTimeout(next, delay);
}

function next() {
  clearTimeout(advanceTimer);
  if (!mod) return;
  if (stepIx < mod.steps.length - 1) { stepIx++; swap(renderStep).then(focusStep); return; }
  const id = mod.id;
  markDone(id);
  count(`stop.${id}.done`);
  justDone = id;
  stopStep();
  mod = null;
  if (afterStop) { const f = afterStop; afterStop = null; f(id); return; }
  if (isLab()) labReport(id, 'done');
  if (labFollowing) { openWait(); return; }
  if (DAY1_IDS.includes(id)) {
    const go = () => (nextStop() ? openMap({ cheer: true }) : openCando());
    if (isShared() && nextStop()) openSwap(go); else go();
    return;
  }
  openHub({ cheer: id });
}
function skip() {
  if (!mod) return;
  const id = mod.id;
  count(`step.${id}.${mod.steps[stepIx].id}.skipped`);
  count(`stop.${id}.skipped`);
  sfx.tick();
  const sk = skippedStops(); sk.add(id);
  sessionStorage.setItem('khoj.tour.skipped', JSON.stringify([...sk]));
  stopStep();
  mod = null;
  const then = afterStop; afterStop = null;
  if (then) { then(id); return; }
  if (labFollowing) { openWait(); return; }
  const go = DAY1_IDS.includes(id) ? openMap() : openHub();
  Promise.resolve(go).then(() => toast(t('ui.skip.toast')));
}
let toastTimer = 0;
function toast(text) {
  const el = $('toast');
  el.textContent = text;
  el.classList.add('is-on');
  clearTimeout(toastTimer);
  toastTimer = setTimeout(() => el.classList.remove('is-on'), 5000);
}
function back() {
  if (!mod || stepIx === 0) return;
  stepIx--;
  sfx.tick();
  swap(renderStep).then(focusStep);
}
$('play-next').addEventListener('click', () => { sfx.tick(); next(); });
$('play-skip').addEventListener('click', skip);
$('play-back').addEventListener('click', back);
$('play-show').addEventListener('click', showMe);
$('play-hand').addEventListener('click', () => {
  if (mod) labReport(mod.id, 'help');
  $('play-hand').classList.add('is-sent');
  announce(t('ui.hand.sent'), true);
  sayKey('ui.hand.sent');
});
$('play-exit').addEventListener('click', () => {
  sfx.tick();
  const was = mod?.id;
  const then = afterStop;
  stopStep(); mod = null; afterStop = null;
  if (then) then(null); else if (DAY1_IDS.includes(was)) openMap(); else openHub();
});
$('play-replay').addEventListener('click', replay);
function replay() {
  sfx.tick();
  if (view === 'play' && mod) { const s = mod.steps[stepIx]; sayKey(stepKeys(s).say, s.sayVars); hintNow(); }
  else if (view === 'map') sayKey('map.say');
  else if (view === 'cando') sayKey(candoSay());
  else if (view === 'hub') sayKey('hub.say');
}
function hintNow() {
  const p = $('play-pic').firstElementChild;
  if (p) { p.classList.remove('is-hint'); void p.offsetWidth; p.classList.add('is-hint'); }
  const g = $('guide');
  g.classList.remove('is-hint'); void g.offsetWidth; g.classList.add('is-hint');
}
onVoice(s => $('play-replay').classList.toggle('is-speaking', s === 'speaking'));
addEventListener('keydown', e => {
  if (e.key !== 'Escape' || e.defaultPrevented || $('lang-dialog').open) return;
  if (view === 'play') $('play-exit').click();
  else if (view === 'hub' || view === 'lab') openMap();
});

/* ---------- "Show me": a ghost pointer does the move once, then it's the child's turn ---------- */
function offer() {
  if (offered || stepDone || !mod || mod.steps[stepIx].noShowMe) return;
  offered = true;
  count(`step.${mod.id}.${mod.steps[stepIx].id}.offer`);
  $('play-show').classList.add('is-offer');
  $('step-line').textContent = t('ui.showme.offer');
  announce(t('ui.showme.offer'));
  sayKey('ui.showme.offer');
}
function showMe() {
  if (!mod) return;
  count(`step.${mod.id}.${mod.steps[stepIx].id}.showme`);
  sfx.tick();
  $('play-show').classList.remove('is-offer');
  const r = targetRect(guideTarget);
  if (!r) { hintNow(); return; }
  const g = $('ghost');
  const wrap = $('stage').parentElement.getBoundingClientRect();
  g.innerHTML = `<svg viewBox="0 0 32 32" aria-hidden="true"><path d="M7 3l18 13-8 1.6 4.6 9-3.6 1.8-4.6-9L7 24z" class="ghost-arrow"/></svg><span class="ghost-ripple"></span>`;
  g.className = 'ghost';
  g.style.setProperty('--x0', `${wrap.width - 60}px`); g.style.setProperty('--y0', `${wrap.height - 40}px`);
  g.style.setProperty('--x1', `${r.left - wrap.left + r.width / 2}px`); g.style.setProperty('--y1', `${r.top - wrap.top + r.height / 2}px`);
  void g.offsetWidth;
  g.classList.add('is-on');
  $('step-line').textContent = t('ui.showme.watch');
  const a = setTimeout(() => {
    g.classList.add('is-click');
    const b = setTimeout(() => {
      g.className = 'ghost';
      const k = stepKeys(mod.steps[stepIx]);
      $('step-line').textContent = t(k.say, mod.steps[stepIx].sayVars);
      announce(t('ui.yourturn'), true);
      sayKey('ui.yourturn');
      point(guideTarget);
    }, motionOK() ? 900 : 300);
    cleanup.push(() => clearTimeout(b));
  }, motionOK() ? 1100 : 100);
  cleanup.push(() => clearTimeout(a));
}

/* ---------- The guide: a ring around the target and the needle pointing at it ---------- */
function targetRect(el) {
  if (!el || !el.isConnected) return null;
  const r = el.getBoundingClientRect();
  const win = el.ownerDocument.defaultView;
  if (win && win !== window && win.frameElement) {            // inside the real app's frame
    const f = win.frameElement.getBoundingClientRect();
    return { left: r.left + f.left, top: r.top + f.top, width: r.width, height: r.height };
  }
  return r;
}
function point(el) {
  guideTarget = el || null;
  const g = $('guide');
  cancelAnimationFrame(guideRaf);
  if (!guideTarget) { g.classList.remove('is-on'); return; }
  g.classList.add('is-on');
  let last = '';
  const tick = () => {
    const raw = targetRect(guideTarget);
    if (!raw) { g.classList.remove('is-on'); return; }
    const wrap = $('stage').parentElement.getBoundingClientRect();
    // A tall page inside a docked app would draw the ring past the stage: keep it to what can be seen.
    const st = $('stage').getBoundingClientRect();
    const left = Math.max(raw.left, st.left), top = Math.max(raw.top, st.top);
    const r = { left, top, width: Math.max(0, Math.min(raw.right ?? raw.left + raw.width, st.right) - left), height: Math.max(0, Math.min(raw.bottom ?? raw.top + raw.height, st.bottom) - top) };
    const vis = r.width > 0 && r.height > 0;
    const key = `${r.left - wrap.left}|${r.top - wrap.top}|${r.width}|${r.height}|${vis}`;
    if (key !== last) {
      last = key;
      const pad = Math.max(6, Math.min(14, r.width * .08));
      // Padded, then kept inside the stage (12px for the ring's glow), so it never runs over the buttons.
      const x0 = Math.max(st.left - wrap.left + 12, r.left - wrap.left - pad), y0 = Math.max(st.top - wrap.top + 12, r.top - wrap.top - pad);
      const x1 = Math.min(st.right - wrap.left - 12, r.left - wrap.left + r.width + pad), y1 = Math.min(st.bottom - wrap.top - 12, r.top - wrap.top + r.height + pad);
      const x = x0, y = y0, w = Math.max(0, x1 - x0), h = Math.max(0, y1 - y0);
      // A target as big as the stage needs no "Here" badge: the ring says enough.
      g.classList.toggle('is-big', w * h > st.width * st.height * .45);
      g.style.setProperty('--gx', `${x}px`); g.style.setProperty('--gy', `${y}px`);
      g.style.setProperty('--gw', `${w}px`); g.style.setProperty('--gh', `${h}px`);
      g.style.setProperty('--gr', `${Math.min(w, h) / 2 > 40 ? 20 : Math.min(w, h) / 2}px`);
      g.dataset.side = `${y > 56 ? 't' : 'b'}${x > 56 ? 'l' : 'r'}`;
      g.classList.toggle('is-hidden', !vis);
    }
    guideRaf = requestAnimationFrame(tick);
  };
  tick();
}
function burst(el) {
  const r = targetRect(el);
  if (!r) return;
  const wrap = $('stage').parentElement.getBoundingClientRect();
  const b = document.createElement('span');
  b.className = 'burst';
  b.style.left = `${r.left - wrap.left + r.width / 2}px`;
  b.style.top = `${r.top - wrap.top + r.height / 2}px`;
  $('stage').parentElement.append(b);
  setTimeout(() => b.remove(), 700);
}

/* ---------- "Now I can…" ---------- */
const CANDO = [['point', 'mouse', 'cando.point'], ['scroll', 'scroll', 'cando.scroll'], ['type', 'keyboard', 'cando.type'], ['chapter', 'books', 'cando.chapter'], ['ask', 'ask', 'cando.ask'], ['help', 'help', 'cando.help']];
const candoSay = () => (CANDO.every(([id]) => progress().done.includes(id)) ? 'cando.say' : 'cando.say.some');
async function openCando() {
  stopStep();
  mod = null;
  const first = !progress().day1 && DAY1_IDS.every(s => progress().done.includes(s));
  if (first) { finishDay1(); count('tour.done'); markNewsSeen(); }
  await swap(() => { show('cando'); renderCando(); });
  history.replaceState(null, '', `${location.pathname}?view=cando`);
  $('cando-title').focus({ preventScroll: true });
  if (first) sfx.badge();
  await sayKey(candoSay());
  if (!isLab() && view === 'cando') sayKey('cando.family.say');
}
function renderCando() {
  const p = progress();
  const name = readNames().name;
  $('cando-title').textContent = name ? t('cando.title.name', { name }) : t('cando.title');
  $('cando-list').innerHTML = CANDO.map(([id, pic, key]) => {
    const did = p.done.includes(id);
    if (!did) return `<li class="is-todo"><button type="button" class="cando-try" data-stop="${id}">${tile(pic)}<span>${esc(t(key))}</span><span class="cando-try-go">${ic('play')}${esc(t('cando.try'))}</span></button></li>`;
    return `<li class="is-done">${tile(pic)}<span>${esc(t(key))}</span><span class="cando-check">${ic('check')}<span class="k-visually-hidden">${esc(t('map.done'))}</span></span></li>`;
  }).join('');
  $('cando-family').hidden = isLab();
  $('cando-family-list').innerHTML = ['cando.f1', 'cando.f2', 'cando.f3'].map((k, i) => `<li>${tile(['books', 'ask', 'help'][i])}<span>${esc(t(k))}</span></li>`).join('');
  const date = p.day1At ? new Date(`${p.day1At}T12:00:00`) : new Date();
  $('cando-meta').textContent = `${new Intl.DateTimeFormat(locale(), { day: 'numeric', month: 'long', year: 'numeric' }).format(date)}. ${t('cando.later')}`;
  $('cando-print').innerHTML = `${ic('print')}<span>${esc(t('cando.print'))}</span>`;
  $('cando-hub').innerHTML = `${ic('help')}<span>${esc(t('app.hub'))}</span>`;
  $('cando-home').innerHTML = `${ic('home')}<span>${esc(t('cando.home'))}</span>`;
}
$('cando-print').addEventListener('click', () => { count('cando.print'); print(); });
$('cando-list').addEventListener('click', e => { const b = e.target.closest('.cando-try'); if (b) { sfx.tick(); openModule(b.dataset.stop); } });
$('cando-hub').addEventListener('click', () => { sfx.tick(); openHub(); });
$('cando-home').addEventListener('click', () => { sfx.tick(); leave(); });

/* ---------- Explore Khoj OS (the help hub) ---------- */
let installed;          // Set of launcher ids from /api/apps; null when the list can't be read (show every job)
let storeApps = [];
async function loadApps() {
  if (installed !== undefined) return;
  try {
    const r = await fetch('/api/apps', { cache: 'no-store' });
    installed = r.ok ? new Set(((await r.json()).apps || []).map(a => a.id)) : null;
  } catch (_) { installed = null; }
  try { const r = await fetch('./data/store.json', { cache: 'no-cache' }); storeApps = r.ok ? (await r.json()).apps || [] : []; } catch (_) { storeApps = []; }
}
async function openHub({ cheer } = {}) {
  stopStep();
  mod = null;
  helpOpened();
  touchDay();
  await loadApps();
  const items = progress().day1 ? await news() : [];
  await swap(() => { show('hub'); renderHub(items); });
  history.replaceState(null, '', `${location.pathname}?view=hub`);
  if (cheer) { sfx.ok(); $('hub-body').querySelector(`[data-lesson="${cheer}"]`)?.classList.add('just-done'); }
  $('hub-title').focus({ preventScroll: true });
  sayKey(cheer ? 'ui.well' : 'hub.say');
}
const pick = (o, l) => (o ? o[l] || o[langInfo(l).script === 'Deva' ? 'hi' : 'en'] || o.en || '' : '');
const TIP_LESSON = { t1: 'point', t2: 'scroll', t3: 'x.right', t4: 'd6', t5: 'type', t6: 'x.shift', t9: 'd5', t12: 'chapter', t13: 'help' };
function renderHub(items) {
  const p = progress();
  const today = todayLesson();
  const l = lang();
  // The spoken line starts with the job's name ("Find a chapter: …"); under the name on a card, drop it.
  const jobLine = job => {
    const name = t(`job.${job}`), line = t(`job.${job}.say`);
    if (!line.startsWith(name)) return line;
    const rest = line.slice(name.length).replace(/^[\s:：,।—-]+/u, '');
    return rest ? rest[0].toLocaleUpperCase(locale()) + rest.slice(1) : line;
  };
  const appCard = a => {
    const has = a.builtin || !installed || installed.has(a.id);
    return `<li class="hub-app${has ? '' : ' is-missing'}" data-job="${a.job}">
      <${has ? `a href="${esc(a.url)}"` : 'div'} class="hub-app-main" data-say="job.${a.job}.say">${tile(a.tile)}
        <span class="hub-app-job">${esc(t(`job.${a.job}`))}</span><span class="hub-app-line">${esc(has ? jobLine(a.job) : t('hub.missing'))}</span></${has ? 'a' : 'div'}></li>`;
  };
  const check = `<span class="hub-lesson-check">${ic('check')}<span class="k-visually-hidden">${esc(t('hub.done'))}</span></span>`;
  const go = `<span class="hub-lesson-go">${ic('play')}</span>`;
  const lessonRow = m => `<li><button type="button" class="hub-lesson${p.done.includes(m.id) ? ' is-done' : ''}" data-lesson="${m.id}">${tile(m.tile)}
      <span class="hub-lesson-words">${m.day ? `<small>${esc(t('hub.day', { n: m.day }))}</small>` : ''}<b>${esc(t(titleOf(m.id)))}</b></span>${p.done.includes(m.id) ? check : go}</button></li>`;
  const shown = tipState().shown;
  $('hub-back').innerHTML = ic('back');
  $('hub-back').setAttribute('aria-label', t('ui.exit'));
  $('hub-body').innerHTML = `
    ${today || items.length ? `<section class="hub-now">
      ${today ? `<div class="hub-today k-sheet">${tile(today.tile, 'hub-today-tile')}<div class="hub-today-words"><p class="hub-kicker">${esc(t('hub.today'))}</p><h2>${esc(t(titleOf(today.id)))}</h2><p class="hub-note">${esc(t('hub.today.time'))}</p></div>
        <button type="button" class="t-btn t-btn--go" data-lesson="${today.id}">${ic('play')}<span>${esc(t('hub.today.go'))}</span></button></div>` : ''}
      ${items.length ? `<div class="hub-news k-sheet"><span class="hub-news-ic">${ic(items[0].icon || 'news')}</span><div class="hub-news-words"><p class="hub-kicker">${esc(t('hub.news'))}</p>
        <h2>${esc(pick(items[0].title, l))}</h2><p>${esc(pick(items[0].line, l))}</p></div>
        <button type="button" class="t-btn t-btn--quiet" id="hub-news-ok" data-ids="${esc(items.map(i => i.id).join(' '))}">${ic('check')}<span>${esc(t('hub.news.ok'))}</span></button></div>` : ''}
    </section>` : ''}
    <section class="hub-sec" aria-labelledby="hub-apps-h"><h2 id="hub-apps-h" class="hub-h">${esc(t('hub.apps'))}</h2>
      <ul class="hub-apps">${APPS.map(appCard).join('')}</ul></section>
    ${storeApps.length ? `<section class="hub-sec" aria-labelledby="hub-more-h"><h2 id="hub-more-h" class="hub-h">${esc(t('hub.more'))}</h2><p class="hub-note">${esc(t('hub.more.lede'))}</p>
      <ul class="hub-store">${storeApps.slice(0, 8).map(a => `<li><a href="${esc(STORE_URL)}app/${encodeURIComponent(a.id)}"><b>${esc(a.name)}</b><span>${esc(pick(a.summary, l))}</span></a></li>`).join('')}</ul>
      <a class="t-btn t-btn--quiet hub-store-all" href="${esc(STORE_URL)}">${tile('store', 'btn-tile')}<span>${esc(t('hub.store'))}</span></a></section>` : ''}
    <section class="hub-sec" aria-labelledby="hub-tour-h"><h2 id="hub-tour-h" class="hub-h">${esc(t('hub.lessons'))}</h2>
      <ul class="hub-lessons"><li><button type="button" class="hub-lesson${p.day1 ? ' is-done' : ''}" data-open="map">${tile('finish')}<span class="hub-lesson-words"><small>${esc(t('hub.day', { n: 1 }))}</small><b>${esc(t('hub.tour'))}</b></span>${p.day1 ? check : go}</button></li>${DAYS.map(lessonRow).join('')}</ul></section>
    <section class="hub-sec" aria-labelledby="hub-later-h"><h2 id="hub-later-h" class="hub-h">${esc(t('hub.later'))}</h2>
      <ul class="hub-lessons hub-lessons--later">${LATER.map(lessonRow).join('')}</ul></section>
    <section class="hub-sec" aria-labelledby="hub-tips-h"><h2 id="hub-tips-h" class="hub-h">${esc(t('hub.tips'))}</h2>
      ${shown.length ? `<ul class="hub-tips">${shown.map(id => `<li>${TIP_LESSON[id] ? `<button type="button" class="hub-tip" data-lesson="${TIP_LESSON[id]}">${ic('help')}<span>${esc(t(`tip.${id}`))}</span><span class="hub-tip-go">${esc(t('tip.show'))}</span></button>` : `<span class="hub-tip">${ic('help')}<span>${esc(t(`tip.${id}`))}</span></span>`}</li>`).join('')}</ul>`
        : `<p class="hub-note">${esc(t('hub.tips.none'))}</p>`}</section>
    <section class="hub-sec hub-sec--teacher" aria-labelledby="hub-teacher-h"><h2 id="hub-teacher-h" class="hub-h">${esc(t('hub.teacher'))}</h2>
      <div class="hub-teacher"><button type="button" class="t-btn t-btn--quiet" data-open="lab">${ic('people')}<span>${esc(t('hub.lab'))}</span></button>
      <a class="t-btn t-btn--quiet" href="./cards.html">${ic('print')}<span>${esc(t('hub.cards'))}</span></a></div></section>`;
}
$('hub-back').addEventListener('click', () => { sfx.tick(); openMap(); });
$('hub-body').addEventListener('click', e => {
  const les = e.target.closest('[data-lesson]');
  if (les) { sfx.tick(); openModule(les.dataset.lesson); return; }
  const o = e.target.closest('[data-open]');
  if (o) { sfx.tick(); if (o.dataset.open === 'lab') openLab(); else openMap(); return; }
  const ok = e.target.closest('#hub-news-ok');
  if (ok) { markNewsSeen(ok.dataset.ids.split(' ')); count('news.ok'); ok.closest('.hub-news').remove(); return; }
  const a = e.target.closest('.hub-app-main');
  if (a) count(`hub.open.${a.closest('[data-job]').dataset.job}`);
});
// Point at an app to hear what it does.
for (const ev of ['pointerover', 'focusin']) $('hub-body').addEventListener(ev, e => {
  const a = e.target.closest('[data-say]');
  if (a && a.dataset.say !== $('hub-body').dataset.said) { $('hub-body').dataset.said = a.dataset.say; sayKey(a.dataset.say); }
});

/* ---------- Lab mode ---------- */
let labFollowing = false;
let labLast = null;
async function labReport(stopId, event) {
  // Asked of classroom/ (docs/contracts.md): one more in a count per stop for the teacher's board. No names.
  try { await fetch('/api/classroom/tour', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ stop: stopId, event }) }); } catch (_) { /* no classroom agent */ }
}
async function labPoll() {
  try {
    const r = await fetch('/api/classroom/state', { cache: 'no-store' });
    if (!r.ok) return;
    const tour = (await r.json()).tour || null;      // { stop, started } set by the teacher (asked of classroom/)
    labFollowing = !!tour;
    if (tour && tour.started !== labLast && find(tour.stop)) {
      labLast = tour.started;
      if (view !== 'play' || mod?.id !== tour.stop) openModule(tour.stop);
    }
  } catch (_) { /* no classroom agent */ }
}
async function openLab() {
  stopStep();
  mod = null;
  await swap(() => { show('lab'); renderLab(); });
  history.replaceState(null, '', `${location.pathname}?view=lab`);
  $('lab-title').focus({ preventScroll: true });
  refreshBoard();
}
const LAB_LESSONS = [['lab.l1', DAY1_IDS], ['lab.l2', ['d2', 'd3']], ['lab.l3', ['d4', 'd5']], ['lab.l4', ['d6', 'd7']], ['lab.l5', ['d8', 'd9']]];
function renderLab() {
  $('lab-back').innerHTML = ic('back');
  $('lab-back').setAttribute('aria-label', t('ui.exit'));
  const want = Math.min(LAB_LESSONS.length - 1, Number(sessionStorage.getItem('khoj.tour.lesson') || 0));
  $('lab-body').innerHTML = `
    <section class="hub-sec"><div class="lab-switches">
      <label class="lab-switch"><input type="checkbox" class="k-switch" id="lab-on"${isLab() ? ' checked' : ''}><span><b>${esc(t('lab.this'))}</b><small>${esc(t('lab.voice'))}</small></span></label>
      <label class="lab-switch"><input type="checkbox" class="k-switch" id="lab-shared"${isShared() ? ' checked' : ''}><span><b>${esc(t('lab.shared'))}</b><small>${esc(t('lab.shared.hint'))}</small></span></label>
    </div></section>
    <section class="hub-sec" aria-labelledby="lab-lesson-h"><h2 class="hub-h" id="lab-lesson-h">${esc(t('lab.lesson'))}</h2>
      <div class="lab-lessons" role="radiogroup" aria-labelledby="lab-lesson-h">${LAB_LESSONS.map(([k], i) => `<button type="button" class="lab-lesson" role="radio" aria-checked="${i === want}" data-i="${i}">${esc(t(k))}</button>`).join('')}</div>
      <ol class="lab-stops">${LAB_LESSONS[want][1].map(id => `<li class="lab-stop" data-stop="${id}">${tile(find(id).tile)}<b>${esc(t(titleOf(id)))}</b>
        <span class="lab-count" data-count="${id}"></span>
        <button type="button" class="t-btn t-btn--quiet" data-demo="${id}">${ic('play')}<span>${esc(t('card.demo'))}</span></button>
        <button type="button" class="t-btn t-btn--go" data-start="${id}">${ic('people')}<span>${esc(t('lab.start'))}</span></button></li>`).join('')}</ol>
      <p class="hub-note" id="lab-note" role="status">${esc(t('lab.demo'))}</p></section>
    <section class="hub-sec" aria-labelledby="lab-board-h"><h2 class="hub-h" id="lab-board-h">${esc(t('lab.board'))}</h2>
      <p class="hub-note" id="lab-board">${esc(t('lab.board.none'))}</p><p class="hub-note">${esc(t('lab.board.note'))}</p>
      <a class="t-btn t-btn--quiet" href="./cards.html">${ic('print')}<span>${esc(t('lab.cards'))}</span></a></section>`;
}
$('lab-back').addEventListener('click', () => { sfx.tick(); openHub(); });
$('lab-body').addEventListener('change', e => {
  if (e.target.id === 'lab-on') { setLab(e.target.checked); setVoiceDefault(!isLab()); paintChrome(); }
  if (e.target.id === 'lab-shared') setShared(e.target.checked);
});
$('lab-body').addEventListener('click', async e => {
  const les = e.target.closest('.lab-lesson');
  if (les) { sessionStorage.setItem('khoj.tour.lesson', les.dataset.i); renderLab(); refreshBoard(); $('lab-body').querySelector(`.lab-lesson[data-i="${les.dataset.i}"]`)?.focus(); return; }
  const demo = e.target.closest('[data-demo]');
  if (demo) { openModule(demo.dataset.demo, { then: () => openLab() }); return; }
  const st = e.target.closest('[data-start]');
  if (st) {
    let ok = false;
    try { ok = (await fetch('/api/classroom/teacher/tour', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ stop: st.dataset.start }) })).ok; } catch (_) { ok = false; }
    $('lab-note').textContent = t(ok ? 'lab.started' : 'lab.start.none');
  }
});
async function refreshBoard() {
  // Counts only, and nothing from fewer than 5 computers (docs/contracts.md).
  try {
    const r = await fetch('/api/classroom/teacher/tour', { cache: 'no-store' });
    if (!r.ok) return;
    const b = await r.json();
    if ((b.seats || 0) < 5) { $('lab-board').textContent = t('lab.board.few'); return; }
    $('lab-board').textContent = t('lab.board.seats', { n: b.seats });
    for (const [id, c] of Object.entries(b.stops || {})) {
      const el = $('lab-body').querySelector(`[data-count="${CSS.escape(id)}"]`);
      if (el) el.textContent = `${t('lab.board.done', { n: c.done || 0 })}, ${t('lab.board.help', { n: c.help || 0 })}`;
    }
  } catch (_) { /* no classroom agent */ }
}

/* ---------- Swap the mouse; wait for the teacher ---------- */
let swapSide = 0;
async function openSwap(then) {
  await swap(() => show('swap'));
  const side = swapSide++ % 2 ? 'r' : 'l';
  $('swap-pic').innerHTML = `${tile('mouse')}<span class="swap-arrow swap-arrow--${side}">${ic(side === 'l' ? 'back' : 'next')}</span>`;
  $('swap-title').textContent = t('swap.title');
  $('swap-who').textContent = t(`swap.${side}`);
  $('swap-go').innerHTML = `${ic('check')}<span>${esc(t('swap.go'))}</span>`;
  $('swap-go').onclick = () => { sfx.tick(); count('lab.swap'); then(); };
  $('swap-title').focus({ preventScroll: true });
  sayKey(`swap.say.${side}`);
}
async function openWait() {
  await swap(() => show('wait'));
  $('wait-pic').innerHTML = disc('wait-disc');
  $('wait-title').textContent = t('wait.title');
  $('wait-line').textContent = t('wait.say');
  $('wait-extra').innerHTML = `${ic('star')}<span>${esc(t('wait.extra'))}</span>`;
  $('wait-extra').onclick = () => openModule('x.drag', { then: () => openWait() });
  $('wait-title').focus({ preventScroll: true });
  sayKey('wait.say');
}

/* ---------- Chrome ---------- */
function paintChrome() {
  $('play-exit').innerHTML = ic('back');
  $('play-exit').setAttribute('aria-label', t('ui.exit'));
  $('play-replay').innerHTML = `${ic('replay')}<span class="say-bars" aria-hidden="true"><i></i><i></i><i></i></span>`;
  $('play-replay').setAttribute('aria-label', t('ui.replay'));
  $('play-back').innerHTML = `${ic('back')}<span>${esc(t('ui.back'))}</span>`;
  $('play-skip').innerHTML = `<span>${esc(t('ui.skip'))}</span>`;
  $('play-show').innerHTML = `${ic('hand')}<span>${esc(t('ui.showme'))}</span>`;
  $('play-next').innerHTML = `<span>${esc(t('ui.next'))}</span>${ic('next')}`;
  $('play-hand').innerHTML = `${ic('people')}<span>${esc(t('ui.hand'))}</span>`;
  $('play-hand').hidden = !isLab();
  $('brand-needle').innerHTML = disc('brand-mark');
  paintWords();
  paintTools();
}

async function boot() {
  await initI18n();
  setVoiceDefault(!isLab());
  $('sprite').innerHTML = sprite();
  for (const [id, w] of [['map-wall', 'mw'], ['lang-wall', 'lw'], ['cando-wall', 'cw']]) $(id).innerHTML = wallpaper({ id: w });
  for (const id of TOOL_HOSTS) tools($(id));
  paintChrome();
  onLang(() => {
    paintChrome();
    if (view === 'map') renderMap();
    else if (view === 'play' && mod) renderStep();
    else if (view === 'cando') renderCando();
    else if (view === 'hub') (progress().day1 ? news() : Promise.resolve([])).then(renderHub);
    else if (view === 'lab') renderLab();
    else if (view === 'lang') { $('lang-title').textContent = t('lang.title'); }
  });
  fetch('/api/stt/v1/status', { cache: 'no-store' }).then(r => { canListen = r.ok; }).catch(() => {});
  if (isLab()) { labPoll(); setInterval(labPoll, 4000); }
  const want = params.get('lesson') || params.get('module');
  const v = params.get('view');
  if (want && find(want)) openModule(want, { at: Number(params.get('step')) || 0 });
  else if (v === 'hub') openHub();
  else if (v === 'lab') openLab();
  else if (v === 'cando') openCando();
  else if (v === 'map' || progress().day1 || sessionStorage.getItem('khoj.tour.langPicked') || isLab()) openMap();
  else openLang();
  document.documentElement.classList.add('is-ready');
}
boot();

// For tests: what the tour has done (no names).
window.KhojTour = { progress, stops: DAY1_IDS, lessons: [...DAYS, ...LATER].map(l => l.id) };
