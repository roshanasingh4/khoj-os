// Send feedback: four steps (what, words, picture, check and send). Nothing leaves the computer until the person
// has seen the whole report on the last step and pressed Send; Save to a USB stick writes the same report as a file.
import { addCatalog, t, applyI18n, api, esc, getLang, onLang, toast as showToast, icon, LANGUAGES } from '/shared/khoj-os.js';

// One message at a time: a new one replaces the last (it fades out), so they never stack up.
let dropToast = null;
const toast = o => { dropToast?.(); dropToast = showToast(o); return dropToast; };

const ICONS = '/img/beta-icons.svg';
const ic = (n, cls = '') => `<svg class="k-icon ${cls}" aria-hidden="true" focusable="false"><use href="${ICONS}#${n}"></use></svg>`;
const CATS = ['books', 'ask', 'wifi', 'sound', 'screen', 'slow', 'updates', 'rules', 'linking', 'typing', 'idea', 'other'];
const MAX_PX = 1600;           // pictures are made at most this wide or high before they are shown and sent
const MAX_BYTES = 2_500_000;   // then saved as JPEG if the PNG is bigger than this

await addCatalog('/i18n/');

// The language Ctrl+Space types in is the computer's language (Hindi on an English computer, as the shell does),
// named in the screen's language: "Typing in Hindi", "मराठी मध्ये टायपिंग".
function typingLang() {
  const ui = getLang(), code = ui === 'en' ? 'hi' : ui;
  const l = LANGUAGES.find(x => x.code === code) || LANGUAGES[1];
  return ui === 'en' ? l.english : l.name;
}
const catLabel = c => t('cat.' + c, { lang: typingLang() });

const $ = (s, root = document) => root.querySelector(s);
const view = $('#view');
const S = {
  step: 1, role: '', category: '', howOften: '', description: '',
  shot: null,          // { canvas, covers: [], consent }
  includeSystem: true,
  basicsOnly: false,   // the person chose to send without their words and picture (no PIN needed)
  prepared: null,      // the prepare answer: { id, sha256, bytes, payload, file_name }
  saved: null,         // a saved file being sent: { text, payload }
  config: { sending: false, exam_mode: false },
};

function setStep(n) {
  S.step = n;
  document.querySelectorAll('#steps li').forEach(li => {
    const k = +li.dataset.step;
    if (k === n) li.setAttribute('aria-current', 'step'); else li.removeAttribute('aria-current');
    li.classList.toggle('is-done', k < n);
  });
  $('#steps').hidden = n === 0;
}

function render() {
  if (S.config.exam_mode) return renderExam();
  ({ 1: renderWhat, 2: renderWords, 3: renderPicture, 4: renderCheck })[S.step]?.();
  applyI18n(view);
}

function focusView() { view.focus({ preventScroll: true }); scrollTo({ top: 0 }); }

/* ---------- 1. What ---------- */
function renderWhat() {
  setStep(1);
  view.innerHTML = `
    <section class="b-section">
      <h2 class="b-label" id="who-l">${esc(t('fb.who'))}</h2>
      <div class="k-seg" role="radiogroup" aria-labelledby="who-l">
        ${['student', 'guardian', 'teacher'].map(r => `<button type="button" role="radio" data-role="${r}"
          aria-checked="${S.role === r}">${esc(t('fb.role.' + r))}</button>`).join('')}
      </div>
    </section>
    <section class="b-section">
      <h2 class="b-label">${esc(t('fb.what'))}</h2>
      <div class="b-tiles">
        ${CATS.map(c => `<button type="button" class="b-tile" data-cat="${c}" aria-pressed="${S.category === c}">
          ${ic(c)}<span class="b-tile-name">${esc(catLabel(c))}</span></button>`).join('')}
      </div>
    </section>
    <div class="b-actions"><button type="button" class="k-btn k-btn--quiet" id="open-saved">${ic('usb', 'b-icon-sm')}
      ${esc(t('fb.saved.link'))}</button></div>`;
  view.querySelectorAll('[data-role]').forEach(b => b.addEventListener('click', () => {
    S.role = S.role === b.dataset.role ? '' : b.dataset.role;
    view.querySelectorAll('[data-role]').forEach(x => x.setAttribute('aria-checked', String(x.dataset.role === S.role)));
  }));
  view.querySelectorAll('[data-cat]').forEach(b => b.addEventListener('click', () => {
    S.category = b.dataset.cat;
    S.prepared = null;
    render2();
  }));
  $('#open-saved').addEventListener('click', renderSavedPick);
}
function render2() { S.step = 2; render(); focusView(); $('#words')?.focus(); }

