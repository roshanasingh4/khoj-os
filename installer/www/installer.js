// The Khoj OS installer screens: welcome (language, try or install), disk, erase (hold to confirm), progress, done.
// Talks only to khoj-installer on this origin (/api/*). Every string has English and Hindi.
import { addStrings, t, getLang, setLang, onLang, api, confirm, motionOK } from '/shared/khoj-os.js';
import { wallpaper } from '/sahyadri.js';

addStrings({
  en: {
    'practice': 'Practice mode: nothing is written to any disk',
    'steps.label': 'Steps',
    'steps.language': 'Language', 'steps.disks': 'Disk', 'steps.erase': 'Erase', 'steps.progress': 'Install', 'steps.done': 'Done',
    'welcome.title': 'Welcome to Khoj OS',
    'welcome.lede': 'Khoj OS is running from this USB stick. Try it first, or put it on this computer.',
    'try.title': 'Try Khoj OS',
    'try.body': 'Use it from the USB stick. Nothing on this computer changes.',
    'install.title': 'Install Khoj OS',
    'install.body': 'Put Khoj OS on a disk in this computer. It replaces everything on that disk.',
    'power.off': 'Turn off', 'power.restart': 'Restart',
    'off.title': 'Turn off the computer?',
    'off.body': 'You can start Khoj OS from the USB stick again at any time.',
    'common.back': 'Back', 'common.continue': 'Continue', 'common.cancel': 'Cancel',
    'disks.title': 'Choose a disk for Khoj OS',
    'disks.lede': 'Khoj OS uses the whole disk. Everything on the disk you choose will be erased.',
    'disks.loading': 'Looking for disks…',
    'disks.none': 'No disk in this computer can be used. Connect a disk of at least 16 GB, then look again.',
    'disks.failed': 'The disks could not be read. Look again, or restart the computer.',
    'disks.rescan': 'Look again',
    'kind.nvme': 'Internal SSD (NVMe)', 'kind.sata': 'Internal disk (SATA)', 'kind.usb': 'USB drive', 'kind.mmc': 'Built-in memory (eMMC) or memory card',
    'kind.virtual': 'Virtual disk', 'kind.disk': 'Disk',
    'os.khoj': 'Khoj OS', 'os.windows': 'Windows', 'os.macos': 'macOS', 'os.linux': 'Linux', 'os.files': 'Files',
    'os.unknown': 'Unknown data', 'os.empty': 'Empty',
    'why.installer_media': 'This is the USB stick Khoj OS is running from.',
    'why.mounted': 'It is in use right now. Safely remove it, or close what is using it.',
    'why.in_use': 'It is part of a storage volume that is in use.',
    'why.read_only': 'It is read-only, so nothing can be written to it.',
    'why.too_small': 'It is too small. Khoj OS needs at least 16 GB.',
    'erase.title': 'Erase {disk}?',
    'erase.lede': 'Everything on this disk will be deleted, and it can’t be brought back.',
    'erase.has': 'On this disk now',
    'erase.empty': 'The disk looks empty.',
    'erase.khoj': 'This disk has Khoj OS on it, maybe with a guardian’s settings and a student’s files. They will be erased too.',
    'erase.nofs': 'no file system',
    'erase.other': 'Other disks are not touched.',
    'erase.hold': 'Hold to erase and install',
    'erase.holding': 'Keep holding… {s}',
    'erase.starting': 'Starting…',
    'erase.hint': 'Press and hold the button for 3 seconds.',
    'erase.released': 'Let go too early. Hold until the button is full.',
    'erase.changed': 'Something on the disk changed. Choose the disk again.',
    'erase.failed': 'The install could not start. Try again.',
    'erase.keep': 'Keep my disk',
    'progress.title': 'Installing Khoj OS',
    'progress.on': 'On {disk}',
    'progress.keep': 'Keep the computer on and the USB stick in until this finishes.',
    'progress.copied': '{done} of {total} GB',
    'stage.disk': 'Preparing the disk', 'stage.copy': 'Copying Khoj OS', 'stage.deploy': 'Setting it up',
    'stage.bootloader': 'Making the computer start Khoj OS', 'stage.finish': 'Finishing',
    'done.title': 'Khoj OS is installed',
    'done.body': 'Restart the computer to start using it.',
    'done.n1': 'Take out the USB stick.',
    'done.n2': 'Press Restart now.',
    'done.n3': 'Khoj OS starts and sets up with you: language, home or school, and the guardian PIN.',
    'done.restart': 'Restart now',
    'error.title': 'The install stopped',
    'error.body': 'Khoj OS could not be installed on {disk}. Other disks were not touched. This disk may now be empty.',
    'error.details': 'Details',
  },
  hi: {
    'practice': 'अभ्यास मोड: किसी भी डिस्क पर कुछ नहीं लिखा जाता',
    'steps.label': 'चरण',
    'steps.language': 'भाषा', 'steps.disks': 'डिस्क', 'steps.erase': 'मिटाना', 'steps.progress': 'इंस्टॉल', 'steps.done': 'पूरा',
    'welcome.title': 'Khoj OS में आपका स्वागत है',
    'welcome.lede': 'Khoj OS इस USB स्टिक से चल रहा है। पहले इसे आज़माएँ, या इसे इस कंप्यूटर पर लगाएँ।',
    'try.title': 'Khoj OS आज़माएँ',
    'try.body': 'USB स्टिक से ही चलाएँ। इस कंप्यूटर में कुछ नहीं बदलेगा।',
    'install.title': 'Khoj OS इंस्टॉल करें',
    'install.body': 'Khoj OS को इस कंप्यूटर की किसी डिस्क पर लगाएँ। उस डिस्क पर जो कुछ है, सब हट जाएगा।',
    'power.off': 'बंद करें', 'power.restart': 'फिर से शुरू करें',
    'off.title': 'कंप्यूटर बंद करें?',
    'off.body': 'आप कभी भी USB स्टिक से Khoj OS फिर से चला सकते हैं।',
    'common.back': 'पीछे', 'common.continue': 'आगे बढ़ें', 'common.cancel': 'रद्द करें',
    'disks.title': 'Khoj OS के लिए डिस्क चुनें',
    'disks.lede': 'Khoj OS पूरी डिस्क लेता है। आप जो डिस्क चुनेंगे, उस पर सब कुछ मिट जाएगा।',
    'disks.loading': 'डिस्क खोजी जा रही हैं…',
    'disks.none': 'इस कंप्यूटर की कोई भी डिस्क इस्तेमाल नहीं हो सकती। कम से कम 16 GB की डिस्क लगाएँ, फिर दोबारा देखें।',
    'disks.failed': 'डिस्क पढ़ी नहीं जा सकीं। दोबारा देखें, या कंप्यूटर फिर से शुरू करें।',
    'disks.rescan': 'दोबारा देखें',
    'kind.nvme': 'अंदर की SSD (NVMe)', 'kind.sata': 'अंदर की डिस्क (SATA)', 'kind.usb': 'USB ड्राइव', 'kind.mmc': 'अंदर की मेमोरी (eMMC) या मेमोरी कार्ड',
    'kind.virtual': 'वर्चुअल डिस्क', 'kind.disk': 'डिस्क',
    'os.khoj': 'Khoj OS', 'os.windows': 'Windows', 'os.macos': 'macOS', 'os.linux': 'Linux', 'os.files': 'फ़ाइलें',
    'os.unknown': 'अनजान डेटा', 'os.empty': 'खाली',
    'why.installer_media': 'यही वह USB स्टिक है जिससे Khoj OS चल रहा है।',
    'why.mounted': 'यह अभी इस्तेमाल में है। इसे सुरक्षित तरीके से निकालें, या जो इसे इस्तेमाल कर रहा है उसे बंद करें।',
    'why.in_use': 'यह इस्तेमाल में चल रहे स्टोरेज का हिस्सा है।',
    'why.read_only': 'इस पर सिर्फ़ पढ़ा जा सकता है, लिखा नहीं जा सकता।',
    'why.too_small': 'यह बहुत छोटी है। Khoj OS को कम से कम 16 GB चाहिए।',
    'erase.title': '{disk} को मिटाएँ?',
    'erase.lede': 'इस डिस्क पर सब कुछ मिट जाएगा, और वापस नहीं आएगा।',
    'erase.has': 'अभी इस डिस्क पर',
    'erase.empty': 'डिस्क खाली लगती है।',
    'erase.khoj': 'इस डिस्क पर Khoj OS है, शायद अभिभावक की सेटिंग और विद्यार्थी की फ़ाइलों के साथ। वे भी मिट जाएँगी।',
    'erase.nofs': 'कोई फ़ाइल सिस्टम नहीं',
    'erase.other': 'दूसरी डिस्क को छुआ नहीं जाएगा।',
    'erase.hold': 'मिटाकर इंस्टॉल करने के लिए दबाए रखें',
    'erase.holding': 'दबाए रखें… {s}',
    'erase.starting': 'शुरू हो रहा है…',
    'erase.hint': 'बटन को 3 सेकंड तक दबाए रखें।',
    'erase.released': 'बहुत जल्दी छोड़ दिया। बटन पूरा भरने तक दबाए रखें।',
    'erase.changed': 'डिस्क पर कुछ बदल गया है। डिस्क फिर से चुनें।',
    'erase.failed': 'इंस्टॉल शुरू नहीं हो सका। फिर से कोशिश करें।',
    'erase.keep': 'मेरी डिस्क रहने दें',
    'progress.title': 'Khoj OS इंस्टॉल हो रहा है',
    'progress.on': '{disk} पर',
    'progress.keep': 'यह पूरा होने तक कंप्यूटर चालू रखें और USB स्टिक लगी रहने दें।',
    'progress.copied': '{total} GB में से {done} GB',
    'stage.disk': 'डिस्क तैयार हो रही है', 'stage.copy': 'Khoj OS कॉपी हो रहा है', 'stage.deploy': 'सेटअप हो रहा है',
    'stage.bootloader': 'कंप्यूटर को Khoj OS से शुरू करने की तैयारी', 'stage.finish': 'काम पूरा हो रहा है',
    'done.title': 'Khoj OS इंस्टॉल हो गया',
    'done.body': 'इसे इस्तेमाल करने के लिए कंप्यूटर फिर से शुरू करें।',
    'done.n1': 'USB स्टिक निकालें।',
    'done.n2': '“अभी फिर से शुरू करें” दबाएँ।',
    'done.n3': 'Khoj OS शुरू होगा और आपके साथ सेट होगा: भाषा, घर या स्कूल, और अभिभावक PIN।',
    'done.restart': 'अभी फिर से शुरू करें',
    'error.title': 'इंस्टॉल रुक गया',
    'error.body': '{disk} पर Khoj OS इंस्टॉल नहीं हो सका। दूसरी डिस्क को छुआ नहीं गया। यह डिस्क अब शायद खाली है।',
    'error.details': 'जानकारी',
  },
});

