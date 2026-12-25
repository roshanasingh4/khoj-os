// Read-aloud and highlighting, against the mocked TTS service (silent audio with exact timing marks).
import { test, expect } from '@playwright/test';
import { control, openStory, shot, axe } from './helpers.js';

const marks = page => page.evaluate(() => window.events.filter(e => e.type === 'rm:mark'));
const firstChunkEnd = page => page.waitForFunction(() => window.events.some(e => e.type === 'rm:mark' && e.chunk >= 1) || window.events.some(e => e.type === 'rm:end'), null, { timeout: 60_000 });

test.beforeEach(async ({ page }) => { await control(page, { tts: 'words', wordMs: 300, better: null, requests: [] }); });
test.afterEach(async ({ page }) => { await control(page, { tts: 'words', better: null }); });

test('English: each word lights up when its mark is reached, in order and in time', async ({ page }) => {
  await openStory(page, 'en');
  await page.getByRole('button', { name: 'Read aloud' }).click();
  await firstChunkEnd(page);
  await page.getByRole('button', { name: 'Stop' }).click();
  const ms = await marks(page);
  const chunk0 = ms.filter(m => m.chunk === 0);
  expect(chunk0.length).toBeGreaterThan(5);
  expect(chunk0[0].engine).toBe('local');
  // The words, in reading order, match the text.
  const expected = (await page.evaluate(() => window.rm.index().text)).match(/[\p{L}\p{M}\p{Nd}]+(?:['’-][\p{L}\p{M}\p{Nd}]+)*/gu);
  expect(chunk0.map(m => m.text)).toEqual(expected.slice(0, chunk0.length));
  // Each highlight comes at its mark: never early, and at most ~2 frames late (plus timer jitter on CI).
  for (const m of chunk0) {
    expect(m.audioMs).toBeGreaterThanOrEqual(m.ms);
    expect(m.audioMs - m.ms).toBeLessThan(120);
  }
  for (let i = 1; i < chunk0.length; i++) expect(chunk0[i].start).toBeGreaterThan(chunk0[i - 1].start);
  // The live highlight is the CSS highlight registry, not changed markup.
  expect(await page.locator('#story p').first().evaluate(p => p.children.length)).toBe(0);
});

test('Hindi by syllable: aksharas come from word marks and never split a cluster', async ({ page }) => {
  await openStory(page, 'hi', { settings: { unit: 'syllable' } });
  await page.getByRole('button', { name: 'पढ़कर सुनाएँ' }).click();
  await page.waitForFunction(() => window.events.filter(e => e.type === 'rm:mark').length > 40, null, { timeout: 60_000 });
  await page.getByRole('button', { name: 'बंद करें' }).click();
  const ms = await marks(page);
  expect(ms[0].engine).toBe('local');
  const check = await page.evaluate(async list => {
    const seg = await import('/reader-mode/lib/segment.js');
    const text = window.rm.index().text;
    const bounds = new Set(seg.boundaries(text));
    return list.map(m => ({ text: m.text, word: m.word, ok: bounds.has(m.start) && bounds.has(m.end), one: seg.aksharas(m.text).filter(a => /[\p{L}\p{M}]/u.test(a.text)).length === 1 }));
  }, ms);
  for (const c of check) { expect(c.ok, `${c.text} starts and ends on cluster boundaries`).toBe(true); expect(c.one, `${c.text} is one akshara`).toBe(true); }
  // जुम्मन is read as जु, म्म, न; मित्रता as मि, त्र, ता.
  const seq = w => check.filter(c => c.word === w).map(c => c.text);
  expect(seq('जुम्मन')).toEqual(['जु', 'म्म', 'न']);
  expect(seq('मित्रता').slice(0, 3)).toEqual(['मि', 'त्र', 'ता']);
  const req = (await (await page.request.get('/test-control')).json()).requests;
  expect(req[0]).toMatchObject({ lang: 'hi', marks: 'syllable' });
});

test('Hindi syllable marks from the engine are snapped to whole aksharas', async ({ page }) => {
  await control(page, { tts: 'syllables', wordMs: 300 });
  await openStory(page, 'hi', { settings: { unit: 'syllable' } });
  await page.getByRole('button', { name: 'पढ़कर सुनाएँ' }).click();
  await page.waitForFunction(() => window.events.filter(e => e.type === 'rm:mark').length > 20, null, { timeout: 60_000 });
  await page.getByRole('button', { name: 'बंद करें' }).click();
  const ms = await marks(page);
  expect(ms.slice(0, 6).map(m => m.text)).toEqual(['जु', 'म्म', 'न', 'शे', 'ख', 'औ']);
});

test('pause, continue, speed and stop are announced; speed changes the audio rate at once', async ({ page }) => {
  await control(page, { tts: 'words', wordMs: 500 });
  await openStory(page, 'en');
  const status = page.locator('.rm-live');
  await expect(status).toHaveAttribute('role', 'status');       // present before anything happens
  const play = page.locator('[data-act="play"]');
  await play.click();
  await expect(status).toHaveText('Reading aloud');
  await page.waitForFunction(() => window.events.filter(e => e.type === 'rm:mark').length >= 2);
  await play.click();
  await expect(status).toHaveText('Paused');
  await expect(play).toHaveText('Continue');
  const n = (await marks(page)).length;
  await page.waitForTimeout(1200);
  expect((await marks(page)).length).toBe(n);                   // nothing moves while paused
  await play.click();
  await expect(status).toHaveText('Reading aloud');
  await page.locator('[data-act="settings"]').click();
  await page.getByRole('radio', { name: '1.5×' }).check();
  await expect(status).toHaveText('Speed 1.5×');
  expect(await page.evaluate(() => window.rm.audio.playbackRate)).toBe(1.5);
  await page.keyboard.press('Escape');
  await page.locator('[data-act="stop"]').click();
  await expect(status).toHaveText('Stopped');
});

test('keyboard: Space reads, arrows move word by word and read from there', async ({ page }) => {
  await openStory(page, 'en');
  await page.locator('#story').focus();
  for (let i = 0; i < 7; i++) await page.keyboard.press('ArrowRight');
  const cursor = await page.evaluate(() => CSS.highlights.get('rm-cursor') && [...CSS.highlights.get('rm-cursor')][0].toString());
  expect(cursor).toBe('duties');
  await page.keyboard.press('Space');
  await page.waitForFunction(() => window.events.some(e => e.type === 'rm:mark'));
  const first = (await marks(page))[0];
  expect(first.text).toBe('duties');
  await page.keyboard.press('Escape');
  await expect(page.locator('.rm-live')).toHaveText('Stopped');
});

test('with no TTS service, the eSpeak NG voice in the page reads with word marks', async ({ page }) => {
  const built = (await page.request.get('/reader-mode/espeak/espeak.wasm')).ok();
  test.skip(!built, 'eSpeak NG WebAssembly build not present (prebuild skipped)');
  await control(page, { tts: 'off' });
  for (const lang of ['en', 'hi']) {
    await openStory(page, lang);
    await page.locator('[data-act="play"]').click();
    await page.waitForFunction(() => window.events.filter(e => e.type === 'rm:mark').length >= 5, null, { timeout: 60_000 });
    await page.locator('[data-act="stop"]').click();
    const ms = await marks(page);
    expect(ms[0].engine).toBe('espeak');
    const text = await page.evaluate(() => window.rm.index().text);
    const words = text.match(/[\p{L}\p{M}\p{Nd}]+(?:['’-][\p{L}\p{M}\p{Nd}]+)*/gu);
    expect(ms.slice(0, 5).map(m => m.text)).toEqual(words.slice(0, 5));
    for (let i = 1; i < ms.length; i++) expect(ms[i].ms).toBeGreaterThanOrEqual(ms[i - 1].ms);
  }
});

test('with no voice at all, the reader says so in an alert', async ({ page }) => {
  await control(page, { tts: 'off' });
  await page.route('**/reader-mode/espeak/espeak.mjs', r => r.fulfill({ status: 404, body: '' }));
  await openStory(page, 'en');
  await page.evaluate(() => { window.speechSynthesis && Object.defineProperty(window, 'speechSynthesis', { value: undefined }); });
  await page.locator('[data-act="play"]').click();
  await expect(page.getByRole('alert')).toHaveText(/not available on this computer/);
});

test('khoj-tts v1 (audio only): word times are found from the pauses in the audio', async ({ page }) => {
  await control(page, { tts: 'v1', requests: [], truths: [] });
  await openStory(page, 'en');
  await page.getByRole('button', { name: 'Read aloud' }).click();
  await firstChunkEnd(page);
  await page.getByRole('button', { name: 'Stop' }).click();
  const chunk0 = (await marks(page)).filter(m => m.chunk === 0);
  const { truths, requests } = await (await page.request.get('/test-control')).json();
  expect(requests[0].marks).toBeUndefined();                     // v1 has no marks, so none are asked for
  expect(chunk0[0].engine).toBe('local');
  const truth = truths[0];
  expect(chunk0.length).toBeGreaterThan(5);
  // Every word is shown once, in order, and most within a quarter second of when it is really spoken.
  const close = chunk0.filter(m => {
    const t = truth.find(x => x.start === m.start);
    return t && Math.abs(m.ms - t.ms) < 250;
  });
  for (let i = 1; i < chunk0.length; i++) expect(chunk0[i].start).toBeGreaterThan(chunk0[i - 1].start);
  expect(close.length / chunk0.length).toBeGreaterThan(0.8);
});

test('while khoj-tts is getting a better voice, a calm note says so, and goes when it is done', async ({ page }) => {
  for (const [lang, text] of [['en', 'A better voice is downloading.'], ['hi', 'एक बेहतर आवाज़ डाउनलोड हो रही है।']]) {
    await control(page, { tts: 'words', better: 'downloading', requests: [] });
    await openStory(page, lang);
    await page.locator('.rm-bar button').first().click();
    const note = page.locator('.rm-voice-note');
    await expect(note).toBeVisible();
    await expect(note).toContainText(text);
    await expect(note).toHaveAttribute('role', 'status');
    expect(await axe(page)).toEqual([]);
    await shot(page, `21-better-voice-${lang}`);
    await page.locator('.rm-bar button').nth(1).click();       // Stop
    await control(page, { better: 'failed' });
    await page.locator('.rm-bar button').first().click();
    await expect(note).toBeHidden();
    await page.locator('.rm-bar button').nth(1).click();
  }
});
