// Khoj OS reading layer: read-aloud with word or syllable (akshara) highlighting, line focus, spacing and text size,
// a reader view built from a pdf.js page, and a Hindi-English word pop-up. Works on any page served by khoj-web.
//
//   import { ReaderMode, openReaderView } from '/reader-mode/reader-mode.js';
//   const rm = ReaderMode.attach(document.querySelector('main'));        // tools for text already on the page
//   const view = await openReaderView({ pdfPage, title: 'Chapter 3' }); // a reader view of a pdf.js page
//
// See apps/reader-mode/README.md for the whole API and docs/contracts.md for the services it uses.

import { words, sentences, chunks, detectLang } from './lib/segment.js';
import { TextIndex, Highlights } from './lib/textindex.js';
import { timeline, stepAt } from './lib/timeline.js';
import { defaultEngines } from './lib/tts.js';
import { Glossary } from './lib/glossary.js';
import { fromTextContent, fromTextLayer, fromPdfPage, devanagariLooksBroken } from './lib/pdftext.js';
import { t, esc, icon, getLang, setLang, onLang } from './lib/i18n.js';

export { fromTextContent, fromTextLayer, fromPdfPage, Glossary, setLang };
export * as segment from './lib/segment.js';
export { timeline } from './lib/timeline.js';

const SETTINGS_KEY = 'khoj.reader';
const DEFAULTS = { rate: 1, unit: 'word', spacing: 'normal', size: 100, ruler: false };
export const RATES = [0.75, 1, 1.25, 1.5];
export const SIZES = [100, 125, 150, 175, 200];
const SPACINGS = ['normal', 'more', 'most'];
const reduceMotion = () => matchMedia('(prefers-reduced-motion: reduce)').matches;

function loadSettings() {
  try { return { ...DEFAULTS, ...JSON.parse(localStorage.getItem(SETTINGS_KEY) || '{}') }; } catch { return { ...DEFAULTS }; }
}
function saveSettings(s) { try { localStorage.setItem(SETTINGS_KEY, JSON.stringify(s)); } catch { /* private mode */ } }

function ensureStyles() {
  const href = new URL('./reader-mode.css', import.meta.url).pathname;
  if ([...document.styleSheets].some(s => s.href && new URL(s.href).pathname === href) || document.querySelector(`link[href="${href}"]`)) return;
  const l = document.createElement('link');
  l.rel = 'stylesheet'; l.href = href;
  document.head.append(l);
}

let uid = 0;
const posName = p => (t('pos.' + p) === 'pos.' + p ? p : t('pos.' + p));
const fmtRate = n => (getLang() === 'hi' ? n.toLocaleString('hi-IN') : String(n));

export class ReaderMode {
  /** Add the reading tools to an element whose text should be read. */
  static attach(root, opts) { return new ReaderMode(root, opts); }

  constructor(root, opts = {}) {
    this.root = root;
    this.opts = { toolbar: true, glossary: true, view: false, ...opts };
    this.s = loadSettings();
    this.id = `rm${++uid}`;
    this.hl = new Highlights('rm');
    this.engines = opts.engines || defaultEngines(opts);
    this.engineFor = new Map();
    this.bad = new Set();
    this.glossary = this.opts.glossary === false ? null : (opts.glossaryInstance || new Glossary(opts.glossaryBase));
    this.state = 'stopped';
    this.cursor = -1;
    this.voice = null;
    this.runId = 0;
    this.dirty = true;
    ensureStyles();

    root.classList.add('rm-root');
    if (this.opts.view) root.classList.add('rm-in-view');
    if (!root.hasAttribute('tabindex')) { root.tabIndex = 0; this.addedTabindex = true; }
    if (!root.hasAttribute('aria-describedby')) root.setAttribute('aria-describedby', `${this.id}-keys`);

    this.ui = document.createElement('div');
    this.ui.className = 'rm-ui' + (this.opts.mount ? '' : ' rm-dock');
    // Docked tools are a landmark of their own (a page's content belongs in landmarks; screen readers can jump here).
    if (!this.opts.mount) { this.ui.setAttribute('role', 'region'); this.ui.setAttribute('aria-label', t('rm.tools')); }
    (this.opts.mount || document.body).append(this.ui);
    this.ui.innerHTML = `
      <div class="rm-live k-visually-hidden" role="status" aria-live="polite" aria-atomic="true"></div>
      <div class="rm-alert k-visually-hidden" role="alert"></div>
      <p class="k-visually-hidden" id="${this.id}-keys"></p>
      <p class="rm-voice-note" role="status" aria-live="polite" hidden></p>
      ${this.opts.toolbar ? '<div class="rm-bar" role="toolbar" aria-orientation="horizontal"></div>' : ''}`;
    this.live = this.ui.querySelector('.rm-live');
    this.alertEl = this.ui.querySelector('.rm-alert');
    this.bar = this.ui.querySelector('.rm-bar');
    this.noteEl = this.ui.querySelector('.rm-voice-note');

    this.ruler = document.createElement('div');
    this.ruler.className = 'rm-ruler';
    this.ruler.setAttribute('aria-hidden', 'true');
    this.ruler.hidden = true;
    this.ruler.innerHTML = '<div class="rm-ruler-shade rm-ruler-top"></div><div class="rm-ruler-band"></div><div class="rm-ruler-shade rm-ruler-bottom"></div>';
    (this.opts.view ? this.ui.closest('dialog') || document.body : document.body).append(this.ruler);

    this.mo = new MutationObserver(() => { this.dirty = true; });
    this.mo.observe(root, { childList: true, subtree: true, characterData: true });

    this.on = [];
    const listen = (el, ev, fn, o) => { el.addEventListener(ev, fn, o); this.on.push(() => el.removeEventListener(ev, fn, o)); };
    listen(root, 'click', e => this.onTap(e));
    listen(root, 'keydown', e => this.onKey(e));
    listen(root, 'pointermove', e => { if (this.s.ruler && this.state === 'stopped') this.rulerToY(e.clientY); }, { passive: true });
    listen(window, 'scroll', () => this.reposition(), { passive: true, capture: true });
    listen(window, 'resize', () => this.reposition(), { passive: true });
    listen(document, 'pointerdown', e => {
      if (this.pop && !this.pop.contains(e.target) && !e.target.closest?.('[data-act="settings"]')) this.closePop(false);
      if (this.gloss && !this.gloss.contains(e.target) && !root.contains(e.target)) this.closeGloss(false);
    }, true);
    this.offLang = onLang(() => this.render());

    this.render();
    this.apply(false);
  }

