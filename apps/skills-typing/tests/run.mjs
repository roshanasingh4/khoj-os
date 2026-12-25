// Tests and screenshots for the typing and office-skills trainer (GitHub Actions only).
//   node run.mjs typing <base> <out>   type lessons with Playwright, check WPM and accuracy, take screenshots
//   node run.mjs export <base> <out>   write every task's starter, solved and partial file to <out>/files/
//   node run.mjs check  <base> <out>   check those files (and LibreOffice's re-saved copies in <out>/lo/) and the task UI
import { chromium } from 'playwright';
import { mkdirSync, writeFileSync, readFileSync, readdirSync, existsSync } from 'node:fs';
import { join } from 'node:path';

const [mode, base = 'http://127.0.0.1:8741', out = 'out'] = process.argv.slice(2);
// The keys the xkb tables were made from are checked in the workflow (tests/xkb-tables.mjs); this file checks typing.
mkdirSync(join(out, 'shots'), { recursive: true });
const failures = [];
const fail = (m) => { failures.push(m); console.log('FAIL', m); };
const ok = (c, m) => (c ? console.log('ok  ', m) : fail(m));

const browser = await chromium.launch();

async function newPage({ width = 1366, height = 768, clock = false, mobile = false, init } = {}) {
  const ctx = await browser.newContext({ viewport: { width, height }, deviceScaleFactor: 1, isMobile: mobile, hasTouch: mobile, acceptDownloads: true });
  const page = await ctx.newPage();
  page.on('pageerror', (e) => fail('page error: ' + e));
  // khoj-web is not running in this test, so the system bar's two read-only copies of its answers fail (502).
  const khojWeb = /\/api\/(policyd\/v1\/state|system\/status)/;
  page.on('console', (m) => {
    if (m.type() !== 'error' || /favicon/.test(m.text())) return;
    if (/status of 502/.test(m.text()) && khojWeb.test(m.location().url || '')) return;
    fail('console error: ' + m.text() + ' at ' + (m.location().url || '?'));
  });
  // Offline: nothing may leave the app's own origin (khoj-web is not running here; its addresses are allowed to fail).
  await page.route('**/*', (r) => {
    const u = r.request().url();
    if (u.startsWith(base) || u.startsWith('blob:') || u.startsWith('data:')) return r.continue();
    if (u.startsWith('http://127.0.0.1:8730/')) return r.abort();
    fail('external request: ' + u);
    return r.abort();
  });
  if (clock) {
    // The fake clock is paused after every page load, so only clock.runFor moves it (screenshots and waits take real
    // time, which must not count towards a lesson). Each load jumps an hour ahead.
    let t = new Date('2027-01-12T10:00:00+05:30').getTime();
    await page.clock.install({ time: new Date(t) });
    const goto = page.goto.bind(page);
    page.goto = async (...a) => { const r = await goto(...a); await lessonReady(page, a[0]); t += 3600e3; await page.clock.pauseAt(new Date(t)); return r; };
  }
  if (!clock) { const goto = page.goto.bind(page); page.goto = async (...a) => { const r = await goto(...a); await lessonReady(page, a[0]); return r; }; }
  if (init) await page.addInitScript(init);
  return { ctx, page };
}

// A practice page loads its catalog and the OS user before it builds the lesson: wait for that.
async function lessonReady(page, url) {
  if (/practice\.html/.test(String(url))) await page.waitForFunction(() => window.__skills?.session, null, { timeout: 15000 });
}

const shot = async (page, name, opts = {}) => { await page.waitForTimeout(150); await page.screenshot({ path: join(out, 'shots', name + '.png'), ...opts }); console.log('shot', name); };

/** Type the current lesson. wrongAt: positions where a wrong key is pressed first. step: fake ms between keys. */
// The practice screen builds its lesson after /api/whoami answers, a little after the page's load event.
const built = (page) => page.locator('.sk-key').first().waitFor({ state: 'attached' });

