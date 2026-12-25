// End-to-end checks against the booted TEST image (CI only). The guest's services are reached through QEMU hostfwd:
//   127.0.0.1:18730 -> khoj-web, :18731 -> khoj-policyd, :19222 -> the kiosk browser's DevTools (CDP).
// Writes $OUT/results.json and screenshots. Exit 1 if a required check fails.
import { chromium } from 'playwright-core';
import { writeFileSync } from 'node:fs';
import { randomInt } from 'node:crypto';

const OUT = process.env.OUT || 'test-out/e2e';
const WEB = 'http://127.0.0.1:18730';
const POLICYD = 'http://127.0.0.1:18731';
const CDP = 'http://127.0.0.1:19222';
const GUEST_WEB = 'http://127.0.0.1:8730';   // the address the kiosk itself uses
const QUERY = process.env.KHOJ_E2E_QUERY || 'water';
const checks = [];
const record = (name, ok, detail, required = true) => {
  checks.push({ name, ok: !!ok, required, detail: String(detail ?? '').slice(0, 500) });
  console.log(`${ok ? 'PASS' : 'FAIL'} ${name}${required ? '' : ' (informational)'}: ${detail ?? ''}`);
};
const sleep = (ms) => new Promise((r) => setTimeout(r, ms));
async function retry(fn, tries = 30, ms = 3000) {
  let err;
  for (let i = 0; i < tries; i++) {
    try { return await fn(); } catch (e) { err = e; await sleep(ms); }
  }
  throw err;
}
async function getJSON(url, opts) {
  const r = await fetch(url, { ...opts, signal: AbortSignal.timeout(10000) });
  const text = await r.text();
  let body; try { body = JSON.parse(text); } catch { body = text; }
  return { status: r.status, body };
}

// 1. policyd /v1/state, directly and through khoj-web's same-origin proxy.
let state = null;
try {
  const r = await retry(async () => {
    const x = await getJSON(`${POLICYD}/v1/state`);
    if (x.status !== 200) throw new Error(`status ${x.status}`);
    return x;
  }, 40);
  state = r.body;
  const ok = typeof state === 'object' && 'onboarded' in state && 'policy' in state;
  record('policyd_state', ok, JSON.stringify(state));
} catch (e) { record('policyd_state', false, e.message); }
try {
  const r = await getJSON(`${WEB}/api/policyd/v1/state`);
  record('khoj_web_policyd_proxy', r.status === 200 && typeof r.body === 'object', `status ${r.status}`, false);
} catch (e) { record('khoj_web_policyd_proxy', false, e.message, false); }

// 2. khoj-web answers and /setup/ loads (HTTP).
try {
  const r = await retry(async () => {
    const x = await fetch(`${WEB}/setup/`, { signal: AbortSignal.timeout(10000) });
    if (x.status !== 200) throw new Error(`status ${x.status}`);
    return x;
  }, 40);
  const html = await r.text();
  record('setup_http', /<html/i.test(html), `${html.length} bytes`);
} catch (e) { record('setup_http', false, e.message); }

// 3. Into the kiosk over CDP.
let browser, page;
try {
  browser = await retry(() => chromium.connectOverCDP(CDP, { timeout: 15000 }), 20);
  let pages = [];
  for (let i = 0; i < 20 && !pages.some((p) => p.url().startsWith('http')); i++) {
    pages = browser.contexts().flatMap((c) => c.pages());
    if (!pages.length) await sleep(1000);
    else break;
  }
  console.log(`CDP: ${browser.contexts().length} context(s), ${pages.length} page(s)`);
  page = pages.find((p) => p.url().startsWith('http')) || pages[0];
  record('kiosk_cdp', !!page, `pages: ${pages.map((p) => p.url()).join(', ')}`, false);
} catch (e) { record('kiosk_cdp', false, e.message, false); }

// If the kiosk cannot be reached over CDP (for example a browser policy turns remote debugging off), fall back to a
// browser on the runner, pointed at khoj-web through hostfwd. Those results are labelled "via runner browser".
let via = 'kiosk';
if (!page && process.env.KHOJ_E2E_NO_FALLBACK !== '1') {
  try {
    browser = await chromium.launch();
    page = await (await browser.newContext({ viewport: { width: 1366, height: 768 } })).newPage();
    via = 'runner browser';
    console.log('CDP not available; using a browser on the runner against khoj-web');
  } catch (e) { console.log(`no fallback browser: ${e.message}`); }
}
const base = () => (via === 'kiosk' ? GUEST_WEB : WEB);