/* ---------- 2. Words ---------- */
function renderWords() {
  setStep(2);
  const idea = S.category === 'idea';
  view.innerHTML = `
    <section class="b-section">
      <label class="k-field">
        <span class="b-label">${ic(S.category, 'b-icon-sm')} ${esc(t(idea ? 'fb.words.idea' : 'fb.words'))}</span>
        <textarea id="words" class="b-textarea k-selectable" maxlength="2000" spellcheck="false"
          placeholder="${esc(t('hint.' + S.category))}">${esc(S.description)}</textarea>
        <span class="k-field-hint" style="display:flex;justify-content:space-between;gap:1rem">
          <span>${esc(t('fb.words.note', { lang: typingLang() }))}</span><span class="b-count" id="count"></span></span>
      </label>
    </section>
    ${idea ? '' : `<section class="b-section">
      <h2 class="b-label" id="often-l">${esc(t('fb.often'))}</h2>
      <div class="b-chips" role="radiogroup" aria-labelledby="often-l">
        ${['once', 'sometimes', 'always'].map(o => `<button type="button" class="k-chip" data-often="${o}"
          aria-pressed="${S.howOften === o}">${esc(t('often.' + o))}</button>`).join('')}
      </div></section>`}
    <div class="b-actions">
      <button type="button" class="k-btn" id="back">${esc(t('fb.back'))}</button>
      <span class="b-spacer"></span>
      <button type="button" class="k-btn k-btn--primary" id="next">${esc(t('fb.next'))}</button>
    </div>`;
  const ta = $('#words');
  const count = () => { $('#count').textContent = `${ta.value.length} / 2000`; };
  ta.addEventListener('input', () => { S.description = ta.value; S.prepared = null; count(); });
  count();
  view.querySelectorAll('[data-often]').forEach(b => b.addEventListener('click', () => {
    S.howOften = S.howOften === b.dataset.often ? '' : b.dataset.often;
    S.prepared = null;
    view.querySelectorAll('[data-often]').forEach(x => x.setAttribute('aria-pressed', String(x.dataset.often === S.howOften)));
  }));
  $('#back').addEventListener('click', () => { S.step = 1; render(); focusView(); });
  $('#next').addEventListener('click', () => { S.step = 3; render(); focusView(); });
}

/* ---------- 3. Picture ---------- */
function renderPicture() {
  setStep(3);
  const has = !!S.shot;
  // Hidden where screen sharing does not work (the kiosk has no portal); Print Screen and Choose a picture stay.
  const canTake = !!navigator.mediaDevices?.getDisplayMedia && sessionStorage.getItem('khoj.beta.noTake') !== '1';
  view.innerHTML = `
    <section class="b-section">
      <h2 class="k-h2">${esc(t('fb.shot'))}</h2>
      <p class="b-note" style="margin-top:.5rem">${esc(t('fb.shot.optional'))}</p>
    </section>
    <section class="b-section">
      ${has ? `
        <div class="b-tools" role="toolbar">
          <button type="button" class="k-btn" id="cover" aria-pressed="false">${ic('cover', 'b-icon-sm')} ${esc(t('fb.shot.cover'))}</button>
          <button type="button" class="k-btn" id="undo" ${S.shot.covers.length ? '' : 'disabled'}>${ic('undo', 'b-icon-sm')} ${esc(t('fb.shot.undo'))}</button>
          <span class="b-spacer" style="flex:1"></span>
          <button type="button" class="k-btn k-btn--quiet" id="remove">${esc(t('fb.shot.remove'))}</button>
        </div>
        <div class="b-banner b-banner--warn" style="margin:1rem 0 0">${icon('alert')}<span>${esc(t('fb.shot.warn'))}</span></div>
        <p class="b-note" id="cover-hint" hidden>${esc(t('fb.shot.covering'))}</p>
        <div class="b-canvas-wrap is-off" id="wrap"></div>
        <div class="b-consent"><label class="k-check"><input type="checkbox" id="consent" ${S.shot.consent ? 'checked' : ''}>
          <span>${esc(t('fb.shot.consent'))}</span></label></div>` : `
        <div class="b-drop">
          ${ic('picture')}
          <p class="b-note"><strong>${esc(t('fb.shot.warn'))}</strong></p>
          ${canTake ? `<button type="button" class="k-btn k-btn--primary" id="take">${ic('picture', 'b-icon-sm')} ${esc(t('fb.shot.take'))}</button>
          <p class="b-note">${esc(t('fb.shot.take.whole'))}</p>` : ''}
          <p class="b-note">${esc(t('fb.shot.how'))}</p>
          <label class="k-btn"><input type="file" id="pick" accept="image/png,image/jpeg" class="k-visually-hidden">
            ${esc(t('fb.shot.choose'))}</label>
        </div>`}
    </section>
    <div class="b-actions">
      <button type="button" class="k-btn" id="back">${esc(t('fb.back'))}</button>
      <span class="b-spacer"></span>
      <button type="button" class="k-btn k-btn--primary" id="next" ${has && !S.shot.consent ? 'disabled' : ''}>
        ${esc(t(has ? 'fb.check' : 'fb.skip'))}</button>
    </div>`;
  $('#back').addEventListener('click', () => { S.step = 2; render(); focusView(); });
  $('#next').addEventListener('click', () => { S.step = 4; render(); focusView(); });
  if (!has) {
    $('#pick').addEventListener('change', e => loadPicture(e.target.files[0]));
    $('#take')?.addEventListener('click', takePicture);
    return;
  }
  const wrap = $('#wrap');
  wrap.append(S.shot.canvas);
  drawShot();
  $('#consent').addEventListener('change', e => {
    S.shot.consent = e.target.checked;
    S.prepared = null;
    $('#next').disabled = !S.shot.consent;
  });
  $('#remove').addEventListener('click', () => { S.shot = null; S.prepared = null; render(); });
  $('#undo').addEventListener('click', () => {
    S.shot.covers.pop(); S.shot.consent = false; S.prepared = null; render();
  });
  const coverBtn = $('#cover');
  const setCovering = on => {
    S.shot.covering = on;
    coverBtn.setAttribute('aria-pressed', String(on));
    coverBtn.classList.toggle('k-btn--primary', on);
    wrap.classList.toggle('is-off', !on);
    $('#cover-hint').hidden = !on;
  };
  setCovering(!!S.shot.covering);
  coverBtn.addEventListener('click', () => setCovering(!S.shot.covering));
}

