// The word pop-up: tap or keyboard, Hindi to English and English to Hindi, inflected forms, and focus handling.
import { test, expect } from '@playwright/test';
import { control, openStory } from './helpers.js';

const real = process.env.GLOSSARY === 'real';

test.beforeEach(async ({ page }) => { await control(page, { tts: 'words', wordMs: 250 }); });

async function tapWord(page, word) {
  const box = await page.evaluate(w => {
    const ix = window.rm.index();
    const i = ix.text.indexOf(w);
    const r = ix.range(i, i + w.length).getBoundingClientRect();
    return { x: r.left + r.width / 2, y: r.top + r.height / 2 };
  }, word);
  await page.mouse.click(box.x, box.y);
}

test('tap a Hindi word: its English meaning, with the source credited', async ({ page }) => {
  await openStory(page, 'hi');
  await tapWord(page, 'मित्रता');
  const g = page.getByRole('dialog', { name: 'मित्रता' });
  await expect(g).toBeVisible();
  await expect(g).toContainText('friendship');
  await expect(g).toContainText('विक्शनरी से, CC BY-SA 4.0');
  await expect(g.locator('[lang="en"]').first()).toBeVisible();
  await expect(g.locator('.rm-gloss-word')).toBeFocused();
  await page.keyboard.press('Escape');
  await expect(g).toBeHidden();
  await expect(page.locator('#story')).toBeFocused();
});

test('keyboard: arrows pick a word, Enter opens its meaning, Tab stays in the pop-up', async ({ page }) => {
  test.skip(real, 'fixture words');
  await openStory(page, 'en');
  await page.locator('#story').focus();
  const words = await page.evaluate(() => window.rm.index().text.match(/[\p{L}\p{M}]+(?:['’-][\p{L}\p{M}]+)*/gu));
  const n = words.indexOf('village');
  for (let i = 0; i <= n; i++) await page.keyboard.press('ArrowRight');
  await page.keyboard.press('Enter');
  const g = page.getByRole('dialog', { name: 'village' });
  await expect(g).toContainText('गाँव');
  await expect(g).toContainText('In Hindi');
  await page.keyboard.press('Tab');
  await page.keyboard.press('Tab');
  await page.keyboard.press('Tab');
  await page.keyboard.press('Tab');
  expect(await page.evaluate(() => !!document.activeElement.closest('.rm-gloss'))).toBe(true);
  await page.getByRole('button', { name: 'Read from here' }).click();
  await page.waitForFunction(() => window.events.some(e => e.type === 'rm:mark'));
  expect((await page.evaluate(() => window.events.find(e => e.type === 'rm:mark'))).text).toBe('village');
});

test('inflected and unknown words', async ({ page }) => {
  await openStory(page, 'en');
  const r = await page.evaluate(async () => {
    const { Glossary } = await import('/reader-mode/lib/glossary.js');
    const g = new Glossary('/reader-mode/glossary/');
    return { form: await g.lookup('मित्रों'), plural: await g.lookup('Villages'), none: await g.lookup('zzzqqq') };
  });
  if (!real) {
    expect(r.form.word).toBe('मित्र');
    expect(r.form.entries[0].glosses).toContain('friend');
  }
  expect(r.plural.word).toBe('village');
  expect(r.none).toBeNull();
  await tapWord(page, 'postmaster');
  await expect(page.getByRole('dialog', { name: 'postmaster' })).toContainText(/No meaning found|In Hindi/);
});

test('real glossary from Wiktionary: common words both ways', async ({ page }) => {
  test.skip(!real, 'needs the built glossary (GLOSSARY=real)');
  await openStory(page, 'en');
  const r = await page.evaluate(async () => {
    const { Glossary } = await import('/reader-mode/lib/glossary.js');
    const g = new Glossary('/reader-mode/glossary/');
    const meta = await g.loadMeta();
    const show = x => x && (x.entries ? x.entries.flatMap(e => e.glosses).join('; ') : x.targets.map(t => t.word).join(', '));
    return { meta, water: show(await g.lookup('पानी')), friend: show(await g.lookup('मित्रता')), books: show(await g.lookup('किताबें')),
      village: show(await g.lookup('village')), boys: show(await g.lookup('लड़कों')) };
  });
  console.log(JSON.stringify(r, null, 1));
  expect(r.meta.licence).toMatch(/CC BY-SA/);
  expect(r.meta.hindi_words).toBeGreaterThan(5000);
  expect(r.water).toMatch(/water/i);
  expect(r.friend).toMatch(/friend/i);
  expect(r.books).toMatch(/book/i);
  expect(r.village).toMatch(/गाँव|गांव|ग्राम/);
  expect(r.boys).toMatch(/boy/i);
});
