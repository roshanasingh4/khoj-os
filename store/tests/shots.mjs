// Screenshots of Khoj Apps in headless Chromium, against the real backend with a fake Flatpak worker and fake
// policyd and requests services (fakes.py). Runs in GitHub Actions only.
//   node shots.mjs <store url> <fakes dir> <out dir>
// Fails on console errors, failed requests, horizontal overflow, and axe violations (serious or critical).
import { chromium } from 'playwright';
import AxeBuilder from '@axe-core/playwright';
import { mkdirSync, writeFileSync, readFileSync } from 'node:fs';

const [base = 'http://127.0.0.1:8747', fakes = '/tmp/fakes', out = 'out'] = process.argv.slice(2);
mkdirSync(out, { recursive: true });
const problems = [];
const browser = await chromium.launch();

const setState = patch => {
  const p = `${fakes}/state.json`;
  const s = JSON.parse(readFileSync(p, 'utf8'));
  writeFileSync(p, JSON.stringify({ ...s, ...patch, policy: { ...s.policy, ...(patch.policy || {}) } }));
};
const answer = (app, state) => fetch('http://127.0.0.1:8748/test/answer', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ app, state }) });

async function page({ lang = 'en', theme = 'light', w = 1366, h = 768 } = {}) {
  const ctx = await browser.newContext({ viewport: { width: w, height: h }, locale: lang === 'hi' ? 'hi-IN' : 'en-IN', colorScheme: theme });
  await ctx.addInitScript(([l, t]) => { localStorage.setItem('khoj.lang', l); localStorage.setItem('khoj.theme', t); }, [lang, theme]);
  const p = await ctx.newPage();
  const tag = `[${lang} ${theme} ${w}]`;
  p.on('console', m => { if (m.type() === 'error' && !/Failed to load resource/.test(m.text())) problems.push(`${tag} console: ${m.text()}`); });
  p.on('pageerror', e => problems.push(`${tag} page error: ${e.message}`));
  p.on('response', r => {
    const u = new URL(r.url());
    // A wrong PIN is refused on purpose; /api/system/* is the system bar's, answered by the fake khoj-web.
    // khoj-os.js also tries khoj-web's classroom hook, which the store does not serve (the import is optional).
    if (u.pathname === '/classroom/hook.js') return;
    if (r.status() >= 400 && !p.expectFail?.(u, r.status())) problems.push(`${tag} ${r.status()} ${u.pathname}`);
  });
  return p;
}

async function shot(p, name, { full = false, axe = false } = {}) {
  await p.evaluate(() => document.fonts.ready);
  await p.waitForTimeout(500);
  const over = await p.evaluate(() => {
    const m = document.querySelector('#st-main');
    return Math.max(document.documentElement.scrollWidth - innerWidth, m ? m.scrollWidth - m.clientWidth : 0);
  });
  if (over > 1) problems.push(`${name}: ${over}px horizontal overflow`);
  if (full) {
    // The main column scrolls, not the page: make it as tall as its content for a full-page picture.
    await p.addStyleTag({ content: '.st-app{height:auto!important;overflow:visible!important}.st-main{overflow:visible!important}' });
  }
  await p.screenshot({ path: `${out}/${name}.png`, fullPage: full });
  if (full) await p.evaluate(() => document.querySelectorAll('style').forEach(s => s.textContent.includes('.st-app{height:auto') && s.remove()));
  if (axe) {
    const r = await new AxeBuilder({ page: p }).disableRules(['region']).analyze();
    for (const v of r.violations.filter(v => v.impact === 'serious' || v.impact === 'critical')) {
      problems.push(`${name}: axe ${v.id}: ${v.nodes.slice(0, 3).map(n => n.target.join(' ')).join(', ')}`);
    }
  }
  console.log('shot', name);
}

const run = async (name, fn) => {
  try { await fn(); } catch (e) { problems.push(`${name}: ${e.message.split('\n')[0]}`); }
};
const ready = p => p.waitForSelector('.st-page .k-h1, .st-page .st-empty');

// 1. Installing needs a guardian (the default for a child's computer).
setState({ policy: { install_allowed: false, allowed_apps: [] } });
for (const lang of ['en', 'hi']) {
  for (const theme of ['light', 'dark']) {
    await run(`home ${lang} ${theme}`, async () => {
      const p = await page({ lang, theme });
      await p.goto(base + '/'); await ready(p);
      await shot(p, `home-${lang}-${theme}`, { axe: theme === 'light' });
      if (theme === 'light') await shot(p, `home-${lang}-full`, { full: true });
    });
  }
  await run(`category ${lang}`, async () => {
    const p = await page({ lang });
    await p.goto(base + '/c/maths'); await ready(p);
    await shot(p, `maths-${lang}`);
    await p.goto(base + '/c/khoj'); await ready(p);
    await shot(p, `made-by-khoj-${lang}`);
  });
  await run(`app ${lang}`, async () => {
    const p = await page({ lang });
    await p.goto(base + '/app/org.stellarium.Stellarium'); await ready(p);
    await shot(p, `app-stellarium-${lang}`, { axe: lang === 'en' });
    await shot(p, `app-stellarium-${lang}-full`, { full: true });
  });
}