  /* ---------- Settings ---------- */
  set(patch, announce = true) {
    Object.assign(this.s, patch);
    saveSettings(this.s);
    this.apply(announce ? patch : null);
  }

  apply(changed) {
    const r = this.root;
    r.dataset.rmSpacing = this.s.spacing;
    r.style.setProperty('--rm-scale', String(this.s.size / 100));
    r.classList.toggle('rm-zoom', !this.opts.view && this.s.size !== 100);
    if (this.audio) this.audio.playbackRate = this.s.rate;
    this.ruler.hidden = !this.s.ruler;
    if (this.s.ruler) this.reposition();
    this.render();
    if (!changed) return;
    if ('rate' in changed) this.say(t('rm.st.speed', { n: fmtRate(this.s.rate) }));
    if ('size' in changed) this.say(t('rm.st.size', { n: this.s.size }));
    if ('spacing' in changed) this.say(t('rm.st.spacing', { v: t('rm.spacing.' + this.s.spacing) }));
    if ('ruler' in changed) this.say(t(this.s.ruler ? 'rm.st.ruler.on' : 'rm.st.ruler.off'));
    if ('unit' in changed) {
      this.say(t('rm.st.unit', { v: t('rm.unit.' + this.s.unit) }));
      if (this.state !== 'stopped' && this.cur) { this.cur.steps = timeline(this.cur.chunk.text, this.cur.marks, this.cur.durationMs, this.s.unit); this.si = -1; }
    }
  }

  say(msg) {
    // Clear first, so the same message twice is still announced.
    this.live.textContent = '';
    setTimeout(() => { this.live.textContent = msg; }, 30);
  }
  alert(msg) { this.alertEl.textContent = ''; setTimeout(() => { this.alertEl.textContent = msg; }, 30); }

