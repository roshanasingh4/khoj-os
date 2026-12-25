// Reader view from a pdf.js page: the text is rebuilt from the text layer, in order, with Devanagari intact.
import { test, expect } from '@playwright/test';
import fs from 'node:fs';
import { control } from './helpers.js';

const story = JSON.parse(fs.readFileSync(new URL('../fixtures/story.json', import.meta.url), 'utf8'));
const norm = s => s.normalize('NFC').replace(/\s+/g, ' ').trim();

test.beforeEach(async ({ page }) => { await control(page, { tts: 'words', wordMs: 250 }); });

for (const lang of ['en', 'hi']) {
  test(`${lang}: reader view text matches the printed story`, async ({ page }) => {
    await page.goto(`/test/book.html?lang=${lang}`);
    await page.waitForSelector('html[data-ready="1"]');
    await page.locator('#open').click();
    const dlg = page.getByRole('dialog');
    await expect(dlg).toBeVisible();
    const paras = dlg.locator('article > p:not(.rm-from), article > h3');
    const texts = (await paras.allTextContents()).map(norm);
    expect(texts[0]).toBe(norm(story[lang].title));                       // the title is found as a heading
    const body = texts.slice(1).join(' ');
    // Every word of the first paragraph comes through, in order (page 1 holds at least the first paragraph).
    expect(body.startsWith(norm(story[lang].paragraphs[0]))).toBe(true);
    expect(await dlg.locator('article > p').first().getAttribute('lang')).toBe(lang);
    await expect(page.locator('article.rm-sheet')).toBeFocused();
    // Read aloud works inside the view too.
    await page.keyboard.press('Space');
    await page.waitForFunction(() => document.querySelector('article.rm-sheet').dataset.rmState === 'reading');
    await page.keyboard.press('Escape');                                   // first Esc stops reading
    await expect(dlg).toBeVisible();
    await page.keyboard.press('Escape');                                   // second Esc closes the view
    await expect(dlg).toBeHidden();
    await expect(page.locator('#open')).toBeFocused();                     // focus goes back to the button
  });
}

test('paragraph rebuilding from text content: hyphenation, line joins, headings', async ({ page }) => {
  await page.goto('/test/story.html');
  await page.waitForSelector('html[data-ready="1"]');
  const out = await page.evaluate(async () => {
    const { fromTextContent } = await import('/reader-mode/lib/pdftext.js');
    const item = (str, x, y, h = 12, eol = false) => ({ str, transform: [h, 0, 0, h, x, y], width: str.length * h * 0.5, height: h, hasEOL: eol });
    return fromTextContent({ items: [
      item('Chapter One', 50, 800, 20, true),
      item('The village was small and the post', 50, 760, 12, true),
      item('office stood near a green, slimy pond. The postmaster was lonely and the Eng-', 50, 745, 12, true),
      item('lishman was busy.', 50, 730, 12, true),
      item('A new paragraph starts here after a gap.', 50, 700, 12, true),
      item('जुम्मन शेख और अलगू चौधरी में गाढ़ी', 50, 670, 12, true),
      item('मित्रता थी।', 50, 655, 12, true),
    ] });
  });
  expect(out.map(p => p.text)).toEqual([
    'Chapter One',
    'The village was small and the post office stood near a green, slimy pond. The postmaster was lonely and the Englishman was busy.',
    'A new paragraph starts here after a gap.',
    'जुम्मन शेख और अलगू चौधरी में गाढ़ी मित्रता थी।',
  ]);
  expect(out[0].heading).toBe(true);
  expect(out[3].lang).toBe('hi');
});
