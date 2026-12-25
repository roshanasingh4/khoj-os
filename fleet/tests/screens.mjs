// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Screenshots of the district server and the hub's page for review, run in
// CI after tests/e2e.sh: sign-in, the schools, filtered schools, a school,
// a computer, adding a report and its result, the verification page, and
// the hub's page and QR codes, in English and Hindi, at 390 and 1366
// pixels, in light and dark. File names end in
// -{en|hi}-{phone|desktop}-{light|dark}. It fails on console errors
// (CSP reports included) and on sideways scrolling at phone width.
//
//   node tests/screens.mjs WORK_DIR OUT_DIR

import { createRequire } from 'node:module';
import { mkdirSync } from 'node:fs';
import path from 'node:path';

const require = createRequire(import.meta.url);
const { chromium } = require('playwright');

const [work, outDir] = process.argv.slice(2);
mkdirSync(outDir, { recursive: true });
const server = 'http://127.0.0.1:8790';
const hub = 'http://127.0.0.1:8763';
const password = process.env.KHOJ_FLEET_PASSWORD || 'demo-password-for-ci';
const viewports = [
  { name: 'phone', width: 390, height: 844, isMobile: true, hasTouch: true, deviceScaleFactor: 2 },
  { name: 'desktop', width: 1366, height: 768, isMobile: false, hasTouch: false, deviceScaleFactor: 1 },
];
const problems = [];
let joinShot = false;

const browser = await chromium.launch();
for (const scheme of ['light', 'dark']) {
  for (const lang of ['en', 'hi']) {
    for (const vp of viewports) {
      const tag = `${lang}-${vp.name}-${scheme}`;
      const context = await browser.newContext({
        viewport: { width: vp.width, height: vp.height }, isMobile: vp.isMobile, hasTouch: vp.hasTouch,
        deviceScaleFactor: vp.deviceScaleFactor, locale: lang === 'hi' ? 'hi-IN' : 'en-IN', colorScheme: scheme,
      });
      await context.addCookies([{ name: 'kf_lang', value: lang, url: server }]);
      const page = await context.newPage();
      page.on('console', (m) => { if (m.type() === 'error') problems.push(`${tag}: console: ${m.text()}`); });
      page.on('pageerror', (e) => problems.push(`${tag}: page error: ${e.message}`));
      const shot = async (name, opts = {}) => {
        const label = `${name}-${tag}`;
        if (vp.name === 'phone') {
          const wide = await page.evaluate(() => document.documentElement.scrollWidth > window.innerWidth + 1);
          if (wide) problems.push(`${label}: scrolls sideways at phone width`);
        }
        await page.screenshot({ path: path.join(outDir, `${label}.png`), fullPage: opts.full !== false });
      };
      const go = async (url) => {
        const r = await page.goto(url, { waitUntil: 'networkidle' });
        if (!r || r.status() >= 400) problems.push(`${tag}: ${url}: ${r ? r.status() : 'no response'}`);
      };

      await go(`${server}/login`);
      await shot('login');
      await page.fill('#name', 'officer');
      await page.fill('#password', password);
      await Promise.all([page.waitForNavigation(), page.click('button[type=submit]')]);

      await go(`${server}/`);
      await shot('schools');
      await go(`${server}/?status=red`);
      await shot('schools-red', { full: false });
      await go(`${server}/schools/09120100101`);
      await shot('school');
      await go(`${server}/schools/09120100202?days=90`);
      await shot('school-90days');
      await go(`${server}/schools/09120100101`);
      const href = await page.getAttribute('a.regname', 'href');
      await go(server + href);
      await shot('computer');
      await go(`${server}/import`);
      await shot('import');
      await page.setInputFiles('#file', path.join(work, 'school.pdf'));
      await Promise.all([page.waitForNavigation(), page.click('form[enctype] button[type=submit] >> nth=0')]);
      await shot('imported');
      await go(`${server}/verification`);
      await shot('verification');
      await go(`${server}/schools/new`);
      await shot('school-new');
      if (!joinShot) {
        // Once: a school added from the page, and its join code.
        joinShot = true;
        await page.fill('#code', '09120100909');
        await page.fill('#name', 'GPS Kheri');
        await page.fill('#district', 'Sitapur');
        await page.fill('#block', 'Mishrikh');
        await page.fill('#computers', '12');
        await Promise.all([page.waitForNavigation(), page.click('form[action="/schools"] button[type=submit]')]);
        if (!(await page.locator('#joincode').inputValue()).startsWith('kfj1.')) problems.push(`${tag}: no join code shown`);
        await shot('join-code');
      }

      await context.addCookies([{ name: 'kf_lang', value: lang, url: hub }]);
      await go(`${hub}/`);
      await shot('hub');
      await go(`${hub}/qr`);
      await page.waitForTimeout(300);
      await shot('hub-qr', { full: false });
      await context.close();
    }
  }
}
await browser.close();
if (problems.length) {
  console.error(problems.join('\n'));
  process.exit(1);
}
console.log(`screenshots in ${outDir}`);
