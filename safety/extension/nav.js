/* Khoj safety: Back and Home on outside pages (docs/contracts.md, "Back and Home on outside pages").
   The kiosk and the desktop's browser app windows have no toolbar, so on any page that is not Khoj's own this adds a
   small pill at the top-left: Back (history.back(), off when there is nothing to go back to) and Home (Khoj's home,
   http://127.0.0.1:8730/), in the computer's language. It is a piece of the system bar: the same sheet, the same Khoj
   mark on Home. After 3 s, or when the page scrolls, it folds to one round 48 px button with the Khoj mark,
   see-through while idle, so it covers less of the site; a tap, hover or keyboard focus opens it again. It lives in a closed
   shadow root in the top layer, and only a real press works it.
   On khoj-web's own pages it only notes which language they show, so the pill can use it. Nothing is sent anywhere. */
(function () {
  'use strict';
  if (window !== top || !/^https?:$/.test(location.protocol)) return;
  const I = globalThis.KhojI18n, DICTS = globalThis.KhojNavStrings;
  if (!I || !DICTS) return;
  const HOME = 'http://127.0.0.1:8730/';
  const LOCAL = ['127.0.0.1', 'localhost', '[::1]'];
  // Khoj's loopback services all sit in 8730-8769 (docs/contracts.md, "Local services"); those pages never get the bar.
  const port = Number(location.port) || 0;
  const khoj = LOCAL.includes(location.hostname) && port >= 8730 && port <= 8769;
  const store = chrome.storage.local;
  const LANG_KEY = 'ui:lang';

  if (khoj) { if (port === 8730) noteLanguage(); return; }

  // The language khoj-web's pages show: the child's own choice (localStorage 'khoj.lang'), else what khoj-os.js put on
  // <html lang> from policyd's language. Only pages that run khoj-os.js are trusted for the second (a book page's lang
  // is the book's).
  function noteLanguage() {
    const shell = () => !!document.querySelector('script[src="/shared/khoj-os.js"]');
    const save = (fromHtml) => {
      let l = null;
      try { l = I.normalize(localStorage.getItem('khoj.lang')); } catch { /* storage off */ }
      if (!l && fromHtml && shell()) l = I.normalize(document.documentElement.lang);
      if (l) store.get(LANG_KEY).then(o => { if (o[LANG_KEY] !== l) store.set({ [LANG_KEY]: l }); });
    };
    save(false);
    new MutationObserver(() => save(true)).observe(document.documentElement, { attributes: true, attributeFilter: ['lang'] });
    addEventListener('pagehide', () => save(true));
  }

  const CSS = `
:host {
  /* Abhrak tokens, copied from web/www/shared/khoj-os.css (safety/tests/check-nav-tokens.py keeps them equal). */
  --k-sheet-solid: #EBEFF6;
  --k-ink: #141820;
  --k-ink-2: #465063;
  --k-primary: #1446A0;
  --k-focus: #1446A0;
  --k-hairline: rgb(20 30 60 / .09);
  --k-edge: rgb(255 255 255 / .70);
  --k-bar-hover: rgb(20 30 60 / .07);
  --k-bar-press: rgb(20 30 60 / .11);
  --k-shadow-2: 0 1px 2px rgb(14 30 74 / .06), 0 4px 12px rgb(14 30 74 / .08);
  --k-font: "Noto Sans", "Noto Sans Devanagari", "Noto Sans Bengali", "Noto Sans Tamil", "Noto Sans Telugu",
    "Noto Sans Gujarati", "Noto Sans Kannada", "Nirmala UI", system-ui, sans-serif;
  --k-t-s: .9375rem;
  --k-w-bold: 600;
  --k-s2: .5rem;
  --k-s4: 1rem;
  --k-ease: cubic-bezier(0, 0, 0, 1);
  --k-fast: 100ms;
  --k-med: 167ms;
}
@media (prefers-color-scheme: dark) {
  :host {
    --k-sheet-solid: #1D2333;
    --k-ink: #EEF1F6;
    --k-ink-2: #B5BDCB;
    --k-primary: #8DB2FF;
    --k-focus: #8DB2FF;
    --k-hairline: rgb(255 255 255 / .07);
    --k-edge: rgb(255 255 255 / .10);
    --k-bar-hover: rgb(255 255 255 / .07);
    --k-bar-press: rgb(255 255 255 / .11);
    --k-shadow-2: 0 1px 2px rgb(0 0 0 / .25), 0 4px 12px rgb(0 0 0 / .25);
  }
}
.bar {
  display: flex; align-items: center;
  margin: 0; padding: 0;
  background: var(--k-sheet-solid);
  color: var(--k-ink);
  border-radius: 999px;
  box-shadow: inset 0 0 0 1px var(--k-hairline), inset 0 1px 0 var(--k-edge), var(--k-shadow-2);
  font: var(--k-w-bold) var(--k-t-s) / 1.25 var(--k-font);
  letter-spacing: 0;
  -webkit-font-smoothing: antialiased;
  animation: in var(--k-med) var(--k-ease) both;
  user-select: none; -webkit-user-select: none;
}
.bar:lang(hi), .bar:lang(mr), .bar:lang(bn), .bar:lang(ta), .bar:lang(te), .bar:lang(gu), .bar:lang(kn) { font-size: 1rem; }
@keyframes in { from { opacity: 0; transform: scale(.96); } }
button {
  all: unset;
  box-sizing: border-box;
  display: inline-flex; align-items: center; gap: var(--k-s2);
  min-width: 48px; height: 48px;
  padding: 0 var(--k-s4) 0 .875rem;
  border-radius: 999px;
  color: inherit; font: inherit; white-space: nowrap;
  cursor: pointer;
  transition: background-color var(--k-fast) var(--k-ease);
  -webkit-tap-highlight-color: transparent;
}
button:hover { background: var(--k-bar-hover); }
button:active { background: var(--k-bar-press); }
button:focus-visible { outline: 2px solid var(--k-focus); outline-offset: -4px; }
button:disabled { cursor: default; color: var(--k-ink-2); opacity: .55; background: none; }
svg { width: 20px; height: 20px; flex: none; }
.home svg { width: 22px; height: 22px; color: var(--k-primary); }
.sep { width: 1px; height: 24px; flex: none; background: color-mix(in srgb, var(--k-ink) 16%, transparent); }
.bar { transition: opacity var(--k-med) var(--k-ease); }
/* Folded: only Home, as a round 48 px button with the mark, see-through while idle. The sheet lets the page show
   through, blurred so the mark stays legible over text; the mark itself is faded a little. */
.bar.folded {
  background: color-mix(in srgb, var(--k-sheet-solid) 70%, transparent);
  -webkit-backdrop-filter: blur(6px) saturate(1.2); backdrop-filter: blur(6px) saturate(1.2);
}
.bar.folded .home svg { opacity: .8; }
@media (prefers-reduced-transparency: reduce) { .bar.folded { background: var(--k-sheet-solid); backdrop-filter: none; } }
.bar.folded .back, .bar.folded .sep, .bar.folded .home span { display: none; }
.bar.folded .home { width: 48px; padding: 0; justify-content: center; }
.bar.folded .home svg { width: 24px; height: 24px; }
@media (prefers-reduced-motion: reduce) { .bar { animation: none; transition: none; } button { transition: none; } }
@media (forced-colors: active) {
  .bar { background: Canvas; color: CanvasText; border: 1px solid CanvasText; box-shadow: none; }
  .home svg { color: CanvasText; }
  .bar.folded { background: Canvas; backdrop-filter: none; }
  .bar.folded .home svg { opacity: 1; }
  button:focus-visible { outline-color: Highlight; }
  button:disabled { color: GrayText; opacity: 1; }
  .sep { background: CanvasText; }
}
@media print { .bar { display: none; } }
`;

  const SVG = 'http://www.w3.org/2000/svg';
  function svg(tag, attrs, ...kids) {
    const n = document.createElementNS(SVG, tag);
    for (const [k, v] of Object.entries(attrs)) n.setAttribute(k, v);
    n.append(...kids);
    return n;
  }
  // The icons are the system bar's own (web/www/shared/icons.svg: "back" and the Khoj mark "khoj").
  const backIcon = () => svg('svg', { viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': '1.8',
    'stroke-linecap': 'round', 'stroke-linejoin': 'round', 'aria-hidden': 'true', focusable: 'false' },
  svg('path', { d: 'M19 12H5.5M11 6l-6 6 6 6' }));
  const khojIcon = () => svg('svg', { viewBox: '0 0 256 256', 'aria-hidden': 'true', focusable: 'false' },
    svg('circle', { cx: '128', cy: '128', r: '92', fill: 'none', stroke: 'currentColor', 'stroke-width': '18' }),
    svg('g', { fill: 'currentColor' },
      svg('rect', { x: '119', y: '14', width: '18', height: '30', rx: '9' }),
      svg('rect', { x: '119', y: '212', width: '18', height: '30', rx: '9' }),
      svg('rect', { x: '14', y: '119', width: '30', height: '18', rx: '9' }),
      svg('rect', { x: '212', y: '119', width: '30', height: '18', rx: '9' })),
    svg('g', { transform: 'rotate(35 128 128)', fill: 'currentColor' },
      svg('path', { d: 'M128 52 L150 128 L106 128 Z' }),
      svg('path', { d: 'M128 204 L150 128 L106 128 Z', 'fill-opacity': '.45' })));

  const host = document.createElement('khoj-nav');
  const root = host.attachShadow({ mode: 'closed' });
  // A constructed sheet and DOM calls, not innerHTML or <style>: pages with a strict CSP or Trusted Types allow these.
  const sheet = new CSSStyleSheet();
  sheet.replaceSync(CSS);
  root.adoptedStyleSheets = [sheet];
  const bar = document.createElement('nav');
  bar.className = 'bar';
  const back = document.createElement('button');
  back.type = 'button'; back.className = 'back';
  const backText = document.createElement('span');
  back.append(backIcon(), backText);
  const sep = document.createElement('span');
  sep.className = 'sep'; sep.setAttribute('aria-hidden', 'true');
  const home = document.createElement('button');
  home.type = 'button'; home.className = 'home';
  const homeText = document.createElement('span');
  home.append(khojIcon(), homeText);
  bar.append(back, sep, home);
  root.append(bar);

  function label(lang) {
    const cat = I.catalog(lang, DICTS);
    bar.lang = cat.locale;
    bar.setAttribute('aria-label', cat.t('n.label'));
    backText.textContent = cat.t('n.back');
    homeText.textContent = cat.t('n.home');
    home.title = cat.t('n.home.title');
    back.title = back.disabled ? cat.t('n.back.none') : '';
    label.cat = cat;
    fold(folded);
  }

  // Folding. Open on load; folded after 3 s with no pointer or focus inside, or at once when the page scrolls.
  // Folded, Home is the opener ("Show Back and Home", collapsed): a tap opens and does not go home, and keyboard
  // focus opens it, so Enter on it then goes home as labelled.
  const IDLE_MS = 3000;
  let folded = false, hovered = false, focused = false, timer = 0, swallow = false;
  function fold(on) {
    folded = on;
    bar.classList.toggle('folded', on);
    if (on && label.cat) { home.setAttribute('aria-expanded', 'false'); home.setAttribute('aria-label', label.cat.t('n.show')); home.title = label.cat.t('n.show'); }
    else { home.removeAttribute('aria-expanded'); home.removeAttribute('aria-label'); if (label.cat) home.title = label.cat.t('n.home.title'); }
  }
  function later() {
    clearTimeout(timer);
    timer = setTimeout(() => { if (!hovered && !focused) fold(true); }, IDLE_MS);
  }
  function open() { if (folded) fold(false); later(); }
  bar.addEventListener('pointerenter', e => { if (e.isTrusted && e.pointerType === 'mouse') { hovered = true; open(); } });
  bar.addEventListener('pointerleave', e => { if (e.isTrusted) { hovered = false; later(); } });
  bar.addEventListener('pointerdown', e => {
    if (!e.isTrusted) return;
    swallow = folded; open();
    if (swallow) setTimeout(() => { swallow = false; }, 800);
  }, true);
  // The tap that opened the folded bar does nothing else, whichever button is under the finger once it is open.
  bar.addEventListener('click', e => { if (swallow) { swallow = false; e.stopImmediatePropagation(); e.preventDefault(); } }, true);
  bar.addEventListener('focusin', e => { if (e.isTrusted) { focused = true; open(); } });
  bar.addEventListener('focusout', e => { if (e.isTrusted) { focused = false; later(); } });
  addEventListener('scroll', e => { if (e.isTrusted && !hovered && !focused) { clearTimeout(timer); fold(true); } },
    { passive: true, capture: true });

  // Back is off when this tab has nothing behind it. history.length counts entries ahead too, so a press that goes
  // nowhere (the first entry) also turns it off until the page changes.
  let nowhere = false;
  function update() {
    const nav = globalThis.navigation;
    const can = !nowhere && (history.length > 1 || !!(nav && nav.canGoBack));
    if (back.disabled === !can) return;
    back.disabled = !can;
    if (label.cat) back.title = can ? '' : label.cat.t('n.back.none');
  }

  // Only a real press counts: page scripts cannot reach the closed root, and synthetic events are ignored.
  back.addEventListener('click', e => {
    if (!e.isTrusted || back.disabled) return;
    const before = location.href;
    let left = false;
    addEventListener('pagehide', () => { left = true; }, { once: true });
    history.back();
    setTimeout(() => { if (!left && location.href === before && document.visibilityState === 'visible') { nowhere = true; update(); } }, 900);
  });
  home.addEventListener('click', e => {
    if (!e.isTrusted) return;
    if (folded) { open(); return; }   // pressed while folded (focus opens it first, so this is rare): only open
    location.assign(HOME);
  });

  // Where it sits. Inline !important beats any page rule; the top layer (popover) keeps it above page content and
  // outside a page's transformed or clipped <html>.
  const STYLE = [['all', 'initial'], ['position', 'fixed'], ['top', '8px'], ['left', '8px'], ['right', 'auto'],
    ['bottom', 'auto'], ['z-index', '2147483647'], ['display', 'block'], ['margin', '0'], ['padding', '0'],
    ['border', '0'], ['background', 'transparent'], ['overflow', 'visible'], ['width', 'auto'], ['height', 'auto'],
    ['visibility', 'visible'], ['opacity', '1'], ['pointer-events', 'auto'], ['direction', 'ltr']];
  let pinned = null;
  function pin() {
    if (host.style.cssText !== pinned) {
      host.style.cssText = '';
      for (const [p, v] of STYLE) host.style.setProperty(p, v, 'important');
      pinned = host.style.cssText;
    }
    if (!host.isConnected) document.documentElement.append(host);
    if (host.popover !== 'manual') host.popover = 'manual';
    try { if (!host.matches(':popover-open')) host.showPopover(); } catch { /* no top layer here: fixed still works */ }
  }
  host.addEventListener('toggle', e => { if (e.newState === 'closed') queueMicrotask(pin); });
  // A page that removes or restyles it gets it back.
  new MutationObserver(() => { if (!host.isConnected) pin(); }).observe(document.documentElement, { childList: true });
  new MutationObserver(pin).observe(host, { attributes: true });

  store.get(LANG_KEY).then(o => {
    label(I.normalize(o[LANG_KEY]) || I.normalize(chrome.i18n.getUILanguage()) || 'en');
    update();
    pin();
    later();
  });
  chrome.storage.onChanged.addListener((ch, area) => {
    if (area === 'local' && ch[LANG_KEY] && I.normalize(ch[LANG_KEY].newValue)) label(I.normalize(ch[LANG_KEY].newValue));
  });
  const changed = () => { nowhere = false; update(); };
  addEventListener('popstate', changed);
  addEventListener('hashchange', changed);
  addEventListener('pageshow', changed);
  if (globalThis.navigation) globalThis.navigation.addEventListener('currententrychange', changed);
  // Pages that change history without an event (pushState) are caught here; the check is a number compare.
  setInterval(update, 1500);
})();
