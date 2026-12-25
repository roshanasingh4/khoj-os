// Mission: make a photo and a signature fit an upload page's limits, with a real image tool on this computer.
import { t } from '/shared/khoj-os.js';
import { h, tx, ic, practiceFrame, kb, blobURL, note } from '../ui.js';
import { loadBitmap, cover, toBlob, fitJpeg, whiten, samplePhoto, sampleSignature } from '../imagetools.js';
import * as docs from '../docsapi.js';

export const TARGETS = {
  photo: { w: 200, h: 230, max: 50000, name: 'Photo.jpg' },
  sign: { w: 140, h: 60, max: 20000, name: 'Signature.jpg' },
};

const strings = {
  en: {
    'photo.title': 'Resize a photo to upload',
    'photo.desc': 'Upload pages often want a photo of an exact size, under a size limit. Use the photo tool on this computer to get it right.',
    'photo.task.photo': 'Upload a photo of 200 × 230 pixels, under 50 KB',
    'photo.tip.photo': 'Crop, then press "Fit under the limit". Check both numbers turn green.',
    'photo.task.sign': 'Upload a signature of 140 × 60 pixels, under 20 KB',
    'photo.tip.sign': 'Turn on "Clean white paper" so only the ink shows.',
    'photo.tool': 'Photo tool',
    'photo.tool.note': 'This tool is real and works offline. Your photos never leave this computer.',
    'photo.kind.photo': 'Photo', 'photo.kind.sign': 'Signature',
    'photo.source': 'Picture', 'photo.sample': 'Use the practice picture', 'photo.own': 'Choose my own picture',
    'photo.orig': 'Original: {w} × {h} pixels, {size}',
    'photo.zoom': 'Zoom', 'photo.x': 'Move left or right', 'photo.y': 'Move up or down',
    'photo.white': 'Clean white paper', 'photo.quality': 'Quality',
    'photo.fit': 'Fit under the limit', 'photo.fitting': 'Making it fit…',
    'photo.result': 'Result', 'photo.dims': '{w} × {h} pixels', 'photo.size': '{size}',
    'photo.need': 'Needed: {w} × {h} pixels, under {max}',
    'photo.upload': 'Upload to the practice page', 'photo.save': 'Save to My Documents',
    'photo.saved': 'Saved in My Documents as {name}', 'photo.downloaded': 'Downloaded {name}',
    'photo.exists': 'A file called {name} is already in My Documents. It was replaced.',
    'photo.brand': 'Abhyas Scholarship (practice portal)',
    'photo.portal.h': 'Step 3 of 4: Upload photo and signature',
    'photo.portal.photo': 'Photograph', 'photo.portal.sign': 'Signature',
    'photo.portal.rule': 'JPG only. {w} × {h} pixels. Under {max}.',
    'photo.portal.none': 'No file uploaded yet.',
    'photo.portal.orig': 'Try uploading the original',
    'photo.portal.ok': 'Uploaded: {dims}, {size}.',
    'photo.portal.e.dims': 'Not accepted. The picture must be exactly {w} × {h} pixels. Yours is {aw} × {ah}.',
    'photo.portal.e.size': 'Not accepted. The file must be under {max}. Yours is {size}.',
    'photo.q1': 'An upload page says "under 50 KB". Your photo is 180 KB. What do you do?',
    'photo.q1.a': 'Compress it until it is under 50 KB', 'photo.q1.b': 'Upload it anyway', 'photo.q1.c': 'Take a new photo from far away',
    'photo.q1.why': 'Lower the quality or the size until the number is under the limit. The page refuses bigger files.',
    'photo.q2': 'What does "200 × 230 pixels" mean?',
    'photo.q2.a': '200 dots wide and 230 dots tall', 'photo.q2.b': 'The file size', 'photo.q2.c': '200 KB to 230 KB',
    'photo.q2.why': 'Pixels are the dots in a picture: the first number is the width, the second the height.',
    'photo.q3': 'Which signature is best for an upload?',
    'photo.q3.a': 'Dark ink on clean white paper, cropped close', 'photo.q3.b': 'A blurry photo on a coloured table', 'photo.q3.c': 'Your name typed in a big font',
    'photo.q3.why': 'Portals want your real signature, clear and dark on white, with little empty space around it.',
  },
  hi: {
    'photo.title': 'अपलोड के लिए फ़ोटो का आकार बदलें',
    'photo.desc': 'अपलोड पेज अक्सर ठीक माप की और तय सीमा से छोटी फ़ोटो माँगते हैं। इस कंप्यूटर के फ़ोटो टूल से सही बनाएँ।',
    'photo.task.photo': '200 × 230 पिक्सेल की, 50 KB से छोटी फ़ोटो अपलोड करें',
    'photo.tip.photo': 'काटें, फिर "सीमा में लाएँ" दबाएँ। देखें कि दोनों संख्याएँ हरी हो जाएँ।',
    'photo.task.sign': '140 × 60 पिक्सेल का, 20 KB से छोटा हस्ताक्षर अपलोड करें',
    'photo.tip.sign': '"साफ़ सफ़ेद कागज़" चालू करें ताकि सिर्फ़ स्याही दिखे।',
    'photo.tool': 'फ़ोटो टूल',
    'photo.tool.note': 'यह टूल असली है और बिना इंटरनेट चलता है। आपकी फ़ोटो इस कंप्यूटर से बाहर नहीं जाती।',
    'photo.kind.photo': 'फ़ोटो', 'photo.kind.sign': 'हस्ताक्षर',
    'photo.source': 'तस्वीर', 'photo.sample': 'अभ्यास वाली तस्वीर लें', 'photo.own': 'अपनी तस्वीर चुनें',
    'photo.orig': 'असली: {w} × {h} पिक्सेल, {size}',
    'photo.zoom': 'ज़ूम', 'photo.x': 'बाएँ या दाएँ खिसकाएँ', 'photo.y': 'ऊपर या नीचे खिसकाएँ',
    'photo.white': 'साफ़ सफ़ेद कागज़', 'photo.quality': 'क्वालिटी',
    'photo.fit': 'सीमा में लाएँ', 'photo.fitting': 'सीमा में ला रहे हैं…',
    'photo.result': 'नतीजा', 'photo.dims': '{w} × {h} पिक्सेल', 'photo.size': '{size}',
    'photo.need': 'चाहिए: {w} × {h} पिक्सेल, {max} से कम',
    'photo.upload': 'अभ्यास पेज पर अपलोड करें', 'photo.save': 'मेरे दस्तावेज़ में सहेजें',
    'photo.saved': 'मेरे दस्तावेज़ में {name} नाम से सहेजा', 'photo.downloaded': '{name} डाउनलोड हुई',
    'photo.exists': '{name} नाम की फ़ाइल पहले से थी। उसे बदल दिया गया।',
    'photo.brand': 'अभ्यास छात्रवृत्ति (अभ्यास पोर्टल)',
    'photo.portal.h': 'चरण 4 में से 3: फ़ोटो और हस्ताक्षर अपलोड करें',
    'photo.portal.photo': 'फ़ोटो', 'photo.portal.sign': 'हस्ताक्षर',
    'photo.portal.rule': 'सिर्फ़ JPG। {w} × {h} पिक्सेल। {max} से कम।',
    'photo.portal.none': 'अभी कोई फ़ाइल अपलोड नहीं हुई।',
    'photo.portal.orig': 'असली तस्वीर अपलोड करके देखें',
    'photo.portal.ok': 'अपलोड हो गई: {dims}, {size}।',
    'photo.portal.e.dims': 'नहीं मानी गई। तस्वीर ठीक {w} × {h} पिक्सेल की होनी चाहिए। आपकी {aw} × {ah} है।',
    'photo.portal.e.size': 'नहीं मानी गई। फ़ाइल {max} से छोटी होनी चाहिए। आपकी {size} है।',
    'photo.q1': 'अपलोड पेज पर लिखा है "50 KB से कम"। आपकी फ़ोटो 180 KB की है। क्या करें?',
    'photo.q1.a': '50 KB से कम होने तक कंप्रेस करें', 'photo.q1.b': 'फिर भी अपलोड कर दें', 'photo.q1.c': 'दूर से नई फ़ोटो लें',
    'photo.q1.why': 'क्वालिटी या माप तब तक घटाएँ जब तक संख्या सीमा से कम न हो जाए। पेज बड़ी फ़ाइलें नहीं लेता।',
    'photo.q2': '"200 × 230 पिक्सेल" का क्या मतलब है?',
    'photo.q2.a': '200 बिंदु चौड़ी और 230 बिंदु ऊँची', 'photo.q2.b': 'फ़ाइल का साइज़', 'photo.q2.c': '200 KB से 230 KB',
    'photo.q2.why': 'पिक्सेल तस्वीर के बिंदु हैं: पहली संख्या चौड़ाई है, दूसरी ऊँचाई।',
    'photo.q3': 'अपलोड के लिए कौन-सा हस्ताक्षर सबसे अच्छा है?',
    'photo.q3.a': 'साफ़ सफ़ेद कागज़ पर गहरी स्याही, पास से कटा हुआ', 'photo.q3.b': 'रंगीन मेज़ पर धुंधली फ़ोटो', 'photo.q3.c': 'बड़े अक्षरों में टाइप किया नाम',
    'photo.q3.why': 'पोर्टल आपका असली हस्ताक्षर चाहते हैं: सफ़ेद पर साफ़ और गहरा, आसपास कम खाली जगह।',
  },
};

