// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Guardian notifications, end to end, against the demo server with a mock
// push service (run in CI after screenshots.mjs):
//
//   1. Sign in, open Notifications, turn them on. The browser's push
//      subscription is faked (headless Chromium has no push service) with
//      an endpoint on the mock push service below and keys made here.
//   2. The mock push service checks every message as a real one would: the
//      VAPID JWT (ES256, audience, expiry, the dashboard's public key) and
//      the aes128gcm encryption, which it decrypts with the browser's key.
//   3. A child asks for more time (the computer's request to the Requests
//      device endpoint, requests/); the push reaches the service worker
//      (Chrome DevTools Protocol, ServiceWorker.deliverPushMessage), which
//      shows the notification with "Give 30 min" and "Say no".
//   4. "Give 30 min" is pressed: the service worker's notificationclick code
//      posts the button's one-time token to Requests' quick action
//      endpoint, and the computer's request poll sees it approved for 30
//      minutes (khoj-requests then gives the time on the computer).
//   5. A usage report with a help press and time_over is pushed as a
//      safety alert and "time is over"; the
//      offline page works; the
//      manifest and icons load. Screenshots of the page in English and
//      Hindi, phone and desktop, light and dark, with the same checks as
//      screenshots.mjs (console and CSP errors, sideways scrolling, tap
//      targets).
//
//   node ci/notify.mjs demo.json out-dir

import { createRequire } from 'node:module';
import { mkdirSync, readFileSync } from 'node:fs';
import http from 'node:http';
import crypto from 'node:crypto';
import path from 'node:path';

const require = createRequire(import.meta.url);
const { chromium } = require('playwright');

const [demoFile, outDir] = process.argv.slice(2);
const demo = JSON.parse(readFileSync(demoFile, 'utf8'));
const base = new URL(demo.list_url).origin;
const email = process.env.KHOJ_DEMO_EMAIL;
const password = process.env.KHOJ_DEMO_PASSWORD;
const PUSH_PORT = Number(process.env.KHOJ_MOCK_PUSH_PORT || 9123);
mkdirSync(outDir, { recursive: true });

const problems = [];
const fail = (msg) => { problems.push(msg); console.error('FAIL ' + msg); };
const b64u = (buf) => Buffer.from(buf).toString('base64url');
const unb64u = (s) => Buffer.from(s, 'base64url');

// --- the fake browser's push keys ---
const ua = crypto.createECDH('prime256v1');
ua.generateKeys();
const uaPublic = ua.getPublicKey(); // 65 bytes, uncompressed
const authSecret = crypto.randomBytes(16);
const endpoint = `http://127.0.0.1:${PUSH_PORT}/push/guardian-phone`;

// --- the mock push service ---
let dashboardKey = null; // the VAPID public key, from /api/notify/config
const inbox = [];
const waiters = [];

function decrypt(body) {
  const salt = body.subarray(0, 16);
  const rs = body.readUInt32BE(16);
  const idlen = body[20];
  const asPub = body.subarray(21, 21 + idlen);
  const ct = body.subarray(21 + idlen);
  if (rs !== 4096) throw new Error('record size ' + rs);
  const shared = ua.computeSecret(asPub);
  const info = Buffer.concat([Buffer.from('WebPush: info\0'), uaPublic, asPub]);
  const ikm = Buffer.from(crypto.hkdfSync('sha256', shared, authSecret, info, 32));
  const cek = Buffer.from(crypto.hkdfSync('sha256', ikm, salt, Buffer.from('Content-Encoding: aes128gcm\0'), 16));
  const nonce = Buffer.from(crypto.hkdfSync('sha256', ikm, salt, Buffer.from('Content-Encoding: nonce\0'), 12));
  const d = crypto.createDecipheriv('aes-128-gcm', cek, nonce);
  d.setAuthTag(ct.subarray(ct.length - 16));
  const pt = Buffer.concat([d.update(ct.subarray(0, ct.length - 16)), d.final()]);
  if (pt[pt.length - 1] !== 2) throw new Error('no last-record delimiter');
  return pt.subarray(0, pt.length - 1).toString('utf8');
}