await run('ask guardian', async () => {
  const p = await page();
  await p.goto(base + '/app/org.tuxpaint.Tuxpaint'); await ready(p);
  await p.click('[data-act="ask"]');
  await p.waitForSelector('dialog[open]');
  await shot(p, 'ask-dialog-en');
  await p.click('dialog[open] button[value="send"]');
  await p.waitForSelector('.st-act-state--asked');
  await shot(p, 'asked-en');
  // The guardian at the computer: the PIN dialog, a wrong PIN.
  p.expectFail = (u, s) => u.pathname === '/v1/install' && s === 403;
  await p.click('[data-act="pin"]');
  await p.waitForSelector('dialog[open] input[type="password"]');
  await p.fill('dialog[open] input[type="password"]', '1111');
  await shot(p, 'pin-dialog-en');
  await p.click('dialog[open] button[type="submit"]');
  // A wrong PIN keeps the dialog open and says what to do next.
  await p.waitForSelector('dialog[open] #st-pin-err:not(:empty)');
  await shot(p, 'pin-wrong-en');
  await p.click('dialog[open] button[value="cancel"]');
  await p.goto(base + '/requests'); await ready(p);
  await shot(p, 'requests-en');
});

await run('approved installs', async () => {
  // The parent says yes on their phone: the store sees it at its next sync and installs.
  await answer('org.tuxpaint.Tuxpaint', 'approved');
  const p = await page();
  await p.goto(base + '/app/org.tuxpaint.Tuxpaint'); await ready(p);
  await p.waitForSelector('.st-progress', { timeout: 20000 });
  // Not waitForFunction: the page's CSP has no 'unsafe-eval'.
  for (let i = 0; i < 80; i++) {
    const v = await p.locator('.st-progress [aria-valuenow]').getAttribute('aria-valuenow').catch(() => '0');
    if (+v > 25) break;
    await p.waitForTimeout(250);
  }
  await shot(p, 'installing-en');
  await p.goto(base + '/'); await ready(p);
  await shot(p, 'installing-tray-en');
  await p.waitForSelector('.k-toast', { timeout: 30000 });
  await shot(p, 'installed-toast-en');
});

// 2. The guardian allows installs.
setState({ policy: { install_allowed: true } });
for (const lang of ['en', 'hi']) {
  await run(`allowed ${lang}`, async () => {
    const p = await page({ lang });
    await p.goto(base + '/app/org.kde.kbruch'); await ready(p);
    await shot(p, `app-allowed-${lang}`);
    await p.goto(base + '/app/org.tuxpaint.Tuxpaint'); await ready(p);
    await shot(p, `app-installed-${lang}`);
    await p.goto(base + '/installed'); await ready(p);
    await shot(p, `installed-${lang}`);
    await p.goto(base + '/offline'); await ready(p); await p.waitForLoadState('networkidle');
    await shot(p, `offline-${lang}`);
  });
}
await run('remove', async () => {
  const p = await page();
  await p.goto(base + '/app/org.tuxpaint.Tuxpaint'); await ready(p);
  await p.click('[data-act="remove"]');
  await p.waitForSelector('dialog[open]');
  await shot(p, 'remove-dialog-en');
  await p.keyboard.press('Escape');
});
await run('search', async () => {
  const p = await page();
  await p.goto(base + '/'); await ready(p);
  await p.fill('#st-q', 'star');
  await p.waitForURL(/\/search\?q=star/);
  await ready(p);
  await shot(p, 'search-en');
});

// 3. Exam mode, and the netbook screen.
setState({ policy: { exam_mode: true } });
await run('exam', async () => {
  const p = await page();
  await p.goto(base + '/app/org.kde.kig'); await ready(p);
  await shot(p, 'exam-mode-en');
});
setState({ policy: { exam_mode: false, install_allowed: false } });
for (const lang of ['en', 'hi']) {
  await run(`netbook ${lang}`, async () => {
    const p = await page({ lang, w: 1024, h: 600 });
    await p.goto(base + '/'); await ready(p);
    await shot(p, `netbook-home-${lang}`);
    await p.goto(base + '/app/org.geogebra.GeoGebra'); await ready(p);
    await shot(p, `netbook-app-${lang}`);
  });
}

await browser.close();
writeFileSync(`${out}/problems.txt`, problems.join('\n') + '\n');
if (problems.length) {
  console.error(problems.join('\n'));
  process.exit(1);
}
console.log('no problems');