function slider(id, labelKey, min, max, step, value, oninput) {
  const el = h('input', { type: 'range', class: 'k-range', id, min, max, step, value, oninput, 'data-test': id });
  const sync = () => el.style.setProperty('--k-fill', `${((el.value - min) / (max - min)) * 100}%`);
  el.addEventListener('input', sync);
  sync();
  return h('div', { class: 'k-field ls-slider' }, h('label', { class: 'k-field-label', for: id }, tx(labelKey)), el);
}

function render(stage, api) {
  let kind = 'photo';
  const src = { photo: null, sign: null };
  const orig = { photo: null, sign: null };
  const opts = { photo: { zoom: 1, cx: 0.5, cy: 0.42, q: 0.92, white: false }, sign: { zoom: 1.15, cx: 0.5, cy: 0.55, q: 0.92, white: false } };
  let result = null; // { blob, width, height }
  let busy = false;
  let gen = 0; // only the newest drawing is shown

  const origInfo = h('p', { class: 'ls-tool-orig', 'data-test': 'orig-info' });
  const preview = h('img', { class: 'ls-tool-preview', alt: '', 'data-test': 'result-img' });
  const readDims = h('span', { class: 'ls-readout', 'data-test': 'result-dims' });
  const readSize = h('span', { class: 'ls-readout', 'data-test': 'result-size' });
  const need = h('p', { class: 'ls-tool-need' });
  const fitBtn = h('button', { class: 'k-btn', 'data-test': 'fit', onclick: autoFit }, tx('photo.fit'));
  const upBtn = h('button', { class: 'k-btn k-btn--primary', 'data-test': 'upload', onclick: () => upload(result) }, tx('photo.upload'));
  const saveBtn = h('button', { class: 'k-btn k-btn--quiet', 'data-test': 'save-photo', onclick: saveDoc }, ic('folder'), tx('photo.save'));
  const fileIn = h('input', { type: 'file', accept: 'image/*', class: 'k-visually-hidden', id: 'photo-file', onchange: ownPicture });
  const kinds = h('div', { class: 'k-seg', role: 'radiogroup' });
  const controls = h('div', { class: 'ls-tool-controls' });

  async function setSource(c, blob) {
    src[kind] = c;
    orig[kind] = blob || await toBlob(c, 'image/jpeg', 0.92);
    origInfo.textContent = t('photo.orig', { w: c.width, h: c.height, size: kb(orig[kind].size) });
    await redraw();
  }

  async function ownPicture() {
    const f = fileIn.files?.[0];
    if (!f) return;
    const bmp = await loadBitmap(f);
    const c = document.createElement('canvas');
    c.width = bmp.width; c.height = bmp.height;
    c.getContext('2d').drawImage(bmp, 0, 0);
    await setSource(c, f);
  }

  function processed() {
    const T = TARGETS[kind], o = opts[kind];
    let c = cover(src[kind], T.w, T.h, o);
    if (o.white) c = whiten(c);
    return c;
  }

  let timer = 0;
  function schedule() { clearTimeout(timer); timer = setTimeout(redraw, 120); }

  async function redraw() {
    if (!src[kind]) return;
    const my = ++gen;
    const c = processed();
    const blob = await toBlob(c, 'image/jpeg', opts[kind].q);
    if (my === gen) show({ blob, width: c.width, height: c.height });
  }

  function show(r) {
    result = r;
    const T = TARGETS[kind];
    preview.src = blobURL(r.blob);
    preview.dataset.bytes = String(r.blob.size);
    preview.dataset.width = String(r.width);
    preview.dataset.height = String(r.height);
    readDims.textContent = t('photo.dims', { w: r.width, h: r.height });
    readDims.classList.toggle('is-ok', r.width === T.w && r.height === T.h);
    readSize.textContent = kb(r.blob.size);
    readSize.classList.toggle('is-ok', r.blob.size <= T.max);
    readSize.classList.toggle('is-bad', r.blob.size > T.max);
    need.textContent = t('photo.need', { w: T.w, h: T.h, max: kb(T.max) });
  }

  async function autoFit() {
    if (busy || !src[kind]) return;
    busy = true;
    clearTimeout(timer);
    const my = ++gen;
    fitBtn.disabled = true;
    fitBtn.textContent = t('photo.fitting');
    const r = await fitJpeg(processed(), TARGETS[kind].max - 500);
    opts[kind].q = r.quality;
    const q = controls.querySelector('#q');
    if (q) { q.value = String(Math.floor(r.quality * 100)); q.dispatchEvent(new Event('input')); }
    clearTimeout(timer);
    if (my === gen) show(r);
    fitBtn.disabled = false;
    fitBtn.textContent = t('photo.fit');
    busy = false;
  }

  async function saveDoc() {
    if (!result) return;
    const name = TARGETS[kind].name;
    try {
      const m = await docs.save('photos', name, result.blob, { replace: true });
      note({ title: t(m === 'download' ? 'photo.downloaded' : 'photo.saved', { name }), iconName: 'check' });
    } catch (e) {
      note({ kind: 'error', title: t(`docs.e.${e.code || 'failed'}`) });
    }
  }

  // The practice portal
  const slots = {};
  const portalSlot = k => {
    const T = TARGETS[k];
    const status = h('p', { class: 'ls-slot-status', 'data-test': `slot-${k}-status` }, tx('photo.portal.none'));
    const thumb = h('div', { class: 'ls-slot-thumb', style: { aspectRatio: `${T.w} / ${T.h}` } });
    slots[k] = { status, thumb };
    return h('div', { class: 'ls-slot', 'data-test': `slot-${k}` },
      thumb,
      h('div', {}, tx(`photo.portal.${k}`, 'h3', { class: 'ls-slot-h' }),
        h('p', { class: 'ls-site-p' }, t('photo.portal.rule', { w: T.w, h: T.h, max: kb(T.max) })),
        status,
        h('button', { class: 'ls-linkbtn', 'data-test': `slot-${k}-orig`, onclick: () => { kind = k; drawKinds(); upload({ blob: orig[k], width: src[k]?.width, height: src[k]?.height }, k); } },
          tx('photo.portal.orig'))));
  };

  function upload(r, k = kind) {
    if (!r?.blob) return;
    const T = TARGETS[k], s = slots[k];
    let err = null;
    if (r.width !== T.w || r.height !== T.h) err = t('photo.portal.e.dims', { w: T.w, h: T.h, aw: r.width, ah: r.height });
    else if (r.blob.size > T.max) err = t('photo.portal.e.size', { max: kb(T.max), size: kb(r.blob.size) });
    s.status.className = `ls-slot-status ${err ? 'is-bad' : 'is-ok'}`;
    s.status.textContent = err || t('photo.portal.ok', { dims: t('photo.dims', { w: r.width, h: r.height }), size: kb(r.blob.size) });
    s.status.dataset.accepted = err ? '0' : '1';
    if (!err) {
      s.thumb.replaceChildren(h('img', { src: blobURL(r.blob), alt: '' }));
      api.complete(k === 'photo' ? 'photo' : 'sign');
    }
  }

  function drawControls() {
    const o = opts[kind];
    controls.replaceChildren(...[
      slider('zoom', 'photo.zoom', 1, 3, 0.01, o.zoom, e => { o.zoom = +e.target.value; schedule(); }),
      slider('cx', 'photo.x', 0, 1, 0.01, o.cx, e => { o.cx = +e.target.value; schedule(); }),
      slider('cy', 'photo.y', 0, 1, 0.01, o.cy, e => { o.cy = +e.target.value; schedule(); }),
      slider('q', 'photo.quality', 10, 95, 1, Math.round(o.q * 100), e => { o.q = e.target.value / 100; schedule(); }),
      kind === 'sign' ? h('label', { class: 'k-check' }, h('input', { type: 'checkbox', 'data-test': 'white', checked: o.white,
        onchange: e => { o.white = e.target.checked; schedule(); } }), tx('photo.white')) : null].filter(Boolean));
  }

  function drawKinds() {
    kinds.replaceChildren(...['photo', 'sign'].map(k => h('button', { role: 'radio', 'aria-checked': String(kind === k), 'data-test': `kind-${k}`,
      onclick: async () => { kind = k; drawKinds(); drawControls(); if (!src[k]) await setSource(k === 'photo' ? samplePhoto() : sampleSignature()); else { origInfo.textContent = t('photo.orig', { w: src[k].width, h: src[k].height, size: kb(orig[k].size) }); await redraw(); } } },
    tx(`photo.kind.${k}`))));
  }

  const tool = h('section', { class: 'k-card ls-tool', 'aria-labelledby': 'tool-h' },
    h('div', { class: 'ls-tool-head' }, ic('photo'), tx('photo.tool', 'h2', { class: 'k-h2', id: 'tool-h' })),
    tx('photo.tool.note', 'p', { class: 'ls-tool-note' }),
    kinds,
    h('div', { class: 'ls-tool-src' },
      h('button', { class: 'k-btn k-btn--quiet', onclick: () => setSource(kind === 'photo' ? samplePhoto() : sampleSignature()) }, tx('photo.sample')),
      h('label', { class: 'k-btn k-btn--quiet', for: 'photo-file' }, tx('photo.own')), fileIn),
    origInfo,
    h('div', { class: 'ls-tool-main' },
      controls,
      h('div', { class: 'ls-tool-out' },
        tx('photo.result', 'p', { class: 'k-field-label' }),
        h('div', { class: 'ls-tool-frame' }, preview),
        h('p', { class: 'ls-readouts' }, readDims, readSize),
        need)),
    h('div', { class: 'ls-tool-actions' }, fitBtn, upBtn, saveBtn));

  const portal = practiceFrame('photo.brand', h('div', {},
    tx('photo.portal.h', 'h2', { class: 'ls-site-h' }),
    h('div', { class: 'ls-slots' }, portalSlot('photo'), portalSlot('sign'))), { tone: 'plum', address: 'abhyas-scholarship.example/upload' });

  stage.replaceChildren(h('div', { class: 'ls-two' }, tool, portal));
  drawKinds();
  drawControls();
  setSource(samplePhoto());
  return () => clearTimeout(timer);
}

export default {
  id: 'photo', icon: 'photo', minutes: 8, tone: 'teal', strings,
  tasks: ['photo', 'sign'],
  quiz: [
    { q: 'photo.q1', options: ['photo.q1.a', 'photo.q1.b', 'photo.q1.c'], answer: 0, why: 'photo.q1.why' },
    { q: 'photo.q2', options: ['photo.q2.a', 'photo.q2.b', 'photo.q2.c'], answer: 0, why: 'photo.q2.why' },
    { q: 'photo.q3', options: ['photo.q3.a', 'photo.q3.b', 'photo.q3.c'], answer: 0, why: 'photo.q3.why' },
  ],
  render,
};