// One frame of the screen the person picks (the browser asks which screen or window), then sharing stops at once.
async function takePicture() {
  let stream;
  try {
    stream = await navigator.mediaDevices.getDisplayMedia({ video: { displaySurface: 'monitor' }, audio: false,
      selfBrowserSurface: 'exclude', surfaceSwitching: 'exclude' });
  } catch (e) {
    // The desktop shares the whole screen with no picker, so a failure means sharing is not available here.
    try { sessionStorage.setItem('khoj.beta.noTake', '1'); } catch { /* storage off */ }
    toast({ title: t('fb.shot.take.bad'), kind: 'error' });
    if (!S.shot) render();
    return;
  }
  try {
    const video = document.createElement('video');
    video.muted = true; video.playsInline = true; video.srcObject = stream;
    await video.play();
    await new Promise(r => requestAnimationFrame(() => requestAnimationFrame(r)));
    if (!video.videoWidth) throw new Error('no frame');
    const frame = document.createElement('canvas');
    frame.width = video.videoWidth; frame.height = video.videoHeight;
    frame.getContext('2d').drawImage(video, 0, 0);
    video.srcObject = null;
    stream.getTracks().forEach(tr => tr.stop());
    stream = null;
    await loadPicture(frame);
  } catch {
    toast({ title: t('fb.shot.take.bad'), kind: 'error' });
  } finally {
    stream?.getTracks().forEach(tr => tr.stop());
  }
}

async function loadPicture(file) {
  if (!file) return;
  try {
    const bmp = await createImageBitmap(file);
    const scale = Math.min(1, MAX_PX / Math.max(bmp.width, bmp.height));
    const w = Math.max(1, Math.round(bmp.width * scale)), h = Math.max(1, Math.round(bmp.height * scale));
    const base = document.createElement('canvas');
    base.width = w; base.height = h;
    base.getContext('2d').drawImage(bmp, 0, 0, w, h);
    bmp.close?.();
    const canvas = document.createElement('canvas');
    canvas.width = w; canvas.height = h;
    canvas.setAttribute('aria-label', t('fb.shot'));
    S.shot = { base, canvas, covers: [], consent: false, covering: false };
    attachCovering(canvas);
    S.prepared = null;
    render();
  } catch {
    toast({ title: t('fb.shot.bad'), kind: 'error' });
  }
}

function drawShot(extra) {
  const { base, canvas, covers } = S.shot;
  const g = canvas.getContext('2d');
  g.drawImage(base, 0, 0);
  g.fillStyle = '#000';
  for (const r of extra ? [...covers, extra] : covers) g.fillRect(r.x, r.y, r.w, r.h);
}

