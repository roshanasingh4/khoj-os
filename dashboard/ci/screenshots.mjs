// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Screenshots of the parent dashboard for review, run in CI against the
// demo server (cmd/khoj-os-dashboard -demo): sign-in, the link page signed
// out and signed in, Home (a child's card and another computer's row), a
// computer's Today, Rules (routines, the editor, app limits), Report, the
// confirm sheets for Lock, Add time and Pause internet, the receipt of a
// lock the computer has not taken yet, the choice of computer, Help (with
// the helplines and settings), Notifications, the empty Home, an error and
// the offline page. In Hindi and English, at 360x800, 390x844 and
// 1366x768, light and dark; file names end in
// -{hi|en}-{phone360|phone|desktop}-{light|dark}. It fails on console errors
// (including CSP reports), on sideways scrolling at phone width, on tap
// targets smaller than 44 pixels, and if the theme switch does not follow
// the system setting or keep the guardian's choice.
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
const site = new URL(demo.list_url).origin;
const computer = demo.computer_url;
mkdirSync(outDir, { recursive: true });

const viewports = [
  { name: 'phone360', width: 360, height: 800, isMobile: true, hasTouch: true, deviceScaleFactor: 2 },
  { name: 'phone', width: 390, height: 844, isMobile: true, hasTouch: true, deviceScaleFactor: 2 },
  { name: 'desktop', width: 1366, height: 768, isMobile: false, hasTouch: false, deviceScaleFactor: 1 },
];
const problems = [];

