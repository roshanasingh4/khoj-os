// End-to-end test of the classroom tools: 1 teacher container, 3 lab-PC agent containers (run-e2e.sh).
// A phone (the teacher remote) and a student phone are Playwright mobile pages; each lab PC's kiosk is a desktop page.
// Checks: pairing (by mDNS, with a wrong code first), push page (all and chosen), lock and unlock, signed commands
// only (unsigned and wrongly signed are refused), a quiz round trip, register and CSV, weekly summary, and that the
// class survives the teacher server restarting (a power cut). Screenshots go to $OUT/screens.
import { chromium, devices } from 'playwright';
import { execFileSync } from 'node:child_process';
import { generateKeyPairSync, sign } from 'node:crypto';
import { writeFileSync, readFileSync, mkdirSync } from 'node:fs';
import { join } from 'node:path';

const T = process.env.TEACHER_IP;
const PCS = process.env.PC_IPS.split(' ');
const OUT = process.env.OUT || 'out';
const SHOTS = join(OUT, 'screens');
mkdirSync(SHOTS, { recursive: true });
const DISPLAY = `http://${T}:8745`;
const LAN = `http://${T}:8744`;
const pcUI = i => `http://${PCS[i]}:8742`;

const results = [];
let failed = 0;
function check(name, ok, detail = '') {
  results.push({ name, ok: !!ok, detail: String(detail).slice(0, 500) });
  if (!ok) failed++;
  console.log(`${ok ? 'ok  ' : 'FAIL'} ${name}${detail && !ok ? ': ' + detail : ''}`);
}
async function step(name, fn) {
  try { await fn(); } catch (e) { check(name, false, e.stack || e); }
}
const sleep = ms => new Promise(r => setTimeout(r, ms));
async function until(fn, ms = 15000, every = 300) {
  const end = Date.now() + ms;
  let last;
  while (Date.now() < end) {
    try { last = await fn(); if (last) return last; } catch (e) { last = e; }
    await sleep(every);
  }
  return null;
}
const getJSON = async u => (await fetch(u, { cache: 'no-store' })).json();
const postJSON = async (u, body) => {
  const r = await fetch(u, { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body) });
  return { status: r.status, body: await r.json().catch(() => ({})) };
};
const display = () => getJSON(`${DISPLAY}/api/classroom/teacher/display`);
const pcState = i => getJSON(`${pcUI(i)}/api/classroom/state`);
const shot = async (page, name, opts = {}) => {
  // A full-page capture stitches sticky headers over the page; make them static for the picture only.
  const tag = opts.fullPage ? await page.addStyleTag({ content: '.c-remote .c-board, .c-tabs, .c-endbar { position: static !important; max-height: none !important; }' }) : null;
  await page.screenshot({ path: join(SHOTS, name + '.png'), ...opts });
  if (tag) await tag.evaluate(e => e.remove());
};

const browser = await chromium.launch();
const desk = await browser.newContext({ viewport: { width: 1280, height: 800 }, deviceScaleFactor: 1 });
const phoneCtx = await browser.newContext({ ...devices['Pixel 7'], acceptDownloads: true });
const studentCtx = await browser.newContext({ ...devices['Pixel 7'] });
const pageErrors = [];
for (const c of [desk, phoneCtx, studentCtx]) c.on('page', p => p.on('pageerror', e => pageErrors.push(`${p.url()}: ${e.message}`)));

let remoteURL = '';
let pairCode = '';
const kiosks = [];
let phone;

// ---------- the teacher screen and its QR code ----------
const disp = await desk.newPage();
await step('teacher screen shows the phone QR code and the class code', async () => {
  await disp.goto(`${DISPLAY}/classroom/display/`);
  await disp.locator('#remote-qr svg').waitFor({ timeout: 15000 });
  pairCode = (await disp.locator('#pair-code').textContent()).replace(/\s/g, '');
  check('class code is 6 digits', /^\d{6}$/.test(pairCode), pairCode);
  await shot(disp, '01-teacher-screen');
  await disp.locator('#remote-qr').screenshot({ path: join(SHOTS, 'qr-remote.png') });
  remoteURL = execFileSync('zbarimg', ['--raw', '-q', join(SHOTS, 'qr-remote.png')]).toString().trim();
  check('QR code scans to the remote URL', remoteURL.startsWith(`${LAN}/classroom/remote/#c=`), remoteURL);
});

