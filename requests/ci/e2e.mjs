// End-to-end run of the Requests system (GitHub Actions only, .github/workflows/requests.yml). Already running:
//   khoj-policyd   127.0.0.1:8731 (-dry-run), admin socket $POLICYD_SOCKET
//   khoj-requests  127.0.0.1:8748, linked through -server to requests-demo
//   requests-demo  127.0.0.1:8090: the shared package as a parent dashboard and a school's, with made-up accounts
// This script plays khoj-web (static pages on 127.0.0.1:8730, /api/policyd/ and /api/requests/ proxied), sets the
// computer up with its time over, then drives Chromium:
//   1. the child asks for 30 more minutes on the time-over screen;
//   2. the parent approves in the dashboard inbox; khoj-policyd must report the time extended within seconds;
//   3. a school lab computer asks to install an app: the teacher can't approve it, the school admin can;
//   4. the blocked-site Ask (only the domain, after the child agrees), extra time on a day, My requests in Hindi,
//      automatic answers and the history.
// Screenshots go to out/; a summary to out/e2e.json and $GITHUB_STEP_SUMMARY.
import http from 'node:http';
import { readFile, stat, mkdir, writeFile, appendFile } from 'node:fs/promises';
import { join, extname, dirname } from 'node:path';
import { fileURLToPath } from 'node:url';
import { chromium } from 'playwright';

const ROOT = join(dirname(fileURLToPath(import.meta.url)), '..', '..');
const OUT = join(ROOT, 'requests', 'ci', 'out');
const SOCKET = process.env.POLICYD_SOCKET;
const DEMO = 'http://127.0.0.1:8090';
const WEB = 'http://127.0.0.1:8730';
const PIN = '4719';
const results = [];
const check = (name, ok, detail = '') => {
  results.push({ name, ok: !!ok, detail });
  console.log(`${ok ? 'ok  ' : 'FAIL'} ${name}${detail ? `: ${detail}` : ''}`);
};

// ---------- khoj-web, as far as these screens need it ----------
const MOUNTS = [
  ['/requests/i18n/', 'requests/i18n/'],
  ['/requests/', 'requests/www/'],
  ['/safety/', 'safety/www/'],
  ['/', 'web/www/'],
];
const TYPES = { '.html': 'text/html; charset=utf-8', '.js': 'text/javascript', '.mjs': 'text/javascript', '.css': 'text/css',
  '.json': 'application/json', '.svg': 'image/svg+xml', '.png': 'image/png', '.woff2': 'font/woff2' };
const PROXIES = [['/api/policyd/', 8731, true], ['/api/requests/', 8748, false]];

function proxy(req, res, port, strip, prefix) {
  const path = strip ? req.url.slice(prefix.length - 1) : req.url;
  const headers = { ...req.headers, host: `127.0.0.1:${port}` };
  delete headers.cookie;
  const p = http.request({ host: '127.0.0.1', port, path, method: req.method, headers }, (r) => {
    res.writeHead(r.statusCode, { ...r.headers, 'cache-control': 'no-store' });
    r.pipe(res);
  });
  p.on('error', () => { res.writeHead(502, { 'content-type': 'application/json' }); res.end('{"error":"unavailable"}'); });
  req.pipe(p);
}

async function serveStatic(req, res) {
  const url = new URL(req.url, WEB);
  let path = decodeURIComponent(url.pathname);
  if (path.includes('..')) { res.writeHead(400); res.end(); return; }
  const [pre, dir] = MOUNTS.find(([p]) => path.startsWith(p));
  let file = join(ROOT, dir, path.slice(pre.length));
  try {
    let s = await stat(file);
    if (s.isDirectory()) { file = join(file, 'index.html'); s = await stat(file); }
  } catch {
    try { await stat(file + '/index.html'); file += '/index.html'; } catch { res.writeHead(404); res.end('not found'); return; }
  }
  res.writeHead(200, {
    'content-type': TYPES[extname(file)] || 'application/octet-stream',
    'content-security-policy': "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; connect-src 'self'",
    'cache-control': 'no-store',
  });
  res.end(await readFile(file));
}

const web = http.createServer((req, res) => {
  for (const [pre, port, strip] of PROXIES) if (req.url.startsWith(pre)) return proxy(req, res, port, strip, pre);
  serveStatic(req, res).catch(() => { res.writeHead(500); res.end(); });
});
await new Promise((ok) => web.listen(8730, '127.0.0.1', ok));

