// Screenshots and checks of every installer screen in headless Chromium, against khoj-installer in dry-run mode
// (nothing is written to any disk; the disk list is installer/testdata/lsblk.json). GitHub Actions only.
//   node screens.mjs <khoj-installer binary> <shared dir> <lsblk.json> <out dir>
// Each scenario gets its own installer process (one install per live session, as on a real stick).
import { chromium } from 'playwright';
import { spawn } from 'node:child_process';
import { mkdirSync } from 'node:fs';

const [bin, shared, fixture, out = 'out'] = process.argv.slice(2);
mkdirSync(out, { recursive: true });
const problems = [];
const browser = await chromium.launch();
let port = 8800;
const contexts = [];   // closed before their installer stops, so no page polls a server that is gone

async function installer(extra = []) {
  const p = port++;
  const proc = spawn(bin, ['-dry-run', '-listen', `127.0.0.1:${p}`, '-shared', shared, '-lsblk-json', fixture,
    '-boot-source', '/dev/sda3', '-cmdline', '/dev/null', ...extra], { stdio: ['ignore', 'pipe', 'pipe'] });
  proc.stdout.on('data', d => process.stdout.write(`[installer ${p}] ${d}`));
  proc.stderr.on('data', d => process.stdout.write(`[installer ${p}] ${d}`));
  const base = `http://127.0.0.1:${p}`;
  for (let i = 0; i < 50; i++) {
    try { if ((await fetch(`${base}/api/state`)).ok) break; } catch {}
    await new Promise(r => setTimeout(r, 100));
  }
  return { base, stop: async () => { for (const c of contexts.splice(0)) await c.close(); proc.kill(); } };
}

async function page(base, lang, viewport = { width: 1366, height: 768 }, theme = null) {
  const ctx = await browser.newContext({ viewport, deviceScaleFactor: 1, locale: `${lang}-IN` });
  contexts.push(ctx);
  await ctx.addInitScript(([l, th]) => {
    localStorage.setItem('khoj.lang', l);
    if (th) localStorage.setItem('khoj.theme', th);
  }, [lang, theme]);
  const p = await ctx.newPage();
  const tag = `${lang} ${viewport.width}x${viewport.height}${theme ? ' ' + theme : ''}`;
  p.on('console', m => { if (m.type() === 'error') problems.push(`[${tag}] console: ${m.text()}`); });
  p.on('pageerror', e => problems.push(`[${tag}] page error: ${e.message}`));
  p.on('response', r => { if (r.status() >= 400 && !p.expectFail) problems.push(`[${tag}] ${r.status()} ${new URL(r.url()).pathname}`); });
  await p.goto(base + '/');
  await p.waitForSelector('#title:not(:empty)');
  return p;
}

async function shot(p, name) {
  await p.waitForTimeout(450);
  await p.screenshot({ path: `${out}/${name}.png` });
  console.log('shot', name);
}
// waitForFunction evaluates a string, which the installer's CSP (no unsafe-eval) refuses: poll with evaluate instead.
async function until(p, fn, ms = 10000) {
  const end = Date.now() + ms;
  while (!(await p.evaluate(fn))) {
    if (Date.now() > end) throw new Error(`until: timed out after ${ms} ms`);
    await p.waitForTimeout(200);
  }
}
const check = (ok, msg) => { if (!ok) problems.push(msg); };
const run = async (name, fn) => { try { await fn(); } catch (e) { problems.push(`${name}: ${e.message.split('\n')[0]}`); } };