// Drag a box over anything private; it is painted black into the picture itself before it is shown and sent.
function attachCovering(canvas) {
  const active = () => S.shot?.canvas === canvas && S.shot.covering;
  let start = null;
  const at = e => {
    const b = canvas.getBoundingClientRect();
    return { x: (e.clientX - b.left) * canvas.width / b.width, y: (e.clientY - b.top) * canvas.height / b.height };
  };
  const rect = (a, b) => ({ x: Math.min(a.x, b.x), y: Math.min(a.y, b.y), w: Math.abs(a.x - b.x), h: Math.abs(a.y - b.y) });
  canvas.addEventListener('pointerdown', e => {
    if (!active()) return;
    start = at(e); canvas.setPointerCapture(e.pointerId);
  });
  canvas.addEventListener('pointermove', e => { if (start) drawShot(rect(start, at(e))); });
  canvas.addEventListener('pointerup', e => {
    if (!start) return;
    const r = rect(start, at(e));
    start = null;
    if (r.w > 3 && r.h > 3) {
      S.shot.covers.push(r);
      S.shot.consent = false; // a changed picture needs a new look
      S.prepared = null;
      if ($('#consent')) $('#consent').checked = false;
      if ($('#next')) $('#next').disabled = true;
      if ($('#undo')) $('#undo').disabled = false;
    }
    drawShot();
  });
}

function canvasBlob(canvas, type, q) { return new Promise(res => canvas.toBlob(res, type, q)); }
function blobBase64(blob) {
  return new Promise((res, rej) => {
    const r = new FileReader();
    r.onload = () => res(String(r.result).split(',')[1]);
    r.onerror = rej;
    r.readAsDataURL(blob);
  });
}
async function shotPayload() {
  if (!S.shot) return null;
  drawShot();
  let blob = await canvasBlob(S.shot.canvas, 'image/png');
  let type = 'image/png';
  if (blob.size > MAX_BYTES) { blob = await canvasBlob(S.shot.canvas, 'image/jpeg', 0.85); type = 'image/jpeg'; }
  return { type, width: S.shot.canvas.width, height: S.shot.canvas.height, data: await blobBase64(blob) };
}

/* ---------- 4. Check and send ---------- */
async function prepare() {
  const body = {
    category: S.category, role: S.role, how_often: S.category === 'idea' ? '' : S.howOften, language: getLang(),
    description: S.basicsOnly ? '' : S.description, include_system: S.includeSystem,
    screenshot: S.basicsOnly ? null : await shotPayload(), screenshot_consent: !S.basicsOnly && !!S.shot?.consent,
  };
  S.prepared = await api('/api/feedback/v1/prepare', { method: 'POST', body, timeout: 45000 });
}

async function renderCheck() {
  setStep(4);
  if (!S.prepared) {
    view.innerHTML = `<div class="b-actions" role="status"><span class="k-progress is-indeterminate"><span></span></span>
      <span class="b-note">${esc(t('fb.preparing'))}</span></div>`;
    try { await prepare(); } catch (e) { return showError(e, () => { S.step = 3; render(); }); }
  }
  drawCheck(S.prepared.payload, { canToggle: true, id: S.prepared.id, bytes: S.prepared.bytes });
}

function hiddenWords(hidden) {
  const byLabel = new Map(); // "uuid" and "id" read the same: count them together
  for (const [k, n] of Object.entries(hidden || {})) {
    if (!(n > 0)) continue;
    const label = t('hide.' + k) === 'hide.' + k ? t('hide.other') : t('hide.' + k);
    byLabel.set(label, (byLabel.get(label) || 0) + n);
  }
  const parts = [...byLabel].map(([label, n]) => `${n} × ${label}`);
  return parts.length ? t('fb.hidden', { list: parts.join(', ') }) : t('fb.hidden.none');
}

// Placeholders the scrubber wrote ("<phone>") are shown as marked words, so the person sees what was taken out.
function markHidden(text) {
  return esc(text).replace(/&lt;(computer|name|wifi|email|url|ip|mac|phone|id-number|number|secret|user|uuid|id|dashboard|private|drive|path)&gt;|kp-&lt;profile&gt;/g,
    (m, k) => `<span class="b-hide">${esc(t('hide.' + (k || 'profile')))}</span>`);
}

function fmtUptime(min) {
  if (min < 60) return t('fb.minutes', { n: min });
  return t('fb.hours', { h: Math.floor(min / 60), m: min % 60 });
}

// Hardware rows in a fixed, readable order; anything else the report has is shown under its own key.
const HW_ORDER = ['sys_vendor', 'product_name', 'product', 'cpu', 'cores', 'avx2', 'ram_gb', 'disk_gb', 'disk_free_gb',
  'firmware', 'secure_boot', 'graphics', 'wifi', 'sound', 'sound_cards', 'battery'];
