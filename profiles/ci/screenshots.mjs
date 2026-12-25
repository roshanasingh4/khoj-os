// Screenshots of the family profiles UI for review, run in CI against khoj-profiles in dry-run mode
// (screenshot-env.sh): the profile picker, the PIN pad, the Parent corner and its pages, and the guardian's
// profile manager, in English and Hindi, at 1366x768 and at 1024x600 (old school-lab screens).
// It fails on console errors (including CSP reports), sideways scrolling and tap targets under 44 px.
//
//   node profiles/ci/screenshots.mjs WORKDIR OUT-DIR

import { createRequire } from 'node:module';
import { mkdirSync } from 'node:fs';
import { execFileSync } from 'node:child_process';
import path from 'node:path';

const require = createRequire(import.meta.url);
const { chromium } = require('playwright');

const [work, outDir] = process.argv.slice(2);
mkdirSync(outDir, { recursive: true });
const BASE = 'http://127.0.0.1:8740';
const GPIN = '5926';
const problems = [];
const ctl = (...args) => execFileSync('profiles/bin/khoj-profiles', ['ctl', ...args], { env: { ...process.env, KHOJ_PROFILES_SOCKET: path.join(work, 'kp.sock') } });

const viewports = [
  { name: '1366', width: 1366, height: 768 },
  { name: '1024', width: 1024, height: 600 },
];

async function check(page, label) {
  const r = await page.evaluate(() => {
    const wide = document.documentElement.scrollWidth > window.innerWidth + 1;
    // Children and the Parent corner tap big targets (44 px). The guardian's manager is a form with the shared kit's
    // own controls (36 px, chips 32 px at the default text size).
    const min = location.pathname.startsWith('/manage') ? 29.5 : 43.5;
    const small = [];
    for (const el of document.querySelectorAll('main button, main a.k-btn, main input:not([type=radio]):not([type=checkbox]), main select, .kp-pad button')) {
      const s = getComputedStyle(el);
      if (s.display === 'none' || s.visibility === 'hidden' || el.closest('[hidden]')) continue;
      const b = el.getBoundingClientRect();
      if (b.width === 0) continue;
      if (b.height < min) small.push(`${el.tagName.toLowerCase()}#${el.id}.${el.className} ${Math.round(b.width)}x${Math.round(b.height)}`);
    }
    return { wide, small };
  });
  if (r.wide) problems.push(`${label}: scrolls sideways`);
  for (const s of r.small) problems.push(`${label}: small tap target ${s}`);
}

const browser = await chromium.launch();
async function shoot(lang, vp, name, fn, { full = false } = {}) {
  const context = await browser.newContext({ viewport: { width: vp.width, height: vp.height }, locale: lang === 'hi' ? 'hi-IN' : 'en-IN', timezoneId: 'Asia/Kolkata' });
  await context.addInitScript((l) => localStorage.setItem('khoj.lang', l), lang);
  const page = await context.newPage();
  const label = `${name}-${lang}-${vp.name}`;
  page.on('console', (m) => { if (m.type() === 'error' && !/api\/system|503|502|404/.test(m.text()) && !(name === '03-pin-wrong' && /403/.test(m.text()))) problems.push(`${label}: console: ${m.text()}`); });
  page.on('pageerror', (e) => problems.push(`${label}: ${e.message}`));
  page.on('response', (r) => { if (r.status() >= 400 && ![502, 503].includes(r.status()) && !/api\/system/.test(r.url()) && !(name === '03-pin-wrong' && r.status() === 403)) problems.push(`${label}: HTTP ${r.status()} ${r.url()}`); });
  await fn(page);
  await page.waitForTimeout(400);
  await check(page, label);
  await page.screenshot({ path: path.join(outDir, `${label}.png`), fullPage: full });
  await context.close();
}

const goto = (p) => async (page) => { await page.goto(BASE + p, { waitUntil: 'networkidle' }); };

for (const lang of ['en', 'hi']) {
  for (const vp of viewports) {
    await shoot(lang, vp, '01-picker', goto('/'));
    await shoot(lang, vp, '02-pin-pad', async (page) => {
      await goto('/')(page);
      await page.click('[data-testid="person-asha"]');
      await page.waitForSelector('[data-testid="pin-pad"]');
      await page.keyboard.press('4');
      await page.keyboard.press('8');
    });
  }
  const vp = viewports[0];
  await shoot(lang, vp, '03-pin-wrong', async (page) => {
    await goto('/')(page);
    await page.click('[data-testid="person-asha"]');
    for (const k of '1111') await page.keyboard.press(k);
    await page.waitForFunction(() => document.querySelector('[data-testid="pin-msg"]').textContent.length > 0);
  });
  await shoot(lang, vp, '04-parent-pin', async (page) => {
    await goto('/')(page);
    await page.click('[data-testid="parent-parent"]');
    await page.waitForSelector('[data-testid="pin-pad"]');
  });
  await shoot(lang, vp, '05-time-over', async (page) => {
    await goto('/')(page);
    await page.click('[data-testid="person-ravi"]', { force: true }); // over today: the tile shakes, no pad
    if (await page.$('[data-testid="pin-pad"]')) problems.push('ravi is over his time but the pad opened');
  });
}