async function snap(name) {
  if (!page) return;
  try { await page.screenshot({ path: `${OUT}/${name}.png`, timeout: 20000 }); } catch (e) { console.log(`screenshot ${name}: ${e.message}`); }
}

if (page) {
  if (via === 'kiosk') {
    const first = page.url();
    record('kiosk_start_url', first.startsWith(GUEST_WEB), first, false);
    await snap('kiosk-1-first-boot');
  }
  // /setup/ in the kiosk itself.
  try {
    await page.goto(`${base()}/setup/`, { waitUntil: 'load', timeout: 30000 });
    await sleep(2000);
    const text = (await page.innerText('body')).trim();
    record('setup_kiosk', new URL(page.url()).pathname.startsWith('/setup') && text.length > 0, `[${via}] ${page.url()} "${text.slice(0, 80)}"`);
    await snap('kiosk-2-setup');
  } catch (e) { record('setup_kiosk', false, e.message); }
}

// 4. Finish onboarding (test values only), so the kiosk shows the student home.
if (state && state.onboarded === false) {
  const pin = String(randomInt(100000, 999999));   // throwaway PIN for this VM only
  try {
    const r = await getJSON(`${POLICYD}/v1/onboarding`, {
      method: 'POST', headers: { 'content-type': 'application/json' },
      body: JSON.stringify({ mode: 'home', language: 'en', device_name: 'Integration test', guardian_pin: pin }),
    });
    record('onboarding_post', r.status >= 200 && r.status < 300, `status ${r.status} ${JSON.stringify(r.body)}`, false);
  } catch (e) { record('onboarding_post', false, e.message, false); }
}

if (page) {
  // 5. The kiosk shows the home screen.
  try {
    await page.goto(`${base()}/`, { waitUntil: 'load', timeout: 30000 });
    await sleep(3000);
    const path = new URL(page.url()).pathname;
    const hasBooks = await page.locator('a[href*="/books"], [data-app="books"], [data-href*="/books"]').count();
    const text = (await page.innerText('body')).trim();
    record('kiosk_home', path === '/' && (hasBooks > 0 || /books/i.test(text)), `[${via}] ${page.url()} books-links=${hasBooks} "${text.slice(0, 80)}"`);
    await snap('kiosk-3-home');
  } catch (e) { record('kiosk_home', false, e.message); await snap('kiosk-3-home'); }

  // 6. /books/ search returns results.
  try {
    await page.goto(`${base()}/books/`, { waitUntil: 'load', timeout: 30000 });
    await sleep(2000);
    await snap('kiosk-4-books');
    const input = page.locator('#bk-q, input[type=search], [role=searchbox], input[name=q], #q, #search, input[type=text]').first();
    await input.waitFor({ timeout: 30000 });
    // Polled from here with page.evaluate: page.waitForFunction evaluates a string inside the page, which the
    // pages' CSP refuses (no 'unsafe-eval'); page.evaluate goes through DevTools and is not subject to it.
    const until = async (fn, timeout) => {
      const end = Date.now() + timeout;
      for (;;) {
        const v = await page.evaluate(fn).catch(() => null);
        if (v) return v;
        if (Date.now() > end) throw new Error(`timed out after ${timeout} ms`);
        await sleep(1000);
      }
    };
    // The search box stays disabled until the class index has loaded.
    await until(() => { const q = document.querySelector('#bk-q'); return !!(q && !q.disabled); }, 120000).catch(() => {});
    await input.fill(QUERY);
    await input.press('Enter');
    const n = await until(() => {
      const sel = '.bk-results > li, [data-result], .result, .results > *, #results > *, a[href*="/books/page"], [data-testid="result"]';
      const c = document.querySelectorAll(sel).length;
      return c > 0 ? c : null;
    }, 180000);
    await sleep(1000);
    // No result text in the results: the books may be copyrighted NCERT books (test builds only).
    record('books_search', n > 0, `[${via}] query "${QUERY}": ${n} results`);
    await snap('kiosk-5-books-search');
  } catch (e) { record('books_search', false, e.message); await snap('kiosk-5-books-search'); }
  // Leave the kiosk on the home screen.
  await page.goto(`${base()}/`).catch(() => {});
  await sleep(2000);
  await snap('kiosk-6-final');
}

const failed = checks.filter((c) => c.required && !c.ok);
if (via !== 'kiosk') await browser?.close().catch(() => {});
writeFileSync(`${OUT}/results.json`, JSON.stringify({ booted: true, via, checks, passed: failed.length === 0 }, null, 2));
console.log(failed.length ? `E2E: ${failed.length} required check(s) failed` : 'E2E: all required checks passed');
process.exit(failed.length ? 1 : 0);