  /* ---------- Toolbar ---------- */
  render() {
    this.ui.querySelector(`#${this.id}-keys`).textContent = t('rm.keys');
    if (!this.bar) return;
    const focused = this.bar.contains(document.activeElement) ? document.activeElement.dataset.act : null;
    const playing = this.state === 'reading';
    const playLabel = playing ? t('rm.pause') : this.state === 'paused' ? t('rm.resume') : t('rm.play');
    const sizeI = SIZES.indexOf(this.s.size);
    this.bar.setAttribute('aria-label', t('rm.tools'));
    this.bar.innerHTML = `
      <button class="rm-btn rm-btn--play" data-act="play" data-state="${this.state}" aria-keyshortcuts="Space">${icon(playing ? 'pause' : 'play')}<span>${esc(playLabel)}</span></button>
      <button class="rm-btn rm-btn--icon" data-act="stop" aria-label="${esc(t('rm.stop'))}" ${this.state === 'stopped' ? 'aria-disabled="true"' : ''}>${icon('stop')}</button>
      <span class="rm-sep" aria-hidden="true"></span>
      <button class="rm-btn" data-act="ruler" aria-pressed="${this.s.ruler}">${icon('ruler')}<span>${esc(t('rm.ruler'))}</span></button>
      <span class="rm-size">
        <button class="rm-btn rm-btn--icon" data-act="smaller" aria-label="${esc(t('rm.smaller'))}" ${sizeI <= 0 ? 'aria-disabled="true"' : ''}>${icon('text-smaller')}</button>
        <span class="rm-size-n" aria-hidden="true">${this.s.size}%</span>
        <button class="rm-btn rm-btn--icon" data-act="larger" aria-label="${esc(t('rm.larger'))}" ${sizeI >= SIZES.length - 1 ? 'aria-disabled="true"' : ''}>${icon('text-larger')}</button>
      </span>
      <button class="rm-btn rm-btn--icon" data-act="settings" aria-label="${esc(t('rm.settings'))}" aria-haspopup="dialog" aria-expanded="${!!this.pop}">${icon('sliders')}</button>
      ${this.opts.onOpenView ? `<button class="rm-btn" data-act="view">${icon('book-open')}<span>${esc(t('rm.view'))}</span></button>` : ''}`;
    const btns = [...this.bar.querySelectorAll('button')];
    const active = btns.find(b => b.dataset.act === (focused || this.rovingAct)) || btns[0];
    btns.forEach(b => { b.tabIndex = b === active ? 0 : -1; });
    if (focused) active.focus();
    this.bar.onclick = e => {
      const b = e.target.closest('button');
      if (!b || b.getAttribute('aria-disabled') === 'true') return;
      this.rovingAct = b.dataset.act;
      this.act(b.dataset.act, b);
    };
    this.bar.onkeydown = e => {
      const i = btns.indexOf(document.activeElement);
      if (i < 0) return;
      let j = null;
      if (e.key === 'ArrowRight') j = (i + 1) % btns.length;
      else if (e.key === 'ArrowLeft') j = (i - 1 + btns.length) % btns.length;
      else if (e.key === 'Home') j = 0;
      else if (e.key === 'End') j = btns.length - 1;
      if (j == null) return;
      e.preventDefault();
      btns.forEach(b => { b.tabIndex = -1; });
      btns[j].tabIndex = 0; btns[j].focus();
      this.rovingAct = btns[j].dataset.act;
    };
    if (this.pop) this.renderPop();
  }

  act(a, btn) {
    if (a === 'play') this.toggle();
    else if (a === 'stop') this.stop();
    else if (a === 'ruler') this.set({ ruler: !this.s.ruler });
    else if (a === 'smaller' || a === 'larger') this.step(a === 'larger' ? 1 : -1);
    else if (a === 'settings') this.pop ? this.closePop() : this.openPop(btn);
    else if (a === 'view') this.opts.onOpenView?.();
  }

  step(d) {
    const i = Math.max(0, SIZES.indexOf(this.s.size));
    const j = Math.min(SIZES.length - 1, Math.max(0, i + d));
    if (j !== i) this.set({ size: SIZES[j] });
  }

  /* ---------- Settings panel ---------- */
  openPop(btn) {
    this.pop = document.createElement('div');
    this.pop.className = 'rm-pop';
    this.pop.setAttribute('role', 'dialog');
    this.pop.setAttribute('aria-labelledby', `${this.id}-pop-t`);
    this.ui.append(this.pop);
    this.popBtn = btn;
    this.renderPop();
    btn?.setAttribute('aria-expanded', 'true');
    this.pop.querySelector('input:checked')?.focus();
    this.pop.addEventListener('keydown', e => { if (e.key === 'Escape') { e.preventDefault(); e.stopPropagation(); this.closePop(); } });
  }

  renderPop() {
    const radios = (name, values, cur, label) => `<fieldset class="rm-field"><legend>${esc(t(label))}</legend><div class="rm-choices">${values.map(([v, l]) =>
      `<label class="rm-choice"><input type="radio" name="${this.id}-${name}" value="${esc(v)}" ${String(v) === String(cur) ? 'checked' : ''}><span>${esc(l)}</span></label>`).join('')}</div></fieldset>`;
    const voice = this.voice ? t('rm.voice.' + this.voice) : t('rm.voice.none');
    const keepFocus = this.pop.contains(document.activeElement) ? document.activeElement.name : null;
    this.pop.innerHTML = `<h2 class="rm-pop-title" id="${this.id}-pop-t">${esc(t('rm.settings'))}</h2>
      ${radios('rate', RATES.map(r => [r, t('rm.speed.n', { n: fmtRate(r) })]), this.s.rate, 'rm.speed')}
      ${radios('unit', [['word', t('rm.unit.word')], ['syllable', t('rm.unit.syllable')]], this.s.unit, 'rm.unit')}
      <p class="rm-note">${esc(t('rm.unit.note'))}</p>
      ${radios('spacing', SPACINGS.map(v => [v, t('rm.spacing.' + v)]), this.s.spacing, 'rm.spacing')}
      <p class="rm-note"><strong>${esc(t('rm.voice'))}:</strong> ${esc(voice)}</p>
      <p class="rm-note">${esc(t('rm.keys'))}</p>
      <button class="rm-btn rm-pop-close" data-close>${icon('close')}<span>${esc(t('rm.gloss.closeit'))}</span></button>`;
    this.pop.querySelectorAll('input').forEach(inp => inp.addEventListener('change', () => {
      const k = inp.name.slice(this.id.length + 1);
      this.set({ [k]: k === 'rate' ? +inp.value : inp.value });
    }));
    this.pop.querySelector('[data-close]').addEventListener('click', () => this.closePop());
    if (keepFocus) this.pop.querySelector(`input[name="${keepFocus}"]:checked`)?.focus();
    const r = this.popBtn?.getBoundingClientRect();
    if (r) {
      const below = this.ui.classList.contains('rm-dock') || r.top > innerHeight / 2;
      this.pop.style.left = `${Math.max(8, Math.min(innerWidth - 360, r.right - 340))}px`;
      if (below) { this.pop.style.bottom = `${innerHeight - r.top + 8}px`; this.pop.style.top = ''; }
      else { this.pop.style.top = `${r.bottom + 8}px`; this.pop.style.bottom = ''; }
    }
  }