async function typeLesson(page, { limit = Infinity, wrongAt = [], step = 150, real = 0 } = {}) {
  await built(page);
  await page.waitForFunction(() => window.__skills?.session, null, { timeout: 15000 });
  const keys = await page.evaluate(() => window.__skills.keysFor());
  let wrong = 0, n = 0;
  for (const k of keys) {
    if (n >= limit) break;
    if (!k) { fail('no key for a character in ' + (await page.evaluate(() => window.__skills.lesson.id))); return { wrong, n }; }
    if (wrongAt.includes(n)) {
      const bad = k.code === 'KeyQ' ? 'KeyZ' : 'KeyQ';
      await page.keyboard.press(bad);
      wrong++;
      if (real) await page.waitForTimeout(real); else await page.clock.runFor(step);
    }
    await page.keyboard.press(k.shift ? 'Shift+' + k.code : k.code);
    n++;
    if (real) await page.waitForTimeout(real);
    else await page.clock.runFor(step);
    if (await page.evaluate(() => window.__skills.session.done)) break;
  }
  return { wrong, n };
}

async function result(page) {
  await page.locator('#result:not([hidden])').waitFor({ timeout: 20000 });
  return page.evaluate(() => {
    const r = document.getElementById('result');
    return { wpm: +r.dataset.wpm, acc: +r.dataset.accuracy, correct: +r.dataset.correct, wrong: +r.dataset.wrong, ms: +r.dataset.ms,
      shownWpm: +r.querySelector('[data-out="wpm"]').textContent, shownAcc: parseInt(r.querySelector('[data-out="acc"]').textContent, 10) };
  });
}

function checkStats(name, r, { wrong, step, timedMs }) {
  ok(r.wrong === wrong, `${name}: ${wrong} wrong keys counted (got ${r.wrong})`);
  // With the fake clock every key press is `step` ms after the last; the clock starts on the first press.
  const ms = timedMs ?? (r.correct + r.wrong - 1) * step;
  ok(Math.abs(r.ms - ms) <= step, `${name}: elapsed ${r.ms} ms, expected ${ms}`);
  const want = (r.correct / 5) / (ms / 60000);
  ok(Math.abs(r.wpm - want) < 0.6, `${name}: WPM ${r.wpm.toFixed(2)}, expected ${want.toFixed(2)}`);
  ok(r.shownWpm === Math.round(r.wpm), `${name}: shows ${r.shownWpm} WPM`);
  const acc = 100 * r.correct / (r.correct + r.wrong);
  ok(Math.abs(r.acc - acc) < 0.01 && r.shownAcc === Math.round(acc), `${name}: accuracy ${r.acc.toFixed(2)}% (shows ${r.shownAcc}%)`);
}

