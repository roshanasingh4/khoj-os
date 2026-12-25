// Screenshots, PDFs and CSVs of the learning report, from simulated schools (CI only).
// node shots.mjs <out> <name>=<base url> ...   e.g. SIM-A=http://127.0.0.1:8752
import { chromium } from 'playwright';
import { mkdir, writeFile } from 'node:fs/promises';

const [out, ...servers] = process.argv.slice(2);
const schools = Object.fromEntries(servers.map((s) => s.split(/=(.*)/s).slice(0, 2)));
await mkdir(out, { recursive: true });
const results = [];
let failed = 0;
const check = (ok, what) => { results.push(`${ok ? 'ok  ' : 'FAIL'} ${what}`); if (!ok) failed++; };

const browser = await chromium.launch();

async function open(base, { lang = 'en', dark = false, width = 1280, height = 900, term = '' } = {}) {
  const ctx = await browser.newContext({ viewport: { width, height }, colorScheme: dark ? 'dark' : 'light', acceptDownloads: true,
    deviceScaleFactor: width < 600 ? 2 : 1 });
  await ctx.addInitScript((l) => localStorage.setItem('khoj.lang', l), lang);
  const page = await ctx.newPage();
  const errors = [];
  page.on('console', (m) => { if (m.type() === 'error') errors.push(m.text()); });
  page.on('pageerror', (e) => errors.push(String(e)));
  // Nothing may be fetched from anywhere but the hub.
  const origin = new URL(base).origin;
  await page.route('**/*', (r) => (r.request().url().startsWith(origin) || r.request().url().startsWith('blob:') ? r.continue() : r.abort()));
  await page.goto(`${base}/impact/${term ? `?term=${term}` : ''}`);
  await page.waitForSelector('main:not([aria-busy])');
  return { ctx, page, errors };
}

async function shot(name, base, opts) {
  const { ctx, page, errors } = await open(base, opts);
  await page.screenshot({ path: `${out}/${name}.png`, fullPage: true });
  const sig = await page.getAttribute('.ir-sig', 'class').catch(() => '');
  check(/ir-sig-ok/.test(sig ?? ''), `${name}: signature checked on the page (${sig})`);
  check(errors.length === 0, `${name}: no console errors ${errors.join(' | ')}`);
  return { ctx, page };
}

const A = schools['SIM-A'], B = schools['SIM-B'], C = schools['SIM-C'];

// The large school: the latest term, in both languages and both themes, on a PC and a phone.
for (const [name, opts] of [
  ['a-term3-en', {}], ['a-term3-hi', { lang: 'hi' }], ['a-term3-dark', { dark: true }],
  ['a-term3-phone', { width: 390, height: 844 }], ['a-term3-phone-hi', { width: 390, height: 844, lang: 'hi' }],
  ['a-term1-en', { term: '2025-26-T1' }],
]) {
  const { ctx, page } = await shot(name, A, opts);
  if (name === 'a-term3-en') {
    check(await page.locator('.ir-ladder').count() >= 6, `${name}: a ladder for each class`);
    check(await page.getByText('What this report can and cannot tell you').isVisible(), `${name}: caveats shown`);
    // The CSV export, then the privacy check on it (khoj-impact check-csv runs on these files in the workflow).
    const [dl] = await Promise.all([page.waitForEvent('download'), page.click('#csv')]);
    await dl.saveAs(`${out}/SIM-A-2025-26-T3.csv`);
    // The PDF for funders, as the browser's "Save as PDF" makes it.
    await page.evaluate(() => { for (const d of document.querySelectorAll('details')) d.open = true; });
    await page.pdf({ path: `${out}/SIM-A-2025-26-T3.pdf`, format: 'A4', printBackground: true });
    await page.emulateMedia({ media: 'print' });
    await page.screenshot({ path: `${out}/a-term3-print.png`, fullPage: true });
    // The language switch.
    await page.emulateMedia({ media: 'screen' });
    await page.click('#lang');
    check((await page.locator('h2').first().textContent()).includes('गणित'), `${name}: switches to Hindi`);
  }
  if (name === 'a-term1-en') {
    check(await page.locator('#h-first').count() === 1 && await page.locator('#h-levels').count() === 0,
      `${name}: first term shows starting levels only`);
    const [dl] = await Promise.all([page.waitForEvent('download'), page.click('#csv')]);
    await dl.saveAs(`${out}/SIM-A-2025-26-T1.csv`);
  }
  await ctx.close();
}

// The small school: classes under k are left out, and say so.
{
  const { ctx, page } = await shot('b-term3-en', B, {});
  const text = await page.locator('#report').innerText();
  check(text.includes('Left out to protect small groups'), 'b-term3-en: lists the groups left out');
  check(!/Class 2\n/.test(await page.locator('.ir-ladders').first().innerText().catch(() => '')), 'b-term3-en: no ladder for Class 2');
  const [dl] = await Promise.all([page.waitForEvent('download'), page.click('#csv')]);
  await dl.saveAs(`${out}/SIM-B-2025-26-T3.csv`);
  await page.pdf({ path: `${out}/SIM-B-2025-26-T3.pdf`, format: 'A4', printBackground: true });
  await ctx.close();
  await (await shot('b-term3-hi', B, { lang: 'hi' })).ctx.close();
}

// Two computers only: books and lab totals are not shown.
{
  const { ctx, page } = await shot('c-term2-en', C, { term: '2025-26-T2' });
  check(await page.getByText('Books and computer use are shown when').isVisible(), 'c-term2-en: lab totals held back');
  await ctx.close();
}

// A report changed on the way is refused by the page.
{
  const ctx = await browser.newContext({ viewport: { width: 1280, height: 700 } });
  const page = await ctx.newPage();
  await page.route('**/api/impact/v1/reports/*', async (route) => {
    const res = await route.fetch();
    const body = (await res.text()).replace('"k":10', '"k":12');
    await route.fulfill({ response: res, body });
  });
  await page.goto(`${A}/impact/`);
  await page.waitForSelector('main:not([aria-busy])');
  check(await page.locator('.ir-sig-bad').count() === 1 && await page.locator('.ir-ladder').count() === 0, 'tampered: refused, nothing drawn');
  check(await page.locator('#csv').isDisabled(), 'tampered: no export');
  await page.screenshot({ path: `${out}/tampered.png` });
  await ctx.close();
}

await browser.close();
await writeFile(`${out}/results.txt`, `${results.join('\n')}\n`);
console.log(results.join('\n'));
if (failed) { console.error(`${failed} checks failed`); process.exit(1); }
