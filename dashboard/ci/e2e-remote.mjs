// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// End to end: the dashboard (demo server) and a simulated Khoj OS computer
// (the real khoj-policyd, -dry-run on a scratch root). The guardian links
// the computer by its QR link, then presses Lock now (with the 1-minute
// warning, then without), Unlock, Pause and Resume internet and Add 15
// minutes from the computer's card, each through its confirm sheet, then
// sets a new PIN the computer asked for (forgotten PIN); each
// must reach the computer within 5 seconds, and the receipt must say what
// the computer did. Screenshots go to out-dir.
//
//   node ci/e2e-remote.mjs demo.json policyd.sock out-dir

import { createRequire } from 'node:module';
import { mkdirSync, readFileSync } from 'node:fs';
import http from 'node:http';
import path from 'node:path';

const require = createRequire(import.meta.url);
const { chromium } = require('playwright');

const [demoFile, socket, outDir] = process.argv.slice(2);
const demo = JSON.parse(readFileSync(demoFile, 'utf8'));
const base = new URL(demo.login_url).origin;
const email = process.env.KHOJ_DEMO_EMAIL;
const password = process.env.KHOJ_DEMO_PASSWORD;
const LIMIT_MS = 5000;
mkdirSync(outDir, { recursive: true });

// policyd's admin socket (root-only on a real computer; here the job's user).
function policyd(method, p, body) {
  return new Promise((resolve, reject) => {
    const data = body === undefined ? undefined : JSON.stringify(body);
    const req = http.request({ socketPath: socket, path: p, method, headers: data ? { 'Content-Type': 'application/json' } : {} }, (res) => {
      let s = '';
      res.on('data', (c) => { s += c; });
      res.on('end', () => {
        let j = null;
        try { j = JSON.parse(s); } catch { /* 204 */ }
        if (res.statusCode >= 300) reject(new Error(`${method} ${p}: ${res.statusCode} ${s}`));
        else resolve(j);
      });
    });
    req.on('error', reject);
    if (data) req.write(data);
    req.end();
  });
}

async function waitState(what, ok, limit = LIMIT_MS) {
  const t0 = Date.now();
  for (;;) {
    const st = await policyd('GET', '/v1/state');
    if (ok(st)) return Date.now() - t0;
    if (Date.now() - t0 > limit) throw new Error(`${what}: not within ${limit} ms; state ${JSON.stringify({ locked: st.locked, internet_paused: st.internet_paused, blocked_reason: st.blocked_reason, linked: st.linked })}`);
    await new Promise((r) => setTimeout(r, 100));
  }
}

const timings = [];
const browser = await chromium.launch();
const context = await browser.newContext({ viewport: { width: 1366, height: 900 }, locale: 'en-IN' });
const page = await context.newPage();
const problems = [];
page.on('pageerror', (e) => problems.push(`page error: ${e.message}`));
page.on('console', (m) => { if (m.type() === 'error') problems.push(`console: ${m.text()}`); });
const shot = (name) => page.locator('main').screenshot({ path: path.join(outDir, `${name}.png`) });

