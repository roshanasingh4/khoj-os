// End-to-end test of Send feedback and Software updates in Chromium (Playwright), run by .github/workflows/beta.yml.
//
// It starts the real khoj-beta service (beta/bin/khoj-beta) with stand-ins for khoj-policyd (below), the system
// tools (fixtures/bin: the sample journal with planted personal data), and the real feedback receiver
// (khoj-feedback-receiver) talking to a stand-in GitHub (below). Then it goes through the flows as a student and a
// guardian would, in English and Hindi, light and dark, and saves a screenshot of every screen to the output folder.
//
//   node flow.mjs <out dir>     (env: BETA_BIN, RECEIVER_BIN, SHARED, WWW)
import { chromium } from 'playwright';
import { spawn } from 'node:child_process';
import http from 'node:http';
import fs from 'node:fs';
import path from 'node:path';
import os from 'node:os';

const OUT = path.resolve(process.argv[2] || 'out');
fs.mkdirSync(OUT, { recursive: true });
const HERE = path.dirname(new URL(import.meta.url).pathname);
const BETA = process.env.BETA_BIN, RECEIVER = process.env.RECEIVER_BIN;
const SHARED = path.resolve(process.env.SHARED || '../../web/www/shared');
const WWW = path.resolve(process.env.WWW || '../www');
const tmp = fs.mkdtempSync(path.join(os.tmpdir(), 'khoj-beta-'));
const results = [];
let failures = 0;
const ok = (cond, what) => { results.push(`${cond ? 'ok  ' : 'FAIL'} ${what}`); if (!cond) failures++; };

// Personal data planted in the sample journal, the fixtures and what the "student" types. None may leave the computer.
const PLANTED = ['Sharma', 'HomeNet', 'a4:2b:b0', 'dashboard.myschool', '192.0.2.44', 'kp-asha', 'rahul', 'Secret#2026',
  'Riya', 'RIYA', '3f2504e0', '2001:db8', 'priya', 'eyJhbGci', '98765', '43210', '91234', '2345 6789', 'ABCDE1234F',
  '192.168.1.1', 'my+secret', 'videos.example', 'hunter22', 'Asha', 'dev-7f3a9c', 'Meera', '4821'];

// ---------- stand-in khoj-policyd ----------
const policyd = {
  state: {
    onboarded: true, mode: 'home', language: 'en', linked: false, dashboard_url: null, server_name: null,
    device_id: 'dev-7f3a9c', device_name: "Asha's laptop", now_allowed: true, next_change: null,
    policy: { version: 1, exam_mode: false, update_channel: 'stable', allowed_apps: ['khoj-browser'], run_hours: [] },
  },
  writes: [],
};
const PIN = '4826';
const readBody = req => new Promise(r => { let b = ''; req.on('data', c => { b += c; }); req.on('end', () => r(b)); });
const send = (res, status, obj) => { res.writeHead(status, { 'Content-Type': 'application/json' }); res.end(obj === undefined ? '' : JSON.stringify(obj)); };
const policydSrv = http.createServer(async (req, res) => {
  const body = req.method === 'GET' ? {} : JSON.parse((await readBody(req)) || '{}');
  if (req.method === 'GET' && req.url === '/v1/state') return send(res, 200, policyd.state);
  const pinOK = () => {
    if (body.guardian_pin === PIN) return true;
    send(res, 403, { error: 'pin_wrong', attempts_left: 4 });
    return false;
  };
  if (req.url === '/v1/pin/check') return pinOK() && send(res, 204);
  if (req.url === '/v1/update' && req.method === 'PUT') {
    if (!pinOK()) return;
    policyd.writes.push(body);
    policyd.state.policy.update_channel = body.channel;
    return send(res, 200, policyd.state);
  }
  send(res, 404, { error: 'not_found' });
});

