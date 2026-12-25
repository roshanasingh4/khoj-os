// Browser tests and screenshots for the reading coach (CI only: .github/workflows/reading-coach.yml).
//
//   node ui.mjs shots <base> <out> <meta.json>
//                                       screens in light and dark, English and Hindi, 1366 px and phone, against a
//                                       server started with -script-engine (it "hears" tests/out/script.json)
//   node ui.mjs real <base> <out> <wav> <item> <page>
//                                       Chromium's fake microphone plays <wav> (a Piper reading of that page) into the
//                                       real page and the real Vosk server; the marks must come out right
//
// Fails on any console error or CSP report other than unreachable system services the test does not run.
import { chromium } from 'playwright';
import fs from 'node:fs';
import path from 'node:path';

const [mode, base, out, ...rest] = process.argv.slice(2);
fs.mkdirSync(out, { recursive: true });
const problems = [];

const IGNORE = [/Failed to load resource/i, /api\/(system|policyd|tts)/, /reader-mode\/espeak/];

async function open(browser, { lang, theme, width, height, mobile }) {
  const ctx = await browser.newContext({
    viewport: { width, height }, deviceScaleFactor: mobile ? 2 : 1, isMobile: !!mobile, hasTouch: !!mobile,
    colorScheme: theme, reducedMotion: 'reduce', permissions: ['microphone'],
  });
  await ctx.addInitScript(([l, th]) => {
    localStorage.setItem('khoj.lang', l);
    localStorage.setItem('khoj.theme', th);
  }, [lang, theme]);
  const page = await ctx.newPage();
  page.on('console', m => {
    if (m.type() === 'error' && !IGNORE.some(r => r.test(m.text()))) problems.push(`${lang}/${theme}: console: ${m.text()}`);
  });
  page.on('pageerror', e => problems.push(`${lang}/${theme}: page error: ${e.message}`));
  return { ctx, page };
}

async function ready(page) {
  await page.waitForFunction(() => document.body.classList.contains('is-ready') && document.querySelector('#app > section'));
  await page.evaluate(() => document.fonts.ready);
  await page.waitForTimeout(150);
}

async function shot(page, name) {
  // A full-page picture of a scrolled page draws the fixed shell bar where the scroll was: start from the top,
  // once smooth scrolling and the reading needle's glide have settled.
  await page.waitForTimeout(600);
  await page.evaluate(() => {
    scrollTo({ top: 0, behavior: 'instant' });
    for (const el of document.querySelectorAll('*')) if (el.scrollTop > 0) el.scrollTop = 0;
  });
  await page.waitForTimeout(100);
  await page.screenshot({ path: path.join(out, name + '.png'), fullPage: true });
  console.log('screenshot', name);
}

async function shots([metaFile, stateDir, seedFrom]) {
  const meta = JSON.parse(fs.readFileSync(metaFile, 'utf8'));
  const browser = await chromium.launch({
    args: ['--use-fake-ui-for-media-stream', '--use-fake-device-for-media-stream', '--autoplay-policy=no-user-gesture-required'],
  });
  const sizes = [{ tag: '1366', width: 1366, height: 768 }, { tag: 'phone', width: 390, height: 844, mobile: true }];
  for (const theme of ['light', 'dark']) {
    for (const lang of ['en', 'hi']) {
      for (const sz of sizes) {
        const tag = `${lang}-${theme}-${sz.tag}`;
        const { ctx, page } = await open(browser, { lang, theme, ...sz });
        await page.goto(`${base}/?lang=${lang}`);
        await ready(page);
        await page.evaluate(l => { localStorage.setItem('khoj.reading.v1', JSON.stringify({ lang: l, level: 'story' })); }, lang);
        await page.reload();
        await ready(page);
        await shot(page, `home-${tag}`);

        // A page of the first story: the script engine hears it with one word left out and one misread.
        await page.goto(`${base}/?lang=${lang}#/read/${meta[lang].item}/${meta[lang].page}`);
        await ready(page);
        await page.waitForSelector('.rc-w');
        await shot(page, `read-${tag}`);
        await page.locator('[data-act=go]').click();
        await page.waitForFunction(() => document.querySelectorAll('.rc-w:not([data-m="p"])').length >= 6, null, { timeout: 30000 });
        await shot(page, `listening-${tag}`);
        await page.waitForSelector('.rc-done', { timeout: 60000 });
        await page.waitForTimeout(400);
        const marks = await page.$$eval('.rc-w', ws => ws.map(w => w.dataset.m).join(''));
        if (!marks.includes('s') || !marks.includes('m') || (marks.match(/c/g) || []).length < marks.length * 0.6) {
          problems.push(`${tag}: unexpected marks after the scripted reading: ${marks}`);
        }
        await shot(page, `done-${tag}`);

        // The scripted readings above were saved too (at the script's speed): put back the seeded month first.
        if (seedFrom) for (const f of fs.readdirSync(seedFrom)) fs.copyFileSync(path.join(seedFrom, f), path.join(stateDir, f));
        await page.goto(`${base}/?lang=${lang}#/progress`);
        await ready(page);
        await page.waitForSelector('.rc-chart svg, .rc-empty-big');
        await shot(page, `progress-${tag}`);

        if (theme === 'light' && sz.tag === '1366') {
          await page.evaluate(l => { localStorage.setItem('khoj.reading.v1', JSON.stringify({ lang: l, level: 'words' })); }, lang);
          await page.goto(`${base}/?lang=${lang}#/`);
          await page.reload();
          await ready(page);
          await shot(page, `home-words-${tag}`);
          await page.locator('.rc-card').first().click();
          await ready(page);
          await shot(page, `read-words-${tag}`);
          await page.evaluate(() => { localStorage.setItem('khoj.reading.v1', JSON.stringify({ lang: 'ta', level: 'story' })); });
          await page.goto(`${base}/?lang=${lang}#/`);
          await page.reload();
          await ready(page);
          await shot(page, `home-tamil-${tag}`);
          await page.locator('.rc-card').first().click();
          await ready(page);
          await shot(page, `read-tamil-${tag}`);
          await page.goto(`${base}/?lang=${lang}#/credits`);
          await ready(page);
          await shot(page, `credits-${tag}`);
        }
        await ctx.close();
      }
    }
  }
  // Every language's screens load (catalog, fonts, layout) at the phone size.
  for (const lang of ['mr', 'bn', 'ta', 'te', 'gu', 'kn']) {
    const { ctx, page } = await open(browser, { lang, theme: 'light', width: 390, height: 844, mobile: true });
    await page.goto(`${base}/?lang=${lang}`);
    await ready(page);
    await page.evaluate(l => { localStorage.setItem('khoj.reading.v1', JSON.stringify({ lang: l, level: 'sentences' })); }, lang);
    await page.reload();
    await ready(page);
    const title = await page.textContent('.rc-title');
    if (!title || /^home\./.test(title)) problems.push(`${lang}: no title (${title})`);
    await shot(page, `home-${lang}-light-phone`);
    await ctx.close();
  }
  await browser.close();
}