try {
  // The computer: onboarding, then the QR link flow.
  await policyd('POST', '/v1/onboarding', { mode: 'home', language: 'en', device_name: 'E2E PC', guardian_pin: '2468' });
  const link = await policyd('POST', '/v1/link/start', { dashboard_url: base });
  console.log('link page on', new URL(link.qr_payload).origin);

  // The guardian: sign in on the link page and approve.
  await page.goto(link.qr_payload);
  await page.fill('#email', email);
  await page.fill('#password', password);
  await Promise.all([page.waitForURL(/\/link\?c=/), page.click('form[action="/link/signin"] button[type=submit]')]);
  await page.fill('#nickname', 'E2E PC');
  await page.check('#consent');
  await Promise.all([page.waitForURL(/\/link\?c=/), page.click('button[name=decision][value=approve]')]);
  timings.push(['linked', await waitState('link', (s) => s.linked, 15000)]);

  // The computer page: on Home, the E2E PC's card (its Today link) or its row.
  await page.goto(demo.list_url);
  await Promise.all([page.waitForURL(/\/computers\/[0-9a-f-]{36}$/), page.locator('section.child:has(h2:text-is("E2E PC")) a.child-open, a.kid:has-text("E2E PC")').first().click()]);
  const computer = page.url();
  // Online: the computer's command poll has been seen.
  for (let i = 0; i < 50; i++) {
    if (await page.locator('.child .live.on').count()) break;
    await new Promise((r) => setTimeout(r, 200));
    await page.reload();
  }
  await shot('controls-1-online');

  // Each action: the card's tile opens a confirm sheet; its button sends
  // the command and lands on the receipt, which reloads itself until the
  // computer answers ("Locked.", "Internet paused.", ...).
  const open = async (tile, name) => {
    await page.goto(computer);
    await Promise.all([page.waitForURL(/\/do\//), page.click(`.child a.act.${tile}`)]);
    if (name) await shot(name);
  };
  const press = async (button, what, ok, says, name) => {
    const t0 = Date.now();
    await Promise.all([page.waitForURL(/\/sent\//), page.click(`.sheet ${button}`)]);
    await waitState(what, ok);
    timings.push([what, Date.now() - t0]);
    await page.waitForFunction((want) => (document.querySelector('#rc-h')?.textContent || '').includes(want), says, { timeout: 10000 })
      .catch(async () => problems.push(`${what}: the receipt said ${JSON.stringify(await page.textContent('#rc-h'))}, not ${JSON.stringify(says)}`));
    await shot(name);
  };

  // Lock now asks first: lock in 1 minute (warns the child) or at once.
  await open('lock', 'controls-2-lock-confirm');
  await press('button[name=warning_seconds][value="60"]', 'lock with warning',
    (s) => !s.locked && s.lock_in_seconds > 50 && s.lock_at, 'Locks in 1 minute. Your child was asked to save their work.', 'controls-3-lock-warned');
  // The child's screen counts down; the computer locks when it ends.
  const warned = Date.now();
  await waitState('warned lock takes effect', (s) => s.locked && s.blocked_reason === 'locked' && s.lock_at === null, 75000);
  const after = Date.now() - warned;
  console.log(`warned lock took effect after ${after} ms`);
  if (after < 50000) problems.push(`the warned lock took effect after only ${after} ms`);
  // The computer tells the dashboard at once (it cuts its waiting poll short).
  const seen = Date.now();
  await page.goto(computer);
  for (;;) {
    if (await page.locator('.child a.act.unlock').isVisible()) break;
    if (Date.now() - seen > LIMIT_MS) { problems.push('the dashboard did not show the warned lock within 5 s'); break; }
    await page.waitForTimeout(250);
    await page.reload();
  }
  timings.push(['dashboard shows the warned lock', Date.now() - seen]);
  await shot('controls-4-locked-reloaded');
  await open('unlock');
  await press('button[type=submit]', 'unlock', (s) => !s.locked && s.blocked_reason !== 'locked', 'Unlocked.', 'controls-5-unlocked');
  await open('lock');
  await press('button[name=warning_seconds][value="0"]', 'lock without warning',
    (s) => s.locked && s.blocked_reason === 'locked' && s.lock_at === null, 'Locked.', 'controls-6-locked-now');
  await open('unlock');
  await press('button[type=submit]', 'unlock again', (s) => !s.locked, 'Unlocked.', 'controls-7-unlocked');
  await open('net');
  await press('button[type=submit]', 'pause internet', (s) => s.internet_paused, 'Internet paused.', 'controls-8-paused');
  await open('resume');
  await press('button[type=submit]', 'resume internet', (s) => !s.internet_paused, 'Internet back on.', 'controls-9-resumed');
  const before = await policyd('GET', '/v1/state');
  // Extra time shows as the next change moving to at least 15 minutes from now.
  await open('time');
  await page.check('.sheet input[name=minutes][value="15"]');
  await press('button[type=submit]', 'add 15 minutes',
    (s) => s.next_change && Date.parse(s.next_change) - Date.now() > 14 * 60000 && s.next_change !== before.next_change,
    '15 minutes added.', 'controls-10-added');
  await page.goto(computer);
  await page.screenshot({ path: path.join(outDir, 'computer-page.png'), fullPage: true });

  // Forgotten PIN: the computer asks (POST /v1/pin/reset-request), the
  // page says so within 5 seconds, the parent types a new PIN twice (hashed
  // in the browser), confirms, and the receipt waits for policyd's "done".
  await policyd('POST', '/v1/pin/reset-request', {});
  const askedAt = Date.now();
  for (;;) {
    await page.goto(computer);
    if (await page.locator('#sec-pin a[href$="/pin"]').count()) break;
    if (Date.now() - askedAt > LIMIT_MS) { problems.push('the dashboard did not show the PIN request within 5 s'); break; }
    await page.waitForTimeout(250);
  }
  timings.push(['dashboard shows the PIN request', Date.now() - askedAt]);
  await Promise.all([page.waitForURL(/\/pin$/), page.click('#sec-pin a[href$="/pin"]')]);
  await page.fill('#pin-new', '4826');
  await page.fill('#pin-again', '4826');
  await shot('pin-1-form');
  await page.click('form[data-pin-form] button[type=submit]');
  await page.waitForSelector('#sec-pin-confirm', { timeout: 15000 });
  if (await page.locator('input[name="pin_hash"]').getAttribute('value').then((v) => !/^pbkdf2-sha256\$600000\$/.test(v || ''))) problems.push('the confirm step has no PIN hash');
  if ((await page.content()).includes('4826')) problems.push('the PIN itself is in the page');
  await shot('pin-2-confirm');
  const p0 = Date.now();
  await Promise.all([page.waitForURL(/\/sent\//), page.click('.sheet button[name=confirm][value=yes]')]);
  await waitState('set the new PIN', (s) => s.pin_reset && s.pin_reset.state === 'done');
  timings.push(['set the new PIN', Date.now() - p0]);
  await page.waitForFunction((want) => (document.querySelector('#rc-h')?.textContent || '').includes(want), 'The new PIN is set.', { timeout: 10000 })
    .catch(async () => problems.push(`set_pin: the receipt said ${JSON.stringify(await page.textContent('#rc-h'))}`));
  await shot('pin-3-done');
} catch (e) {
  problems.push(String(e && e.stack || e));
  await page.screenshot({ path: path.join(outDir, 'failure.png'), fullPage: true }).catch(() => {});
}
await browser.close();
for (const [what, ms] of timings) console.log(`${what}: ${ms} ms`);
const slow = timings.filter(([w, ms]) => w !== 'linked' && ms > LIMIT_MS);
for (const [w, ms] of slow) problems.push(`${w} took ${ms} ms (limit ${LIMIT_MS})`);
if (problems.length) {
  console.error(problems.join('\n'));
  process.exit(1);
}
console.log('remote controls reach the computer within', LIMIT_MS, 'ms');