function hardwareFacts(hw) {
  if (!hw || typeof hw !== 'object') return '';
  const rank = k => { const i = HW_ORDER.indexOf(k); return i < 0 ? 99 : i; };
  const rows = Object.entries(hw).filter(([k, v]) => k !== 'schema' && k !== 'source' && v !== null &&
    ['string', 'number', 'boolean'].includes(typeof v)).sort((a, b) => rank(a[0]) - rank(b[0])).slice(0, 16);
  return rows.map(([k, v]) => {
    const label = t('hw.' + k) === 'hw.' + k ? k.replace(/_/g, ' ') : t('hw.' + k);
    const unit = /_gb$/.test(k) && typeof v === 'number' ? ' GB' : '';
    return `<dt>${esc(label)}</dt><dd>${markHidden(typeof v === 'boolean' ? t(v ? 'yes' : 'no') : String(v) + unit)}</dd>`;
  }).join('');
}

function rawJSON(p) {
  const copy = JSON.parse(JSON.stringify(p));
  if (copy.screenshot?.data) copy.screenshot.data = `<${Math.round(copy.screenshot.data.length * 0.75 / 1024)} KB>`;
  return JSON.stringify(copy, null, 2);
}

function drawCheck(p, { canToggle, id, bytes, saved = false }) {
  const sys = p.system;
  const shot = p.screenshot ? `<figure class="b-shot" style="margin:1rem 0 0"><img alt="${esc(t('fb.shot'))}"
    src="data:${esc(p.screenshot.type)};base64,${p.screenshot.data}"></figure>` : '';
  const facts = [
    [t('fb.step1'), catLabel(p.category)],
    p.how_often ? [t('fb.often'), t('often.' + p.how_often)] : null,
    p.role ? [t('fb.who'), t('fb.role.' + p.role)] : null,
  ].filter(Boolean).map(([k, v]) => `<dt>${esc(k)}</dt><dd>${esc(v)}</dd>`).join('');
  const sysSummary = sys ? `<p class="b-sum">${esc(t('fb.sum.system', { version: sys.version, channel: t('ch.' + sys.channel),
    n: sys.journal.length }))}</p>` : '';
  const sysPart = sys ? `
      <dl class="b-facts">
        <dt>${esc(t('fb.sys.version'))}</dt><dd class="k-num">${esc(sys.version)}${sys.commit ? ` <span class="b-mono">${esc(sys.commit)}</span>` : ''}</dd>
        <dt>${esc(t('fb.sys.channel'))}</dt><dd>${esc(t('ch.' + sys.channel))}</dd>
        <dt>${esc(t('fb.sys.update'))}</dt><dd>${esc(sys.update_state)}${sys.staged ? ` → ${esc(sys.staged)}` : ''}</dd>
        ${sys.mode ? `<dt>${esc(t('fb.sys.mode'))}</dt><dd>${esc(t('mode.' + sys.mode))}</dd>` : ''}
        <dt>${esc(t('fb.sys.linked'))}</dt><dd>${esc(t(sys.linked ? 'yes' : 'no'))}</dd>
        ${sys.session ? `<dt>${esc(t('fb.sys.session'))}</dt><dd>${esc(t('session.' + sys.session))}</dd>` : ''}
        <dt>${esc(t('fb.sys.uptime'))}</dt><dd class="k-num">${esc(fmtUptime(sys.uptime_minutes))}</dd>
        ${hardwareFacts(sys.hardware) ? `<dt>${esc(t('fb.sys.hardware'))}</dt><dd><dl class="b-facts">${hardwareFacts(sys.hardware)}</dl></dd>` : ''}
        <dt>${esc(t('fb.sys.failed'))}</dt><dd>${sys.failed_units.length ? sys.failed_units.map(markHidden).join(', ') : esc(t('fb.sys.none'))}</dd>
      </dl>
      <details class="b-more"><summary>${esc(t('fb.sys.journal'))}: ${esc(t('fb.journal.count', { n: sys.journal.length }))}</summary>
        <ul class="b-list">${sys.journal.map(j => `<li><span class="b-unit">${markHidden(j.unit)}</span>
          <span class="b-note k-num">${esc(j.time.replace('T', ' ').replace(':00Z', ' UTC'))}${j.count > 1 ? ` · ×${j.count}` : ''}</span><br>
          <span class="b-mono">${markHidden(j.message)}</span></li>`).join('') || `<li>${esc(t('fb.sys.none'))}</li>`}</ul>
      </details>` : `<p class="b-note">${esc(t('fb.attach.why'))}</p>`;

  view.innerHTML = `
    <section class="b-section">
      <h2 class="k-h2">${esc(t('fb.check'))}</h2>
      <p class="b-note" style="margin-top:.5rem">${esc(t('fb.check.lede'))}</p>
    </section>
    ${!S.config.sending ? `<div class="b-banner b-banner--warn" style="margin-top:1rem">${ic('usb')}<span>${esc(t('fb.nosend'))}</span></div>` : ''}
    <article class="b-slip" style="margin-top:1rem" aria-label="${esc(t('fb.check'))}">
      <div class="b-slip-part">
        <div class="b-slip-title">${esc(t('fb.part.yours'))}</div>
        <dl class="b-facts" style="margin-bottom:1rem">${facts}</dl>
        <div class="b-words" data-empty="${esc(t('fb.nowords'))}">${markHidden(p.description)}</div>
        ${shot}
      </div>
      <div class="b-tear" role="separator"></div>
      <div class="b-slip-part ${sys ? '' : 'b-off'}">
        <div class="b-slip-title"><span>${esc(t('fb.part.computer'))}</span>
          ${canToggle ? `<label class="k-check" style="min-height:auto"><input type="checkbox" id="attach" ${sys ? 'checked' : ''}>
            <small>${esc(t('fb.attach'))}</small></label>` : ''}</div>
        ${sys ? sysSummary : sysPart}
        <p class="b-hidden-note">${icon('check')}<span>${esc(hiddenWords(p.hidden))}</span></p>
        <details class="b-more b-details" id="details"><summary>${esc(t('fb.details'))}</summary>
          ${sys ? sysPart : ''}
          <details class="b-more"><summary>${esc(t('fb.raw'))}</summary>
            <p class="b-note">${esc(t('fb.raw.note'))}</p>
            <pre class="b-raw b-mono k-selectable">${esc(rawJSON(p))}</pre></details>
        </details>
      </div>
      <div class="b-slip-foot"><span>${esc(t('fb.size', { id: (id || p.id).slice(0, 8), kb: Math.max(1, Math.round(bytes / 1024)) }))}</span>
        <span>${esc(p.created.replace('T', ' ').slice(0, 16))}</span></div>
    </article>
    <p class="b-note" style="margin-top:1rem">${esc(t('fb.where'))}</p>
    ${needsConsent(p) ? `
    <section class="b-consent-box" aria-labelledby="cons-t">
      <h3 class="k-h2" id="cons-t">${esc(t('fb.consent.title'))}</h3>
      <p>${esc(t(p.screenshot ? 'fb.consent.body' : 'fb.consent.words'))}</p>
      <label class="k-field"><span class="k-field-label">${esc(t('pin.label'))}</span>
        <input class="k-input" id="consent-pin" type="password" inputmode="numeric" autocomplete="off" maxlength="64"></label>
      <p class="k-field-error" id="consent-err" role="alert" hidden></p>
      ${saved ? '' : `<button type="button" class="k-btn k-btn--quiet" id="basics">${esc(t('fb.consent.basics'))}</button>`}
    </section>` : ''}
    ${S.basicsOnly && !saved ? `<div class="b-banner" style="margin-top:1rem">${icon('info')}<span>${esc(t('fb.basics.note'))}
      <button type="button" class="k-btn k-btn--quiet" id="basics-back" style="margin-top:.5rem">${esc(t('fb.basics.back'))}</button></span></div>` : ''}
    <div class="b-actions">
      <button type="button" class="k-btn" id="back">${esc(t('fb.back'))}</button>
      <span class="b-spacer"></span>
      ${saved ? '' : `<button type="button" class="k-btn" id="save">${ic('usb', 'b-icon-sm')} ${esc(t('fb.save'))}</button>`}
      ${S.config.sending ? `<button type="button" class="k-btn k-btn--primary" id="send">${ic('send', 'b-icon-sm')} ${esc(t('fb.send'))}</button>` : ''}
    </div>`;
  $('#back').addEventListener('click', () => {
    if (saved) { S.saved = null; S.step = 1; } else S.step = 3;
    if (S.basicsOnly) { S.basicsOnly = false; S.prepared = null; }
    render(); focusView();
  });
  $('#basics')?.addEventListener('click', () => { S.basicsOnly = true; S.prepared = null; renderCheck(); });
  $('#basics-back')?.addEventListener('click', () => { S.basicsOnly = false; S.prepared = null; renderCheck(); });
  $('#attach')?.addEventListener('change', async e => {
    S.includeSystem = e.target.checked;
    S.prepared = null;
    renderCheck();
  });
  $('#save')?.addEventListener('click', saveToUSB);
  $('#send')?.addEventListener('click', saved ? sendSaved : send);
}

