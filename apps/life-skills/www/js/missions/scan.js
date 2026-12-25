// Mission: turn a phone photo of a page into a clean PDF under an upload limit.
import { t, getLang } from '/shared/khoj-os.js';
import { h, tx, ic, practiceFrame, kb, blobURL, note } from '../ui.js';
import { loadBitmap, rotate, scanLook, trim, sampleScan, fit } from '../imagetools.js';
import { canvasesToPdf } from '../pdf.js';
import * as docs from '../docsapi.js';

export const PDF_MAX = 300000;

const strings = {
  en: {
    'scan.title': 'Make a PDF from a photo',
    'scan.desc': 'Many forms want your marksheet as one PDF. Photograph the page, straighten it, clean it up and make a small PDF.',
    'scan.task.upright': 'Turn the page the right way up',
    'scan.tip.upright': 'The photo was taken sideways. Use the turn buttons.',
    'scan.task.clean': 'Make it look like a scan',
    'scan.tip.clean': 'This turns the page grey and the paper white, so text is easy to read and the file is smaller.',
    'scan.task.pdf': 'Make a PDF under 300 KB and upload it',
    'scan.tip.pdf': 'Press "Make PDF", check the size, then upload it to the practice page.',
    'scan.tool': 'Scan to PDF',
    'scan.tool.note': 'Works offline. Pages stay on this computer.',
    'scan.pages': 'Pages', 'scan.page': 'Page {n}', 'scan.add': 'Add a photo of a page', 'scan.sample': 'Add the practice page',
    'scan.left': 'Turn left', 'scan.right': 'Turn right', 'scan.clean': 'Look like a scan', 'scan.crop': 'Cut off the edges',
    'scan.removepage': 'Remove this page',
    'scan.make': 'Make PDF', 'scan.making': 'Making PDF…',
    'scan.made': 'PDF ready: {pages} pages, {size}', 'scan.made1': 'PDF ready: 1 page, {size}',
    'scan.open': 'Open the PDF', 'scan.upload': 'Upload to the practice page', 'scan.save': 'Save to My Documents',
    'scan.saved': 'Saved in My Documents as {name}', 'scan.downloaded': 'Downloaded {name}',
    'scan.brand': 'Abhyas Scholarship (practice portal)',
    'scan.portal.h': 'Step 4 of 4: Upload your last marksheet',
    'scan.portal.rule': 'One PDF file, under 300 KB. The page must be the right way up and easy to read.',
    'scan.portal.none': 'No file uploaded yet.',
    'scan.portal.ok': 'Uploaded: Marksheet.pdf, {size}. Your application is complete.',
    'scan.portal.e.size': 'Not accepted. The PDF must be under 300 KB. Yours is {size}.',
    'scan.portal.e.side': 'Not accepted. The marksheet is sideways. Turn it the right way up and make the PDF again.',
    'scan.portal.e.none': 'Make the PDF first.',
    'scan.q1': 'Your PDF is 2 MB and the limit is 300 KB. What helps most?',
    'scan.q1.a': 'Use "Look like a scan" and make the PDF again', 'scan.q1.b': 'Add more pages', 'scan.q1.c': 'Rename the file',
    'scan.q1.why': 'A grey, clean page needs far fewer bytes than a colour photo of a table.',
    'scan.q2': 'You need to send three pages of a certificate. What is best?',
    'scan.q2.a': 'Three separate photos', 'scan.q2.b': 'One PDF with all three pages in order', 'scan.q2.c': 'Only the first page',
    'scan.q2.why': 'Most forms want one PDF file. Add the pages in order, then make the PDF.',
    'scan.q3': 'Before uploading a scan, what should you check?',
    'scan.q3.a': 'It is upright, readable, and under the size limit', 'scan.q3.b': 'It is in colour', 'scan.q3.c': 'Nothing',
    'scan.q3.why': 'A sideways or blurry page can get your application rejected.',
  },
  hi: {
    'scan.title': 'फ़ोटो से PDF बनाएँ',
    'scan.desc': 'कई फ़ॉर्म मार्कशीट एक PDF में माँगते हैं। पेज की फ़ोटो लें, सीधा करें, साफ़ करें और छोटी PDF बनाएँ।',
    'scan.task.upright': 'पेज को सीधा करें',
    'scan.tip.upright': 'फ़ोटो तिरछी खींची गई है। घुमाने वाले बटन इस्तेमाल करें।',
    'scan.task.clean': 'इसे स्कैन जैसा बनाएँ',
    'scan.tip.clean': 'इससे पेज ग्रे और कागज़ सफ़ेद हो जाता है, अक्षर साफ़ पढ़े जाते हैं और फ़ाइल छोटी होती है।',
    'scan.task.pdf': '300 KB से छोटी PDF बनाएँ और अपलोड करें',
    'scan.tip.pdf': '"PDF बनाएँ" दबाएँ, साइज़ देखें, फिर अभ्यास पेज पर अपलोड करें।',
    'scan.tool': 'स्कैन से PDF',
    'scan.tool.note': 'बिना इंटरनेट चलता है। पेज इसी कंप्यूटर पर रहते हैं।',
    'scan.pages': 'पेज', 'scan.page': 'पेज {n}', 'scan.add': 'किसी पेज की फ़ोटो जोड़ें', 'scan.sample': 'अभ्यास वाला पेज जोड़ें',
    'scan.left': 'बाएँ घुमाएँ', 'scan.right': 'दाएँ घुमाएँ', 'scan.clean': 'स्कैन जैसा बनाएँ', 'scan.crop': 'किनारे काटें',
    'scan.removepage': 'यह पेज हटाएँ',
    'scan.make': 'PDF बनाएँ', 'scan.making': 'PDF बन रही है…',
    'scan.made': 'PDF तैयार: {pages} पेज, {size}', 'scan.made1': 'PDF तैयार: 1 पेज, {size}',
    'scan.open': 'PDF खोलें', 'scan.upload': 'अभ्यास पेज पर अपलोड करें', 'scan.save': 'मेरे दस्तावेज़ में सहेजें',
    'scan.saved': 'मेरे दस्तावेज़ में {name} नाम से सहेजा', 'scan.downloaded': '{name} डाउनलोड हुई',
    'scan.brand': 'अभ्यास छात्रवृत्ति (अभ्यास पोर्टल)',
    'scan.portal.h': 'चरण 4 में से 4: अपनी पिछली मार्कशीट अपलोड करें',
    'scan.portal.rule': 'एक PDF फ़ाइल, 300 KB से कम। पेज सीधा और साफ़ पढ़ने लायक हो।',
    'scan.portal.none': 'अभी कोई फ़ाइल अपलोड नहीं हुई।',
    'scan.portal.ok': 'अपलोड हो गई: Marksheet.pdf, {size}। आपका आवेदन पूरा हुआ।',
    'scan.portal.e.size': 'नहीं मानी गई। PDF 300 KB से छोटी होनी चाहिए। आपकी {size} है।',
    'scan.portal.e.side': 'नहीं मानी गई। मार्कशीट तिरछी है। उसे सीधा करें और PDF फिर बनाएँ।',
    'scan.portal.e.none': 'पहले PDF बनाएँ।',
    'scan.q1': 'आपकी PDF 2 MB की है और सीमा 300 KB है। सबसे ज़्यादा क्या मदद करेगा?',
    'scan.q1.a': '"स्कैन जैसा बनाएँ" चालू करके PDF फिर बनाएँ', 'scan.q1.b': 'और पेज जोड़ें', 'scan.q1.c': 'फ़ाइल का नाम बदलें',
    'scan.q1.why': 'ग्रे और साफ़ पेज, मेज़ पर रखे कागज़ की रंगीन फ़ोटो से बहुत कम जगह लेता है।',
    'scan.q2': 'प्रमाणपत्र के तीन पेज भेजने हैं। सबसे अच्छा क्या है?',
    'scan.q2.a': 'तीन अलग फ़ोटो', 'scan.q2.b': 'तीनों पेज क्रम से एक PDF में', 'scan.q2.c': 'सिर्फ़ पहला पेज',
    'scan.q2.why': 'ज़्यादातर फ़ॉर्म एक PDF फ़ाइल माँगते हैं। पेज क्रम से जोड़ें, फिर PDF बनाएँ।',
    'scan.q3': 'स्कैन अपलोड करने से पहले क्या जाँचें?',
    'scan.q3.a': 'सीधा हो, पढ़ने लायक हो, और सीमा से छोटा हो', 'scan.q3.b': 'रंगीन हो', 'scan.q3.c': 'कुछ नहीं',
    'scan.q3.why': 'तिरछा या धुंधला पेज होने पर आवेदन रद्द हो सकता है।',
  },
};

