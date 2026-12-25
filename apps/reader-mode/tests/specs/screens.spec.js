// Screenshots of every state for review (uploaded as the reader-mode-screens artifact).
import { test, expect } from '@playwright/test';
import { control, openStory, shot } from './helpers.js';

test.beforeEach(async ({ page }) => { await control(page, { tts: 'words', wordMs: 420, better: null }); });

async function readTo(page, n) {
  await page.locator('[data-act="play"]').click();
  await page.waitForFunction(k => window.events.filter(e => e.type === 'rm:mark').length >= k, n, { timeout: 60_000 });
  await page.evaluate(() => window.rm.pause());
}

test('story, English: idle, reading with line focus, settings, word pop-up', async ({ page }) => {
  await openStory(page, 'en');
  await shot(page, '01-story-en');
  await page.locator('[data-act="ruler"]').click();
  await readTo(page, 12);
  await shot(page, '02-story-en-reading-ruler');
  await page.locator('[data-act="stop"]').click();
  await page.locator('[data-act="ruler"]').click();
  await page.locator('[data-act="settings"]').click();
  await shot(page, '03-settings-en');
  await page.keyboard.press('Escape');
  await page.evaluate(() => { const ix = window.rm.index(); const i = ix.text.indexOf('village'); window.rm.openGloss({ start: i, end: i + 7, text: 'village' }); });
  await expect(page.locator('.rm-gloss')).toContainText(/In Hindi|No meaning/);
  await shot(page, '04-gloss-en');
});

test('story, Hindi: syllables, most spacing, settings, word pop-up', async ({ page }) => {
  await openStory(page, 'hi', { settings: { unit: 'syllable' } });
  await readTo(page, 9);
  await shot(page, '05-story-hi-syllable');
  await page.locator('[data-act="stop"]').click();
  await page.locator('[data-act="settings"]').click();
  await page.getByRole('radio', { name: 'सबसे ज़्यादा' }).check();
  await shot(page, '06-settings-hi-most-spacing');
  await page.keyboard.press('Escape');
  await page.locator('[data-act="larger"]').click();
  await page.locator('[data-act="larger"]').click();
  await shot(page, '07-story-hi-most-spacing-150');
  await page.evaluate(() => { const ix = window.rm.index(); const i = ix.text.indexOf('मित्रता'); window.rm.openGloss({ start: i, end: i + 7, text: 'मित्रता' }); });
  await expect(page.locator('.rm-gloss')).toContainText(/अंग्रेज़ी में|नहीं मिला/);
  await shot(page, '08-gloss-hi');
});

test('reader view of a pdf.js page, English and Hindi', async ({ page }) => {
  for (const lang of ['en', 'hi']) {
    await page.goto(`/test/book.html?lang=${lang}`);
    await page.waitForSelector('html[data-ready="1"]');
    await shot(page, `09-book-page-${lang}`);
    await page.locator('#open').click();
    await expect(page.getByRole('dialog')).toBeVisible();
    await page.evaluate(() => { window.events = []; document.querySelector('article.rm-sheet').addEventListener('rm:mark', e => window.events.push({ type: 'rm:mark', ...e.detail })); });
    await page.locator('dialog [data-act="play"]').click();
    await page.waitForFunction(() => window.events.length >= 6);
    await page.evaluate(() => window.view.pause());
    await shot(page, `10-reader-view-${lang}`);
    await page.evaluate(() => window.view.close());
  }
});

test('high contrast and large text', async ({ page }) => {
  await openStory(page, 'en', { theme: { contrast: true }, settings: { ruler: true } });
  await readTo(page, 8);
  await shot(page, '11-story-en-high-contrast');
  await page.locator('[data-act="stop"]').click();
  await page.evaluate(() => { const ix = window.rm.index(); const i = ix.text.indexOf('pond'); window.rm.openGloss({ start: i, end: i + 4, text: 'pond' }); });
  await expect(page.locator('.rm-gloss')).toContainText(/In Hindi|No meaning/);
  await shot(page, '12-gloss-en-high-contrast');
  for (const [lang, theme, name] of [['en', {}, '13-quick-settings-en'], ['hi', { contrast: true }, '14-quick-settings-hi-high-contrast'], ['hi', { large: true }, '15-quick-settings-hi-large-text']]) {
    await page.evaluate(th => localStorage.setItem('khoj.a11y', JSON.stringify(th)), theme);
    await page.goto(`/test/qs.html?lang=${lang}`);
    await page.waitForSelector('html[data-ready="1"]');
    await shot(page, name);
  }
});

test('phone width', async ({ page }) => {
  await page.setViewportSize({ width: 360, height: 760 });
  await openStory(page, 'hi', { settings: { unit: 'syllable', ruler: true } });
  await readTo(page, 7);
  await shot(page, '16-phone-hi-reading');
  await page.locator('[data-act="stop"]').click();
  await page.locator('[data-act="settings"]').click();
  await shot(page, '17-phone-hi-settings');
});
