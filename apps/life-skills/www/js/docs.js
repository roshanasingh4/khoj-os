// My Documents: keep scans of marksheets and certificates, named well and small enough to upload.
// It never asks for an Aadhaar or other ID number, refuses names that look like one, and says why.
import { addStrings, t, confirm, dialog, formatDate, getLang } from '/shared/khoj-os.js';
import { h, tx, ic, kb, blobURL, looksLikeID, note, noteWithAction } from './ui.js';
import * as docs from './docsapi.js';
import { loadBitmap, canvas, fit, fitJpeg, toBlob, scanLook, rotate, sampleScan } from './imagetools.js';
import { canvasesToPdf } from './pdf.js';

const TYPES = [
  ['marksheet10', 'marksheets', 'Marksheet_Class10'], ['marksheet12', 'marksheets', 'Marksheet_Class12'],
  ['marksheet', 'marksheets', 'Marksheet'], ['income', 'certificates', 'Income_Certificate'],
  ['caste', 'certificates', 'Caste_Certificate'], ['domicile', 'certificates', 'Domicile_Certificate'],
  ['birth', 'certificates', 'Birth_Certificate'], ['transfer', 'certificates', 'Transfer_Certificate'],
  ['character', 'certificates', 'Character_Certificate'], ['photo', 'photos', 'Photo'], ['sign', 'photos', 'Signature'],
  ['other', 'other', 'Document'],
];
const SIZES = [['keep', 0], ['100', 100000], ['200', 200000], ['500', 500000], ['1000', 1000000]];