function checkVapid(h) {
  const m = /^vapid t=([^,]+), k=(.+)$/.exec(h || '');
  if (!m) throw new Error('Authorization is not vapid t=..., k=...');
  const [jwt, k] = [m[1], m[2]];
  if (dashboardKey && k !== dashboardKey) throw new Error('k is not the dashboard key');
  const [h64, c64, s64] = jwt.split('.');
  const header = JSON.parse(unb64u(h64));
  const claims = JSON.parse(unb64u(c64));
  if (header.alg !== 'ES256') throw new Error('alg ' + header.alg);
  if (claims.aud !== `http://127.0.0.1:${PUSH_PORT}`) throw new Error('aud ' + claims.aud);
  const now = Date.now() / 1000;
  if (!(claims.exp > now && claims.exp <= now + 24 * 3600)) throw new Error('exp out of range');
  if (!/^(mailto:|https:)/.test(claims.sub)) throw new Error('sub ' + claims.sub);
  const raw = unb64u(k);
  const key = crypto.createPublicKey({ key: { kty: 'EC', crv: 'P-256', x: b64u(raw.subarray(1, 33)), y: b64u(raw.subarray(33, 65)) }, format: 'jwk' });
  const ok = crypto.verify('sha256', Buffer.from(h64 + '.' + c64), { key, dsaEncoding: 'ieee-p1363' }, unb64u(s64));
  if (!ok) throw new Error('VAPID signature does not verify');
}

const push = http.createServer((req, res) => {
  const chunks = [];
  req.on('data', (c) => chunks.push(c));
  req.on('end', () => {
    try {
      if (req.method !== 'POST' || req.url !== '/push/guardian-phone') throw new Error(`${req.method} ${req.url}`);
      if (req.headers['content-encoding'] !== 'aes128gcm') throw new Error('Content-Encoding ' + req.headers['content-encoding']);
      if (!/^\d+$/.test(req.headers.ttl || '')) throw new Error('no TTL');
      checkVapid(req.headers.authorization);
      const text = decrypt(Buffer.concat(chunks));
      const msg = { text, json: JSON.parse(text), urgency: req.headers.urgency, ttl: Number(req.headers.ttl) };
      inbox.push(msg);
      for (const w of waiters.splice(0)) w();
      res.writeHead(201).end();
    } catch (e) {
      fail('push service: ' + e.message);
      res.writeHead(400).end();
    }
  });
});
await new Promise((r) => push.listen(PUSH_PORT, '127.0.0.1', r));

async function nextPush(pred, what, ms = 15000) {
  const end = Date.now() + ms;
  for (;;) {
    const i = inbox.findIndex((m) => pred(m.json));
    if (i >= 0) return inbox.splice(i, 1)[0];
    if (Date.now() > end) throw new Error('no push: ' + what);
    await new Promise((r) => { waiters.push(r); setTimeout(r, 500); });
  }
}

// --- tap targets and sideways scrolling, as in screenshots.mjs ---
async function check(page, label, phone) {
  if (!phone) return;
  const r = await page.evaluate(() => {
    const wide = document.documentElement.scrollWidth > window.innerWidth + 1;
    const small = [];
    for (const el of document.querySelectorAll('main a, main button, main input, main select, main summary')) {
      if (el.closest('.crumbs, .hint, p') && el.tagName === 'A') continue;
      const s = getComputedStyle(el);
      if (s.display === 'none' || s.visibility === 'hidden' || el.type === 'hidden' || el.hidden) continue;
      if (el.classList.contains('switch')) continue;
      const b = el.getBoundingClientRect();
      if (b.width === 0) continue;
      if (b.height < 44) small.push(`${el.tagName.toLowerCase()}#${el.id} ${Math.round(b.width)}x${Math.round(b.height)}`);
    }
    return { wide, small };
  });
  if (r.wide) fail(`${label}: scrolls sideways at phone width`);
  for (const s of r.small) fail(`${label}: small tap target ${s}`);
}

