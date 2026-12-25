// Performance benchmark against the booted PERF TEST image (CI only, see perf/ci/run-bench.sh and perf.yml).
// The guest is reached through QEMU hostfwd:
//   :18730 khoj-web, :18731 khoj-policyd, :19222 kiosk DevTools (ci/integration/rootfs-hook)
//   :18733 khoj-tutor, :18798 the perf probe (perf/ci/bench-hook)
// Steps: first boot -> onboarding -> reboot -> second boot (the measured boot) -> idle -> app opens -> Books search ->
// tutor answer while Books stays open -> final OOM check. Everything raw goes to $OUT/raw.json; report.py makes the
// numbers. No book text and no answer text is kept: only sizes, counts and times.
import { chromium } from 'playwright-core';
import { readFileSync, writeFileSync } from 'node:fs';
import { connect } from 'node:net';
import { randomInt } from 'node:crypto';

const OUT = process.env.OUT || 'perf-out';
const SERIAL = process.env.SERIAL || `${OUT}/serial.log`;
const QEMU_START_MS = Number(process.env.QEMU_START_MS || Date.now());
const HOST = '127.0.0.1';
const POLICYD = `http://${HOST}:18731`;
const TUTOR = `http://${HOST}:18733`;
const CDP = `http://${HOST}:19222`;
const GUEST_WEB = 'http://127.0.0.1:8730';
const QUERY = process.env.KHOJ_PERF_QUERY || 'water';
const IDLE_SETTLE_S = Number(process.env.KHOJ_PERF_IDLE_S || 90);

const raw = { started: new Date().toISOString(), steps: {}, errors: [] };
const sleep = (ms) => new Promise((r) => setTimeout(r, ms));
const log = (...a) => console.log(new Date().toISOString().slice(11, 19), ...a);
const save = () => writeFileSync(`${OUT}/raw.json`, JSON.stringify(raw, null, 1));
const err = (step, e) => { const m = `${step}: ${e?.message || e}`; raw.errors.push(m); log('ERROR', m); };

function probe(cmd, timeoutMs = 60000) {
  return new Promise((resolve, reject) => {
    let buf = '';
    const s = connect(18798, HOST, () => s.end(`${cmd}\n`));
    s.setEncoding('utf8');
    s.setTimeout(timeoutMs, () => { s.destroy(); reject(new Error(`probe ${cmd}: timeout`)); });
    s.on('data', (d) => { buf += d; });
    s.on('error', reject);
    s.on('close', () => (buf ? resolve(buf) : reject(new Error(`probe ${cmd}: empty answer`))));
  });
}
async function retry(fn, tries, ms) {
  let e;
  for (let i = 0; i < tries; i++) {
    try { return await fn(); } catch (x) { e = x; await sleep(ms); }
  }
  throw e;
}
// The n-th boot report line (either kind). The report only looks for the student's browser, so "NOT running" can
// also mean the kiosk runs as another user (the profile picker); the probe checks for any kiosk browser.
async function waitMarker(n, timeoutS) {
  const t0 = Date.now();
  while (Date.now() - t0 < timeoutS * 1000) {
    let text = '';
    try { text = readFileSync(SERIAL, 'latin1'); } catch { /* not yet */ }
    const marks = [...text.matchAll(/khoj-os: browser (NOT )?running/g)];
    if (marks.length >= n) {
      const ok = !marks[n - 1][1];
      return { ok, report: ok ? 'running' : 'not running', host_s: (Date.now() - QEMU_START_MS) / 1000 };
    }
    await sleep(1000);
  }
  return { ok: false, timeout: true, host_s: (Date.now() - QEMU_START_MS) / 1000 };
}
async function getJSON(url, opts = {}) {
  const r = await fetch(url, { ...opts, signal: AbortSignal.timeout(opts.timeout || 15000) });
  const text = await r.text();
  let body; try { body = JSON.parse(text); } catch { body = text.slice(0, 300); }
  return { status: r.status, body };
}

