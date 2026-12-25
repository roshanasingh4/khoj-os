// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// End to end: the dashboard (demo server) and a simulated Khoj OS computer
// (the real khoj-policyd, -dry-run on a scratch root). The guardian links
// the computer by its QR link, then presses Lock now, Unlock, Pause and
// Resume internet and Add 15 minutes on the computer page; each must reach
// the computer within 5 seconds. Screenshots of the controls go to out-dir.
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
const shot = (name) => page.locator('#sec-controls').screenshot({ path: path.join(outDir, `${name}.png`) });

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

  // The computer page.
  await page.goto(demo.list_url);
  await Promise.all([page.waitForURL(/\/computers\/[0-9a-f-]{36}$/), page.getByRole('link', { name: /E2E PC/ }).first().click()]);
  // Online: the computer's command poll has been seen.
  for (let i = 0; i < 50; i++) {
    if (await page.locator('#sec-controls .dot-on').count()) break;
    await new Promise((r) => setTimeout(r, 200));
    await page.reload();
  }
  await shot('controls-1-online');

  const press = async (form, what, ok, name) => {
    const t0 = Date.now();
    await page.click(`#sec-controls ${form} button[type=submit]`);
    const ms = await waitState(what, ok);
    timings.push([what, Date.now() - t0]);
    // The page shows the acknowledgement.
    await page.waitForFunction(() => /Done|हो गया/.test(document.querySelector('#ctl-progress')?.textContent || ''), null, { timeout: 10000 })
      .catch(() => problems.push(`${what}: the page did not show the result: ${''}`));
    await shot(name);
    return ms;
  };
  await press('form:has(input[name=type][value=lock])', 'lock', (s) => s.locked && s.blocked_reason === 'locked', 'controls-2-locked');
  await page.reload();
  await shot('controls-3-locked-reloaded');
  await press('form:has(input[name=type][value=unlock])', 'unlock', (s) => !s.locked && s.blocked_reason !== 'locked', 'controls-4-unlocked');
  await page.reload();
  await press('form:has(input[name=type][value=pause_internet])', 'pause internet', (s) => s.internet_paused, 'controls-5-paused');
  await page.reload();
  await press('form:has(input[name=type][value=resume_internet])', 'resume internet', (s) => !s.internet_paused, 'controls-6-resumed');
  await page.reload();
  const before = await policyd('GET', '/v1/state');
  const t0 = Date.now();
  await page.click('#sec-controls button[name=minutes][value="15"]');
  // Extra time shows as the next change moving to at least 15 minutes from now.
  await waitState('add 15 minutes', (s) => s.next_change && Date.parse(s.next_change) - Date.now() > 14 * 60000 && s.next_change !== before.next_change);
  timings.push(['add 15 minutes', Date.now() - t0]);
  await page.waitForTimeout(1500);
  await shot('controls-7-added');
  await page.screenshot({ path: path.join(outDir, 'computer-page.png'), fullPage: true });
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
