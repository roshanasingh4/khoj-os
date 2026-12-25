// Screenshots of the safety screens in headless Chromium, served by the real khoj-web with a fake policyd.
// Runs in GitHub Actions only.   node screens.mjs <khoj-web url> <out dir>
import { chromium } from 'playwright';
import { mkdirSync, writeFileSync } from 'node:fs';

const [base = 'http://127.0.0.1:8730', out = 'out'] = process.argv.slice(2);
mkdirSync(out, { recursive: true });
const sizes = { desktop: { width: 1366, height: 768 }, phone: { width: 390, height: 844 } };
const status = { network: { state: 'connected', kind: 'wifi', ssid: 'Home Wi-Fi', strength: 72 }, battery: null,
  volume: { percent: 60, muted: false }, power: { can_poweroff: true, can_reboot: true } };

const shots = [
  ['warn-upi-pin', '/safety/warn/#k=upi_pin&h=pm-scholarship-2026.online&t=1-2-3-4&l=1', ['en', 'hi']],
  ['warn-otp', '/safety/warn/#k=otp&h=kyc-update-help.in&t=1-2-3-5&l=1', ['en']],
  ['warn-card', '/safety/warn/#k=card&h=refund-desk.shop&t=1-2-3-6&l=1', ['hi']],
  ['warn-bank', '/safety/warn/#k=bank&h=cashback-now.example&t=1-2-3-7&l=0', ['en']],
  ['warn-aadhaar-otp', '/safety/warn/#k=otp,aadhaar&h=free-laptop-yojana.co&t=1-2-3-8&l=1', ['en', 'hi']],
  ['blocked-gambling', '/safety/blocked/#h=1xbet.com', ['en', 'hi']],
  ['blocked-adult', '/safety/blocked/#h=adult.example', ['en']],
  ['blocked-malware', '/safety/blocked/#h=malware.example', ['hi']],
  ['blocked-phishing', '/safety/blocked/#h=phish.example', ['en']],
  ['blocked-unknown', '/safety/blocked/#h=offline-site.example', ['en']],
  ['blocked-rules', '/safety/blocked/#h=games.example&e=ERR_BLOCKED_BY_ADMINISTRATOR', ['en', 'hi']],
  ['check-official', '/safety/check/#h=scholarships.gov.in', ['en', 'hi']],
  ['check-lookalike', '/safety/check/#h=nsp-scholarship-gov.online', ['en', 'hi']],
  ['check-unknown', '/safety/check/#h=example.com', ['en']],
  ['help', '/safety/help/', ['en', 'hi']],
  ['calm', '/safety/calm/#a=0123abcd', ['en', 'hi']],
];
const phone = [['warn-upi-pin', 'hi'], ['help', 'en'], ['check-lookalike', 'en'], ['blocked-gambling', 'en']];

const problems = [];
const browser = await chromium.launch();
async function shoot(name, path, lang, size) {
  const ctx = await browser.newContext({ viewport: sizes[size], deviceScaleFactor: 1, locale: lang === 'hi' ? 'hi-IN' : 'en-IN' });
  await ctx.addInitScript(l => localStorage.setItem('khoj.lang', l), lang);
  await ctx.route('**/api/system/**', r => r.fulfill({ json: r.request().url().includes('/status') ? status : {} }));
  const p = await ctx.newPage();
  p.on('console', m => { if (m.type() === 'error') problems.push(`[${name} ${lang} ${size}] console: ${m.text()}`); });
  p.on('pageerror', e => problems.push(`[${name} ${lang} ${size}] error: ${e.message}`));
  await p.goto(base + path);
  await p.waitForLoadState('networkidle');
  await p.waitForFunction(() => document.querySelector('h1')?.textContent.trim(), null, { timeout: 5000 })
    .catch(() => problems.push(`[${name} ${lang}] no heading text`));
  // Strings that fell through to their key (missing translations) show up as "x.y" in the page.
  const keys = await p.evaluate(() => [...document.querySelectorAll('[data-i18n]')].map(e => e.textContent).filter(s => /^[a-z]\.[a-z0-9.]+$/i.test(s)));
  if (keys.length) problems.push(`[${name} ${lang}] untranslated: ${keys.join(', ')}`);
  if (lang === 'hi') {
    const title = await p.textContent('h1');
    if (!/[\u0900-\u097F]/.test(title)) problems.push(`[${name} hi] heading is not in Hindi: ${title}`);
  }
  await p.waitForTimeout(300);
  await p.screenshot({ path: `${out}/${name}-${lang}-${size}.png`, fullPage: true });
  await ctx.close();
}
for (const [name, path, langs] of shots) for (const lang of langs) await shoot(name, path, lang, 'desktop');
for (const [name, lang] of phone) await shoot(name, shots.find(s => s[0] === name)[1], lang, 'phone');
await browser.close();
writeFileSync(`${out}/problems.txt`, problems.join('\n') + '\n');
if (problems.length) { console.error(problems.join('\n')); process.exit(1); }
console.log(`screenshots in ${out}`);
