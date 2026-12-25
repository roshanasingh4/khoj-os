// One student action on a stand-in lab PC, run by exam/tests/e2e.mjs inside the client container as the student:
//
//   node step.mjs OUT ACTION [ARGS...]
//
// It opens the exam page (http://127.0.0.1:8760/) in Chromium with a profile that survives between steps (and
// between power cuts), does the action, saves a screenshot OUT/<name>.png, prints one JSON line and exits.
import os from 'node:os';
import { chromium } from 'playwright';

const [out, action, ...args] = process.argv.slice(2);
const PAGE = 'http://127.0.0.1:8760/';
const ctx = await chromium.launchPersistentContext(`${os.homedir()}/exam-profile`, {
  viewport: { width: 1366, height: 768 }, deviceScaleFactor: 1, bypassCSP: true, locale: 'en-IN', timezoneId: 'Asia/Kolkata',
});
const page = ctx.pages()[0] || await ctx.newPage();
const errors = [];
page.on('pageerror', e => errors.push(String(e)));
page.on('console', m => { if (m.type() === 'error' && !/Failed to load resource/.test(m.text())) errors.push(m.text()); });
page.on('response', r => { if (r.status() >= 400 && !/favicon/.test(r.url())) errors.push(`${r.status()} ${r.url()}`); });

const result = { action, ok: true };
const shot = async (name) => { await page.waitForTimeout(400); await page.screenshot({ path: `${out}/${name}.png`, timeout: 10000 }).catch(e => console.error('screenshot', name, e.message)); };
const phase = async (want, ms = 30000) => {
  await page.waitForFunction(w => w.split(',').includes(document.getElementById('app')?.dataset.phase), want, { timeout: ms });
};
const state = () => page.evaluate(() => fetch('/api/v1/state?have=x').then(r => r.json()));

async function open(lang) {
  await page.goto(PAGE, { waitUntil: 'domcontentloaded' });
  if (lang) {
    await page.evaluate(l => localStorage.setItem('khoj.lang', l), lang);
    await page.reload({ waitUntil: 'domcontentloaded' });
  }
  await page.waitForFunction(() => document.getElementById('app')?.dataset.phase, null, { timeout: 20000 });
}

// Answers whatever question cards are on screen: the first option, a number, or some text or code.
async function answerVisible(limit = 99) {
  let n = 0;
  for (const card of await page.locator('article.ex-card[data-card]').all()) {
    if (n >= limit) break;
    if (await card.locator('input[type=radio]').count()) {
      const r = card.locator('input[type=radio]:not([disabled])');
      if (await r.count()) { await card.locator('label.ex-opt').nth(1 % await r.count()).click(); n++; }
    } else if (await card.locator('.ex-answer input').count()) {
      await card.locator('.ex-answer input').fill('4'); n++;
    } else if (await card.locator('textarea.ex-code').count()) {
      const ta = card.locator('textarea.ex-code');
      await ta.click();
      await ta.press('End');
      await page.keyboard.type('\nfor i in range(1, 11):\n');
      await page.keyboard.press('Tab');
      await page.keyboard.type('print(n, "x", i, "=", n * i)');
      n++;
    } else if (await card.locator('.ex-answer textarea').count()) {
      await card.locator('.ex-answer textarea').fill('The a tag, with the address in href. ध्वनि को माध्यम चाहिए।'); n++;
    }
  }
  await page.waitForTimeout(800); // the 500 ms save debounce
  return n;
}

async function answerAll({ stopAfter = 1e9, shots = '' } = {}) {
  let done = 0;
  for (let guard = 0; guard < 40 && done < stopAfter; guard++) {
    done += await answerVisible(stopAfter - done);
    if (shots && guard === 0) await shot(shots);
    const next = page.locator('[data-act="next"]');
    if (done < stopAfter && await next.count()) { await next.click(); await page.waitForTimeout(300); continue; }
    break;
  }
  return done;
}

async function submitNow(name) {
  const review = page.locator('[data-act="review"]');
  if (await review.count()) {
    await review.click();
    await shot(name + '-review');
  }
  await page.locator('[data-act="submit"]').first().click();
  await page.locator('dialog.k-dialog').waitFor();
  await shot(name + '-confirm');
  await page.locator('dialog.k-dialog button[value="ok"]').click();
  await phase('submitted', 30000);
  await shot(name);
}

