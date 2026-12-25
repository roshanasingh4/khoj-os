// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Screenshots of the help pages for review, run in CI (guides.yml):
//  - the dashboard's /help: the index, a search, search as you type, and guides, in English and Hindi, at 390 and
//    1366 pixels, light and dark;
//  - the OS Help app served by khoj-web: the index and guides at 1366x768 and 1024x600, both languages, the home
//    screen's Help tile, and a page following the computer's language.
// It fails on console errors (including CSP reports), sideways scrolling on phones, tap targets under 44 pixels on
// phones, links between help pages that do not open, and a language switch that does not move to the other page.
//
//   node screenshots.mjs <dashboard-url> <khoj-web-url> <out-dir>

import { createRequire } from 'node:module';
import { mkdirSync } from 'node:fs';
import path from 'node:path';

const require = createRequire(import.meta.url);
const { chromium } = require('playwright');

const [dash, os, outDir] = process.argv.slice(2);
mkdirSync(outDir, { recursive: true });
const problems = [];
const browser = await chromium.launch();

const viewports = {
  phone: { viewport: { width: 390, height: 844 }, isMobile: true, hasTouch: true, deviceScaleFactor: 2 },
  desktop: { viewport: { width: 1366, height: 768 }, deviceScaleFactor: 1 },
  netbook: { viewport: { width: 1024, height: 600 }, deviceScaleFactor: 1 },
};