// The Parent corner, as the active profile.
ctl('POST', '/v1/session/start', '{"profile":"parent"}');
for (const lang of ['en', 'hi']) {
  for (const vp of viewports) {
    await shoot(lang, vp, '10-parent-home', goto('/parent/'), { full: true });
  }
  const vp = viewports[0];
  await shoot(lang, vp, '11-schemes', goto('/parent/schemes.html'), { full: true });
  await shoot(lang, vp, '12-letters', async (page) => {
    await goto('/parent/letters.html')(page);
    await page.click('[data-testid="lt-hi"]');
    await page.click('[data-set="consonants"]');
    await page.click('#grid [data-i="3"]');
  });
  // Every language's letter sets: the chip switches the script, the sets and the grid (review the screenshots for tofu).
  for (const code of ['mr', 'gu', 'bn', 'ta', 'te', 'kn', 'en']) {
    await shoot(lang, vp, `12-letters-${code}`, async (page) => {
      await goto('/parent/letters.html')(page);
      await page.click(`[data-testid="lt-${code}"]`);
      await page.click('#grid [data-i="2"]');
      const r = await page.evaluate(() => ({ glyph: document.getElementById('glyph').textContent, sets: document.querySelectorAll('#sets [data-set]').length, n: document.querySelectorAll('#grid button').length }));
      if (!r.glyph || r.n < 10 || r.sets < 2) problems.push(`12-letters-${code}-${lang}: ${JSON.stringify(r)}`);
    });
  }
  await shoot(lang, vp, '13-resume', async (page) => {
    await goto('/parent/resume.html')(page);
    await page.fill('#f-name', lang === 'hi' ? 'सुनीता देवी' : 'Sunita Devi');
    await page.fill('#f-place', lang === 'hi' ? 'रामपुर, ज़िला सीतापुर' : 'Rampur, Sitapur district');
    await page.fill('#f-goal', lang === 'hi' ? 'सिलाई या दुकान में काम' : 'Tailoring or shop assistant');
    await page.fill('#f-skills', lang === 'hi' ? 'सिलाई और कढ़ाई\nहिसाब रखना' : 'Sewing and embroidery\nKeeping accounts');
    await page.fill('#f-work', lang === 'hi' ? 'सिलाई केंद्र, 3 साल' : 'Tailoring centre, 3 years');
    await page.fill('#f-edu', lang === 'hi' ? 'कक्षा 10' : 'Class 10');
    await page.fill('#f-langs', lang === 'hi' ? 'हिंदी, अवधी' : 'Hindi, Awadhi');
    if (lang === 'hi') await page.click('#hlang [data-l="hi"]');
  });
  await shoot(lang, vp, '14-switch', goto('/switch'));
}
ctl('POST', '/v1/session/end', '{}');

// The guardian's profile manager.
for (const lang of ['en', 'hi']) {
  const vp = viewports[0];
  await shoot(lang, vp, '20-manage-locked', goto('/manage/'));
  const unlock = async (page) => {
    await goto('/manage/')(page);
    await page.fill('[data-testid="guardian-pin"]', GPIN);
    await page.click('[data-testid="unlock"]');
    await page.waitForSelector('[data-testid="row-asha"]', { timeout: 20000 });
  };
  await shoot(lang, vp, '21-manage', unlock, { full: true });
  await shoot(lang, vp, '22-manage-edit', async (page) => {
    await unlock(page);
    await page.click('[data-testid="row-meena"] [data-act="edit"]');
    await page.waitForSelector('[data-testid="editor"]');
  }, { full: true });
  await shoot(lang, viewports[1], '23-manage-add', async (page) => {
    await unlock(page);
    await page.click('[data-testid="add"]');
    await page.fill('[data-testid="e-name"]', 'Gita');
  });
}

// Adding a profile from the manager really adds it.
{
  const context = await browser.newContext({ viewport: { width: 1366, height: 768 }, timezoneId: 'Asia/Kolkata' });
  const page = await context.newPage();
  await page.goto(BASE + '/manage/');
  await page.fill('[data-testid="guardian-pin"]', GPIN);
  await page.click('[data-testid="unlock"]');
  await page.waitForSelector('[data-testid="row-asha"]', { timeout: 20000 });
  await page.click('[data-testid="add"]');
  await page.fill('[data-testid="e-name"]', 'Gita');
  await page.fill('[data-testid="e-pin"]', '7314');
  await page.selectOption('[data-testid="e-limit"]', '45');
  await page.click('[data-testid="e-save"]');
  await page.waitForFunction(() => [...document.querySelectorAll('.kp-row-name')].some(e => e.textContent === 'Gita'), null, { timeout: 20000 });
  const r = await page.evaluate(async () => (await fetch('/api/profiles/v1/profiles')).json());
  const g = r.profiles.find(p => p.name === 'Gita');
  if (!g || g.daily_limit_minutes !== 45 || !g.has_pin) problems.push('adding Gita from the manager did not save: ' + JSON.stringify(g));
  await page.goto(BASE + '/');
  await page.waitForSelector('.kp-person');
  await page.screenshot({ path: path.join(outDir, '30-picker-after-add-en-1366.png') });
  await context.close();
}

await browser.close();
if (problems.length) {
  console.error(problems.join('\n'));
  process.exit(1);
}
console.log('screenshots ok');
