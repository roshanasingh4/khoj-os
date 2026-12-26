// Screenshots of the shell in headless Chromium, served by the real khoj-web. Runs in GitHub Actions only.
//   node screens.mjs <base url> <out dir>
// /api/system/status is answered with a fixture (the runner has no Wi-Fi or battery); policyd is a fake.
import { chromium } from 'playwright';
import { mkdirSync, readdirSync, renameSync, rmSync, writeFileSync } from 'node:fs';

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

async function page(size, lang, viewport = sizes[size]) {
  const ctx = await browser.newContext({ viewport, deviceScaleFactor: 1, locale: lang === 'hi' ? 'hi-IN' : 'en-IN' });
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
  let noticePolls = 0;
  p.on('request', r => { if (r.url().includes('/api/system/notifications')) noticePolls++; });
  await p.goto(base + '/books/?khoj-session=desktop');
  await p.waitForSelector('.bk-spine, .gb, .bk-empty', { timeout: 20000 });
  await shot(p, 'desktop-session-books-dark');
  if (await p.$('.k-bar')) problems.push('[desktop session] the page drew its own system bar');
  if ((await p.title()) !== 'Books') problems.push(`[desktop session] title is ${JSON.stringify(await p.title())}`);
  await p.evaluate(() => window.KhojOS.go('/'));
  await p.waitForTimeout(300);
  if (await p.$('.k-bar')) problems.push('[desktop session] the bar came back after navigating');
  await p.waitForTimeout(2500);
  if (noticePolls) problems.push(`[desktop session] the page asked for system notices (${noticePolls}); khoj-shell shows them`);
  await ctx.close();
}