addStrings({
  en: {
    'docs.title': 'My Documents',
    'docs.lede': 'Keep scans of your certificates and marksheets here. Name them clearly and make them small enough to upload.',
    'docs.warn.h': 'Never type an Aadhaar number or any ID number here',
    'docs.warn.body': 'This folder never needs ID numbers, and refuses names that look like one. Do not keep scans of Aadhaar, PAN or bank cards here: anyone using this computer could see and copy the numbers on them.',
    'docs.where.server': 'Saved on this computer, in your home folder: Documents › My Documents.',
    'docs.where.mywork': 'Saved on this computer, in My work › My Documents. It is kept when the computer restarts.',
    'docs.where.temporary': 'Saved on this computer only until it restarts: this lab computer clears your home folder every time. Copy what you need before you leave.',
    'docs.where.folder': 'Saved in the folder you chose: {name}.',
    'docs.where.picker': 'Choose a folder on this computer to keep your documents in.',
    'docs.where.download': 'Each document you save is downloaded to this computer.',
    'docs.choosefolder': 'Choose a folder',
    'docs.used': '{used} used',
    'docs.add.h': 'Add a document',
    'docs.s1': 'Choose photos or a PDF', 'docs.s1.files': 'Choose files', 'docs.s1.sample': 'Use a practice marksheet',
    'docs.s1.none': 'Nothing chosen yet.', 'docs.s1.count': '{n} chosen: {names}',
    'docs.s2': 'What is it?', 'docs.type': 'Kind of document', 'docs.year': 'Year (optional)', 'docs.year.hint': 'Four digits, like 2026',
    'docs.name': 'File name', 'docs.name.hint': 'Letters, numbers, spaces, - and _ only. Never an ID number.',
    'docs.s3': 'Make it ready to upload', 'docs.size': 'Size limit of the form you will upload to',
    'docs.size.keep': 'No limit, keep good quality', 'docs.size.100': 'Under 100 KB', 'docs.size.200': 'Under 200 KB',
    'docs.size.500': 'Under 500 KB', 'docs.size.1000': 'Under 1 MB',
    'docs.makepdf': 'Put the photos into one PDF', 'docs.scanlook': 'Make photos look like a scan',
    'docs.pdfnote': 'A PDF is kept as it is.',
    'docs.save': 'Save to My Documents', 'docs.saving': 'Saving…',
    'docs.saved': 'Saved {name}, {size}', 'docs.downloaded': 'Downloaded {name}, {size}',
    'docs.overlimit': 'Saved, but it is still {size}. Try "Make photos look like a scan" or fewer pages.',
    'docs.list.h': 'Your documents', 'docs.all': 'All', 'docs.empty': 'No documents yet. Add your first one above.',
    'docs.empty.folder': 'Nothing in this folder yet.',
    'docs.f.marksheets': 'Marksheets', 'docs.f.certificates': 'Certificates', 'docs.f.photos': 'Photos and signatures', 'docs.f.other': 'Other',
    'docs.open': 'Open', 'docs.rename': 'Rename', 'docs.delete': 'Delete', 'docs.close': 'Close',
    'docs.delete.q': 'Delete {name}?', 'docs.delete.body': 'It will be removed from My Documents. For a few seconds after, you can press "Undo" to bring it back.',
    'docs.deleted': 'Deleted {name}.', 'docs.undo': 'Undo', 'docs.restored': 'Brought back {name}',
    'docs.rename.h': 'Rename {name}', 'docs.rename.new': 'New name', 'docs.renamed': 'Renamed to {name}',
    'docs.back': 'Life skills',
    'docs.t.marksheet10': 'Class 10 marksheet', 'docs.t.marksheet12': 'Class 12 marksheet', 'docs.t.marksheet': 'Other marksheet',
    'docs.t.income': 'Income certificate', 'docs.t.caste': 'Caste certificate', 'docs.t.domicile': 'Domicile certificate',
    'docs.t.birth': 'Birth certificate', 'docs.t.transfer': 'Transfer certificate (TC)', 'docs.t.character': 'Character certificate',
    'docs.t.photo': 'Passport-size photo', 'docs.t.sign': 'Signature', 'docs.t.other': 'Something else',
    'docs.e.bad_name': 'Use only letters, numbers, spaces, - and _, ending in .jpg, .png or .pdf.',
    'docs.e.id_number': 'That name looks like an ID number. Never put Aadhaar, PAN, account or phone numbers in file names.',
    'docs.e.bad_type': 'Only photos (JPG, PNG) and PDFs can be kept here.',
    'docs.e.too_large': 'That file is too big (more than 10 MB). Choose a size limit to make it smaller.',
    'docs.e.exists': 'A document with this name is already in that folder. Choose another name.',
    'docs.e.not_found': 'That document is not there any more.',
    'docs.e.quota': 'My Documents is full. Delete documents you no longer need.',
    'docs.e.cross_origin': 'Saving is only allowed from this app.',
    'docs.e.unavailable': 'My Documents is not available just now. Try again in a minute.',
    'docs.e.failed': 'That did not work. Try again.',
    'docs.e.nofiles': 'Choose a photo or PDF first.',
    'docs.e.onepdf': 'Choose one PDF on its own, or only photos.',
    'docs.e.year': 'Type the year as four digits, like 2026.',
  },
  hi: {
    'docs.title': 'मेरे दस्तावेज़',
    'docs.lede': 'अपने प्रमाणपत्रों और मार्कशीट की स्कैन यहाँ रखो। उनका साफ़ नाम रखो और अपलोड लायक छोटा बनाओ।',
    'docs.warn.h': 'यहाँ कभी आधार नंबर या कोई पहचान संख्या मत लिखना',
    'docs.warn.body': 'इस फ़ोल्डर को पहचान संख्या की कभी ज़रूरत नहीं, और यह ऐसे दिखने वाले नाम नहीं लेता। आधार, पैन या बैंक कार्ड की स्कैन यहाँ मत रखो: इस कंप्यूटर को इस्तेमाल करने वाला कोई भी उन पर लिखे नंबर देख और कॉपी कर सकता है।',
    'docs.where.server': 'इसी कंप्यूटर पर, तुम्हारे होम फ़ोल्डर में सहेजा जाता है: Documents › My Documents',
    'docs.where.mywork': 'इसी कंप्यूटर पर, My work › My Documents में सहेजा जाता है। कंप्यूटर दोबारा चालू होने पर भी यह बना रहता है।',
    'docs.where.temporary': 'यह सिर्फ़ कंप्यूटर के दोबारा चालू होने तक सहेजा रहता है: यह लैब कंप्यूटर हर बार तुम्हारा होम फ़ोल्डर साफ़ कर देता है। जाने से पहले जो चाहिए, उसकी कॉपी ले लो।',
    'docs.where.folder': 'तुम्हारे चुने फ़ोल्डर में सहेजा जाता है: {name}',
    'docs.where.picker': 'दस्तावेज़ रखने के लिए इस कंप्यूटर पर कोई फ़ोल्डर चुनो।',
    'docs.where.download': 'तुम जो भी दस्तावेज़ सहेजते हो, वह इस कंप्यूटर पर डाउनलोड होता है।',
    'docs.choosefolder': 'फ़ोल्डर चुनो',
    'docs.used': '{used} इस्तेमाल हुआ',
    'docs.add.h': 'दस्तावेज़ जोड़ो',
    'docs.s1': 'फ़ोटो या PDF चुनो', 'docs.s1.files': 'फ़ाइलें चुनो', 'docs.s1.sample': 'अभ्यास मार्कशीट लो',
    'docs.s1.none': 'अभी कुछ नहीं चुना।', 'docs.s1.count': '{n} चुनी गईं: {names}',
    'docs.s2': 'यह क्या है?', 'docs.type': 'दस्तावेज़ का प्रकार', 'docs.year': 'साल (ज़रूरी नहीं)', 'docs.year.hint': 'चार अंक, जैसे 2026',
    'docs.name': 'फ़ाइल का नाम', 'docs.name.hint': 'सिर्फ़ अक्षर, अंक, स्पेस, - और _। पहचान संख्या कभी नहीं।',
    'docs.s3': 'अपलोड के लिए तैयार करो', 'docs.size': 'जिस फ़ॉर्म पर अपलोड करना है, उसकी साइज़ सीमा',
    'docs.size.keep': 'कोई सीमा नहीं, अच्छी क्वालिटी रखो', 'docs.size.100': '100 KB से कम', 'docs.size.200': '200 KB से कम',
    'docs.size.500': '500 KB से कम', 'docs.size.1000': '1 MB से कम',
    'docs.makepdf': 'सभी फ़ोटो को एक PDF में रखो', 'docs.scanlook': 'फ़ोटो को स्कैन जैसा बनाओ',
    'docs.pdfnote': 'PDF जैसी है वैसी रखी जाती है।',
    'docs.save': 'मेरे दस्तावेज़ में सहेजो', 'docs.saving': 'सहेज रहे हैं…',
    'docs.saved': '{name} सहेजा, {size}', 'docs.downloaded': '{name} डाउनलोड हुई, {size}',
    'docs.overlimit': 'सहेज लिया, पर यह अब भी {size} है। "फ़ोटो को स्कैन जैसा बनाओ" आज़माओ या कम पेज लो।',
    'docs.list.h': 'तुम्हारे दस्तावेज़', 'docs.all': 'सभी', 'docs.empty': 'अभी कोई दस्तावेज़ नहीं। ऊपर से पहला जोड़ो।',
    'docs.empty.folder': 'इस फ़ोल्डर में अभी कुछ नहीं।',
    'docs.f.marksheets': 'मार्कशीट', 'docs.f.certificates': 'प्रमाणपत्र', 'docs.f.photos': 'फ़ोटो और हस्ताक्षर', 'docs.f.other': 'अन्य',
    'docs.open': 'खोलो', 'docs.rename': 'नाम बदलो', 'docs.delete': 'हटाओ', 'docs.close': 'बंद करो',
    'docs.delete.q': '{name} हटाना है?', 'docs.delete.body': 'यह मेरे दस्तावेज़ से हट जाएगी। उसके बाद कुछ सेकंड तक "वापस लाओ" दबाकर तुम इसे वापस ला सकते हो।',
    'docs.deleted': '{name} हटाई गई।', 'docs.undo': 'वापस लाओ', 'docs.restored': '{name} वापस आ गई',
    'docs.rename.h': '{name} का नाम बदलो', 'docs.rename.new': 'नया नाम', 'docs.renamed': 'नया नाम: {name}',
    'docs.back': 'जीवन कौशल',
    'docs.t.marksheet10': 'कक्षा 10 की मार्कशीट', 'docs.t.marksheet12': 'कक्षा 12 की मार्कशीट', 'docs.t.marksheet': 'कोई और मार्कशीट',
    'docs.t.income': 'आय प्रमाणपत्र', 'docs.t.caste': 'जाति प्रमाणपत्र', 'docs.t.domicile': 'निवास प्रमाणपत्र',
    'docs.t.birth': 'जन्म प्रमाणपत्र', 'docs.t.transfer': 'स्थानांतरण प्रमाणपत्र (TC)', 'docs.t.character': 'चरित्र प्रमाणपत्र',
    'docs.t.photo': 'पासपोर्ट साइज़ फ़ोटो', 'docs.t.sign': 'हस्ताक्षर', 'docs.t.other': 'कुछ और',
    'docs.e.bad_name': 'सिर्फ़ अक्षर, अंक, स्पेस, - और _ लिखो, और नाम .jpg, .png या .pdf पर ख़त्म हो।',
    'docs.e.id_number': 'यह नाम पहचान संख्या जैसा दिखता है। फ़ाइल के नाम में आधार, पैन, खाता या फ़ोन नंबर कभी मत लिखना।',
    'docs.e.bad_type': 'यहाँ सिर्फ़ फ़ोटो (JPG, PNG) और PDF रखी जा सकती हैं।',
    'docs.e.too_large': 'फ़ाइल बहुत बड़ी है (10 MB से ज़्यादा)। छोटा करने के लिए साइज़ सीमा चुनो।',
    'docs.e.exists': 'उस फ़ोल्डर में इस नाम का दस्तावेज़ पहले से है। कोई और नाम चुनो।',
    'docs.e.not_found': 'वह दस्तावेज़ अब वहाँ नहीं है।',
    'docs.e.quota': 'मेरे दस्तावेज़ भर गया है। जिनकी ज़रूरत नहीं, उन्हें हटाओ।',
    'docs.e.cross_origin': 'सिर्फ़ इसी ऐप से सहेजा जा सकता है।',
    'docs.e.unavailable': 'मेरे दस्तावेज़ अभी उपलब्ध नहीं है। एक मिनट बाद फिर कोशिश करो।',
    'docs.e.failed': 'यह नहीं हो पाया। फिर कोशिश करो।',
    'docs.e.nofiles': 'पहले कोई फ़ोटो या PDF चुनो।',
    'docs.e.onepdf': 'या तो अकेली एक PDF चुनो, या सिर्फ़ फ़ोटो।',
    'docs.e.year': 'साल चार अंकों में लिखो, जैसे 2026।',
  },
});