async function real([wav, item, pageNo]) {
  const browser = await chromium.launch({
    args: ['--use-fake-ui-for-media-stream', '--use-fake-device-for-media-stream', `--use-file-for-fake-audio-capture=${wav}%noloop`],
  });
  const { ctx, page } = await open(browser, { lang: 'en', theme: 'light', width: 1366, height: 768 });
  await page.goto(`${base}/?lang=en#/read/${item}/${pageNo}`);
  await ready(page);
  await page.waitForSelector('.rc-w');
  // What the page sends and gets back: if nothing is heard, this says whether the audio was silent or never sent.
  const sent = { posts: 0, bytes: 0, peak: 0, sumsq: 0, n: 0, heard: '', errors: [] };
  page.on('request', rq => {
    if (!rq.url().includes('/audio') || rq.method() !== 'POST') return;
    const b = rq.postDataBuffer(); if (!b) return;
    sent.posts++; sent.bytes += b.length;
    for (let i = 0; i + 1 < b.length; i += 2) { const v = b.readInt16LE(i); sent.peak = Math.max(sent.peak, Math.abs(v)); sent.sumsq += v * v; sent.n++; }
  });
  page.on('response', async rs => {
    if (!rs.url().includes('/audio')) return;
    if (!rs.ok()) { sent.errors.push(rs.status()); return; }
    try { const j = await rs.json(); if (j.heard) sent.heard = Array.isArray(j.heard) ? j.heard.map(h => h.word ?? h).join(' ') : String(j.heard); } catch { /* not json */ }
  });
  const t0 = Date.now();
  await page.locator('[data-act=go]').click();
  await page.waitForFunction(() => document.querySelector('.rc-read')?.dataset.state === 'listening', null, { timeout: 30000 });
  const live = [];
  const timer = setInterval(async () => {
    try { live.push([Date.now() - t0, await page.$$eval('.rc-w', ws => ws.map(w => w.dataset.m).join(''))]); } catch { /* page moved on */ }
  }, 500);
  // The page ends the reading by itself once the last word is heard; else press "I'm done" when the audio is over.
  const audioMs = (fs.statSync(wav).size - 44) / 32;
  try {
    await page.waitForSelector('.rc-done', { timeout: audioMs + 8000 });
  } catch {
    await page.locator('[data-act=go]').click();
    await page.waitForSelector('.rc-done', { timeout: 30000 });
  }
  clearInterval(timer);
  await page.waitForTimeout(300);
  const marks = await page.$$eval('.rc-w', ws => ws.map(w => w.dataset.m).join(''));
  const right = (marks.match(/[cu]/g) || []).length / marks.length;
  const audio = { posts: sent.posts, seconds: sent.bytes / 32000, peak: sent.peak, rms: Math.round(Math.sqrt(sent.sumsq / Math.max(1, sent.n))), heard: sent.heard, errors: sent.errors };
  console.log(JSON.stringify({ wav: path.basename(wav), audio_seconds: audioMs / 1000, marks, right, audio, live: live.slice(0, 12) }));
  fs.writeFileSync(path.join(out, 'real.json'), JSON.stringify({ marks, right, audioMs, audio, live }, null, 1));
  await shot(page, 'real-reading-en-light-1366');
  if (right < 0.85) problems.push(`real microphone path: only ${(right * 100).toFixed(0)}% of words marked read (${marks})`);
  await ctx.close();
  await browser.close();
}

try {
  if (mode === 'shots') await shots(rest);
  else if (mode === 'real') await real(rest);
  else throw new Error('usage: node ui.mjs shots|real <base> <out> ...');
} catch (e) {
  problems.push(String(e?.stack || e));
}
if (problems.length) {
  console.error(problems.map(p => '::error::' + p).join('\n'));
  process.exit(1);
}
