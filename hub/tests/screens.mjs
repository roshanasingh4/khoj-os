// Screenshots of the classroom hub in headless Chromium: phone pages at phone width through the real proxy, and the
// teacher view at the kiosk's size. Runs in GitHub Actions only.
//   node screens.mjs <proxy host:port> <teacher url> <out dir> [all|exam]
// "exam": only the exam-mode shots (the workflow turns exam mode on in the fake policyd first).
// The browser sends every host name to the proxy, the way the hub's DNS answers every name on the classroom Wi-Fi.
import { chromium } from 'playwright';
import { mkdirSync, writeFileSync } from 'node:fs';

const [proxy = '127.0.0.1:8090', teacher = 'http://127.0.0.1:8736', out = 'out', mode = 'all'] = process.argv.slice(2);
mkdirSync(out, { recursive: true });
const problems = [];
const browser = await chromium.launch({
  args: [`--host-resolver-rules=MAP * ${proxy}, EXCLUDE 127.0.0.1, EXCLUDE localhost`],
});

// A mid-range Android phone.
const phone = { viewport: { width: 390, height: 844 }, deviceScaleFactor: 2, isMobile: true, hasTouch: true };
const desktop = { viewport: { width: 1366, height: 768 }, deviceScaleFactor: 1 };

async function page(kind, lang) {
  const ctx = await browser.newContext({ ...(kind === 'phone' ? phone : desktop), locale: lang === 'hi' ? 'hi-IN' : 'en-IN' });
  await ctx.addInitScript(l => localStorage.setItem('khoj.lang', l), lang);
  const p = await ctx.newPage();
  p.on('console', m => {
    // The shared runtime asks for policyd's state on every screen; on phones the hub answers 403, as it should.
    // Phones search by words: the hub keeps the search model on the computer, and books.js says so when it's missing.
    if (m.type() === 'error' && !/Failed to load resource|search model failed/.test(m.text())) problems.push(`[${kind} ${lang}] console: ${m.text()}`);
  });
  p.on('pageerror', e => problems.push(`[${kind} ${lang}] page error: ${e.message}`));
  p.on('response', r => {
    const u = new URL(r.url());
    // policyd's state (the shared runtime asks on every screen) and the books UI's "get books" API stay on the computer.
    const expected = u.pathname === '/api/policyd/v1/state' || u.pathname.startsWith('/api/books/') ||
      u.pathname.startsWith('/books/data/vendor/transformers');
    if (r.status() >= 400 && !expected && !p.allowFail?.(u)) {
      problems.push(`[${kind} ${lang}] ${r.status()} ${u.pathname}`);
    }
  });
  return p;
}

async function shot(p, name, full = false) {
  await p.waitForTimeout(900); // the chalk stroke on the home page, fonts
  await p.screenshot({ path: `${out}/${name}.png`, fullPage: full });
  console.log('shot', name);
}

const run = async (name, fn) => {
  try { await fn(); } catch (e) { problems.push(`${name}: ${e.message.split('\n')[0]}`); }
};

if (mode === 'all') for (const lang of ['en', 'hi']) {
  await run(`phone ${lang}`, async () => {
    const p = await page('phone', lang);
    await p.goto('http://khoj.lan/');
    await p.waitForSelector('.ph-title:not(:empty)');
    await shot(p, `phone-home-${lang}`);
    if (lang === 'en') await shot(p, 'phone-home-en-full', true);

    await p.click('a[href="/books/"]');
    await p.waitForSelector('.bk-spine');
    if (/on this computer|इसी कंप्यूटर|इस कंप्यूटर पर/.test(await p.textContent('.bk-sub'))) problems.push(`[phone ${lang}] the books line says "on this computer"`);
    await shot(p, `phone-books-${lang}`);
    await p.click('.bk-spine');
    await p.waitForSelector('.bk-chapters');
    await shot(p, `phone-books-chapters-${lang}`);
    await p.fill('#bk-q', 'why do we see lightning before thunder');
    await p.click('#bk-go');
    await p.waitForSelector('.bk-hit');
    await shot(p, `phone-books-search-${lang}`);

    await p.goto('http://khoj.lan/ask/');
    await p.waitForSelector('#q:not([disabled])');
    await p.fill('#q', lang === 'hi' ? 'how do plants make food' : 'why do we see lightning before thunder');
    await p.click('#go');
    await p.waitForSelector('.ph-sources a', { timeout: 15000 });
    await shot(p, `phone-ask-${lang}`);
  });
}