  closePop(focusBack = true) {
    if (!this.pop) return;
    this.pop.remove(); this.pop = null;
    const b = this.bar?.querySelector('[data-act="settings"]');
    b?.setAttribute('aria-expanded', 'false');
    if (focusBack) b?.focus();
  }

  /* ---------- Text ---------- */
  index() {
    if (this.dirty || !this.idx) { this.idx = new TextIndex(this.root); this.dirty = false; }
    return this.idx;
  }

  wordAt(offset) {
    const ix = this.index();
    const ws = words(ix.text);
    return ws.find(w => offset >= w.start && offset < w.end) || ws.find(w => w.start >= offset) || null;
  }

  setCursor(offset) {
    const ix = this.index();
    const w = this.wordAt(offset);
    if (!w) return null;
    this.cursor = w.start;
    this.hl.set('cursor', ix.range(w.start, w.end));
    if (this.s.ruler && this.state === 'stopped') this.rulerTo(ix.range(w.start, w.end));
    return w;
  }

  moveCursor(d) {
    const ws = words(this.index().text);
    if (!ws.length) return null;
    let i = ws.findIndex(w => w.start === this.cursor);
    if (i < 0) i = d > 0 ? -1 : ws.length;
    const w = ws[Math.min(ws.length - 1, Math.max(0, i + d))];
    this.setCursor(w.start);
    this.scrollTo(this.index().range(w.start, w.end));
    return w;
  }

  /* ---------- Read aloud ---------- */
  toggle() {
    if (this.state === 'reading') this.pause();
    else if (this.state === 'paused') this.resume();
    else this.play();
  }

  async play(from = this.cursor >= 0 ? this.cursor : 0) {
    this.stop(true);
    const ix = this.index();
    const text = ix.text;
    const list = chunks(text).filter(c => c.end > from).map(c => (c.start < from ? { start: from, end: c.end, text: text.slice(from, c.end) } : c));
    if (!list.length) { this.say(t('rm.view.empty')); return; }
    const id = ++this.runId;
    this.queue = list; this.qi = 0; this.pending = null;
    this.setState('reading');
    this.say(t('rm.st.reading'));
    this.root.dispatchEvent(new CustomEvent('rm:start', { detail: { from } }));
    await this.next(id);
  }

  async pickEngine(lang) {
    if (this.engineFor.has(lang)) return this.engineFor.get(lang);
    for (const e of this.engines) {
      if (this.bad.has(e)) continue;
      try { if (await e.ready(lang)) { this.engineFor.set(lang, e); return e; } } catch { /* next engine */ }
    }
    this.engineFor.set(lang, null);
    return null;
  }

  /** The small note shown while khoj-tts is still getting a better voice for this language (docs/contracts.md). */
  voiceNote(state) {
    const show = state === 'queued' || state === 'downloading';
    if (show && this.noteEl.hidden) this.noteEl.textContent = t('rm.voice.better');
    this.noteEl.hidden = !show;
  }

  async prepare(chunk) {
    const lang = this.index().langAt(chunk.start) || detectLang(chunk.text);
    for (;;) {
      const engine = await this.pickEngine(lang);
      if (!engine || engine.live) return { chunk, lang, engine };
      try {
        const r = await engine.synth(chunk.text, { lang, unit: this.s.unit });
        if (engine.name === 'local') this.voiceNote(r.betterVoice);
        return { chunk, lang, engine, ...r };
      } catch (err) {
        console.warn('reader-mode: voice failed', engine.name, err);
        this.bad.add(engine);
        this.engineFor.delete(lang);
      }
    }
  }

  async next(id) {
    if (id !== this.runId) return;
    if (this.qi >= this.queue.length) { this.finish(); return; }
    const cur = await (this.pending || this.prepare(this.queue[this.qi]));
    this.pending = null;
    if (id !== this.runId) { if (cur?.url) URL.revokeObjectURL(cur.url); return; }
    if (!cur.engine) { this.fail('rm.st.novoice'); return; }
    this.voice = cur.engine.name;
    if (this.qi + 1 < this.queue.length && !cur.engine.live) this.pending = this.prepare(this.queue[this.qi + 1]);
    this.cur = cur;
    this.si = -1;
    cur.sentences = sentences(cur.chunk.text);
    if (cur.engine.live) this.playLive(cur, id); else await this.playAudio(cur, id);
  }