try {
  switch (action) {
    case 'shot': { // shot NAME [LANG]
      await open(args[1]);
      result.phase = await page.evaluate(() => document.getElementById('app').dataset.phase);
      await shot(args[0]);
      break;
    }
    case 'login': { // login ROLL NAME [LANG] [WANT]
      await open(args[2]);
      await phase('login');
      await shot(args[1] + '-before');
      await page.locator('#roll').fill(args[0]);
      await page.locator('form.ex-roll button[type=submit]').click();
      await phase(args[3] || 'answering');
      await page.waitForTimeout(600);
      await shot(args[1]);
      result.phase = await page.evaluate(() => document.getElementById('app').dataset.phase);
      break;
    }
    case 'notmine': { // notmine NAME : on the waiting screen, take the roll number back
      await open();
      await phase('pending');
      await page.locator('[data-act="cancel"]').click();
      await phase('login');
      await page.waitForTimeout(400);
      await shot(args[0]);
      result.phase = await page.evaluate(() => document.getElementById('app').dataset.phase);
      break;
    }
    case 'langs': { // langs CODE NAME : open the language picker, then choose CODE
      await open('en');
      const before = await page.locator('#app').innerText();
      await page.locator('[data-act="lang"]').first().click();
      await page.locator('.k-pop [data-lang]').first().waitFor();
      result.count = await page.locator('.k-pop [data-lang]').count();
      await shot(args[1] + '-open');
      await page.locator(`.k-pop [data-lang="${args[0]}"]`).click();
      await page.waitForTimeout(800);
      result.lang = await page.evaluate(() => document.documentElement.lang);
      result.changed = (await page.locator('#app').innerText()) !== before;
      await shot(args[1] + '-' + args[0]);
      await page.evaluate(() => localStorage.setItem('khoj.lang', 'en'));
      break;
    }
    case 'answer': { // answer N NAME : answer up to N questions, moving on as the profile allows
      await open();
      await phase('answering');
      result.answered = await answerAll({ stopAfter: +args[0], shots: args[1] });
      await shot(args[1] + '-after');
      break;
    }
    case 'finish': { // finish NAME : answer the rest and submit
      await open();
      await phase('answering');
      result.answered = await answerAll({ shots: args[0] + '-paper' });
      await submitNow(args[0]);
      break;
    }
    case 'tools': { // tools NAME : open the calculator (2^10 + 24) and the rough-work pad
      await open();
      await phase('answering');
      if (await page.locator('[data-act="calc"]').count()) {
        await page.locator('[data-act="calc"]').click();
        for (const k of ['2', '^', '1', '0', '+', '2', '4', '=']) await page.locator(`[data-tool="calc"] button[data-k="${k}"]`).click();
        result.calc = await page.locator('[data-tool="calc"]').innerText();
      }
      if (await page.locator('[data-act="pad"]').count()) {
        await page.locator('[data-act="pad"]').click();
        await page.locator('[data-pad]').fill('n = 7\n7 x 1 = 7 ...');
      }
      await shot(args[0]);
      break;
    }
    case 'paste': { // paste NAME : a paste from outside the page, and leaving the page
      await open();
      await phase('answering');
      const box = page.locator('.ex-answer textarea, .ex-answer input').first();
      if (await box.count()) await box.focus();
      result.prevented = await page.evaluate(() => {
        const dt = new DataTransfer();
        dt.setData('text/plain', 'copied from somewhere else');
        const ev = new ClipboardEvent('paste', { clipboardData: dt, bubbles: true, cancelable: true });
        (document.activeElement || document.body).dispatchEvent(ev);
        return ev.defaultPrevented;
      });
      await page.evaluate(() => { window.dispatchEvent(new Event('blur')); });
      await page.waitForTimeout(500);
      await page.evaluate(() => { window.dispatchEvent(new Event('focus')); });
      await page.waitForTimeout(1500);
      await shot(args[0]);
      break;
    }
    case 'browse': { // browse URL NAME : try to leave the exam for another site
      try {
        const r = await page.goto(args[0], { waitUntil: 'domcontentloaded', timeout: 8000 });
        result.status = r?.status() ?? 0;
        result.body = (await page.locator('body').innerText()).slice(0, 80);
      } catch (e) {
        result.error = String(e.message).split('\n')[0];
      }
      await shot(args[1]);
      break;
    }
    case 'state': { // state : the agent's view, without drawing anything
      await open();
      const s = await state();
      result.state = { phase: s.phase, remaining_ms: s.remaining_ms, answered: Object.values(s.answers || {}).filter(a => a.choice != null || (a.text || '').trim()).length, roll: s.roll, unsent: s.unsent };
      break;
    }
    default:
      throw new Error('unknown action ' + action);
  }
} catch (e) {
  result.ok = false;
  result.error = String(e.stack || e);
  await page.screenshot({ path: `${out}/error-${action}-${Date.now()}.png` }).catch(() => {});
}
result.errors = errors.filter(e => !/favicon/.test(e));
console.log(JSON.stringify(result));
await ctx.close();
process.exit(result.ok ? 0 : 1);