// ---------- pairing: PC 1 through its own screen (wrong code first), PCs 2 and 3 through the kiosk API ----------
await step('pairing', async () => {
  const pc = await desk.newPage();
  await pc.goto(`${pcUI(0)}/classroom/`);
  await pc.locator('#code').waitFor({ timeout: 15000 });
  const found = await until(async () => (await pc.locator('[data-class]').count()) > 0, 20000);
  check('PC 1 finds the class by mDNS', found);
  await shot(pc, '02-pc-join');
  const wrong = pairCode === '000000' ? '111111' : '000000';
  await pc.fill('#code', wrong);
  await pc.click('#join button[type=submit]');
  await pc.locator('#err:not(:empty)').waitFor({ timeout: 15000 });
  check('a wrong class code is refused', /not right/.test(await pc.locator('#err').textContent()));
  check('PC 1 is not paired after the wrong code', !(await pcState(0)).paired);
  await shot(pc, '03-pc-wrong-code');
  await pc.fill('#code', pairCode);
  await pc.click('#join button[type=submit]');
  await pc.getByRole('heading', { name: /This computer is in Class 7 A/ }).waitFor({ timeout: 20000 });
  for (const i of [1, 2]) {
    const r = await postJSON(`${pcUI(i)}/api/classroom/pair`, { code: pairCode });
    check(`PC ${i + 1} pairs with the code`, r.status === 200 && r.body.paired, JSON.stringify(r.body));
  }
  const online = await until(async () => (await display()).seats_online === 3, 20000);
  check('all 3 PCs are online on the teacher screen', online);
  await pc.close();
});

// ---------- the phone becomes the remote ----------
await step('phone remote', async () => {
  phone = await phoneCtx.newPage();
  await phone.goto(remoteURL);
  await phone.locator('#app:not([hidden])').waitFor({ timeout: 15000 });
  const self = await phone.evaluate(async () => (await import('/classroom/lib/sha256.js')).selfTest());
  check('SHA-256 in the phone page matches known answers', self);
  await until(async () => (await phone.locator('.c-seat').count()) === 3, 10000);
  check('remote shows 3 desks', (await phone.locator('.c-seat').count()) === 3);
  await shot(phone, '04-remote-home');
  // The same QR code can't make a second phone the remote.
  const other = await studentCtx.newPage();
  await other.goto(remoteURL);
  await other.locator('#connect:not([hidden])').waitFor({ timeout: 10000 });
  check('a used QR code does not work again', /already used/.test(await other.locator('#connect-body').textContent()));
  await other.close();
  check('the teacher screen hides the QR code once the phone is connected',
    await until(async () => (await display()).remote === null, 6000));
});

