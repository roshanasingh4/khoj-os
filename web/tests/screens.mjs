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
const impactDays = [];   // what the books screen posted to the fleet agent (mocked: the school opted in)
const browser = await chromium.launch();

async function page(size, lang) {
  const ctx = await browser.newContext({ viewport: sizes[size], deviceScaleFactor: 1, locale: lang === 'hi' ? 'hi-IN' : 'en-IN' });
  await ctx.addInitScript(l => localStorage.setItem('khoj.lang', l), lang);
  const p = await ctx.newPage();
  p.on('console', m => { if (m.type() === 'error') problems.push(`[${size} ${lang}] console: ${m.text()}`); });
  p.on('pageerror', e => problems.push(`[${size} ${lang}] page error: ${e.message}`));
  await p.route('**/api/system/status', r => r.fulfill({ json: status }));
  await p.route('**/api/system/wifi', r => r.fulfill({ json: wifi }));
  await p.route('**/api/a11y/v1/screen-reader', r => r.fulfill({ json: { enabled: false, running: false, available: true, keyboard_monitor: false } }));
  await p.route('**/api/tts/v1/voices/install', r => r.fulfill({ status: 202, json: { id: 'voice', state: 'queued' } }));
  await p.route('**/api/fleet/v1/impact', r => r.fulfill({ json: { opt_in: true, school: 'TEST' } }));
  await p.route('**/api/fleet/v1/impact/day', r => { impactDays.push(r.request().postDataJSON()); r.fulfill({ status: 204, body: '' }); });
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

    if (await p.$('.bk-spine') && size === 'desktop' && lang === 'en') {
      // A book's chapter list: "Chapter 1: Title", never the number twice ("Chapter 1: 1. Title").
      await p.click('.bk-spine');
      await p.waitForSelector('.bk-chapter');
      await shot(p, 'book-chapters-en');
      for (const c of await p.$$eval('.bk-chapter', els => els.map(e => e.textContent.trim())))
        if (/^Chapter (\d+):\s*(?:chapter\s*)?\1\b/i.test(c)) problems.push(`[books] chapter number shown twice: ${c}`);
      await p.click('[data-back]');
      await p.waitForSelector('.bk-spine');
    }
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
        if (size === 'desktop' && lang === 'en') {
          for (let i = 0; i < 40 && !(await p.$eval('#rd-next', b => b.disabled || b.querySelector('.rd-edge').textContent !== '')); i++) await p.click('#rd-next');
          await p.waitForTimeout(800);
          await shot(p, 'reader-last-page-en');
          const label = (await p.textContent('#rd-next')).trim();
          if (!label) problems.push('[reader] the last page has no "Next chapter" or "End of book" label');
          // Closing the reader sends the day's books totals (counts only) to the fleet agent.
          await p.evaluate(() => window.KhojOS.go('/books/'));
          await p.waitForTimeout(1500);
          const day = impactDays.at(-1);
          if (!day || !(day.books?.opened >= 1) || !/^\d{4}-\d{2}-\d{2}$/.test(day.date) || Object.keys(day).sort().join() !== 'books,date' ||
              Object.keys(day.books).sort().join() !== 'minutes,opened') problems.push(`[impact] books day totals: ${JSON.stringify(impactDays)}`);
        }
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
      if (lang === 'en') {
        // The language picker: eight languages, each in its own script; then the home in Tamil.
        await p.click('[data-k="lang"]');
        await shot(p, 'lang-picker');
        await p.click('[data-lang="ta"]');
        await p.waitForFunction(() => document.documentElement.lang === 'ta');
        await shot(p, 'home-ta');
        await p.click('[data-k="lang"]');
        await p.click('[data-lang="en"]');
        await p.waitForFunction(() => document.documentElement.lang === 'en');
      }
      await p.goto(base + '/ask/');
      await p.waitForSelector('#soon-title');
      await shot(p, `soon-${lang}`);
    }
    await p.context().close();
  }
}
// Desktop session: an app window of the desktop shell, in the dark theme: no in-page bar, the app's own title.
{
  const ctx = await browser.newContext({ viewport: sizes.desktop, deviceScaleFactor: 1, colorScheme: 'dark' });
  const p = await ctx.newPage();
  p.on('pageerror', e => problems.push(`[desktop session] page error: ${e.message}`));
  await p.route('**/api/system/status', r => r.fulfill({ json: status }));
  await p.goto(base + '/books/?khoj-session=desktop');
  await p.waitForSelector('.bk-spine, .gb, .bk-empty', { timeout: 20000 });
  await shot(p, 'desktop-session-books-dark');
  if (await p.$('.k-bar')) problems.push('[desktop session] the page drew its own system bar');
  if ((await p.title()) !== 'Books') problems.push(`[desktop session] title is ${JSON.stringify(await p.title())}`);
  await p.evaluate(() => window.KhojOS.go('/'));
  await p.waitForTimeout(300);
  if (await p.$('.k-bar')) problems.push('[desktop session] the bar came back after navigating');
  await ctx.close();
}