// ---------- helpers ----------
function call(base, method, path, body, { socket, headers = {} } = {}) {
  return new Promise((resolve, reject) => {
    const u = socket ? null : new URL(path, base);
    const data = body === undefined ? undefined : JSON.stringify(body);
    const req = http.request({
      ...(socket ? { socketPath: socket, path, host: 'localhost' } : { host: u.hostname, port: u.port, path: u.pathname + u.search }),
      method, headers: { ...(data ? { 'content-type': 'application/json' } : {}), ...headers },
    }, (res) => {
      let b = '';
      res.on('data', (c) => { b += c; });
      res.on('end', () => {
        let j = null;
        try { j = b ? JSON.parse(b) : null; } catch { j = b; }
        resolve({ status: res.statusCode, body: j, headers: res.headers });
      });
    });
    req.on('error', reject);
    if (data) req.write(data);
    req.end();
  });
}
const policyd = (m, p, b) => call('http://127.0.0.1:8731', m, p, b);
const admin = (m, p, b) => call(null, m, p, b, { socket: SOCKET });
const sleep = (ms) => new Promise((r) => setTimeout(r, ms));

async function session(as) {
  const r = await call(DEMO, 'GET', `/demo/login?as=${as}`);
  const cookie = (r.headers['set-cookie'] || [])[0].split(';')[0];
  const c = await call(DEMO, 'GET', '/demo/csrf', undefined, { headers: { cookie } });
  return { cookie, csrf: c.body.csrf, as };
}
const asUser = (s, m, p, b) => call(DEMO, m, p, b, { headers: { cookie: s.cookie, 'x-csrf-token': s.csrf } });

await mkdir(OUT, { recursive: true });

// ---------- the computer: set up, time over ----------
let r = await policyd('POST', '/v1/onboarding', { mode: 'home', language: 'en', device_name: "Asha's computer", guardian_pin: PIN });
check('khoj-policyd onboarding', r.status === 200, `${r.status}`);
r = await policyd('GET', '/v1/state');
const pol = r.body.policy;
const ist = new Date(Date.now() + 5.5 * 3600e3);
const hhmm = (h) => `${String(((h % 24) + 24) % 24).padStart(2, '0')}:00`;
pol.run_hours = [{ days: ['mon', 'tue', 'wed', 'thu', 'fri', 'sat', 'sun'], start: hhmm(ist.getUTCHours() + 2), end: hhmm(ist.getUTCHours() + 3) }];
r = await admin('PUT', '/v1/policy', { policy: pol });
check('local policy set through the admin socket', r.status === 200, `${r.status} ${JSON.stringify(r.body).slice(0, 120)}`);
r = await policyd('GET', '/v1/state');
check('computer time is over', r.body.now_allowed === false, `blocked_reason=${r.body.blocked_reason}`);

const browser = await chromium.launch();
const ctx = await browser.newContext({ viewport: { width: 1366, height: 768 }, locale: 'en-IN', timezoneId: 'Asia/Kolkata' });
const shot = async (page, name) => { await page.waitForTimeout(400); await page.screenshot({ path: join(OUT, `${name}.png`), fullPage: true }); };
const errors = [];
ctx.on('page', (p) => p.on('pageerror', (e) => errors.push(`${p.url()}: ${e.message}`)));

// 1. The child asks on the time-over screen.
const kid = await ctx.newPage();
kid.on('pageerror', (e) => errors.push(`${kid.url()}: ${e.message}`));
await kid.goto(`${WEB}/blocked`);
await kid.getByTestId('ask-more-30').waitFor({ timeout: 15000 });
await shot(kid, '01-time-over-ask');
await kid.getByTestId('ask-more-30').click();
// Choosing only asks to confirm; nothing is sent yet.
await kid.getByTestId('ask-more-confirm').waitFor({ timeout: 5000 });
await shot(kid, '01b-time-over-confirm');
check('choosing 30 asks to confirm first', (await asUser(await session('parent'), 'GET', '/api/requests/v1/inbox?state=pending')).body.requests?.every((x) => x.device_id !== 'home-pc' || x.kind !== 'more_time') ?? false);
await kid.getByTestId('ask-more-send').click();
await kid.getByTestId('rq-status').filter({ hasText: 'your parent' }).waitFor({ timeout: 10000 });
await shot(kid, '02-time-over-asked');
check('the time-over screen asks the parent', true);