  async playAudio(cur, id) {
    cur.steps = timeline(cur.chunk.text, cur.marks, cur.durationMs, this.s.unit);
    const a = this.audio ||= new Audio();
    a.preservesPitch = true;
    a.src = cur.url;
    a.defaultPlaybackRate = this.s.rate;
    a.playbackRate = this.s.rate;
    a.onended = () => { URL.revokeObjectURL(cur.url); if (id !== this.runId) return; this.qi++; this.next(id); };
    a.onerror = () => { if (id === this.runId) this.fail('rm.st.failed'); };
    try { await a.play(); } catch (err) { if (id === this.runId && err?.name !== 'AbortError') this.fail('rm.st.failed'); return; }
    this.root.dispatchEvent(new CustomEvent('rm:chunk', { detail: { index: this.qi, engine: cur.engine.name, lang: cur.lang, steps: cur.steps.length, text: cur.chunk.text } }));
    const tick = () => {
      if (id !== this.runId || this.cur !== cur) return;
      if (!a.paused) {
        const tms = a.currentTime * 1000;
        const i = stepAt(cur.steps, tms, this.si);
        if (i !== this.si && i >= 0) { this.si = i; this.show(cur, cur.steps[i], tms); }
      }
      this.raf = requestAnimationFrame(tick);
    };
    this.raf = requestAnimationFrame(tick);
  }

  playLive(cur, id) {
    cur.marks = [];
    this.handle = cur.engine.speak(cur.chunk.text, {
      lang: cur.lang, rate: this.s.rate,
      onMark: m => { if (id === this.runId) { cur.marks.push(m); this.show(cur, { start: m.start, end: m.end, ms: m.ms, word: [m.start, m.end] }, m.ms); } },
      onEnd: cancelled => { if (cancelled || id !== this.runId) return; this.qi++; this.next(id); },
      onError: () => { if (id === this.runId) { this.bad.add(cur.engine); this.engineFor.delete(cur.lang); this.fail('rm.st.failed'); } },
    });
  }

  show(cur, step, tms) {
    const ix = this.index();
    const base = cur.chunk.start;
    const gs = base + step.start, ge = base + step.end;
    const range = ix.range(gs, ge);
    const word = step.word ? ix.range(base + step.word[0], base + step.word[1]) : range;
    if (this.s.unit === 'syllable' && step.word && (step.word[0] !== step.start || step.word[1] !== step.end)) {
      this.hl.set('word', word); this.hl.set('syl', range);
    } else { this.hl.set('word', range); this.hl.set('syl', null); }
    const sen = cur.sentences.find(s => step.start >= s.start && step.start < s.end);
    this.hl.set('sentence', sen ? ix.range(base + sen.start, base + sen.end) : null);
    this.hl.set('cursor', null);
    this.cursor = base + (step.word ? step.word[0] : step.start);
    if (this.s.ruler) this.rulerTo(word);
    this.scrollTo(word);
    this.root.dispatchEvent(new CustomEvent('rm:mark', { detail: {
      start: gs, end: ge, text: range?.toString() ?? '', word: word?.toString() ?? '', ms: step.ms, audioMs: tms,
      unit: this.s.unit, engine: cur.engine.name, lang: cur.lang, chunk: this.qi, step: this.si } }));
  }

  pause() {
    if (this.state !== 'reading') return;
    if (this.cur?.engine.live) this.handle?.pause(); else this.audio?.pause();
    this.setState('paused');
    this.say(t('rm.st.paused'));
  }

  resume() {
    if (this.state !== 'paused') return;
    if (this.cur?.engine.live) this.handle?.resume(); else this.audio?.play().catch(() => this.fail('rm.st.failed'));
    this.setState('reading');
    this.say(t('rm.st.reading'));
  }

  stop(silent = false) {
    const was = this.state;
    this.runId++;
    cancelAnimationFrame(this.raf);
    if (this.audio) { this.audio.onended = null; this.audio.onerror = null; this.audio.pause(); this.audio.removeAttribute('src'); this.audio.load(); }
    this.handle?.cancel(); this.handle = null;
    this.pending?.then(p => p?.url && URL.revokeObjectURL(p.url)).catch(() => {});
    this.pending = null; this.cur = null;
    this.hl.set('word', null); this.hl.set('syl', null); this.hl.set('sentence', null);
    if (this.cursor >= 0) this.setCursor(this.cursor);
    this.setState('stopped');
    if (!silent && was !== 'stopped') this.say(t('rm.st.stopped'));
  }

  finish() {
    this.stop(true);
    this.say(t('rm.st.done'));
    this.root.dispatchEvent(new CustomEvent('rm:end'));
  }

  fail(key) {
    this.stop(true);
    this.alert(t(key));
    this.root.dispatchEvent(new CustomEvent('rm:error', { detail: { reason: key } }));
  }

  setState(s) {
    if (this.state === s) return;
    this.state = s;
    this.root.dataset.rmState = s;
    this.render();
  }

