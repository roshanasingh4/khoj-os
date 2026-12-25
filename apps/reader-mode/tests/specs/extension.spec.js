// The contrast extension: the same quick settings toggle reaches other websites, despite their strict CSP.
// Loaded unpacked here; policy.spec.js checks the force-install by Chromium policy.
import { test, expect, chromium } from '@playwright/test';
import fs from 'node:fs';
import os from 'node:os';
import path from 'node:path';
import { shot } from './helpers.js';

const STAGE = new URL('../../.work/ext-stage/', import.meta.url).pathname;

test('high contrast and large text reach another website', async () => {
  test.skip(!fs.existsSync(path.join(STAGE, 'manifest.json')), 'extension not staged (run ci-prebuild.sh)');
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'rm-ext-'));
  const ctx = await chromium.launchPersistentContext(dir, {
    headless: false, viewport: { width: 1280, height: 800 },
    args: [`--disable-extensions-except=${STAGE}`, `--load-extension=${STAGE}`],
  });
  try {
    let [sw] = ctx.serviceWorkers();
    sw ||= await ctx.waitForEvent('serviceworker');
    const id = new URL(sw.url()).host;
    const page = await ctx.newPage();
    await page.request.post('http://127.0.0.1:8730/test-control', { data: { extId: id } });

    const site = await ctx.newPage();
    await site.goto('http://127.0.0.1:8791/generic.html');
    const bg = () => site.evaluate(() => getComputedStyle(document.body).backgroundColor);
    expect(await bg()).toBe('rgb(250, 250, 250)');
    await shot(site, '18-other-site-normal');

    await page.goto('http://127.0.0.1:8730/test/qs.html');
    await page.waitForSelector('html[data-ready="1"]');
    await page.getByRole('button', { name: /High contrast/ }).click();
    await expect.poll(bg).toBe('rgb(0, 0, 0)');
    expect(await site.evaluate(() => getComputedStyle(document.querySelector('.pale')).color)).toBe('rgb(255, 255, 255)');
    expect(await site.evaluate(() => getComputedStyle(document.querySelector('a')).color)).toBe('rgb(255, 225, 77)');
    expect(await site.evaluate(() => getComputedStyle(document.querySelector('.hero')).backgroundImage)).toBe('none');
    await site.bringToFront();
    await shot(site, '19-other-site-high-contrast');

    await page.bringToFront();
    await page.getByRole('button', { name: /Large text/ }).click();
    await expect.poll(() => site.evaluate(() => getComputedStyle(document.documentElement).zoom)).toBe('1.25');
    await site.bringToFront();
    await shot(site, '20-other-site-contrast-large');

    // A fresh Khoj page follows the extension's setting even with its own storage empty.
    const fresh = await ctx.newPage();
    await fresh.goto('http://127.0.0.1:8730/test/story.html');
    await fresh.waitForSelector('html[data-ready="1"]');
    await expect.poll(() => fresh.evaluate(() => document.documentElement.hasAttribute('data-k-contrast'))).toBe(true);

    // Turning it off restores the site at once.
    await page.bringToFront();
    await page.getByRole('button', { name: /High contrast/ }).click();
    await page.getByRole('button', { name: /Large text/ }).click();
    await expect.poll(bg).toBe('rgb(250, 250, 250)');
    // Only Khoj's pages may change the setting: another site's message is refused.
    const refused = await site.evaluate(i => new Promise(r => {
      setTimeout(() => r('refused'), 3000);
      try { chrome.runtime.sendMessage(i, { type: 'khoj-theme:set', theme: { contrast: true } }, x => r(x === undefined ? 'refused' : x)); } catch { r('refused'); }
    }), id).catch(() => 'refused');
    expect(refused).toBe('refused');
  } finally {
    await ctx.request.post('http://127.0.0.1:8730/test-control', { data: { extId: null } }).catch(() => {});
    await ctx.close();
  }
});
