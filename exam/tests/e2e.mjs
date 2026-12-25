// End-to-end test of Khoj OS exam mode, run by .github/workflows/exam.yml on the Actions runner (never on a
// developer machine). It needs Docker, exam/bin/khoj-exam (exam/ci-prebuild.sh) and `npm ci` in exam/tests.
//
// One exam server and three stand-in lab PCs (lab-01..03) on a private Docker network, plus two decoy websites.
// Each lab PC runs the real exam agent as root with nftables, a fake USB stick in a fake sysfs and a fake
// khoj-policyd socket; the student is the image's pwuser, driven with Playwright (step.mjs).
//
// Two exam profiles run one after the other, and each is checked against its own rules:
//   A "Board IT practical": no internet, coding app only, USB blocked, clipboard off, one question per page with no
//     going back, the clock pauses for a PC that loses power, results after the teacher releases them.
//   B "Open-book research": one allowlisted site, wiki and books, USB allowed, clipboard on, all questions on one
//     page, a scientific calculator, the clock keeps running, results straight after submitting.
// In A one PC is killed mid-exam (a power cut) and comes back with its answers and its time; in B too, with the
// clock running. Then marking, release, reports and every export.
import { execFileSync, spawnSync } from 'node:child_process';
import fs from 'node:fs';
import path from 'node:path';
import { chromium } from 'playwright';

const ROOT = path.resolve(path.dirname(new URL(import.meta.url).pathname), '../..');
const EXAM = path.join(ROOT, 'exam');
const OUT = path.join(EXAM, 'tests/out');
const NET = 'khojexam', SUB = '172.30.0';
const SERVER = `http://${SUB}.10:8761`;
const IMAGE = 'khoj-exam-client';
const PCS = ['lab-01', 'lab-02', 'lab-03'];
const PW = { admin: 'admin-pass-123', invig: 'invig-pass-123' };

fs.rmSync(OUT, { recursive: true, force: true });
fs.mkdirSync(OUT, { recursive: true });
fs.chmodSync(OUT, 0o777);

let failures = 0;
const results = [];
function check(name, ok, detail = '') {
  results.push({ name, ok: !!ok, detail });
  console.log(`${ok ? 'PASS' : 'FAIL'} ${name}${detail ? ': ' + (typeof detail === 'string' ? detail : JSON.stringify(detail)) : ''}`);
  if (!ok) failures++;
}
const sleep = (ms) => new Promise(r => setTimeout(r, ms));

function docker(...args) {
  const r = spawnSync('docker', args, { encoding: 'utf8', maxBuffer: 64 << 20 });
  if (r.status !== 0) throw new Error(`docker ${args.join(' ')}: ${r.stderr || r.stdout}`);
  return r.stdout;
}
const dockerOK = (...args) => spawnSync('docker', args, { encoding: 'utf8' });
const sh = (pc, cmd) => dockerOK('exec', pc, 'sh', '-c', cmd);
const student = (pc, ...args) => dockerOK('exec', '-u', 'pwuser', pc, ...args);

// A student action in the browser on one lab PC.
function step(pc, ...args) {
  const r = student(pc, 'node', '/tests/step.mjs', '/out', ...args);
  const line = (r.stdout || '').trim().split('\n').pop() || '{}';
  let v;
  try { v = JSON.parse(line); } catch { v = { ok: false, error: r.stdout + r.stderr }; }
  if (!v.ok) console.log(`step ${pc} ${args.join(' ')} failed:`, v.error, r.stderr);
  if (v.errors?.length) console.log(`page errors on ${pc}:`, v.errors);
  return v;
}
function probe(pc, ...urls) {
  const r = student(pc, 'node', '/tests/probe.mjs', ...urls);
  const out = {};
  for (const l of (r.stdout || '').trim().split('\n')) {
    const [st, u] = l.split(' ');
    out[u] = st;
  }
  return out;
}

// ---------- The console API, as the school admin ----------