  /* ---------- Following the text: scrolling and line focus ---------- */
  scrollTo(range) {
    if (!range) return;
    const r = range.getBoundingClientRect();
    if (!r.height) return;
    const sc = this.scroller();
    const box = sc === document.scrollingElement ? { top: 0, bottom: innerHeight } : sc.getBoundingClientRect();
    const h = box.bottom - box.top;
    if (r.top < box.top + h * 0.15 || r.bottom > box.bottom - h * 0.3) {
      sc.scrollBy({ top: r.top - box.top - h * 0.35, behavior: reduceMotion() ? 'auto' : 'smooth' });
    }
  }

  scroller() {
    for (let el = this.root; el; el = el.parentElement) {
      const o = getComputedStyle(el).overflowY;
      if ((o === 'auto' || o === 'scroll') && el.scrollHeight > el.clientHeight) return el;
    }
    return document.scrollingElement;
  }

  rulerTo(range) {
    if (!range) return;
    const r = range.getClientRects()[0] || range.getBoundingClientRect();
    if (!r || !r.height) return;
    const el = range.startContainer.parentElement || this.root;
    const lh = parseFloat(getComputedStyle(el).lineHeight) || r.height * 1.5;
    this.rulerRange = range;
    this.drawRuler(r.top + r.height / 2, lh);
  }

  rulerToY(y) {
    this.rulerRange = null;
    const lh = parseFloat(getComputedStyle(this.root).lineHeight) || 28;
    this.drawRuler(y, lh);
  }

  drawRuler(mid, lh) {
    const band = Math.max(lh * 1.5, 36);
    const top = Math.round(mid - band / 2);
    this.ruler.style.setProperty('--rm-band-top', `${top}px`);
    this.ruler.style.setProperty('--rm-band-h', `${Math.round(band)}px`);
    this.rulerMid = mid; this.rulerLh = lh;
  }

  reposition() {
    if (!this.s.ruler) return;
    cancelAnimationFrame(this.rafR);
    this.rafR = requestAnimationFrame(() => {
      if (this.rulerRange) this.rulerTo(this.rulerRange);
      else if (this.rulerMid == null) {
        const ws = words(this.index().text);
        const w = ws.find(x => x.start >= Math.max(0, this.cursor)) || ws[0];
        if (w) this.rulerTo(this.index().range(w.start, w.end));
      }
    });
  }

  /* ---------- Pointer and keyboard ---------- */
  onTap(e) {
    if (e.target.closest('a, button, input, select, textarea, label, [role="button"], .rm-ui')) return;
    const sel = getSelection();
    if (sel && !sel.isCollapsed && this.root.contains(sel.anchorNode)) return;
    let node = null, off = 0;
    if (document.caretPositionFromPoint) {
      const p = document.caretPositionFromPoint(e.clientX, e.clientY);
      if (p) { node = p.offsetNode; off = p.offset; }
    } else if (document.caretRangeFromPoint) {
      const r = document.caretRangeFromPoint(e.clientX, e.clientY);
      if (r) { node = r.startContainer; off = r.startOffset; }
    }
    if (!node || node.nodeType !== 3) return;
    const ix = this.index();
    const o = ix.offsetOf(node, off);
    if (o < 0) return;
    const w = words(ix.text).find(x => o >= x.start && o <= x.end);
    if (!w) return;
    // The tap must be on the word itself, not in the margin beside it.
    const rr = ix.range(w.start, w.end);
    const hit = [...(rr?.getClientRects() || [])].some(b => e.clientX >= b.left - 4 && e.clientX <= b.right + 4 && e.clientY >= b.top - 4 && e.clientY <= b.bottom + 4);
    if (!hit) return;
    this.setCursor(w.start);
    if (this.glossary) this.openGloss(w);
  }

  onKey(e) {
    if (e.target !== this.root || e.ctrlKey || e.metaKey || e.altKey) return;
    const k = e.key;
    if (k === ' ') { e.preventDefault(); this.toggle(); }
    else if (k === 'ArrowRight' || k === 'ArrowLeft') {
      e.preventDefault();
      const w = this.moveCursor(k === 'ArrowRight' ? 1 : -1);
      if (w && this.state !== 'stopped') this.play(w.start);
    } else if (k === 'Enter' && this.glossary) {
      e.preventDefault();
      const w = this.cursor >= 0 ? this.wordAt(this.cursor) : this.moveCursor(1);
      if (w) this.openGloss(w);
    } else if (k === 'Escape') {
      if (this.handleEscape()) { e.preventDefault(); e.stopPropagation(); }
    } else if (k === '+' || k === '=') { e.preventDefault(); this.step(1); }
    else if (k === '-') { e.preventDefault(); this.step(-1); }
  }

  /** Esc: close the pop-up, then stop reading. Returns false when there was nothing to close (a view may close). */
  handleEscape() {
    if (this.gloss) { this.closeGloss(); return true; }
    if (this.pop) { this.closePop(); return true; }
    if (this.state !== 'stopped') { this.stop(); return true; }
    return false;
  }