let browser = null;
let page = null;
const crashes = [];
// Never close the CDP connection to the kiosk (that could close the kiosk browser); a reboot drops it anyway.
async function kiosk() {
  page = null;
  browser = await retry(() => chromium.connectOverCDP(CDP, { timeout: 15000 }), 30, 3000);
  // The kiosk window's page target can appear a little after DevTools starts listening.
  for (let i = 0; i < 60 && !page; i++) {
    const pages = browser.contexts().flatMap((c) => c.pages());
    page = pages.find((p) => p.url().startsWith('http')) || pages[0] || null;
    if (!page) await sleep(1000);
  }
  if (!page) {
    raw.cdp_targets = await getJSON(`${CDP}/json/list`).then((r) => r.body).catch((e) => String(e));
    throw new Error(`no kiosk page (targets: ${JSON.stringify(raw.cdp_targets).slice(0, 300)})`);
  }
  page.on('crash', () => crashes.push({ at: new Date().toISOString(), url: page.url() }));
  return page;
}
// When the kiosk's current document finished loading, as seconds since the guest kernel started.
async function kioskReady(guestBootEpochS) {
  const t = await page.evaluate(() => {
    const n = performance.getEntriesByType('navigation')[0];
    return { origin: performance.timeOrigin, load: n ? n.loadEventEnd : null, dcl: n ? n.domContentLoadedEventEnd : null,
      fcp: (performance.getEntriesByName('first-contentful-paint')[0] || {}).startTime ?? null, url: location.href };
  });
  const at = (ms) => (ms == null || ms <= 0 ? null : (t.origin + ms) / 1000 - guestBootEpochS);
  return { url: t.url, page_start_s: t.origin / 1000 - guestBootEpochS, fcp_s: at(t.fcp), dcl_s: at(t.dcl), load_s: at(t.load) };
}
// Guest boot epoch from a probe answer: wall clock minus uptime, read together.
function bootEpoch(text) {
  const m = text.match(/@@ time\n([\d.]+)\n([\d.]+)/);
  return m ? Number(m[1]) - Number(m[2]) : null;
}

async function measureBoot(n) {
  const step = {};
  const mk = await waitMarker(n, 900);
  step.marker = mk;
  log(`boot ${n}: marker`, JSON.stringify(mk));
  if (mk.timeout) err(`boot${n}.marker`, 'no boot report line on the serial console');
  // systemd-analyze refuses until boot is finished; give slow units time.
  try {
    step.analyze = await retry(async () => {
      const a = await probe('analyze');
      if (/not yet finished|Bootup is not yet/i.test(a)) throw new Error('boot not finished');
      return a;
    }, 60, 5000);
  } catch (e) { err(`boot${n}.analyze`, e); step.analyze = await probe('analyze').catch((x) => String(x)); }
  const be = bootEpoch(step.analyze);
  try {
    // DevTools answers once the kiosk browser runs (whatever user the session has).
    await retry(async () => { const r = await getJSON(`${CDP}/json/version`, { timeout: 5000 }); if (r.status !== 200) throw new Error(r.status); },
      60, 3000).catch(() => {});
    await kiosk();
    // The first document may still be loading on a slow disk.
    await page.waitForLoadState('load', { timeout: 120000 }).catch(() => {});
    step.kiosk = await kioskReady(be);
    log(`boot ${n}: kiosk`, JSON.stringify(step.kiosk));
  } catch (e) { err(`boot${n}.kiosk`, e); }
  step.snap = await probe('snap').catch((e) => { err(`boot${n}.snap`, e); return ''; });
  step.bootlog = await probe('bootlog').catch((e) => { err(`boot${n}.bootlog`, e); return ''; });
  return step;
}

// Open one app in the kiosk, from the home screen, cold (first open since boot).
async function openApp(name, url, readySel) {
  const r = { name, url };
  try {
    await page.goto(`${GUEST_WEB}/`, { waitUntil: 'load', timeout: 60000 });
    await sleep(3000);
    const t0 = Date.now();
    const resp = await page.goto(url, { waitUntil: 'load', timeout: 120000 });
    r.load_ms = Date.now() - t0;
    r.status = resp ? resp.status() : null;
    if (readySel) {
      await page.locator(readySel).first().waitFor({ timeout: 60000 }).then(() => { r.ready_ms = Date.now() - t0; })
        .catch(() => { r.ready_ms = null; });
    }
    // The shell polls the system status, so it never goes network-idle: cap the wait at 15 s (reported as null).
    r.idle_ms = await page.waitForLoadState('networkidle', { timeout: 15000 }).then(() => Date.now() - t0).catch(() => null);
    r.nav = await page.evaluate(() => {
      const n = performance.getEntriesByType('navigation')[0];
      const fcp = performance.getEntriesByName('first-contentful-paint')[0];
      return { ttfb: n?.responseStart, dcl: n?.domContentLoadedEventEnd, load: n?.loadEventEnd, fcp: fcp?.startTime,
        resources: performance.getEntriesByType('resource').length,
        transfer_kb: Math.round(performance.getEntriesByType('resource').reduce((s, e) => s + (e.transferSize || 0), 0) / 1024),
        final_url: location.href, text_len: (document.body?.innerText || '').length };
    });
    r.ok = r.status == null || r.status < 400;
  } catch (e) { r.ok = false; r.error = e.message.slice(0, 300); }
  log(`app ${name}`, JSON.stringify({ ok: r.ok, load_ms: r.load_ms, ready_ms: r.ready_ms, idle_ms: r.idle_ms, error: r.error }));
  return r;
}