function watch(page, tag) {
  page.on('console', (m) => {
    if (m.type() !== 'error') return;
    // khoj-web runs here without khoj-policyd, khoj-tts or the fleet agent, so its proxies to them answer 502. That is
    // this test's setup, not a help page problem: note it and go on.
    const url = (m.location() && m.location().url) || '';
    if (/status of 502/.test(m.text()) && /\/api\//.test(url)) { console.log(`${tag}: no service behind ${url} (502), ignored`); return; }
    problems.push(`${tag}: console: ${m.text()}${url ? ` (${url})` : ''}`);
  });
  page.on('pageerror', (e) => {
    // Chromium aborts a cross-document view transition when a page moves on at once (the Help app following the
    // computer's language). Harmless, and not something the page can catch.
    if (/^Transition was aborted because of invalid state/.test(e.message)) return;
    problems.push(`${tag}: page error: ${e.message}`);
  });
}

async function check(page, label, phone) {
  const r = await page.evaluate((phone) => {
    const wide = document.documentElement.scrollWidth > window.innerWidth + 1;
    const small = [];
    if (phone) {
      for (const el of document.querySelectorAll('main a, main button, main input, main summary')) {
        if (el.closest('p, .guide li, figcaption, .crumbs, .help-meta') && el.tagName === 'A') continue; // links in a sentence
        const s = getComputedStyle(el);
        if (s.display === 'none' || s.visibility === 'hidden' || el.closest('[hidden]')) continue;
        const b = el.getBoundingClientRect();
        if (b.width && b.height < 44) small.push(`${el.tagName.toLowerCase()}.${el.className} "${(el.textContent || '').trim().slice(0, 30)}" ${Math.round(b.height)}px`);
      }
    }
    return { wide, small };
  }, phone);
  if (r.wide) problems.push(`${label}: scrolls sideways`);
  for (const s of r.small) problems.push(`${label}: small tap target ${s}`);
}

// ---------- The dashboard ----------
// Pictures in guides load lazily; a full-page capture would show empty frames. Load them all first.
async function loadImages(page) {
  await page.evaluate(async () => {
    const imgs = [...document.images];
    // A lazy image below the fold can report complete before it has loaded,
    // so set the source again and wait for it to decode.
    await Promise.all(imgs.map((i) => {
      i.loading = 'eager';
      if (!i.naturalWidth) { const s = i.src; i.src = ''; i.src = s; }
      return i.decode().catch(() => null);
    }));
  });
}

const dashGuides = ['link-a-computer', 'hours-and-limits', 'stop-wiping', 'classroom-hub', 'child-profiles', 'forgotten-pin'];
const checked = new Set();
for (const scheme of ['light', 'dark']) {
  for (const lang of ['en', 'hi']) {
    for (const vpName of ['phone', 'desktop']) {
      const tag = `${lang}-${vpName}-${scheme}`;
      const ctx = await browser.newContext({ ...viewports[vpName], colorScheme: scheme, locale: lang === 'hi' ? 'hi-IN' : 'en-IN' });
      await ctx.addCookies([{ name: 'khoj_lang', value: lang, url: dash }]);
      const page = await ctx.newPage();
      watch(page, `dashboard ${tag}`);
      const shot = async (name, full = true) => {
        await loadImages(page);
        await check(page, `dashboard ${name}-${tag}`, vpName === 'phone');
        await page.screenshot({ path: path.join(outDir, `dashboard-${name}-${tag}.png`), fullPage: full });
      };

      await page.goto(`${dash}/help`);
      await shot('help');
      // Every link between help pages opens (once per language).
      if (!checked.has(lang)) {
        checked.add(lang);
        const hrefs = await page.$$eval('a[href^="/help/"]', (as) => [...new Set(as.map((a) => a.getAttribute('href')))]);
        for (const h of hrefs) {
          const res = await page.request.get(dash + h, { headers: { Cookie: `khoj_lang=${lang}` } });
          if (res.status() !== 200) { problems.push(`dashboard ${lang}: ${h} answers ${res.status()}`); continue; }
          const body = await res.text();
          for (const m of body.matchAll(/href="(\/help\/[a-z0-9-]+)(?:#[a-z0-9-]+)?"/g)) {
            const r2 = await page.request.get(dash + m[1], { headers: { Cookie: `khoj_lang=${lang}` } });
            if (r2.status() !== 200) problems.push(`dashboard ${lang}: ${h} links to ${m[1]}, which answers ${r2.status()}`);
          }
        }
      }
      // Search without JavaScript (the form posts to the server), then as you type.
      const q = lang === 'hi' ? 'वाई-फ़ाई' : 'wifi';
      await page.goto(`${dash}/help?q=${encodeURIComponent(q)}`);
      if (!(await page.locator('#help-results a[href="/help/no-wifi"]').count())) problems.push(`dashboard ${tag}: search for ${q} misses no-wifi`);
      await shot('help-search');
      await page.goto(`${dash}/help`);
      await page.locator('#help-q').fill(lang === 'hi' ? 'PIN' : 'pin');
      await page.waitForSelector('#help-results:not([hidden]) .help-row', { timeout: 5000 }).catch(() => problems.push(`dashboard ${tag}: search as you type shows nothing`));
      await shot('help-typing', false);
      await page.locator('#help-q').fill('zzqx');
      await page.waitForSelector('#help-results .help-none', { timeout: 5000 }).catch(() => problems.push(`dashboard ${tag}: no "no results" message`));
      await shot('help-none', false);

      for (const g of dashGuides) {
        if (vpName === 'phone' && scheme === 'dark' && g !== 'link-a-computer') continue;
        await page.goto(`${dash}/help/${g}`);
        await shot(`guide-${g}`);
      }
      // The header: signed out, the Help link is in the header.
      if (!(await page.locator('header a[href="/help"]').count())) problems.push(`dashboard ${tag}: no Help link in the header`);
      await ctx.close();
    }
  }
}

// ---------- Languages whose guides are being translated: fallback with a note ----------
for (const lang of ['ta', 'mr']) {
  const ctx = await browser.newContext({ ...viewports.desktop });
  await ctx.addCookies([{ name: 'khoj_lang', value: lang, url: dash }]);
  const page = await ctx.newPage();
  watch(page, `dashboard ${lang}`);
  await page.goto(`${dash}/help`);
  await page.screenshot({ path: path.join(outDir, `dashboard-help-${lang}-desktop-light.png`), fullPage: true });
  await page.goto(`${dash}/help/hours-and-limits`);
  if (!(await page.locator('.help-fallback').count()) && !(await page.locator(`article.guide[lang="${lang}"]`).count())) {
    problems.push(`dashboard ${lang}: hours-and-limits is neither translated nor marked as a fallback`);
  }
  await page.screenshot({ path: path.join(outDir, `dashboard-guide-fallback-${lang}-desktop-light.png`), fullPage: true });
  await ctx.close();
}

// ---------- The OS Help app (khoj-web) ----------
const state = {
  onboarded: true, mode: 'school', language: 'en', linked: false, dashboard_url: null, device_id: 'lab-pc-3',
  device_name: 'Lab PC 3', now_allowed: true, next_change: null, time_left_minutes: null, used_minutes_today: 12,
  blocked_reason: null, shutdown_at: null, server_name: null,
  policy: { version: 1, install_allowed: false, run_hours: [], daily_limit_minutes: null, allowed_apps: ['khoj-browser', 'khoj-books'],
    blocked_sites: [], allowed_sites_only: false, safe_search: true, exam_mode: false },
};
const system = {
  network: { state: 'connected', kind: 'wifi', ssid: 'School', strength: 70 }, battery: null,
  volume: { percent: 60, muted: false }, power: { can_poweroff: true, can_reboot: true },
};
for (const vpName of ['desktop', 'netbook']) {
  for (const lang of vpName === 'desktop' ? ['en', 'hi', 'ta', 'mr'] : ['en', 'hi']) {
    const tag = `${lang}-${vpName}`;
    const ctx = await browser.newContext({ ...viewports[vpName], locale: lang === 'hi' ? 'hi-IN' : 'en-IN' });
    await ctx.addInitScript((l) => localStorage.setItem('khoj.lang', l), lang);
    await ctx.route('**/api/policyd/v1/state', (r) => r.fulfill({ json: state }));
    await ctx.route('**/api/system/status', (r) => r.fulfill({ json: system }));
    await ctx.route('**/api/system/wifi', (r) => r.fulfill({ json: { available: true, networks: [] } }));
    const page = await ctx.newPage();
    watch(page, `os ${tag}`);
    const shot = async (name, full = true) => {
      await page.waitForTimeout(300);
      await loadImages(page);
      await check(page, `os ${name}-${tag}`, false);
      await page.screenshot({ path: path.join(outDir, `os-${name}-${tag}.png`), fullPage: full });
    };

    await page.goto(`${os}/`);
    await page.waitForSelector('.k-bar');
    if (!(await page.locator('a.tile[href="/help/"]').count())) problems.push(`os ${tag}: no Help tile on the home screen`);
    await shot('home-tile', false);

    await page.goto(`${os}/help/`);
    await page.waitForURL(new RegExp(lang === 'en' ? '/help/$' : `/help/${lang}/$`), { timeout: 10000 })
      .catch(() => problems.push(`os ${tag}: /help/ did not follow the language (at ${page.url()})`));
    await page.waitForSelector('.k-bar');
    await shot('help');
    // A word from the first guide's title, so the search works whatever the language (translated or not).
    const word = (await page.locator('#help-sections .help-title').first().innerText()).trim().split(/\s+/)[0];
    await page.locator('#help-q').fill(word);
    await page.waitForSelector('#help-results:not([hidden]) .help-row', { timeout: 5000 }).catch(() => problems.push(`os ${tag}: search shows nothing`));
    await shot('help-search', false);

    for (const g of ['getting-started', 'books', 'helplines', 'no-wifi', 'books-wont-download', 'stop-wiping']) {
      // Open the page in the other language: it must follow the computer's language.
      const wrong = lang === 'en' ? 'hi' : 'en';
      await page.goto(`${os}/help/${wrong}/${g}.html`);
      await page.waitForURL(`**/help/${lang}/${g}.html`, { timeout: 5000 }).catch(() => problems.push(`os ${tag}: ${g} did not follow the language`));
      await page.waitForSelector('.k-bar');
      await shot(`guide-${g}`);
    }
    await ctx.close();
  }
}

await browser.close();
if (problems.length) {
  console.error(problems.join('\n'));
  process.exit(1);
}
console.log('screenshots written to', outDir);