// ---------------------------------------------------------------------------------------------------------------
async function typing() {
  // Lesson data: every character has a key, drills only use keys already taught, phonetic spellings are right.
  {
    const { page, ctx } = await newPage();
    await page.goto(base + '/?lang=en');
    const bad = await page.evaluate(async () => {
      const { LESSONS, PHONETIC_PAIRS, transliterate } = await import('/js/lessons.js');
      const { planKeys, LAYOUTS } = await import('/js/layouts.js');
      const { INDIC_TEXT } = await import('/js/indic.js');
      const out = [];
      for (const l of LESSONS) {
        const units = Array.from(l.text.normalize('NFD'));
        if (units.length < 20) out.push(`${l.id}: only ${units.length} characters`);
        // Every character can be typed: a key plan covers the whole text.
        const plan = planKeys(l.layout, units);
        for (let i = 0; i < units.length; i += plan[i]?.len || 1) {
          if (!plan[i]) { out.push(`${l.id}: no key for ${JSON.stringify(units[i])} U+${units[i].codePointAt(0).toString(16)} at ${i}`); break; }
        }
        if (l.allowed) for (const c of new Set(units)) if (!l.allowed.has(c)) out.push(`${l.id}: ${JSON.stringify(c)} is not taught yet`);
      }
      const nfc = (s) => s.normalize('NFC');
      for (const pairs of Object.values(PHONETIC_PAIRS)) for (const [ro, de] of pairs) {
        if (nfc(transliterate(ro)) !== nfc(de)) out.push(`phonetic hi ${ro} -> ${transliterate(ro)}, want ${de}`);
      }
      for (const [lang, t] of Object.entries(INDIC_TEXT)) for (const [ro, na] of [...t.words, ...t.sentences]) {
        const got = transliterate(ro, lang);
        if (nfc(got) !== nfc(na)) out.push(`phonetic ${lang} ${ro} -> ${got} [${[...got].map(c => c.codePointAt(0).toString(16)).join(' ')}], want ${na} [${[...na].map(c => c.codePointAt(0).toString(16)).join(' ')}]`);
      }
      return { out, count: LESSONS.length, per: LAYOUTS.map(x => `${x}:${LESSONS.filter(l => l.layout === x).length}`) };
    });
    console.log('lessons', bad.count, bad.per.join(' '));
    for (const b of bad.out) fail('lesson data: ' + b);
    ok(!bad.out.length, 'lesson data is consistent');
    const who = await page.evaluate(() => fetch('/api/whoami').then(r => r.json()));
    ok(who.user === process.env.EXPECT_USER || !process.env.EXPECT_USER, `whoami says ${who.user} (uid ${who.uid})`);
    await shot(page, 'typing-home-en-new');
    await ctx.close();
  }

  // English: first lesson with the fake clock, three wrong keys.
  const { page, ctx } = await newPage({ clock: true });
  await page.goto(base + '/practice.html?lesson=en-01&lang=en');
  await page.locator('.sk-key').first().waitFor();
  await shot(page, 'practice-en-01-start');
  let t = await typeLesson(page, { limit: 25, wrongAt: [4, 9, 17] });
  await shot(page, 'practice-en-01-typing');
  t = await typeLesson(page, {});
  await shot(page, 'practice-en-01-result');
  checkStats('en-01', await result(page), { wrong: 3, step: 150 });

  // English sentences, Hindi UI.
  await page.goto(base + '/practice.html?lesson=en-26&lang=hi');
  await typeLesson(page, { limit: 40, step: 240 });
  await shot(page, 'practice-en-26-typing-hi');
  await typeLesson(page, { step: 240 });
  checkStats('en-26', await result(page), { wrong: 0, step: 240 });
  await shot(page, 'practice-en-26-result-hi');

  // A drill with errors on one key, twice, so it becomes a weak key.
  for (let i = 0; i < 2; i++) {
    await page.goto(base + '/practice.html?lesson=en-02&lang=en');
    await built(page);
    const keys = await page.evaluate(() => window.__skills.keysFor().map(k => k.code));
    const wrongAt = keys.map((c, j) => (c === 'KeyD' ? j : -1)).filter(j => j >= 0);
    const r = await typeLesson(page, { wrongAt });
    void r;
    await result(page);
  }

  // Timed 1-minute test: about 57 WPM with 4 errors, then the certificate.
  await page.goto(base + '/practice.html?lesson=en-t1&lang=en');
  await typeLesson(page, { limit: 40, step: 210, wrongAt: [7, 19] });
  await shot(page, 'practice-en-t1-timed');
  await typeLesson(page, { step: 210, wrongAt: [11, 60] });
  const rt = await result(page);
  checkStats('en-t1', rt, { wrong: 4, step: 210, timedMs: 60000 });
  await shot(page, 'practice-en-t1-result');

  // Home with progress and weak keys.
  await page.goto(base + '/?layout=en&lang=en');
  // The home page fills in progress after it loads: wait for the weak keys before reading them.
  await page.locator('.sk-weak .sk-kbd').first().waitFor({ timeout: 10000 }).catch(() => {});
  const weak = await page.locator('.sk-weak .sk-kbd').allTextContents();
  ok(weak.includes('d'), `weak keys show d (got ${weak.join(' ')})`);
  await shot(page, 'typing-home-en-progress', { fullPage: true });
  await page.goto(base + '/?layout=en&lang=hi');
  await shot(page, 'typing-home-hi-progress');
  await page.goto(base + '/practice.html?weak=en&lang=en');
  await built(page);
  const wtext = await page.evaluate(() => window.__skills.lesson.text);
  ok(wtext.includes('ddd'), 'weak-key drill drills d');
  await typeLesson(page, { limit: 30 });
  await shot(page, 'practice-weak-en');

  // Certificate, English and Hindi, and the print layout.
  await page.goto(base + '/certificate.html?layout=en&lang=en');
  const cw = await page.locator('.sk-cert').getAttribute('data-wpm');
  ok(cw && Math.abs(+cw - rt.wpm) < 0.1, `certificate shows the test's ${rt.wpm.toFixed(1)} WPM (data-wpm ${cw})`);
  await shot(page, 'certificate-en');
  await page.goto(base + '/certificate.html?layout=en&lang=hi');
  await shot(page, 'certificate-hi');
  await page.emulateMedia({ media: 'print' });
  await page.setViewportSize({ width: 1123, height: 794 });
  await shot(page, 'certificate-print');
  await page.pdf({ path: join(out, 'shots', 'certificate.pdf'), format: 'A4', landscape: true, printBackground: true });
  await page.emulateMedia({ media: 'screen' });
  await page.setViewportSize({ width: 1366, height: 768 });
  await page.goto(base + '/certificate.html?layout=inscript&lang=en');
  await shot(page, 'certificate-none-inscript');

  // Hindi InScript: first lesson, then sentences with nukta, conjuncts and the danda.
  await page.goto(base + '/practice.html?lesson=is-01&lang=hi');
  await typeLesson(page, { limit: 12, wrongAt: [5] });
  await shot(page, 'practice-inscript-01-hi');
  await typeLesson(page, {});
  checkStats('is-01', await result(page), { wrong: 1, step: 150 });
  await page.goto(base + '/practice.html?lesson=is-22&lang=hi');
  await typeLesson(page, { limit: 30, step: 300 });
  await shot(page, 'practice-inscript-22-hi');
  await typeLesson(page, { step: 300 });
  checkStats('is-22', await result(page), { wrong: 0, step: 300 });
  // An OS Hindi keyboard sends Devanagari itself: that must count too.
  await page.goto(base + '/practice.html?lesson=is-01&lang=hi');
  await built(page);
  const first = await page.evaluate(() => window.__skills.session.expected);
  await page.keyboard.insertText(first); // not a key event: must be ignored
  await page.evaluate((c) => dispatchEvent(new KeyboardEvent('keydown', { key: c, code: 'KeyZ', bubbles: true })), first);
  ok(await page.evaluate(() => window.__skills.session.pos === 1 && window.__skills.session.wrong === 0), 'InScript accepts Devanagari from an OS keyboard');

  // Hindi phonetic.
  await page.goto(base + '/practice.html?lesson=ph-02&lang=hi');
  await built(page);
  ok(await page.evaluate(() => window.__skills.lesson.id) === 'ph-02', 'ph-02 opens the phonetic lesson');
  await typeLesson(page, { limit: 17, wrongAt: [3] });
  await page.locator('#chart summary').click();
  await shot(page, 'practice-phonetic-02-hi', { fullPage: true });
  await typeLesson(page, {});
  checkStats('ph-02', await result(page), { wrong: 1, step: 150 });
  await page.goto(base + '/practice.html?lesson=ph-07&lang=en');
  await typeLesson(page, { limit: 31 });
  await shot(page, 'practice-phonetic-07-en');

  await page.goto(base + '/?layout=inscript&lang=hi');
  await shot(page, 'typing-home-inscript-hi');
  await page.goto(base + '/?layout=phonetic&lang=en');
  await shot(page, 'typing-home-phonetic-en');
  await page.locator('[data-learner]').click();
  await shot(page, 'learner-dialog');
  await page.keyboard.press('Escape');

  // Many learners on one account: a search field, Cancel last, and removing a name asks first.
  await page.evaluate(() => {
    const k = Object.keys(localStorage).find(x => x.startsWith('khoj.skills.v1:'));
    const d = JSON.parse(localStorage.getItem(k));
    for (let i = 1; i <= 12; i++) d.learners['t' + i] = { name: 'Pupil ' + i, created: '', lessons: {}, keys: {}, tests: [], tasks: {}, layout: 'en' };
    localStorage.setItem(k, JSON.stringify(d));
  });
  await page.reload();
  await page.locator('[data-learner]').click();
  ok(await page.locator('.sk-learners [data-find]').count() === 1, 'many learners get a search field');
  ok(await page.locator('.sk-learners .k-dialog-actions .k-btn').last().getAttribute('data-act') === 'cancel', 'Cancel is the last button');
  await page.locator('.sk-learners [data-find]').fill('pupil 7');
  ok(await page.locator('.sk-learner-chip:visible').count() === 1, 'search narrows the names to one');
  await page.locator('.sk-learners [data-find]').fill('');
  await shot(page, 'learner-dialog-many');
  await page.locator('.sk-learners [data-act="remove"]').click();
  await page.locator('.sk-learners [data-find]').fill('pupil 7');
  await page.locator('.sk-learner-chip:visible').click();
  await page.locator('.k-dialog--danger').waitFor();
  await shot(page, 'learner-remove-confirm');
  await Promise.all([page.waitForEvent('load'), page.locator('.k-dialog--danger button[value="ok"]').click()]);
  const names = await page.evaluate(() => {
    const k = Object.keys(localStorage).find(x => x.startsWith('khoj.skills.v1:'));
    return Object.values(JSON.parse(localStorage.getItem(k)).learners).map(l => l.name);
  });
  ok(names.length === 12 && !names.includes('Pupil 7'), `Pupil 7 removed (left: ${names.length})`);

  // Backspace does nothing, and the first press says why.
  await page.goto(base + '/practice.html?lesson=en-01&lang=en');
  await page.locator('.sk-key').first().waitFor();
  await page.keyboard.press(await page.evaluate(() => window.__skills.keysFor()[0].code));
  await page.keyboard.press('Backspace');
  ok(await page.locator('#hint').isVisible() && /No need to delete/.test(await page.locator('#hint').textContent()), 'first Backspace shows the no-delete hint');
  ok(await page.evaluate(() => window.__skills.session.pos === 1), 'Backspace does not move back');

  // Hindi (xkb in(deva), what the OS's keyboard-in types) and the six other languages: fixed InScript key presses must give exactly these characters (xkb-data's layouts,
  // tests/xkb-tables.mjs), then the first sentence lesson of each layout is typed with its keys through the UI.
  const EXACT = {
    hi: [['+KeyE +KeyR', '\u0906\u0908'], ['KeyK KeyD +Comma', '\u0915\u094D\u0937'], ['KeyL KeyD KeyJ', '\u0924\u094D\u0930'],
      ['+Digit3 +Digit7', '#&']],
    mr: [['+KeyE +KeyR', '\u0906\u0908'], ['KeyC KeyJ KeyE +Quote KeyR', '\u092E\u0930\u093E\u0920\u0940']],
    gu: [['+KeyI KeyJ', '\u0A98\u0AB0'], ['KeyK KeyC KeyN', '\u0A95\u0AAE\u0AB2']],
    bn: [['+KeyE KeyC KeyF', '\u0986\u09AE\u09BF'], ['KeyK KeyC KeyN', '\u0995\u09AE\u09B2']],
    ta: [['+KeyD KeyC KeyD KeyC KeyE', '\u0B85\u0BAE\u0BCD\u0BAE\u0BBE'], ['KeyK KeyL KeyD', '\u0B95\u0BA4\u0BCD']],
    te: [['+KeyD KeyC KeyD KeyC', '\u0C05\u0C2E\u0C4D\u0C2E'], ['KeyV KeyR KeyJ KeyG', '\u0C28\u0C40\u0C30\u0C41']],
    kn: [['+KeyD KeyC KeyD KeyC', '\u0C85\u0CAE\u0CCD\u0CAE'], ['KeyV KeyR KeyJ KeyG', '\u0CA8\u0CC0\u0CB0\u0CC1']],
  };
  const hex = (s) => [...s].map(c => 'U+' + c.codePointAt(0).toString(16).toUpperCase().padStart(4, '0')).join(' ');
  for (const [lang, cases] of Object.entries(EXACT)) {
    const layout = lang === 'hi' ? 'inscript' : 'inscript-' + lang;
    await page.goto(`${base}/practice.html?lesson=${lang === 'hi' ? 'is' : lang + '-is'}-01&lang=en`);
    for (const [keys, want] of cases) {
      const got = await page.evaluate(async ({ layout, keys }) => {
        const { produced } = await import('/js/layouts.js');
        return keys.split(' ').map(k => produced(layout, { code: k.replace('+', ''), shiftKey: k.startsWith('+'), key: '' }) ?? '\u2400').join('');
      }, { layout, keys });
      ok(got === want, `${layout}: ${keys} types ${hex(want)} (got ${hex(got)})`);
    }
    // Through the UI: real key presses on the first sentence lesson, and the text they made is the lesson's.
    const sid = await page.evaluate(async (layout) => (await import('/js/lessons.js')).lessonsFor(layout).find(l => l.kind === 'sentences').id, layout);
    await page.goto(`${base}/practice.html?lesson=${sid}&lang=${lang}`);
    await page.locator('.sk-key').first().waitFor();
    // A key can type several code points (Kannada ೀ), so the clock counts key presses, not characters.
    const k1 = await typeLesson(page, { limit: 24 });
    await shot(page, `practice-${layout}-typing`);
    const k2 = await typeLesson(page, {});
    const r = await page.evaluate(() => ({ typed: window.__skills.typed, text: window.__skills.lesson.text, done: window.__skills.session.done }));
    ok(r.done && r.typed.normalize('NFD') === r.text.normalize('NFD'), `${sid}: the keys typed the lesson text exactly (${r.typed.slice(0, 24)}…)`);
    checkStats(sid, await result(page), { wrong: 0, step: 150, timedMs: (k1.n + k2.n - 1) * 150 });

    if (lang === 'hi') continue; // Hindi phonetic and its home screen are covered above
    // Phonetic: English letters give the script; the preview shows the word being typed.
    const pid = `${lang}-ph-01`;
    await page.goto(`${base}/practice.html?lesson=${pid}&lang=en`);
    await typeLesson(page, { limit: 9 });
    const prev = await page.evaluate(async (lang) => {
      const { transliterate } = await import('/js/layouts.js');
      const w = window.__skills.lesson.words[0];
      return { want: w.deva, got: transliterate(w.roman, lang), preview: document.getElementById('preview').textContent };
    }, lang);
    ok(prev.got.normalize('NFC') === prev.want.normalize('NFC'), `${pid}: ${hex(prev.want.normalize('NFC'))} from its roman spelling`);
    await page.locator('#chart summary').click();
    await shot(page, `practice-phonetic-${lang}`, { fullPage: true });
    await typeLesson(page, {});
    checkStats(pid, await result(page), { wrong: 0, step: 150 });
    await page.goto(`${base}/?layout=${layout}&lang=${lang}`);
    await shot(page, `typing-home-${layout}-${lang}`);
  }
  await page.goto(`${base}/?layout=phonetic-ta&lang=en`);
  await shot(page, 'typing-home-phonetic-ta-en');
  await page.goto(`${base}/certificate.html?layout=inscript-kn&lang=kn`);
  await shot(page, 'certificate-none-inscript-kn');
  await ctx.close();

  // Real time (no fake clock): WPM against the wall clock.
  {
    const { page: p2, ctx: c2 } = await newPage();
    await p2.goto(base + '/practice.html?lesson=en-25&lang=en');
    await p2.locator('.sk-key').first().waitFor();
    const t0 = Date.now();
    await typeLesson(p2, { real: 60 });
    const wall = Date.now() - t0;
    const r = await result(p2);
    const want = (r.correct / 5) / (wall / 60000);
    ok(r.wpm >= want * 0.9 && r.wpm <= want * 1.25, `real-time WPM ${r.wpm.toFixed(1)} vs wall clock ${want.toFixed(1)}`);
    await c2.close();
  }

  // Phone-sized screen.
  {
    const { page: p3, ctx: c3 } = await newPage({ width: 390, height: 844, mobile: true });
    await p3.goto(base + '/?lang=hi');
    await shot(p3, 'mobile-home-hi');
    await p3.goto(base + '/practice.html?lesson=en-07&lang=en');
    await shot(p3, 'mobile-practice-en');
    await p3.goto(base + '/office.html?lang=en');
    await shot(p3, 'mobile-office-en');
    await c3.close();
  }
}