let cookie = '';
async function api(p, { method = 'GET', body, raw, type, want = 200 } = {}) {
  const headers = { Cookie: cookie };
  let data;
  if (raw !== undefined) { headers['Content-Type'] = type || 'text/plain'; data = raw; }
  else if (body !== undefined) { headers['Content-Type'] = 'application/json'; data = JSON.stringify(body); }
  const res = await fetch(SERVER + p, { method, headers, body: data });
  const setc = res.headers.get('set-cookie');
  if (setc) cookie = setc.split(';')[0];
  const ct = res.headers.get('content-type') || '';
  const out = ct.includes('json') ? await res.json() : Buffer.from(await res.arrayBuffer());
  if (want && res.status !== want) throw new Error(`${method} ${p}: ${res.status} ${ct.includes('json') ? JSON.stringify(out) : out.toString().slice(0, 200)}`);
  return out;
}
const examView = (id) => api(`/api/v1/exams/${id}`);
const seatOf = async (id, seat) => (await examView(id)).seats.find(s => s.seat === seat);
async function waitFor(what, fn, ms = 40000) {
  const end = Date.now() + ms;
  let last;
  while (Date.now() < end) {
    try { last = await fn(); if (last) return last; } catch (e) { last = e.message; }
    await sleep(1000);
  }
  throw new Error(`timed out waiting for ${what} (last: ${JSON.stringify(last)})`);
}
async function agentState(pc) {
  const r = student(pc, 'node', '-e', "fetch('http://127.0.0.1:8760/api/v1/state?have=x').then(r=>r.json()).then(s=>console.log(JSON.stringify(s)))");
  return JSON.parse(r.stdout || '{}');
}
const answered = (s) => Object.values(s.answers || {}).filter(a => a.choice != null || (a.text || '').trim()).length;
const policydLog = (pc) => (sh(pc, 'cat /var/log/khoj/policyd.jsonl 2>/dev/null').stdout || '').trim().split('\n').filter(Boolean).map(l => JSON.parse(l));
const usbAuthorized = (pc) => (sh(pc, "cat '/var/lib/fakesys/bus/usb/devices/1-1:1.0/authorized'").stdout || '').trim();
const fileThere = (pc, p) => sh(pc, `test -e ${p}`).status === 0;
const nftTable = (pc) => sh(pc, 'nft list table inet khoj_exam').status === 0;

// ---------- Bring the lab up ----------

function startPC(pc, i) {
  docker('run', '-d', '--name', pc, '--hostname', pc, '--network', NET, '--ip', `${SUB}.${21 + i}`, '--cap-add', 'NET_ADMIN',
    '--tmpfs', '/run:exec,mode=755', '--add-host', `allowed.test:${SUB}.50`, '--add-host', `blocked.test:${SUB}.51`,
    '-v', `${EXAM}/bin:/exam/bin:ro`, '-v', `${EXAM}/www:/exam/www:ro`, '-v', `${ROOT}/web/www/shared:/shared:ro`,
    '-v', `${EXAM}/tests:/tests:ro`, '-v', `${OUT}:/out`, IMAGE, '/tests/client-entry.sh', pc);
}

async function up() {
  for (const n of ['exam-server', 'decoy-allowed', 'decoy-blocked', ...PCS]) dockerOK('rm', '-f', n);
  dockerOK('network', 'rm', NET);
  docker('network', 'create', '--subnet', `${SUB}.0/24`, NET);
  docker('build', '-q', '-t', IMAGE, '-f', path.join(EXAM, 'tests/Dockerfile.client'), path.join(EXAM, 'tests'));
  for (const [name, ip] of [['allowed', 50], ['blocked', 51]]) {
    docker('run', '-d', '--name', `decoy-${name}`, '--network', NET, '--ip', `${SUB}.${ip}`, '-v', `${EXAM}/tests:/tests:ro`, IMAGE,
      'node', '/tests/decoy.mjs', name, '0.0.0.0', '80');
  }
  const state = path.join(OUT, '..', 'server-state');
  fs.rmSync(state, { recursive: true, force: true });
  fs.mkdirSync(state, { recursive: true });
  for (const [user, role] of [['admin', 'admin'], ['invig', 'invigilator']]) {
    execFileSync('docker', ['run', '--rm', '-i', '-v', `${state}:/state`, '-v', `${EXAM}/bin:/exam/bin:ro`, IMAGE,
      '/exam/bin/khoj-exam', 'useradd', '-state', '/state', '-role', role, user], { input: PW[user] + '\n' });
  }
  docker('run', '-d', '--name', 'exam-server', '--network', NET, '--ip', `${SUB}.10`, '-v', `${state}:/state`,
    '-v', `${EXAM}/bin:/exam/bin:ro`, '-v', `${EXAM}/www:/exam/www:ro`, '-v', `${ROOT}/web/www/shared:/shared:ro`, IMAGE,
    '/exam/bin/khoj-exam', 'server', '-listen', ':8761', '-state', '/state', '-www', '/exam/www', '-shared', '/shared',
    '-admin-from', `${SUB}.1/32,127.0.0.0/8`);
  PCS.forEach(startPC);
  await waitFor('the exam server', async () => (await fetch(SERVER + '/api/v1/session')).ok);
  for (const pc of PCS) await waitFor(`${pc}'s agent`, async () => (await agentState(pc)).phase);
}

