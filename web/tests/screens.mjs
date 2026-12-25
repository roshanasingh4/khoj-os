// Screenshots of the shell in headless Chromium, served by the real khoj-web. Runs in GitHub Actions only.
//   node screens.mjs <base url> <out dir>
// /api/system/status is answered with a fixture (the runner has no Wi-Fi or battery); policyd is a fake.
import { chromium } from 'playwright';
import { mkdirSync, writeFileSync } from 'node:fs';

const [base = 'http://127.0.0.1:8730', out = 'out'] = process.argv.slice(2);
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
await browser.close();
writeFileSync(`${out}/problems.txt`, problems.join('\n') + '\n');
console.log(problems.length ? problems.join('\n') : 'no problems');
process.exit(problems.length ? 1 : 0);
