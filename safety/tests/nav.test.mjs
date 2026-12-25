// Back and Home on outside pages (safety/extension/nav.js), end to end in Chromium with the unpacked extension and the
// real khoj-web on 127.0.0.1:8730. Runs in GitHub Actions only, under xvfb-run (extensions need a headed browser).
//   node nav.test.mjs <khoj-web url> <extension dir> <out dir> [<another extension dir>]
// The other extension is the reading layer's (apps/reader-mode/extension), force-installed beside Khoj Safety on the
// device: it must load too, and the bar must work with it.
// Outside pages are fixtures/nav/ served on port 8791 (not a Khoj port) as outside.test and as 127.0.0.1; the same
// files on 127.0.0.1:8735 stand for another Khoj service. The bar is in a closed shadow root, so the test reads it the
// way a screen reader does (the accessibility tree) and presses it with the mouse, a finger or the keyboard.
import { chromium } from 'playwright';
import { createServer } from 'node:http';
import { readFileSync, mkdirSync, mkdtempSync, existsSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { fileURLToPath } from 'node:url';
import { dirname, join, normalize } from 'node:path';

const [khoj = 'http://127.0.0.1:8730', extDir, out = 'out-nav', otherDir] = process.argv.slice(2);
const dirs = [extDir, otherDir].filter(Boolean).join(',');
const here = dirname(fileURLToPath(import.meta.url));
const fixtures = join(here, 'fixtures', 'nav');
const catalogs = Object.fromEntries(['en', 'hi', 'mr', 'gu', 'bn', 'ta', 'te', 'kn'].map(l =>
  [l, JSON.parse(readFileSync(join(here, '..', 'www', 'i18n', `${l}.json`), 'utf8'))]));
mkdirSync(out, { recursive: true });

const serve = port => createServer((req, res) => {
  const p = normalize(decodeURIComponent(new URL(req.url, 'http://x').pathname)).replace(/^(\.\.[/\\])+/, '');
  const f = join(fixtures, p);
  if (!f.startsWith(fixtures) || !existsSync(f) || !f.endsWith('.html')) { res.writeHead(404); res.end(); return; }
  res.writeHead(200, { 'Content-Type': 'text/html; charset=utf-8' });
  res.end(readFileSync(f));
}).listen(port, '127.0.0.1');
const servers = [serve(8791), serve(8735)];
const OUT = 'http://outside.test:8791';

const ctx = await chromium.launchPersistentContext(mkdtempSync(join(tmpdir(), 'khoj-nav-')), {
  headless: false,
  viewport: { width: 1366, height: 768 },
  args: [`--disable-extensions-except=${dirs}`, `--load-extension=${dirs}`,
    '--host-resolver-rules=MAP *.test 127.0.0.1'],
  hasTouch: true,
});
const errors = [];

let failed = 0, passed = 0;
function check(name, ok, detail = '') {
  console.log(`${ok ? 'ok  ' : 'FAIL'} ${name}${detail ? `: ${detail}` : ''}`);
  ok ? passed++ : failed++;
}
const sleep = ms => new Promise(r => setTimeout(r, ms));

async function open() {
  const page = await ctx.newPage();
  // Khoj's own pages are tested elsewhere (the runner has no system API); outside pages must not break.
  page.on('pageerror', e => { if (!page.url().startsWith(khoj)) errors.push(`${page.url()}: ${e.message}`); });
  const cdp = await ctx.newCDPSession(page);
  await cdp.send('DOM.enable');
  await cdp.send('Accessibility.enable');
  return { page, cdp };
}

// The bar's buttons as the accessibility tree has them: { name, disabled, x, y } for each, or [] when there is no bar.
async function bar({ page, cdp }) {
  if (!await page.evaluate(() => !!document.querySelector('khoj-nav'))) return [];
  const { nodes } = await cdp.send('Accessibility.getFullAXTree');
  const navs = nodes.filter(n => n.role?.value === 'navigation');
  const ids = new Set();
  const walk = id => { const n = nodes.find(x => x.nodeId === id); if (!n) return; ids.add(id); (n.childIds || []).forEach(walk); };
  for (const n of navs) walk(n.nodeId);
  const buttons = nodes.filter(n => ids.has(n.nodeId) && n.role?.value === 'button');
  const res = [];
  for (const b of buttons) {
    const { model } = await cdp.send('DOM.getBoxModel', { backendNodeId: b.backendDOMNodeId });
    const q = model.border;
    const prop = k => b.properties?.find(p => p.name === k)?.value?.value;
    res.push({ name: b.name?.value, disabled: !!prop('disabled'), expanded: prop('expanded'),
      x: (q[0] + q[2]) / 2, y: (q[1] + q[5]) / 2, w: q[2] - q[0], h: q[5] - q[1], nav: navs[0]?.name?.value });
  }
  return res.sort((a, c) => a.x - c.x);
}
async function waitBar(t, ms = 5000) {
  const end = Date.now() + ms;
  for (;;) {
    const b = await bar(t);
    // Measured once the 167 ms entrance (from 96 %) is over.
    if (b.length === 2 && b[0].name && b[1].name && b[0].w > 0) { await sleep(400); return bar(t); }
    if (Date.now() > end) return b;
    await sleep(150);
  }
}
// Open the bar if it has folded, by hovering it with the mouse, as a child would (then the pointer stays on it).
async function opened(t) {
  let b = await bar(t);
  if (b.length === 1) {
    await t.page.mouse.move(b[0].x, b[0].y);
    b = await waitBar(t, 2000);
  }
  return b;
}
async function buttons(t, n, ms = 2000) {
  const end = Date.now() + ms;
  for (;;) {
    const b = await bar(t);
    if (b.length === n || Date.now() > end) return b;
    await sleep(100);
  }
}
async function waitUrl(page, url, ms = 6000) {
  try { await page.waitForURL(u => u.href.startsWith(url), { timeout: ms }); return true; } catch { return false; }
}
// The computer's language, as the child or setup chose it on khoj-web's pages.
async function useLanguage(l) {
  const t = await open();
  await t.page.goto(`${khoj}/safety/help/`);
  await t.page.evaluate(code => localStorage.setItem('khoj.lang', code), l);
  await t.page.reload();
  await sleep(800);
  await t.page.close();
}

let sw = ctx.serviceWorkers()[0];
if (!sw) sw = await ctx.waitForEvent('serviceworker', { timeout: 10000 }).catch(() => null);
check('extension started', !!sw);
if (otherDir) {
  const ids = () => new Set(ctx.serviceWorkers().map(w => new URL(w.url()).host));
  for (let i = 0; i < 40 && ids().size < 2; i++) await sleep(250);
  check('the reading layer\'s extension loaded too', ids().size === 2, [...ids()].join(' '));
}

await useLanguage('en');

// 1. A fresh window on an outside page: the bar is there, Back is off, Home is on, both at least 48 px.
// (A new tab starts on about:blank; replacing it gives a tab with one entry, like an app window opened on a site.)
let t = await open();
await t.page.evaluate(url => location.replace(url), `${OUT}/a.html`);
await waitUrl(t.page, `${OUT}/a.html`);
await t.page.waitForLoadState('load');
let b = await waitBar(t);
check('bar on an outside page', b.length === 2, JSON.stringify(b));
const [backB, homeB] = b;
check('labels in English', backB?.name === 'Back' && homeB?.name === 'Home' && backB?.nav === 'Back and Home',
  b.map(x => x.name).join(', '));
check('Back off with nothing to go back to', backB?.disabled === true);
check('Home on', homeB?.disabled === false);
check('touch targets at least 48 px', b.every(x => x.w >= 48 && x.h >= 48), b.map(x => `${x.w}x${x.h}`).join(' '));
check('at the top-left corner', b.every(x => x.y < 64) && backB?.x < homeB?.x && backB?.x < 200);
check('no bar inside frames', await t.page.frames()[1]?.evaluate(() => !document.querySelector('khoj-nav')) === true);
b = await opened(t);
await t.page.mouse.click(b[0].x, b[0].y);
await sleep(600);
check('pressing a Back that is off does nothing', t.page.url() === `${OUT}/a.html`, t.page.url());

// 2. After following a link, Back goes back.
await t.page.click('#next');
await waitUrl(t.page, `${OUT}/b.html`);
b = await waitBar(t);
check('Back on after a link', b[0]?.disabled === false, JSON.stringify(b[0]));
await t.page.mouse.click(b[0].x, b[0].y);
check('Back goes back', await waitUrl(t.page, `${OUT}/a.html`), t.page.url());

// 3. Home opens Khoj's home, where there is no bar.
b = await waitBar(t);
await t.page.mouse.click(b[1].x, b[1].y);
check('Home opens the Khoj home', await waitUrl(t.page, `${khoj}/`), t.page.url());
await sleep(1500);
check('no bar on the Khoj home', !await t.page.evaluate(() => !!document.querySelector('khoj-nav')), t.page.url());
// And from Khoj's home, Back returns to the outside page.
await t.page.goBack();
check('the outside page is still behind Home', await waitUrl(t.page, `${OUT}/a.html`), t.page.url());
b = await opened(t);
check('Back on when Khoj is behind', b[0]?.disabled === false);
await t.page.close();

// 4. Where it shows: not on Khoj's pages or another Khoj port; yes on a loopback page that is not on a Khoj port.
t = await open();
for (const [url, want] of [[`${khoj}/safety/help/`, false], ['http://127.0.0.1:8735/a.html', false],
  ['http://127.0.0.1:8791/a.html', true], [`${OUT}/b.html`, true]]) {
  await t.page.goto(url);
  await sleep(1200);
  const has = (await bar(t)).length === 2;
  check(`${want ? 'bar' : 'no bar'} on ${url.replace(/^http:\/\//, '')}`, has === want);
}
await t.page.close();

// 5. Page scripts cannot press, hide or remove it.
t = await open();
await t.page.goto(`${OUT}/hostile.html`);
b = await waitBar(t);
check('bar on a strict CSP and Trusted Types page', b.length === 2 && b[1].name === 'Home');
check('the shadow root is closed', await t.page.evaluate(() => document.querySelector('khoj-nav').shadowRoot === null));
await t.page.evaluate(() => {
  const h = document.querySelector('khoj-nav');
  h.click();
  for (const type of ['pointerdown', 'mousedown', 'pointerup', 'mouseup', 'click']) {
    h.dispatchEvent(new MouseEvent(type, { bubbles: true, composed: true, clientX: 60, clientY: 30 }));
  }
  document.elementFromPoint(120, 30)?.click();
});
await sleep(1200);
check('a page script cannot press Home', t.page.url() === `${OUT}/hostile.html`, t.page.url());
await t.page.evaluate(() => document.querySelector('khoj-nav').remove());
await sleep(300);
check('put back after a page removes it', (await bar(t)).length >= 1);
await t.page.evaluate(() => {
  const h = document.querySelector('khoj-nav');
  h.setAttribute('style', 'display:none !important');
  try { h.hidePopover(); } catch { /* not open */ }
  const s = new CSSStyleSheet();
  s.replaceSync('khoj-nav { display: none !important; opacity: 0 !important; transform: translateY(-500px) !important }');
  document.adoptedStyleSheets = [...document.adoptedStyleSheets, s];
});
await sleep(300);
const look = await t.page.evaluate(() => {
  const h = document.querySelector('khoj-nav'), s = getComputedStyle(h), r = h.getBoundingClientRect();
  return { display: s.display, opacity: s.opacity, top: Math.round(r.top), open: h.matches(':popover-open') };
});
check('page styles cannot hide it', look.display === 'block' && look.opacity === '1' && look.top === 8 && look.open, JSON.stringify(look));
b = await opened(t);
await t.page.mouse.click(b[1].x, b[1].y);
check('a real press still works there', await waitUrl(t.page, `${khoj}/`), t.page.url());
await t.page.close();

// 6. Folding: after 3 s, or on scroll, one round 48 px button with the Khoj mark; hover, a tap or focus opens it.
t = await open();
await t.page.goto(`${OUT}/b.html`);
await t.page.goto(`${OUT}/a.html`);
b = await waitBar(t);
check('open at first', b.length === 2);
await t.page.mouse.move(900, 600);
await sleep(3600);
b = await bar(t);
check('folded after 3 s', b.length === 1 && b[0].name === 'Show Back and Home' && b[0].expanded === false,
  JSON.stringify(b));
check('folded: one 48 px button at the corner', b.length === 1 && Math.round(b[0].w) === 48 && Math.round(b[0].h) === 48 &&
  b[0].x < 64 && b[0].y < 64, b.map(x => `${x.w}x${x.h} at ${x.x},${x.y}`).join(' '));
const fold = b[0];
await t.page.mouse.move(fold.x, fold.y);
b = await buttons(t, 2);
check('hover opens it', b.length === 2 && b[0].name === 'Back' && b[1].name === 'Home', b.map(x => x.name).join(', '));
await t.page.mouse.move(900, 600);
await sleep(3600);
check('folds again after the pointer leaves', (await bar(t)).length === 1);
await t.page.touchscreen.tap(fold.x, fold.y);
b = await buttons(t, 2);
await sleep(700);
check('a tap opens it, and does nothing else', b.length === 2 && t.page.url() === `${OUT}/a.html`, t.page.url());
await t.page.touchscreen.tap(b[1].x, b[1].y);
check('a second tap on Home goes home', await waitUrl(t.page, `${khoj}/`), t.page.url());
await t.page.goBack();
await waitUrl(t.page, `${OUT}/a.html`);
b = await opened(t);
await t.page.mouse.move(900, 600);
check('open before the scroll', (await bar(t)).length === 2);
await t.page.mouse.wheel(0, 500);
b = await buttons(t, 1);
check('folds at once on scroll', b.length === 1, `${b.length} buttons`);
await t.page.mouse.wheel(0, -500);
await sleep(300);
await t.page.keyboard.press('Shift+Tab');
b = await buttons(t, 2);
check('keyboard focus opens it', b.length === 2, `${b.length} buttons`);
await sleep(3600);
check('stays open while focused', (await bar(t)).length === 2);
await t.page.keyboard.press('Enter');
check('Enter on Home goes home', await waitUrl(t.page, `${khoj}/`), t.page.url());
await t.page.close();

// 7. Every language: the computer's language from khoj-web's pages, simple words from the safety catalogs.
for (const l of Object.keys(catalogs)) {
  await useLanguage(l);
  t = await open();
  await t.page.goto(`${OUT}/b.html`);
  b = await waitBar(t);
  const c = catalogs[l];
  check(`labels in ${l}`, b[0]?.name === c['n.back'] && b[1]?.name === c['n.home'] && b[0]?.nav === c['n.label'],
    b.map(x => x.name).join(', '));
  await t.page.mouse.move(900, 600);
  await sleep(3600);
  b = await bar(t);
  check(`folded label in ${l}`, b.length === 1 && b[0].name === c['n.show'], b.map(x => x.name).join(', '));
  await t.page.close();
}

// 8. Screenshots: English and Hindi, light and dark, open and folded, and the keyboard focus ring.
for (const l of ['en', 'hi']) {
  await useLanguage(l);
  for (const scheme of ['light', 'dark']) {
    t = await open();
    await t.page.emulateMedia({ colorScheme: scheme });
    await t.page.goto(`${OUT}/b.html`);
    await t.page.goto(`${OUT}/a.html`);
    await waitBar(t);
    await sleep(400);
    await t.page.screenshot({ path: join(out, `nav-${l}-${scheme}.png`) });
    await t.page.screenshot({ path: join(out, `nav-${l}-${scheme}-zoom.png`), clip: { x: 0, y: 0, width: 360, height: 72 } });
    await t.page.mouse.move(900, 600);
    await sleep(3600);
    await t.page.screenshot({ path: join(out, `nav-${l}-${scheme}-folded.png`) });
    await t.page.screenshot({ path: join(out, `nav-${l}-${scheme}-folded-zoom.png`), clip: { x: 0, y: 0, width: 360, height: 72 } });
    if (l === 'en') {
      await t.page.keyboard.press('Shift+Tab');
      await sleep(400);
      await t.page.screenshot({ path: join(out, `nav-en-${scheme}-focus-zoom.png`), clip: { x: 0, y: 0, width: 360, height: 72 } });
    }
    await t.page.close();
  }
}
await useLanguage('en');

check('no page errors', errors.length === 0, errors.join(' | '));
await ctx.close();
servers.forEach(s => s.close());
console.log(`\n${passed} passed, ${failed} failed`);
process.exit(failed ? 1 : 0);
