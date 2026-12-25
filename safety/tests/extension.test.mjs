// End-to-end test of the Khoj Safety extension in Chromium, with the real khoj-web serving the safety screens and a
// fake policyd. Runs in GitHub Actions only, under xvfb-run (extensions need a headed browser).
//   node extension.test.mjs <khoj-web url> <fake policyd url> <extension dir> <out dir>
// Fixture pages are served on 127.0.0.1:8790 under made-up names (*.test, scholarships.gov.in), which the browser
// maps to 127.0.0.1; blocked-bet.invalid does not resolve, like a name the DNS filter blocks.
import { chromium } from 'playwright';
import { createServer } from 'node:http';
import { readFileSync, mkdirSync, mkdtempSync, existsSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { fileURLToPath } from 'node:url';
import { dirname, join, normalize } from 'node:path';

const [khoj = 'http://127.0.0.1:8730', policyd = 'http://127.0.0.1:8731', extDir, out = 'out-e2e'] = process.argv.slice(2);
const here = dirname(fileURLToPath(import.meta.url));
const fixtures = join(here, 'fixtures');
mkdirSync(out, { recursive: true });

const server = createServer((req, res) => {
  const p = normalize(decodeURIComponent(new URL(req.url, 'http://x').pathname)).replace(/^(\.\.[/\\])+/, '');
  const f = join(fixtures, p);
  if (!f.startsWith(fixtures) || !existsSync(f) || !f.endsWith('.html')) { res.writeHead(404); res.end(); return; }
  res.writeHead(200, { 'Content-Type': 'text/html; charset=utf-8' });
  res.end(readFileSync(f));
}).listen(8790, '127.0.0.1');

const ctx = await chromium.launchPersistentContext(mkdtempSync(join(tmpdir(), 'khoj-e2e-')), {
  headless: false,
  viewport: { width: 1366, height: 768 },
  args: [
    `--disable-extensions-except=${extDir}`, `--load-extension=${extDir}`,
    '--host-resolver-rules=MAP *.test 127.0.0.1, MAP scholarships.gov.in 127.0.0.1, MAP blocked-bet.invalid ~NOTFOUND',
  ],
});
const page = ctx.pages()[0] || await ctx.newPage();
const problems = [];
// The runner has no system API (khoj-web -no-system) and no favicon; any other failed load or error is a problem.
const ignored = u => u.includes('/api/system/') || u.endsWith('/favicon.ico');
page.on('console', m => {
  if (m.type() === 'error' && m.location().url.startsWith(khoj) && !m.text().startsWith('Failed to load resource')) problems.push(`console: ${m.text()}`);
});
page.on('response', r => { if (r.url().startsWith(khoj) && r.status() >= 400 && !ignored(r.url())) problems.push(`${r.status()} ${r.url()}`); });
page.on('pageerror', e => problems.push(`error: ${e.message}`));

let failed = 0, passed = 0;
function check(name, ok, detail = '') {
  console.log(`${ok ? 'ok  ' : 'FAIL'} ${name}${detail ? `: ${detail}` : ''}`);
  ok ? passed++ : failed++;
}
const counts = () => fetch(`${policyd}/_test/counts`).then(r => r.json());
async function waitUrl(prefix, ms = 8000) {
  try { await page.waitForURL(u => u.href.startsWith(prefix), { timeout: ms }); return true; } catch { return false; }
}
async function stays(url, ms = 3500) {
  await page.goto(url);
  await page.waitForTimeout(ms);
  return page.url() === url;
}

// The service worker must be running.
let sw = ctx.serviceWorkers()[0];
if (!sw) sw = await ctx.waitForEvent('serviceworker', { timeout: 10000 }).catch(() => null);
check('extension service worker started', !!sw, sw?.url());

// 1. A scam page asking for a UPI PIN is replaced by the warning screen.
const scam = 'http://scam.test:8790/positive/upi-pin-scholarship.html';
await page.goto(scam);
let ok = await waitUrl(`${khoj}/safety/warn/#`);
check('UPI PIN page opens the warning', ok, page.url().replace(/t=[0-9-]+/, 't=…'));
const hash = new URLSearchParams(new URL(page.url()).hash.slice(1));
check('warning gets kind and host only', hash.get('k') === 'upi_pin' && hash.get('h') === 'scam.test' && hash.get('l') === '1' &&
  !page.url().includes('upi-pin-scholarship'), [...hash.keys()].join(','));
await page.waitForTimeout(800);
await page.screenshot({ path: join(out, 'e2e-warn-upi-pin.png') });
check('warning counted (kind only)', (await counts()).warning >= 1);

// 2. "Continue with a grown-up" returns to the page and does not warn again for that site.
await page.locator('[data-testid="continue"]').waitFor({ state: 'visible', timeout: 4000 }).catch(() => {});
check('continue is offered', await page.locator('[data-testid="continue"]').isVisible());
await page.click('[data-testid="continue"]');
await page.click('.k-dialog .k-btn--primary');
ok = await waitUrl(scam);
check('continue goes back to the page', ok, page.url());
await page.waitForTimeout(3000);
check('no second warning after continue', page.url() === scam, page.url());

// 3. "Go back" leaves the warning; Back does not return to the scam page.
await page.goto('http://shop.test:8790/negative/login.html');
await page.goto('http://other.test:8790/positive/otp-kyc.html');
ok = await waitUrl(`${khoj}/safety/warn/#`);
check('OTP page opens the warning', ok);
await page.click('[data-testid="back"]');
await page.waitForTimeout(1500);
check('go back returns to the page before', page.url() === 'http://shop.test:8790/negative/login.html', page.url());

// 4. Negative pages are left alone.
for (const f of ['article-about-otp-scams', 'login', 'address-pincode', 'aadhaar-linked-mobile', 'textbook-money-chapter']) {
  check(`no warning: ${f}`, await stays(`http://shop.test:8790/negative/${f}.html`));
}

// 5. Official sites: Aadhaar and OTP forms are fine there, a UPI PIN never is.
check('official site Aadhaar form allowed', await stays('http://scholarships.gov.in:8790/positive/aadhaar-scholarship-hindi.html'));
await page.goto('http://scholarships.gov.in:8790/positive/upi-pin-scholarship.html');
check('official site UPI PIN still warns', await waitUrl(`${khoj}/safety/warn/#`));

// 6. A form inside a frame from another site replaces the whole tab.
await page.goto('http://parent.test:8790/frames/payment-frame.html');
ok = await waitUrl(`${khoj}/safety/warn/#`);
check('OTP form in a frame opens the warning', ok, page.url().replace(/t=[0-9-]+/, 't=…'));

// 7. A page fields added late (single-page apps) are still found.
await page.goto('http://late.test:8790/positive/otp-appears-late.html');
check('late OTP field opens the warning', await waitUrl(`${khoj}/safety/warn/#`, 10000));

// 8. A name the DNS filter blocks opens the blocked screen with the category from policyd.
await page.goto('http://blocked-bet.invalid/').catch(() => {});
ok = await waitUrl(`${khoj}/safety/blocked/#`);
check('blocked name opens the blocked screen', ok, page.url());
await page.waitForFunction(() => document.body.dataset.ready, null, { timeout: 5000 }).catch(() => {});
check('blocked screen shows the category', await page.evaluate(() => document.body.dataset.ready) === 'gambling');
await page.screenshot({ path: join(out, 'e2e-blocked-gambling.png') });
check('blocked page counted', (await counts()).blocked >= 1);

// 9. "Something made me uncomfortable": the content is closed, a generic alert goes out, Back stays on the calm screen.
const alertsBefore = (await counts()).alert;
await page.goto(`${khoj}/safety/help/`);
await page.click('[data-testid="uncomfortable"]');
ok = await waitUrl(`${khoj}/safety/calm/#`);
check('uncomfortable opens the calm screen', ok);
await page.waitForFunction(() => document.body.dataset.ready, null, { timeout: 5000 }).catch(() => {});
check('guardian told', await page.evaluate(() => document.body.dataset.ready) === 'sent');
check('one alert counted', (await counts()).alert === alertsBefore + 1);
await page.goBack().catch(() => {});
await page.waitForTimeout(800);
check('back stays on the calm screen', page.url().startsWith(`${khoj}/safety/calm/`), page.url());

check('no console errors on Khoj screens', problems.length === 0, problems.join(' | '));
await ctx.close();
server.close();
console.log(`\n${passed} passed, ${failed} failed`);
process.exit(failed ? 1 : 0);