const errText = e => {
  const key = `docs.e.${e?.code || 'failed'}`;
  const s = t(key);
  return s === key ? t('docs.e.failed') : s;
};

export function renderDocs(view) {
  let chosen = []; // [{ name, blob }]
  let filter = 'all';
  let nameTouched = false;
  const urls = [];

  const where = h('p', { class: 'ls-docs-where', 'data-test': 'docs-where' });
  const used = h('span', { class: 'ls-docs-used' });
  const folderBtn = h('button', { class: 'k-btn', hidden: true, onclick: async () => {
    try { await docs.chooseFolder(); await refresh(); } catch { /* cancelled */ }
  } }, ic('folder'), tx('docs.choosefolder'));

  // Step 1
  const fileIn = h('input', { type: 'file', id: 'doc-files', multiple: true, accept: 'image/jpeg,image/png,application/pdf', class: 'k-visually-hidden',
    'data-test': 'doc-files', onchange: () => { chosen = [...fileIn.files].map(f => ({ name: f.name, blob: f })); fileIn.value = ''; drawChosen(); } });
  const chosenEl = h('p', { class: 'ls-site-p', 'data-test': 'doc-chosen' });
  const drawChosen = () => {
    chosenEl.textContent = chosen.length ? t('docs.s1.count', { n: chosen.length, names: chosen.map(c => c.name).join(', ') }) : t('docs.s1.none');
    const pdfIn = chosen.some(c => c.blob.type === 'application/pdf');
    pdfNote.hidden = !pdfIn;
    imgOpts.hidden = pdfIn;
    if (chosen.filter(c => c.blob.type !== 'application/pdf').length > 1) makePdf.checked = true;
    suggest();
  };
  const sample = async () => {
    const c = rotate(sampleScan(getLang()), 3);
    chosen = [{ name: 'practice-marksheet.jpg', blob: await toBlob(c, 'image/jpeg', 0.9) }];
    type.value = 'marksheet10';
    year.value = '2026';
    nameTouched = false;
    drawChosen();
  };

  // Step 2
  const type = h('select', { class: 'k-input', id: 'doc-type', 'data-test': 'doc-type', onchange: () => { nameTouched = false; suggest(); } },
    TYPES.map(([id]) => h('option', { value: id, i18n: `docs.t.${id}` })));
  const year = h('input', { class: 'k-input', id: 'doc-year', inputmode: 'numeric', maxlength: '4', autocomplete: 'off', 'data-test': 'doc-year',
    oninput: () => { if (!nameTouched) suggest(); } });
  const name = h('input', { class: 'k-input', id: 'doc-name', autocomplete: 'off', spellcheck: 'false', 'data-test': 'doc-name',
    oninput: () => { nameTouched = true; checkNameNow(); } });
  const nameErr = h('p', { class: 'k-field-error', role: 'alert', hidden: true, 'data-test': 'doc-name-error' });
  const checkNameNow = () => {
    const code = docs.checkName(name.value.trim());
    const idLike = looksLikeID(name.value);
    nameErr.hidden = !code && !idLike;
    nameErr.textContent = idLike ? t('docs.e.id_number') : code ? t(`docs.e.${code}`) : '';
    return !code && !idLike;
  };
  const ext = () => {
    if (chosen.some(c => c.blob.type === 'application/pdf')) return 'pdf';
    const imgs = chosen.filter(c => c.blob.type !== 'application/pdf');
    return imgs.length > 1 || makePdf.checked ? 'pdf' : 'jpg';
  };
  function suggest() {
    if (nameTouched) return checkNameNow();
    const base = TYPES.find(x => x[0] === type.value)[2];
    const y = /^\d{4}$/.test(year.value.trim()) ? `_${year.value.trim()}` : '';
    name.value = `${base}${y}.${ext()}`;
    checkNameNow();
  }

  // Step 3
  const size = h('select', { class: 'k-input', id: 'doc-size', 'data-test': 'doc-size' }, SIZES.map(([id]) => h('option', { value: id, i18n: `docs.size.${id}` })));
  size.value = '200';
  const makePdf = h('input', { type: 'checkbox', 'data-test': 'doc-makepdf', checked: true, onchange: () => { if (!nameTouched) suggest(); else name.value = name.value.replace(/\.(jpe?g|pdf)$/i, `.${ext()}`); } });
  const scan = h('input', { type: 'checkbox', 'data-test': 'doc-scan', checked: true });
  const pdfNote = tx('docs.pdfnote', 'p', { class: 'ls-site-p', hidden: true });
  const imgOpts = h('div', { class: 'ls-docs-opts' },
    h('div', { class: 'k-field' }, h('label', { class: 'k-field-label', for: 'doc-size' }, tx('docs.size')), size),
    h('label', { class: 'k-check' }, makePdf, tx('docs.makepdf')),
    h('label', { class: 'k-check' }, scan, tx('docs.scanlook')));
  const saveErr = h('p', { class: 'k-field-error', role: 'alert', hidden: true, 'data-test': 'doc-save-error' });
  const saveBtn = h('button', { class: 'k-btn k-btn--primary', 'data-test': 'doc-save', onclick: save }, ic('folder'), tx('docs.save'));

  async function build() {
    const pdfs = chosen.filter(c => c.blob.type === 'application/pdf');
    if (pdfs.length) {
      if (chosen.length > 1) throw new docs.DocsError('onepdf');
      return { blob: pdfs[0].blob, limit: 0 };
    }
    const limit = SIZES.find(s => s[0] === size.value)[1];
    const canvases = [];
    for (const c of chosen) {
      const bmp = await loadBitmap(c.blob);
      let cv = canvas(bmp.width, bmp.height);
      cv.getContext('2d').drawImage(bmp, 0, 0);
      cv = fit(cv, 2400, 2400);
      if (scan.checked) cv = scanLook(cv);
      canvases.push(cv);
    }
    if (ext() === 'pdf') return { blob: await canvasesToPdf(canvases, limit || 4e6, { title: name.value.replace(/\.pdf$/i, '') }), limit };
    if (limit) return { blob: (await fitJpeg(canvases[0], limit - 500, { shrink: true })).blob, limit };
    return { blob: await toBlob(canvases[0], 'image/jpeg', 0.9), limit };
  }

  async function save() {
    saveErr.hidden = true;
    const fail = code => { saveErr.textContent = t(`docs.e.${code}`); saveErr.hidden = false; };
    if (!chosen.length) return fail('nofiles');
    if (year.value.trim() && !/^\d{4}$/.test(year.value.trim())) return fail('year');
    if (!checkNameNow()) return;
    saveBtn.disabled = true;
    saveBtn.lastChild.textContent = t('docs.saving');
    try {
      const { blob, limit } = await build();
      const folder = TYPES.find(x => x[0] === type.value)[1];
      const fname = name.value.trim();
      const mode = await docs.save(folder, fname, blob);
      const sz = kb(blob.size);
      if (limit && blob.size > limit) note({ kind: 'warn', title: t('docs.overlimit', { size: sz }) });
      else note({ title: t(mode === 'download' ? 'docs.downloaded' : 'docs.saved', { name: fname, size: sz }), iconName: 'check' });
      chosen = [];
      nameTouched = false;
      drawChosen();
      filter = 'all';
      await refresh();
    } catch (e) {
      saveErr.textContent = errText(e);
      saveErr.hidden = false;
    } finally {
      saveBtn.disabled = false;
      saveBtn.lastChild.textContent = t('docs.save');
    }
  }

  // The list
  const filters = h('div', { class: 'k-seg', role: 'radiogroup', 'aria-labelledby': 'docs-list-h' });
  const listEl = h('ul', { class: 'ls-doclist', 'data-test': 'doc-list' });
  let all = [];

  async function refresh() {
    const mode = await docs.detect();
    folderBtn.hidden = mode !== 'picker';
    let res = { files: [], used: 0 };
    try { res = await docs.list(); } catch (e) { note({ kind: 'error', title: errText(e) }); }
    // In lab mode the server keeps documents in My work (kept), or says the home is cleared on restart.
    const serverWhere = res.temporary ? 'docs.where.temporary' : res.location === 'My work/My Documents' ? 'docs.where.mywork' : 'docs.where.server';
    where.textContent = mode === 'server' ? t(serverWhere) : mode === 'folder' ? t('docs.where.folder', { name: res.location || '' })
      : mode === 'picker' ? t('docs.where.picker') : t('docs.where.download');
    used.textContent = mode === 'server' || mode === 'folder' ? t('docs.used', { used: kb(res.used || 0) }) : '';
    all = res.files || [];
    drawList();
  }

  function drawList() {
    filters.replaceChildren(...['all', ...docs.FOLDERS].map(f => h('button', { role: 'radio', 'aria-checked': String(filter === f), 'data-test': `filter-${f}`,
      onclick: () => { filter = f; drawList(); } }, tx(f === 'all' ? 'docs.all' : `docs.f.${f}`),
    h('span', { class: 'ls-mail-n' }, String(f === 'all' ? all.length : all.filter(x => x.folder === f).length)))));
    const items = all.filter(x => filter === 'all' || x.folder === filter);
    urls.splice(0).forEach(u => URL.revokeObjectURL(u));
    if (!items.length) {
      listEl.replaceChildren(h('li', { class: 'ls-doclist-empty' }, tx(all.length ? 'docs.empty.folder' : 'docs.empty')));
      return;
    }
    listEl.replaceChildren(...items.map(f => {
      const thumb = h('span', { class: 'ls-doc-thumb' }, ic(f.type === 'application/pdf' ? 'pdf' : 'photo'));
      if (f.type !== 'application/pdf') {
        docs.read(f.folder, f.name).then(b => {
          const u = URL.createObjectURL(b); urls.push(u);
          thumb.replaceChildren(h('img', { src: u, alt: '' }));
        }).catch(() => {});
      }
      return h('li', { class: 'ls-doc', 'data-test': 'doc-item', 'data-name': f.name, 'data-folder': f.folder, 'data-size': String(f.size) },
        thumb,
        h('span', { class: 'ls-doc-text' },
          h('span', { class: 'ls-doc-name k-selectable' }, f.name),
          h('span', { class: 'ls-doc-meta' }, tx(`docs.f.${f.folder}`), h('span', {}, kb(f.size)),
            h('span', {}, formatDate(new Date(f.modified), { day: 'numeric', month: 'short', year: 'numeric' })))),
        h('span', { class: 'ls-doc-actions' },
          h('button', { class: 'k-btn k-btn--quiet', onclick: () => openDoc(f) }, ic('eye'), tx('docs.open')),
          h('button', { class: 'k-btn k-btn--quiet', onclick: () => renameDoc(f) }, ic('pencil'), tx('docs.rename')),
          h('button', { class: 'k-btn k-btn--quiet ls-danger', 'data-test': 'doc-delete', onclick: () => deleteDoc(f) }, ic('trash'), tx('docs.delete'))));
    }));
  }

  async function openDoc(f) {
    let b;
    try { b = await docs.read(f.folder, f.name); } catch (e) { note({ kind: 'error', title: errText(e) }); return; }
    const u = blobURL(b);
    const d = h('dialog', { class: 'k-dialog ls-viewer', 'aria-label': f.name },
      h('div', { class: 'ls-viewer-head' }, h('p', { class: 'k-dialog-title' }, f.name),
        h('button', { class: 'k-btn k-btn--icon k-btn--quiet', 'aria-label': t('docs.close'), onclick: () => d.close() }, ic('close'))),
      f.type === 'application/pdf'
        ? h('object', { data: u, type: 'application/pdf', class: 'ls-viewer-pdf' }, f.name)
        : h('img', { src: u, alt: f.name, class: 'ls-viewer-img' }));
    d.addEventListener('close', () => d.remove());
    document.body.append(d);
    d.showModal();
  }

  async function renameDoc(f) {
    const { action, values } = await dialog({ title: t('docs.rename.h', { name: f.name }), iconName: 'info',
      fields: [{ id: 'name', label: t('docs.rename.new'), hint: t('docs.name.hint') }],
      actions: [{ id: 'cancel', label: t('cancel') }, { id: 'ok', label: t('docs.rename'), kind: 'primary' }] });
    if (action !== 'ok') return;
    let to = (values.name || '').trim();
    if (to && !/\.(jpe?g|png|pdf)$/i.test(to)) to += f.name.slice(f.name.lastIndexOf('.'));
    try {
      await docs.rename(f.folder, f.name, f.folder, to);
      note({ title: t('docs.renamed', { name: to }), iconName: 'check' });
      await refresh();
    } catch (e) { note({ kind: 'error', title: errText(e) }); }
  }

  async function deleteDoc(f) {
    const ok = await confirm({ title: t('docs.delete.q', { name: f.name }), body: t('docs.delete.body'), ok: t('docs.delete'), danger: true, iconName: 'alert' });
    if (!ok) return;
    try {
      await docs.remove(f.folder, f.name);
      noteWithAction({ title: t('docs.deleted', { name: f.name }), iconName: 'check', timeout: 10000,
        actionLabel: t('docs.undo'), actionTest: 'doc-undo', onAction: () => undoDelete(f) });
      await refresh();
    } catch (e) { note({ kind: 'error', title: errText(e) }); }
  }

  async function undoDelete(f) {
    try {
      await docs.restore(f.folder, f.name);
      note({ title: t('docs.restored', { name: f.name }), iconName: 'check' });
      await refresh();
    } catch (e) { note({ kind: 'error', title: errText(e) }); }
  }

  const field = (id, key, el, hintKey, err) => h('div', { class: 'k-field' }, h('label', { class: 'k-field-label', for: id }, tx(key)), el,
    hintKey ? tx(hintKey, 'p', { class: 'k-field-hint' }) : null, err);

  view.replaceChildren(h('div', { class: 'k-page ls-docs-page' },
    h('header', { class: 'ls-mhead' },
      h('a', { class: 'k-btn k-btn--quiet ls-back', href: '#/' }, ic('chevron-left'), tx('docs.back')),
      h('div', { class: 'ls-mhead-title' }, h('span', { class: 'ls-mhead-icon' }, ic('folder')), tx('docs.title', 'h1', { class: 'k-h1' })),
      tx('docs.lede', 'p', { class: 'k-lede' })),
    h('div', { class: 'ls-idwarn', role: 'note', 'data-test': 'id-warning' }, ic('shield', 'ls-idwarn-icon'),
      h('div', {}, tx('docs.warn.h', 'p', { class: 'ls-idwarn-h' }), tx('docs.warn.body', 'p'))),
    h('div', { class: 'ls-docs-where-row' }, ic('folder'), where, used, folderBtn),
    h('div', { class: 'ls-docs-grid' },
      h('section', { class: 'k-card ls-docs-add', 'aria-labelledby': 'docs-add-h' },
        tx('docs.add.h', 'h2', { class: 'k-h2', id: 'docs-add-h' }),
        h('ol', { class: 'ls-steps' },
          h('li', {}, tx('docs.s1', 'h3', { class: 'ls-step-h' }),
            h('div', { class: 'ls-inline-row' },
              h('label', { class: 'k-btn', for: 'doc-files' }, ic('plus'), tx('docs.s1.files')), fileIn,
              h('button', { class: 'k-btn k-btn--quiet', 'data-test': 'doc-sample', onclick: sample }, tx('docs.s1.sample'))),
            chosenEl),
          h('li', {}, tx('docs.s2', 'h3', { class: 'ls-step-h' }),
            h('div', { class: 'ls-docs-two' }, field('doc-type', 'docs.type', type), field('doc-year', 'docs.year', year, 'docs.year.hint')),
            field('doc-name', 'docs.name', name, 'docs.name.hint', nameErr)),
          h('li', {}, tx('docs.s3', 'h3', { class: 'ls-step-h' }), imgOpts, pdfNote)),
        saveErr,
        h('div', { class: 'ls-tool-actions' }, saveBtn)),
      h('section', { class: 'ls-docs-list', 'aria-labelledby': 'docs-list-h' },
        tx('docs.list.h', 'h2', { class: 'k-h2', id: 'docs-list-h' }), filters, listEl))));
  drawChosen();
  refresh();
  return () => urls.splice(0).forEach(u => URL.revokeObjectURL(u));
}
