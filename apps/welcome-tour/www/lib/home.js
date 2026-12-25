// A practice copy of the Khoj home screen: one picture per job, Help at the end, and small working copies of the
// apps (a book with chapters, Ask, Practise, the encyclopedia, Notes and Files, Coding). Used when the real app
// isn't on this computer yet, and for the lessons after day 1. Nothing here touches the real system.
import { tile, ic, needle } from './art.js';

const esc = s => String(s).replace(/[&<>"]/g, c => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;' }[c]));

/** The jobs on the home screen, in order. `app` is the tile drawing. */
export const JOBS = [
  { id: 'chapter', app: 'books' }, { id: 'ask', app: 'ask' }, { id: 'practice', app: 'practice' },
  { id: 'lookup', app: 'wiki' }, { id: 'typing', app: 'typing' }, { id: 'code', app: 'code' },
  { id: 'life', app: 'life' }, { id: 'save', app: 'notes' }, { id: 'help', app: 'help' },
];
const BOOKS = [['science', '#FFA94D', '#E8652A'], ['maths', '#4E8EF0', '#1E58C2'], ['english', '#4FD583', '#139B4C'], ['hindi', '#FF7A86', '#D23A55']];

export function createHome(host, ctx, { jobs = JOBS.map(j => j.id), withTaskbar = false } = {}) {
  const { t } = ctx;
  const events = new EventTarget();
  const emit = (type, detail) => events.dispatchEvent(new CustomEvent(type, { detail }));
  host.innerHTML = `<div class="home">
    <header class="home-top"><span class="home-brand">${needle('', 35)}<b>Khoj</b></span><span class="home-hi">${esc(t('home.title'))}</span><span class="home-clock" aria-hidden="true"></span></header>
    <nav class="home-grid" aria-label="${esc(t('home.title'))}">${JOBS.filter(j => jobs.includes(j.id)).map(j => `
      <button type="button" class="home-tile${j.id === 'help' ? ' home-tile--help' : ''}" data-job="${j.id}">
        ${tile(j.app)}<span class="home-job">${esc(t(`job.${j.id}`))}</span></button>`).join('')}
    </nav>
    <section class="home-app k-sheet" hidden aria-modal="false" role="dialog">
      <header class="ha-bar"><span class="ha-tile"></span><span class="ha-name"></span>
        ${withTaskbar ? `<button type="button" class="ha-btn ha-min" aria-label="${esc(t('d.min', { app: '' }).trim())}">${ic('minus')}</button>` : ''}
        <button type="button" class="ha-btn ha-close">${ic('x')}</button></header>
      <div class="ha-body"></div>
    </section>
    ${withTaskbar ? `<nav class="home-bar" aria-label="${esc(t('d.taskbar'))}"></nav>` : ''}
  </div>`;
  const root = host.querySelector('.home');
  const panel = root.querySelector('.home-app');
  const body = panel.querySelector('.ha-body');
  const bar = root.querySelector('.home-bar');
  const clock = root.querySelector('.home-clock');
  const paintClock = () => { clock.textContent = new Date().toLocaleTimeString(ctx.locale(), { hour: 'numeric', minute: '2-digit' }); };
  paintClock();
  ctx.every(paintClock, 20000);
  let current = null;
  let hidden = false;

  const tileOf = job => root.querySelector(`.home-tile[data-job="${job}"]`);
  for (const b of root.querySelectorAll('.home-tile')) {
    b.addEventListener('click', () => open(b.dataset.job));
    b.addEventListener('pointerenter', () => emit('point', b.dataset.job));
    b.addEventListener('focus', () => emit('point', b.dataset.job));
  }
  panel.querySelector('.ha-close').addEventListener('click', () => close());
  panel.querySelector('.ha-min')?.addEventListener('click', () => minimise());

  function open(job, opts = {}) {
    const j = JOBS.find(x => x.id === job);
    if (!j) return;
    if (job === 'help') { ctx.sfx.pop(); emit('open', job); return; }
    current = job;
    hidden = false;
    panel.hidden = false;
    panel.classList.remove('is-hidden');
    panel.dataset.job = job;
    panel.querySelector('.ha-tile').innerHTML = tile(j.app);
    panel.querySelector('.ha-name').textContent = t(`job.${job}`);
    panel.setAttribute('aria-label', t(`job.${job}`));
    panel.querySelector('.ha-close').setAttribute('aria-label', t('d.close', { app: t(`job.${job}`) }));
    APPS[job]?.(body, opts);
    paintBar();
    if (!opts.quiet) { ctx.sfx.pop(); emit('open', job); }
  }
  function close() {
    if (!current) return;
    const was = current;
    current = null;
    panel.hidden = true;
    paintBar();
    ctx.sfx.tick();
    emit('close', was);
  }
  function minimise() {
    if (!current) return;
    hidden = true;
    panel.classList.add('is-hidden');
    paintBar();
    ctx.sfx.tick();
    emit('min', current);
  }
  function restore() {
    if (!current) return;
    hidden = false;
    panel.classList.remove('is-hidden');
    paintBar();
    ctx.sfx.pop();
    emit('restore', current);
  }
  function paintBar() {
    if (!bar) return;
    bar.innerHTML = current ? `<button type="button" class="hb-app${hidden ? '' : ' is-front'}" data-job="${current}" aria-pressed="${!hidden}" aria-label="${esc(t(`job.${current}`))}">${tile(JOBS.find(j => j.id === current).app)}<i class="db-run"></i></button>` : '';
    bar.querySelector('.hb-app')?.addEventListener('click', () => (hidden ? restore() : minimise()));
  }

  /* ---------- The apps ---------- */
  const APPS = {
    chapter(el, { at = 'shelf' } = {}) {
      if (at === 'shelf') {
        el.innerHTML = `<div class="w-books"><p class="w-kicker">${esc(t('ch.class'))}</p><div class="w-shelf">${BOOKS.map(([k, a, b]) => `
          <button type="button" class="w-book" data-book="${k}"><span class="w-cover" style="--a:${a};--b:${b}" data-n="7"><span class="w-spine"></span></span><span class="w-title">${esc(t(`d.books.${k}`))}</span></button>`).join('')}</div></div>`;
        for (const b of el.querySelectorAll('.w-book')) b.addEventListener('click', () => {
          ctx.sfx.tick();
          if (b.dataset.book !== 'science') { b.classList.remove('is-shake'); void b.offsetWidth; b.classList.add('is-shake'); emit('book', b.dataset.book); return; }
          emit('book', 'science');
          APPS.chapter(el, { at: 'chapters' });
        });
      } else if (at === 'chapters') {
        el.innerHTML = `<div class="w-chapters"><p class="w-kicker">${esc(t('d.books.science'))} · ${esc(t('ch.class'))}</p><ol class="w-chlist">${[1, 2, 3].map(n => `
          <li><button type="button" class="w-ch" data-ch="${n}"><span class="w-ch-n k-num">${n}</span><span>${esc(t(`ch.c${n}`))}</span></button></li>`).join('')}</ol></div>`;
        for (const b of el.querySelectorAll('.w-ch')) b.addEventListener('click', () => {
          ctx.sfx.tick();
          emit('chapter', Number(b.dataset.ch));
          if (b.dataset.ch === '1') APPS.chapter(el, { at: 'page' });
        });
      } else {
        el.innerHTML = `<div class="w-reader" tabindex="0" role="region" aria-label="${esc(t('ch.c1'))}">
          <article class="w-page"><h3>${esc(t('ch.c1'))}</h3>
          ${Array.from({ length: 5 }, (_, i) => `<p class="w-lines">${'<i></i>'.repeat(4 + (i % 2))}<i style="width:${40 + i * 9}%"></i></p>${i === 1 ? '<figure class="w-leaf" aria-hidden="true"><svg viewBox="0 0 120 70"><path d="M10 60 C 30 10, 90 0, 110 10 C 100 40, 60 70, 10 60z" fill="#3FB66B"/><path d="M14 58 C 50 40, 80 25, 106 12" stroke="#E7F7EC" stroke-width="2.4" fill="none"/></svg></figure>' : ''}`).join('')}
          <p class="w-pageno k-num">${esc(t('ch.page', { n: 1 }))}</p></article></div>`;
        const r = el.querySelector('.w-reader');
        let sent = false;
        r.addEventListener('scroll', () => {
          if (sent) return;
          if (r.scrollHeight - r.clientHeight - r.scrollTop <= 8) { sent = true; emit('scrolled', 1); }
        }, { passive: true });
      }
    },
    ask(el) {
      el.innerHTML = `<div class="w-ask">
        <div class="w-ask-log" aria-live="polite"></div>
        <div class="w-ask-chips">${[1, 2, 3].map(n => `<button type="button" class="w-chip" data-q="ask.q${n}">${ic('search')}<span>${esc(t(`ask.q${n}`))}</span></button>`).join('')}</div>
        <div class="w-ask-composer"><span class="w-ask-ph">${esc(t('ask.ph'))}</span><button type="button" class="w-ask-mic" aria-label="${esc(t('ask.mic'))}">${ic('mic')}</button></div>
      </div>`;
      const log = el.querySelector('.w-ask-log');
      const chips = el.querySelector('.w-ask-chips');
      const ask = q => {
        if (el.querySelector('.w-ask').classList.contains('is-asked')) return;
        el.querySelector('.w-ask').classList.add('is-asked');
        ctx.sfx.tick();
        chips.hidden = true;
        log.innerHTML = `<p class="w-q">${esc(t(q))}</p><p class="w-wait"><span class="w-dots"><i></i><i></i><i></i></span>${esc(t('ask.thinking'))}</p>`;
        emit('asked', q);
        ctx.later(() => {
          log.innerHTML = `<p class="w-q">${esc(t(q))}</p><div class="w-a"><p>${esc(t('ask.a'))}</p>
            <div class="cite"><svg viewBox="0 0 38 50" class="cite-cover" aria-hidden="true"><use href="#cover-sci"/></svg><span><small>[1]</small>${esc(t('ask.cite'))}</span></div></div>`;
          emit('answered', q);
        }, 900);
      };
      for (const c of el.querySelectorAll('.w-chip')) c.addEventListener('click', () => ask(c.dataset.q));
      // No speech-to-text here: the mic shows how it would listen, then offers the first doubt.
      el.querySelector('.w-ask-mic').addEventListener('click', e => { e.currentTarget.classList.add('is-on'); ctx.later(() => ask('ask.q1'), 700); });
    },
    practice(el) {
      const qs = [['pr.q1', ['7', '6', '8'], 0], ['pr.q2', ['2', '5', '20'], 1], ['pr.q3', ['0.25', '0.5'], 1]];
      let i = 0;
      const paint = () => {
        const [q, opts] = qs[i];
        el.innerHTML = `<div class="w-practice"><ol class="w-pr-dots" aria-hidden="true">${qs.map((_, n) => `<li class="${n < i ? 'is-on' : ''}"></li>`).join('')}</ol>
          <p class="w-pr-q">${esc(t(q))}</p><div class="w-pr-opts">${opts.map((o, n) => `<button type="button" class="w-pr-opt k-num" data-n="${n}">${esc(o)}</button>`).join('')}</div>
          <p class="w-pr-note" aria-live="polite"></p></div>`;
        for (const b of el.querySelectorAll('.w-pr-opt')) b.addEventListener('click', () => {
          const note = el.querySelector('.w-pr-note');
          if (Number(b.dataset.n) === qs[i][2]) {
            b.classList.add('is-right'); note.textContent = t('pr.right'); ctx.sfx.ok();
            i++;
            emit('answer', i);
            if (i < qs.length) ctx.later(paint, 700); else emit('practised', i);
          } else { b.classList.add('is-no'); b.disabled = true; note.textContent = t('pr.again'); ctx.sfx.tick(); emit('miss', i); }
        });
      };
      paint();
    },
    lookup(el, { at = 'chapter' } = {}) {
      if (at === 'chapter') {
        const w = t('lu.word.w');
        const text = esc(t('lu.text')).replace(esc(w), `<button type="button" class="w-word">${esc(w)}</button>`);
        el.innerHTML = `<div class="w-reader w-reader--short"><article class="w-page"><h3>${esc(t('ch.c1'))}</h3><p class="w-text">${text}</p><p class="w-lines"><i></i><i></i><i style="width:60%"></i></p></article></div>`;
        el.querySelector('.w-word')?.addEventListener('click', () => { emit('word', w); APPS.lookup(el, { at: 'article' }); });
      } else {
        el.innerHTML = `<div class="w-wiki"><p class="w-wiki-src">${tile('wiki')}<span>${esc(t('job.lookup'))}</span></p><h3>${esc(t('lu.word.w'))}</h3><p>${esc(t('lu.article'))}</p><p class="w-lines"><i></i><i style="width:70%"></i></p></div>`;
        emit('article', 1);
      }
    },
    save(el, { at = 'note' } = {}) {
      if (at === 'note') {
        el.innerHTML = `<div class="w-note"><label class="w-note-field"><span class="k-visually-hidden">${esc(t('sv.note'))}</span>
          <input class="name-input w-note-input" type="text" maxlength="80" autocomplete="off" spellcheck="false" placeholder="${esc(t('sv.ph'))}"></label>
          <button type="button" class="t-btn t-btn--go w-note-save">${ic('check')}<span>${esc(t('sv.save'))}</span></button>
          <p class="w-note-saved" aria-live="polite"></p></div>`;
        const inp = el.querySelector('input');
        ctx.later(() => inp.focus(), 60);
        el.querySelector('.w-note-save').addEventListener('click', () => {
          if (!inp.value.trim()) { ctx.bad(inp); return; }
          // Kept in memory only, for the next step: a practice note is never written anywhere.
          ctx.memo.note = inp.value.trim().slice(0, 80);
          el.querySelector('.w-note-saved').textContent = t('sv.saved');
          emit('saved', 1);
        });
      } else {
        el.innerHTML = `<div class="w-files"><p class="w-kicker">${tile('files')}<span>${esc(t('empty.files'))}</span></p>
          <button type="button" class="w-file">${tile('notes')}<span>${esc(ctx.memo.note || t('sv.note'))}</span></button></div>`;
        el.querySelector('.w-file').addEventListener('click', () => { ctx.sfx.ok(); emit('found', 1); });
      }
    },
    code(el) {
      let n = 5;
      const paint = (drawn = false) => {
        el.innerHTML = `<div class="w-code"><div class="w-code-src" role="group" aria-label="${esc(t('cd.code'))}">
            <p><b>for</b> i <b>in</b> range(<button type="button" class="w-num k-num" aria-label="${n}">${n}</button>):</p>
            <p class="w-code-in">forward(100)</p><p class="w-code-in">right(${n === 5 ? 144 : 135})</p></div>
          <div class="w-code-out">${drawn ? star(n) : ''}</div>
          <button type="button" class="t-btn t-btn--go w-run">${ic('play')}<span>${esc(t('cd.run'))}</span></button></div>`;
        el.querySelector('.w-run').addEventListener('click', () => { ctx.sfx.pop(); paint(true); emit('run', n); });
        el.querySelector('.w-num').addEventListener('click', () => { n = n === 5 ? 8 : 5; ctx.sfx.tick(); paint(false); emit('num', n); });
      };
      paint();
    },
  };

  return {
    root, events, panel,
    on: (type, fn) => events.addEventListener(type, e => fn(e.detail)),
    tile: tileOf, open, close, minimise, restore,
    get current() { return current; },
    closeBtn: () => panel.querySelector('.ha-close'),
    minBtn: () => panel.querySelector('.ha-min'),
    barBtn: () => bar?.querySelector('.hb-app'),
    q: sel => root.querySelector(sel),
  };
}

function star(n) {
  const turn = n === 5 ? 144 : 135;
  let x = 0, y = 0, a = 0;
  const pts = [[0, 0]];
  for (let i = 0; i < n; i++) { x += Math.cos(a * Math.PI / 180) * 100; y += Math.sin(a * Math.PI / 180) * 100; pts.push([x, y]); a += turn; }
  const xs = pts.map(p => p[0]), ys = pts.map(p => p[1]);
  const minx = Math.min(...xs), miny = Math.min(...ys), w = Math.max(...xs) - minx, h = Math.max(...ys) - miny;
  return `<svg viewBox="${minx - 10} ${miny - 10} ${w + 20} ${h + 20}" aria-hidden="true"><polyline points="${pts.map(p => p.join(',')).join(' ')}" fill="none" stroke="var(--k-primary)" stroke-width="5" stroke-linejoin="round" stroke-linecap="round" class="w-star"/></svg>`;
}