// ---------- class list and sign-in at the PCs ----------
const names = ['Asha Kumari', 'Bilal Khan', 'Chitra Devi', 'Dev Sharma', 'Esha Patel', 'Farhan Ali'];
await step('register', async () => {
  await phone.click('[data-tab="register"]');
  await phone.locator('#roster').waitFor();
  await shot(phone, '05-remote-register-empty');
  await phone.fill('#roster', names.map((n, i) => `${i + 1}, ${n}`).join('\n'));
  await phone.click('[data-roster-save]');
  await phone.locator('.c-mark').first().waitFor();
  check('class list saved', (await phone.locator('.c-mark').count()) === 6);

  for (let i = 0; i < 3; i++) {
    const k = await desk.newPage();
    await k.goto(`${pcUI(i)}/`);
    kiosks.push(k);
  }
  const pc1 = await desk.newPage();
  await pc1.goto(`${pcUI(0)}/classroom/`);
  await until(async () => (await pc1.locator('[data-sid]').count()) === 6, 15000);
  await pc1.getByRole('button', { name: 'Asha Kumari' }).click();
  await pc1.getByRole('button', { name: 'Bilal Khan' }).click();
  await shot(pc1, '06-pc-who-is-here');
  await pc1.click('#done');
  await pc1.locator('text=At this computer: Asha Kumari, Bilal Khan').waitFor({ timeout: 10000 });
  await pc1.close();
  const st2 = await pcState(1);
  await postJSON(`${pcUI(1)}/api/classroom/signin`, { students: [st2.roster.find(s => s.name === 'Chitra Devi').id] });
  const st3 = await pcState(2);
  await postJSON(`${pcUI(2)}/api/classroom/signin`, { students: [st3.roster.find(s => s.name === 'Dev Sharma').id] });

  const four = await until(async () => {
    await phone.click('[data-tab="register"]');
    await phone.locator('#reg-count').waitFor();
    return (await phone.locator('#reg-count').textContent()).trim() === '4';
  }, 15000, 1000);
  check('register fills itself from the PC sign-ins (4 present)', four, await phone.locator('#reg-count').textContent());
  const esha = phone.locator('.c-reg-row', { hasText: 'Esha Patel' }).locator('.c-mark');
  await esha.click();
  await until(async () => (await esha.getAttribute('data-present')) === 'true', 5000);
  check('teacher marks a student present by hand', (await phone.locator('#reg-count').textContent()).trim() === '5');
  await shot(phone, '07-remote-register');
  // One tap marks the rest present; Undo in the toast puts the marks back.
  await phone.click('[data-all]');
  check('"Mark everyone else present" marks all 6 present', await until(async () => (await phone.locator('#reg-count').textContent()).trim() === '6', 5000));
  check('the button goes once everyone is present', (await phone.locator('[data-all]').count()) === 0);
  await phone.click('.k-toasts [data-undo]');
  check('Undo puts the marks back (5 present)', await until(async () => {
    await phone.click('[data-tab="register"]');
    return (await phone.locator('#reg-count').textContent()).trim() === '5';
  }, 8000, 1000));
  const [dl] = await Promise.all([phone.waitForEvent('download'), phone.click('[data-csv]')]);
  const csvPath = join(OUT, 'register.csv');
  await dl.saveAs(csvPath);
  const csv = readFileSync(csvPath, 'utf8');
  check('register CSV has the students and days', csv.includes('Roll,Name') && csv.includes('Asha Kumari') && /Farhan Ali,A/.test(csv), csv.slice(0, 300));
  check('the remote shows who is at each desk', await until(async () => /Asha Kumari/.test(await phone.locator('#seats').textContent()), 8000));
});

// ---------- show a chapter to every PC, then a page to one PC ----------
await step('show to class', async () => {
  await phone.click('[data-tab="show"]');
  await phone.getByRole('radio', { name: 'Class 7' }).click();
  await phone.getByRole('button', { name: /Demo Science 7/ }).click();
  await phone.getByRole('button', { name: /Chapter 2: Air and weather/ }).click();
  await phone.fill('#page', '4');
  await shot(phone, '08-remote-show-chapter');
  await phone.click('[data-show="go-book"]');
  for (let i = 0; i < 3; i++) {
    const ok = await until(async () => kiosks[i].url().includes('/books/page?f=demosci702&p=4'), 15000);
    check(`PC ${i + 1} opens the chapter`, ok, kiosks[i].url());
  }
  await kiosks[0].locator('#what:not(:empty)').waitFor();
  await shot(kiosks[0], '09-pc-shown-chapter');
  // Choose PC 2 only, then push the coding app.
  await phone.locator('.c-seat', { hasText: 'PC 02' }).click();
  check('target says 1 chosen computer', /1 chosen/.test(await phone.locator('#target').textContent()));
  await phone.getByRole('radio', { name: 'Web page' }).click();
  await shot(phone, '10-remote-show-one');
  await phone.locator('[data-quick="/coding/"]').click();
  check('PC 2 opens the page pushed to it', await until(async () => kiosks[1].url().endsWith('/coding/'), 15000), kiosks[1].url());
  await sleep(1500);
  check('PCs 1 and 3 stay where they were', kiosks[0].url().includes('/books/page') && kiosks[2].url().includes('/books/page'), kiosks[0].url() + ' ' + kiosks[2].url());
  // PC 2 stays chosen: changing tabs must clear it.
});

