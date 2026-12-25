// The Khoj OS installer screens: welcome (language, try or install), disk, erase (hold to confirm), progress, done.
// Talks only to khoj-installer on this origin (/api/*). Strings: www/i18n/<code>.json, eight languages.
import { addCatalog, t, getLang, setLang, onLang, api, confirm, motionOK, LANGUAGES } from '/shared/khoj-os.js';
import { wallpaper } from '/sahyadri.js';

// Strings: installer/www/i18n/<code>.json, all eight languages (docs/i18n.md), served at /i18n/.
await addCatalog('/i18n/');

const $ = (s, r = document) => r.querySelector(s);
const $$ = (s, r = document) => [...r.querySelectorAll(s)];
const ins = $('#ins');
const RAIL = ['language', 'disks', 'erase', 'progress', 'done'];
let info = null;      // GET /api/state
let disks = null;     // last disk list, null while loading
let chosen = null;    // path of the chosen disk
let job = null;       // last GET /api/job
let installing = false;
let unattended = false; // the CI's unattended test: no step animations, so each screenshot shows one settled screen

$('#wall').innerHTML = wallpaper();

/* ---------- screens ---------- */
function show(name) {
  const swap = () => {
    ins.dataset.screen = name;
    for (const s of $$('.ins-screen')) s.hidden = s.dataset.screen !== name;
    const at = RAIL.indexOf(name === 'welcome' ? 'language' : name === 'error' ? 'progress' : name);
    $$('#steps li').forEach((li, i) => {
      li.classList.toggle('is-current', i === at && name !== 'done');
      li.classList.toggle('is-done', i < at || name === 'done');
      if (i === at) li.setAttribute('aria-current', 'step'); else li.removeAttribute('aria-current');
    });
    render();
    $('.ins-screen:not([hidden]) .ins-h1')?.focus({ preventScroll: true });
  };
  if (!unattended && document.startViewTransition && motionOK() && !document.documentElement.classList.contains('k-solid')) document.startViewTransition(swap);
  else swap();
}

function render() {
  for (const b of $$('.ins-lang button')) b.setAttribute('aria-checked', String(b.dataset.lang === getLang()));
  const s = ins.dataset.screen;
  if (s === 'disks') renderDisks();
  if (s === 'erase') renderErase();
  if (s === 'progress') renderProgress();
  if (s === 'error') renderError();
}
onLang(render);