// ---------- stand-in khoj-web (Wi-Fi names) and khoj-profiles (profile names): what the computer knows ----------
// The scrubber hides every name the computer knows, wherever it appears, even in what a person types. A name it does
// not know (a classmate's) can only be left out by the person: the words step says so.
const webSrv = http.createServer((req, res) => {
  if (req.url === '/api/system/wifi') return send(res, 200, { enabled: true, networks: [{ ssid: 'Sharma Family 5G', signal: 70 }, { ssid: 'HomeNet-24', signal: 40 }] });
  send(res, 404, { error: 'not_found' });
});
const profilesSrv = http.createServer((req, res) => {
  if (req.url === '/v1/profiles') return send(res, 200, { profiles: [{ id: 'kp-asha', name: 'Asha' }, { id: 'kp-meera', name: 'Meera' }] });
  send(res, 404, { error: 'not_found' });
});

// ---------- stand-in GitHub ----------
const gh = { issues: [], files: {}, labels: new Set() };
const ghSrv = http.createServer(async (req, res) => {
  const raw = await readBody(req);
  const body = raw ? JSON.parse(raw) : {};
  if (req.headers.authorization !== 'Bearer github_pat_test') return send(res, 401, { message: 'Bad credentials' });
  const p = req.url;
  if (req.method === 'GET' && p === '/repos/khoj/feedback') return send(res, 200, { private: true, html_url: 'https://github.example/khoj/feedback', default_branch: 'main' });
  if (req.method === 'POST' && p === '/repos/khoj/feedback/labels') { gh.labels.add(body.name); return send(res, 201, {}); }
  if (req.method === 'POST' && p === '/repos/khoj/feedback/issues') { gh.issues.push(body); return send(res, 201, { number: 200 + gh.issues.length }); }
  if (req.method === 'GET' && p === '/repos/khoj/feedback/git/ref/heads/main') return send(res, 200, { object: { sha: 'abc' } });
  if (req.method === 'GET' && p.startsWith('/repos/khoj/feedback/git/ref/heads/')) return send(res, 404, {});
  if (req.method === 'POST' && p === '/repos/khoj/feedback/git/refs') return send(res, 201, {});
  if (req.method === 'PUT' && p.startsWith('/repos/khoj/feedback/contents/')) { gh.files[p] = Buffer.from(body.content, 'base64'); return send(res, 201, {}); }
  send(res, 404, {});
});

const listen = (srv, port) => new Promise(r => srv.listen(port, '127.0.0.1', r));
const procs = [];
function start(cmd, args, env) {
  const p = spawn(cmd, args, { env: { ...process.env, ...env }, stdio: ['ignore', 'pipe', 'pipe'] });
  const log = fs.createWriteStream(path.join(OUT, path.basename(cmd) + '.log'));
  p.stdout.pipe(log); p.stderr.pipe(log);
  procs.push(p);
  return p;
}
async function waitFor(url) {
  for (let i = 0; i < 60; i++) {
    try { const r = await fetch(url); if (r.ok) return; } catch {}
    await new Promise(r => setTimeout(r, 250));
  }
  throw new Error('not up: ' + url);
}

