// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Screenshots of the Khoj OS pages for review, run in CI against the demo
// server (cmd/khoj-os-dashboard -demo): the link page signed out and signed
// in, the rules editor and the list of computers, in English and Hindi, at
// phone width and at 1366 pixels. It fails on console errors (including CSP
// reports), on horizontal scrolling at phone width, and on tap targets
// smaller than 44 pixels (switches are 32 pixels in rows at least 56 tall).
//
//   node ci/screenshots.mjs demo.json out-dir

import { createRequire } from 'node:module';
import { mkdirSync, readFileSync } from 'node:fs';
import path from 'node:path';

const require = createRequire(import.meta.url);
const { chromium } = require('playwright');

const [demoFile, outDir] = process.argv.slice(2);
const demo = JSON.parse(readFileSync(demoFile, 'utf8'));
const email = process.env.KHOJ_DEMO_EMAIL;
const password = process.env.KHOJ_DEMO_PASSWORD;
mkdirSync(outDir, { recursive: true });

const viewports = [
  { name: 'phone', width: 390, height: 844, isMobile: true, hasTouch: true, deviceScaleFactor: 2 },
  { name: 'desktop', width: 1366, height: 768, isMobile: false, hasTouch: false, deviceScaleFactor: 1 },
];
const problems = [];

async function check(page, label, vp) {
  if (vp.name !== 'phone') return;
  const r = await page.evaluate(() => {
    const wide = document.documentElement.scrollWidth > window.innerWidth + 1;
    const small = [];
    for (const el of document.querySelectorAll('main a, main button, main input, main select, main summary, main textarea, main label.chip, main .seg label')) {
      if (el.closest('.crumbs, .os-privacy, .hint, p') && el.tagName === 'A') continue; // inline text links
      const s = getComputedStyle(el);
      if (s.display === 'none' || s.visibility === 'hidden' || el.type === 'hidden') continue;
      if (el.closest('.seg, .chip') && el.tagName === 'INPUT') continue; // drawn by the label
      if (el.classList.contains('switch')) continue; // 32px, inside a 64px row whose label also toggles it
      const b = el.getBoundingClientRect();
      if (b.width === 0) continue;
      if (b.height < 44 && !(el.type === 'checkbox' && el.closest('.check'))) small.push(`${el.tagName.toLowerCase()}#${el.id || ''}.${el.className} ${Math.round(b.width)}x${Math.round(b.height)}`);
    }
    return { wide, small };
  });
  if (r.wide) problems.push(`${label}: scrolls sideways at phone width`);
  for (const s of r.small) problems.push(`${label}: small tap target ${s}`);
}

const browser = await chromium.launch();
for (const lang of ['en', 'hi']) {
  for (const vp of viewports) {
    const context = await browser.newContext({
      viewport: { width: vp.width, height: vp.height }, isMobile: vp.isMobile, hasTouch: vp.hasTouch,
      deviceScaleFactor: vp.deviceScaleFactor, locale: lang === 'hi' ? 'hi-IN' : 'en-IN', colorScheme: 'light',
    });
    await context.addCookies([{ name: 'khoj_lang', value: lang, url: demo.list_url }]);
    const page = await context.newPage();
    page.on('console', (m) => { if (m.type() === 'error') problems.push(`${lang} ${vp.name}: console: ${m.text()}`); });
    page.on('pageerror', (e) => problems.push(`${lang} ${vp.name}: page error: ${e.message}`));
    const shot = async (name) => {
      const label = `${name}-${lang}-${vp.name}`;
      await check(page, label, vp);
      await page.screenshot({ path: path.join(outDir, `${label}.png`), fullPage: true });
    };

    await page.goto(demo.link_url);
    await shot('link-signin');
    await page.fill('#email', email);
    await page.fill('#password', password);
    await Promise.all([page.waitForURL(/\/link\?c=/), page.click('form[action="/link/signin"] button[type=submit]')]);
    await shot('link-approve');

    await page.goto(demo.computer_url);
    // The whole editor in one picture: the save bar is sticky, so put it
    // in place (CSSOM, allowed by the CSP) or it lands mid-page.
    await check(page, `policy-editor-${lang}-${vp.name}`, vp);
    await page.screenshot({ path: path.join(outDir, `policy-editor-${lang}-${vp.name}-viewport.png`) });
    await page.evaluate(() => { const b = document.querySelector('.savebar'); if (b) b.style.position = 'static'; });
    await page.screenshot({ path: path.join(outDir, `policy-editor-${lang}-${vp.name}.png`), fullPage: true });
    // Each part of the editor, and the usage list, on its own.
    const part = async (name, sel) => {
      await page.locator(sel).screenshot({ path: path.join(outDir, `${name}-${lang}-${vp.name}.png`) });
    };
    await part('rules-hours', '#sec-time');
    await part('rules-limit', '#sec-limit');
    await part('rules-sites', '#sec-sites');
    await part('rules-apps', '#sec-apps');
    await page.check('#exam_mode', { force: true });
    await page.fill('#exam_sites', 'exam.example.org');
    await part('rules-exam-on', '#sec-exam');
    await part('usage', '#sec-use');
    await page.evaluate(() => { const b = document.querySelector('.savebar'); if (b) b.style.position = ''; });
    await page.locator('#sec-exam').scrollIntoViewIfNeeded();
    await page.screenshot({ path: path.join(outDir, `rules-exam-on-${lang}-${vp.name}-unsaved.png`) });
    // The editor's script: switch Sunday to set hours and see the ribbon.
    await page.check('input[name="day_sun"][value="hours"]', { force: true });
    await page.fill('#start_sun', '10:00');
    await page.fill('#end_sun', '13:00');
    const w = await page.getAttribute('fieldset[data-day="sun"] .ribbon-on', 'width');
    if (w !== '180') problems.push(`${lang} ${vp.name}: ribbon did not follow the times (width ${w})`);

    await page.goto(demo.list_url);
    await shot('computers');
    await context.close();
  }
}
await browser.close();
if (problems.length) {
  console.error(problems.join('\n'));
  process.exit(1);
}
console.log('screenshots written to', outDir);
