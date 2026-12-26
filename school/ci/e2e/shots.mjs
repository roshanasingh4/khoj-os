// Screenshots of the school dashboard in English and Hindi, on a phone and a desktop, from the demo school
// (khoj-school -demo). Before the screenshots it locks Computer lab 2 and shows its computers a message, which the
// simulated computers (khoj-school-simdevice) must act on. Fails on any page error, CSP report or failed request.
//   node shots.mjs <demo.json> <out dir>
// SHOTS_LANGS=mr (default en,hi) picks the languages; SHOTS_PAGES_ONLY=1 (i18n.yml, one job per language) only renders
// the pages and checks them: no remote actions, and also clipped text and, once a language has translations, its script.
import { chromium } from 'playwright';
import fs from 'node:fs';
import path from 'node:path';

const demo = JSON.parse(fs.readFileSync(process.argv[2], 'utf8'));
const out = process.argv[3];
const password = process.env.KHOJ_DEMO_PASSWORD;
fs.mkdirSync(out, { recursive: true });

const LANGS = (process.env.SHOTS_LANGS || 'en,hi').split(',');
const PAGES_ONLY = process.env.SHOTS_PAGES_ONLY === '1';
const SCRIPT = { hi: /[\u0900-\u097F]/, mr: /[\u0900-\u097F]/, bn: /[\u0980-\u09FF]/, ta: /[\u0B80-\u0BFF]/,
  te: /[\u0C00-\u0C7F]/, gu: /[\u0A80-\u0AFF]/, kn: /[\u0C80-\u0CFF]/ };
// How many keys a language's catalog has: a language with none yet shows English (the fallback), which is fine.
const translated = (l) => {
  try { return Object.keys(JSON.parse(fs.readFileSync(new URL(`../../i18n/${l}.json`, import.meta.url), 'utf8'))).filter((k) => k[0] !== '@').length; }
  catch { return 0; }
};
const views = { desktop: { width: 1440, height: 900 }, phone: { width: 390, height: 844 } };
const pages = {
  public: [
    ['login', '/login'],
    ['join', demo.invite_url],
    ['enrol-info', demo.enrol_url],
    ['parent', demo.parent_url],
  ],
  admin: [
    ['overview', '/'],
    ['school', '/school'],
    ['people', '/people'],
    ['labs', '/labs'],
    ['lab', `/labs/${demo.lab2_id}`],
    ['enrolment', '/enrolment'],
    ['devices', '/devices'],
    ['device', `/devices/${demo.device_id}`],
    ['device-home', `/devices/${demo.issued_id}`],
    ['rules', '/rules'],
    ['rule-lab', `/rules/lab/${demo.lab_id}`],
    ['timetable', '/timetable'],
    ['classes', '/classes'],
    ['class', `/classes/${demo.class_id}`],
    ['student', `/students/${demo.student_id}`],
    ['exams', '/exams'],
    ['updates', '/updates'],
    ['reports', '/reports'],
    ['pair', demo.pair_url],
    ['account', '/account'],
  ],
  teacher: [['teach', '/teach'], ['class', `/classes/${demo.class_id}`]],
  head: [['overview', '/'], ['reports', '/reports']],
};
const emails = { admin: demo.admin_email, teacher: demo.teacher_email, head: demo.head_email };

const problems = [];
const browser = await chromium.launch();

async function session(view, lang, role) {
  const ctx = await browser.newContext({ viewport: views[view], baseURL: demo.base, locale: `${lang}-IN` });
  const page = await ctx.newPage();
  page.on('pageerror', (e) => problems.push(`${role} ${lang} ${view}: page error ${e.message}`));
  page.on('console', (m) => { if (m.type() === 'error') problems.push(`${role} ${lang} ${view}: console ${m.text()} at ${page.url()}`); });
  page.on('response', (r) => { if (r.status() >= 400 && !r.url().endsWith('/favicon.ico')) problems.push(`${role} ${lang} ${view}: ${r.status()} ${r.url()}`); });
  await page.goto(`/lang/${lang}`);
  if (role !== 'public') {
    await page.goto('/login');
    await page.fill('input[name=email]', emails[role]);
    await page.fill('input[name=password]', password);
    await Promise.all([page.waitForNavigation(), page.click('form[action="/login"] button[type=submit]')]);
    if (page.url().includes('/login')) throw new Error(`${role}: could not sign in`);
  }
  return { ctx, page };
}

// The remote actions, through the dashboard as a lab in-charge would use it.
if (!PAGES_ONLY) {
  const { ctx, page } = await session('desktop', 'en', 'admin');
  await page.goto(`/labs/${demo.lab2_id}`);
  await Promise.all([page.waitForNavigation(), page.click('form:has(input[name=type][value=lock]) button')]);
  await page.fill('form:has(input[name=type][value=message]) input[name=text]', 'Please save your work. The lab closes in 5 minutes.');
  await Promise.all([page.waitForNavigation(), page.click('form:has(input[name=type][value=message]) button')]);
  await ctx.close();
  // Give the simulated computers time to poll, act and acknowledge.
  await new Promise((r) => setTimeout(r, 8000));
}