// ---------- lock all screens with a message, then unlock ----------
await step('lock and unlock', async () => {
  await phone.click('[data-tab="lock"]');
  check('the desk chosen on Show is not chosen on Lock', /Lock all 3/.test(await phone.locator('[data-lock="on"]').textContent()) &&
    (await phone.locator('.c-seat[aria-pressed="true"]').count()) === 0, await phone.locator('[data-lock="on"]').textContent());
  await phone.getByRole('button', { name: 'Stop and listen' }).click();
  await phone.click('[data-lock="on"]');
  for (let i = 0; i < 3; i++) {
    const ok = await until(async () => (await kiosks[i].locator('.c-lockscreen').count()) === 1, 10000);
    check(`PC ${i + 1} is locked`, ok);
  }
  check('lock screen shows the message', /Stop and listen/.test(await kiosks[0].locator('.c-lockscreen').textContent()));
  await kiosks[0].keyboard.type('hello');
  check('keys do nothing on a locked screen', (await kiosks[0].locator('.c-lockscreen').count()) === 1);
  await shot(kiosks[0], '11-pc-locked');
  await until(async () => (await phone.locator('.c-seat[data-state="locked"]').count()) === 3, 8000);
  await shot(phone, '12-remote-locked');
  await phone.click('[data-lock="off"]');
  for (let i = 0; i < 3; i++) {
    const ok = await until(async () => (await kiosks[i].locator('.c-lockscreen').count()) === 0, 10000);
    check(`PC ${i + 1} is unlocked`, ok);
  }
});

// ---------- only commands signed by the class key are followed ----------
await step('unsigned commands are refused', async () => {
  const hello = await getJSON(`http://${PCS[0]}:8743/v1/hello`);
  const evil = { type: 'sync', class: hello.class_id, seq: 2 ** 50, to: hello.device_id, class_name: 'x',
    state: { lock: { message: 'Not from the teacher' }, show: null, quiz: null }, roster_version: 0 };
  const payload = Buffer.from(JSON.stringify(evil)).toString('base64');
  const cmd = `http://${PCS[0]}:8743/v1/command`;
  const r1 = await postJSON(cmd, { payload, sig: '' });
  check('an unsigned command is refused (401)', r1.status === 401, JSON.stringify(r1));
  const { privateKey } = generateKeyPairSync('ed25519');
  const sig = sign(null, Buffer.concat([Buffer.from('khoj-classroom/1 sync\n'), Buffer.from(JSON.stringify(evil))]), privateKey).toString('base64');
  const r2 = await postJSON(cmd, { payload, sig });
  check('a command signed with another key is refused (401)', r2.status === 401, JSON.stringify(r2));
  const r3 = await postJSON(cmd, { nonsense: true });
  check('a malformed command is refused', r3.status >= 400, JSON.stringify(r3));
  await sleep(1000);
  check('the refused commands changed nothing', (await pcState(0)).lock === null && (await kiosks[0].locator('.c-lockscreen').count()) === 0);
  const r4 = await postJSON(`${LAN}/classroom/api/remote/lock`, { message: 'x' });
  check('the remote API refuses a request without the phone key (401)', r4.status === 401, JSON.stringify(r4));
  const r5 = await postJSON(`${LAN}/classroom/api/agent/report`, { payload, sig });
  check('the teacher refuses a forged PC report', r5.status === 401 || r5.status === 404, JSON.stringify(r5));
});