async function walk(lang, { viewport, theme, suffix = '', disk = '/dev/nvme0n1', full = true } = {}) {
  const ins = await installer();
  try {
    const p = await page(ins.base, lang, viewport, theme);
    const n = s => `${s}-${lang}${suffix}`;
    await shot(p, n('1-welcome'));
    await p.click('[data-testid=install]');
    await p.waitForSelector('.ins-disk');
    await shot(p, n('2-disks'));
    // Refused disks: the stick, the mounted stick, the small card. Clicking one chooses nothing.
    for (const path of ['/dev/sda', '/dev/sdc', '/dev/mmcblk0']) {
      check(await p.getAttribute(`.ins-disk[data-path="${path}"]`, 'aria-disabled') === 'true', `[${lang}] ${path} is not refused`);
      await p.locator(`.ins-disk[data-path="${path}"]`).evaluate(el => el.scrollIntoView({ block: 'center' }));
      await p.click(`.ins-disk[data-path="${path}"]`, { force: true });
    }
    check(await p.isDisabled('#to-erase'), `[${lang}] Continue enabled after clicking refused disks`);
    check(await p.isVisible('#choose-hint'), `[${lang}] no "Choose a disk above" while nothing is chosen`);
    check(!(await p.textContent('#disks')).includes('/dev/'), `[${lang}] the disk list shows device names`);
    await p.click(`.ins-disk[data-path="${disk}"]`);
    check(!(await p.isDisabled('#to-erase')), `[${lang}] Continue disabled after choosing ${disk}`);
    check(await p.isHidden('#choose-hint'), `[${lang}] "Choose a disk above" still shown`);
    check(await p.locator(`.ins-disk[data-path="${disk}"] .ins-tick .k-icon`).evaluate(e => getComputedStyle(e).opacity === '1'),
      `[${lang}] the chosen disk has no tick`);
    await shot(p, n('3-disk-chosen'));
    await p.click('#to-erase');
    await p.waitForSelector('[data-screen=erase]:not([hidden])');
    await shot(p, n('4-erase'));
    const say = await p.textContent('.ins-say');
    const os = { '/dev/nvme0n1': 'Windows', '/dev/sdb': 'Linux', '/dev/sdd': 'Khoj OS' }[disk];
    check(say && (!os || say.includes(os)), `[${lang}] the erase screen does not say what is lost: ${say}`);
    check(!(await p.locator('.ins-parts').evaluate(e => e.open)), `[${lang}] Details open by itself`);
    if (!full) return;
    // Let go too early: nothing starts.
    const box = await p.locator('#hold').boundingBox();
    const x = box.x + box.width / 2, y = box.y + box.height / 2;
    await p.mouse.move(x, y); await p.mouse.down(); await p.waitForTimeout(900); await p.mouse.up();
    const j1 = await (await fetch(`${ins.base}/api/job`)).json();
    check(j1.state === 'idle', `[${lang}] an early release started the install (${j1.state})`);
    await shot(p, n('5-erase-released'));
    // Hold: the button fills, then the install starts.
    await p.mouse.down(); await p.waitForTimeout(1700);
    await shot(p, n('6-erase-holding'));
    await p.waitForSelector('[data-screen=progress]:not([hidden])', { timeout: 5000 });
    await p.mouse.up();
    await until(p, () => parseInt(document.querySelector('#pct').textContent) >= 45, 20000);
    await shot(p, n('7-progress'));
    await p.waitForSelector('[data-screen=done]:not([hidden])', { timeout: 30000 });
    await shot(p, n('8-done'));
    const j2 = await (await fetch(`${ins.base}/api/job`)).json();
    check(j2.state === 'done' && j2.disk.path === disk, `[${lang}] job ${j2.state} on ${j2.disk?.path}`);
    check(!j2.log.some(l => /\/dev\/(sd[abcd]|mmcblk0)\b/.test(l) && !l.includes(disk)), `[${lang}] the log mentions another disk`);
  } finally { await ins.stop(); }
}

for (const lang of ['en', 'hi']) await run(`walk ${lang}`, () => walk(lang));
await run('netbook', () => walk('en', { viewport: { width: 1024, height: 600 }, suffix: '-1024', full: false }));
await run('netbook hi', () => walk('hi', { viewport: { width: 1024, height: 600 }, suffix: '-1024', full: false }));
await run('dark', () => walk('en', { theme: 'dark', suffix: '-dark', disk: '/dev/sdd' }));