// ---------- The school sets up ----------

async function setup() {
  await api('/api/v1/login', { method: 'POST', body: { name: 'admin', password: PW.admin } });
  await api('/api/v1/school', { method: 'PUT', body: { school: 'Govt. Higher Secondary School, Test Nagar' } });
  for (const f of ['board-practical.json', 'open-book.json']) {
    const p = JSON.parse(fs.readFileSync(path.join(EXAM, 'samples', f), 'utf8'));
    await api('/api/v1/profiles/' + p.id, { method: 'PUT', body: p });
  }
  const imp = {};
  for (const [f, fmt] of [['class10-it.md', 'md'], ['class8-science.csv', 'csv'], ['class6-maths.json', 'json']]) {
    imp[f] = await api(`/api/v1/bank/import?format=${fmt}`, { method: 'POST', raw: fs.readFileSync(path.join(EXAM, 'samples', f), 'utf8') });
  }
  check('question bank imports Markdown, CSV and JSON', imp['class10-it.md'].added === 6 && imp['class8-science.csv'].added === 3 && imp['class6-maths.json'].added === 2,
    Object.fromEntries(Object.entries(imp).map(([k, v]) => [k, { added: v.added, problems: v.problems }])));
  await api('/api/v1/seatplans/lab-a/import?name=' + encodeURIComponent('Computer lab A'), { method: 'POST', raw: fs.readFileSync(path.join(EXAM, 'samples/lab-a.csv'), 'utf8'), type: 'text/csv' });
  await api('/api/v1/papers/it-practical', { method: 'PUT', body: {
    title: { en: 'Class 10 IT practical: Python', hi: 'कक्षा 10 आईटी प्रायोगिक: पायथन' },
    instructions: { en: 'Answer every question. Write programs in the answer box.', hi: 'सभी प्रश्नों के उत्तर दीजिए। प्रोग्राम उत्तर के बॉक्स में लिखिए।' },
    profile_id: 'ci-board', tags: { class: 10, subject: 'IT' },
    question_ids: ['it10-py-loop', 'it10-py-output', 'it10-py-range', 'it10-calc-sum', 'it10-web-tag', 'it10-py-table'] } });
  await api('/api/v1/papers/research', { method: 'PUT', body: {
    title: { en: 'Science and maths research task' }, profile_id: 'ci-open', tags: { class: 8, subject: 'Science' },
    question_ids: ['sc8-cell-01', 'sc8-force-01', 'sc8-sound-01', 'm6-frac-01', 'm6-perim-01'] } });

  // The console is for the teacher's PC only: a lab PC on the same network is turned away.
  const r = sh('lab-01', `node -e "fetch('${SERVER}/api/v1/session').then(r=>console.log(r.status))"`);
  check('the console refuses a lab PC', (r.stdout || '').trim() === '403', r.stdout);
}

// ---------- Lockdown checks ----------

const SITES = ['http://allowed.test/', 'http://blocked.test/'];
const APPS = { coding: 'http://127.0.0.1:8735/', wiki: 'http://127.0.0.1:8734/', tutor: 'http://127.0.0.1:8733/', books: 'http://127.0.0.1:8730/', cups: 'http://127.0.0.1:631/' };