async function check(page, label, vp) {
  if (!vp.isMobile) return;
  // A fresh context may still be fetching the stylesheets after the URL changes.
  await page.waitForLoadState('load');
  await page.waitForFunction(() => [...document.styleSheets].length > 0 && document.fonts.status === 'loaded');
  const r = await page.evaluate(() => {
    const wide = document.documentElement.scrollWidth > window.innerWidth + 1;
    const small = [];
    for (const el of document.querySelectorAll('main a, main button, main input, main select, main summary, main textarea, main label.chip, main .seg label, .tabbar a, .appbar a, .appbar summary')) {
      if (el.closest('.crumbs, .hint, p:not(.toast)') && el.tagName === 'A' && !el.classList.contains('btn')) continue; // inline text links
      if (el.closest('[inert]')) continue; // the card behind a sheet
      const s = getComputedStyle(el);
      if (s.display === 'none' || s.visibility === 'hidden' || el.type === 'hidden') continue;
      if (el.closest('.seg, .chip, .tc') && el.tagName === 'INPUT') continue; // drawn by the label
      if (el.classList.contains('switch')) continue; // 52x32, in a row at least 64 tall whose label also toggles it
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
  for (const lang of ['hi', 'en']) {
    for (const vp of viewports) {
      const tag = `${lang}-${vp.name}-${scheme}`;
      const main = vp.name !== 'phone360'; // the full set at 390 and 1366; the main pages at 360
      const opts = {
        viewport: { width: vp.width, height: vp.height }, isMobile: vp.isMobile, hasTouch: vp.hasTouch,
        deviceScaleFactor: vp.deviceScaleFactor, locale: lang === 'hi' ? 'hi-IN' : 'en-IN', colorScheme: scheme,
      };
      const context = await browser.newContext(opts);
      await context.addCookies([{ name: 'khoj_lang', value: lang, url: site }]);
      const page = await context.newPage();
      let allow404 = false;
      page.on('console', (m) => {
        if (m.type() !== 'error') return;
        if (allow404 && /status of 404/.test(m.text())) return;
        problems.push(`${tag}: console: ${m.text()}`);
      });
      page.on('pageerror', (e) => problems.push(`${tag}: page error: ${e.message}`));
      const shot = async (name, full = true) => {
        const label = `${name}-${tag}`;
        await check(page, label, vp);
        await page.screenshot({ path: path.join(outDir, `${label}.png`), fullPage: full });
      };
      const part = async (name, sel) => {
        if (!main) return;
        const l = page.locator(sel).first();
        if (!(await l.count())) { problems.push(`${tag}: no ${sel} for ${name}`); return; }
        await l.screenshot({ path: path.join(outDir, `${name}-${tag}.png`) });
      };

      await page.goto(demo.login_url);
      await shot('signin');

      await page.goto(demo.link_url);
      await shot('link-signin');
      await page.fill('#email', email);
      await page.fill('#password', password);
      await Promise.all([page.waitForURL(/\/link\?c=/), page.click('form[action="/link/signin"] button[type=submit]')]);
      await shot('link-approve');

      // Home: the first child's card, then the other computer.
      await page.goto(demo.list_url);
      await shot('home');
      await shot('home-fold', false);
      await part('home-card', '.child');

      // Today, with the forgotten-PIN request and notices.
      await page.goto(computer);
      await shot('today');
      await part('pinreset', '#sec-pin');
      await part('notices', '#sec-notices');
      await part('updates', '#sec-upd');
      // The PIN page the request links to (the confirm step needs the
      // browser's hash; ci/e2e-remote.mjs goes through it on a real computer).
      await page.goto(computer + '/pin');
      await shot('pin');

      // Rules: routines and the editor. The save bar is sticky; put it in
      // place (CSSOM, allowed by the CSP) for the whole-page picture.
      await page.goto(computer + '/rules');
      await shot('rules-fold', false);
      await page.evaluate(() => { const b = document.querySelector('.savebar'); if (b) b.style.position = 'static'; });
      await shot('rules');
      await page.evaluate(() => { const b = document.querySelector('.savebar'); if (b) b.style.position = ''; });
      await part('rules-routines', '.routines');
      await part('rules-hours', '#sec-time');
      await part('rules-limit', '#sec-limit');
      await part('rules-sites', '#sec-sites');
      await part('rules-apps', '#sec-apps');
      if (main) {
        await page.click('#sec-apprules details.apprule > summary');
        await part('rules-applimit-sheet', '#sec-apprules');
      }
      await part('rules-exam', '#sec-exam');
      await part('rules-updates', '#sec-updates');
      await part('unlink', '#sec-unlink');
      // The editor's script: switch Sunday to set hours and see the ribbon.
      await page.check('input[name="day_sun"][value="hours"]', { force: true });
      await page.fill('#start_sun', '10:00');
      await page.fill('#end_sun', '13:00');
      const w = await page.getAttribute('fieldset[data-day="sun"] .ribbon-on', 'width');
      if (w !== '180') problems.push(`${tag}: ribbon did not follow the times (width ${w})`);
      if (main) {
        await page.locator('.savebar').scrollIntoViewIfNeeded();
        await page.screenshot({ path: path.join(outDir, `rules-unsaved-${tag}.png`) });
      }

      // Report.
      await page.goto(computer + '/report');
      await shot('report');
      await part('report-week', '.week-card');
      await part('report-kids', '#sec-kids');
      await part('report-practice', '#sec-practice');
      await part('report-reading', '#sec-reading');

      // Confirm sheets, then the receipt of a lock: the demo computer never
      // connects, so it says the lock happens when the computer next does.
      for (const a of main ? ['lock', 'time', 'pause', 'unlock'] : ['lock']) {
        await page.goto(`${computer}/do/${a}`);
        await shot(`confirm-${a}`, false);
      }
      await page.goto(`${computer}/do/lock`);
      await Promise.all([page.waitForURL(/\/sent\//), page.click('.sheet button[name="warning_seconds"][value="60"]')]);
      await shot('receipt-waiting');

      // The Rules and Report tabs with two computers: choose one.
      await page.goto(site + '/rules');
      await shot('pick');

      await page.goto(site + '/help');
      await shot('help');
      if (main) {
        await page.goto(site + '/notifications');
        await shot('notifications');
      }

      allow404 = true;
      await page.goto(site + '/computers/00000000-0000-4000-8000-000000000000');
      await shot('error');
      allow404 = false;
      await page.goto(site + '/offline');
      await shot('offline');

      // The theme follows the system until the guardian picks one, and the
      // choice wins over the system setting (Help has the switch at every width).
      if (lang === 'en' && vp.name === 'phone') {
        await page.goto(site + '/help');
        const bg = () => page.evaluate(() => getComputedStyle(document.body).backgroundColor);
        const system = await bg();
        const other = scheme === 'light' ? 'dark' : 'light';
        await Promise.all([page.waitForURL(/\/help$/), page.click(`main .themeswitch a[href^="/theme/${other}"]`)]);
        const theme = await page.getAttribute('html', 'data-theme');
        if (theme !== other || (await bg()) === system) problems.push(`${tag}: choosing the ${other} theme did not change the page`);
        await Promise.all([page.waitForURL(/\/help$/), page.click('main .themeswitch a[href^="/theme/system"]')]);
        if ((await page.getAttribute('html', 'data-theme')) !== null || (await bg()) !== system) problems.push(`${tag}: the system theme did not come back`);
      }
      // The language menu lists all eight languages; picking one reloads
      // the page in it, and English comes back the same way.
      if (lang === 'en' && scheme === 'light' && main) {
        await page.goto(computer);
        await page.click('.appbar .langmenu > summary');
        const names = await page.$$eval('.langmenu-list a', (as) => as.map((a) => a.textContent.trim()));
        if (names.length !== 8) problems.push(`${tag}: the language menu lists ${names.length} languages`);
        await page.screenshot({ path: path.join(outDir, `langmenu-${tag}.png`) });
        for (const code of ['ta', 'bn']) {
          await page.click(`.langmenu-list a[lang="${code}"]`);
          await page.waitForSelector(`html[lang="${code}"]`, { state: 'attached', timeout: 10000 })
            .catch(() => problems.push(`${tag}: picking ${code} did not change the page`));
          await page.waitForLoadState('load');
          await check(page, `today-${code}-${vp.name}`, vp);
          await page.screenshot({ path: path.join(outDir, `today-${code}-${vp.name}-${scheme}.png`), fullPage: true });
          await page.click('.appbar .langmenu > summary');
        }
        await page.click('.langmenu-list a[lang="en"]');
        await page.waitForSelector('html[lang="en"]', { state: 'attached', timeout: 10000 })
          .catch(() => problems.push(`${tag}: English did not come back`));
      }
      // The pill opens the language list; its other of Hindi and English switches the page.
      if (scheme === 'light' && vp.name === 'phone') {
        await page.goto(demo.list_url);
        const want = lang === 'hi' ? 'en' : 'hi';
        await page.click('.appbar .langpill');
        await page.click(`.appbar .langmenu-list a[lang="${want}"]`);
        await page.waitForSelector(`html[lang="${want}"]`, { state: 'attached', timeout: 10000 })
          .catch(() => problems.push(`${tag}: the language pill did not switch to ${want}`));
        await page.goto(`${site}/lang/${lang}?next=/computers`);
      }
      await context.close();

      // A guardian in no family yet sees the empty Home.
      const fresh = await browser.newContext(opts);
      await fresh.addCookies([{ name: 'khoj_lang', value: lang, url: site }]);
      const p2 = await fresh.newPage();
      p2.on('console', (m) => { if (m.type() === 'error') problems.push(`${tag} empty: console: ${m.text()}`); });
      await p2.goto(demo.login_url + '?next=/computers');
      await p2.fill('#email', demo.empty_email);
      await p2.fill('#password', password);
      await Promise.all([p2.waitForURL(/\/computers$/), p2.click('form[action="/login"] button[type=submit]')]);
      await check(p2, `home-empty-${tag}`, vp);
      await p2.screenshot({ path: path.join(outDir, `home-empty-${tag}.png`), fullPage: true });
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