async function main() {
  await listen(policydSrv, 18731);
  await listen(ghSrv, 18900);
  await listen(webSrv, 18730);
  await listen(profilesSrv, 18740);
  fs.writeFileSync(path.join(tmp, 'token'), 'github_pat_test\n');
  start(RECEIVER, ['-addr', '127.0.0.1:18080', '-repo', 'khoj/feedback', '-github-api', 'http://127.0.0.1:18900',
    '-token-file', path.join(tmp, 'token'), '-state', path.join(tmp, 'receiver'), '-min-reports', '1']);
  await waitFor('http://127.0.0.1:18080/healthz');

  const checkedAt = new Date(Date.now() - 20 * 60000).toISOString();
  fs.writeFileSync(path.join(tmp, 'status.json'), JSON.stringify({ state: 'idle', message: null, updated_at: checkedAt,
    booted: '3b5f1e0c9a8d7c6b5a4f3e2d1c0b9a8f7e6d5c4b3a2f1e0d9c8b7a6f5e4d3c2b1', booted_version: '2026.12.24.3',
    staged: null, staged_version: null, source: null, reboot_approved: false, channel: 'stable', checked_at: checkedAt,
    check_result: 'up_to_date' }));
  fs.writeFileSync(path.join(tmp, 'machine-id'), '4f1c2d3e4a5b6c7d8e9f0a1b2c3d4e5f\n');
  fs.writeFileSync(path.join(tmp, 'beta.conf'), 'FEEDBACK_URL=http://127.0.0.1:18080\n');
  const started = path.join(tmp, 'started');
  start(BETA, ['-addr', '127.0.0.1:8756', '-root', WWW, '-shared', SHARED, '-policyd', 'http://127.0.0.1:18731',
    '-web', 'http://127.0.0.1:18730', '-profiles', 'http://127.0.0.1:18740', '-update-status', path.join(tmp, 'status.json'),
    '-boot-log', path.join(tmp, 'boot-log'), '-hwreport', path.join(tmp, 'none.json'), '-state', path.join(tmp, 'state'),
    '-machine-id', path.join(tmp, 'machine-id'), '-conf', path.join(tmp, 'beta.conf'), '-no-health-loop'],
    { PATH: path.join(HERE, 'fixtures/bin') + ':' + process.env.PATH, KHOJ_TEST_STARTED: started });
  await waitFor('http://127.0.0.1:8756/healthz');

  const browser = await chromium.launch();
  const consoleErrors = [];
  async function newPage({ lang = 'en', theme = 'light', width = 1280, height = 860, noPicker = false } = {}) {
    const ctx = await browser.newContext({ viewport: { width, height }, acceptDownloads: true, colorScheme: theme,
      deviceScaleFactor: 1 });
    await ctx.addInitScript(([l, th, np]) => {
      localStorage.setItem('khoj.lang', l);
      localStorage.setItem('khoj.theme', th);
      if (np) delete window.showSaveFilePicker;
    }, [lang, theme, noPicker]);
    const page = await ctx.newPage();
    page.on('console', m => { if (m.type() === 'error') consoleErrors.push(`${m.text()}`); });
    page.on('pageerror', e => consoleErrors.push(String(e)));
    return page;
  }
  const shot = (page, name, full = true) => page.screenshot({ path: path.join(OUT, name + '.png'), fullPage: full });

  // A "screen picture" for step 3: a screenshot of a page with a name on it, to be covered.
  const pic = await newPage();
  await pic.setContent(`<body style="margin:0;font:28px sans-serif;background:#EDF1F7"><div style="padding:40px">
    <h1>Books: Science, Class 7</h1><p>Page 45 does not open.</p><p style="background:#fff;padding:12px">Logged in as Meera</p></div></body>`);
  const picture = await pic.screenshot();
  await pic.context().close();

  // ---------- 1. The whole flow, English, light: send ----------
  for (const [lang, theme] of [['en', 'light'], ['hi', 'dark']]) {
    const tag = `${lang}-${theme}`;
    const page = await newPage({ lang, theme });
    await page.goto('http://127.0.0.1:8756/feedback/');
    await page.waitForSelector('.b-tile');
    await shot(page, `feedback-1-what-${tag}`);
    await page.click('[data-role="student"]');
    await page.click('[data-cat="books"]');
    await page.waitForSelector('#words');
    await page.fill('#words', lang === 'en'
      ? 'Science class 7 book, page 45 does not open. It says loading for ever. My sister Meera can call 98765 43210, my pin is 4821.'
      : 'विज्ञान कक्षा 7 की किताब का पेज 45 नहीं खुलता। Meera का फ़ोन 98765 43210 है, मेरा पिन 4821 है।');
    await page.click('[data-often="always"]');
    await shot(page, `feedback-2-words-${tag}`);
    await page.click('#next');
    await page.waitForSelector('#pick', { state: 'attached' });
    await shot(page, `feedback-3-picture-empty-${tag}`);
    await page.setInputFiles('#pick', { name: 'screen.png', mimeType: 'image/png', buffer: picture });
    await page.waitForSelector('#wrap canvas');
    ok(await page.isDisabled('#next'), `${tag}: Next waits for the picture consent`);
    ok(await page.locator('.b-banner--warn').isVisible(), `${tag}: the picture step warns about names, faces and messages`);
    await page.click('#cover');
    const box = await page.locator('#wrap canvas').boundingBox();
    // Cover the "Logged in as Meera" line (lower part of the picture).
    await page.mouse.move(box.x + box.width * 0.02, box.y + box.height * 0.27);
    await page.mouse.down();
    await page.mouse.move(box.x + box.width * 0.6, box.y + box.height * 0.36, { steps: 6 });
    await page.mouse.up();
    await page.check('#consent');
    await shot(page, `feedback-3-picture-covered-${tag}`);
    await page.click('#next');
    await page.waitForSelector('.b-slip', { timeout: 30000 });
    ok(await page.locator('.b-sum').isVisible() && (await page.locator('#details').getAttribute('open')) === null,
      `${tag}: the check step shows a short summary, with the details closed`);
    ok((await page.locator('.b-sum').innerText()).includes('2026.12.24.3'), `${tag}: the summary names the version`);
    await shot(page, `feedback-4a-summary-${tag}`, false);
    await page.click('#details > summary');
    await page.click('#details details.b-more:has(pre) > summary');
    await shot(page, `feedback-4-check-${tag}`);
    const shown = await page.locator('.b-slip').innerText();
    const raw = await page.locator('pre.b-raw').innerText();
    for (const p of PLANTED) ok(!shown.includes(p) && !raw.includes(p), `${tag}: "${p}" is not in the report shown`);
    ok(shown.includes('2026.12.24.3') && raw.includes('"category": "books"'), `${tag}: the report shows the version and category`);
    ok((await page.locator('.b-hide').count()) >= 2, `${tag}: hidden words are marked`);
    ok((await page.locator('#view').innerText()).includes('GitHub'), `${tag}: the check step says reports are kept on GitHub`);
    // Words and a picture: a parent or teacher says yes with the PIN, at the moment of sending (compliance B1).
    ok(await page.locator('.b-consent-box').isVisible(), `${tag}: the check step asks a parent or teacher`);
    const before = gh.issues.length;
    await page.click('#send');
    await page.waitForSelector('#consent-err:not([hidden])');
    ok(gh.issues.length === before, `${tag}: nothing sent without the PIN`);
    await page.fill('#consent-pin', '1111');
    await page.click('#send');
    await page.waitForFunction(() => /4/.test(document.querySelector('#consent-err')?.textContent || ''));
    ok(gh.issues.length === before, `${tag}: nothing sent with a wrong PIN`);
    await page.locator('.b-consent-box').scrollIntoViewIfNeeded();
    await shot(page, `feedback-4b-consent-wrong-pin-${tag}`, false);
    await page.fill('#consent-pin', PIN);
    await page.click('#send');
    await page.waitForSelector('.b-done', { timeout: 30000 });
    await shot(page, `feedback-5-sent-${tag}`);
    ok((await page.locator('.b-ref').innerText()).trim().length >= 3, `${tag}: a report number is shown`);
    await page.context().close();
  }
  ok(gh.issues.length === 2, `two issues filed (got ${gh.issues.length})`);
  for (const is of gh.issues.slice(0, 2)) {
    const text = JSON.stringify(is);
    for (const p of PLANTED) ok(!text.includes(p), `issue "${is.title.slice(0, 40)}": no "${p}"`);
    for (const l of ['feedback', 'area:books', 'channel:stable', 'from:student', 'has-screenshot']) ok(is.labels.includes(l), `issue has label ${l}`);
  }
  ok(Object.keys(gh.files).length === 2, 'two screenshots committed to the private repo');
  fs.writeFileSync(path.join(OUT, 'issues.json'), JSON.stringify(gh.issues, null, 2));
  fs.writeFileSync(path.join(OUT, 'issue-1.md'), gh.issues[0]?.body || '');
  for (const [p, b] of Object.entries(gh.files)) fs.writeFileSync(path.join(OUT, 'committed-' + path.basename(p)), b);

  // ---------- 1b. Without the PIN: only what it is about and the system report ----------
  {
    const page = await newPage();
    await page.goto('http://127.0.0.1:8756/feedback/');
    await page.click('[data-role="student"]');
    await page.click('[data-cat="sound"]');
    await page.fill('#words', 'No sound in the books since yesterday, Meera says the same.');
    await page.click('#next');
    await page.click('#next');
    await page.waitForSelector('#basics', { timeout: 30000 });
    await page.click('#basics');
    await page.waitForSelector('#basics-back');
    ok((await page.locator('.b-consent-box').count()) === 0, 'category only: no PIN asked');
    await shot(page, 'feedback-4c-category-only-en-light');
    const before = gh.issues.length;
    await page.click('#send');
    await page.waitForSelector('.b-done', { timeout: 30000 });
    const is = gh.issues.at(-1);
    ok(gh.issues.length === before + 1 && is.labels.includes('area:sound') && !JSON.stringify(is).includes('No sound in the books'),
      'category only: sent without the PIN, and without the words');
    await page.context().close();
  }

  // ---------- 2. Offline: save to a USB stick, a volunteer uploads it, then the app sends it again ----------
  {
    const page = await newPage({ noPicker: true });
    await page.goto('http://127.0.0.1:8756/feedback/');
    await page.click('[data-role="teacher"]');
    await page.click('[data-cat="wifi"]');
    await page.fill('#words', 'Wi-Fi Sharma Family 5G drops every 10 minutes in the lab.');
    await page.click('#next');
    await page.click('#next');
    await page.waitForSelector('#save', { timeout: 30000 });
    await page.fill('#consent-pin', PIN); // the teacher's words leave the computer on the stick: the same yes
    const [dl] = await Promise.all([page.waitForEvent('download'), page.click('#save')]);
    const saved = path.join(OUT, dl.suggestedFilename());
    await dl.saveAs(saved);
    await page.waitForSelector('.b-done');
    await shot(page, 'feedback-6-saved-usb-en-light');
    const file = JSON.parse(fs.readFileSync(saved, 'utf8'));
    ok(/^khoj-feedback-\d{4}-\d{2}-\d{2}-[0-9a-f]{8}\.json$/.test(dl.suggestedFilename()), 'saved file name');
    ok(file.kind === 'khoj-feedback-file' && file.payload.category === 'wifi' && !JSON.stringify(file).includes('Sharma'), 'saved file is scrubbed');

    const vol = await newPage();
    await vol.goto('http://127.0.0.1:18080/upload');
    await shot(vol, 'receiver-upload-page');
    await vol.setInputFiles('input[type=file]', saved);
    await vol.click('button[type=submit]');
    await vol.waitForSelector('li');
    await shot(vol, 'receiver-upload-done');
    ok((await vol.locator('li').innerText()).includes('Sent: report'), 'volunteer upload filed the report');
    ok(gh.issues.at(-1)?.labels.includes('via:usb'), 'uploaded report is labelled via:usb');
    await vol.context().close();

    await page.click('#again');
    await page.click('#open-saved');
    await page.setInputFiles('#pick-file', saved);
    await page.waitForSelector('.b-slip');
    await shot(page, 'feedback-7-saved-report-check-en-light');
    await page.fill('#consent-pin', PIN);
    await page.click('#send');
    await page.waitForSelector('.b-done');
    ok((await page.locator('.b-done').innerText()).includes('already sent'), 'the same file sent from the app counts once');
    ok((await page.locator('.b-done .b-ref').count()) === 0 && (await page.locator('.b-done .b-note').count()) === 0,
      'a duplicate shows only "already sent, thank you"');
    await shot(page, 'feedback-8-saved-report-duplicate-en-light');
    await page.context().close();
  }

  // ---------- 3. Software updates ----------
  for (const [lang, theme] of [['en', 'light'], ['hi', 'dark']]) {
    const tag = `${lang}-${theme}`;
    policyd.state.policy.update_channel = 'stable';
    const page = await newPage({ lang, theme });
    await page.goto('http://127.0.0.1:8756/updates/');
    await page.waitForSelector('.u-version');
    await shot(page, `updates-1-${tag}`);
    ok((await page.locator('.u-version').innerText()).includes('2026.12.24.3'), `${tag}: version shown`);
    if (lang === 'en') ok((await page.locator('.u-stop[data-ch="stable"] .u-stop-name').innerText()).includes('Stable (recommended)') &&
      (await page.locator('.u-stop[data-ch="canary"] .u-stop-name').innerText()).includes('may break'), 'channels are named in plain words');
    if (lang === 'en') {
      await page.click('#check');
      await page.waitForTimeout(400);
      ok(fs.existsSync(started) && fs.readFileSync(started, 'utf8').includes('khoj-update.service'), 'Check for updates starts khoj-update.service');
      await page.click('.u-stop[data-ch="beta"]');
      await page.fill('#pin', '1111');
      await page.click('#go');
      await page.waitForSelector('#pin-err:not([hidden])');
      ok((await page.locator('#pin-err').innerText()).includes('4'), 'wrong PIN says how many tries are left');
      await shot(page, `updates-2-wrong-pin-${tag}`);
      await page.fill('#pin', PIN);
      await page.click('#go');
      await page.waitForSelector('.u-stop[data-ch="beta"].is-current');
      ok(policyd.state.policy.update_channel === 'beta', 'switched to beta with the PIN');
    }
    await page.click('.u-stop[data-ch="canary"]');
    await page.waitForSelector('.u-warn');
    ok(await page.isDisabled('#go'), `${tag}: canary needs the warning ticked`);
    await shot(page, `updates-3-canary-warning-${tag}`);
    await page.check('#risk');
    await page.fill('#pin', PIN);
    await page.click('#go');
    await page.waitForSelector('.u-stop[data-ch="canary"].is-current');
    ok(policyd.state.policy.update_channel === 'canary', `${tag}: switched to canary`);
    ok(policyd.writes.at(-1)?.channel === 'canary', `${tag}: canary sent to policyd`);
    await page.click('#h-toggle');
    await page.fill('.k-dialog input[name=pin]', PIN);
    await page.click('.k-dialog button[value=ok]');
    await page.waitForSelector('.u-pill.is-on');
    await page.click('#health details > summary');
    await shot(page, `updates-4-canary-health-on-${tag}`);
    const example = await page.locator('#health pre').innerText();
    ok(!/device|machine|Asha|dev-7f3a9c/.test(example) && example.includes('"khoj-tutor": 1'), `${tag}: health example has counts only`);
    await page.click('#h-toggle'); // turn it off again for the next run
    await page.fill('.k-dialog input[name=pin]', PIN);
    await page.click('.k-dialog button[value=ok]');
    await page.waitForSelector('.u-pill:not(.is-on)');
    await page.context().close();
  }
  // School and linked computers.
  {
    policyd.state.mode = 'school';
    let page = await newPage();
    await page.goto('http://127.0.0.1:8756/updates/');
    await page.click('.u-stop[data-ch="beta"]');
    ok((await page.locator('#switch').innerText()).includes('Parent or teacher PIN'), 'school: asks for the parent or teacher PIN');
    await shot(page, 'updates-5-school-en-light');
    await page.context().close();
    policyd.state.linked = true; policyd.state.server_name = 'Green Valley School';
    page = await newPage();
    await page.goto('http://127.0.0.1:8756/updates/');
    await page.waitForSelector('.u-version');
    ok(await page.isDisabled('.u-stop[data-ch="beta"]'), 'linked: the channel is changed on the dashboard');
    await shot(page, 'updates-6-linked-en-light');
    await page.context().close();
    policyd.state.mode = 'home'; policyd.state.linked = false; policyd.state.server_name = null;
  }
  // Phone-sized window and exam mode.
  {
    const page = await newPage({ width: 390, height: 844 });
    await page.goto('http://127.0.0.1:8756/feedback/');
    await page.waitForSelector('.b-tile');
    await shot(page, 'feedback-narrow-en-light');
    await page.goto('http://127.0.0.1:8756/updates/');
    await page.waitForSelector('.u-version');
    await shot(page, 'updates-narrow-en-light');
    policyd.state.policy.exam_mode = true;
    await page.goto('http://127.0.0.1:8756/feedback/');
    await page.waitForSelector('.b-banner');
    await shot(page, 'feedback-exam-mode-en-light');
    policyd.state.policy.exam_mode = false;
    await page.context().close();
  }
  // Desktop session: no system bar of its own.
  {
    const page = await newPage();
    await page.goto('http://127.0.0.1:8756/feedback/?khoj-session=desktop');
    await page.waitForSelector('.b-tile');
    ok((await page.locator('.k-bar').count()) === 0, 'desktop session: no page system bar');
    await page.context().close();
  }

  // ---------- 4. Health counts reach the receiver, and the release gate reads them ----------
  {
    const day = new Date(Date.now() - 86400000).toISOString().slice(0, 10);
    const post = h => fetch('http://127.0.0.1:18080/v1/health', { method: 'POST', headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ schema: 1, kind: 'khoj-health', day, channel: 'beta', boots: 4, boots_good: 4, crashes: {}, ...h }) });
    // 30 computers tried 2026.12.3-beta: one rolled back. 25 tried 2026.12.4-beta: five rolled back.
    for (let i = 0; i < 30; i++) await post({ version: '2026.12.3-beta', trials: { '2026.12.3-beta': 1 }, rollbacks: i ? {} : { '2026.12.3-beta': 1 } });
    for (let i = 0; i < 25; i++) await post({ version: '2026.12.4-beta', trials: { '2026.12.4-beta': 1 }, rollbacks: i < 5 ? { '2026.12.4-beta': 1 } : {}, crashes: { 'khoj-tutor': 1 } });
    const gate = (version, extra = []) => new Promise(r => {
      const p = spawn('python3', [path.join(HERE, '../release-gate.py'), '--url', 'http://127.0.0.1:18080', '--channel', 'beta',
        '--version', version, '--max-rollback-pct', '5', ...extra], { stdio: ['ignore', 'pipe', 'inherit'] });
      let out = ''; p.stdout.on('data', d => { out += d; });
      p.on('close', code => r({ code, out }));
    });
    const g1 = await gate('2026.12.3-beta');
    const g2 = await gate('2026.12.4-beta');
    const g3 = await gate('2026.12.3-beta', ['--min-trials', '100']);
    fs.writeFileSync(path.join(OUT, 'release-gate.md'), [g1.out, g2.out, g3.out].join('\n---\n'));
    ok(g1.code === 0, `release gate passes 1 rollback in 30 (exit ${g1.code})`);
    ok(g2.code === 1, `release gate stops 5 rollbacks in 25 (exit ${g2.code})`);
    ok(g3.code === 2, `release gate waits for enough first boots (exit ${g3.code})`);
    const sum = await (await fetch('http://127.0.0.1:18080/v1/health/summary?channel=beta')).json();
    fs.writeFileSync(path.join(OUT, 'health-summary.json'), JSON.stringify(sum, null, 2));
    ok(!JSON.stringify(sum).match(/127\.0\.0\.1|device|machine/), 'the summary holds totals only');
  }

  // ---------- Take a picture of the screen (the share picker is stood in for: one frame of a drawn screen) ----------
  {
    const page = await newPage();
    await page.addInitScript(() => {
      navigator.mediaDevices.getDisplayMedia = async () => {
        const c = document.createElement('canvas'); c.width = 800; c.height = 500;
        const g = c.getContext('2d'); g.fillStyle = '#EDF1F7'; g.fillRect(0, 0, 800, 500);
        g.fillStyle = '#141820'; g.font = '32px sans-serif'; g.fillText('Books: page 45 does not open', 40, 80);
        const stream = c.captureStream(10);
        const tick = () => { g.fillRect(799, 499, 1, 1); if (stream.active) requestAnimationFrame(tick); }; tick();
        window.__shareStream = stream;
        return stream;
      };
    });
    await page.goto('http://127.0.0.1:8756/feedback/');
    await page.click('[data-cat="books"]');
    await page.click('#next');
    await page.waitForSelector('#take');
    await shot(page, 'feedback-3-picture-take-en-light');
    await page.click('#take');
    await page.waitForSelector('#wrap canvas', { timeout: 10000 });
    ok(await page.locator('#wrap canvas').isVisible(), 'Take a picture of the screen gives a picture to check and cover');
    ok(await page.evaluate(() => window.__shareStream.getTracks().every(tr => tr.readyState === 'ended')),
      'screen sharing stops after the one picture');
    // Two messages in a row: only the newest shows.
    await page.click('#remove');
    await page.setInputFiles('#pick', { name: 'bad.png', mimeType: 'image/png', buffer: Buffer.from('not a picture') });
    await page.setInputFiles('#pick', { name: 'bad2.png', mimeType: 'image/png', buffer: Buffer.from('still not') });
    await page.waitForTimeout(400);
    ok((await page.locator('.k-toast:visible').count()) === 1, 'messages do not stack up');
    await page.context().close();
  }
  // Where sharing fails (the kiosk has no portal), the button goes away and Choose a picture stays.
  {
    const page = await newPage();
    await page.addInitScript(() => {
      navigator.mediaDevices.getDisplayMedia = async () => { throw new DOMException('no portal', 'NotReadableError'); };
    });
    await page.goto('http://127.0.0.1:8756/feedback/');
    await page.click('[data-cat="books"]');
    await page.click('#next');
    await page.click('#take');
    await page.waitForSelector('#take', { state: 'detached' });
    ok((await page.locator('#pick').count()) === 1, 'no screen sharing: the button is hidden and Choose a picture stays');
    await page.context().close();
  }

  // ---------- Catalogs: the screens read beta/www/i18n/<code>.json, with the fallback chain ----------
  {
    for (const [lang, text] of [['mr', 'हे कशाबद्दल आहे?'], ['gu', 'આ શેના વિશે છે?']]) {
      const page = await newPage({ lang });
      await page.goto('http://127.0.0.1:8756/feedback/');
      await page.waitForSelector('#view h2');
      ok((await page.locator('#view').innerText()).includes(text), `feedback screen shows its ${lang} catalog`);
      if (lang === 'mr') await shot(page, 'feedback-mr');
      // The title in this language if a translator has added it, else Hindi (mr and gu fall back to hi).
      const cat = l => JSON.parse(fs.readFileSync(path.join(WWW, 'i18n', l + '.json'), 'utf8'));
      const want = cat(lang)['up.title'] || cat('hi')['up.title'];
      await page.goto('http://127.0.0.1:8756/updates/');
      await page.waitForFunction(w => document.querySelector('h1')?.textContent.includes(w), want, { timeout: 10000 })
        .catch(() => {});
      ok((await page.locator('h1').innerText()).includes(want),
        `updates screen in ${lang} shows its catalog, falling back to Hindi`);
      await page.context().close();
    }
  }

  const csp = consoleErrors.filter(e => /Content Security Policy|Refused to/i.test(e));
  ok(csp.length === 0, `no CSP violations (${csp.join(' | ').slice(0, 300)})`);
  fs.writeFileSync(path.join(OUT, 'console-errors.txt'), consoleErrors.join('\n'));
  await browser.close();
}

try {
  await main();
} catch (e) {
  failures++;
  results.push('FAIL ' + (e.stack || e));
} finally {
  for (const p of procs) p.kill();
  policydSrv.close(); ghSrv.close(); webSrv.close(); profilesSrv.close();
  fs.writeFileSync(path.join(OUT, 'results.txt'), results.join('\n') + '\n');
  console.log(results.join('\n'));
  console.log(failures ? `\n${failures} failure(s)` : '\nall passed');
  process.exit(failures ? 1 : 0);
}
