// Screenshots of the shell in headless Chromium, served by the real khoj-web. Runs in GitHub Actions only.
//   node screens.mjs <base url> <out dir>
// /api/system/status is answered with a fixture (the runner has no Wi-Fi or battery); policyd is a fake.
import { chromium } from 'playwright';
import { mkdirSync, readdirSync, writeFileSync } from 'node:fs';

const [base = 'http://127.0.0.1:8730', out = 'out', fresh = '', demoPdf = ''] = process.argv.slice(2);
mkdirSync(out, { recursive: true });

const status = {
  network: { state: 'connected', kind: 'wifi', ssid: 'Home Wi-Fi', strength: 72 },
  battery: { percent: 64, charging: false, plugged: false, minutes_left: 150 },
  volume: { percent: 60, muted: false },
  power: { can_poweroff: true, can_reboot: true },
};
const wifi = { available: true, networks: [
  { ssid: 'Home Wi-Fi', strength: 72, secure: true, active: true },
  { ssid: 'School Lab', strength: 54, secure: true, active: false },
  { ssid: 'Library', strength: 30, secure: false, active: false },
] };

const sizes = { desktop: { width: 1366, height: 768 }, phone: { width: 390, height: 844 } };
const problems = [];
const browser = await chromium.launch();

async function page(size, lang) {
  const ctx = await browser.newContext({ viewport: sizes[size], deviceScaleFactor: 1, locale: lang === 'hi' ? 'hi-IN' : 'en-IN' });
  await ctx.addInitScript(l => localStorage.setItem('khoj.lang', l), lang);
  const p = await ctx.newPage();
  p.on('console', m => { if (m.type() === 'error') problems.push(`[${size} ${lang}] console: ${m.text()}`); });
  p.on('pageerror', e => problems.push(`[${size} ${lang}] page error: ${e.message}`));
  await p.route('**/api/system/status', r => r.fulfill({ json: status }));
  await p.route('**/api/system/wifi', r => r.fulfill({ json: wifi }));
  return p;
}

async function shot(p, name) {
  await p.waitForTimeout(400);
  await p.screenshot({ path: `${out}/${name}.png` });
  console.log('shot', name);
}

for (const size of Object.keys(sizes)) {
  for (const lang of ['en', 'hi']) {
    const p = await page(size, lang);
    await p.goto(base + '/');
    await p.waitForSelector('.k-bar');
    await shot(p, `home-${lang}-${size}`);

    // Books, through the tile (no page load).
    await p.click('a[href="/books/"]');
    await p.waitForSelector('.bk-spine, .bk-empty', { timeout: 20000 });
    await shot(p, `books-${lang}-${size}`);
    const loads = await p.evaluate(() => performance.getEntriesByType('navigation').length);
    if (loads !== 1) problems.push(`[${size} ${lang}] opening books reloaded the page`);

    if (await p.$('.bk-spine')) {
      await p.fill('#bk-q', 'what is a map');
      await p.click('#bk-go');
      await p.waitForSelector('.bk-hit, .bk-empty', { timeout: 120000 });
      await shot(p, `search-${lang}-${size}`);
      const hit = await p.$('.bk-hit a');
      if (hit) {
        await hit.click();
        await p.waitForFunction(() => document.querySelector('#rd-canvas')?.width > 0 || /\S/.test(document.querySelector('#rd-status')?.textContent || ''), null, { timeout: 60000 });
        await p.waitForTimeout(1500);
        await shot(p, `reader-${lang}-${size}`);
        const st = await p.textContent('#rd-status');
        if (st.trim()) problems.push(`[${size} ${lang}] reader: ${st}`);
      } else problems.push(`[${size} ${lang}] search found nothing`);
    }
    if (size === 'desktop') {
      await p.click('[data-k="home"]');
      await p.click('[data-k="wifi"]');
      await shot(p, `wifi-${lang}`);
      await p.keyboard.press('Escape');
      await p.click('[data-k="power"]');
      await p.click('[data-act="poweroff"]');
      await shot(p, `power-dialog-${lang}`);
      await p.keyboard.press('Escape');
      await p.goto(base + '/ask/');
      await p.waitForSelector('#soon-title');
      await shot(p, `soon-${lang}`);
    }
    await p.context().close();
  }
}
// A fresh release image: no books. The Books screen offers to get them; job states are mocked for the pictures, then
// the demo book's PDFs are imported for real and indexed in the browser, and searched.
if (fresh) {
  const job = (state, extra = {}) => ({ state, classes: [6], file: 'fecu103.pdf', done: 2, total: 14, failed: 0, bytes_done: 9e6, bytes: 40e6, ...extra });
  for (const size of Object.keys(sizes)) {
    for (const lang of ['en', 'hi']) {
      const p = await page(size, lang);
      await p.goto(fresh + '/books/');
      await p.waitForSelector('.gb', { timeout: 20000 });
      await shot(p, `getbooks-${lang}-${size}`);
      if (size !== 'desktop') { await p.context().close(); continue; }
      for (const [name, j] of [['downloading', job('downloading')], ['challenge', job('challenge', { open_url: 'https://ncert.nic.in/textbook.php' })], ['offline', job('offline')]]) {
        await p.route('**/api/books/status', async r => {
          const real = await (await r.fetch()).json();
          await r.fulfill({ json: { ...real, job: j } });
        });
        await p.reload();
        await p.waitForSelector('.gb-status p', { timeout: 10000 });
        await shot(p, `getbooks-${name}-${lang}`);
        await p.unroute('**/api/books/status');
      }
      await p.context().close();
    }
  }
  // Import the demo PDFs as a user would (file picker), then wait for the background indexer.
  const p = await page('desktop', 'en');
  await p.goto(fresh + '/books/');
  await p.waitForSelector('.gb [data-import]');
  const files = readdirSync(demoPdf).filter(f => f.startsWith('demo1')).map(f => `${demoPdf}/${f}`);
  await p.setInputFiles('.gb [data-import]', files);
  await shot(p, 'getbooks-importing-en');
  try {
    await p.waitForSelector('.bk-spine', { timeout: 300000 });
    await shot(p, 'getbooks-indexed-en');
    await p.fill('#bk-q', 'what is a map');
    await p.click('#bk-go');
    await p.waitForSelector('.bk-hit, .bk-empty', { timeout: 120000 });
    await shot(p, 'getbooks-search-en');
    if (!(await p.$('.bk-hit'))) problems.push('[fresh] search over the books indexed on the device found nothing');
  } catch (e) {
    await shot(p, 'getbooks-failed-en');
    problems.push(`[fresh] indexing in the browser did not finish: ${e.message.split('\n')[0]}`);
  }
  await p.context().close();
}
await browser.close();
writeFileSync(`${out}/problems.txt`, problems.join('\n') + '\n');
console.log(problems.length ? problems.join('\n') : 'no problems');
process.exit(problems.length ? 1 : 0);