// ---------------------------------------------------------------------------------------------------------------
async function exportFiles() {
  const dir = join(out, 'files');
  mkdirSync(dir, { recursive: true });
  const { page, ctx } = await newPage();
  await page.goto(base + '/office.html?lang=en');
  const files = await page.evaluate(async () => {
    const { TASKS } = await import('/js/tasks.js');
    const b64 = (buf) => { let s = ''; const u = new Uint8Array(buf); for (let i = 0; i < u.length; i += 0x8000) s += String.fromCharCode(...u.subarray(i, i + 0x8000)); return btoa(s); };
    const out = [];
    for (const t of TASKS) for (const v of ['starter', 'solved', 'partial']) {
      out.push({ name: `${t.id}.${v}.${t.ext}`, data: b64(await t.build(v).arrayBuffer()) });
    }
    return out;
  });
  for (const f of files) writeFileSync(join(dir, f.name), Buffer.from(f.data, 'base64'));
  ok(files.length === 30, `exported ${files.length} files`);
  await ctx.close();
}

// ---------------------------------------------------------------------------------------------------------------
async function check() {
  const { page, ctx } = await newPage();
  await page.goto(base + '/office.html?lang=en');
  const tasks = await page.evaluate(async () => (await import('/js/tasks.js')).TASKS.map(t => ({ id: t.id, ext: t.ext, partialFails: t.partialFails, checks: t.checks.length })));
  ok(tasks.length === 10, `${tasks.length} tasks`);
  const run = (bytes, id) => page.evaluate(async ({ b, id }) => {
    const { taskById, runChecks } = await import('/js/tasks.js');
    const { openODF } = await import('/js/odf.js');
    const u = Uint8Array.from(atob(b), c => c.charCodeAt(0));
    return runChecks(taskById(id), u.buffer, openODF);
  }, { b: bytes.toString('base64'), id });

  const report = [];
  for (const src of ['files', 'lo']) {
    const dir = join(out, src);
    if (!existsSync(dir)) { fail(`no ${dir}: run export${src === 'lo' ? ' and the LibreOffice round trip' : ''} first`); continue; }
    for (const t of tasks) {
      for (const v of ['starter', 'solved', 'partial']) {
        const f = join(dir, `${t.id}.${v}.${t.ext}`);
        if (!existsSync(f)) { fail(`missing ${f}`); continue; }
        const r = await run(readFileSync(f), t.id);
        const failed = r.results.filter(x => !x.ok).map(x => x.id);
        report.push(`${src.padEnd(5)} ${t.id.padEnd(14)} ${v.padEnd(8)} ${r.error ? 'ERROR ' + r.error : `${r.score}/${r.total}`}${failed.length ? '  failed: ' + failed.join(',') : ''}`);
        if (r.error) { fail(`${src}/${t.id}.${v}: ${r.error}`); continue; }
        if (v === 'starter') ok(!r.passed && r.score < r.total, `${src}: ${t.id} starter does not pass (${r.score}/${r.total})`);
        if (v === 'solved') ok(r.passed, `${src}: ${t.id} solved passes (${r.score}/${r.total})${failed.length ? ' failed ' + failed : ''}`);
        if (v === 'partial') ok(failed.length === 1 && failed[0] === t.partialFails, `${src}: ${t.id} partial fails only ${t.partialFails} (failed: ${failed.join(',')})`);
      }
    }
  }
  // Things that are not ODF at all.
  const notZip = await run(Buffer.from('hello, not a file'), 'w1-letter');
  ok(notZip.error === 'not_zip', `plain text is refused (${notZip.error})`);
  const wrongKind = await run(readFileSync(join(out, 'files', 'c1-marks.solved.ods')), 'w1-letter');
  ok(wrongKind.error === 'wrong_kind', `a Calc file for a Writer task is refused (${wrongKind.error})`);
  writeFileSync(join(out, 'checker-report.txt'), report.join('\n') + '\n');
  console.log(report.join('\n'));
  await ctx.close();

  // The task screens, as a student uses them: download the starter, then choose the saved file.
  const lo = existsSync(join(out, 'lo')) ? 'lo' : 'files';
  const init = () => { window.__skillsNoPicker = true; delete window.showSaveFilePicker; delete Window.prototype.showSaveFilePicker; };
  const { page: p, ctx: c } = await newPage({ init });
  await p.goto(base + '/office.html?lang=en');
  await shot(p, 'office-en', { fullPage: true });
  await p.goto(base + '/office.html?lang=hi');
  await shot(p, 'office-hi');
  for (const [id, ext, lang, variant] of [['w1-letter', 'odt', 'en', 'solved'], ['c1-marks', 'ods', 'hi', 'partial'], ['c3-chart', 'ods', 'en', 'solved'],
    ['w3-timetable', 'odt', 'en', 'partial'], ['p1-slides', 'odp', 'hi', 'solved'], ['c4-library', 'ods', 'en', 'starter']]) {
    await p.goto(`${base}/task.html?id=${id}&lang=${lang}`);
    await p.locator('#get').waitFor();
    if (id === 'w1-letter') {
      await shot(p, `task-${id}-start-${lang}`, { fullPage: true });
      const [dl] = await Promise.all([p.waitForEvent('download'), p.click('#get')]);
      const path = join(out, 'downloaded-' + dl.suggestedFilename());
      await dl.saveAs(path);
      ok(dl.suggestedFilename() === 'khoj-letter.odt', `starter downloads as ${dl.suggestedFilename()}`);
      const r = await p.evaluate(async (b) => {
        const { openODF } = await import('/js/odf.js');
        const d = await openODF(Uint8Array.from(atob(b), x => x.charCodeAt(0)).buffer);
        return d.kind;
      }, readFileSync(path).toString('base64'));
      ok(r === 'odt', 'downloaded starter is an ODF text file');
      // Kiosk: where the file went, no Files button. Desktop session: a button that opens Files at Downloads.
      const note = await p.locator('.sk-saved').textContent();
      ok(/Saved in Downloads as khoj-letter\.odt/.test(note), `after the download the page says where it is (${note.trim().slice(0, 60)})`);
      ok(await p.locator('#open-downloads').count() === 0, 'kiosk: no Open Downloads button');
      await p.goto(`${base}/task.html?id=${id}&lang=${lang}&khoj-session=desktop`);
      await p.locator('#get').waitFor();
      await Promise.all([p.waitForEvent('download'), p.click('#get')]);
      ok(await p.locator('#open-downloads').getAttribute('href') === 'khoj://app/files?path=Downloads', 'desktop: Open Downloads opens Files at Downloads');
      await shot(p, `task-${id}-saved-desktop-${lang}`);
      await p.goto(`${base}/task.html?id=${id}&lang=${lang}&khoj-session=kiosk`);
      await p.locator('#get').waitFor();
    }
    await p.locator('details.sk-step-hint').first().evaluate(d => { d.open = true; });
    const [fc] = await Promise.all([p.waitForEvent('filechooser'), p.click('#choose')]);
    await fc.setFiles(join(out, lo, `${id}.${variant}.${ext}`));
    await p.locator(`#checks-panel[data-passed="${variant === 'solved'}"]`).waitFor({ timeout: 10000 });
    await shot(p, `task-${id}-${variant}-${lang}`, { fullPage: true });
  }
  await p.goto(base + '/office.html?lang=en');
  await p.locator('.sk-task').first().waitFor();
  const done = await p.locator('.sk-task.is-done').count();
  ok(done === 3, `office list shows 3 tasks done (got ${done})`);
  await shot(p, 'office-en-progress', { fullPage: true });
  await c.close();
}

try {
  if (mode === 'typing') await typing();
  else if (mode === 'export') await exportFiles();
  else if (mode === 'check') await check();
  else throw new Error('mode: typing | export | check');
} catch (e) {
  fail('crashed: ' + (e.stack || e));
}
await browser.close();
if (failures.length) {
  console.log(`\n${failures.length} failure(s):\n` + failures.map(f => '  - ' + f).join('\n'));
  process.exit(1);
}
console.log('\nall good');
void readdirSync;