// ---------- a quiz: 3 PCs and a student phone answer, results live, end, score, paper ----------
await step('quiz round trip', async () => {
  await phone.click('[data-tab="quiz"]');
  await phone.locator('[data-start="bank-sci6-food"]').waitFor();
  await shot(phone, '13-remote-quiz-list');
  await phone.click('[data-start="bank-sci6-food"]');
  for (let i = 0; i < 3; i++) {
    check(`PC ${i + 1} opens the quiz`, await until(async () => kiosks[i].url().includes('/classroom/quiz/'), 15000), kiosks[i].url());
  }
  const k = kiosks[0];
  await k.locator('.c-quiz-q').waitFor();
  await shot(k, '14-pc-quiz');
  // PC 1: all right (Rice, True, Herbivore, False, 6).
  for (const c of ['2', '0', '0', '1']) {
    await k.locator(`[data-choice="${c}"]`).click();
    await k.waitForTimeout(700);
  }
  await k.fill('#num', '6');
  await k.click('#numf button[type=submit]');
  await k.locator('text=All your answers are with your teacher.').waitFor({ timeout: 10000 });
  // PC 2: two answers, one wrong.
  await kiosks[1].locator('[data-choice="0"]').click();
  await kiosks[1].waitForTimeout(700);
  await kiosks[1].locator('[data-choice="0"]').click();
  // PC 3: through the kiosk API.
  const st = await pcState(2);
  await postJSON(`${pcUI(2)}/api/classroom/answer`, { quiz: st.quiz.id, question: 'q1', choice: '2' });

  // A student's phone through the hub.
  const live = (await display()).quiz;
  check('the teacher screen shows the join code', /^\d{4}$/.test(live?.join_code || ''), JSON.stringify(live));
  const sp = await studentCtx.newPage();
  await sp.goto(`${LAN}/classroom/join/`);
  await sp.fill('#code', live.join_code);
  await shot(sp, '15-student-phone-code');
  await sp.click('#f-code button[type=submit]');
  await sp.getByRole('button', { name: 'Esha Patel' }).click();
  await sp.click('[data-start]');
  for (const c of ['2', '0', '1']) {
    await sp.locator(`[data-choice="${c}"]`).click();
    await sp.waitForTimeout(400);
  }
  await shot(sp, '16-student-phone-question');
  await sp.locator('[data-choice="1"]').click();
  await sp.waitForTimeout(400);
  await sp.fill('#num', '8');
  await sp.click('#f-num button[type=submit]');
  await sp.locator('text=All done').waitFor({ timeout: 10000 });

  const counted = await until(async () => {
    const d = await display();
    return d.quiz && d.quiz.questions[0].answered === 4 ? d.quiz : null;
  }, 10000);
  check('live results count every answer (4 on question 1)', counted, JSON.stringify(counted?.questions?.[0]));
  await disp.waitForTimeout(2500);
  await shot(disp, '17-teacher-screen-quiz');
  await disp.locator('#join-qr').screenshot({ path: join(SHOTS, 'qr-join.png') });
  const joinURL = execFileSync('zbarimg', ['--raw', '-q', join(SHOTS, 'qr-join.png')]).toString().trim();
  check('the quiz QR code on the teacher screen scans to the join page with the code', joinURL.endsWith(`/classroom/join/?code=${live.join_code}`), joinURL);
  check('the remote shows the join QR code first', (await phone.locator('.c-joincard > :first-child svg').count()) === 1);
  await phone.waitForTimeout(2500);
  check('the remote sums up who answered in one line', await until(async () => /5 of 6 answered/.test(await phone.locator('.c-whocount').textContent()), 8000),
    await phone.locator('.c-whocount').textContent().catch(() => ''));
  check('End quiz stays in view while the results are long', await phone.locator('.c-endbar [data-end]').isVisible());
  await phone.click('[data-who]');
  check('Show all lists the names', await until(async () => /Esha Patel/.test(await phone.locator('.c-who').textContent()), 5000));
  await shot(phone, '18-remote-quiz-live', { fullPage: true });

  await phone.click('[data-end]');
  await phone.locator('dialog button', { hasText: 'End quiz' }).click();
  await phone.locator('text=Average score').waitFor({ timeout: 10000 });
  await shot(phone, '19-remote-quiz-results', { fullPage: true });
  await k.locator('.c-score').waitFor({ timeout: 10000 });
  check('PC 1 sees its score (5 of 5)', /5 of 5/.test(await k.locator('.c-score').textContent()), await k.locator('.c-score').textContent());
  await shot(k, '20-pc-quiz-score');
  const after = await postJSON(`${pcUI(2)}/api/classroom/answer`, { quiz: st.quiz.id, question: 'q2', choice: '0' });
  check('answers after the end are refused', after.status === 409, JSON.stringify(after));
  await sp.close();

  // The paper version, from the teacher screen.
  const paper = await desk.newPage();
  await paper.goto(`${DISPLAY}/classroom/print/?id=bank-sci6-food`);
  await paper.locator('#withkey').waitFor();
  check('the paper quiz has no answer key until the teacher asks for it', (await paper.locator('.c-key').count()) === 0 && (await paper.locator('.c-paper > ol > li').count()) === 5);
  await paper.check('#withkey');
  await paper.locator('.c-key').waitFor();
  check('ticking "Print answer key" adds the key on its own page', /Answer key/.test(await paper.textContent('.c-key')) &&
    await paper.locator('.c-key').evaluate(e => getComputedStyle(e).breakBefore === 'page'));
  await shot(paper, '21-paper-quiz', { fullPage: true });
  await paper.emulateMedia({ media: 'print' });
  await paper.pdf?.({ path: join(OUT, 'paper-quiz.pdf'), format: 'A4' }).catch(() => {});
  await paper.close();
});