const $ = (s, r = document) => r.querySelector(s);
const $$ = (s, r = document) => [...r.querySelectorAll(s)];
const ins = $('#ins');
const RAIL = ['language', 'disks', 'erase', 'progress', 'done'];
let info = null;      // GET /api/state
let disks = null;     // last disk list, null while loading
let chosen = null;    // path of the chosen disk
let job = null;       // last GET /api/job
let installing = false;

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
  if (document.startViewTransition && motionOK() && !document.documentElement.classList.contains('k-solid')) document.startViewTransition(swap);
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
const num = (v, d) => v.toLocaleString(getLang() === 'hi' ? 'hi-IN' : 'en-IN', { maximumFractionDigits: d, numberingSystem: 'latn' });
function size(bytes) {
  const g = bytes / 1e9;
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
        <span class="ins-disk-sub"><span>${esc(t(`kind.${kind(d)}`))}</span><span class="ins-dev">${esc(d.path)}</span>${oses}
        ${off ? `<span class="ins-why">${esc(t(`why.${d.refused}`))}</span>` : ''}</span></span>
      <span class="ins-disk-size">${esc(size(d.size))}</span>
    </button>`;
  }).join('');
}

$('#disks').addEventListener('click', e => {
  const b = e.target.closest('.ins-disk');
  if (!b || b.getAttribute('aria-disabled') === 'true') return;
  chosen = b.dataset.path;
  for (const x of $$('.ins-disk')) x.setAttribute('aria-checked', String(x === b));
  $('#to-erase').disabled = false;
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
  const what = d.oses.filter(o => o !== 'empty' && o !== 'unknown').map(o => t(`os.${o}`)).join(', ');
  const khoj = d.oses.includes('khoj') ? `<p class="ins-khoj">${esc(t('erase.khoj'))}</p>` : '';
  $('#loss').innerHTML = khoj + (d.parts.length
    ? `<h2>${esc(t('erase.has'))}${what ? `: ${esc(what)}` : ''}</h2><table>${rows}</table>`
    : `<h2>${esc(t('erase.empty'))}</h2>`);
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

/* ---------- welcome, power ---------- */
for (const b of $$('.ins-lang button')) b.addEventListener('click', () => setLang(b.dataset.lang));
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
    await wait(1500); await mark(job.state === 'done' ? 'done' : 'error'); await wait(6000);
    if (job.state === 'done') $('#restart').click();
  } catch (e) {
    await mark('autotest-stopped');
  }
}
