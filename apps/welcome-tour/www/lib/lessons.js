// Every stop and lesson of the tour (docs/contracts.md, "Welcome tour"), following the onboarding brief:
//
// Day 1 (about 10 minutes, single click only): hello, point and click, scroll, type your name, find a chapter
// (in the real Books app when it has books), ask a doubt, where help lives, then the "Now I can…" card.
// Days 2 to 9: one short lesson a day (safety is day 3). Later: skills taught when they are needed.
//
// A step is { id, title, say, pic, run(ctx) } plus, for steps that differ on a touchpad, padTitle / padSay / padPic.
// run() builds the step in ctx.stage and calls ctx.done() when the child has done it. Every step can be done with
// the keyboard alone, and every step has Skip and "Show me".
import { tile, ic, needle } from './art.js';
import { createHome } from './home.js';
import { toDevanagari, hasDevanagari } from './translit.js';
import { double, right, drag, scroll as listScroll } from './mouse.js';
import { letters, shift, trainer, frame } from './keyboard.js';
import { osSteps } from './desk.js';
import { safetySteps, choice } from './safety.js';
import { dockedChapter } from './docked.js';
import { CODE_URL, LIFE_URL } from './links.js';

const esc = s => String(s).replace(/[&<>"]/g, c => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;' }[c]));

/* ---------- Day 1 ---------- */

function wake(ctx) {
  const { t, stage } = ctx;
  stage.innerHTML = `<div class="ex ex-wake">
    <button type="button" class="buddy">
      <span class="k-visually-hidden">${esc(t('h.awake'))}</span><span class="buddy-ring"></span><span class="buddy-face">${needle('buddy-needle', 200)}</span>
      <span class="buddy-z" aria-hidden="true"><i>z</i><i>z</i><i>z</i></span></button>
    <p class="buddy-say" aria-hidden="true"></p>
    <div class="buddy-trail" aria-hidden="true"></div>
  </div>`;
  const b = stage.querySelector('.buddy');
  const ex = stage.querySelector('.ex-wake');
  let dist = 0, last = null, awake = false;
  const wakeUp = () => {
    if (awake) return;
    awake = true;
    ex.classList.add('is-awake');
    ctx.sfx.ok();
    // Just hello: the safety words wait for their own lesson (day 3), so the first minute is only about the mouse.
    ctx.done({ delay: 1600, words: 'h.awake' });
  };
  ctx.on(stage, 'pointermove', e => {
    if (awake) return;
    if (last) dist += Math.hypot(e.clientX - last[0], e.clientY - last[1]);
    last = [e.clientX, e.clientY];
    ex.style.setProperty('--wake', String(Math.min(1, dist / 700)));
    const r = b.getBoundingClientRect();
    const a = Math.atan2(e.clientY - (r.top + r.height / 2), e.clientX - (r.left + r.width / 2)) * 180 / Math.PI + 90;
    b.querySelector('.needle-arm').style.transform = `rotate(${a}deg)`;
    if (dist > 700) wakeUp();
  });
  ctx.on(b, 'click', wakeUp);       // a click, Enter or Space wakes it too
  ctx.point(b);
}

const CIRCLES = [[22, 34, 132], [70, 30, 96], [48, 70, 64]];
function point(ctx) {
  const { t, stage } = ctx;
  stage.innerHTML = `<div class="ex ex-dots">${CIRCLES.map(([x, y, d], i) => `<button type="button" class="dot" style="left:${x}%;top:${y}%;--d:${d}px" aria-pressed="false" aria-label="${esc(t('p.circle', { n: i + 1 }))}"><span></span></button>`).join('')}</div>`;
  const dots = [...stage.querySelectorAll('.dot')];
  const light = d => {
    if (d.getAttribute('aria-pressed') === 'true') return;
    d.setAttribute('aria-pressed', 'true');
    ctx.good(d);
    const left = dots.filter(x => x.getAttribute('aria-pressed') !== 'true');
    if (!left.length) ctx.done(); else ctx.point(left[0]);
  };
  for (const d of dots) { ctx.on(d, 'pointerenter', () => light(d)); ctx.on(d, 'focus', () => light(d)); ctx.on(d, 'click', () => light(d)); }
  ctx.point(dots[0]);
}

function click(ctx) {
  const { t, stage } = ctx;
  stage.innerHTML = `<div class="ex ex-dots ex-dots--click"><button type="button" class="dot dot--target"><span></span></button>
    <ol class="pips" aria-hidden="true"><li></li><li></li><li></li></ol></div>`;
  const b = stage.querySelector('.dot');
  const pips = [...stage.querySelectorAll('.pips li')];
  let n = 0;
  const place = () => {
    const [x, y, d] = CIRCLES[n];
    b.style.left = `${100 - x}%`; b.style.top = `${y}%`; b.style.setProperty('--d', `${d}px`);
    b.setAttribute('aria-label', t('p.circle', { n: n + 1 }));
  };
  place();
  ctx.on(b, 'click', e => {
    e.stopPropagation();
    if (n >= 3) return;
    pips[n].classList.add('is-on');
    ctx.good(b);
    n++;
    if (n === 3) { b.classList.add('is-lit'); ctx.done(); return; }
    b.classList.add('is-hop');
    ctx.later(() => { place(); b.classList.remove('is-hop'); ctx.point(b); }, 180);
  });
  ctx.on(stage, 'click', () => ctx.miss());     // a click that missed: counts towards offering "Show me"
  ctx.point(b);
}

// A tall picture story: hills, a river, a village, fields; the peacock waits at the very bottom.
function scrollStory(ctx) {
  const { t, stage } = ctx;
  stage.innerHTML = `<div class="ex ex-story">
    <div class="story" tabindex="0" role="region" aria-label="${esc(t('sc.region'))}">
      <div class="story-strip" aria-hidden="true">
        <div class="story-scene story-scene--sky"><span class="sun"></span><i class="bird"></i><i class="bird bird--2"></i></div>
        <div class="story-scene story-scene--hills"><span></span><span></span><span></span></div>
        <div class="story-scene story-scene--river"><i></i><i></i><i></i></div>
        <div class="story-scene story-scene--village">${'<span class="hut"></span>'.repeat(4)}</div>
        <div class="story-scene story-scene--field">${'<i class="stalk"></i>'.repeat(14)}</div>
      </div>
      <div class="story-end"><button type="button" class="peacock" aria-label="${esc(t('sc.peacock'))}">${peacock()}</button></div>
    </div>
    <div class="scroll-cue" aria-hidden="true"><span></span></div>
  </div>`;
  const sc = stage.querySelector('.story');
  const bird = stage.querySelector('.peacock');
  const bar = stage.querySelector('.scroll-cue span');
  let found = false;
  const check = () => {
    const max = sc.scrollHeight - sc.clientHeight;
    bar.style.setProperty('--p', String(max > 0 ? sc.scrollTop / max : 1));
    if (!found && max - sc.scrollTop <= 40) { found = true; stage.querySelector('.ex-story').classList.add('is-found'); ctx.sfx.pop(); ctx.point(bird); }
  };
  ctx.on(sc, 'scroll', check, { passive: true });
  ctx.on(bird, 'click', () => { found = true; ctx.good(bird); ctx.done({ words: 'sc.found' }); });
  ctx.point(sc);
}
function peacock() {
  const feathers = Array.from({ length: 9 }, (_, i) => { const a = -80 + i * 20; return `<g transform="rotate(${a} 60 92)"><path d="M60 92 L60 22" stroke="#0E7F6E" stroke-width="3"/><ellipse cx="60" cy="24" rx="9" ry="12" fill="#0D9488"/><ellipse cx="60" cy="25" rx="5" ry="6.5" fill="#1446A0"/><circle cx="60" cy="26" r="2.6" fill="#E9A21F"/></g>`; }).join('');
  return `<svg viewBox="0 0 120 130" aria-hidden="true" focusable="false">${feathers}<path d="M52 118 C 46 98, 50 80, 60 74 C 70 80, 74 98, 68 118z" fill="#1446A0"/><circle cx="60" cy="66" r="9" fill="#1446A0"/><path d="M68 64 l8 3 -8 2z" fill="#E9A21F"/><circle cx="62" cy="64" r="1.6" fill="#fff"/><path d="M57 57 l-3 -8 M60 56 l0 -9 M63 57 l3 -8" stroke="#1446A0" stroke-width="1.6" stroke-linecap="round"/></svg>`;
}

// Type your name. In Hindi and Marathi, letters typed in English come out in Devanagari ("meera" becomes मीरा) as
// the brief asks (phonetic typing first; InScript stays available in the system but isn't taught on day 1).
function nameStep(ctx) {
  const { t } = ctx;
  const deva = ctx.script() === 'Deva';
  let native = deva;
  const f = frame(ctx, `<div class="name-row">
      ${deva ? `<div class="ime-switch" role="group" aria-label="${esc(t('ty.mode'))}"><button type="button" class="ime-opt" data-m="latin" aria-pressed="false">abc</button><button type="button" class="ime-opt" data-m="native" aria-pressed="true" lang="${ctx.lang()}">अ</button></div>` : ''}
      <label class="name-field"><span class="name-label">${esc(t('ty.name.label'))}</span>
      <input class="name-input" id="name-in" type="text" autocomplete="off" autocapitalize="words" spellcheck="false" maxlength="30" value="${esc(ctx.names.name || '')}"></label>
      ${ctx.canListen ? `<button type="button" class="t-icon name-mic" aria-label="${esc(t('ty.mic'))}">${ic('mic')}</button>` : ''}
    </div>
    <p class="ime-preview" aria-hidden="true"><span class="ime-latin"></span><span class="ime-arrow">${ic('next')}</span><span class="ime-deva"></span></p>
    <p class="name-private">${ic('lock')}<span>${esc(t('ty.private'))}</span></p>`);
  const inp = f.card.querySelector('input');
  const prev = f.card.querySelector('.ime-preview');
  const opts = [...f.card.querySelectorAll('.ime-opt')];
  const convert = () => { if (!native) return; const v = inp.value.replace(/([A-Za-z]+)(\s*)$/, (_, w, sp) => toDevanagari(w) + sp); if (v !== inp.value) { inp.value = v; ctx.sfx.pop(); } };
  const paint = () => {
    const m = native && inp.value.match(/([A-Za-z]+)$/);
    prev.classList.toggle('is-on', !!m);
    prev.querySelector('.ime-latin').textContent = m ? m[1] : '';
    prev.querySelector('.ime-deva').textContent = m ? toDevanagari(m[1]) : '';
    const ok = inp.value.trim().length > 0;
    f.card.classList.toggle('is-ready', ok);
    f.want(...(ok ? ['Enter'] : []));
  };
  for (const o of opts) ctx.on(o, 'click', () => {
    native = o.dataset.m === 'native';
    for (const x of opts) x.setAttribute('aria-pressed', String(x === o));
    ctx.sfx.tick(); inp.focus(); paint();
  });
  ctx.later(() => { inp.focus(); inp.setSelectionRange(inp.value.length, inp.value.length); }, 60);
  ctx.stage.querySelector('.ex-keys').classList.add('ex-keys--name');
  ctx.point(f.card.querySelector('.name-field'));     // the ring goes round the label too, not through it
  paint();
  ctx.on(inp, 'input', () => { ctx.sfx.tick(); paint(); });
  ctx.on(inp, 'keydown', e => {
    if (e.isComposing) return;
    if (e.key === ' ') convert();
    if (e.key !== 'Enter') return;
    e.preventDefault();
    convert();
    const v = inp.value.trim().replace(/\s+/g, ' ');
    if (!v) { ctx.bad(inp); return; }
    ctx.setName('name', v);
    ctx.memo.name = v;
    inp.blur();
    ctx.done();
  });
}

function oops(ctx) {
  const name = ctx.memo.name || ctx.names.name || 'Khoj';
  const extra = name.slice(-1);
  const f = frame(ctx, `<label class="name-field"><span class="name-label">${esc(ctx.t('ty.name.label'))}</span>
    <input class="name-input" id="name-oops" type="text" autocomplete="off" spellcheck="false" maxlength="32" value="${esc(name + extra)}"></label>`);
  const inp = f.card.querySelector('input');
  ctx.later(() => { inp.focus(); inp.setSelectionRange(inp.value.length, inp.value.length); }, 60);
  f.want('Backspace');
  ctx.point(f.keyEl('Backspace'));
  const fixed = () => inp.value === name;
  ctx.on(inp, 'input', () => {
    ctx.sfx.tick();
    f.card.classList.toggle('is-ready', fixed());
    if (fixed()) { f.want('Enter'); ctx.point(f.keyEl('Enter')); } else { f.want('Backspace'); ctx.point(f.keyEl('Backspace')); }
  });
  ctx.on(inp, 'keydown', e => {
    if (e.key !== 'Enter') return;
    e.preventDefault();
    if (!inp.value.trim()) { inp.value = name; return; }
    if (!fixed() && inp.value.length > name.length) { ctx.bad(f.keyEl('Backspace')); return; }
    ctx.setName('name', inp.value.trim());
    inp.blur();
    ctx.done();
  });
}

/* Find a chapter, in the practice home (the real app is used when it has books: see docked.js). */
const home = (ctx, o) => createHome(ctx.stage, ctx, o);
const chapterSandbox = [
  { id: 'open', title: 'ch.open', say: 'ch.open.say', pic: 'tile:books', run(ctx) {
    const h = home(ctx); h.on('open', j => (j === 'chapter' ? ctx.done() : ctx.miss())); ctx.point(h.tile('chapter'));
  } },
  { id: 'book', title: 'ch.book', say: 'ch.book.say', pic: 'tile:books', run(ctx) {
    const h = home(ctx); h.open('chapter', { quiet: true });
    h.on('book', b => (b === 'science' ? ctx.done() : ctx.miss()));
    h.on('close', () => { h.open('chapter', { quiet: true }); ctx.point(h.q('[data-book="science"]')); });
    ctx.point(h.q('[data-book="science"]'));
  } },
  { id: 'chapter', title: 'ch.chapter', say: 'ch.chapter.say', pic: 'tile:books', run(ctx) {
    const h = home(ctx); h.open('chapter', { quiet: true, at: 'chapters' });
    h.on('chapter', n => (n === 1 ? ctx.done() : ctx.miss()));
    ctx.point(h.q('[data-ch="1"]'));
  } },
  { id: 'read', title: 'ch.scroll', say: 'ch.scroll.say', pic: 'mouse:wheel', padPic: 'pad:wheel', run(ctx) {
    const h = home(ctx); h.open('chapter', { quiet: true, at: 'page' });
    h.on('scrolled', () => ctx.done());
    ctx.point(h.q('.w-reader'));
  } },
  { id: 'close', title: 'ch.close', say: 'ch.close.say', pic: 'ic:close', run(ctx) {
    const h = home(ctx); h.open('chapter', { quiet: true, at: 'page' });
    h.on('close', () => ctx.done({ words: 'ch.done', delay: 2200 }));
    ctx.point(h.closeBtn());
  } },
];

const askSteps = [
  { id: 'open', title: 'ask.open', say: 'ask.open.say', pic: 'tile:ask', run(ctx) {
    const h = home(ctx); h.on('open', j => (j === 'ask' ? ctx.done() : ctx.miss())); ctx.point(h.tile('ask'));
  } },
  { id: 'pick', title: 'ask.pick', say: 'ask.pick.say', pic: 'tile:ask', run(ctx) {
    const h = home(ctx); h.open('ask', { quiet: true });
    h.on('asked', () => ctx.point(null));
    h.on('answered', () => {
      ctx.point(h.q('.cite'));
      ctx.sayKey('ask.a').then(() => ctx.done({ words: 'ask.done', delay: 1800 }));
      ctx.later(() => ctx.done({ words: 'ask.done', delay: 1200 }), 12000);
    });
    ctx.point(h.q('.w-chip'));
  } },
];

const helpSteps = [
  { id: 'find', title: 'help.find', say: 'help.find.say', pic: 'tile:help', run(ctx) {
    const h = home(ctx);
    h.tile('help').classList.add('is-pulse');
    h.on('open', j => (j === 'help' ? ctx.done() : ctx.miss()));
    ctx.point(h.tile('help'));
  } },
  { id: 'meet', title: 'help.meet', say: 'help.meet.say', pic: 'mouse:move', padPic: 'pad:move', run(ctx) {
    const h = home(ctx);
    h.root.classList.add('is-meet');
    const tiles = [...h.root.querySelectorAll('.home-tile:not(.home-tile--help)')];
    const heard = new Set();
    const aim = () => { const n = tiles.find(x => !heard.has(x.dataset.job)); if (n) ctx.point(n); };
    h.on('point', job => {
      if (job === 'help' || heard.has(job)) { if (job !== 'help') ctx.sayKey(`job.${job}.say`); return; }
      heard.add(job);
      h.tile(job).classList.add('is-heard');
      ctx.sfx.pop();
      ctx.announce(ctx.t(`job.${job}.say`));
      ctx.sayKey(`job.${job}.say`);
      if (heard.size === tiles.length) ctx.later(() => ctx.done({ quiet: true, delay: 1200 }), 2400); else aim();
    });
    // A click does the same as pointing (and a click on a tile does not open anything here).
    for (const b of tiles) ctx.on(b, 'click', e => { e.stopImmediatePropagation(); }, true);
    aim();
  } },
];

/* ---------- Checks (counts only: right first time, or needed help) ---------- */
function check(job, near) {
  return { id: `check-${job}`, title: `chk.${job}`, say: `chk.${job}.say`, pic: 'ic:help', noShowMe: true, run(ctx) {
    const h = home(ctx);
    let first = true;
    h.on('open', j => {
      if (j === job) { ctx.count(`check.${job}.${first ? 'right' : 'helped'}`); ctx.done(); return; }
      if (j !== job && h.current) h.close();
      if (first) { first = false; ctx.count(`check.${job}.helped`); }
      ctx.caption(ctx.t(near)); ctx.sayKey(near);
      ctx.point(h.tile(job));
    });
    // No hints for the first 30 seconds: this checks what the child remembers.
    ctx.later(() => { if (first) { first = false; ctx.point(h.tile(job)); ctx.caption(ctx.t(near)); } }, 30000);
  } };
}

/* ---------- Later lessons ---------- */
const save = [
  { id: 'note', title: 'sv.type', say: 'sv.type.say', pic: 'tile:notes', run(ctx) {
    const h = home(ctx); h.open('save', { quiet: true }); h.on('saved', () => ctx.done()); ctx.point(h.q('.w-note-input'));
    ctx.on(h.q('.w-note-input'), 'input', () => ctx.point(h.q('.w-note-save')));
  } },
  { id: 'files', title: 'sv.files', say: 'sv.files.say', pic: 'tile:files', run(ctx) {
    const h = home(ctx); h.open('save', { quiet: true, at: 'files' }); h.on('found', () => ctx.done()); ctx.point(h.q('.w-file'));
  } },
];
const windows = [
  { id: 'min', title: 'wn.min', say: 'wn.min.say', pic: 'ic:minus', run(ctx) {
    const h = home(ctx, { withTaskbar: true }); h.open('chapter', { quiet: true, at: 'page' }); h.on('min', () => ctx.done()); ctx.point(h.minBtn());
  } },
  { id: 'back', title: 'wn.back', say: 'wn.back.say', pic: 'tile:books', run(ctx) {
    const h = home(ctx, { withTaskbar: true }); h.open('chapter', { quiet: true, at: 'page' }); h.minimise(); h.on('restore', () => ctx.done()); ctx.point(h.barBtn());
  } },
];
const code = [
  { id: 'run', title: 'cd.run', say: 'cd.run.say', pic: 'tile:code', run(ctx) {
    const h = home(ctx); h.open('code', { quiet: true }); h.on('run', () => ctx.done({ delay: 2200 })); ctx.point(h.q('.w-run'));
  } },
  { id: 'change', title: 'cd.change', say: 'cd.change.say', pic: 'tile:code', run(ctx) {
    const h = home(ctx); h.open('code', { quiet: true });
    h.on('num', n => ctx.point(n === 8 ? h.q('.w-run') : h.q('.w-num')));
    h.on('run', n => { if (n === 8) ctx.done({ delay: 2200 }); else ctx.point(h.q('.w-num')); });
    ctx.point(h.q('.w-num'));
  } },
  { id: 'open', title: 'cd.open', say: 'job.code.say', pic: 'tile:code', free: true, run: ctx => openApp(ctx, 'code', CODE_URL, 'cd.open') },
];
const life = [
  { id: 'trick', title: 'lf.trick', say: 'lf.trick.say', pic: 'tile:life', kind: 'safe', run: ctx => choice(ctx, {
    msg: 'lf.msg', right: 'lf.right', wrong: 'lf.wrong', okKey: 'lf.ok', badKey: 'lf.bad', rightIcon: 'stop', wrongIcon: 'money', from: 'game',
  }) },
  { id: 'open', title: 'lf.open', say: 'job.life.say', pic: 'tile:life', free: true, run: ctx => openApp(ctx, 'life', LIFE_URL, 'lf.open') },
];
function openApp(ctx, app, url, label) {
  ctx.stage.innerHTML = `<div class="ex ex-trainer"><div class="trainer-card">${tile(app, 'trainer-tile')}
    <div class="trainer-actions"><a class="t-btn t-btn--go" id="app-open" href="${esc(url)}">${tile(app, 'btn-tile')}<span>${esc(ctx.t(label))}</span></a>
    <button class="t-btn t-btn--quiet" id="app-later" type="button"><span>${esc(ctx.t('k.trainer.later'))}</span>${ic('next')}</button></div></div></div>`;
  ctx.on(ctx.stage.querySelector('#app-open'), 'click', () => ctx.markDone());
  ctx.on(ctx.stage.querySelector('#app-later'), 'click', () => ctx.done({ delay: 500 }));
  ctx.point(ctx.stage.querySelector('#app-open'));
}

const desk = Object.fromEntries(osSteps().map(s => [s.id, s]));
const lookup = [
  { id: 'word', title: 'lu.word', say: 'lu.word.say', pic: 'tile:wiki', run(ctx) {
    const h = home(ctx); h.open('lookup', { quiet: true }); h.on('article', () => ctx.done({ delay: 900 })); ctx.point(h.q('.w-word'));
  } },
  { id: 'read', title: 'lu.read', say: 'lu.read.say', pic: 'tile:wiki', run(ctx) {
    const h = home(ctx); h.open('lookup', { quiet: true, at: 'article' }); ctx.point(null);
    ctx.sayKey('lu.article').then(() => ctx.done({ quiet: true, delay: 600 }));
    ctx.later(() => ctx.done({ quiet: true }), 9000);
  } },
];

/** The day-1 trail, in order. `cando` is the end card, not a stop with steps. */
export const DAY1 = [
  { id: 'hello', tile: 'hello', steps: () => [{ id: 'wake', title: 'h.wake', padTitle: 'h.wake.pad', say: 'h.wake.say', padSay: 'h.wake.pad.say', pic: 'mouse:move', padPic: 'pad:move', dev: true, run: wake }] },
  { id: 'point', tile: 'mouse', steps: () => [
    { id: 'point', title: 'p.point', say: 'p.point.say', padSay: 'p.point.pad.say', pic: 'mouse:move', padPic: 'pad:move', dev: true, run: point },
    { id: 'click', title: 'p.click', say: 'p.click.say', padSay: 'p.click.pad.say', pic: 'mouse:click', padPic: 'pad:click', dev: true, run: click },
  ] },
  { id: 'scroll', tile: 'scroll', steps: () => [{ id: 'story', title: 'sc.find', say: 'sc.say', padSay: 'sc.pad.say', pic: 'mouse:wheel', padPic: 'pad:wheel', dev: true, focus: 'stage', run: scrollStory }] },
  { id: 'type', tile: 'keyboard', steps: ctx => [
    { id: 'name', title: 'ty.name', say: ctx.script() === 'Deva' ? 'ty.name.translit.say' : 'ty.name.say', sayVars: { lang: ctx.langName() }, pic: 'key:name', kind: 'keys', run: nameStep },
    { id: 'oops', title: 'ty.oops', say: 'ty.oops.say', pic: 'key:back', kind: 'keys', run: oops },
  ] },
  { id: 'chapter', tile: 'books', real: true, steps: async ctx => (await dockedChapter(ctx)) || chapterSandbox },
  { id: 'ask', tile: 'ask', steps: () => askSteps },
  { id: 'help', tile: 'help', steps: () => helpSteps },
];
export const DAY1_IDS = DAY1.map(s => s.id);

/** One lesson a day after day 1. */
export const DAYS = [
  { id: 'd2', day: 2, tile: 'practice', steps: () => [check('chapter', 'chk.near'), { ...chapterSandbox[0], id: 'again' },
    { id: 'practise', title: 'pr.q', say: 'pr.say', pic: 'tile:practice', run(ctx) { const h = home(ctx); h.open('practice', { quiet: true }); h.on('practised', () => ctx.done({ delay: 1600 })); h.on('miss', () => ctx.miss()); ctx.point(h.q('.w-pr-opt')); } }] },
  { id: 'd3', day: 3, tile: 'safety', steps: () => safetySteps() },
  { id: 'd4', day: 4, tile: 'wiki', steps: () => [check('ask', 'chk.near.ask'), ...lookup] },
  { id: 'd5', day: 5, tile: 'notes', steps: () => save },
  { id: 'd6', day: 6, tile: 'os', steps: () => [...windows, desk.switch] },
  { id: 'd7', day: 7, tile: 'typing', steps: () => [{ id: 'letters', title: 'k.letters', say: 'k.letters.say', pic: 'key:K', focus: 'stage', kind: 'keys', run: letters },
    { id: 'trainer', title: 'k.trainer', say: 'k.trainer.say', pic: 'tile:typing', free: true, run: trainer }] },
  { id: 'd8', day: 8, tile: 'code', steps: () => code },
  { id: 'd9', day: 9, tile: 'life', steps: () => life },
];

/** Skills for later, taught when they are needed (and from the help hub). */
export const LATER = [
  { id: 'x.double', tile: 'files', steps: () => [{ id: 'double', title: 'm.dbl', say: 'm.dbl.say', padTitle: 't.dbl', padSay: 't.dbl.say', pic: 'mouse:dbl', padPic: 'pad:dbl', dev: true, run: double }] },
  { id: 'x.right', tile: 'mouse', steps: () => [{ id: 'right', title: 'm.right', say: 'm.right.say', padTitle: 't.right', padSay: 't.right.say', pic: 'mouse:right', padPic: 'pad:right', dev: true, run: right }] },
  { id: 'x.drag', tile: 'mouse', steps: () => [{ id: 'drag', title: 'm.drag', say: 'm.drag.say', padTitle: 't.drag', padSay: 't.drag.say', pic: 'mouse:drag', padPic: 'pad:drag', dev: true, run: drag }] },
  { id: 'x.twofinger', tile: 'touchpad', steps: () => [{ id: 'scroll', title: 't.scroll', say: 't.scroll.say', pic: 'pad:wheel', run: listScroll }] },
  { id: 'x.shift', tile: 'keyboard', steps: () => [{ id: 'shift', title: 'k.shift', say: 'k.shift.say', pic: 'key:shift', focus: 'stage', kind: 'keys', run: shift }] },
  { id: 'x.quick', tile: 'settings', steps: () => [desk.quick] },
  { id: 'x.time', tile: 'os', steps: () => [desk.time] },
  { id: 'x.trainer', tile: 'typing', steps: () => [{ id: 'trainer', title: 'k.trainer', say: 'k.trainer.say', pic: 'tile:typing', free: true, run: trainer }] },
];

export const ALL = [...DAY1, ...DAYS, ...LATER];
export const find = id => ALL.find(m => m.id === id);
/** The title key of a stop or lesson. */
export const titleOf = id => (DAY1_IDS.includes(id) ? `stop.${id}` : id.startsWith('x.') ? `les.${id}` : id === 'cando' ? 'stop.cando' : `les.${id}`);
