// End-to-end run of maths practice in Chromium (CI only), against tests/server.mjs serving the installed files.
// Two runs: English at 1366x768 and Hindi at 1024x600. A simulated Class 3-level student does the placement (and
// must be placed within ±1), then a session with a hint, a wrong answer with worked steps, a reload mid-question
// (the same question must come back), and time passing to the summary; then the skill map, the guardian view behind
// the PIN, and the printable report. Fails on page errors, console errors and any request off the local origin.
// Usage: node flow.mjs http://127.0.0.1:8730 out/
import { chromium } from 'playwright';
import { mkdirSync } from 'node:fs';

const base = process.argv[2] ?? 'http://127.0.0.1:8730';
const out = process.argv[3] ?? 'out';
mkdirSync(out, { recursive: true });
const PIN = '4826';
const THETA = 2.5;          // the simulated student: knows every skill easier than this (end of Class 2, into Class 3)
const errors = [];
const fail = msg => { errors.push(msg); console.log(`::error title=flow::${String(msg).slice(0, 800)}`); };

const browser = await chromium.launch();

async function run({ lang, width, height, tag }) {
  const ctx = await browser.newContext({ viewport: { width, height }, locale: lang === 'hi' ? 'hi-IN' : 'en-IN', timezoneId: 'Asia/Kolkata' });
  // The school opted in to impact reports for the English run (a fake fleet agent), and not for the Hindi run.
  const agent = lang === 'en' ? '/__agent' : '/__agent-off';
  await ctx.addInitScript(([l, a]) => {
    localStorage.setItem('khoj.practice.test', '1'); localStorage.setItem('khoj.practice.agent', a);
    if (!localStorage.getItem('khoj.lang')) localStorage.setItem('khoj.lang', l);
  }, [lang, agent]);
  const page = await ctx.newPage();
  page.on('pageerror', e => fail(`${tag}: page error: ${e}`));
  page.on('console', m => {
    if (m.type() !== 'error') return;
    if (/Failed to load resource/.test(m.text()) && /pin\/check/.test(m.location().url)) return;   // the wrong-PIN test
    // Optional modules of other components that the shared runtime loads when they are installed (not in this test).
    if (/Failed to load resource/.test(m.text()) && !new URL(m.location().url || base, base).pathname.startsWith('/practice/') &&
        !new URL(m.location().url || base, base).pathname.startsWith('/shared/')) return;
    fail(`${tag}: console: ${m.text()} (${m.location().url})`);
  });
  await page.route('**/*', route => (route.request().url().startsWith(base) ? route.continue() : (fail(`${tag}: external request ${route.request().url()}`), route.abort())));
  let n = 0;
  const shot = async name => { await page.waitForTimeout(150); await page.screenshot({ path: `${out}/${tag}-${String(++n).padStart(2, '0')}-${name}.png` }); console.log('screenshot', tag, name); };
  const item = () => page.evaluate(() => window.__practice.item());

  await page.goto(`${base}/practice/`);
  await page.getByTestId('onb-start').waitFor();
  await shot('onboarding');
  await page.getByTestId('name').fill(lang === 'hi' ? 'आशा' : 'Asha');
  await page.getByTestId('class-5').click();
  await page.getByTestId('onb-start').click();

  // Placement, answered as the simulated student.
  const placeAll = async (shoot) => {
  let asked = 0, shotPl = !shoot;
  for (;;) {
    await page.locator('[data-testid=item], [data-testid=placement-done]').first().waitFor();
    if (await page.getByTestId('placement-done').count()) break;
    const it = await item();
    const knows = it.b < THETA;
    if (knows || asked % 2) await page.evaluate(r => window.__practice.fill(r), knows);
    if (!shotPl && asked >= 3) { await shot('placement-question'); shotPl = true; }
    const count = await page.getByTestId('pl-count').innerText();
    await page.getByTestId(knows || asked % 2 ? 'check' : 'skip').click();
    asked++;
    if (asked > 40) { fail(`${tag}: placement did not end`); break; }
    await page.waitForFunction(c => document.querySelector('[data-testid=placement-done]') ||
      (document.querySelector('[data-testid=pl-count]') && document.querySelector('[data-testid=pl-count]').textContent !== c), count);
  }
  return asked;
  };
  const asked = await placeAll(true);
  const level = Number(await page.getByTestId('placement-done').getAttribute('data-level'));
  const theta = Number(await page.getByTestId('placement-done').getAttribute('data-theta'));
  console.log(`::notice title=flow ${tag}::placed at level ${level} (theta ${theta}) after ${asked} questions; true level ${Math.floor(THETA) + 1}`);
  if (Math.abs(level - (Math.floor(THETA) + 1)) > 1) fail(`${tag}: placed at level ${level}, true level ${Math.floor(THETA) + 1}`);
  await shot('placement-done');
  await page.getByTestId('to-home').click();
  await page.getByTestId('home').waitFor();
  await shot('home-first');
  const impactPosts = async () => (await (await fetch(`${base}/__test/impact`)).json()).filter(x => '/' + x.agent === agent);
  // Wait for a hand-off whose today matches; returns today's totals (the last of the 7 days).
  const waitToday = async (pred, why) => {
    let last = null;
    for (let i = 0; i < 60; i++) {
      const p = await impactPosts();
      last = p.at(-1)?.body.days.at(-1) ?? null;
      if (last && pred(last, p.at(-1).body.days)) return last;
      await page.waitForTimeout(100);
    }
    fail(`${tag}: no matching impact hand-off after ${why}: ${JSON.stringify(last)}`);
    return last ?? { practice: [], checkpoints: [] };
  };
  if (lang === 'en') {
    const cps = await page.evaluate(() => window.__practice.checkpoints());
    if (!(cps?.length === 1 && cps[0].baseline === null && Number.isInteger(cps[0].levels.overall))) fail(`${tag}: first test is not the baseline checkpoint: ${JSON.stringify(cps)}`);
    if (await page.getByTestId('term-check').count()) fail(`${tag}: term check offered right after the baseline`);
    const today = await waitToday(d => d.checkpoints.length > 0, 'placement');
    console.log(`::notice title=flow ${tag}::impact hand-off after placement: ${JSON.stringify(today)}`);
    if (today.checkpoints.length !== 5 || today.checkpoints.some(c => c.grade !== 5 || c.baseline !== null || c.count !== 1)) fail(`${tag}: baseline checkpoint counts ${JSON.stringify(today.checkpoints)}`);
    if (today.practice.length !== 1 || today.practice[0].grade !== 5 || today.practice[0].profiles !== 1) fail(`${tag}: practice totals ${JSON.stringify(today.practice)}`);
  }

  // A session.
  await page.getByTestId('start').click();
  await page.getByTestId('item').waitFor();
  {
    // Check sits right under the answer, on screen even at 1024x600.
    const box = await page.getByTestId('check').boundingBox();
    if (!box || box.y + box.height > height) fail(`${tag}: Check is off screen (${JSON.stringify(box)})`);
    if (!(await page.locator('#q-time-l').innerText()).trim()) fail(`${tag}: the time bar has no label`);
  }
  await shot('session-question');
  const hint = page.getByTestId('hint');
  if (await hint.isVisible()) { await hint.click(); await page.locator('.hint').first().waitFor(); await shot('session-hint'); }
  await page.evaluate(() => window.__practice.fill(true));
  await page.getByTestId('check').click();
  await page.locator('[data-testid=fb-right]').waitFor();
  await shot('session-right');
  await page.getByTestId('next').click();
  await page.getByTestId('check').waitFor();
  await page.evaluate(() => window.__practice.fill(false));
  await page.getByTestId('check').click();
  await page.locator('[data-testid=fb-wrong]').waitFor();
  if (!(await page.locator('.steps li').count())) fail(`${tag}: no worked steps after a wrong answer`);
  if (!(await page.locator('[data-testid=your-answer], .choice.is-wrong .choice-tag').count())) fail(`${tag}: the wrong answer is not marked "Your answer"`);
  await shot('session-wrong-steps');
  await page.getByTestId('next').click();
  await page.getByTestId('check').waitFor();

  // Reload mid-question: the same question comes back (saved before it was shown).
  const before = await page.locator('.board').innerText();
  const sidBefore = (await item()).sid;
  await page.reload();
  await page.getByTestId('check').waitFor();
  const after = await page.locator('.board').innerText();
  if (after !== before || (await item()).sid !== sidBefore) fail(`${tag}: after a reload the question changed (${sidBefore} → ${(await item()).sid})`);

  // A few more right answers, then the session's time runs out.
  for (let i = 0; i < 6; i++) {
    await page.evaluate(() => window.__practice.fill(true));
    await page.getByTestId('check').click();
    await page.getByTestId('next').waitFor();
    if (i === 5) await page.evaluate(() => window.__practice.advance(16 * 60));
    await page.getByTestId('next').click();
    await page.locator('[data-testid=check], [data-testid=summary]').first().waitFor();
    if (await page.getByTestId('summary').count()) break;
  }
  if (!(await page.getByTestId('summary').count())) {
    await page.evaluate(() => window.__practice.fill(true));
    await page.getByTestId('check').click();
    await page.getByTestId('next').click();
  }
  await page.getByTestId('summary').waitFor();
  await shot('summary');
  await page.getByTestId('sum-home').click();
  await page.getByTestId('home').waitFor();
  const streak = await page.getByTestId('streak').innerText();
  if (!/1/.test(streak) && !/१/.test(streak)) fail(`${tag}: streak after one day is "${streak}"`);
  await shot('home-after');

  // Skill map.
  await page.getByTestId('to-map').click();
  await page.getByTestId('map').waitFor();
  await shot('map');
  await page.locator('.map-cell .node--mastered').first().click();
  await page.locator('dialog.k-dialog').waitFor();
  await page.waitForFunction(() => document.querySelector('dialog.k-dialog').getAnimations().every(a => a.playState === 'finished'));
  if (/State|स्थिति/.test(await page.locator('dialog.k-dialog').innerText())) fail(`${tag}: "State" in the skill dialog`);
  await shot('map-skill');
  // "Practise this" starts practice on that skill.
  const sidMap = await page.locator('.map-cell .node--mastered').first().getAttribute('data-sid');
  await page.locator('dialog.k-dialog button[value=practise]').click();
  await page.getByTestId('item').waitFor();
  if ((await item()).sid !== sidMap) fail(`${tag}: "Practise this" opened ${(await item()).sid}, not ${sidMap}`);
  await shot('map-practise-this');
  await page.getByTestId('check').waitFor();
  await page.goto(`${base}/practice/#/map`);
  await page.getByTestId('map').waitFor();
  // Hindi: the chapter is named in Hindi (book, class, chapter number), not with an English title.
  if (lang === 'hi') {
    await page.locator('.map-cell .node').first().click();
    await page.locator('dialog.k-dialog').waitFor();
    const txt = await page.locator('dialog.k-dialog').innerText();
    if (!/अध्याय/.test(txt) || /Math-Magic/.test(txt)) fail(`${tag}: Hindi chapter reference: ${txt}`);
    await page.keyboard.press('Escape');
  }

  // Guardian view behind the PIN.
  await page.goto(`${base}/practice/#/guardian`);
  await page.getByTestId('pin').waitFor();
  await page.getByTestId('pin').fill('1111');
  await page.getByTestId('pin-open').click();
  await page.waitForFunction(() => document.querySelector('[data-testid=pin-error]').textContent.length > 0);
  if (!/ask the person|पूछें/.test(await page.getByTestId('pin-error').innerText())) fail(`${tag}: a wrong PIN gives no next step`);
  await shot('guardian-pin-wrong');
  await page.getByTestId('pin').fill(PIN);
  await page.getByTestId('pin-open').click();
  await page.getByTestId('guardian').waitFor();
  const lvl = await page.getByTestId('level').innerText();
  if (!lvl.trim()) fail(`${tag}: no level text in the guardian view`);
  await shot('guardian');
  await page.evaluate(() => window.scrollTo(0, document.body.scrollHeight));
  await shot('guardian-settings');
  if (lang === 'hi') {
    await page.locator('[data-deva="1"]').click();
    await page.getByTestId('guardian').waitFor();
    await shot('guardian-deva-digits');
  }
  // The "not counted" switch (school impact reports), behind the PIN.
  const counted = page.getByTestId('counted');
  if (!(await counted.count())) fail(`${tag}: no "not counted" switch in the guardian view`);
  if (lang === 'en') {
    await page.locator('[data-counted="0"]').click();
    await page.locator('[data-counted="0"][aria-checked="true"]').waitFor();
    await counted.scrollIntoViewIfNeeded();
    await shot('guardian-not-counted');
    // Nothing of this profile, on any of the 7 days.
    await waitToday((d, days) => days.every(x => !x.practice.length && !x.checkpoints.length), 'not counted');
    await page.locator('[data-counted="1"]').click();
    await page.locator('[data-counted="1"][aria-checked="true"]').waitFor();
    const on = await waitToday(d => d.practice.length > 0, 'counted again');
    console.log(`::notice title=flow ${tag}::impact hand-off for today: ${JSON.stringify(on)}`);
    if (!(on.practice[0]?.active === 1 && on.practice[0].minutes >= 15 && on.practice[0].items >= 1)) fail(`${tag}: today's practice totals ${JSON.stringify(on.practice)}`);
  }
  await page.getByTestId('to-report').click();
  await page.getByTestId('report').waitFor();
  await shot('report');
  await page.emulateMedia({ media: 'print' });
  await shot('report-print');
  await page.emulateMedia({ media: 'screen' });

  // The term check: move the baseline to last term, and the home screen offers this term's check.
  await page.goto(`${base}/practice/#/home`);
  await page.getByTestId('home').waitFor();
  if (lang === 'en') {
    await page.evaluate(async () => {
      const [c] = await window.__practice.checkpoints();
      await window.__practice.setCheckpoints([{ ...c, term: '2000-01-T1', date: '2000-06-01' }]);
    });
    await page.reload();
    await page.getByTestId('term-check').waitFor();
    await shot('home-term-check');
    await page.getByTestId('start-check').click();
    const askedCheck = await placeAll(false);
    await shot('term-check-done');
    const cps = await page.evaluate(() => window.__practice.checkpoints());
    if (cps.length !== 2 || !cps[1].baseline || !/^\d{4}-\d{2}-T[123]$/.test(cps[1].term) || cps[1].term === '2000-01-T1') fail(`${tag}: term check not kept with its baseline: ${JSON.stringify(cps)}`);
    const today = await waitToday(d => d.checkpoints.some(c => c.baseline !== null), 'the term check');
    console.log(`::notice title=flow ${tag}::term check after ${askedCheck} questions; hand-off: ${JSON.stringify(today.checkpoints)}`);
    if (today.checkpoints.length !== 5 || today.checkpoints.some(c => !Number.isInteger(c.baseline) || c.count !== 1)) fail(`${tag}: term check counts ${JSON.stringify(today.checkpoints)}`);
    await page.getByTestId('to-home').click();
    await page.getByTestId('home').waitFor();
    if (await page.getByTestId('term-check').count()) fail(`${tag}: term check offered twice in one term`);
  } else {
    if (await page.getByTestId('term-check').count()) fail(`${tag}: term check offered without the school's opt-in`);
    if ((await impactPosts()).length) fail(`${tag}: impact totals handed on without the school's opt-in`);
  }

  // Pictures on the board, one per kind of picture.
  await page.goto(`${base}/practice/#/home`);
  await page.getByTestId('home').waitFor();
  const skills = await page.evaluate(() => window.__practice.skills());
  const seenVisual = new Set();
  let pics = 0;
  for (const s of skills) {
    if (pics >= (lang === 'hi' ? 6 : 24)) break;
    const r = await page.evaluate(id => window.__practice.show(id, 3), s.id);
    const key = r.visual ?? (r.kind === 'choice' || r.kind === 'multi' || r.kind === 'expr' ? 'kind-' + r.kind : null);
    if (!key || seenVisual.has(key)) continue;
    seenVisual.add(key); pics++;
    await shot(`board-${key}-${s.id}`);
  }

  // The parent dashboard got daily totals only.
  const posted = await (await fetch(`${base}/__test/daily`)).json();
  if (!posted.length) fail(`${tag}: no daily totals were sent`);
  else {
    const last = posted.at(-1).days.at(-1);
    console.log(`::notice title=flow ${tag}::daily totals sent: ${JSON.stringify(posted.at(-1))}`);
    if (!(last.minutes >= 15)) fail(`${tag}: daily minutes ${last.minutes}, expected at least 15`);
  }
  await ctx.close();
}

await run({ lang: 'en', width: 1366, height: 768, tag: 'en-1366' });
await run({ lang: 'hi', width: 1024, height: 600, tag: 'hi-1024' });
await browser.close();
if (errors.length) { console.error(`${errors.length} problem(s):\n` + errors.join('\n')); process.exit(1); }
console.log('flow passed');