  /* ---------- Word pop-up (glossary) ---------- */
  async openGloss(w) {
    this.closeGloss(false);
    const ix = this.index();
    const range = ix.range(w.start, w.end);
    const g = document.createElement('div');
    g.className = 'rm-gloss';
    g.setAttribute('role', 'dialog');
    g.setAttribute('aria-labelledby', `${this.id}-g-t`);
    g.setAttribute('aria-describedby', `${this.id}-g-b`);
    this.gloss = g;
    this.glossWord = w;
    const wl = /[\u0900-\u097F]/.test(w.text) ? 'hi' : 'en';
    g.innerHTML = `<div class="rm-gloss-head"><p class="rm-gloss-word" id="${this.id}-g-t" lang="${wl}" tabindex="-1">${esc(w.text)}</p>
        <button class="rm-btn rm-btn--icon" data-g="close" aria-label="${esc(t('rm.gloss.closeit'))}">${icon('close')}</button></div>
      <div class="rm-gloss-body" id="${this.id}-g-b"><p class="rm-note">${esc(t('rm.gloss.loading', { w: w.text }))}</p></div>
      <div class="rm-gloss-acts">
        <button class="rm-btn" data-g="say">${icon('speaker')}<span>${esc(t('rm.gloss.say'))}</span></button>
        <button class="rm-btn" data-g="from">${icon('from-here')}<span>${esc(t('rm.gloss.from'))}</span></button>
      </div>`;
    (this.opts.view ? this.ui.closest('dialog') || document.body : document.body).append(g);
    this.placeGloss(range);
    g.addEventListener('click', e => {
      const a = e.target.closest('[data-g]')?.dataset.g;
      if (a === 'close') this.closeGloss();
      else if (a === 'from') { this.closeGloss(); this.play(w.start); }
      else if (a === 'say') this.sayWord(w);
    });
    g.addEventListener('keydown', e => {
      if (e.key === 'Escape') { e.preventDefault(); e.stopPropagation(); this.closeGloss(); }
      if (e.key === 'Tab') {   // keep Tab inside the pop-up until it is closed
        const f = [...g.querySelectorAll('button')];
        const i = f.indexOf(document.activeElement);
        if (e.shiftKey && i <= 0) { e.preventDefault(); f[f.length - 1].focus(); }
        else if (!e.shiftKey && i === f.length - 1) { e.preventDefault(); f[0].focus(); }
      }
    });
    g.querySelector('.rm-gloss-word').focus({ preventScroll: true });

    let res = null, off = false;
    try {
      const meta = await this.glossary.loadMeta();
      if (!meta) off = true; else res = await this.glossary.lookup(w.text);
    } catch { off = true; }
    if (this.gloss !== g) return;
    const body = g.querySelector('.rm-gloss-body');
    if (off) body.innerHTML = `<p class="rm-note">${esc(t('rm.gloss.off'))}</p>`;
    else if (!res) body.innerHTML = `<p class="rm-note">${esc(t('rm.gloss.none', { w: w.text }))}</p>`;
    else if (res.entries) {
      body.innerHTML = `${res.word !== w.text ? `<p class="rm-gloss-lemma" lang="hi">${esc(res.word)}</p>` : ''}
        ${res.entries[0]?.roman ? `<p class="rm-gloss-roman" lang="hi-Latn">${esc(res.entries[0].roman)}</p>` : ''}
        <p class="rm-gloss-dir">${esc(t('rm.gloss.hi'))}</p>
        <ol class="rm-gloss-list">${res.entries.slice(0, 3).map(e => `<li><span class="rm-pos">${esc(posName(e.pos))}</span>
          <span lang="en">${esc(e.glosses.join('; '))}</span></li>`).join('')}</ol>
        <p class="rm-gloss-src">${esc(t('rm.gloss.source'))}</p>`;
    } else {
      body.innerHTML = `${res.word !== res.query ? `<p class="rm-gloss-lemma" lang="en">${esc(res.word)}</p>` : ''}
        <p class="rm-gloss-dir">${esc(t('rm.gloss.en'))}</p>
        <ul class="rm-gloss-list rm-gloss-targets">${res.targets.slice(0, 5).map(x => `<li><span lang="hi">${esc(x.word)}</span>${x.roman ? ` <span class="rm-gloss-roman" lang="hi-Latn">${esc(x.roman)}</span>` : ''}</li>`).join('')}</ul>
        <p class="rm-gloss-src">${esc(t('rm.gloss.source'))}</p>`;
    }
    this.placeGloss(range);
    this.root.dispatchEvent(new CustomEvent('rm:gloss', { detail: { word: w.text, result: res, off } }));
  }

  placeGloss(range) {
    const g = this.gloss;
    if (!g || !range) return;
    const r = range.getBoundingClientRect();
    const gw = Math.min(360, innerWidth - 16), gh = g.offsetHeight;
    const left = Math.max(8, Math.min(innerWidth - gw - 8, r.left + r.width / 2 - gw / 2));
    const below = r.bottom + 10 + gh < innerHeight - 80 || r.top < gh + 20;
    g.style.width = `${gw}px`;
    g.style.left = `${left}px`;
    g.style.top = `${below ? r.bottom + 10 : Math.max(8, r.top - gh - 10)}px`;
  }