// Lab notices: files in a folder of the test's own, as lab/ writes /run/khoj-notify/ (a temporary name, then a
// rename), listed by the real khoj-web (-notify-dir) and shown by the kiosk home, at 1024x600.
const notifyDir = process.env.KHOJ_NOTIFY_DIR;
if (notifyDir) {
  mkdirSync(notifyDir, { recursive: true });
  const put = n => {
    writeFileSync(`${notifyDir}/.${n.id}.tmp`, JSON.stringify(n));
    renameSync(`${notifyDir}/.${n.id}.tmp`, `${notifyDir}/${n.id}.json`);
  };
  const clear = () => { for (const f of readdirSync(notifyDir)) rmSync(`${notifyDir}/${f}`, { force: true }); };
  const ups = () => ({ id: 'ups-power', kind: 'warn', title: { en: 'Running on battery', hi: 'बैटरी पर चल रहा है' },
    body: { en: 'The power is off. Save your work now.', hi: 'बिजली चली गई है। अपना काम अभी सहेज लें।' },
    created: new Date().toISOString(), timeout_ms: 0 });
  // No Hindi body: the Hindi screen shows the English one.
  const usb = { id: 'usb-sync', kind: 'info', title: { en: 'My work is copied', hi: 'My work कॉपी हो गया' },
    body: { en: 'You can remove the USB stick now.' }, created: new Date().toISOString(), timeout_ms: 5000 };
  const T = { en: { ups: 'Running on battery', usb: 'My work is copied' }, hi: { ups: 'बैटरी पर चल रहा है', usb: 'My work कॉपी हो गया' } };
  for (const lang of ['en', 'hi']) {
    const tag = `[notices ${lang}]`;
    clear();
    put(ups());
    // Half written (the writer was cut off) and a temporary file: never shown.
    writeFileSync(`${notifyDir}/disk-check.json`, '{"id":"disk-check","kind":"info","title":{"en":"Checking the di');
    writeFileSync(`${notifyDir}/.saving-work.tmp`, JSON.stringify({ id: 'saving-work', title: { en: 'Saving your work' } }));
    const p = await page('lab', lang, { width: 1024, height: 600 });
    await p.goto(base + '/');
    await p.waitForSelector('.k-bar');
    const sel = id => `.k-toast[data-notice="${id}"]`;
    const count = id => p.locator(sel(id)).count();
    await p.waitForSelector(sel('ups-power'), { timeout: 8000 }).catch(() => problems.push(`${tag} ups-power not shown`));
    put(usb);
    await p.waitForSelector(sel('usb-sync'), { timeout: 5000 }).catch(() => problems.push(`${tag} usb-sync not shown`));
    const text = async id => ((await p.$(sel(id))) ? (await p.textContent(sel(id))).trim() : '');
    if (!(await text('ups-power')).includes(T[lang].ups)) problems.push(`${tag} ups-power not in the language: ${await text('ups-power')}`);
    if (!(await text('usb-sync')).includes(T[lang].usb)) problems.push(`${tag} usb-sync title: ${await text('usb-sync')}`);
    if (!(await text('usb-sync')).includes('You can remove the USB stick now.')) problems.push(`${tag} usb-sync body did not fall back to English`);
    if (await p.$('.k-toast:has-text("Checking the di"), .k-toast:has-text("Saving your work")')) problems.push(`${tag} a half-written or temporary file was shown`);
    // The design rules: no side stripe, Noto fonts, 44 px close buttons, inside a 1024x600 screen.
    const look = await p.$$eval('.k-toast[data-notice]', els => els.map(el => {
      const cs = getComputedStyle(el), r = el.getBoundingClientRect(), b = el.querySelector('button').getBoundingClientRect();
      return { left: cs.borderLeftWidth, ff: getComputedStyle(el.querySelector('.k-toast-title')).fontFamily,
        lang: el.querySelector('.k-toast-title').lang, box: [r.left, r.top, r.right, r.bottom], btn: [b.width, b.height],
        scroll: el.scrollWidth <= el.clientWidth };
    }));
    for (const l of look) {
      if (parseFloat(l.left) > 0) problems.push(`${tag} a toast has a side border (${l.left})`);
      if (!/Noto/.test(l.ff)) problems.push(`${tag} toast font is ${l.ff}`);
      if (l.btn[0] < 44 || l.btn[1] < 44) problems.push(`${tag} close button is ${l.btn.join('x')}`);
      if (l.box[0] < 0 || l.box[2] > 1024 || l.box[3] > 600 || !l.scroll) problems.push(`${tag} toast does not fit 1024x600: ${l.box}`);
    }
    if (lang === 'hi' && look[0]?.lang !== 'hi') problems.push(`${tag} the Hindi title is not marked lang=hi`);
    await shot(p, `notices-${lang}-1024x600`);
    // Shown once per id and created, however often the shell asks.
    await p.waitForTimeout(2500);
    if ((await count('ups-power')) !== 1) problems.push(`${tag} ups-power shown ${await count('ups-power')} times`);
    // timeout_ms 5000: it goes by itself, and does not come back while its file is still there.
    await p.waitForSelector(sel('usb-sync'), { state: 'detached', timeout: 6000 }).catch(() => problems.push(`${tag} usb-sync did not time out`));
    await p.waitForTimeout(2500);
    if (await count('usb-sync')) problems.push(`${tag} usb-sync came back after its timeout`);
    // timeout_ms 0: up until the file goes, then taken away.
    if ((await count('ups-power')) !== 1) problems.push(`${tag} ups-power did not stay up`);
    if (lang === 'en') {
      await p.evaluate(() => window.KhojOS.setLang('hi', false));
      await p.waitForFunction(() => document.querySelector('.k-toast[data-notice="ups-power"]')?.textContent.includes('बैटरी'), null, { timeout: 4000 })
        .catch(() => problems.push(`${tag} ups-power did not follow a language change`));
      await shot(p, 'notices-en-then-hi-1024x600');
      await p.evaluate(() => window.KhojOS.setLang('en', false));
    }
    if (lang === 'en') {
      // An app framed inside the home leaves the notices to the home: one toast, none in the frame. On saving-work
      // the home and its frames are asked to save (a UPS with an empty battery).
      await p.evaluate(() => new Promise(done => {
        const f = document.createElement('iframe');
        f.src = '/books/'; f.style.cssText = 'position:fixed;left:0;bottom:0;width:600px;height:300px';
        f.onload = done; document.body.append(f);
      }));
      const frame = p.frames().find(f => f !== p.mainFrame() && f.url().includes('/books/'));
      await frame.evaluate(() => { window.__saves = 0; addEventListener('message', e => { if (e.data?.type === 'khoj:save') window.__saves++; }); });
      await p.evaluate(() => { window.__saves = 0; addEventListener('message', e => { if (e.data?.type === 'khoj:save') window.__saves++; }); });
      put({ id: 'saving-work', kind: 'error', title: { en: 'Saving your work', hi: 'तुम्हारा काम सहेजा जा रहा है' },
        body: { en: 'The computer will turn off in a few seconds.' }, created: new Date().toISOString(), timeout_ms: 0 });
      await p.waitForSelector(sel('saving-work'), { timeout: 5000 }).catch(() => problems.push(`${tag} saving-work not shown`));
      await p.waitForTimeout(2500);
      if ((await count('saving-work')) !== 1) problems.push(`${tag} saving-work shown ${await count('saving-work')} times`);
      if (await frame.locator('.k-toast[data-notice]').count()) problems.push(`${tag} the framed page showed notices too`);
      if ((await p.evaluate(() => window.__saves)) !== 1) problems.push(`${tag} the home was not asked to save once`);
      if ((await frame.evaluate(() => window.__saves)) !== 1) problems.push(`${tag} the framed app was not asked to save once`);
      await shot(p, 'notices-saving-work-framed-en-1024x600');
      rmSync(`${notifyDir}/saving-work.json`);
      await p.evaluate(() => document.querySelector('iframe')?.remove());
    }
    rmSync(`${notifyDir}/ups-power.json`);
    await p.waitForSelector(sel('ups-power'), { state: 'detached', timeout: 5000 }).catch(() => problems.push(`${tag} ups-power stayed after its file went`));
    // The same id with a new created is a new notice.
    put(ups());
    await p.waitForSelector(sel('ups-power'), { timeout: 5000 }).catch(() => problems.push(`${tag} a new ups-power was not shown`));
    await p.context().close();
  }
  clear();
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