function lockdownCheck(label, pc, rules) {
  const p = probe(pc, ...SITES, ...Object.values(APPS));
  const want = (u, open) => (open ? p[u] === 'ok' : p[u] === 'blocked');
  check(`${label}: a non-exam site is blocked`, want('http://blocked.test/', false), p);
  check(`${label}: the allowlisted site is ${rules.allowed ? 'open' : 'blocked'}`, want('http://allowed.test/', rules.allowed), p);
  check(`${label}: the tutor is blocked`, want(APPS.tutor, false), p);
  check(`${label}: coding is ${rules.coding ? 'open' : 'blocked'}`, want(APPS.coding, rules.coding), p);
  check(`${label}: the wiki is ${rules.wiki ? 'open' : 'blocked'}`, want(APPS.wiki, rules.wiki), p);
  check(`${label}: printing is ${rules.printing ? 'open' : 'blocked'}`, want(APPS.cups, rules.printing), p);
  check(`${label}: the firewall table is loaded`, nftTable(pc));
  check(`${label}: USB storage is ${rules.usb ? 'allowed' : 'blocked'}`, (usbAuthorized(pc) === '1') === rules.usb && fileThere(pc, '/run/udev/rules.d/70-khoj-exam-usb.rules') === !rules.usb,
    usbAuthorized(pc));
  check(`${label}: the kiosk is sent to the exam page`, (sh(pc, 'cat /run/khoj-exam/kiosk.env').stdout || '').includes('KHOJ_START_URL=http://127.0.0.1:8760/'));
  const last = policydLog(pc).at(-1) || {};
  check(`${label}: policyd was told the exam's rules`, last.active === true && last.clipboard === rules.clipboard && JSON.stringify(last.sites) === JSON.stringify(rules.sites), last);
  // Root (the system, the agent itself) is not locked: the decoy is up, so a block above is the firewall's doing.
  const root = sh(pc, "node -e \"fetch('http://blocked.test/').then(r=>console.log(r.status)).catch(e=>console.log('x'))\"");
  check(`${label}: the system itself can still reach the network`, (root.stdout || '').trim() === '200');
}

function liftedCheck(label, pc) {
  const p = probe(pc, 'http://blocked.test/', APPS.wiki);
  check(`${label}: the lockdown is lifted after the exam`, p['http://blocked.test/'] === 'ok' && !nftTable(pc) && usbAuthorized(pc) === '1'
    && !fileThere(pc, '/run/khoj-exam/kiosk.env') && !fileThere(pc, '/run/udev/rules.d/70-khoj-exam-usb.rules') && policydLog(pc).at(-1)?.active === false,
  { p, nft: nftTable(pc), usb: usbAuthorized(pc) });
}

// ---------- Console screenshots ----------

let browser, cpage;
async function consoleShot(hash, name, { lang = 'en', wait = 800, click } = {}) {
  await cpage.goto(`${SERVER}/#${hash}`, { waitUntil: 'domcontentloaded' });
  await cpage.evaluate(l => { if (localStorage.getItem('khoj.lang') !== l) { localStorage.setItem('khoj.lang', l); location.reload(); } }, lang);
  await cpage.waitForSelector('.c-shell, .c-login', { timeout: 15000 });
  await cpage.waitForTimeout(wait);
  if (click) { await cpage.click(click); await cpage.waitForTimeout(600); }
  await cpage.screenshot({ path: `${OUT}/console-${name}.png`, fullPage: true });
}

// ---------- Profile A: Board IT practical ----------

