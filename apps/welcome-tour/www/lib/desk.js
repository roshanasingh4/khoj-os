// "Using Khoj OS": a small practice desktop in the Abhrak style (taskbar with the compass launcher, Start, windows,
// quick settings and the time-left ring). Nothing here touches the real system: it's a safe place to try things.
import { tile, mark, ic, wallpaper } from './art.js';

const esc = s => String(s).replace(/[&<>"]/g, c => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;' }[c]));
const PINNED = ['books', 'ask', 'notes'];
const START_APPS = ['books', 'ask', 'notes', 'wiki', 'python', 'typing', 'calc', 'settings'];

function ring(pct, size = 28, sw = 3) {
  const r = size / 2 - sw, c = 2 * Math.PI * r;
  return `<svg class="ring" viewBox="0 0 ${size} ${size}" aria-hidden="true" focusable="false"><circle cx="${size / 2}" cy="${size / 2}" r="${r}" class="ring-track" stroke-width="${sw}"/><circle cx="${size / 2}" cy="${size / 2}" r="${r}" class="ring-fill" stroke-width="${sw}" stroke-dasharray="${(c * pct).toFixed(2)} ${c.toFixed(2)}" style="--c:${c.toFixed(2)}" transform="rotate(-90 ${size / 2} ${size / 2})"/></svg>`;
}

function appBody(app, t) {
  if (app === 'books') {
    const books = [['science', '#FFA94D', '#E8652A'], ['maths', '#4E8EF0', '#1E58C2'], ['english', '#4FD583', '#139B4C'], ['hindi', '#FF7A86', '#D23A55']];
    return `<div class="w-books"><p class="w-kicker">${esc(t('d.books.class'))}</p><div class="w-shelf">${books.map(([k, a, b]) => `<figure class="w-book"><span class="w-cover" style="--a:${a};--b:${b}" data-n="7"><span class="w-spine"></span></span><figcaption>${esc(t(`d.books.${k}`))}</figcaption></figure>`).join('')}</div></div>`;
  }
  if (app === 'notes') return `<div class="w-notes"><p class="w-notes-h">${esc(t('d.notes.text'))}</p><i></i><i></i><i style="width:62%"></i><i style="width:40%"></i></div>`;
  if (app === 'ask') {
    return `<div class="w-ask">
      <div class="w-ask-log" aria-live="polite"></div>
      <div class="w-ask-chips"><button type="button" class="w-chip" data-q="d.ask.q1">${ic('search')}<span>${esc(t('d.ask.q1'))}</span></button><button type="button" class="w-chip" data-q="d.ask.q2">${ic('search')}<span>${esc(t('d.ask.q2'))}</span></button></div>
      <div class="w-ask-composer"><span class="w-ask-ph">${esc(t('d.ask.ph'))}</span><span class="w-ask-send">${ic('send')}</span></div>
    </div>`;
  }
  return '';
}

/** Build the practice desktop in `host`. Events (CustomEvent on `desk.events`): start, open, close, front, quick,
 *  volume, wifi, lang, ring, ask. */
export function createDesk(host, ctx, { timeText = '1 h 20 min', timePct = .6 } = {}) {
  const { t } = ctx;
  const events = new EventTarget();
  const emit = (type, detail) => events.dispatchEvent(new CustomEvent(type, { detail }));
  host.innerHTML = `<div class="desk" role="group" aria-label="${esc(t('d.desktop'))}">
    <div class="desk-wall">${wallpaper({ id: 'dw', calm: true })}</div>
    <div class="desk-wins"></div>
    <div class="desk-start k-sheet" role="dialog" aria-label="${esc(t('d.start'))}" hidden>
      <p class="ds-title">${esc(t('d.pinned'))}</p>
      <div class="ds-grid">${START_APPS.map(a => `<button type="button" class="ds-app" data-app="${a}">${tile(a)}<span>${esc(t(`d.app.${a}`))}</span></button>`).join('')}</div>
    </div>
    <div class="desk-quick k-sheet" role="dialog" aria-label="${esc(t('d.quick'))}" hidden>
      <div class="dq-tiles">
        <button type="button" class="dq-tile is-on" data-q="wifi" aria-pressed="true">${ic('wifi')}<span><b>${esc(t('d.wifi'))}</b><small class="dq-sub">${esc(t('d.wifi.on'))}</small></span></button>
        <button type="button" class="dq-tile" data-q="lang" aria-pressed="false">${ic('globe')}<span><b>${esc(t('d.lang'))}</b><small class="dq-sub">English</small></span></button>
      </div>
      <label class="dq-vol">${ic('volume')}<span class="k-visually-hidden">${esc(t('d.volume'))}</span><input class="k-range dq-range" type="range" min="0" max="100" value="40" style="--k-fill:40%"></label>
    </div>
    <div class="desk-time k-sheet" role="dialog" aria-label="${esc(t('d.ring'))}" hidden>
      <div class="dt-ring">${ring(timePct, 96, 8)}<span class="dt-clock">${ic('lock')}</span></div>
      <div class="dt-words"><p class="dt-left">${esc(timeText)}</p><p class="dt-explain">${esc(t('o.time.explain'))}</p></div>
      <div class="dt-lock" aria-hidden="true"><span class="dt-lock-ic">${ic('lock')}</span><span>${esc(t('o.time.locked'))}</span></div>
    </div>
    <nav class="desk-bar k-sheet" aria-label="${esc(t('d.taskbar'))}">
      <div class="db-mid">
        <button type="button" class="db-btn db-launch" aria-expanded="false" aria-label="${esc(t('d.startbtn'))}">${mark()}</button>
        ${PINNED.map(a => `<button type="button" class="db-btn db-app" data-app="${a}" aria-label="${esc(t(`d.app.${a}`))}">${tile(a)}<i class="db-run"></i></button>`).join('')}
      </div>
      <div class="db-end">
        <button type="button" class="db-btn db-ring" aria-label="${esc(t('d.ring'))}: ${esc(timeText)}" aria-expanded="false">${ring(timePct)}<span class="db-ring-t">${esc(timeText)}</span></button>
        <button type="button" class="db-btn db-tray" aria-label="${esc(t('d.tray'))} EN" aria-expanded="false">${ic('wifi')}${ic('volume')}<b class="db-lang">EN</b></button>
        <span class="db-clock" aria-hidden="true"></span>
      </div>
    </nav>
  </div>`;
  const root = host.querySelector('.desk');
  const wins = root.querySelector('.desk-wins');
  const start = root.querySelector('.desk-start');
  const quick = root.querySelector('.desk-quick');
  const time = root.querySelector('.desk-time');
  const launch = root.querySelector('.db-launch');
  const trayBtn = root.querySelector('.db-tray');
  const ringBtn = root.querySelector('.db-ring');
  const clock = root.querySelector('.db-clock');
  const paintClock = () => { clock.textContent = new Date().toLocaleTimeString(ctx.locale(), { hour: 'numeric', minute: '2-digit' }); };
  paintClock();
  ctx.every(paintClock, 20000);
  const open = new Map();     // app -> window element
  let z = 1;

  const flyouts = [[start, launch], [quick, trayBtn], [time, ringBtn]];
  const closeFlyouts = except => { for (const [f, b] of flyouts) if (f !== except) { f.hidden = true; b.setAttribute('aria-expanded', 'false'); } };
  const toggle = (f, b, force) => {
    const on = force ?? f.hidden;
    closeFlyouts(on ? f : null);
    f.hidden = !on;
    b.setAttribute('aria-expanded', String(on));
    if (on) ctx.sfx.pop();
    return on;
  };

  function paintBar() {
    const top = [...open.entries()].sort((a, b) => b[1].style.zIndex - a[1].style.zIndex)[0]?.[0];
    for (const b of root.querySelectorAll('.db-app')) {
      b.classList.toggle('is-running', open.has(b.dataset.app));
      b.classList.toggle('is-front', b.dataset.app === top);
      b.setAttribute('aria-pressed', String(b.dataset.app === top));
    }
  }
  function front(app) {
    const w = open.get(app);
    if (!w) return;
    w.style.zIndex = String(++z);
    for (const [, o] of open) o.classList.toggle('is-front', o === w);
    paintBar();
    emit('front', app);
  }
  function openApp(app, { quiet = false } = {}) {
    closeFlyouts();
    if (open.has(app)) { front(app); return open.get(app); }
    const w = document.createElement('section');
    w.className = `win k-mica win--${app}`;
    w.dataset.app = app;
    w.setAttribute('aria-label', t(`d.app.${app}`));
    w.innerHTML = `<header class="win-bar">${tile(app)}<span class="win-name">${esc(t(`d.app.${app}`))}</span>
      <button type="button" class="win-btn win-min" aria-label="${esc(t('d.min', { app: t(`d.app.${app}`) }))}">${ic('minus')}</button>
      <button type="button" class="win-btn win-close" aria-label="${esc(t('d.close', { app: t(`d.app.${app}`) }))}">${ic('x')}</button></header>
      <div class="win-body">${appBody(app, t)}</div>`;
    wins.append(w);
    open.set(app, w);
    w.addEventListener('pointerdown', () => front(app));
    w.querySelector('.win-close').addEventListener('click', e => { e.stopPropagation(); closeApp(app); });
    w.querySelector('.win-min').addEventListener('click', e => { e.stopPropagation(); ctx.sfx.tick(); });
    if (app === 'ask') wireAsk(w);
    front(app);
    if (!quiet) { ctx.sfx.pop(); emit('open', app); }
    return w;
  }
  function closeApp(app) {
    const w = open.get(app);
    if (!w) return;
    open.delete(app);
    w.classList.add('is-closing');
    setTimeout(() => w.remove(), 160);
    paintBar();
    ctx.sfx.tick();
    emit('close', app);
  }
  function wireAsk(w) {
    const log = w.querySelector('.w-ask-log');
    for (const chip of w.querySelectorAll('.w-chip')) chip.addEventListener('click', () => {
      if (w.classList.contains('is-asked')) return;
      w.classList.add('is-asked');
      ctx.sfx.tick();
      log.innerHTML = `<p class="w-q">${esc(t(chip.dataset.q))}</p><p class="w-wait"><span class="w-dots"><i></i><i></i><i></i></span>${esc(t('d.ask.thinking'))}</p>`;
      setTimeout(() => {
        if (!w.isConnected) return;
        log.innerHTML = `<p class="w-q">${esc(t(chip.dataset.q))}</p>
          <div class="w-a"><p>${esc(t('d.ask.a'))}</p>
          <div class="cite"><svg viewBox="0 0 38 50" class="cite-cover" aria-hidden="true"><use href="#cover-sci"/></svg><span><small>[1]</small>${esc(t('d.ask.cite'))}</span></div></div>`;
        emit('ask', chip.dataset.q);
      }, 900);
    });
  }

  launch.addEventListener('click', () => { const on = toggle(start, launch); if (on) emit('start'); });
  trayBtn.addEventListener('click', () => { const on = toggle(quick, trayBtn); if (on) emit('quick'); });
  ringBtn.addEventListener('click', () => { const on = toggle(time, ringBtn); if (on) { time.classList.remove('is-play'); void time.offsetWidth; time.classList.add('is-play'); emit('ring'); } });
  for (const b of root.querySelectorAll('.db-app')) b.addEventListener('click', () => openApp(b.dataset.app));
  for (const b of start.querySelectorAll('.ds-app')) b.addEventListener('click', () => openApp(b.dataset.app));
  const range = quick.querySelector('.dq-range');
  range.addEventListener('input', () => { range.style.setProperty('--k-fill', `${range.value}%`); emit('volume', Number(range.value)); });
  for (const b of quick.querySelectorAll('.dq-tile')) b.addEventListener('click', () => {
    const on = b.getAttribute('aria-pressed') !== 'true';
    b.setAttribute('aria-pressed', String(on));
    b.classList.toggle('is-on', on);
    ctx.sfx.tick();
    if (b.dataset.q === 'wifi') b.querySelector('.dq-sub').textContent = t(on ? 'd.wifi.on' : 'd.wifi.off');
    if (b.dataset.q === 'lang') { b.querySelector('.dq-sub').textContent = on ? 'हिन्दी' : 'English'; root.querySelector('.db-lang').textContent = on ? 'हि' : 'EN'; }
    emit(b.dataset.q, on);
  });
  // Clicking the wallpaper closes flyouts, like the real desktop.
  root.querySelector('.desk-wall').addEventListener('pointerdown', () => closeFlyouts());
  root.addEventListener('keydown', e => {
    if (e.key === 'Escape' && flyouts.some(([f]) => !f.hidden)) { e.preventDefault(); const b = flyouts.find(([f]) => !f.hidden)[1]; closeFlyouts(); b.focus(); }
  });

  return {
    root, events, launch, trayBtn, ringBtn, start, quick, time,
    on: (type, fn) => events.addEventListener(type, e => fn(e.detail)),
    openApp, closeApp, front,
    openStart: () => toggle(start, launch, true),
    win: app => open.get(app),
    bar: app => root.querySelector(`.db-app[data-app="${app}"]`),
    startApp: app => start.querySelector(`.ds-app[data-app="${app}"]`),
  };
}

export function osSteps() {
  const timeInfo = ctx => {
    const m = ctx.minutesLeft();
    if (Number.isFinite(m)) return { timeText: ctx.t('o.time.left', { t: ctx.formatDuration(m) }), timePct: Math.max(.08, Math.min(1, m / Math.max(m, ctx.state?.policy?.daily_limit_minutes || 120))) };
    return { timeText: ctx.t('o.time.left', { t: ctx.formatDuration(80) }), timePct: .62 };
  };
  const mk = ctx => createDesk(ctx.stage, ctx, timeInfo(ctx));
  return [
    { id: 'start', title: 'o.start', say: 'o.start.say', pic: 'ic:grid', kind: 'desk', run(ctx) {
      const d = mk(ctx);
      d.on('start', () => ctx.done());
      ctx.point(d.launch);
    } },
    { id: 'open', title: 'o.open', say: 'o.open.say', pic: 'tile:notes', kind: 'desk', run(ctx) {
      const d = mk(ctx);
      d.openStart();
      d.on('open', app => { if (app === 'notes') ctx.done(); });
      d.on('start', () => ctx.point(d.startApp('notes')));
      ctx.point(d.startApp('notes'));
      ctx.onCleanup(() => {});
    } },
    { id: 'close', title: 'o.close', say: 'o.close.say', pic: 'ic:close', kind: 'desk', run(ctx) {
      const d = mk(ctx);
      const w = d.openApp('notes', { quiet: true });
      d.on('close', app => { if (app === 'notes') ctx.done(); });
      ctx.point(w.querySelector('.win-close'));
    } },
    { id: 'switch', title: 'o.switch', say: 'o.switch.say', pic: 'tile:books', kind: 'desk', run(ctx) {
      const d = mk(ctx);
      d.openApp('books', { quiet: true });
      d.openApp('notes', { quiet: true });
      d.on('front', app => { if (app === 'books') ctx.done(); });
      ctx.point(d.bar('books'));
    } },
    { id: 'quick', title: 'o.quick', say: 'o.quick.say', pic: 'ic:volume', kind: 'desk', run(ctx) {
      const d = mk(ctx);
      const got = new Set();
      const order = ['volume', 'wifi', 'lang'];
      const target = k => ({ volume: d.quick.querySelector('.dq-vol'), wifi: d.quick.querySelector('[data-q="wifi"]'), lang: d.quick.querySelector('[data-q="lang"]') }[k]);
      // One thing at a time: open the panel, then the sound, then Wi-Fi, then the language, each with its own words.
      const SAY = { volume: 'o.quick.vol.say', wifi: 'o.quick.wifi.say', lang: 'o.quick.lang.say' };
      let told = '';
      const aim = () => {
        if (d.quick.hidden) { ctx.point(d.trayBtn); return; }
        const k = order.find(x => !got.has(x));
        if (!k) return;
        if (told !== k) { told = k; ctx.retitle('o.quick', SAY[k]); }
        ctx.point(target(k));
      };
      const tick = k => {
        if (got.has(k) || order.find(x => !got.has(x)) !== k) return;
        got.add(k);
        ctx.good(target(k));
        if (got.size === order.length) ctx.done(); else aim();
      };
      d.on('quick', aim);
      d.on('volume', () => tick('volume'));
      d.on('wifi', () => tick('wifi'));
      d.on('lang', () => tick('lang'));
      ctx.on(d.trayBtn, 'click', () => setTimeout(aim, 0));
      aim();
    } },
    { id: 'books', title: 'o.books', say: 'o.books.say', pic: 'tile:books', kind: 'desk', run(ctx) {
      const d = mk(ctx);
      d.on('start', () => ctx.point(d.startApp('books')));
      d.on('open', app => { if (app === 'books') ctx.done(); });
      ctx.on(d.launch, 'click', () => setTimeout(() => ctx.point(d.start.hidden ? d.launch : d.startApp('books')), 0));
      ctx.point(d.launch);
    } },
    { id: 'ask', title: 'o.ask', say: 'o.ask.say', pic: 'tile:ask', kind: 'desk', run(ctx) {
      const d = mk(ctx);
      d.on('open', app => { if (app === 'ask') ctx.point(d.win('ask').querySelector('.w-chip')); });
      d.on('ask', () => ctx.done({ delay: 2600 }));
      ctx.point(d.bar('ask'));
    } },
    { id: 'time', title: 'o.time', say: 'o.time.say', pic: 'ic:lock', kind: 'desk', run(ctx) {
      const d = mk(ctx);
      d.on('ring', () => { ctx.point(null); ctx.later(() => ctx.done({ delay: 2200 }), 1800); });
      ctx.point(d.ringBtn);
    } },
  ];
}
