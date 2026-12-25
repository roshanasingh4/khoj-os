// One office task: the steps on the left, the student's file and the checklist on the right.
// With the File System Access API, the starter file is saved where the student chooses and that same file is
// checked again every time LibreOffice saves it. Without it, the file is downloaded and checked when chosen.
import { boot, store, t, esc, icon, appIcon, onLang, bcp47 } from './app.js';
import { toast, session } from '/shared/khoj-os.js';
import { taskById, runChecks } from './tasks.js';
import { openODF } from './odf.js';

const q = new URLSearchParams(location.search);
const task = taskById(q.get('id'));
const canSave = 'showSaveFilePicker' in window;
let handle = null, permission = 'none', lastMod = 0, result = null, checkedAt = null, poll = null;
let saved = null; // { name, downloads }: the starter file was just saved
// The desktop shell opens the Files app at a folder for this link (docs/contracts.md, typing). The server never
// touches the student's session: in kiosk mode there is no Files app, so the page only says where the file is.
const FILES_DOWNLOADS = 'khoj://app/files?path=Downloads';
const $ = (id) => document.getElementById(id);
const formatTime = (d) => d.toLocaleTimeString(bcp47(), { hour: 'numeric', minute: '2-digit' });
const MIME = { odt: 'application/vnd.oasis.opendocument.text', ods: 'application/vnd.oasis.opendocument.spreadsheet', odp: 'application/vnd.oasis.opendocument.presentation' };

function render() {
  if (!task) { location.replace('office.html'); return; }
  const app = t('app.' + task.app);
  const steps = task.steps.map((s, i) => `<li class="sk-step">
      <span class="sk-step-n">${i + 1}</span>
      <div><p>${esc(t(s.key))}</p>${s.hint ? `<details class="sk-step-hint"><summary>${esc(t('task.hint'))}</summary><p>${esc(t(s.hint))}</p></details>` : ''}</div>
    </li>`).join('');
  const checks = task.checks.map(c => {
    const r = result?.results.find(x => x.id === c.id);
    const st = !r ? 'wait' : r.ok ? 'ok' : 'no';
    return `<li class="sk-check is-${st}" data-check="${c.id}" data-ok="${r ? r.ok : ''}">
      <span class="sk-check-mark">${st === 'ok' ? icon('check') : st === 'no' ? icon('close') : ''}</span>
      <div><p>${esc(t(c.key))}</p>${st === 'no' ? `<p class="sk-check-hint">${esc(t(c.hint))}</p>` : ''}</div></li>`;
  }).join('');
  const err = result?.error ? `<p class="sk-error" role="alert">${icon('alert')}${esc(t('task.err.' + result.error, { kind: t('kind.' + (result.kind || 'odt')), want: app }))}</p>` : '';
  let file;
  if (handle && permission === 'granted') {
    file = `<p class="sk-file-name">${appIcon(task.app)}<span>${esc(handle.name)}</span></p>
      <p class="sk-muted">${esc(t('task.watch', { name: handle.name }))}</p>
      <div class="sk-file-actions"><button class="k-btn k-btn--primary" id="checknow">${esc(t('task.checknow'))}</button>
      <button class="k-btn k-btn--quiet" id="choose">${esc(t('task.choose'))}</button></div>`;
  } else if (handle) {
    file = `<p class="sk-muted">${esc(t('task.watch.paused'))}</p>
      <div class="sk-file-actions"><button class="k-btn k-btn--primary" id="resume">${esc(t('task.watch.resume', { name: handle.name }))}</button>
      <button class="k-btn k-btn--quiet" id="choose">${esc(t('task.choose'))}</button></div>`;
  } else {
    const note = saved ? `<div class="sk-saved" role="status">${icon('check')}<div>
        <p><b>${esc(t(saved.downloads ? 'task.saved.downloads' : 'task.saved.as', { name: saved.name }))}</b></p>
        <p class="sk-muted">${esc(t('task.saved.next', { app }))}</p>
        ${saved.downloads && session() === 'desktop' ? `<a class="k-btn" id="open-downloads" href="${FILES_DOWNLOADS}">${icon('download')}${esc(t('task.open.downloads'))}</a>` : ''}
      </div></div>` : '';
    file = note + `<button class="k-btn${saved ? '' : ' k-btn--primary'} sk-wide" id="get">${appIcon(task.app)}${esc(canSave ? t('task.get') : t('task.download'))}</button>
      <p class="sk-muted">${esc(canSave ? t('task.get.body', { app }) : t('task.download.body', { app }))}</p>
      <div class="sk-sep-line"></div>
      <p class="sk-muted">${esc(t('task.choose.body'))}</p>
      <button class="k-btn" id="choose">${esc(t('task.choose'))}</button>`;
  }
  $('task').innerHTML = `
    <a class="k-btn k-btn--quiet sk-back" href="office.html">${icon('chevron-left')}${esc(t('task.back'))}</a>
    <div class="sk-task-head">${appIcon(task.app)}<div><h1 class="k-h1">${esc(t(task.title))}</h1><p class="k-lede">${esc(t(task.intro))}</p></div></div>
    <div class="sk-task-grid">
      <section><h2 class="k-h2">${esc(t('task.steps'))}</h2><ol class="sk-steps">${steps}</ol></section>
      <section class="sk-side">
        <div class="sk-panel"><h2 class="sk-panel-title">${esc(t('task.file'))}</h2>${file}</div>
        <div class="sk-panel" id="checks-panel" data-passed="${result ? result.passed : ''}">
          <h2 class="sk-panel-title">${esc(t('task.checks'))}${checkedAt ? `<span class="sk-checked-at">${esc(t('task.checked', { time: formatTime(checkedAt) }))}</span>` : ''}</h2>
          ${result?.passed ? `<p class="sk-pass">${icon('check')}<span><b>${esc(t('task.pass.title'))}</b> ${esc(t('task.pass.body'))}</span></p>` : ''}
          ${err}
          ${!result ? `<p class="sk-muted">${esc(t('task.none'))}</p>` : ''}
          <ol class="sk-checks">${checks}</ol>
        </div>
      </section>
    </div>`;
  $('get')?.addEventListener('click', getStarter);
  $('choose')?.addEventListener('click', chooseFile);
  $('checknow')?.addEventListener('click', () => checkHandle(true));
  $('resume')?.addEventListener('click', resume);
}