async function profileA() {
  console.log('\n== Profile A: Board IT practical ==');
  const { id } = await api('/api/v1/exams', { method: 'POST', body: { id: 'board-it', paper_id: 'it-practical', seat_plan_id: 'lab-a', grading: 'cbse' } });
  step('lab-01', 'shot', 'student-idle-en', 'en');
  step('lab-02', 'shot', 'student-idle-hi', 'hi');
  const pick = step('lab-03', 'langs', 'ta', 'student-langs');
  check('The language button lists the eight languages, and Tamil shows the page in Tamil', pick.count === 8 && pick.lang === 'ta' && pick.changed, pick);
  await api(`/api/v1/exams/${id}/start`, { method: 'POST', body: {} });
  for (const pc of PCS) await waitFor(`${pc} at login`, async () => (await agentState(pc)).phase === 'login');
  await sleep(2000);
  for (const pc of PCS) await waitFor(`${pc} locked`, async () => policydLog(pc).some(l => l.active && l.exam_id === id));
  lockdownCheck('A', 'lab-01', { allowed: false, coding: true, wiki: false, printing: false, usb: false, clipboard: false, sites: [] });
  const closed = step('lab-01', 'browse', 'http://blocked.test/', 'student-a-blocked-site');
  const closedOK = closed.status === 403 && /closed during the exam/.test(closed.body || '');
  if (!closedOK) {
    const f = student('lab-01', 'node', '-e', "fetch('http://blocked.test/').then(async r=>console.log(r.status, r.headers.get('x-khoj-exam'))).catch(e=>console.log('x', e.cause?.code))");
    console.log('closed page diagnostics:', (f.stdout || '') + (f.stderr || ''), sh('lab-01', 'id pwuser; nft -a list table inet khoj_exam 2>&1').stdout);
  }
  check('A: another site shows the calm "closed during the exam" page', closedOK, closed);

  // Sign in: lab-01 and lab-02 as planned; lab-03 types lab-02's roll number first.
  check('A: login screen (English)', step('lab-01', 'login', '1001', 'student-a-login-en', 'en').ok);
  check('A: login screen (Hindi) and the paper side by side', step('lab-02', 'login', '1002', 'student-a-login-hi', 'hi').ok);
  check('A: a wrong roll number waits for the invigilator', step('lab-03', 'login', '1002', 'student-a-pending', 'en', 'pending').phase === 'pending');
  await consoleShot(`/exam/${id}`, 'a-live-pending', { click: '[data-seat="A3"]' });
  await api(`/api/v1/exams/${id}/seats/A3/deny`, { method: 'POST', body: {} });
  await waitFor('lab-03 back at login', async () => (await agentState('lab-03')).phase === 'login');
  // A mistyped roll number: the student takes it back from the waiting screen.
  check('A: a mistyped roll number waits too', step('lab-03', 'login', '1001', 'student-a-mistyped', 'en', 'pending').phase === 'pending');
  check('A: "Not your roll number?" goes back to the roll number box', step('lab-03', 'notmine', 'student-a-notmine').phase === 'login');
  const pend = (await api(`/api/v1/exams/${id}`)).seats.find(x => x.seat === 'A3');
  check('A: the taken-back sign-in no longer waits on the console', !pend.pending, pend);
  check('A: after a refusal the right roll number gets in', step('lab-03', 'login', '1003', 'student-a-lab03').phase === 'answering');
  const s2 = await agentState('lab-02');
  check('A: extra time from the seat plan (15 min)', s2.limit_ms === 45 * 60000, s2.limit_ms);

  // lab-01 answers everything and submits.
  check('A: lab-01 answers and submits', step('lab-01', 'finish', 'student-a-submitted').ok);
  const ag1 = await agentState('lab-01');
  check('A: results wait for the teacher', ag1.phase === 'submitted' && !ag1.results, ag1.phase);

  // lab-02 answers two questions, then loses power.
  step('lab-02', 'answer', '2', 'student-a-lab02-q');
  await waitFor('lab-02 answers on the server', async () => !(await agentState('lab-02')).unsent);
  await sleep(4000);
  const before = await seatOf(id, 'A2');
  docker('kill', 'lab-02');
  await waitFor('lab-02 shown as disconnected', async () => (await seatOf(id, 'A2')).status === 'disconnected', 40000);
  const t1 = (await seatOf(id, 'A2')).remaining_ms;
  await consoleShot(`/exam/${id}`, 'a-live-disconnected', { click: '[data-seat="A2"]' });
  await sleep(10000);
  const t2 = (await seatOf(id, 'A2')).remaining_ms;
  check('A: a PC without power has its clock paused', Math.abs(t1 - t2) < 1500 && before.remaining_ms - t2 < 25000, { before: before.remaining_ms, t1, t2 });
  docker('start', 'lab-02');
  await waitFor('lab-02 back', async () => (await agentState('lab-02')).phase === 'answering', 60000);
  const back = await agentState('lab-02');
  check('A: after the power cut the answers are still there', answered(back) === 2, answered(back));
  check('A: after the power cut the time left is kept', Math.abs(back.remaining_ms - t2) < 15000, { t2, now: back.remaining_ms });
  check('A: after the power cut the lockdown is back', nftTable('lab-02') && usbAuthorized('lab-02') === '0');
  check('A: one question per page, no going back: earlier questions stay locked', (await agentState('lab-02')).locked_up_to >= 1, back.locked_up_to);
  check('A: the student resumes', step('lab-02', 'shot', 'student-a-resumed', 'hi').phase === 'answering');
  step('lab-02', 'tools', 'student-a-roughpad');
  const evs2 = await api(`/api/v1/exams/${id}/events?roll=1002`);
  check('A: the event log records the power cut', ['disconnect', 'power_resume'].every(k => evs2[0].events.some(e => e.kind === k)) && evs2[0].chain_ok !== false,
    evs2[0].events.map(e => e.kind));
  check('A: lab-02 submits after the power cut', step('lab-02', 'finish', 'student-a-lab02-submitted').ok);

  // lab-03 pastes from outside and leaves the page, then the exam is stopped with lab-03 still answering.
  const paste = step('lab-03', 'paste', 'student-a-paste-blocked');
  check('A: pasting from outside is refused', paste.prevented === true, paste);
  await waitFor('paste and focus events on the server', async () => {
    const ev = (await api(`/api/v1/exams/${id}/events?roll=1003`))[0].events.map(e => e.kind);
    return ev.includes('paste_blocked') && ev.includes('focus_lost') ? ev : false;
  });
  check('A: paste and focus loss are in the event log', true);
  await consoleShot(`/exam/${id}`, 'a-live', { click: '[data-seat="A3"]' });
  await consoleShot(`/exam/${id}`, 'a-live-hi', { lang: 'hi' });
  await api(`/api/v1/exams/${id}/stop`, { method: 'POST', body: {} });
  await waitFor('lab-03 submitted by the stop', async () => (await seatOf(id, 'A3')).status === 'submitted');
  for (const pc of PCS) await waitFor(`${pc} unlocked`, async () => !nftTable(pc));
  await sleep(2000);
  liftedCheck('A', 'lab-01');
  liftedCheck('A', 'lab-02');

  // Marking: half marks on each short or practical answer, from the rubric.
  const queue = await api(`/api/v1/exams/${id}/marking`);
  check('A: short and practical answers wait for marking', queue.length >= 4, queue.length);
  await consoleShot(`/marking/${id}`, 'a-marking');
  for (const it of queue) {
    const rubric = it.rubric?.length ? it.rubric.map((_, k) => k === 0) : undefined;
    await api(`/api/v1/exams/${id}/marks`, { method: 'PUT', body: rubric ? { roll: it.roll, qid: it.qid, rubric } : { roll: it.roll, qid: it.qid, score: it.marks / 2 } });
  }
  await api(`/api/v1/exams/${id}/release`, { method: 'POST', body: {} });
  await waitFor('released results on lab-01', async () => !!(await agentState('lab-01')).results);
  step('lab-01', 'shot', 'student-a-results', 'en');
  return id;
}