if (mode === 'all') await run('phone apps', async () => {
  const p = await page('phone', 'en');
  await p.goto('http://khoj.lan/wiki/');
  await shot(p, 'phone-wiki');
  await p.goto('http://khoj.lan/coding/');
  await shot(p, 'phone-coding');
  // The language button opens the list of all eight languages; it doesn't flip to Hindi.
  await p.goto('http://khoj.lan/');
  await p.click('#lang');
  await p.waitForSelector('.k-pop [data-lang="ta"]');
  await shot(p, 'phone-language-picker');
  await p.click('.k-pop [data-lang="ta"]');
  await p.waitForFunction(() => document.documentElement.lang === 'ta');
  if ((await p.textContent('#lang')).trim() !== 'தமிழ்') problems.push(`language button after Tamil: ${await p.textContent('#lang')}`);
  await p.evaluate(() => localStorage.setItem('khoj.lang', 'en'));
  // What a phone sees for the computer's own screens, and for any other address.
  p.allowFail = u => ['/guardian/', '/setup/'].includes(u.pathname);
  await p.goto('http://khoj.lan/guardian/');
  await shot(p, 'phone-guardian-blocked');
  await p.goto('http://www.example.com/news');
  if (new URL(p.url()).host !== 'khoj.lan') problems.push(`another site went to ${p.url()}, not the hub`);
  await shot(p, 'phone-other-site');
});

/* ---------- Teacher view ---------- */
async function teacherPage(lang) {
  const p = await page('desktop', lang);
  await p.goto(teacher + '/');
  await p.waitForSelector('#state-text:not(:empty)');
  return p;
}

if (mode === 'all') await run('teacher', async () => {
  const p = await teacherPage('en');
  await shot(p, 'teacher-off-en');
  await p.click('#action');
  await p.waitForSelector('dialog.k-dialog input');
  await p.fill('dialog.k-dialog input', '4826');
  await shot(p, 'teacher-pin-en');
  await p.keyboard.press('Enter');
  await p.waitForSelector('.th-now[data-state="on"]', { timeout: 10000 });
  await shot(p, 'teacher-on-en');
  await p.click('#big-open');
  await p.waitForSelector('dialog#big[open] .th-big-qr svg');
  await shot(p, 'teacher-big-code-en');
  await p.keyboard.press('Escape');
  await p.waitForSelector('dialog#big', { state: 'hidden' });
  const ph = await teacherPage('hi');
  await shot(ph, 'teacher-on-hi');
  // Marathi comes from the teacher view's own catalog (hub/www/teacher/i18n/mr.json).
  const pm = await teacherPage('mr');
  await pm.waitForFunction(() => document.querySelector('h1[data-i18n="th.title"]')?.textContent === 'वर्गातील फोन');
  await shot(pm, 'teacher-on-mr');
  // A wrong PIN does not stop it: the dialog stays open and says how many tries are left.
  await p.click('#action');
  await p.waitForSelector('dialog.k-dialog input');
  p.allowFail = u => u.pathname === '/v1/stop';
  await p.fill('dialog.k-dialog input', '1111');
  await p.keyboard.press('Enter');
  await p.waitForSelector('dialog.k-dialog .th-pin-err:not([hidden])');
  const said = await p.textContent('dialog.k-dialog .th-pin-err');
  if (!/4 tries left/.test(said)) problems.push(`wrong PIN message: ${said}`);
  await shot(p, 'teacher-wrong-pin-en');
  await p.keyboard.press('Escape');
  const st = await (await p.request.get(teacher + '/v1/status')).json();
  if (st.state !== 'on') problems.push(`a wrong PIN stopped the hub: ${st.state}`);
});

if (mode === 'exam') await run('exam mode', async () => {
  const p = await page('phone', 'en');
  await p.goto('http://khoj.lan/');
  await p.waitForSelector('#ask-note:not([hidden])');
  await shot(p, 'phone-home-exam');
  if (await p.getAttribute('#app-ask', 'href')) problems.push('the Ask card is still a link during the exam');
  await p.goto('http://khoj.lan/ask/');
  await p.waitForSelector('#closed:not([hidden])');
  if (await p.isVisible('#form')) problems.push('the question form still shows during the exam');
  await shot(p, 'phone-ask-exam');
  const t = await teacherPage('en');
  await t.waitForSelector('.th-now[data-state="off"]', { timeout: 20000 });
  await shot(t, 'teacher-exam-en');
});

writeFileSync(`${out}/problems-${mode}.txt`, problems.join('\n') + '\n');
await browser.close();
if (problems.length) { console.error(problems.join('\n')); process.exit(1); }
console.log('no problems');