function busyButton(btn, key) {
  if (!btn) return () => {};
  const html = btn.innerHTML;
  btn.disabled = true;
  btn.textContent = t(key);
  return () => { btn.disabled = false; btn.innerHTML = html; };
}

// The report holds the person's words or a picture: a guardian or the school admin enters the PIN first (B1).
function needsConsent(p) { return !!(p && ((p.description || '').trim() || p.screenshot)); }

// The PIN from the check step, or null after saying it is missing.
function consentPIN() {
  const input = $('#consent-pin');
  if (!input) return '';
  const pin = input.value.trim();
  if (!pin) { consentError({ code: 'consent_required' }); input.focus(); return null; }
  return pin;
}
function consentError(e) {
  const box = $('#consent-err');
  if (!box) return false;
  let text;
  if (e.code === 'pin_wrong') text = e.data?.attempts_left != null ? t('err.pin_wrong_left', { n: e.data.attempts_left }) : t('err.pin_wrong');
  else if (e.code === 'rate_limited' && e.data?.retry_after) text = t('err.pin_locked', { n: Math.max(1, Math.ceil(e.data.retry_after / 60)) });
  else if (e.code === 'consent_required' || e.code === 'policyd_unavailable') text = t('err.' + e.code);
  else return false;
  box.textContent = text; box.hidden = false;
  $('#consent-pin')?.select();
  return true;
}