// ---------- Profile B: Open-book research ----------

async function profileB() {
  console.log('\n== Profile B: Open-book research ==');
  const { id } = await api('/api/v1/exams', { method: 'POST', body: { id: 'open-book', paper_id: 'research', seat_plan_id: 'lab-a', grading: 'kerala' } });
  await api(`/api/v1/exams/${id}/start`, { method: 'POST', body: {} });
  for (const pc of PCS) await waitFor(`${pc} at login`, async () => (await agentState(pc)).phase === 'login');
  await sleep(2000);
  for (const pc of PCS) await waitFor(`${pc} told policyd`, async () => policydLog(pc).some(l => l.active && l.exam_id === id));
  lockdownCheck('B', 'lab-01', { allowed: true, coding: false, wiki: true, printing: true, usb: true, clipboard: true, sites: ['allowed.test'] });
  const ok = step('lab-01', 'browse', 'http://allowed.test/', 'student-b-allowed-site');
  check('B: the browser opens the allowlisted site', ok.status === 200, ok);

  check('B: login screen lists the open-book rules', step('lab-01', 'login', '1001', 'student-b-paper').ok);
  const calc = step('lab-01', 'tools', 'student-b-calculator');
  check('B: the scientific calculator works', /1048/.test(calc.calc || ''), calc.calc);
  const paste = step('lab-01', 'paste', 'student-b-paste');
  check('B: pasting is allowed', paste.prevented === false, paste);
  check('B: lab-01 submits', step('lab-01', 'finish', 'student-b-submitted').ok);
  const r1 = await agentState('lab-01');
  check('B: results straight after submitting', r1.phase === 'submitted' && !!r1.results, r1.results);

  // lab-02: the clock keeps running through a power cut.
  step('lab-02', 'login', '1002', 'student-b-lab02');
  step('lab-02', 'answer', '1', 'student-b-lab02-q');
  await waitFor('lab-02 answer on the server', async () => !(await agentState('lab-02')).unsent);
  await sleep(3000);
  docker('kill', 'lab-02');
  await waitFor('lab-02 shown as disconnected', async () => (await seatOf(id, 'A2')).status === 'disconnected', 40000);
  const t1 = (await seatOf(id, 'A2')).remaining_ms;
  await sleep(10000);
  const t2 = (await seatOf(id, 'A2')).remaining_ms;
  check('B: a PC without power keeps its clock running', t1 - t2 >= 8000, { t1, t2 });
  docker('start', 'lab-02');
  await waitFor('lab-02 back', async () => (await agentState('lab-02')).phase === 'answering', 60000);
  const back = await agentState('lab-02');
  check('B: after the power cut the answer is still there', answered(back) === 1, answered(back));
  check('B: lab-02 submits', step('lab-02', 'finish', 'student-b-lab02-submitted').ok);
  const evs = await api(`/api/v1/exams/${id}/events?roll=1001`);
  check('B: no focus-loss signals when the profile turns them off', !evs[0].events.some(e => e.kind === 'focus_lost'), evs[0].events.map(e => e.kind));

  // lab-03 never signs in: absent.
  await consoleShot(`/exam/${id}`, 'b-live');
  await api(`/api/v1/exams/${id}/stop`, { method: 'POST', body: {} });
  for (const pc of PCS) await waitFor(`${pc} unlocked`, async () => !nftTable(pc));
  await sleep(2000);
  liftedCheck('B', 'lab-01');
  step('lab-03', 'shot', 'student-b-ended', 'en');
  return id;
}