  closeGloss(focusBack = true) {
    if (!this.gloss) return;
    this.gloss.remove(); this.gloss = null;
    if (focusBack) this.root.focus({ preventScroll: true });
  }

  async sayWord(w) {
    const lang = /[\u0900-\u097F]/.test(w.text) ? 'hi' : 'en';
    const e = await this.pickEngine(lang);
    if (!e) { this.alert(t('rm.st.novoice')); return; }
    if (e.live) { e.speak(w.text, { lang, rate: this.s.rate, onMark() {}, onEnd() {}, onError() {} }); return; }
    try {
      const r = await e.synth(w.text, { lang, unit: 'word' });
      const a = new Audio(r.url);
      a.playbackRate = this.s.rate;
      a.onended = () => URL.revokeObjectURL(r.url);
      await a.play();
    } catch { this.alert(t('rm.st.failed')); }
  }

  destroy() {
    this.stop(true);
    this.closeGloss(false); this.closePop(false);
    this.on.forEach(f => f()); this.offLang?.();
    this.mo.disconnect();
    this.hl.clear();
    this.ui.remove(); this.ruler.remove();
    this.root.classList.remove('rm-root', 'rm-in-view', 'rm-zoom');
    delete this.root.dataset.rmSpacing; delete this.root.dataset.rmState;
    this.root.style.removeProperty('--rm-scale');
    if (this.addedTabindex) this.root.removeAttribute('tabindex');
  }
}

/**
 * Open a full-screen reader view. Give paragraphs ([{ text, lang?, heading? }] or strings), a pdf.js page (pdfPage),
 * pdf.js getTextContent() output (textContent) or a rendered pdf.js text layer element (textLayer).
 * Resolves with the ReaderMode of the view; call .close() to close it (Esc and the close button also do).
 */
export async function openReaderView({ paragraphs, pdfPage, textContent, textLayer, title = '', lang, fromBook = !!(pdfPage || textContent || textLayer), onClose, ...opts } = {}) {
  let paras = paragraphs;
  if (!paras && pdfPage) paras = await fromPdfPage(pdfPage);
  if (!paras && textContent) paras = fromTextContent(textContent);
  if (!paras && textLayer) paras = fromTextLayer(textLayer);
  paras = (paras || []).map(p => (typeof p === 'string' ? { text: p } : p)).map(p => ({ ...p, lang: p.lang || lang || detectLang(p.text) }));
  ensureStyles();
  const back = document.activeElement;
  const id = `rmv${++uid}`;
  const d = document.createElement('dialog');
  d.className = 'rm-view';
  d.setAttribute('aria-labelledby', `${id}-t`);
  d.innerHTML = `<header class="rm-view-head">
      <h2 class="rm-view-title" id="${id}-t"></h2>
      <button class="rm-btn" data-close>${icon('close')}<span></span></button>
    </header>
    <div class="rm-desk"><article class="rm-sheet" aria-labelledby="${id}-t"></article></div>
    <footer class="rm-view-foot"></footer>`;
  const article = d.querySelector('article');
  const titleEl = d.querySelector('h2');
  const fill = () => {
    titleEl.textContent = title || t('rm.view');
    d.querySelector('[data-close] span').textContent = t('rm.close');
  };
  fill();
  if (!paras.length) article.innerHTML = `<p class="rm-empty" data-rm-skip>${esc(t('rm.view.empty'))}</p>`;
  else {
    // A book page whose Hindi text came out of the PDF without its vowel signs: say so, calmly, before the text.
    const broken = fromBook && devanagariLooksBroken(paras.filter(p => p.lang === 'hi').map(p => p.text).join(' '));
    article.innerHTML = (broken ? `<p class="rm-from rm-badtext" data-rm-skip>${esc(t('rm.view.badtext'))}</p>` : '') +
      paras.map(p => (p.heading ? `<h3 lang="${esc(p.lang)}">${esc(p.text)}</h3>` : `<p lang="${esc(p.lang)}">${esc(p.text)}</p>`)).join('') +
      (fromBook ? `<p class="rm-from" data-rm-skip>${esc(t('rm.view.from'))}</p>` : '');
  }
  document.body.append(d);
  d.showModal();
  const rm = new ReaderMode(article, { ...opts, view: true, mount: d.querySelector('footer') });
  const offLang = onLang(fill);
  let closed = false;
  rm.close = () => {
    if (closed) return;
    closed = true;
    offLang(); rm.destroy(); d.close(); d.remove();
    back?.focus?.();
    onClose?.();
  };
  d.querySelector('[data-close]').addEventListener('click', () => rm.close());
  d.addEventListener('cancel', e => { e.preventDefault(); if (!rm.handleEscape()) rm.close(); });
  article.focus();
  return rm;
}
