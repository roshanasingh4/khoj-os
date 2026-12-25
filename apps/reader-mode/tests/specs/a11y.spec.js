// axe-core checks (WCAG 2.2 A and AA, best practices) on every state, in English and Hindi, light and high contrast,
// plus keyboard reach of the toolbar and the live regions that Orca reads.
import { test, expect } from '@playwright/test';
import { axe, control, openStory } from './helpers.js';

test.beforeEach(async ({ page }) => { await control(page, { tts: 'words', wordMs: 300 }); });

for (const lang of ['en', 'hi']) {
  for (const contrast of [false, true]) {
    test(`axe: story, settings, word pop-up, reader view (${lang}${contrast ? ', high contrast' : ''})`, async ({ page }) => {
      await openStory(page, lang, { theme: { contrast } });
      expect(await axe(page)).toEqual([]);
      await page.locator('[data-act="settings"]').click();
      expect(await axe(page)).toEqual([]);
      await page.keyboard.press('Escape');
      await page.locator('#story').focus();
      await page.keyboard.press('ArrowRight');
      await page.keyboard.press('ArrowRight');
      await page.keyboard.press('Enter');
      await expect(page.locator('.rm-gloss .rm-gloss-src, .rm-gloss .rm-note').first()).toBeVisible();
      expect(await axe(page)).toEqual([]);
      await page.keyboard.press('Escape');
      await page.locator('[data-act="ruler"]').click();
      await page.locator('[data-act="play"]').click();
      await page.waitForFunction(() => window.events.filter(e => e.type === 'rm:mark').length >= 3);
      await page.locator('[data-act="play"]').click();           // pause, with highlights and the ruler showing
      expect(await axe(page)).toEqual([]);
      await page.locator('[data-act="stop"]').click();
      await page.locator('[data-act="view"]').click();
      await expect(page.getByRole('dialog')).toBeVisible();
      expect(await axe(page)).toEqual([]);
    });
  }
  test(`axe: quick settings (${lang})`, async ({ page }) => {
    await page.goto(`/test/qs.html?lang=${lang}`);
    await page.waitForSelector('html[data-ready="1"]');
    expect(await axe(page)).toEqual([]);
    await page.locator('.rm-tile').first().click();
    expect(await axe(page)).toEqual([]);
  });
}

test('toolbar: one Tab stop, arrow keys move between tools, every tool has a name', async ({ page }) => {
  await openStory(page, 'en');
  const bar = page.getByRole('toolbar', { name: 'Reading tools' });
  await expect(bar).toBeVisible();
  const names = await bar.getByRole('button').evaluateAll(bs => bs.map(b => b.getAttribute('aria-label') || b.textContent.trim()));
  expect(names).toEqual(['Read aloud', 'Stop', 'Line focus', 'Smaller text', 'Larger text', 'Reading settings', 'Reader view']);
  expect(await bar.locator('button[tabindex="0"]').count()).toBe(1);
  await bar.getByRole('button', { name: 'Read aloud' }).focus();
  await page.keyboard.press('ArrowRight');
  await page.keyboard.press('ArrowRight');
  await expect(bar.getByRole('button', { name: 'Line focus' })).toBeFocused();
  await page.keyboard.press('Enter');
  await expect(bar.getByRole('button', { name: 'Line focus' })).toHaveAttribute('aria-pressed', 'true');
  await expect(page.locator('.rm-live')).toHaveText('Line focus on');
  await page.keyboard.press('End');
  await expect(bar.getByRole('button', { name: 'Reader view' })).toBeFocused();
  await page.keyboard.press('Tab');
  expect(await page.evaluate(() => !!document.activeElement.closest('.rm-bar'))).toBe(false);
  await page.keyboard.press('Shift+Tab');
  await expect(bar.getByRole('button', { name: 'Reader view' })).toBeFocused();   // the roving stop is remembered
});

test('screen reader regions: status and alert exist before any change; the ruler is hidden from them', async ({ page }) => {
  await openStory(page, 'en');
  const snap = await page.accessibility.snapshot({ interestingOnly: false });
  const find = (n, pred, acc = []) => { if (pred(n)) acc.push(n); (n.children || []).forEach(c => find(c, pred, acc)); return acc; };
  expect(find(snap, n => n.role === 'status').length).toBeGreaterThan(0);
  expect(find(snap, n => n.role === 'alert').length).toBeGreaterThan(0);
  expect(await page.locator('.rm-ruler').getAttribute('aria-hidden')).toBe('true');
  // While reading, the status region is not filled with every word (that would talk over the voice).
  await page.locator('[data-act="play"]').click();
  await page.waitForFunction(() => window.events.filter(e => e.type === 'rm:mark').length >= 4);
  await expect(page.locator('.rm-live')).toHaveText('Reading aloud');
  await page.locator('[data-act="stop"]').click();
});

test('reflow: at 320 px wide and with the most spacing, nothing runs off the side', async ({ page }) => {
  await page.setViewportSize({ width: 320, height: 640 });
  await openStory(page, 'hi', { settings: { spacing: 'most', size: 150 } });
  const over = await page.evaluate(() => document.documentElement.scrollWidth - document.documentElement.clientWidth);
  if (over > 1) {
    console.log('wider than the page:', await page.evaluate(() => [...document.querySelectorAll('body *')]
      .filter(e => e.getBoundingClientRect().right > document.documentElement.clientWidth + 1)
      .slice(0, 8).map(e => `${e.tagName.toLowerCase()}.${e.className} right=${Math.round(e.getBoundingClientRect().right)}`)));
  }
  expect(over).toBeLessThanOrEqual(1);
  const bar = await page.locator('.rm-bar').boundingBox();
  expect(bar.x).toBeGreaterThanOrEqual(0);
  expect(bar.x + bar.width).toBeLessThanOrEqual(320);
});