// ---------- Reports ----------

async function reports(a, b) {
  console.log('\n== Reports ==');
  const ra = await api(`/api/v1/exams/${a}/report`);
  const st = ra.report.students;
  // lab-03 answered nothing before the stop, so it never sent a signed answer.
  check('A report: three students, every submission with answers signed', st.length === 3 && st.filter(s => s.roll !== '1003').every(s => s.signature === 'ok'),
    st.map(s => [s.roll, s.signature, s.total]));
  check('A report: everything is marked', ra.report.class.unmarked === 0, ra.report.class);
  check('A report: CBSE grades', st.every(s => /^(A1|A2|B1|B2|C1|C2|D|E)$/.test(s.grade)), st.map(s => s.grade));
  check('A report: item analysis for every question', ra.report.items.length === 6 && ra.report.items.every(i => typeof i.difficulty === 'number'), ra.report.items.map(i => [i.id, i.difficulty, i.discrimination]));
  check('A report: lab-03 left the page', st.find(s => s.roll === '1003').focus_lost >= 1);
  const rb = await api(`/api/v1/exams/${b}/report`);
  const absent = rb.report.students.find(s => s.roll === '1003');
  check('B report: the student who never signed in is absent', absent?.state === 'waiting' && rb.report.class.sat === 2, rb.report.students.map(s => [s.roll, s.state]));
  check('B report: Kerala grades', rb.report.students.filter(s => s.state !== 'waiting').every(s => /^(A\+|A|B\+|B|C\+|C|D\+|D|E)$/.test(s.grade)));

  const files = {};
  for (const f of ['results.csv', 'items.csv', 'marksheet.csv', 'events.csv', 'results.pdf', 'marksheet.pdf', 'submissions.json']) {
    files[f] = await api(`/api/v1/exams/${a}/export/${f}`);
    fs.writeFileSync(path.join(OUT, `export-${a}-${f}`), Buffer.isBuffer(files[f]) ? files[f] : JSON.stringify(files[f], null, 2));
  }
  const txt = (f) => files[f].toString('utf8');
  check('export: results CSV has every roll number and Hindi intact', ['1001', '1002', '1003'].every(r => txt('results.csv').includes(r)) && txt('results.csv').startsWith('\ufeff'));
  check('export: mark sheet in the register layout', txt('marksheet.csv').includes('Roll No.') && txt('marksheet.csv').includes('Govt. Higher Secondary School') && /Pass|Fail/.test(txt('marksheet.csv')));
  check('export: item analysis CSV', txt('items.csv').split('\n').length >= 7);
  check('export: event log CSV has the power cut', txt('events.csv').includes('power_resume'));
  check('export: PDFs', ['results.pdf', 'marksheet.pdf'].every(f => files[f].subarray(0, 8).toString() === '%PDF-1.4' && files[f].includes('%%EOF')));
  const subs = files['submissions.json'];
  const list = Buffer.isBuffer(subs) ? JSON.parse(subs.toString()) : subs;
  check('export: signed submissions with device keys', Array.isArray(list.submissions || list) && JSON.stringify(list).includes('"sig"'));
  for (const f of ['marksheet.pdf', 'results.csv']) {
    const b2 = await api(`/api/v1/exams/${b}/export/${f}`);
    fs.writeFileSync(path.join(OUT, `export-${b}-${f}`), b2);
  }
  check('B mark sheet shows the absent student', (await api(`/api/v1/exams/${b}/export/marksheet.csv`)).toString().includes('Absent'));
  const audit = await api('/api/v1/audit');
  check('audit log chain holds and records the exam actions', audit.chain_ok && ['exam.start', 'exam.stop', 'seat.deny', 'mark.set', 'exam.release'].every(k => audit.entries.some(e => e.action === k)),
    [...new Set(audit.entries.map(e => e.action))]);
  const tok = await api('/api/v1/tokens', { method: 'POST', body: { name: 'dashboard' } });
  const sum = await fetch(SERVER + '/api/summary/v1', { headers: { Authorization: 'Bearer ' + tok.token } }).then(r => r.json());
  // The school dashboard's calls (school/), with a "school" token; the summary token can't use them.
  const st2 = await api('/api/v1/tokens', { method: 'POST', body: { name: 'school dashboard', scope: 'school' } });
  const sch = (p, opt = {}) => fetch(SERVER + p, { ...opt, headers: { Authorization: 'Bearer ' + (opt.tok || st2.token), 'Content-Type': 'application/json' } });
  check('school API refuses the summary token', (await sch('/api/exam/v1/admin/profiles', { tok: tok.token })).status === 401);
  const profs = await (await sch('/api/exam/v1/admin/profiles')).json();
  check('school API lists profiles', profs.profiles?.some(p => p.id === 'ci-board'));
  const made = await sch('/api/exam/v1/admin/exams', { method: 'POST', body: JSON.stringify({ id: 'term-1', title: 'Term test', paper_id: 'research', profile_id: 'ci-open', lab: 'lab-a', starts_at: new Date(Date.now() + 86400e3).toISOString() }) });
  check('school API creates a scheduled exam', made.status === 201, await made.text());
  const ssum = await (await sch(`/api/exam/v1/admin/exams/${a}/summary`)).json();
  check('school API summary has class figures only', ssum.students === 3 && ssum.submitted === 3 && Object.values(ssum.bands).reduce((x, y) => x + y, 0) === 3 && !JSON.stringify(ssum).includes('1001'), ssum);
  check('dashboard summary: read-only, no names or roll numbers', Array.isArray(sum.exams) && !JSON.stringify(sum).includes('1001') && !JSON.stringify(sum).includes('Student One'), sum);
}

