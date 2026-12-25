// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Screenshots of the dashboard for review, run in CI against the demo
// server (cmd/khoj-os-dashboard -demo): sign-in, the link page signed out
// and signed in, the "Right now" controls (and a lock waiting for the
// computer), the rules editor and each of its sections, per-app limits and
// time per app, usage, the list
// of computers, the empty list and an error page, in English and Hindi (and
// the language menu, with the computer page in Tamil and Bengali), at
// 390 and 1366 pixels, in light and dark. File names end in
// -{en|hi}-{phone|desktop}-{light|dark}. It fails on console errors
// (including CSP reports), on horizontal scrolling at phone width, on tap
// targets smaller than 44 pixels (switches are 24 pixels in rows at least
// 48 tall, whose label also toggles them), and if the theme switch does not
// follow the system setting or keep the guardian's choice.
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
      if (el.classList.contains('switch')) continue; // 24px, inside a row at least 48px tall whose label also toggles it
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
for (const scheme of ['light', 'dark']) {
  for (const lang of ['en', 'hi']) {
    for (const vp of viewports) {
      const tag = `${lang}-${vp.name}-${scheme}`;
      const context = await browser.newContext({
        viewport: { width: vp.width, height: vp.height }, isMobile: vp.isMobile, hasTouch: vp.hasTouch,
        deviceScaleFactor: vp.deviceScaleFactor, locale: lang === 'hi' ? 'hi-IN' : 'en-IN', colorScheme: scheme,
      });
      await context.addCookies([{ name: 'khoj_lang', value: lang, url: demo.list_url }]);
      const page = await context.newPage();
      let allow404 = false;
      page.on('console', (m) => {
        if (m.type() !== 'error') return;
        if (allow404 && /status of 404/.test(m.text())) return;
        problems.push(`${tag}: console: ${m.text()}`);
      });
      page.on('pageerror', (e) => problems.push(`${tag}: page error: ${e.message}`));
      const shot = async (name) => {
        const label = `${name}-${tag}`;
        await check(page, label, vp);
        await page.screenshot({ path: path.join(outDir, `${label}.png`), fullPage: true });
      };
      const part = async (name, sel) => {
        await page.locator(sel).screenshot({ path: path.join(outDir, `${name}-${tag}.png`) });
      };

      await page.goto(demo.login_url);
      await shot('signin');

      await page.goto(demo.link_url);
      await shot('link-signin');
      await page.fill('#email', email);
      await page.fill('#password', password);
      await Promise.all([page.waitForURL(/\/link\?c=/), page.click('form[action="/link/signin"] button[type=submit]')]);
      await shot('link-approve');

      await page.goto(demo.list_url);
      await shot('computers');

      await page.goto(demo.computer_url);
      // The whole editor in one picture: the save bar is sticky, so put it
      // in place (CSSOM, allowed by the CSP) or it lands mid-page.
      await check(page, `policy-editor-${tag}`, vp);
      await page.screenshot({ path: path.join(outDir, `policy-editor-${tag}-viewport.png`) });
      await page.evaluate(() => { const b = document.querySelector('.savebar'); if (b) b.style.position = 'static'; });
      await page.screenshot({ path: path.join(outDir, `policy-editor-${tag}.png`), fullPage: true });
      await part('rules-hours', '#sec-time');
      await part('rules-limit', '#sec-limit');
      await part('rules-sites', '#sec-sites');
      await part('rules-apps', '#sec-apps');
      await part('rules-exam', '#sec-exam');
      await page.check('#exam_mode', { force: true });
      await page.fill('#exam_sites', 'exam.example.org');
      await part('usage', '#sec-use');
      await part('unlink', '#sec-unlink');
      await part('notices', '#sec-notices');
      await part('pinreset', '#sec-pin');
      await part('controls', '#sec-controls');
      await part('rules-applimits', '#sec-apprules');
      await part('appuse', '#sec-appuse');
      // "Lock now" with the card's script: the demo computer never polls,
      // so after a few seconds the card says it will arrive when online.
      await page.locator('#sec-controls').scrollIntoViewIfNeeded();
      await page.click('#sec-controls details.ctl-confirm > summary');
      await part('controls-lock-confirm', '#sec-controls');
      await page.click('#sec-controls button[name="warning_seconds"][value="60"]');
      try {
        await page.waitForFunction(() => {
          const card = document.getElementById('sec-controls');
          const p = document.getElementById('ctl-progress');
          return p.dataset.kind === 'wait' && p.textContent.startsWith(card.dataset.waiting.split('{time}')[0]);
        }, null, { timeout: 15000 });
      } catch (e) {
        problems.push(`${tag}: Lock now did not reach "will arrive": ${await page.textContent('#ctl-progress')}`);
      }
      await part('controls-lock-waiting', '#sec-controls');
      await page.evaluate(() => { const b = document.querySelector('.savebar'); if (b) b.style.position = ''; });
      await page.locator('#sec-exam').scrollIntoViewIfNeeded();
      await page.screenshot({ path: path.join(outDir, `rules-exam-on-${tag}-unsaved.png`) });
      // The editor's script: switch Sunday to set hours and see the ribbon.
      await page.check('input[name="day_sun"][value="hours"]', { force: true });
      await page.fill('#start_sun', '10:00');
      await page.fill('#end_sun', '13:00');
      const w = await page.getAttribute('fieldset[data-day="sun"] .ribbon-on', 'width');
      if (w !== '180') problems.push(`${tag}: ribbon did not follow the times (width ${w})`);

      allow404 = true;
      await page.goto(new URL('/computers/00000000-0000-4000-8000-000000000000', demo.list_url).href);
      await shot('error');
      allow404 = false;

      // The theme follows the system until the guardian picks one, and the
      // choice wins over the system setting.
      if (lang === 'en' && vp.name === 'phone') {
        await page.goto(demo.list_url);
        const bg = () => page.evaluate(() => getComputedStyle(document.body).backgroundColor);
        const system = await bg();
        const other = scheme === 'light' ? 'dark' : 'light';
        await Promise.all([page.waitForURL(/\/computers$/), page.click(`.themeswitch a[href^="/theme/${other}"]`)]);
        const theme = await page.getAttribute('html', 'data-theme');
        if (theme !== other || (await bg()) === system) problems.push(`${tag}: choosing the ${other} theme did not change the page`);
        await Promise.all([page.waitForURL(/\/computers$/), page.click('.themeswitch a[href^="/theme/system"]')]);
        if ((await page.getAttribute('html', 'data-theme')) !== null || (await bg()) !== system) problems.push(`${tag}: the system theme did not come back`);
      }
      // The language menu lists all eight languages; picking one reloads
      // the page in it, and English comes back the same way.
      if (lang === 'en' && scheme === 'light') {
        await page.goto(demo.computer_url);
        await page.click('.langmenu > summary');
        const names = await page.$$eval('.langmenu-list a', (as) => as.map((a) => a.textContent.trim()));
        if (names.length !== 8) problems.push(`${tag}: the language menu lists ${names.length} languages`);
        await page.screenshot({ path: path.join(outDir, `langmenu-${tag}.png`) });
        for (const code of ['ta', 'bn']) {
          await page.click(`.langmenu-list a[lang="${code}"]`);
          await page.waitForSelector(`html[lang="${code}"]`, { state: 'attached', timeout: 10000 })
            .catch(() => problems.push(`${tag}: picking ${code} did not change the page`));
          await page.waitForLoadState('load');
          await check(page, `computer-${code}-${vp.name}`, vp);
          await page.screenshot({ path: path.join(outDir, `computer-${code}-${vp.name}-${scheme}.png`), fullPage: true });
          await page.click('.langmenu > summary');
        }
        await page.click('.langmenu-list a[lang="en"]');
        await page.waitForSelector('html[lang="en"]', { state: 'attached', timeout: 10000 })
          .catch(() => problems.push(`${tag}: English did not come back`));
      }
      await context.close();

      // A guardian in no family yet sees the empty list.
      const fresh = await browser.newContext({
        viewport: { width: vp.width, height: vp.height }, isMobile: vp.isMobile, hasTouch: vp.hasTouch,
        deviceScaleFactor: vp.deviceScaleFactor, locale: lang === 'hi' ? 'hi-IN' : 'en-IN', colorScheme: scheme,
      });
      await fresh.addCookies([{ name: 'khoj_lang', value: lang, url: demo.list_url }]);
      const p2 = await fresh.newPage();
      p2.on('console', (m) => { if (m.type() === 'error') problems.push(`${tag} empty: console: ${m.text()}`); });
      await p2.goto(demo.login_url + '?next=/computers');
      await p2.fill('#email', demo.empty_email);
      await p2.fill('#password', password);
      await Promise.all([p2.waitForURL(/\/computers$/), p2.click('form[action="/login"] button[type=submit]')]);
      await check(p2, `computers-empty-${tag}`, vp);
      await p2.screenshot({ path: path.join(outDir, `computers-empty-${tag}.png`), fullPage: true });
      await fresh.close();
    }
  }
}
await browser.close();
if (problems.length) {
  console.error(problems.join('\n'));
  process.exit(1);
}
console.log('screenshots written to', outDir);