for (const view of Object.keys(views)) {
  for (const lang of LANGS) {
    for (const [role, list] of Object.entries(pages)) {
      const { ctx, page } = await session(view, lang, role);
      for (const [name, url] of list) {
        const resp = await page.goto(url);
        if (!resp || resp.status() !== 200) { problems.push(`${role} ${name} ${lang} ${view}: status ${resp && resp.status()}`); continue; }
        const html = await page.content();
        if (html.includes('&lt;no value&gt;') || html.includes('<no value>')) problems.push(`${role} ${name} ${lang} ${view}: <no value>`);
        const overflow = await page.evaluate(() => document.documentElement.scrollWidth - window.innerWidth);
        if (overflow > 1) {
          // Name the outermost elements that stick out, to find the cause from the log.
          const wide = await page.evaluate(() => {
            const w = window.innerWidth, out = [];
            for (const el of document.querySelectorAll('body *')) {
              const r = el.getBoundingClientRect();
              let clipped = false;
              for (let a = el.parentElement; a && a !== document.body; a = a.parentElement) {
                if (getComputedStyle(a).overflowX !== 'visible') { clipped = true; break; }
              }
              if (!clipped && r.right > w + 1 && !(el.parentElement && el.parentElement.getBoundingClientRect().right > w + 1)) {
                out.push(`${el.tagName.toLowerCase()}.${[...el.classList].join('.')} (${Math.round(r.right)}px)`);
              }
            }
            return out.slice(0, 5).join(', ');
          });
          problems.push(`${role} ${name} ${lang} ${view}: ${overflow}px wider than the screen: ${wide}`);
        }
        if (PAGES_ONLY) {
          // Text cut off by its own box (overflow hidden or an ellipsis), as the i18n overflow pass checks.
          const clipped = await page.evaluate(() => {
            const out = [];
            for (const el of document.querySelectorAll('main *, header *')) {
              if (el.closest('.sr, .table-wrap, .brand-school, [hidden]') || !el.offsetParent) continue; // the school's name is cut on purpose
              if (![...el.childNodes].some((n) => n.nodeType === 3 && n.textContent.trim())) continue;
              const cs = getComputedStyle(el);
              const cuts = cs.overflowX === 'hidden' || cs.overflowX === 'clip' || cs.textOverflow === 'ellipsis';
              if (cuts && el.scrollWidth > el.clientWidth + 1) out.push(`${el.tagName.toLowerCase()}.${[...el.classList].join('.')}: "${el.textContent.trim().slice(0, 40)}"`);
            }
            return out.slice(0, 5);
          });
          for (const c of clipped) problems.push(`${role} ${name} ${lang} ${view}: text clipped: ${c}`);
          if (SCRIPT[lang] && translated(lang) > 0 && !SCRIPT[lang].test(await page.locator('main').innerText())) {
            problems.push(`${role} ${name} ${lang} ${view}: no ${lang} text on the page`);
          }
        }
        await page.screenshot({ path: path.join(out, `${view}-${lang}-${role}-${name}.png`), fullPage: true });
      }
      await ctx.close();
    }
  }
}
// Dark theme, once.
if (!PAGES_ONLY) {
  const { ctx, page } = await session('desktop', 'en', 'admin');
  await page.goto('/theme/dark');
  await page.goto(`/labs/${demo.lab2_id}`);
  await page.screenshot({ path: path.join(out, 'desktop-en-admin-lab-dark.png'), fullPage: true });
  await ctx.close();
}
// Last: the school admin turns on learning reports (run-e2e.sh checks the file khoj-school wrote).
if (!PAGES_ONLY) {
  const { ctx, page } = await session('desktop', 'en', 'admin');
  await page.goto('/school');
  await page.check('form[action="/school/impact"] input[name=notice]');
  await Promise.all([page.waitForNavigation(), page.click('form[action="/school/impact"] button[type=submit]')]);
  await page.screenshot({ path: path.join(out, 'desktop-en-admin-school-impact-on.png'), fullPage: true });
  await ctx.close();
}
// The factory-reset notice from Sim PC 03 (run-e2e.sh): its row says it needs to join again, and the lab's history
// and the computer's page say when it was reset, in English and Hindi.
for (const [lang, reset, rejoin] of PAGES_ONLY ? [] : [['en', 'Reset to factory settings on', 'Needs to join again'],
                                     ['hi', 'को फ़ैक्टरी सेटिंग पर रीसेट किया गया', 'फिर से जोड़ना होगा']]) {
  const { ctx, page } = await session('desktop', lang, 'admin');
  await page.goto(`/labs/${demo.lab2_id}`);
  const lab = await page.locator('main').innerText();
  const history = await page.locator('section', { has: page.locator('ul.log') }).innerText().catch(() => '');
  if (!lab.includes(rejoin)) problems.push(`${lang} lab page: "${rejoin}" missing for Sim PC 03`);
  if (!history.includes('Sim PC 03') || !history.includes(reset)) problems.push(`${lang} lab history: the reset of Sim PC 03 is missing`);
  await page.locator('section', { has: page.locator('ul.log') }).screenshot({ path: path.join(out, `desktop-${lang}-admin-lab-history.png`) });
  await page.getByRole('link', { name: 'Sim PC 03' }).first().click();
  await page.waitForLoadState('load');
  if (!(await page.locator('main').innerText()).includes(reset)) problems.push(`${lang} computer page: the reset is missing`);
  await page.screenshot({ path: path.join(out, `desktop-${lang}-admin-device-reset.png`), fullPage: true });
  await ctx.close();
}
await browser.close();
if (problems.length) {
  console.error(problems.join('\n'));
  process.exit(1);
}
console.log(`ok: ${fs.readdirSync(out).length} screenshots`);