// ---------- Run ----------

let code = 0;
try {
  await up();
  browser = await chromium.launch();
  cpage = await (await browser.newContext({ viewport: { width: 1440, height: 900 }, bypassCSP: true, locale: 'en-IN', timezoneId: 'Asia/Kolkata' })).newPage();
  cpage.on('pageerror', e => console.log('console page error:', String(e)));
  await consoleShot('/exams', 'login');
  await setup();
  await cpage.goto(SERVER + '/');
  await cpage.fill('input[name=name]', 'admin');
  await cpage.fill('input[name=password]', PW.admin);
  await cpage.click('button[type=submit]');
  await cpage.waitForSelector('.c-shell');
  await consoleShot('/exams', 'exams');
  await consoleShot('/bank', 'bank');
  await consoleShot('/papers', 'papers');
  await consoleShot('/profiles/ci-board', 'profile-board');
  await consoleShot('/profiles/ci-open', 'profile-open-hi', { lang: 'hi' });
  await consoleShot('/seatplans/lab-a', 'seatplan');
  const a = await profileA();
  const b = await profileB();
  await reports(a, b);
  await consoleShot(`/reports/${a}`, 'report-a');
  await consoleShot(`/reports/${b}`, 'report-b-hi', { lang: 'hi' });
  await consoleShot('/devices', 'devices');
  await consoleShot('/people', 'people');
  await consoleShot('/audit', 'audit');
} catch (e) {
  console.log('E2E ERROR', e.stack || e);
  failures++;
} finally {
  for (const n of ['exam-server', ...PCS]) {
    fs.writeFileSync(path.join(OUT, `log-${n}.txt`), (dockerOK('logs', n).stdout || '') + (dockerOK('logs', n).stderr || ''));
  }
  await browser?.close();
  fs.writeFileSync(path.join(OUT, 'results.json'), JSON.stringify(results, null, 2));
  console.log(`\n${results.filter(r => r.ok).length} passed, ${failures} failed`);
  code = failures ? 1 : 0;
}
process.exit(code);
