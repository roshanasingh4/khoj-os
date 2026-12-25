// Keyboard: find letters, Space, Enter, Backspace, Shift, your name in English and in Hindi, then the typing trainer.
// A picture of the keyboard lights the key to press and shows every key the child presses.
import { toDevanagari, hasDevanagari } from './translit.js';
import { TYPING_TRAINER_URL } from './links.js';
import { ic, tile } from './art.js';

const esc = s => String(s).replace(/[&<>"]/g, c => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;' }[c]));

// US layout, in key units (1 = a letter key). [code, label, width]
const ROWS = [
  [['Backquote', '`'], ['Digit1', '1'], ['Digit2', '2'], ['Digit3', '3'], ['Digit4', '4'], ['Digit5', '5'], ['Digit6', '6'], ['Digit7', '7'], ['Digit8', '8'], ['Digit9', '9'], ['Digit0', '0'], ['Minus', '-'], ['Equal', '='], ['Backspace', '⌫ Backspace', 2]],
  [['Tab', 'Tab', 1.5], ['KeyQ', 'Q'], ['KeyW', 'W'], ['KeyE', 'E'], ['KeyR', 'R'], ['KeyT', 'T'], ['KeyY', 'Y'], ['KeyU', 'U'], ['KeyI', 'I'], ['KeyO', 'O'], ['KeyP', 'P'], ['BracketLeft', '['], ['BracketRight', ']'], ['Backslash', '\\', 1.5]],
  [['CapsLock', 'Caps', 1.75], ['KeyA', 'A'], ['KeyS', 'S'], ['KeyD', 'D'], ['KeyF', 'F'], ['KeyG', 'G'], ['KeyH', 'H'], ['KeyJ', 'J'], ['KeyK', 'K'], ['KeyL', 'L'], ['Semicolon', ';'], ['Quote', "'"], ['Enter', '↵ Enter', 2.25]],
  [['ShiftLeft', '⇧ Shift', 2.25], ['KeyZ', 'Z'], ['KeyX', 'X'], ['KeyC', 'C'], ['KeyV', 'V'], ['KeyB', 'B'], ['KeyN', 'N'], ['KeyM', 'M'], ['Comma', ','], ['Period', '.'], ['Slash', '/'], ['ShiftRight', '⇧ Shift', 2.75]],
  [['ControlLeft', 'Ctrl', 1.5], ['MetaLeft', '', 1.25], ['AltLeft', 'Alt', 1.25], ['Space', '', 6.25], ['AltRight', 'Alt', 1.25], ['ContextMenu', '', 1.25], ['ControlRight', 'Ctrl', 1.5]],
];
function keyboardSvgless(t) {
  return `<div class="kb" role="img" aria-label="${esc(t('k.keyboard'))}">${ROWS.map(r => `<div class="kb-row">${r.map(([code, label, w = 1]) => `<span class="kb-key${label.length > 2 ? ' kb-key--word' : ''}" data-code="${code}" style="--w:${w}">${esc(label)}</span>`).join('')}</div>`).join('')}</div>`;
}

export function keyboardSteps() {
  const base = { focus: 'stage', kind: 'keys' };
  return [
    { ...base, id: 'letters', title: 'k.letters', say: 'k.letters.say', pic: 'key:K', run: letters },
    { ...base, id: 'space', title: 'k.space', say: 'k.space.say', pic: 'key:space', run: space },
    { ...base, id: 'enter', title: 'k.enter', say: 'k.enter.say', pic: 'key:enter', run: enter },
    { ...base, id: 'backspace', title: 'k.back', say: 'k.back.say', pic: 'key:back', run: backspace },
    { ...base, id: 'shift', title: 'k.shift', say: 'k.shift.say', pic: 'key:shift', run: shift },
    { id: 'name', title: 'k.name', say: 'k.name.say', pic: 'key:name', kind: 'keys', run: nameEn },
    { id: 'hindi', title: 'k.hindi', say: 'k.hindi.say', pic: 'key:hi', kind: 'keys', run: nameHi },
    { id: 'trainer', title: 'k.trainer', say: 'k.trainer.say', pic: 'tile:typing', free: true, run: trainer },
  ];
}

/* Shared: the keyboard picture, key flashes, and a keydown listener that ignores keys meant for the tour's own
   buttons (a focused Skip or Back button keeps its Enter and Space). */
function frame(ctx, inner) {
  ctx.stage.tabIndex = -1;
  ctx.stage.innerHTML = `<div class="ex ex-keys"><div class="keys-card">${inner}</div>${keyboardSvgless(ctx.t)}</div>`;
  const kb = ctx.stage.querySelector('.kb');
  const keyEl = code => kb.querySelector(`[data-code="${code}"]`);
  const flash = (code, cls = 'is-down') => { const k = keyEl(code); if (!k) return; k.classList.remove(cls); void k.offsetWidth; k.classList.add(cls); };
  ctx.on(document, 'keydown', e => { const k = keyEl(e.code); if (k) k.classList.add('is-held'); }, true);
  ctx.on(document, 'keyup', e => { const k = keyEl(e.code); if (k) k.classList.remove('is-held'); }, true);
  ctx.on(window, 'blur', () => kb.querySelectorAll('.is-held').forEach(k => k.classList.remove('is-held')));
  const want = (...codes) => { kb.querySelectorAll('.is-want').forEach(k => k.classList.remove('is-want')); for (const c of codes) keyEl(c)?.classList.add('is-want'); };
  const ours = () => { const a = document.activeElement; return !a || a === document.body || a === ctx.stage || ctx.stage.contains(a); };
  const onKey = fn => ctx.on(document, 'keydown', e => { if (!ours() || e.isComposing) return; fn(e); });
  return { kb, keyEl, flash, want, onKey, card: ctx.stage.querySelector('.keys-card') };
}

function letters(ctx) {
  const seq = ['K', 'H', 'O', 'J'];
  let i = 0;
  const f = frame(ctx, `<div class="letter-row">${seq.map((l, n) => `<span class="letter${n === 0 ? ' is-now' : ''}">${l}</span>`).join('')}</div>`);
  const els = [...f.card.querySelectorAll('.letter')];
  const aim = () => { f.want(`Key${seq[i]}`); ctx.point(f.keyEl(`Key${seq[i]}`)); };
  aim();
  f.onKey(e => {
    if (e.ctrlKey || e.altKey || e.metaKey) return;
    if (e.code === `Key${seq[i]}`) {
      e.preventDefault();
      els[i].classList.remove('is-now'); els[i].classList.add('is-done');
      ctx.good(els[i]);
      i++;
      if (i === seq.length) { f.want(); ctx.done(); return; }
      els[i].classList.add('is-now');
      aim();
      ctx.say(ctx.t('k.press', { key: seq[i] }));
    } else if (/^Key[A-Z]$/.test(e.code)) {
      e.preventDefault();
      f.flash(e.code, 'is-wrong');
      ctx.sfx.tick();
    }
  });
}

function space(ctx) {
  const f = frame(ctx, `<div class="words"><span class="word">Khoj</span><span class="gap"></span><span class="word">OS</span></div>`);
  f.want('Space'); ctx.point(f.keyEl('Space'));
  f.onKey(e => {
    if (e.code !== 'Space' || e.ctrlKey) return;
    e.preventDefault();
    f.card.querySelector('.words').classList.add('is-apart');
    ctx.done();
  });
}

function enter(ctx) {
  const f = frame(ctx, `<div class="send"><span class="bubble">${ic('send')}</span><span class="send-track"></span><span class="send-to">${tile('notes')}</span></div>`);
  f.want('Enter'); ctx.point(f.keyEl('Enter'));
  f.onKey(e => {
    if (e.key !== 'Enter') return;
    e.preventDefault();
    f.card.querySelector('.send').classList.add('is-sent');
    ctx.done();
  });
}

function backspace(ctx) {
  const f = frame(ctx, `<div class="tiles-row">${['K', 'H', 'O', 'J'].map(l => `<span class="ltile">${l}</span>`).join('')}<span class="ltile ltile--extra">J</span><span class="caret"></span></div>`);
  f.want('Backspace'); ctx.point(f.keyEl('Backspace'));
  f.onKey(e => {
    if (e.key !== 'Backspace') return;
    e.preventDefault();
    const x = f.card.querySelector('.ltile--extra');
    if (!x) return;
    x.classList.add('is-gone');
    ctx.later(() => x.remove(), 220);
    ctx.done();
  });
}

function shift(ctx) {
  const f = frame(ctx, `<div class="shift-show"><span class="glyph glyph--small">a</span><span class="shift-arrow">${ic('next')}</span><span class="glyph glyph--big" data-g="A"></span></div>`);
  const show = f.card.querySelector('.shift-show');
  f.want('ShiftLeft', 'ShiftRight'); ctx.point(f.keyEl('ShiftLeft'));
  const held = e => show.classList.toggle('is-shift', e.shiftKey);
  ctx.on(document, 'keydown', e => { held(e); if (e.key === 'Shift') { f.want('KeyA'); ctx.point(f.keyEl('KeyA')); } });
  ctx.on(document, 'keyup', e => { held(e); if (e.key === 'Shift' && !show.classList.contains('is-made')) { f.want('ShiftLeft', 'ShiftRight'); ctx.point(f.keyEl('ShiftLeft')); } });
  f.onKey(e => {
    if (e.code !== 'KeyA' || e.ctrlKey) return;
    e.preventDefault();
    if (e.key === 'A') { show.classList.add('is-made'); f.want(); ctx.done(); }
    else { f.flash('ShiftLeft', 'is-wrong'); f.flash('ShiftRight', 'is-wrong'); ctx.sfx.tick(); ctx.hint(); }
  });
}

function nameEn(ctx) {
  const { t } = ctx;
  const f = frame(ctx, `<label class="name-field"><span class="name-label">${esc(t('k.name.label'))}</span>
    <input class="name-input" id="name-en" type="text" autocomplete="off" autocapitalize="words" spellcheck="false" maxlength="30" lang="en" value="${esc(ctx.names.en || '')}"></label>
    <span class="name-enter">${esc(t('k.enter'))} ↵</span>`);
  const inp = f.card.querySelector('input');
  f.want();
  ctx.later(() => { inp.focus(); inp.setSelectionRange(inp.value.length, inp.value.length); }, 60);
  ctx.point(inp);
  const sync = () => { const ok = inp.value.trim().length > 0; f.want(...(ok ? ['Enter'] : [])); f.card.classList.toggle('is-ready', ok); };
  sync();
  ctx.on(inp, 'input', () => { ctx.sfx.tick(); sync(); });
  ctx.on(inp, 'keydown', e => {
    if (e.key !== 'Enter' || e.isComposing) return;
    e.preventDefault();
    const v = inp.value.trim().replace(/\s+/g, ' ');
    if (!v) { ctx.bad(inp); return; }
    ctx.setName('en', v);
    inp.blur();
    ctx.done();
  });
}

function nameHi(ctx) {
  const { t } = ctx;
  let hi = false;
  const f = frame(ctx, `<div class="ime-row"><span class="ime-chip" aria-live="polite"><b class="ime-flag">EN</b><span class="ime-name"></span></span><span class="ime-how"><kbd>Ctrl</kbd>+<kbd>Space</kbd></span></div>
    <label class="name-field"><span class="name-label">${esc(t('k.hindi.label'))}</span>
    <input class="name-input" id="name-hi" type="text" autocomplete="off" spellcheck="false" maxlength="40" lang="hi" value="${esc(ctx.names.hi || '')}"></label>
    <p class="ime-preview" aria-hidden="true"><span class="ime-latin"></span><span class="ime-arrow">${ic('next')}</span><span class="ime-deva" lang="hi"></span></p>`);
  const inp = f.card.querySelector('input');
  const chip = f.card.querySelector('.ime-chip');
  const prev = f.card.querySelector('.ime-preview');
  const paint = () => {
    chip.classList.toggle('is-hi', hi);
    chip.querySelector('.ime-flag').textContent = hi ? 'हि' : 'EN';
    chip.querySelector('.ime-name').textContent = t(hi ? 'k.hindi.mode.hi' : 'k.hindi.mode.en');
    const m = inp.value.match(/([A-Za-z]+)$/);
    prev.classList.toggle('is-on', !!m);
    prev.querySelector('.ime-latin').textContent = m ? m[1] : '';
    prev.querySelector('.ime-deva').textContent = m ? toDevanagari(m[1]) : '';
    const ready = hasDevanagari(inp.value);
    f.card.classList.toggle('is-ready', ready);
    if (!hi && !ready) { f.want('ControlLeft', 'Space'); ctx.point(chip); }
    else if (ready) { f.want('Enter'); ctx.point(inp); }
    else { f.want('Space'); ctx.point(inp); }
  };
  const convert = () => {
    const v = inp.value.replace(/([A-Za-z]+)(\s*)$/, (_, w, sp) => toDevanagari(w) + sp);
    if (v !== inp.value) { inp.value = v; ctx.sfx.pop(); }
  };
  ctx.later(() => inp.focus(), 60);
  paint();
  ctx.on(inp, 'keydown', e => {
    if (e.isComposing) return;
    if (e.ctrlKey && e.code === 'Space') {
      // The system input method (Fcitx5) normally takes Ctrl+Space before the page sees it. When it doesn't,
      // the tour switches its own small converter, so the step still works.
      e.preventDefault();
      hi = !hi;
      ctx.sfx.pop();
      ctx.announce(t(hi ? 'k.hindi.mode.hi' : 'k.hindi.mode.en'), true);
      paint();
      return;
    }
    if (e.key === ' ' && hi) { convert(); }
    if (e.key === 'Enter') {
      e.preventDefault();
      if (hi) convert();
      const v = inp.value.trim().replace(/\s+/g, ' ');
      if (!hasDevanagari(v)) { ctx.bad(chip); ctx.hint(); paint(); return; }
      ctx.setName('hi', v);
      inp.blur();
      ctx.done();
    }
  });
  ctx.on(inp, 'input', () => { ctx.sfx.tick(); paint(); });
}

function trainer(ctx) {
  const { t } = ctx;
  ctx.stage.innerHTML = `<div class="ex ex-trainer">
    <div class="trainer-card">
      ${tile('typing', 'trainer-tile')}
      <div class="trainer-keys" aria-hidden="true">${'KHOJ'.split('').map((l, i) => `<span style="--i:${i}">${l}</span>`).join('')}</div>
      <div class="trainer-actions">
        <a class="t-btn t-btn--go" id="trainer-open" href="${esc(TYPING_TRAINER_URL)}">${tile('typing', 'btn-tile')}<span>${esc(t('k.trainer.open'))}</span></a>
        <button class="t-btn t-btn--quiet" id="trainer-later" type="button"><span>${esc(t('k.trainer.later'))}</span>${ic('next')}</button>
      </div>
    </div>
  </div>`;
  const open = ctx.stage.querySelector('#trainer-open');
  const later = ctx.stage.querySelector('#trainer-later');
  ctx.on(open, 'click', () => {
    // Count the stop as done before leaving the tour for the trainer.
    const p = JSON.parse(localStorage.getItem('khoj.tour') || '{"done":[]}');
    if (!p.done.includes('keyboard')) p.done.push('keyboard');
    localStorage.setItem('khoj.tour', JSON.stringify(p));
  });
  ctx.on(later, 'click', () => ctx.done({ delay: 600 }));
  ctx.point(open);
}