// POST that keeps the error body (attempts_left, retry_after); returns the Response for files.
async function post(path, body, { raw = false } = {}) {
  const res = await fetch(path, { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body), cache: 'no-store' });
  if (!res.ok) {
    const data = await res.json().catch(() => ({}));
    throw Object.assign(new Error(data.error || res.statusText), { code: data.error, data, status: res.status });
  }
  return raw ? res : res.json();
}

async function send() {
  const pin = consentPIN();
  if (pin === null) return;
  const done = busyButton($('#send'), 'fb.sending');
  try {
    const r = await post('/api/feedback/v1/send', { id: S.prepared.id, sha256: S.prepared.sha256, ...(pin ? { guardian_pin: pin } : {}) });
    renderDone({ issue: r.issue, duplicate: r.duplicate });
  } catch (e) {
    done();
    if (e.code === 'not_prepared') { S.prepared = null; toast({ title: t('err.not_prepared'), kind: 'warn' }); return renderCheck(); }
    if (consentError(e)) return;
    showError(e);
  }
}

async function saveToUSB() {
  const pin = consentPIN();
  if (pin === null) return;
  const done = busyButton($('#save'), 'fb.saving');
  const { id, sha256, file_name: name } = S.prepared;
  try {
    const res = await post('/api/feedback/v1/file', { id, sha256, ...(pin ? { guardian_pin: pin } : {}) }, { raw: true });
    const blob = await res.blob();
    if (window.showSaveFilePicker) {
      let handle;
      try {
        handle = await window.showSaveFilePicker({ suggestedName: name, startIn: 'desktop',
          types: [{ description: 'Khoj OS feedback', accept: { 'application/json': ['.json'] } }] });
      } catch (e) { done(); if (e.name === 'AbortError') return; throw e; }
      const w = await handle.createWritable();
      await w.write(blob);
      await w.close();
    } else {
      const a = document.createElement('a');
      a.href = URL.createObjectURL(blob);
      a.download = name;
      document.body.append(a);
      a.click();
      setTimeout(() => { URL.revokeObjectURL(a.href); a.remove(); }, 2000);
    }
    renderDone({ savedName: name });
  } catch (e) {
    done();
    if (e.code === 'not_prepared') { S.prepared = null; toast({ title: t('err.not_prepared'), kind: 'warn' }); return renderCheck(); }
    if (consentError(e)) return;
    toast({ title: e.code === 'exam_mode' ? t('err.exam_mode') : t('err.save'), kind: 'error' });
  }
}

function errorText(e) {
  const c = e?.code || '';
  if (c.startsWith('rejected_')) return t('err.rejected');
  const k = 'err.' + c;
  return t(k) !== k ? t(k) : t('err.generic');
}

function showError(e, back) {
  toast({ title: errorText(e), kind: 'error', timeout: 9000 });
  if (back && !S.prepared) back();
}