// 2. The parent approves; the time is extended within seconds.
const parent = await session('parent');
let key = '';
for (let i = 0; i < 40 && !key; i++) {
  const inbox = await asUser(parent, 'GET', '/api/requests/v1/inbox?state=pending');
  key = (inbox.body.requests || []).find((x) => x.device_id === 'home-pc' && x.kind === 'more_time')?.key || '';
  if (!key) await sleep(250);
}
check('the request reached the parent dashboard', !!key);
const dash = await browser.newContext({ viewport: { width: 1280, height: 800 }, locale: 'en-IN', timezoneId: 'Asia/Kolkata' });
await dash.addCookies([{ name: 'rq_demo', value: 'parent', url: DEMO }]);
const pp = await dash.newPage();
pp.on('pageerror', (e) => errors.push(`${pp.url()}: ${e.message}`));
await pp.goto(`${DEMO}/requests`);
await shot(pp, '03-parent-inbox');
const t0 = Date.now();
await pp.locator(`[data-testid="pending-${key}"] [data-testid="approve"]`).click();
let extendedIn = null;
for (let i = 0; i < 100; i++) {
  r = await policyd('GET', '/v1/state');
  if (r.body.now_allowed) { extendedIn = (Date.now() - t0) / 1000; break; }
  await sleep(100);
}
check('approved: time extended on the computer', extendedIn !== null && extendedIn < 10, `${extendedIn}s`);
await pp.waitForLoadState();
await shot(pp, '04-parent-inbox-approved');
await kid.waitForTimeout(1500);
await kid.goto(`${WEB}/requests/`);
await kid.getByTestId('outcome').filter({ hasText: 'Approved by Mummy' }).first().waitFor({ timeout: 10000 });
await shot(kid, '05-my-requests-approved');
check('the child sees who decided', true, 'Approved by Mummy');

// 3. School lab: an install needs the school admin.
const lab = await call(DEMO, 'POST', '/api/school/v1/devices/requests', {
  id: 'lab-install-0001', kind: 'app_install', app: 'org.geogebra.GeoGebra', app_name: 'GeoGebra', app_tags: ['maths', 'learning'],
  context: { ownership: 'school_lab' },
}, { headers: { authorization: 'Bearer tok-lab-pc-demo-0001' } });
check('lab computer asks to install', lab.status === 201 && lab.body.request.approver === 'school_admin', `${lab.status} ${lab.body?.request?.approver}`);
const teacher = await session('teacher');
const tin = await asUser(teacher, 'GET', '/api/requests/v1/inbox?state=pending');
const lkey = (tin.body.requests || []).find((x) => x.device_id === 'lab-pc' && x.kind === 'app_install')?.key;
r = await asUser(teacher, 'POST', `/api/requests/v1/${lkey}/decide`, { decision: 'approve' });
check('the teacher cannot approve an install', r.status === 403 && r.body.error === 'not_your_decision', `${r.status} ${r.body?.error}`);
const tctx = await browser.newContext({ viewport: { width: 1280, height: 800 }, locale: 'en-IN' });
await tctx.addCookies([{ name: 'rq_demo', value: 'teacher', url: DEMO }]);
const tp = await tctx.newPage();
await tp.goto(`${DEMO}/requests`);
await shot(tp, '06-teacher-inbox');
const other = await session('other');
r = await asUser(other, 'POST', `/api/requests/v1/${lkey}/decide`, { decision: 'approve' });
check('another family cannot see it (IDOR)', r.status === 404, `${r.status}`);
const schooladmin = await session('admin');
r = await asUser(schooladmin, 'POST', `/api/requests/v1/${lkey}/decide`, { decision: 'approve' });
check('the school admin can approve it', r.status === 200 && r.body.request?.state === 'approved', `${r.status}`);
const actx = await browser.newContext({ viewport: { width: 1280, height: 800 }, locale: 'en-IN' });
await actx.addCookies([{ name: 'rq_demo', value: 'admin', url: DEMO }]);
const ap = await actx.newPage();
await ap.goto(`${DEMO}/requests`);
await shot(ap, '07-school-admin-inbox');