/* ---------- disk names and sizes ---------- */
const bcp47 = () => (LANGUAGES.find(l => l.code === getLang()) || LANGUAGES[0]).bcp47;
const num = (v, d) => v.toLocaleString(bcp47(), { maximumFractionDigits: d, numberingSystem: 'latn' });
function size(bytes) {
  const g = bytes / 1e9;
  if (g < 1) return `${num(Math.max(1, Math.round(bytes / 1e6)), 0)} MB`;
  if (g >= 1000) return `${num(g / 1000, g >= 10000 ? 0 : 1)} TB`;
  return `${num(g, g >= 100 ? 0 : 1)} GB`;
}
function kind(d) {
  const tr = (d.tran || '').toLowerCase();
  if (tr === 'nvme') return 'nvme';
  if (tr === 'sata' || tr === 'ata' || tr === 'sas') return 'sata';
  if (tr === 'usb') return 'usb';
  if (tr === 'mmc' || /mmcblk/.test(d.path)) return 'mmc';
  if (tr === 'virtio' || /\/dev\/vd/.test(d.path)) return 'virtual';
  return 'disk';
}
const ICON = { usb: 'i-usb', mmc: 'i-card', nvme: 'i-chip' };
const where = d => ['usb', 'mmc'].includes(kind(d)) ? t(`kind.${kind(d)}`) : t('where.inside');
function name(d) {
  let v = (d.vendor || '').trim();
  const m = (d.model || '').trim();
  if (/^(ata|0x[0-9a-f]+)$/i.test(v) || (v && m.toLowerCase().startsWith(v.toLowerCase()))) v = '';
  return [v, m].filter(Boolean).join(' ') || t(`kind.${kind(d)}`);
}
const fullName = d => `${name(d)} (${size(d.size)})`;
const esc = s => String(s).replace(/[&<>"']/g, c => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[c]));

/* ---------- disks ---------- */
async function loadDisks() {
  disks = null;
  renderDisks();
  try { disks = (await api('/api/disks', { timeout: 20000 })).disks; } catch { disks = 'failed'; }
  if (Array.isArray(disks) && !disks.some(d => d.path === chosen && !d.refused)) chosen = null;
  renderDisks();
}

function renderDisks() {
  const box = $('#disks');
  box.setAttribute('aria-busy', String(disks === null));
  $('#to-erase').disabled = !chosen;
  $('#choose-hint').hidden = !!chosen;
  if (disks === null) { box.innerHTML = `<p class="ins-muted">${esc(t('disks.loading'))}</p>`; return; }
  if (disks === 'failed') { box.innerHTML = `<p class="ins-muted">${esc(t('disks.failed'))}</p>`; return; }
  const usable = disks.filter(d => !d.refused);
  box.innerHTML = (usable.length ? '' : `<p class="ins-muted">${esc(t('disks.none'))}</p>`) + disks.map(d => {
    const off = !!d.refused;
    const oses = d.oses.map(o => `<span class="ins-os">${esc(t(`os.${o}`))}</span>`).join('');
    return `<button type="button" class="ins-disk" role="radio" data-path="${esc(d.path)}" aria-checked="${d.path === chosen}"
        ${off ? 'aria-disabled="true"' : ''} data-serial="${esc(d.serial || '')}">
      <svg class="k-icon" aria-hidden="true"><use href="#${ICON[kind(d)] || 'i-disk'}"/></svg>
      <span><span class="ins-disk-name">${esc(name(d))}</span>
        <span class="ins-disk-sub"><span>${esc(where(d))}</span>${oses}
        ${off ? `<span class="ins-why">${esc(t(`why.${d.refused}`))}</span>` : ''}</span></span>
      <span class="ins-disk-size">${esc(size(d.size))}</span>
      <span class="ins-tick" aria-hidden="true"><svg class="k-icon"><use href="/shared/icons.svg#check"/></svg></span>
    </button>`;
  }).join('');
}

$('#disks').addEventListener('click', e => {
  const b = e.target.closest('.ins-disk');
  if (!b || b.getAttribute('aria-disabled') === 'true') return;
  chosen = b.dataset.path;
  for (const x of $$('.ins-disk')) x.setAttribute('aria-checked', String(x === b));
  $('#to-erase').disabled = false;
  $('#choose-hint').hidden = true;
});
$('#rescan').addEventListener('click', loadDisks);
$('[data-screen="disks"]').addEventListener('submit', e => {
  e.preventDefault();
  if (chosen) { resetHold(); show('erase'); }
});

/* ---------- erase: hold to confirm ---------- */
const chosenDisk = () => Array.isArray(disks) ? disks.find(d => d.path === chosen) : null;
function renderErase() {
  const d = chosenDisk();
  if (!d) return;
  $('#erase-title').textContent = t('erase.title', { disk: fullName(d) });
  const fsName = p => ({ ntfs: 'NTFS', vfat: 'FAT32', exfat: 'exFAT', ext4: 'ext4', swap: 'swap', btrfs: 'Btrfs', xfs: 'XFS', apfs: 'APFS' }[p.fstype] || p.fstype || t('erase.nofs'));
  const rows = d.parts.map(p => `<tr><td>${esc(p.label || p.partlabel || p.path.replace('/dev/', ''))}</td><td>${esc(fsName(p))}</td>
    <td class="k-num">${esc(size(p.size))}</td></tr>`).join('');
  const os = ['khoj', 'windows', 'macos', 'linux', 'files', 'unknown'].find(o => d.oses.includes(o));
  const say = os ? t(`erase.${os}`) : t('erase.empty');
  const details = `<details class="ins-parts"><summary>${esc(t('erase.details'))}</summary>
    <p>${esc(t('erase.device', { dev: d.path }))}</p>${rows ? `<table>${rows}</table>` : ''}</details>`;
  const open = $('#loss .ins-parts')?.open;
  $('#loss').innerHTML = `<p class="ins-say">${esc(say)}</p>${details}`;
  if (open) $('#loss .ins-parts').open = true;
  if (!holding && !installing) setHoldText(t('erase.hold'));
}

const HOLD_MS = 3000;
const hold = $('#hold');
const fill = $('.ins-hold-fill', hold);
const hint = $('#hold-hint');
let holding = false, t0 = 0, raf = 0;
function setHoldText(s) { $('#hold-label').textContent = s; fill.dataset.label = s; }
function resetHold() {
  holding = false; cancelAnimationFrame(raf);
  hold.classList.remove('is-held'); hold.style.setProperty('--p', 0);
  setHoldText(t('erase.hold'));
  hint.textContent = t('erase.hint'); hint.classList.remove('is-warn');
}
function holdDown() {
  if (holding || installing) return;
  holding = true; t0 = performance.now();
  hold.classList.add('is-held');
  hint.textContent = t('erase.hint'); hint.classList.remove('is-warn');
  const tick = () => {
    const p = Math.min(1, (performance.now() - t0) / HOLD_MS);
    hold.style.setProperty('--p', p);
    setHoldText(t('erase.holding', { s: Math.max(1, Math.ceil((1 - p) * HOLD_MS / 1000)) }));
    if (p >= 1) { holding = false; startInstall(); return; }
    raf = requestAnimationFrame(tick);
  };
  tick();
}
function holdUp() {
  if (!holding) return;
  resetHold();
  hint.textContent = t('erase.released'); hint.classList.add('is-warn');
}
hold.addEventListener('pointerdown', e => { if (e.button !== 0) return; hold.setPointerCapture(e.pointerId); holdDown(); });
for (const ev of ['pointerup', 'pointercancel', 'lostpointercapture']) hold.addEventListener(ev, holdUp);
hold.addEventListener('keydown', e => { if (e.key === ' ' || e.key === 'Enter') { e.preventDefault(); if (!e.repeat) holdDown(); } });
hold.addEventListener('keyup', e => { if (e.key === ' ' || e.key === 'Enter') holdUp(); });
hold.addEventListener('blur', holdUp);
hold.addEventListener('contextmenu', e => e.preventDefault());

async function startInstall() {
  const d = chosenDisk();
  if (!d) return;
  installing = true;
  setHoldText(t('erase.starting'));
  try {
    job = await api('/api/install', { method: 'POST', body: { path: d.path, id: d.id, confirm: `erase ${d.path}` }, timeout: 20000 });
    show('progress');
    poll();
  } catch (e) {
    installing = false;
    resetHold();
    if (['disk_changed', 'refused', 'not_found'].includes(e.code)) {
      await loadDisks();
      show('disks');
      hintOnDisks(t('erase.changed'));
    } else {
      hint.textContent = t('erase.failed'); hint.classList.add('is-warn');
    }
  }
}
function hintOnDisks(msg) {
  const p = document.createElement('p');
  p.className = 'ins-muted'; p.textContent = msg; p.setAttribute('role', 'alert');
  $('#disks').prepend(p);
}

/* ---------- progress ---------- */
const STAGE = { prepare: 'disk', partition: 'disk', format: 'disk', copy: 'copy', deploy: 'deploy', bootloader: 'bootloader', finish: 'finish' };
const STAGES = ['disk', 'copy', 'deploy', 'bootloader', 'finish'];
function renderProgress() {
  if (!job) return;
  const d = job.disk || chosenDisk();
  if (d) $('#progress-on').textContent = t('progress.on', { disk: fullName(d) });
  const pct = Math.floor(job.percent || 0);
  $('#pct').textContent = `${pct}%`;
  const bar = $('#bar');
  bar.setAttribute('aria-valuenow', String(pct));
  $('span', bar).style.setProperty('--k-fill', `${job.percent || 0}%`);
  const at = STAGES.indexOf(STAGE[job.step] || 'disk');
  $$('#stages li').forEach((li, i) => {
    li.classList.toggle('is-current', i === at && job.state === 'running');
    li.classList.toggle('is-done', i < at || job.state === 'done');
  });
  $('#copied').textContent = job.total && job.step === 'copy'
    ? t('progress.copied', { done: num(job.copied / 1e9, 1), total: num(job.total / 1e9, 1) }) : '';
}
let pollTimer = 0;
async function poll() {
  clearTimeout(pollTimer);
  try { job = await api('/api/job'); } catch { pollTimer = setTimeout(poll, 2000); return; }
  if (job.state === 'done') { renderProgress(); show('done'); return; }
  if (job.state === 'failed') { show('error'); return; }
  renderProgress();
  pollTimer = setTimeout(poll, 1000);
}

function renderError() {
  const d = job?.disk || chosenDisk();
  $('#error-body').textContent = t('error.body', { disk: d ? fullName(d) : '' });
  $('#error-log').textContent = [job?.error, '', ...(job?.log || [])].filter(x => x !== undefined).join('\n');
}

$('#err-retry').addEventListener('click', async () => {
  const again = chosen || job?.disk?.path;
  installing = false;
  await loadDisks();
  chosen = Array.isArray(disks) && disks.some(d => d.path === again && !d.refused) ? again : null;
  resetHold();
  show(chosen ? 'erase' : 'disks');
});
$('#err-other').addEventListener('click', () => { installing = false; chosen = null; show('disks'); loadDisks(); });

/* ---------- welcome, power ---------- */
// The language picker: the eight languages in the shared order, each named in its own script.
$('.ins-lang').replaceChildren(...LANGUAGES.map(l => {
  const b = document.createElement('button');
  Object.assign(b, { type: 'button', textContent: l.name, lang: l.code });
  b.setAttribute('role', 'radio');
  b.dataset.lang = l.code;
  b.dataset.testid = `lang-${l.code}`;
  b.addEventListener('click', () => {
    setLang(l.code);
    api('/api/lang', { method: 'POST', body: { lang: l.code } }).catch(() => {});
  });
  return b;
}));
render();
$('#go-try').addEventListener('click', () => { location.href = info?.try_url || 'http://127.0.0.1:8730/'; });
$('#go-install').addEventListener('click', () => { show('disks'); loadDisks(); });
for (const b of $$('[data-go]')) b.addEventListener('click', () => show(b.dataset.go));
for (const b of $$('[data-power]')) {
  b.addEventListener('click', async () => {
    const action = b.dataset.power;
    if (action === 'poweroff' && !await confirm({ title: t('off.title'), body: t('off.body'), ok: t('power.off'), cancel: t('common.cancel'), iconName: 'power' })) return;
    try { await api('/api/power', { method: 'POST', body: { action } }); } catch { /* the screen stays; nothing else to do */ }
  });
}

/* ---------- start ---------- */
async function start() {
  try { info = await api('/api/state'); } catch { info = null; }
  $('#practice').hidden = !info?.dry_run;
  // The language chosen last time on this stick, unless one was already chosen in this session.
  if (info?.lang && !localStorage.getItem('khoj.lang') && info.lang !== getLang()) await setLang(info.lang);
  job = info?.job || null;
  if (job?.state === 'running') { installing = true; chosen = job.disk?.path; show('progress'); poll(); }
  else if (job?.state === 'done') show('done');
  else if (job?.state === 'failed') show('error');
  else render();
  if (info?.test) autotest(info.test);
}
start();

/* ---------- unattended test (kernel argument khoj.installer.test=SERIAL:lang, CI only) ----------
   Walks every screen the way a person would, pausing on each so the CI can take a screenshot, and chooses only the
   disk with the test's serial number. The server checks everything again, exactly as for a person. */
async function autotest({ serial, lang }) {
  const wait = ms => new Promise(r => setTimeout(r, ms));
  const mark = screen => api('/api/test/mark', { method: 'POST', body: { screen } }).catch(() => {});
  const until = async (fn, ms = 600000) => { const end = Date.now() + ms; while (!fn()) { if (Date.now() > end) throw new Error('timeout'); await wait(250); } };
  try {
    if (ins.dataset.screen !== 'welcome') return;
    unattended = true;
    setLang(lang);
    await wait(3000); await mark('welcome'); await wait(4000);
    $('#go-install').click();
    await until(() => Array.isArray(disks));
    await wait(1200); await mark('disks'); await wait(4000);
    const row = $$('.ins-disk').find(b => b.dataset.serial === serial && b.getAttribute('aria-disabled') !== 'true');
    if (!row) { await mark('no-test-disk'); return; }
    row.click();
    await wait(1500); await mark('disk-chosen'); await wait(3000);
    $('#to-erase').click();
    await wait(1200); await mark('erase'); await wait(4000);
    holdDown();
    await wait(1600); await mark('erase-hold');
    await until(() => ins.dataset.screen !== 'erase', 30000);
    await until(() => (job?.percent || 0) >= 8 || job?.state !== 'running');
    await mark('progress');
    await until(() => (job?.percent || 0) >= 50 || job?.state !== 'running');
    await mark('progress-half');
    await until(() => job?.state !== 'running', 3600000);
    await until(() => ['done', 'error'].includes(ins.dataset.screen), 30000);
    await wait(2500); await mark(job.state === 'done' ? 'done' : 'error'); await wait(6000);
    if (job.state === 'done') $('#restart').click();
  } catch (e) {
    await mark('autotest-stopped');
  }
}