async function getStarter() {
  const blob = task.build('starter');
  if (canSave) {
    try {
      const h = await window.showSaveFilePicker({ suggestedName: task.file, startIn: 'documents',
        types: [{ description: t('app.' + task.app), accept: { [MIME[task.ext]]: ['.' + task.ext] } }] });
      const w = await h.createWritable();
      await w.write(blob);
      await w.close();
      saved = { name: h.name, downloads: false };
      await watch(h);
      toast({ title: t('task.saved'), body: t('task.saved.body', { name: h.name, app: t('app.' + task.app) }) });
      return;
    } catch (e) {
      if (e.name === 'AbortError') return;
      // Saving where the student chose failed: fall back to a download.
    }
  }
  const a = document.createElement('a');
  a.href = URL.createObjectURL(blob);
  a.download = task.file;
  document.body.append(a);
  a.click();
  setTimeout(() => { URL.revokeObjectURL(a.href); a.remove(); }, 2000);
  saved = { name: task.file, downloads: true };
  render();
  $('open-downloads')?.focus();
}

async function chooseFile() {
  if ('showOpenFilePicker' in window && !window.__skillsNoPicker) {
    try {
      const [h] = await window.showOpenFilePicker({ startIn: 'documents', types: [{ description: t('app.' + task.app), accept: { [MIME[task.ext]]: ['.' + task.ext] } }] });
      await watch(h);
      return;
    } catch (e) { if (e.name === 'AbortError') return; }
  }
  $('pick').click();
}

async function watch(h) {
  handle = h;
  permission = 'granted';
  lastMod = 0;
  await store.saveHandle(task.id, h);
  startPolling();
  await checkHandle(true);
}

function startPolling() {
  clearInterval(poll);
  poll = setInterval(() => { if (!document.hidden) checkHandle(false); }, 2000);
}

async function checkHandle(force) {
  if (!handle || permission !== 'granted') return;
  let f;
  try { f = await handle.getFile(); } catch { return; } // LibreOffice may be writing it right now
  if (!force && f.lastModified === lastMod) return;
  lastMod = f.lastModified;
  await check(await f.arrayBuffer());
}

async function check(buf) {
  result = await runChecks(task, buf, openODF);
  checkedAt = new Date();
  if (!result.error) {
    const before = store.learner().tasks[task.id]?.done;
    store.recordTask(task.id, result);
    if (result.passed && !before) toast({ title: t('task.pass.title'), body: t(task.title), iconName: 'check' });
  }
  render();
}

async function resume() {
  try { permission = await handle.requestPermission({ mode: 'read' }); } catch { permission = 'denied'; }
  if (permission === 'granted') { startPolling(); await checkHandle(true); } else render();
}

(async () => {
  await boot('office');
  document.title = task ? t(task.title) : '';
  $('pick').addEventListener('change', async (e) => {
    const f = e.target.files[0];
    e.target.value = '';
    if (!f) return;
    try { await check(await f.arrayBuffer()); } catch { result = { error: 'read', results: [] }; render(); }
  });
  const h = await store.getHandle(task?.id);
  if (h && h.queryPermission) {
    handle = h;
    try { permission = await h.queryPermission({ mode: 'read' }); } catch { permission = 'prompt'; }
    if (permission === 'granted') { startPolling(); checkHandle(true); }
  }
  render();
  onLang(render);
})();