// ---------- weekly summary: class totals only ----------
await step('weekly summary', async () => {
  await phone.click('[data-tab="quiz"]');
  await phone.locator('[data-back]').click().catch(() => {});
  await phone.click('[data-tab="week"]');
  await phone.locator('.c-stats').waitFor();
  const text = await phone.locator('#main').textContent();
  check('summary counts the quiz and the pages shown', /Quizzes\s*1/.test(text) && /Pages shown\s*2/.test(text), text.slice(0, 300));
  check('summary names no student', !names.some(n => text.includes(n)));
  await shot(phone, '22-remote-week', { fullPage: true });
});

// ---------- Hindi ----------
await step('Hindi', async () => {
  await phone.click('#lang');
  await phone.click('[data-tab="show"]');
  await phone.waitForTimeout(500);
  check('remote switches to Hindi', /दिखाएँ/.test(await phone.locator('#tabs').textContent()));
  await shot(phone, '23-remote-hindi');
  const pc = await desk.newPage();
  await pc.goto(`${pcUI(0)}/classroom/`);
  await pc.evaluate(() => localStorage.setItem('khoj.lang', 'hi'));
  await pc.reload();
  await pc.locator('h1').waitFor();
  await pc.waitForTimeout(800);
  check('PC screen in Hindi', /कंप्यूटर/.test(await pc.locator('#pc').textContent()));
  await shot(pc, '24-pc-hindi');
  await pc.evaluate(() => localStorage.setItem('khoj.lang', 'en'));
  await pc.close();
  await phone.click('#lang');
});

// ---------- the teacher server restarts (a power cut): pairing, phone and class survive ----------
await step('teacher restart', async () => {
  execFileSync('docker', ['restart', '-t', '2', 'teacher']);
  const back = await until(async () => (await display()).seats_online === 3, 30000, 1000);
  check('after a restart the 3 PCs reconnect by themselves', back);
  await phone.click('[data-tab="lock"]');
  await phone.click('[data-lock="on"]');
  check('the phone still works after the restart, and lock still works',
    await until(async () => (await kiosks[2].locator('.c-lockscreen').count()) === 1, 15000));
  await phone.click('[data-lock="off"]');
  check('unlock after the restart', await until(async () => (await kiosks[2].locator('.c-lockscreen').count()) === 0, 15000));
  const reg = await display();
  check('class name kept', reg.class_name === 'Class 7 A');
});

check('no script errors in any page', pageErrors.length === 0, pageErrors.join('\n'));
await browser.close();
writeFileSync(join(OUT, 'results.json'), JSON.stringify({ failed, results }, null, 1));
const md = [`### Classroom end to end: ${results.length - failed} of ${results.length} checks passed`, '',
  ...results.map(r => `- ${r.ok ? '✅' : '❌'} ${r.name}${r.ok ? '' : ` (${r.detail.replace(/\n/g, ' ').slice(0, 200)})`}`)].join('\n');
writeFileSync(join(OUT, 'summary.md'), md + '\n');
process.exit(failed ? 1 : 0);