// Ask the tutor; time to the first streamed piece of the answer. The answer text is not kept.
const TUTOR_Q = JSON.parse(readFileSync(new URL('./tutor-question.json', import.meta.url), 'utf8'));
async function ask(label) {
  const r = { label };
  const t0 = Date.now();
  try {
    const resp = await fetch(`${TUTOR}/v1/ask`, {
      method: 'POST', headers: { 'content-type': 'application/json' }, body: JSON.stringify(TUTOR_Q),
      signal: AbortSignal.timeout(600000),
    });
    r.http = resp.status;
    if (resp.status !== 200) { r.error = (await resp.text()).slice(0, 200); return r; }
    const dec = new TextDecoder();
    let buf = ''; let chars = 0;
    r.events = [];
    for await (const chunk of resp.body) {
      buf += dec.decode(chunk, { stream: true });
      let i;
      while ((i = buf.indexOf('\n')) >= 0) {
        const line = buf.slice(0, i).trim(); buf = buf.slice(i + 1);
        if (!line) continue;
        let ev; try { ev = JSON.parse(line); } catch { continue; }
        const at = Date.now() - t0;
        if (ev.type === 'delta') {
          chars += (ev.text || '').length;
          if (r.ttft_ms == null) {
            r.ttft_ms = at;
            // Memory while the model is generating.
            probe('snap').then((s) => { r.snap_generating = s; }).catch(() => {});
          }
        } else if (ev.type === 'done') {
          r.done_ms = at;
          r.refused = ev.refused; r.reason = ev.reason ?? null; r.model = ev.model ?? null;
          r.passages_used = ev.passages_used; r.citations = (ev.citations || []).length;
          r.timings = ev.timings || null; r.answer_chars = (ev.answer || '').length;
        } else if (ev.type === 'error') {
          r.error = ev.error;
        } else {
          r.events.push({ type: ev.type, state: ev.state, at_ms: at });
        }
      }
    }
    r.streamed_chars = chars;
  } catch (e) { r.error = e.message.slice(0, 300); }
  await sleep(2000);
  log(`tutor ${label}`, JSON.stringify({ http: r.http, ttft_ms: r.ttft_ms, done_ms: r.done_ms, refused: r.refused,
    model: r.model, error: r.error, timings: r.timings }));
  return r;
}