// 4. The blocked-site Ask: nothing is sent until the child chooses to share the domain.
// The parent's site list reaches the browser as policy, so the extension passes ERR_BLOCKED_BY_ADMINISTRATOR.
await kid.goto(`${WEB}/safety/blocked/#h=games.example.com&e=ERR_BLOCKED_BY_ADMINISTRATOR`);
await kid.getByTestId('ask-site').waitFor({ timeout: 10000 });
await shot(kid, '08-blocked-site-ask');
await kid.getByTestId('ask-site').click();
await shot(kid, '09-blocked-site-consent');
await kid.getByTestId('ask-site-share').click();
await kid.getByTestId('rq-status').filter({ hasText: 'your parent' }).waitFor({ timeout: 10000 });
await shot(kid, '10-blocked-site-asked');
let site = null;
for (let i = 0; i < 40 && !site; i++) {
  const inbox = await asUser(parent, 'GET', '/api/requests/v1/inbox?state=pending');
  site = (inbox.body.requests || []).find((x) => x.device_id === 'home-pc' && x.kind === 'site');
  if (!site) await sleep(250);
}
check('only the domain reaches the parent', site && site.domain === 'games.example.com' && !('path' in site), JSON.stringify(site?.domain));

// Extra time on a day, with a reason.
await kid.goto(`${WEB}/requests/`);
await kid.getByTestId('ask-day').waitFor();
await kid.getByTestId('min-90').click();
await kid.getByTestId('ask-day-reason').fill('Science project');
await kid.getByTestId('ask-day-send').click();
await kid.locator('#day-status').filter({ hasText: 'your parent' }).waitFor({ timeout: 10000 });
await shot(kid, '11-my-requests-extra-time');
// "Take back" asks first; keeping it changes nothing.
await kid.getByTestId('take-back').first().click();
await kid.locator('dialog.k-dialog').waitFor();
await shot(kid, '11b-take-back-confirm');
await kid.locator('dialog.k-dialog button[value="cancel"]').click();
check('take back asks to confirm', await kid.getByTestId('take-back').count() > 0);

// My requests in Hindi and Tamil, and on a phone-sized screen.
for (const [lang, name] of [['hi', '12-my-requests-hi'], ['ta', '13-my-requests-ta']]) {
  const c = await browser.newContext({ viewport: { width: 1024, height: 600 }, locale: `${lang}-IN`, timezoneId: 'Asia/Kolkata' });
  await c.addInitScript((l) => { try { localStorage.setItem('khoj.lang', l); } catch { /* */ } }, lang);
  const p = await c.newPage();
  p.on('pageerror', (e) => errors.push(`${lang}: ${e.message}`));
  await p.goto(`${WEB}/requests/`);
  await p.waitForSelector('body[data-ready="1"]', { timeout: 10000 });
  await shot(p, name);
  await c.close();
}
await pp.goto(`${DEMO}/requests`);
await shot(pp, '14-parent-inbox-new');
await pp.goto(`${DEMO}/requests/rules`);
await shot(pp, '15-parent-rules');
await pp.getByTestId('rule-remove').first().click();
await shot(pp, '15b-parent-rules-remove-confirm');
await pp.locator('input[name="preset"][value="never"]').check();
await pp.locator('input[name="preset"][value="never"]').scrollIntoViewIfNeeded();
await shot(pp, '15c-parent-rules-never-dates');
await pp.goto(`${DEMO}/requests/audit`);
await shot(pp, '16-parent-history');
const phone = await browser.newContext({ viewport: { width: 390, height: 844 }, locale: 'hi-IN', deviceScaleFactor: 2 });
await phone.addCookies([{ name: 'rq_demo', value: 'parent', url: DEMO }, { name: 'khoj_lang', value: 'hi', url: DEMO }]);
const ph = await phone.newPage();
await ph.goto(`${DEMO}/requests`);
await shot(ph, '17-parent-inbox-phone-hi');
await ph.goto(`${DEMO}/requests/audit`);
await shot(ph, '18-parent-history-phone-hi');
await ph.goto(`${DEMO}/requests/rules`);
await shot(ph, '19-parent-rules-phone-hi');

// The shell's own page transitions abort when a page navigates away mid-transition; that is not a script error.
const real = errors.filter((e) => !/Transition was aborted/.test(e));
check('no script errors', real.length === 0, real.join(' | '));
await browser.close();
web.close();

const ok = results.every((x) => x.ok);
await writeFile(join(OUT, 'e2e.json'), JSON.stringify({ ok, extended_in_seconds: extendedIn, results }, null, 2));
if (process.env.GITHUB_STEP_SUMMARY) {
  await appendFile(process.env.GITHUB_STEP_SUMMARY, `## Requests end to end\n\n| Check | Result |\n|---|---|\n${
    results.map((x) => `| ${x.name} | ${x.ok ? 'ok' : 'FAIL'} ${x.detail.replace(/\|/g, '/')} |`).join('\n')}\n`);
}
process.exit(ok ? 0 : 1);