// Every language: the picker, and the erase screen for a disk that already has Khoj OS (the longest warning), at the
// netbook size. Fails on a catalog key showing instead of text, on text its box clips, and on sideways scrolling.
const LANGS = ['en', 'hi', 'mr', 'bn', 'ta', 'te', 'gu', 'kn'];
const settle = p => p.waitForTimeout(600);
async function layoutProblems(p) {
  await settle(p);
  return p.evaluate(() => {
    const bad = [];
    const vis = el => el.offsetParent !== null && getComputedStyle(el).visibility !== 'hidden';
    if (document.documentElement.scrollWidth > innerWidth + 1) bad.push(`page scrolls sideways (${document.documentElement.scrollWidth}px)`);
    for (const el of document.querySelectorAll('.ins-screen:not([hidden]) *, .ins-lang *')) {
      if (!vis(el)) continue;
      const own = [...el.childNodes].filter(n => n.nodeType === 3).map(n => n.textContent.trim()).join(' ');
      if (/^[a-z]+(\.[a-z0-9]+)+$/i.test(own)) bad.push(`key shown: ${own}`);
      const cs = getComputedStyle(el);
      const clips = /hidden|clip/.test(cs.overflowX + cs.overflowY) || cs.textOverflow === 'ellipsis';
      if (own && clips && (el.scrollWidth > el.clientWidth + 1 || el.scrollHeight > el.clientHeight + 1)) bad.push(`clipped: "${own.slice(0, 40)}"`);
      const r = el.getBoundingClientRect();
      if (own && (r.right > innerWidth + 1 || r.left < -1)) bad.push(`off screen: "${own.slice(0, 40)}"`);
    }
    // The title and (on the erase screen) the hold button: scrolled into view, nothing else may be drawn over them.
    for (const sel of ['.ins-screen:not([hidden]) .ins-h1', '.ins-screen:not([hidden]) #hold', '.ins-screen:not([hidden]) [data-testid=keep]']) {
      const el = document.querySelector(sel);
      if (!el) continue;
      el.scrollIntoView({ block: 'nearest' });
      const r = el.getBoundingClientRect();
      for (const [x, y] of [[r.left + 8, r.top + r.height / 2], [r.left + r.width / 2, r.top + r.height / 2], [r.right - 8, r.top + r.height / 2]]) {
        const hit = document.elementFromPoint(x, y);
        if (hit && !el.contains(hit)) { bad.push(`${sel} is covered by .${hit.className || hit.tagName}`); break; }
      }
    }
    for (const b of document.querySelectorAll('.ins-screen:not([hidden]) button, .ins-screen:not([hidden]) summary')) {
      if (vis(b) && b.getBoundingClientRect().height < 40) bad.push(`small target (${Math.round(b.getBoundingClientRect().height)} px): "${b.textContent.trim().slice(0, 30)}"`);
      if (vis(b) && b.tagName === 'BUTTON' && b.getBoundingClientRect().height < 44) bad.push(`button under 44 px: "${b.textContent.trim().slice(0, 30)}"`);
    }
    return bad;
  });
}
await run('every language', async () => {
  for (const lang of LANGS) {
    const ins = await installer();
    try {
      const p = await page(ins.base, lang, { width: 1024, height: 600 });
      check(await p.getAttribute('html', 'lang') === lang, `[${lang}] html lang is ${await p.getAttribute('html', 'lang')}`);
      const picker = await p.$$eval('.ins-lang button', bs => bs.map(b => `${b.dataset.lang}:${b.getAttribute('aria-checked')}`));
      check(picker.length === 8 && picker[LANGS.indexOf(lang)] === `${lang}:true`, `[${lang}] picker ${picker.join(' ')}`);
      for (const b of await layoutProblems(p)) problems.push(`[${lang} welcome] ${b}`);
      await shot(p, `L-welcome-${lang}`);
      await p.click('[data-testid=install]');
      await p.waitForSelector('.ins-disk');
      await p.click('.ins-disk[data-path="/dev/sdd"]');
      await p.click('#to-erase');
      await p.waitForSelector('[data-screen=erase]:not([hidden])');
      check((await p.textContent('.ins-say')).includes('Khoj OS'), `[${lang}] no "this disk has Khoj OS" warning`);
      await settle(p);
      await shot(p, `L-erase-${lang}`);
      for (const b of await layoutProblems(p)) problems.push(`[${lang} erase] ${b}`);
      await shot(p, `L-erase-${lang}-scrolled`);
    } finally { await ins.stop(); }
  }
});

// The error screen (a pretend failure while copying) and the power-off question.
await run('error', async () => {
  for (const lang of ['en', 'hi']) {
    const ins = await installer(['-dry-run-fail-at', 'copy']);
    try {
      const p = await page(ins.base, lang);
      await p.click('[data-testid=install]');
      await p.click('.ins-disk[data-path="/dev/vda"]');
      await p.click('#to-erase');
      await p.waitForSelector('[data-screen=erase]:not([hidden])');
      await settle(p);
      await p.locator('#hold').focus();
      await p.keyboard.down('Space'); await p.waitForTimeout(3300); await p.keyboard.up('Space');
      await p.waitForSelector('[data-screen=error]:not([hidden])', { timeout: 30000 });
      await p.click('.ins-details summary');
      await shot(p, `9-error-${lang}`);
      // Try again: back to the erase screen for the same disk (held again before anything happens).
      await p.click('[data-testid=error-retry]');
      await p.waitForSelector('[data-screen=erase]:not([hidden])', { timeout: 10000 });
      check((await p.textContent('#erase-title')).includes('21.5'), `[${lang}] Try again did not come back to the same disk`);
      await settle(p);
      await p.click('[data-testid=keep]');
      await p.waitForSelector('[data-screen=disks]:not([hidden])');
    } finally { await ins.stop(); }
  }
});
await run('language remembered', async () => {
  const ins = await installer();
  try {
    const p = await page(ins.base, 'en');
    await p.click('[data-testid=lang-ta]');
    await until(p, () => document.documentElement.lang === 'ta');
    const ctx = await browser.newContext({ viewport: { width: 1024, height: 600 } });
    contexts.push(ctx);
    const q = await ctx.newPage();
    await q.goto(ins.base + '/');
    await until(q, () => document.documentElement.lang === 'ta', 5000);
    await q.click('summary[data-i18n="lab.title"]');
    await shot(q, 'L-remembered-ta');
  } finally { await ins.stop(); }
});
await run('power off', async () => {
  const ins = await installer();
  try {
    const p = await page(ins.base, 'hi');
    await p.click('[data-testid=poweroff]');
    await p.waitForSelector('dialog[open], .k-dialog, [role=dialog]', { timeout: 3000 });
    await shot(p, '0-poweroff-hi');
  } finally { await ins.stop(); }
});

await browser.close();
if (problems.length) { console.log('PROBLEMS:\n' + problems.join('\n')); process.exit(1); }
console.log('installer screens: all checks passed');