/* ---------- Done ---------- */
function renderDone({ issue, duplicate, savedName }) {
  setStep(0);
  if (duplicate && !savedName) {
    view.innerHTML = `
    <section class="b-done" role="status">
      <span class="b-done-mark">${icon('check')}</span>
      <h2 class="k-h1">${esc(t('fb.sent.dup'))}</h2>
      <div class="b-actions">
        <button type="button" class="k-btn" id="again">${esc(t('fb.again'))}</button>
        <a class="k-btn k-btn--primary" href="http://127.0.0.1:8730/" id="home">${esc(t('fb.home'))}</a>
      </div>
    </section>`;
    $('#again').addEventListener('click', reset);
    return focusView();
  }
  view.innerHTML = `
    <section class="b-done" role="status">
      <span class="b-done-mark">${savedName ? ic('usb') : icon('check')}</span>
      <h2 class="k-h1">${esc(t(savedName ? 'fb.saved' : 'fb.sent'))}</h2>
      <p class="k-lede" style="margin:0">${esc(t(savedName ? 'fb.saved.body' : 'fb.sent.body'))}</p>
      ${issue ? `<p class="b-note">${esc(t('fb.sent.ref'))}</p><p class="b-ref">${esc(String(issue))}</p>` : ''}
      ${savedName ? `<p class="b-note">${esc(t('fb.saved.name'))}</p><p class="b-mono k-selectable">${esc(savedName)}</p>` : ''}
      <div class="b-actions">
        <button type="button" class="k-btn" id="again">${esc(t('fb.again'))}</button>
        <a class="k-btn k-btn--primary" href="http://127.0.0.1:8730/" id="home">${esc(t('fb.home'))}</a>
      </div>
    </section>`;
  $('#again').addEventListener('click', reset);
  focusView();
}

function reset() {
  Object.assign(S, { step: 1, category: '', howOften: '', description: '', shot: null, includeSystem: true, basicsOnly: false, prepared: null, saved: null });
  render(); focusView();
}

/* ---------- A report saved on a USB stick ---------- */
function renderSavedPick() {
  setStep(0);
  view.innerHTML = `
    <section class="b-section">
      <h2 class="k-h2">${esc(t('fb.file.title'))}</h2>
      <p class="b-note" style="margin-top:.5rem">${esc(t('fb.file.lede'))}</p>
      <div class="b-drop" style="margin-top:1rem">${ic('file')}
        <label class="k-btn k-btn--primary"><input type="file" id="pick-file" accept=".json,application/json" class="k-visually-hidden">
          ${esc(t('fb.file.choose'))}</label></div>
    </section>
    <div class="b-actions"><button type="button" class="k-btn" id="back">${esc(t('fb.back'))}</button></div>`;
  $('#back').addEventListener('click', () => { S.step = 1; render(); focusView(); });
  $('#pick-file').addEventListener('change', async e => {
    const f = e.target.files[0];
    if (!f) return;
    try {
      if (f.size > 7 * 1024 * 1024) throw new Error('size');
      const text = await f.text();
      const file = JSON.parse(text);
      if (file.kind !== 'khoj-feedback-file' || !file.payload || file.payload.kind !== 'khoj-feedback') throw new Error('kind');
      S.saved = { text, payload: file.payload };
      setStep(4);
      drawCheck(file.payload, { canToggle: false, id: file.payload.id, bytes: text.length, saved: true });
      applyI18n(view);
    } catch {
      toast({ title: t('fb.file.bad'), kind: 'error' });
    }
  });
}

async function sendSaved() {
  const pin = consentPIN();
  if (pin === null) return;
  const done = busyButton($('#send'), 'fb.sending');
  try {
    const data = await post('/api/feedback/v1/send-file', { file: S.saved.text, ...(pin ? { guardian_pin: pin } : {}) });
    renderDone({ issue: data.issue, duplicate: data.duplicate });
  } catch (e) {
    done();
    if (consentError(e)) return;
    const bad = e.code === 'bad_checksum' || e.code === 'bad_file';
    toast({ title: bad ? t('fb.file.bad') : errorText(e), kind: 'error', timeout: 9000 });
  }
}

/* ---------- Exam mode ---------- */
function renderExam() {
  setStep(0);
  view.innerHTML = `<div class="b-banner b-banner--warn">${ic('rules')}<span><strong>${esc(t('fb.exam'))}</strong>${esc(t('fb.exam.body'))}</span></div>`;
}

/* ---------- Start ---------- */
async function start() {
  $('#steps').setAttribute('aria-label', t('fb.steps'));
  try { S.config = await api('/api/feedback/v1/config'); } catch { /* keep the defaults: save to USB still works */ }
  render();
}
onLang(() => {
  $('#steps').setAttribute('aria-label', t('fb.steps'));
  if (S.saved && S.step === 4) drawCheck(S.saved.payload, { canToggle: false, id: S.saved.payload.id, bytes: S.saved.text.length, saved: true });
  else if (S.step === 4 && S.prepared) drawCheck(S.prepared.payload, { canToggle: true, id: S.prepared.id, bytes: S.prepared.bytes });
  else if (S.step >= 1 && S.step <= 3) render();
  applyI18n(view);
});
start();