try {
  // 1. First boot (onboarding screen), then finish onboarding with a throwaway PIN for this VM.
  raw.steps.boot1 = await measureBoot(1);
  save();
  // A throwaway PIN for this VM only, avoiding what policyd calls weak (repeats, runs, years).
  const weak = (p) => /^(\d)\1+$/.test(p) || /^(19|20)/.test(p) || '0123456789'.includes(p) || '9876543210'.includes(p);
  let pin;
  do pin = String(randomInt(100000, 999999)); while (weak(pin));
  try {
    const st = await retry(() => getJSON(`${POLICYD}/v1/state`), 20, 3000);
    raw.steps.policyd_state_before = { status: st.status, onboarded: st.body?.onboarded };
    if (st.body?.onboarded === false) {
      const r = await getJSON(`${POLICYD}/v1/onboarding`, {
        method: 'POST', headers: { 'content-type': 'application/json' },
        body: JSON.stringify({ mode: 'home', language: 'en', device_name: 'Perf test', guardian_pin: pin }),
      });
      raw.steps.onboarding = { status: r.status, error: r.body?.error ?? null };
    }
  } catch (e) { err('onboarding', e); }

  // 2. Reboot: the second boot is the everyday boot (onboarded, caches made on the first boot) and is the one budgeted.
  raw.steps.reboot_host_s = (Date.now() - QEMU_START_MS) / 1000;
  await probe('reboot').catch((e) => err('reboot', e));
  browser = null; page = null;
  await sleep(10000);
  raw.steps.boot2 = await measureBoot(2);
  save();

  // 3. Idle: home screen, nothing opened, after the boot settles.
  try { await page.goto(`${GUEST_WEB}/`, { waitUntil: 'load', timeout: 60000 }); } catch (e) { err('home', e); }
  log(`idle: waiting ${IDLE_SETTLE_S} s`);
  await sleep(IDLE_SETTLE_S * 1000);
  raw.steps.idle = { snap: await probe('snap').catch((e) => { err('idle.snap', e); return ''; }), url: page?.url() };
  save();

  // 4. App open times, cold. Shell views first, then the app servers themselves where the shell view is still a
  // placeholder ("coming soon").
  raw.steps.apps = [];
  for (const [name, url, sel] of [
    ['books', `${GUEST_WEB}/books/`, '#bk-q, input[type=search]'],
    ['ask', `${GUEST_WEB}/ask/`, null],
    ['wiki', `${GUEST_WEB}/wiki/`, null],
    ['coding', `${GUEST_WEB}/coding/`, null],
    ['wiki_server', 'http://127.0.0.1:8734/', null],
    ['coding_server', 'http://127.0.0.1:8735/', null],
    ['coding_python', 'http://127.0.0.1:8735/python.html', null],
  ]) raw.steps.apps.push(await openApp(name, url, sel));
  // Back on the home screen after visiting every app: what stays in memory (back-forward cache, renderers).
  try { await page.goto(`${GUEST_WEB}/`, { waitUntil: 'load', timeout: 60000 }); await sleep(10000); } catch (e) { err('apps.home', e); }
  raw.steps.apps_snap = await probe('snap').catch((e) => { err('apps.snap', e); return ''; });
  save();

  // 5. Books with search open: a search loads the embedding model and the class index.
  await probe('sample-start').catch((e) => err('sample-start', e));
  const books = { query_len: QUERY.length };
  try {
    await page.goto(`${GUEST_WEB}/books/`, { waitUntil: 'load', timeout: 60000 });
    await sleep(2000);
    const input = page.locator('#bk-q, input[type=search], [role=searchbox], input[name=q], #q, #search, input[type=text]').first();
    await input.waitFor({ timeout: 30000 });
    await input.fill(QUERY);
    const t0 = Date.now();
    await input.press('Enter');
    // Poll with evaluate(): waitForFunction's polling uses eval, which the pages' CSP refuses.
    const count = () => page.evaluate(() => document.querySelectorAll(
      '.bk-results > li, [data-result], .result, .results > *, #results > *, a[href*="/books/page"], [data-testid="result"]').length);
    for (let i = 0; i < 480 && !books.results; i++) {
      const c = await count().catch(() => 0);
      if (c > 0) books.results = c; else await sleep(500);
    }
    if (!books.results) throw new Error('no search results in 240 s');
    books.search_ms = Date.now() - t0;
    await sleep(10000);
  } catch (e) { books.error = e.message.slice(0, 300); err('books_search', e); }
  books.snap = await probe('snap').catch((e) => { err('books.snap', e); return ''; });
  raw.steps.books_search = books;
  log('books search', JSON.stringify({ results: books.results, search_ms: books.search_ms, error: books.error }));
  save();

  // 6. The tutor answers while the browser has Books and its search open (cold: model load included; then warm).
  const tutor = {};
  tutor.status_before = await getJSON(`${TUTOR}/v1/status`).catch((e) => ({ error: e.message }));
  tutor.cold = await ask('cold');
  tutor.warm = await ask('warm');
  tutor.status_after = await getJSON(`${TUTOR}/v1/status`).catch((e) => ({ error: e.message }));
  raw.steps.tutor = tutor;
  raw.steps.samples = await probe('sample-stop').catch((e) => { err('sample-stop', e); return ''; });
  save();

  // 7. Final state: did anything get killed?
  await sleep(5000);
  raw.steps.final = { snap: await probe('snap').catch((e) => { err('final.snap', e); return ''; }),
    url: page?.url(), crashes };
  try { await page.goto(`${GUEST_WEB}/`, { waitUntil: 'load', timeout: 60000 }); } catch { /* best effort */ }
} catch (e) {
  err('bench', e);
}
raw.finished = new Date().toISOString();
save();
log(raw.errors.length ? `bench finished with ${raw.errors.length} error(s)` : 'bench finished');
process.exit(0);
