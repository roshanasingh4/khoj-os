// Mouse and touchpad: the same six exercises, with the words and pictures for each device.
// move, click, double-click, right-click, drag and drop, scroll. Each also works from the keyboard.
import { ic, tile, wallpaper } from './art.js';

const esc = s => String(s).replace(/[&<>"]/g, c => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;' }[c]));

export function pointerSteps(dev) {
  const p = dev === 'mouse' ? 'm' : 't';
  const pic = a => `${dev}:${a}`;
  return [
    { id: 'move', title: `${p}.move`, say: `${p}.move.say`, pic: pic(dev === 'mouse' ? 'move' : 'move'), run: move },
    { id: 'click', title: `${p}.click`, say: `${p}.click.say`, pic: pic('click'), run: click },
    { id: 'double', title: `${p}.dbl`, say: `${p}.dbl.say`, pic: pic('dbl'), run: double },
    { id: 'right', title: `${p}.right`, say: `${p}.right.say`, pic: pic('right'), run: right },
    { id: 'drag', title: `${p}.drag`, say: `${p}.drag.say`, pic: pic('drag'), run: drag },
    { id: 'scroll', title: `${p}.scroll`, say: `${p}.scroll.say`, pic: pic('wheel'), run: scroll },
  ];
}

/* Move: light every star by passing the arrow over it. */
function move(ctx) {
  const { stage, t } = ctx;
  const spots = [[14, 26], [32, 72], [50, 30], [68, 70], [86, 32]];
  stage.innerHTML = `<div class="ex ex-stars">
    <svg class="ex-stars-line" viewBox="0 0 100 100" preserveAspectRatio="none" aria-hidden="true"><polyline points="${spots.map(s => s.join(',')).join(' ')}"/></svg>
    ${spots.map(([x, y], i) => `<button type="button" class="star" style="left:${x}%;top:${y}%" aria-pressed="false" aria-label="${esc(t('x.star', { n: i + 1 }))}">${ic('star')}</button>`).join('')}
  </div>`;
  const stars = [...stage.querySelectorAll('.star')];
  const light = b => {
    if (b.getAttribute('aria-pressed') === 'true') return;
    b.setAttribute('aria-pressed', 'true');
    ctx.sfx.pop();
    const left = stars.filter(s => s.getAttribute('aria-pressed') !== 'true');
    stage.querySelector('.ex-stars').style.setProperty('--lit', String(stars.length - left.length));
    if (!left.length) ctx.done();
    else ctx.point(left[0]);
  };
  for (const b of stars) {
    ctx.on(b, 'pointerenter', () => light(b));
    ctx.on(b, 'focus', () => light(b));
    ctx.on(b, 'click', () => light(b));
  }
  ctx.point(stars[0]);
}

/* Click: the glowing circle, three times, in three places. */
function click(ctx) {
  const { stage, t } = ctx;
  const spots = [[30, 46], [70, 40], [50, 62]];
  stage.innerHTML = `<div class="ex ex-click">
    <button type="button" class="target" aria-label="${esc(t('x.circle'))}"><span class="target-core"></span></button>
    <ol class="pips" aria-hidden="true"><li></li><li></li><li></li></ol>
  </div>`;
  const b = stage.querySelector('.target');
  const pips = [...stage.querySelectorAll('.pips li')];
  let n = 0;
  const place = () => { b.style.left = `${spots[n][0]}%`; b.style.top = `${spots[n][1]}%`; };
  place();
  ctx.on(b, 'click', () => {
    if (n >= 3) return;
    pips[n].classList.add('is-on');
    ctx.good(b);
    n++;
    if (n === 3) { b.classList.add('is-lit'); ctx.done(); return; }
    b.classList.add('is-hop');
    ctx.later(() => { place(); b.classList.remove('is-hop'); }, 160);
  });
  ctx.point(b);
}

/* Double-click: open the folder. One click wiggles it and shows "two times". */
export function double(ctx) {
  const { stage, t } = ctx;
  stage.innerHTML = `<div class="ex ex-folder">
    <button type="button" class="folder" aria-label="${esc(t('x.folder'))}" aria-expanded="false">
      <span class="folder-back"></span>
      <span class="folder-photo">${wallpaper({ id: 'fp', calm: true })}</span>
      <span class="folder-front"></span>
    </button>
    <p class="ex-tag" aria-hidden="true"><span class="tag-dots"><i></i><i></i></span><span>${esc(t('x.twice'))}</span></p>
  </div>`;
  const f = stage.querySelector('.folder');
  const tag = stage.querySelector('.ex-tag');
  let timer = 0;
  const open = () => {
    if (f.getAttribute('aria-expanded') === 'true') return;
    clearTimeout(timer);
    f.setAttribute('aria-expanded', 'true');
    f.setAttribute('aria-label', t('x.folder.open'));
    ctx.done();
  };
  ctx.on(f, 'dblclick', open);
  ctx.on(f, 'click', e => {
    if (e.detail === 0) { open(); return; }        // Enter or Space from the keyboard
    if (e.detail !== 1) return;
    clearTimeout(timer);
    timer = ctx.later(() => {
      if (f.getAttribute('aria-expanded') === 'true') return;
      ctx.sfx.tick();
      f.classList.remove('is-wiggle'); void f.offsetWidth; f.classList.add('is-wiggle');
      tag.classList.remove('is-on'); void tag.offsetWidth; tag.classList.add('is-on');
      ctx.hint();
    }, 420);
  });
  ctx.point(f);
}

/* Right-click: a menu of colours for the flower. */
const COLOURS = [['haldi', '#E9A21F'], ['rose', '#E0567A'], ['neel', '#1446A0'], ['teal', '#0D9488']];
function flower(colour) {
  const petals = Array.from({ length: 8 }, (_, i) => `<ellipse cx="60" cy="34" rx="13" ry="24" transform="rotate(${i * 45} 60 60)"/>`).join('');
  return `<svg viewBox="0 0 120 150" aria-hidden="true" focusable="false"><path d="M60 92 C 58 112, 62 128, 60 148" class="fl-stem"/><path d="M60 122 c -18 -2 -26 -14 -28 -22 c 14 0 24 8 28 22z" class="fl-leaf"/><g class="fl-petals" style="fill:${colour}">${petals}</g><circle cx="60" cy="60" r="13" class="fl-heart"/></svg>`;
}
export function right(ctx) {
  const { stage, t } = ctx;
  stage.innerHTML = `<div class="ex ex-right">
    <button type="button" class="flower" aria-haspopup="menu" aria-expanded="false" aria-label="${esc(t('x.flower'))}">${flower('#C3CAD6')}</button>
    <div class="ctx-menu k-sheet" role="menu" hidden aria-label="${esc(t('x.colour'))}">
      ${COLOURS.map(([k, c]) => `<button type="button" role="menuitem" class="ctx-item" data-c="${c}"><span class="swatch" style="background:${c}"></span><span>${esc(t(`x.c.${k}`))}</span></button>`).join('')}
    </div>
  </div>`;
  const fl = stage.querySelector('.flower');
  const menu = stage.querySelector('.ctx-menu');
  const items = [...menu.querySelectorAll('.ctx-item')];
  const openMenu = (x, y, keyboard) => {
    const r = stage.getBoundingClientRect();
    menu.hidden = false;
    const mw = menu.offsetWidth, mh = menu.offsetHeight;
    menu.style.left = `${Math.min(Math.max(8, x - r.left), r.width - mw - 8)}px`;
    menu.style.top = `${Math.min(Math.max(8, y - r.top), r.height - mh - 8)}px`;
    fl.setAttribute('aria-expanded', 'true');
    ctx.sfx.pop();
    ctx.point(items[0]);
    if (keyboard) items[0].focus();
  };
  const closeMenu = () => { menu.hidden = true; fl.setAttribute('aria-expanded', 'false'); };
  ctx.on(fl, 'contextmenu', e => {
    e.preventDefault();
    const kb = e.clientX === 0 && e.clientY === 0;
    const r = fl.getBoundingClientRect();
    openMenu(kb ? r.left + r.width * .7 : e.clientX, kb ? r.top + r.height * .4 : e.clientY, kb);
  });
  ctx.on(fl, 'click', e => {
    if (e.detail === 0) { const r = fl.getBoundingClientRect(); openMenu(r.right - 10, r.top + 20, true); return; }
    // A left click: show that it's the other button.
    ctx.sfx.tick(); ctx.hint();
  });
  ctx.on(menu, 'keydown', e => {
    const i = items.indexOf(document.activeElement);
    if (e.key === 'ArrowDown') { e.preventDefault(); items[(i + 1) % items.length].focus(); }
    if (e.key === 'ArrowUp') { e.preventDefault(); items[(i - 1 + items.length) % items.length].focus(); }
    if (e.key === 'Escape') { e.preventDefault(); closeMenu(); fl.focus(); ctx.point(fl); }
  });
  ctx.on(document, 'pointerdown', e => { if (!menu.hidden && !menu.contains(e.target) && e.button === 0) { closeMenu(); ctx.point(fl); } });
  for (const it of items) ctx.on(it, 'click', () => {
    fl.querySelector('.fl-petals').style.fill = it.dataset.c;
    fl.classList.add('is-bloom');
    closeMenu();
    fl.focus({ preventScroll: true });
    ctx.done();
  });
  ctx.point(fl);
}

/* Drag and drop: three shapes into their outlines. Keyboard: Space picks a shape up, then choose its outline. */
const SHAPES = {
  circle: '<circle cx="40" cy="40" r="30"/>',
  triangle: '<path d="M40 9 L72 68 H8 Z"/>',
  square: '<rect x="11" y="11" width="58" height="58" rx="6"/>',
};
export function drag(ctx) {
  const { stage, t } = ctx;
  const order = ['circle', 'triangle', 'square'];
  const slots = ['square', 'circle', 'triangle'];
  const name = k => t(`x.shape.${k}`);
  stage.innerHTML = `<div class="ex ex-drag">
    <div class="shapes">${order.map(k => `<button type="button" class="shape shape--${k}" data-shape="${k}" aria-pressed="false" aria-label="${esc(name(k))}"><svg viewBox="0 0 80 80" aria-hidden="true">${SHAPES[k]}</svg></button>`).join('')}</div>
    <div class="drag-path" aria-hidden="true">${ic('next')}</div>
    <div class="slots">${slots.map(k => `<button type="button" class="slot slot--${k}" data-slot="${k}" aria-label="${esc(t('x.slot', { shape: name(k) }))}"><svg viewBox="0 0 80 80" aria-hidden="true">${SHAPES[k]}</svg></button>`).join('')}</div>
  </div>`;
  const shapes = [...stage.querySelectorAll('.shape')];
  const slotEls = [...stage.querySelectorAll('.slot')];
  let picked = null;
  const left = () => shapes.filter(s => !s.classList.contains('is-placed'));
  const aim = () => { const s = left()[0]; if (s) ctx.point(s); };
  const place = (s, slot) => {
    s.classList.add('is-placed');
    s.style.transform = '';
    s.setAttribute('aria-pressed', 'false');
    s.disabled = true;
    slot.classList.add('is-filled');
    slot.disabled = true;
    ctx.good(slot);
    picked = null;
    if (!left().length) ctx.done(); else aim();
  };
  const slotAt = (x, y) => slotEls.find(sl => { const r = sl.getBoundingClientRect(); return x >= r.left - 12 && x <= r.right + 12 && y >= r.top - 12 && y <= r.bottom + 12; });

  for (const s of shapes) {
    let start = null;
    ctx.on(s, 'pointerdown', e => {
      if (e.button !== 0 || s.disabled) return;
      e.preventDefault();
      s.setPointerCapture(e.pointerId);
      start = { x: e.clientX, y: e.clientY, moved: false };
      s.classList.add('is-drag');
      ctx.sfx.tick();
      ctx.point(slotEls.find(sl => sl.dataset.slot === s.dataset.shape));
    });
    ctx.on(s, 'pointermove', e => {
      if (!start) return;
      const dx = e.clientX - start.x, dy = e.clientY - start.y;
      if (Math.abs(dx) + Math.abs(dy) > 4) start.moved = true;
      s.style.transform = `translate(${dx}px, ${dy}px) scale(1.06)`;
      for (const sl of slotEls) sl.classList.toggle('is-over', sl === slotAt(e.clientX, e.clientY));
    });
    const end = e => {
      if (!start) return;
      const moved = start.moved;
      start = null;
      s.classList.remove('is-drag');
      for (const sl of slotEls) sl.classList.remove('is-over');
      const sl = slotAt(e.clientX, e.clientY);
      if (sl && sl.dataset.slot === s.dataset.shape && !sl.disabled) { place(s, sl); return; }
      s.style.transform = '';
      if (sl) ctx.bad(sl);
      else if (!moved) ctx.hint();
      aim();
    };
    ctx.on(s, 'pointerup', end);
    ctx.on(s, 'pointercancel', end);
    ctx.on(s, 'click', e => {
      if (e.detail !== 0 || s.disabled) return;          // keyboard only
      for (const o of shapes) o.setAttribute('aria-pressed', String(o === s));
      picked = s;
      ctx.sfx.tick();
      ctx.announce(t('x.picked', { shape: name(s.dataset.shape) }), true);
      const target = slotEls.find(sl => sl.dataset.slot === s.dataset.shape);
      ctx.point(target);
    });
  }
  for (const sl of slotEls) ctx.on(sl, 'click', e => {
    if (!picked || e.detail !== 0) return;
    if (sl.dataset.slot === picked.dataset.shape) { const s = picked; place(s, sl); s.blur(); sl.blur(); (left()[0] || stage).focus?.(); }
    else ctx.bad(sl);
  });
  aim();
}

/* Scroll: a long list with a star at the end. */
export function scroll(ctx) {
  const { stage, t } = ctx;
  const apps = ['books', 'notes', 'wiki', 'python', 'typing', 'calc', 'files', 'settings', 'ask', 'books', 'notes', 'wiki'];
  stage.innerHTML = `<div class="ex ex-scroll">
    <div class="scroller" tabindex="0" role="region" aria-label="${esc(t('x.scroller'))}">
      <div class="scroll-list">
        ${apps.map((a, i) => `<div class="scroll-row" aria-hidden="true">${tile(a)}<span class="sr-lines"><i style="width:${50 + ((i * 37) % 40)}%"></i><i style="width:${30 + ((i * 53) % 45)}%"></i></span></div>`).join('')}
        <div class="scroll-end"><span class="scroll-star" aria-hidden="true">${ic('star')}</span></div>
      </div>
    </div>
    <div class="scroll-cue" aria-hidden="true"><span></span></div>
  </div>`;
  const sc = stage.querySelector('.scroller');
  const bar = stage.querySelector('.scroll-cue span');
  const check = () => {
    const max = sc.scrollHeight - sc.clientHeight;
    bar.style.setProperty('--p', String(max > 0 ? sc.scrollTop / max : 1));
    if (max - sc.scrollTop <= 6) {
      stage.querySelector('.ex-scroll').classList.add('is-found');
      ctx.announce(t('x.found'), true);
      ctx.done({ words: 'x.found' });
    }
  };
  ctx.on(sc, 'scroll', check, { passive: true });
  ctx.point(sc);
}