// The parent's remote controls and per-app limits, as the child sees them (mocked policyd answers).
{
  const p = await page('desktop', 'en');
  const focus = [];
  let limitDone = false;
  await p.route('**/api/policyd/v1/focus', r => {
    const b = r.request().postDataJSON();
    focus.push(b);
    const done = limitDone && b.app === 'khoj-books';
    r.fulfill({ json: { app: b.app, allowed: !done, reason: done ? 'app_limit' : null, minutes_left: b.app ? (done ? 0 : 4) : null, warning: !!b.app && !done } });
  });
  await p.route('**/api/policyd/v1/state', async r => {
    const j = await (await r.fetch()).json().catch(() => ({}));
    r.fulfill({ json: { ...j, onboarded: true, now_allowed: true, internet_paused: true,
      events: [{ kind: 'time_added', at: new Date().toISOString(), minutes: 15 }] } });
  });
  await p.goto(base + '/');
  await p.waitForSelector('.k-bar [data-k-paused]:not([hidden])', { timeout: 10000 }).catch(() => problems.push('[remote] no "Internet paused" pill'));
  const toastsText = async () => (await p.$('.k-toasts')) ? p.textContent('.k-toasts') : '';
  await p.waitForTimeout(800);
  let tt = await toastsText();
  if (!tt.includes('paused the internet')) problems.push(`[remote] no internet-paused notice: ${JSON.stringify(tt)}`);
  if (!tt.includes('added 15 minutes')) problems.push(`[remote] no time-added notice: ${JSON.stringify(tt)}`);
  await shot(p, 'remote-paused-added-en');
  await p.evaluate(() => window.KhojOS.go('/books/'));
  await p.waitForTimeout(1200);
  if (!focus.some(b => b.source === 'shell' && b.app === 'khoj-books')) problems.push(`[focus] opening books did not report khoj-books: ${JSON.stringify(focus)}`);
  tt = await toastsText();
  if (!tt.includes('Books: 4 minutes left today')) problems.push(`[focus] no per-app warning: ${JSON.stringify(tt)}`);
  await shot(p, 'focus-warning-en');
  // The limit is used up: the shell goes home and says why.
  limitDone = true;
  await p.evaluate(() => window.KhojOS.go('/'));
  await p.waitForTimeout(300);
  await p.evaluate(() => window.KhojOS.go('/books/'));
  await p.waitForTimeout(1500);
  if (new URL(p.url()).pathname !== '/') problems.push(`[focus] the shell stayed on ${p.url()} after allowed: false`);
  if (!focus.some(b => b.app === null)) problems.push('[focus] home was not reported as null');
  await shot(p, 'focus-done-en');
  await p.context().close();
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
  const freshLog = [];
  p.on('console', m => freshLog.push(`${m.type()}: ${m.text()}`));
  p.on('worker', w => freshLog.push(`worker started: ${w.url()}`));
  await p.goto(fresh + '/books/');
  await p.waitForSelector('.gb [data-import]');
  const files = readdirSync(demoPdf).filter(f => f.startsWith('demo1')).map(f => `${demoPdf}/${f}`);
  await p.setInputFiles('.gb [data-import]', files);
  await shot(p, 'getbooks-importing-en');
  try {
    // The shelf shows the imported books at once (readable now); search follows when the indexer is done.
    await p.waitForSelector('.bk-spine', { timeout: 30000 });
    await shot(p, 'getbooks-shelf-early-en');
    await p.waitForSelector('#bk-q:not([disabled])', { timeout: 300000 });
    await shot(p, 'getbooks-indexed-en');
    await p.fill('#bk-q', 'what is a map');
    await p.click('#bk-go');
    // [data-allbooks] is drawn only with search results (hits or "nothing found").
    await p.waitForSelector('[data-allbooks]', { timeout: 120000 });
    await shot(p, 'getbooks-search-en');
    if (!(await p.$('.bk-hit'))) problems.push('[fresh] search over the books indexed on the device found nothing');
    await p.click('[data-allbooks]');
    await p.waitForSelector('.bk-spine', { timeout: 5000 }).catch(() => problems.push('[fresh] "All books" did not go back to the shelf'));
  } catch (e) {
    await shot(p, 'getbooks-failed-en');
    problems.push(`[fresh] indexing in the browser did not finish: ${e.message.split('\n')[0]}`);
  }
  writeFileSync(`${out}/fresh-console.txt`, freshLog.join('\n') + '\n');
  await p.context().close();
}
await browser.close();
writeFileSync(`${out}/problems.txt`, problems.join('\n') + '\n');
console.log(problems.length ? problems.join('\n') : 'no problems');
process.exit(problems.length ? 1 : 0);