function render(stage, api) {
  const pages = []; // { src, rot, clean, crop, upright?: number (rotation that makes it upright) }
  let sel = 0, pdf = null, pdfUpright = true, busy = false;

  const strip = h('div', { class: 'ls-pages', role: 'list' });
  const view = h('canvas', { class: 'ls-scan-view', 'data-test': 'scan-view' });
  const ctrls = h('div', { class: 'ls-scan-ctrls' });
  const out = h('p', { class: 'ls-readouts', 'data-test': 'pdf-info', role: 'status' });
  const openLink = h('a', { class: 'k-btn k-btn--quiet', hidden: true, 'data-test': 'pdf-open', download: 'Marksheet.pdf' }, ic('download'), tx('scan.open'));
  const makeBtn = h('button', { class: 'k-btn k-btn--primary', 'data-test': 'make-pdf', onclick: makePdf }, tx('scan.make'));
  const upBtn = h('button', { class: 'k-btn', 'data-test': 'upload-pdf', onclick: upload }, tx('scan.upload'));
  const saveBtn = h('button', { class: 'k-btn k-btn--quiet', 'data-test': 'save-pdf', onclick: saveDoc }, ic('folder'), tx('scan.save'));
  const fileIn = h('input', { type: 'file', accept: 'image/*', multiple: true, class: 'k-visually-hidden', id: 'scan-file', onchange: addOwn });

  const processed = p => {
    let c = rotate(p.src, p.rot);
    if (p.crop) c = trim(c, { top: p.crop, right: p.crop, bottom: p.crop, left: p.crop });
    if (p.clean) c = scanLook(c);
    return c;
  };

  function checkTasks() {
    const sample = pages.find(p => p.upright != null);
    if (sample && ((sample.rot % 4) + 4) % 4 === sample.upright) api.complete('upright');
    if (pages.some(p => p.clean)) api.complete('clean');
  }

  function draw() {
    strip.replaceChildren(...pages.map((p, i) => h('button', { class: 'ls-page-thumb', role: 'listitem', 'aria-pressed': String(i === sel),
      'aria-label': t('scan.page', { n: i + 1 }), onclick: () => { sel = i; draw(); } },
    h('span', {}, String(i + 1)))),
    h('button', { class: 'ls-page-add', 'data-test': 'add-sample', onclick: () => { addSample(); } }, ic('plus'), tx('scan.sample')),
    h('label', { class: 'ls-page-add', for: 'scan-file' }, ic('photo'), tx('scan.add')));
    const p = pages[sel];
    if (!p) { view.width = 1; view.height = 1; ctrls.replaceChildren(); return; }
    const c = fit(processed(p), 900, 900);
    view.width = c.width; view.height = c.height;
    view.getContext('2d').drawImage(c, 0, 0);
    view.dataset.rot = String(((p.rot % 4) + 4) % 4);
    ctrls.replaceChildren(...[
      h('button', { class: 'k-btn', 'data-test': 'rot-left', onclick: () => { p.rot -= 1; changed(); } }, ic('rotate', 'ls-flip'), tx('scan.left')),
      h('button', { class: 'k-btn', 'data-test': 'rot-right', onclick: () => { p.rot += 1; changed(); } }, ic('rotate'), tx('scan.right')),
      h('label', { class: 'k-check' }, h('input', { type: 'checkbox', checked: p.clean, 'data-test': 'clean',
        onchange: e => { p.clean = e.target.checked; changed(); } }), tx('scan.clean')),
      h('div', { class: 'k-field ls-slider' }, h('label', { class: 'k-field-label', for: 'crop' }, tx('scan.crop')),
        h('input', { type: 'range', class: 'k-range', id: 'crop', min: 0, max: 0.2, step: 0.005, value: p.crop,
          style: { '--k-fill': `${(p.crop / 0.2) * 100}%` },
          onchange: e => { p.crop = +e.target.value; changed(); },
          oninput: e => e.target.style.setProperty('--k-fill', `${(e.target.value / 0.2) * 100}%`) })),
      pages.length > 1 ? h('button', { class: 'k-btn k-btn--quiet', onclick: () => { pages.splice(sel, 1); sel = Math.max(0, sel - 1); changed(); } },
        ic('trash'), tx('scan.removepage')) : null].filter(Boolean));
  }

  function changed() {
    pdf = null;
    out.textContent = '';
    openLink.hidden = true;
    checkTasks();
    draw();
  }

  function addSample() {
    pages.push({ src: sampleScan(getLang()), rot: 0, clean: false, crop: 0, upright: 3 });
    sel = pages.length - 1;
    changed();
  }

  async function addOwn() {
    for (const f of fileIn.files || []) {
      const bmp = await loadBitmap(f);
      const c = document.createElement('canvas');
      c.width = bmp.width; c.height = bmp.height;
      c.getContext('2d').drawImage(bmp, 0, 0);
      pages.push({ src: c, rot: 0, clean: false, crop: 0 });
    }
    fileIn.value = '';
    sel = pages.length - 1;
    changed();
  }

  async function makePdf() {
    if (busy || !pages.length) return;
    busy = true;
    makeBtn.disabled = true;
    makeBtn.textContent = t('scan.making');
    pdf = await canvasesToPdf(pages.map(processed), PDF_MAX - 2000, { title: 'Marksheet' });
    pdfUpright = pages.every(p => p.upright == null || ((p.rot % 4) + 4) % 4 === p.upright);
    out.textContent = pages.length === 1 ? t('scan.made1', { size: kb(pdf.size) }) : t('scan.made', { pages: pages.length, size: kb(pdf.size) });
    out.dataset.bytes = String(pdf.size);
    out.dataset.pages = String(pages.length);
    openLink.href = blobURL(pdf);
    openLink.hidden = false;
    makeBtn.disabled = false;
    makeBtn.textContent = t('scan.make');
    busy = false;
  }

  const status = h('p', { class: 'ls-slot-status', 'data-test': 'pdf-status' }, tx('scan.portal.none'));
  function upload() {
    let err = null;
    if (!pdf) err = t('scan.portal.e.none');
    else if (pdf.size > PDF_MAX) err = t('scan.portal.e.size', { size: kb(pdf.size) });
    else if (!pdfUpright) err = t('scan.portal.e.side');
    status.className = `ls-slot-status ${err ? 'is-bad' : 'is-ok'}`;
    status.dataset.accepted = err ? '0' : '1';
    status.textContent = err || t('scan.portal.ok', { size: kb(pdf.size) });
    if (!err) api.complete('pdf');
  }

  async function saveDoc() {
    if (!pdf) await makePdf();
    const name = 'Marksheet_Class10_2026.pdf';
    try {
      const m = await docs.save('marksheets', name, pdf, { replace: true });
      note({ title: t(m === 'download' ? 'scan.downloaded' : 'scan.saved', { name }), iconName: 'check' });
    } catch (e) {
      note({ kind: 'error', title: t(`docs.e.${e.code || 'failed'}`) });
    }
  }

  const tool = h('section', { class: 'k-card ls-tool', 'aria-labelledby': 'scan-h' },
    h('div', { class: 'ls-tool-head' }, ic('pdf'), tx('scan.tool', 'h2', { class: 'k-h2', id: 'scan-h' })),
    tx('scan.tool.note', 'p', { class: 'ls-tool-note' }),
    tx('scan.pages', 'p', { class: 'k-field-label' }), strip, fileIn,
    h('div', { class: 'ls-scan-main' }, h('div', { class: 'ls-scan-frame' }, view), ctrls),
    h('div', { class: 'ls-tool-actions' }, makeBtn, openLink, upBtn, saveBtn), out);

  const portal = practiceFrame('scan.brand', h('div', {},
    tx('scan.portal.h', 'h2', { class: 'ls-site-h' }),
    tx('scan.portal.rule', 'p', { class: 'ls-site-p' }),
    h('div', { class: 'ls-slot' }, h('div', { class: 'ls-slot-thumb ls-slot-pdf' }, ic('pdf')), status)),
  { tone: 'plum', address: 'abhyas-scholarship.example/upload' });

  stage.replaceChildren(h('div', { class: 'ls-two' }, tool, portal));
  addSample();
}

export default {
  id: 'scan', icon: 'pdf', minutes: 8, tone: 'teal', strings,
  tasks: ['upright', 'clean', 'pdf'],
  quiz: [
    { q: 'scan.q1', options: ['scan.q1.a', 'scan.q1.b', 'scan.q1.c'], answer: 0, why: 'scan.q1.why' },
    { q: 'scan.q2', options: ['scan.q2.a', 'scan.q2.b', 'scan.q2.c'], answer: 1, why: 'scan.q2.why' },
    { q: 'scan.q3', options: ['scan.q3.a', 'scan.q3.b', 'scan.q3.c'], answer: 0, why: 'scan.q3.why' },
  ],
  render,
};