const fakePush = ({ endpoint, p256dh, auth }) => {
  // Headless Chromium has no push service: hand out a subscription whose
  // endpoint is the mock push service, and remember the key it was given.
  const sub = {
    endpoint, expirationTime: null,
    options: {},
    getKey: () => null,
    toJSON: () => ({ endpoint, expirationTime: null, keys: { p256dh, auth } }),
    unsubscribe: async () => { localStorage.removeItem('fake-sub'); return true; },
  };
  PushManager.prototype.subscribe = async function (opts) {
    const k = new Uint8Array(opts.applicationServerKey);
    localStorage.setItem('fake-key', btoa(String.fromCharCode(...k)).replace(/\+/g, '-').replace(/\//g, '_').replace(/=+$/, ''));
    localStorage.setItem('fake-sub', '1');
    return sub;
  };
  PushManager.prototype.getSubscription = async function () { return localStorage.getItem('fake-sub') ? sub : null; };
};

// Full Chromium in new headless mode: the headless shell has no notifications.
const browser = await chromium.launch({ channel: 'chromium' });
try {
  // ---------- the whole path, once ----------
  {
    const context = await browser.newContext({ viewport: { width: 390, height: 844 }, isMobile: true, hasTouch: true, locale: 'en-IN' });
    await context.grantPermissions(['notifications'], { origin: base });
    await context.addInitScript(fakePush, { endpoint, p256dh: b64u(uaPublic), auth: b64u(authSecret) });
    const page = await context.newPage();
    page.on('console', (m) => { if (m.type() === 'error') fail('console: ' + m.text()); });
    page.on('pageerror', (e) => fail('page error: ' + e.message));

    await page.goto(demo.login_url + '?next=/notifications');
    await page.fill('#email', email);
    await page.fill('#password', password);
    await Promise.all([page.waitForURL(/\/notifications$/), page.click('button[type=submit]')]);

    const cfg = await page.evaluate(() => fetch('/api/notify/config').then((r) => r.json()));
    if (!cfg.enabled || !cfg.public_key) throw new Error('push is not enabled on the demo server');
    dashboardKey = cfg.public_key;

    // The page finds no subscription, then subscribes.
    await page.waitForSelector('#nt-on:not([hidden])');
    await page.screenshot({ path: path.join(outDir, 'notifications-off.png'), fullPage: true });
    await page.click('#nt-on');
    await page.waitForSelector('#nt-off:not([hidden])');
    const usedKey = await page.evaluate(() => localStorage.getItem('fake-key'));
    if (usedKey !== dashboardKey) fail(`subscribed with key ${usedKey}, dashboard key ${dashboardKey}`);
    await page.screenshot({ path: path.join(outDir, 'notifications-on.png'), fullPage: true });

    // "Send a test" reaches the push service, encrypted and signed.
    await page.click('#nt-test');
    const t = await nextPush((p) => p.kind === 'test', 'test notification');
    if (t.json.title !== 'Notifications are on') fail('test title: ' + t.json.title);

    // The service worker, and the Chrome DevTools Protocol to push to it.
    const sw = context.serviceWorkers()[0] || await context.waitForEvent('serviceworker');
    const cdp = await context.newCDPSession(page);
    const regs = [];
    cdp.on('ServiceWorker.workerRegistrationUpdated', (e) => regs.push(...e.registrations));
    await cdp.send('ServiceWorker.enable');
    for (let i = 0; i < 20 && !regs.some((r) => !r.isDeleted); i++) await page.waitForTimeout(200);
    const reg = regs.find((r) => !r.isDeleted && r.scopeURL === base + '/');
    if (!reg) throw new Error('no service worker registration for /');
    const shown = (tag) => sw.evaluate(async (tag) => (await self.registration.getNotifications({ tag }))
      .map((n) => ({ title: n.title, body: n.body, actions: n.actions.map((a) => a.action), requireInteraction: n.requireInteraction })), tag);
    // Push to the worker through DevTools (its real 'push' event). Headless
    // Chromium can drop that without a real push subscription; then call the
    // worker's push handler itself (the same code, self.khojPush).
    let viaCDP = 0, viaHandler = 0;
    const deliver = async (json) => {
      const tag = JSON.parse(json).tag;
      const before = (await shown(tag)).length;
      await cdp.send('ServiceWorker.deliverPushMessage', { origin: base, registrationId: reg.registrationId, data: json }).catch(() => {});
      for (let i = 0; i < 10; i++) {
        await page.waitForTimeout(200);
        const now = await shown(tag);
        if (now.length > before || (now.length && now[0].actions.length)) { viaCDP++; return; }
      }
      await sw.evaluate((text) => self.khojPush(text), json);
      viaHandler++;
    };

    // A child asks for more time on the computer (Requests' device endpoint).
    const dev = { Authorization: 'Bearer ' + demo.device_token };
    const rid = 'ci-more-time-' + Date.now();
    const created = await page.request.post(base + '/api/devices/requests', { headers: dev,
      data: { id: rid, kind: 'more_time', minutes: 30, context: { ownership: 'family' } } });
    if (created.status() !== 201) throw new Error('create request: ' + created.status() + ' ' + await created.text());
    const m = await nextPush((p) => p.kind === 'request', 'more-time request');
    const p = m.json;
    if (!/^req-[0-9a-f]{16,}$/.test(p.tag)) fail('request tag ' + p.tag);
    if (p.answer !== '/api/requests/v1/actions') fail('answer URL ' + p.answer);
    if (m.urgency !== 'high' || !(m.ttl > 0 && m.ttl <= 3600)) fail(`request urgency ${m.urgency}, ttl ${m.ttl}`);
    const actions = (p.actions || []).map((a) => a.action).join(',');
    if (actions !== 'approve,deny') fail('request actions ' + actions);
    if (p.actions[0].title !== 'Give 30 min' || !p.actions[0].token || p.actions[0].token === p.actions[1].token) fail('buttons ' + JSON.stringify(p.actions));
    if (/https?:|www\./i.test(m.text)) fail('request payload carries an address: ' + m.text);
    await deliver(m.text);
    let n = [];
    for (let i = 0; i < 25 && !n.length; i++) { await page.waitForTimeout(200); n = await shown(p.tag); }
    if (n.length !== 1) throw new Error('the service worker showed no notification for the request');
    if (n[0].title !== "More time asked on Asha's computer" || !n[0].requireInteraction) fail('shown: ' + JSON.stringify(n[0]));
    if (!n[0].actions.includes('deny')) fail('shown without "Say no": ' + n[0].actions);
    console.log('notification shown:', JSON.stringify(n[0]));
    console.log(`pushes delivered: ${viaCDP} through DevTools, ${viaHandler} through the push handler`);

    // "Give 30 min" on the notification, through the service worker's own click code.
    const after = await sw.evaluate(async (tag) => {
      const [note] = await self.registration.getNotifications({ tag });
      await self.khojClick(note, 'approve');
      return (await self.registration.getNotifications({ tag })).map((x) => x.title);
    }, p.tag);
    if (after[0] !== "Asha's computer: 30 more minutes given") fail('after Give 30 min: ' + JSON.stringify(after));

    // The computer's request poll sees the answer (khoj-requests gives the time).
    const poll = await page.request.post(base + '/api/devices/requests/poll', { headers: dev, data: { wait: 0, ids: [rid] } });
    const mine = ((await poll.json()).requests || []).find((q) => q.id === rid);
    if (!mine || mine.state !== 'approved' || mine.minutes !== 30 || !mine.decided_by || mine.decided_by.via !== 'push') {
      fail('the computer did not see 30 minutes approved from the notification: ' + JSON.stringify(mine));
    } else console.log('computer sees:', JSON.stringify({ state: mine.state, minutes: mine.minutes, via: mine.decided_by.via }));
    // Every guardian's notification is replaced with the answer.
    const closed = await nextPush((q) => q.kind === 'answered' && q.tag === p.tag, 'answered');
    if (!closed.json.silent) fail('answered notification is not silent');
    // The same button again is refused: the request is answered.
    const again = await page.request.post(base + p.answer, { data: { token: p.actions[0].token } });
    if (again.status() !== 409 && again.status() !== 410) fail('second answer: ' + again.status());
    // Pressing "Say no" on the old notification now says it was already answered.
    await deliver(m.text);
    for (let i = 0; i < 25 && !(await shown(p.tag)).some((x) => x.actions.length); i++) await page.waitForTimeout(200);
    const late = await sw.evaluate(async (tag) => {
      const [note] = await self.registration.getNotifications({ tag });
      await self.khojClick(note, 'deny');
      return (await self.registration.getNotifications({ tag })).map((x) => x.title);
    }, p.tag);
    if (!/already answered|has expired/.test(late[0] || '')) fail('late answer: ' + JSON.stringify(late));

    // A help press, and the day's limit reached: the usage report's daily
    // count goes up and time_over is set (the date only).
    const today = new Date(Date.now() + 5.5 * 3600e3).toISOString().slice(0, 10);
    const rep = await page.request.post(base + '/api/devices/usage', { headers: dev,
      data: { schema: 1, days: [{ date: today, minutes: 5, safety_alerts: 1, time_over: true }] } });
    if (rep.status() !== 200 && rep.status() !== 204) fail('usage ' + rep.status() + ' ' + await rep.text());
    const alert = await nextPush((q) => q.kind === 'safety_alert', 'safety alert');
    if (/\d{1,2}:\d{2}/.test(alert.text)) fail('safety alert carries a time: ' + alert.text);
    await deliver(alert.text);
    const over = await nextPush((q) => q.kind === 'time_over', 'time over');
    if (/\d{1,2}:\d{2}/.test(over.text)) fail('time over carries a time: ' + over.text);
    await deliver(over.text);

    // Installable: the manifest and its icons.
    const man = await (await page.request.get(base + '/manifest.webmanifest')).json();
    if (man.display !== 'standalone' || man.start_url !== '/computers') fail('manifest ' + JSON.stringify(man));
    for (const icon of man.icons) {
      const r = await page.request.get(base + icon.src);
      const buf = await r.body();
      const w = buf.readUInt32BE(16), h = buf.readUInt32BE(20);
      if (r.status() !== 200 || `${w}x${h}` !== icon.sizes) fail(`icon ${icon.src}: ${r.status()} ${w}x${h}`);
      if (icon.sizes === '512x512') console.log(`icon ${icon.src}: ${buf.length} bytes`);
    }
    // The dashboard sends Cross-Origin-Resource-Policy: same-origin, so each icon is shown from its own URL.
    const iconPage = await context.newPage();
    for (const name of ['icon-512', 'maskable-512', 'badge-96']) {
      await iconPage.goto(`${base}/icons/${name}.png`);
      await iconPage.screenshot({ path: path.join(outDir, `icon-${name}.png`) });
    }
    await iconPage.close();

    // Offline: pages fall back to the cached offline page.
    await context.setOffline(true);
    await page.goto(demo.list_url).catch(() => {});
    const offline = await page.textContent('h1').catch(() => '');
    if (offline !== 'You are offline') fail('offline page: ' + offline);
    await page.screenshot({ path: path.join(outDir, 'offline-en-phone.png'), fullPage: true });
    await context.setOffline(false);
    await context.close();
  }

  // ---------- the page, in every language, size and theme ----------
  for (const scheme of ['light', 'dark']) {
    for (const lang of ['en', 'hi']) {
      for (const vp of [{ name: 'phone', width: 390, height: 844, mobile: true }, { name: 'desktop', width: 1366, height: 768, mobile: false }]) {
        const tag = `${lang}-${vp.name}-${scheme}`;
        const context = await browser.newContext({ viewport: { width: vp.width, height: vp.height }, isMobile: vp.mobile, hasTouch: vp.mobile,
          deviceScaleFactor: vp.mobile ? 2 : 1, locale: lang === 'hi' ? 'hi-IN' : 'en-IN', colorScheme: scheme });
        await context.grantPermissions(['notifications'], { origin: base });
        await context.addCookies([{ name: 'khoj_lang', value: lang, url: base }]);
        await context.addInitScript(fakePush, { endpoint, p256dh: b64u(uaPublic), auth: b64u(authSecret) });
        const page = await context.newPage();
        let allow400 = false; // the form's own error answer
        page.on('console', (msg) => {
          if (msg.type() !== 'error') return;
          if (allow400 && msg.text().includes('status of 400')) return;
          fail(`${tag}: console: ${msg.text()}`);
        });
        page.on('pageerror', (e) => fail(`${tag}: page error: ${e.message}`));
        await page.goto(demo.login_url + '?next=/notifications');
        await page.fill('#email', email);
        await page.fill('#password', password);
        await Promise.all([page.waitForURL(/\/notifications$/), page.click('button[type=submit]')]);
        await page.waitForFunction(() => !document.getElementById('nt-on').hidden || !document.getElementById('nt-off').hidden || document.getElementById('nt-state').textContent.length > 0);
        await page.waitForTimeout(300);
        await check(page, `notifications-${tag}`, vp.mobile);
        await page.screenshot({ path: path.join(outDir, `notifications-${tag}.png`), fullPage: true });
        // Quiet hours with the times the wrong way: the form says so.
        if (vp.name === 'phone' && scheme === 'light') {
          await page.check('#quiet', { force: true });
          await page.fill('#quiet_start', '22:00');
          await page.fill('#quiet_end', '22:00');
          allow400 = true;
          await Promise.all([page.waitForResponse((r) => r.request().method() === 'POST' && r.status() === 400), page.click('#nt-kinds button[type=submit]')]);
          await page.waitForLoadState('load');
          await page.waitForTimeout(300);
          allow400 = false;
          if (!(await page.isVisible('#err-quiet'))) fail(`${tag}: no error for equal quiet hours`);
          await page.screenshot({ path: path.join(outDir, `notifications-error-${tag}.png`), fullPage: true });
          await page.fill('#quiet_end', '07:00');
          await page.uncheck('#k_weekly', { force: true });
          await Promise.all([page.waitForURL(/ok=notify_saved/), page.click('#nt-kinds button[type=submit]')]);
          if (await page.isChecked('#k_weekly')) fail(`${tag}: weekly summary did not stay off`);
          await page.check('#k_weekly', { force: true });
          await page.uncheck('#quiet', { force: true });
          await Promise.all([page.waitForURL(/ok=notify_saved/), page.click('#nt-kinds button[type=submit]')]);
        }
        await page.goto(base + '/offline');
        await check(page, `offline-${tag}`, vp.mobile);
        await page.screenshot({ path: path.join(outDir, `offline-${tag}.png`), fullPage: true });
        await context.close();
      }
    }
  }
} catch (e) {
  fail(e.stack || String(e));
} finally {
  await browser.close();
  push.close();
}

if (problems.length) {
  console.error(`\n${problems.length} problem(s):\n` + problems.join('\n'));
  process.exit(1);
}
console.log('notifications: all checks passed');
