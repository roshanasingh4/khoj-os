// The school's learning report: a read-only view of the signed term reports the hub released
// (impact/METHOD.md). Everything here is a group total with noise added; no child appears.
// The page checks each report's signature itself when the browser can (Ed25519 in WebCrypto).

const API = '/api/impact/v1/reports';
const AREAS = ['overall', 'number', 'fractions', 'measure', 'algebra'];
const LEVELS = 9;

const T = {
  en: {
    title: 'Learning report',
    term: 'Term',
    csv: 'Download CSV',
    pdf: 'Save as PDF',
    loading: 'Loading the reports…',
    none: 'No term has been reported yet. The hub releases a term’s report two weeks after the term ends, once the school has opted in.',
    failed: 'The reports could not be loaded. Check that the school hub is running.',
    termName: (p) => `Term ${p.term}, ${p.year}`,
    dates: (p) => `${fmtDate(p.start)} to ${fmtDate(p.end)}`,
    sigOk: (id) => `Signed by this school’s hub (key ${id}). The signature was checked on this page.`,
    sigServer: (id) => `Signed by this school’s hub (key ${id}). The hub checked the signature; this browser cannot.`,
    sigBad: 'The signature does not match. This report was changed after the hub signed it. Do not use it.',
    test: 'Simulated school: synthetic students, made to test this report. Not real results.',
    levelsH: 'Where students are in maths',
    levelsP: (k) => `Each ladder is one class. Rungs are maths levels: level 3 means the student has the maths of Class 3. Bars on the left are the start of the year, on the right this term, for the same students. Classes with fewer than ${k} students who took both tests are left out.`,
    startYear: 'Start of the year',
    thisTerm: 'This term',
    onTrack: 'On track for their class',
    onTrackLine: (a, b) => `On track: about ${a}% at the start, ${b}% now`,
    classN: (g) => `Class ${g}`,
    students: (n) => `${n} students`,
    level: (l) => (l === 0 ? 'Below 1' : `${l}`),
    levelLong: (l) => (l === 0 ? 'below Class 1 level' : `Class ${l} level`),
    firstH: 'Starting levels from this term’s first tests',
    firstP: 'Students who took their first test this term. Their gains show from next term.',
    gainsH: 'How many levels students moved',
    gainsP: 'For students who took both tests, the change from their own first test, in each part of maths.',
    gainBins: ['Down 1 or more', 'Same', 'Up 1', 'Up 2 or more'],
    area: { overall: 'All maths', number: 'Numbers and operations', fractions: 'Fractions, decimals, percent', measure: 'Measurement and shapes', algebra: 'Algebra, integers and data' },
    gainUp: (x) => `about ${x}% moved up`,
    useH: 'How the computers were used',
    practiceWeek: 'Practice per student per week',
    minutes: (m) => `${m} min`,
    schoolPractice: 'Practice, whole school',
    hours: (h) => `${h} hours`,
    booksOpened: 'Books opened',
    bookHours: 'Reading in the NCERT books',
    labHours: 'Computers in use',
    labOn: 'Computers switched on',
    devices: (n) => `${n} computers took part`,
    labHidden: 'Books and computer use are shown when at least three computers and ten students took part.',
    apps: { books: 'Books', tutor: 'Tutor', reference: 'Wikipedia', coding: 'Coding', learning: 'Practice', office: 'Office', creative: 'Creative', web: 'Web', other: 'Other' },
    left: 'Left out to protect small groups',
    leftItem: (g, grp) => `Class ${g}: ${{ paired: 'levels and gains', new: 'first tests', usage: 'practice time' }[grp]}`,
    cavH: 'What this report can and cannot tell you',
    cav: [
      'It shows change, not cause. Students learn from teachers, books, tuition and home as well as from practice on the computer. A rise here does not prove the computer caused it. To know that, compare with schools that start later (see the method).',
      'Every number has noise added on purpose, so no single child can be picked out. A bar can be off by about ±{lm} students, a gain bar by about ±{gm}. Small differences between classes are not real differences.',
      'The tests are short adaptive placement tests on the computer. A student can move a level up or down between two tests by chance, and students get used to the test format.',
      'Only students who used practice and took both tests are counted. Students who stopped coming, or never used the computers, are not in the levels. This usually makes results look better than they are for the whole class.',
      'Students are counted by their practice profile. A student with profiles on two computers is counted twice.',
      'Parts of maths are inferred from one test that walks the skill map, so they are less exact than the overall level.',
    ],
    howH: 'How this report was made',
    howItems: (r) => [
      ['Groups', `Only classes with at least ${r.privacy.k} students are shown.`],
      ['Noise', `Differential privacy, two-sided geometric noise. Epsilon ${fmtNum(r.privacy.eps_period)} for this term (${fmtNum(r.privacy.eps_year_spent)} of ${fmtNum(r.privacy.eps_year_cap)} this year).`],
      ['Practice time', `Each student’s minutes count up to ${r.privacy.clip_week_minutes} a week.`],
      ['Made from', `${r.inputs.records} daily totals from ${r.inputs.devices} computers. No answers, names or questions leave a computer.`],
      ['Checks', r.inputs.rejected || r.inputs.chain_problems ? `${r.inputs.rejected} daily totals did not verify and were left out; ${r.inputs.chain_problems} gaps or breaks in computers’ records.` : 'Every daily total verified.'],
      ['Fingerprint', r.inputs.digest.slice(0, 16)],
    ],
    table: 'Show the numbers',
    small: (m) => `Small class: each bar can be off by about ±${m} students, so most differences here are noise.`,
    tooFew: 'too few to show',
    tLevel: 'Level',
    tMargin: 'Noise ±',
    tArea: 'Part of maths',
  },
  hi: {
    title: 'सीखने की रिपोर्ट',
    term: 'सत्र',
    csv: 'CSV डाउनलोड करें',
    pdf: 'PDF के रूप में सहेजें',
    loading: 'रिपोर्ट लोड हो रही हैं…',
    none: 'अभी तक किसी सत्र की रिपोर्ट नहीं बनी है। स्कूल के सहमति देने के बाद, हब हर सत्र खत्म होने के दो हफ़्ते बाद उसकी रिपोर्ट जारी करता है।',
    failed: 'रिपोर्ट लोड नहीं हो सकीं। देखें कि स्कूल का हब चल रहा है।',
    termName: (p) => `सत्र ${p.term}, ${p.year}`,
    dates: (p) => `${fmtDate(p.start)} से ${fmtDate(p.end)}`,
    sigOk: (id) => `इस स्कूल के हब ने हस्ताक्षर किए (कुंजी ${id})। हस्ताक्षर इसी पेज पर जाँचे गए।`,
    sigServer: (id) => `इस स्कूल के हब ने हस्ताक्षर किए (कुंजी ${id})। हब ने हस्ताक्षर जाँचे; यह ब्राउज़र नहीं जाँच सकता।`,
    sigBad: 'हस्ताक्षर मेल नहीं खाते। हब के हस्ताक्षर के बाद यह रिपोर्ट बदली गई है। इसका उपयोग न करें।',
    test: 'नकली स्कूल: इस रिपोर्ट को जाँचने के लिए बनाए गए काल्पनिक छात्र। असली परिणाम नहीं।',
    levelsH: 'गणित में छात्र कहाँ हैं',
    levelsP: (k) => `हर सीढ़ी एक कक्षा है। डंडे गणित के स्तर हैं: स्तर 3 का मतलब है कि छात्र को कक्षा 3 का गणित आता है। बाईं ओर की पट्टियाँ साल की शुरुआत हैं, दाईं ओर इस सत्र की, उन्हीं छात्रों की। जिन कक्षाओं में दोनों टेस्ट देने वाले ${k} से कम छात्र हैं, वे नहीं दिखाई गईं।`,
    startYear: 'साल की शुरुआत',
    thisTerm: 'यह सत्र',
    onTrack: 'अपनी कक्षा के स्तर पर',
    onTrackLine: (a, b) => `कक्षा के स्तर पर: शुरुआत में लगभग ${a}%, अब ${b}%`,
    classN: (g) => `कक्षा ${g}`,
    students: (n) => `${n} छात्र`,
    level: (l) => (l === 0 ? '1 से नीचे' : `${l}`),
    levelLong: (l) => (l === 0 ? 'कक्षा 1 के स्तर से नीचे' : `कक्षा ${l} का स्तर`),
    firstH: 'इस सत्र के पहले टेस्ट से शुरुआती स्तर',
    firstP: 'जिन छात्रों ने इस सत्र में अपना पहला टेस्ट दिया। उनकी प्रगति अगले सत्र से दिखेगी।',
    gainsH: 'छात्र कितने स्तर आगे बढ़े',
    gainsP: 'दोनों टेस्ट देने वाले छात्रों में, उनके अपने पहले टेस्ट से बदलाव, गणित के हर भाग में।',
    gainBins: ['1 या अधिक नीचे', 'वही', '1 ऊपर', '2 या अधिक ऊपर'],
    area: { overall: 'पूरा गणित', number: 'संख्याएँ और संक्रियाएँ', fractions: 'भिन्न, दशमलव, प्रतिशत', measure: 'माप और आकृतियाँ', algebra: 'बीजगणित, पूर्णांक और आँकड़े' },
    gainUp: (x) => `लगभग ${x}% ऊपर गए`,
    useH: 'कंप्यूटरों का उपयोग कैसे हुआ',
    practiceWeek: 'हर छात्र का हर हफ़्ते अभ्यास',
    minutes: (m) => `${m} मिनट`,
    schoolPractice: 'अभ्यास, पूरा स्कूल',
    hours: (h) => `${h} घंटे`,
    booksOpened: 'खोली गई किताबें',
    bookHours: 'NCERT किताबों में पढ़ाई',
    labHours: 'कंप्यूटर उपयोग में',
    labOn: 'कंप्यूटर चालू रहे',
    devices: (n) => `${n} कंप्यूटरों ने भाग लिया`,
    labHidden: 'किताबें और कंप्यूटर का उपयोग तभी दिखते हैं जब कम से कम तीन कंप्यूटर और दस छात्र भाग लें।',
    apps: { books: 'किताबें', tutor: 'ट्यूटर', reference: 'विकिपीडिया', coding: 'कोडिंग', learning: 'अभ्यास', office: 'ऑफ़िस', creative: 'रचनात्मक', web: 'वेब', other: 'अन्य' },
    left: 'छोटे समूहों की सुरक्षा के लिए छोड़ा गया',
    leftItem: (g, grp) => `कक्षा ${g}: ${{ paired: 'स्तर और प्रगति', new: 'पहले टेस्ट', usage: 'अभ्यास का समय' }[grp]}`,
    cavH: 'यह रिपोर्ट क्या बता सकती है और क्या नहीं',
    cav: [
      'यह बदलाव दिखाती है, कारण नहीं। छात्र शिक्षकों, किताबों, ट्यूशन और घर से भी सीखते हैं, केवल कंप्यूटर पर अभ्यास से नहीं। यहाँ सुधार यह साबित नहीं करता कि कंप्यूटर इसकी वजह है। यह जानने के लिए उन स्कूलों से तुलना करें जो बाद में शुरू करते हैं (तरीका देखें)।',
      'हर संख्या में जानबूझकर शोर जोड़ा गया है, ताकि किसी एक बच्चे की पहचान न हो सके। एक पट्टी लगभग ±{lm} छात्र और प्रगति की पट्टी लगभग ±{gm} छात्र गलत हो सकती है। कक्षाओं के बीच छोटे अंतर असली अंतर नहीं हैं।',
      'टेस्ट कंप्यूटर पर छोटे अनुकूली टेस्ट हैं। दो टेस्ट के बीच कोई छात्र संयोग से एक स्तर ऊपर या नीचे जा सकता है, और छात्र टेस्ट के ढंग के आदी भी हो जाते हैं।',
      'केवल वे छात्र गिने गए जिन्होंने अभ्यास किया और दोनों टेस्ट दिए। जो छात्र आना छोड़ गए या जिन्होंने कंप्यूटर इस्तेमाल नहीं किया, वे स्तरों में नहीं हैं। इससे परिणाम पूरी कक्षा की तुलना में अक्सर बेहतर दिखते हैं।',
      'छात्रों को उनकी अभ्यास प्रोफ़ाइल से गिना जाता है। दो कंप्यूटरों पर प्रोफ़ाइल वाला छात्र दो बार गिना जाता है।',
      'गणित के भाग एक ही टेस्ट से अनुमानित होते हैं, इसलिए वे कुल स्तर जितने सटीक नहीं हैं।',
    ],
    howH: 'यह रिपोर्ट कैसे बनी',
    howItems: (r) => [
      ['समूह', `केवल वे कक्षाएँ दिखाई गई हैं जिनमें कम से कम ${r.privacy.k} छात्र हैं।`],
      ['शोर', `डिफ़रेंशियल प्राइवेसी, दो-तरफ़ा ज्यामितीय शोर। इस सत्र के लिए एप्सिलॉन ${fmtNum(r.privacy.eps_period)} (इस साल ${fmtNum(r.privacy.eps_year_cap)} में से ${fmtNum(r.privacy.eps_year_spent)})।`],
      ['अभ्यास का समय', `हर छात्र के हफ़्ते में अधिकतम ${r.privacy.clip_week_minutes} मिनट गिने जाते हैं।`],
      ['किससे बनी', `${r.inputs.devices} कंप्यूटरों के ${r.inputs.records} दैनिक योग। कोई उत्तर, नाम या प्रश्न कंप्यूटर से बाहर नहीं जाता।`],
      ['जाँच', r.inputs.rejected || r.inputs.chain_problems ? `${r.inputs.rejected} दैनिक योग सत्यापित नहीं हुए और छोड़ दिए गए; कंप्यूटरों के रिकॉर्ड में ${r.inputs.chain_problems} कमियाँ या टूट।` : 'हर दैनिक योग सत्यापित हुआ।'],
      ['फ़िंगरप्रिंट', r.inputs.digest.slice(0, 16)],
    ],
    table: 'संख्याएँ दिखाएँ',
    small: (m) => `छोटी कक्षा: हर पट्टी लगभग ±${m} छात्र गलत हो सकती है, इसलिए यहाँ ज़्यादातर अंतर शोर हैं।`,
    tooFew: 'दिखाने के लिए बहुत कम',
    tLevel: 'स्तर',
    tMargin: 'शोर ±',
    tArea: 'गणित का भाग',
  },
};

let lang = localStorage.getItem('khoj.lang') === 'hi' ? 'hi' : 'en';
const t = () => T[lang];

function fmtDate(s) {
  const d = new Date(`${s}T00:00:00`);
  return d.toLocaleDateString(lang === 'hi' ? 'hi-IN' : 'en-IN', { day: 'numeric', month: 'long', year: 'numeric', numberingSystem: 'latn' });
}
function fmtNum(x) { return (Math.round(x * 100) / 100).toLocaleString('en-IN'); }
function fmtInt(x) { return Math.round(x).toLocaleString('en-IN'); }

const SVGNS = 'http://www.w3.org/2000/svg';
function el(tag, attrs = {}, ...kids) {
  const n = tag.startsWith('svg:') ? document.createElementNS(SVGNS, tag.slice(4)) : document.createElement(tag);
  for (const [k, v] of Object.entries(attrs)) {
    if (v === null || v === undefined || v === false) continue;
    if (k === 'text') n.textContent = v;
    else n.setAttribute(k, v);
  }
  for (const k of kids.flat()) if (k !== null && k !== undefined && k !== false) n.append(k);
  return n;
}

const sum = (a) => a.reduce((s, x) => s + x, 0);
const pct = (part, whole) => (whole > 0 ? Math.round((100 * part) / whole) : 0);

// ---------- signature ----------

const b64 = (s) => Uint8Array.from(atob(s), (c) => c.charCodeAt(0));

async function verify(text) {
  const cut = text.lastIndexOf(',"pubkey":"');
  if (!text.startsWith('{"body":') || cut < 0) return 'bad';
  const env = JSON.parse(text);
  const body = new TextEncoder().encode(text.slice(8, cut));
  const domain = new TextEncoder().encode('khoj-impact/report/v1\n');
  const msg = new Uint8Array(domain.length + body.length);
  msg.set(domain); msg.set(body, domain.length);
  try {
    const key = await crypto.subtle.importKey('raw', b64(env.pubkey), { name: 'Ed25519' }, false, ['verify']);
    return (await crypto.subtle.verify({ name: 'Ed25519' }, key, b64(env.sig), msg)) ? 'ok' : 'bad';
  } catch {
    return 'server';
  }
}

// ---------- charts ----------

// One class as a ladder: level rungs from 8 at the top to 0, the start of the year growing left from the centre,
// this term growing right. A teal rule marks "on track" (the class's own level and above).
function ladder(g, start, now, scale) {
  const tt = t();
  const W = 300, rung = 20, top = 8, mid = W / 2, half = mid - 26;
  const H = top + LEVELS * rung + 4;
  const svg = el('svg:svg', { viewBox: `0 0 ${W} ${H}`, class: 'ir-ladder', role: 'img',
    'aria-label': `${tt.classN(g.grade)}: ${tt.onTrackLine(...onTrack(g.grade, start, now))}` });
  const track = Math.max(0, g.grade - 1);
  for (let l = LEVELS - 1; l >= 0; l--) {
    const y = top + (LEVELS - 1 - l) * rung;
    const on = l >= track;
    svg.append(el('svg:text', { x: mid, y: y + rung / 2 + 4, class: `ir-rung${on ? ' ir-rung-on' : ''}`, 'text-anchor': 'middle', text: String(l) }));
    const bw = (v) => (scale > 0 ? (v / scale) * half : 0);
    const s = start[l], n = now[l];
    if (s > 0) {
      const w = Math.max(2, bw(s));
      svg.append(el('svg:rect', { x: mid - 16 - w, y: y + 3, width: w, height: rung - 6, rx: 3, class: 'ir-bar-start' },
        el('svg:title', { text: `${tt.startYear}, ${tt.levelLong(l)}: ${s}` })));
    }
    if (n > 0) {
      const w = Math.max(2, bw(n));
      svg.append(el('svg:rect', { x: mid + 16, y: y + 3, width: w, height: rung - 6, rx: 3, class: 'ir-bar-now' },
        el('svg:title', { text: `${tt.thisTerm}, ${tt.levelLong(l)}: ${n}` })));
    }
  }
  // The on-track rule sits just under the class's own rung.
  const ty = top + (LEVELS - track) * rung - 0.5;
  if (track > 0) svg.append(el('svg:line', { x1: 4, x2: W - 4, y1: ty, y2: ty, class: 'ir-track' }));
  return svg;
}

function onTrack(grade, start, now) {
  const track = Math.max(0, grade - 1);
  const above = (bins) => sum(bins.slice(track));
  return [pct(above(start), sum(start)), pct(above(now), sum(now))];
}

function gainBar(bins) {
  const total = sum(bins);
  const W = 100;
  const svg = el('svg:svg', { viewBox: `0 0 ${W} 10`, preserveAspectRatio: 'none', class: 'ir-gain', 'aria-hidden': 'true' });
  let x = 0;
  bins.forEach((v, i) => {
    const w = total > 0 ? (v / total) * W : 0;
    if (w <= 0) return;
    svg.append(el('svg:rect', { x, y: 0, width: Math.max(0, w - 0.6), height: 10, class: `ir-g${i}` },
      el('svg:title', { text: `${t().gainBins[i]}: ${v}` })));
    x += w;
  });
  return svg;
}

// A class whose size is small next to the noise gets a plain warning under its chart.
function smallNote(n, margin) {
  return n < 4 * margin ? el('p', { class: 'ir-small', text: t().small(margin) }) : null;
}

function numbersTable(head, rows) {
  return el('details', { class: 'ir-numbers' }, el('summary', { text: t().table }),
    el('table', {}, el('thead', {}, el('tr', {}, head.map((h) => el('th', { scope: 'col', text: h })))),
      el('tbody', {}, rows.map((r) => el('tr', {}, r.map((c, i) => el(i ? 'td' : 'th', i ? { text: c } : { scope: 'row', text: c })))))));
}

// ---------- the report ----------

function render(r, sig) {
  const tt = t();
  document.documentElement.lang = lang;
  document.title = `${tt.title}: ${r.school.name}`;
  const root = document.getElementById('report');
  root.replaceChildren();

  const where = [r.school.block, r.school.district].filter(Boolean).join(', ');
  root.append(el('header', { class: 'ir-head' },
    el('p', { class: 'ir-kicker', text: tt.title }),
    el('h1', { class: 'ir-school', text: r.school.name }),
    el('p', { class: 'ir-when' }, el('strong', { text: tt.termName(r.period) }), ` ${tt.dates(r.period)}`, where ? el('span', { class: 'ir-where', text: `. ${where}` }) : null),
    el('p', { class: `ir-sig ir-sig-${sig}`, text: sig === 'ok' ? tt.sigOk(r.signer) : sig === 'server' ? tt.sigServer(r.signer) : tt.sigBad }),
    r.test ? el('p', { class: 'ir-test', text: tt.test }) : null));
  if (sig === 'bad') return;

  // Levels: start of the year against now, per class.
  const paired = r.grades.filter((g) => g.paired);
  const fresh = r.grades.filter((g) => g.new);
  if (paired.length) {
    const scale = Math.max(1, ...paired.flatMap((g) => [...g.paired.baseline, ...g.paired.now]));
    root.append(el('section', { class: 'ir-sec', 'aria-labelledby': 'h-levels' },
      el('h2', { id: 'h-levels', text: tt.levelsH }),
      el('p', { class: 'ir-lede', text: tt.levelsP(r.privacy.k) }),
      el('div', { class: 'ir-key', 'aria-hidden': 'true' },
        el('span', { class: 'ir-key-start', text: tt.startYear }), el('span', { class: 'ir-key-now', text: tt.thisTerm }),
        el('span', { class: 'ir-key-track', text: tt.onTrack })),
      el('div', { class: 'ir-ladders' }, paired.map((g) => {
        const [a, b] = onTrack(g.grade, g.paired.baseline, g.paired.now);
        return el('figure', { class: 'ir-class' },
          el('figcaption', {}, el('span', { class: 'ir-class-name', text: tt.classN(g.grade) }), el('span', { class: 'ir-class-n', text: tt.students(g.paired.n) })),
          ladder(g, g.paired.baseline, g.paired.now, scale),
          el('p', { class: 'ir-class-line', text: tt.onTrackLine(a, b) }),
          smallNote(g.paired.n, g.paired.level_margin));
      })),
      numbersTable([tt.classN('').trim(), '', ...Array.from({ length: LEVELS }, (_, l) => tt.level(l)), tt.tMargin], paired.flatMap((g) => [
        [tt.classN(g.grade), tt.startYear, ...g.paired.baseline.map(String), String(g.paired.level_margin)],
        [tt.classN(g.grade), tt.thisTerm, ...g.paired.now.map(String), String(g.paired.level_margin)],
      ]))));
  }
  if (fresh.length) {
    const scale = Math.max(1, ...fresh.flatMap((g) => g.new.bins));
    root.append(el('section', { class: 'ir-sec', 'aria-labelledby': 'h-first' },
      el('h2', { id: 'h-first', text: tt.firstH }),
      el('p', { class: 'ir-lede', text: tt.firstP }),
      el('div', { class: 'ir-ladders' }, fresh.map((g) => el('figure', { class: 'ir-class' },
        el('figcaption', {}, el('span', { class: 'ir-class-name', text: tt.classN(g.grade) }), el('span', { class: 'ir-class-n', text: tt.students(g.new.n) })),
        ladder(g, new Array(LEVELS).fill(0), g.new.bins, scale),
        el('p', { class: 'ir-class-line', text: `${tt.onTrack}: ${onTrack(g.grade, g.new.bins, g.new.bins)[1]}%` }),
        smallNote(g.new.n, g.new.margin)))),
      numbersTable([tt.classN('').trim(), '', ...Array.from({ length: LEVELS }, (_, l) => tt.level(l)), tt.tMargin],
        fresh.map((g) => [tt.classN(g.grade), tt.thisTerm, ...g.new.bins.map(String), String(g.new.margin)]))));
  }

  // Gains per area.
  if (paired.length) {
    root.append(el('section', { class: 'ir-sec', 'aria-labelledby': 'h-gains' },
      el('h2', { id: 'h-gains', text: tt.gainsH }),
      el('p', { class: 'ir-lede', text: tt.gainsP }),
      el('ul', { class: 'ir-gkey', 'aria-hidden': 'true' }, tt.gainBins.map((b, i) => el('li', { class: `ir-gk${i}`, text: b }))),
      el('div', { class: 'ir-gains' }, paired.map((g) => el('div', { class: 'ir-gclass' },
        el('h3', { text: `${tt.classN(g.grade)}, ${tt.students(g.paired.n)}` }),
        el('dl', {}, AREAS.flatMap((a) => {
          const bins = g.paired.gains[a];
          const up = pct(bins[2] + bins[3], sum(bins));
          const label = sum(bins) > 0 ? tt.gainUp(up) : tt.tooFew;
          return [el('dt', { text: tt.area[a] }), el('dd', {}, gainBar(bins), el('span', { class: 'ir-gup', text: label }))];
        }))))),
      numbersTable([tt.classN('').trim(), tt.tArea, ...tt.gainBins, tt.tMargin],
        paired.flatMap((g) => AREAS.map((a) => [tt.classN(g.grade), tt.area[a], ...g.paired.gains[a].map(String), String(g.paired.gain_margin)])))));
  }

  // Use.
  const used = r.grades.filter((g) => g.usage);
  const u = r.usage;
  const use = el('section', { class: 'ir-sec', 'aria-labelledby': 'h-use' }, el('h2', { id: 'h-use', text: tt.useH }));
  if (used.length) {
    const per = (g) => g.usage.minutes / g.usage.profiles / g.usage.weeks;
    const max = Math.max(1, ...used.map((g) => (g.usage.minutes + g.usage.margin) / g.usage.profiles / g.usage.weeks));
    use.append(el('h3', { text: tt.practiceWeek }), el('div', { class: 'ir-use' }, used.map((g) => {
      const m = per(g), e = g.usage.margin / g.usage.profiles / g.usage.weeks;
      return el('div', { class: 'ir-use-row' },
        el('span', { class: 'ir-use-name', text: tt.classN(g.grade) }),
        el('span', { class: 'ir-use-track' },
          el('span', { class: 'ir-use-fill', style: `width:${(100 * m) / max}%` }),
          el('span', { class: 'ir-use-err', style: `left:${(100 * Math.max(0, m - e)) / max}%;width:${(100 * (Math.min(m, e) + e)) / max}%` })),
        el('span', { class: 'ir-use-val', text: tt.minutes(Math.round(m)) }));
    })));
  }
  const facts = [];
  if (u.profiles > 0) facts.push([tt.schoolPractice, tt.hours(fmtInt(u.practice_minutes / 60))]);
  if (u.released) {
    facts.push([tt.booksOpened, fmtInt(u.books_opened)], [tt.bookHours, tt.hours(fmtInt(u.book_minutes / 60))],
      [tt.labHours, tt.hours(fmtInt(u.lab_active_minutes / 60))], [tt.labOn, tt.hours(fmtInt(u.lab_on_minutes / 60))]);
  }
  if (facts.length) use.append(el('dl', { class: 'ir-facts' }, facts.map(([k, v]) => el('div', {}, el('dt', { text: k }), el('dd', { text: v })))));
  if (u.released) {
    const apps = Object.entries(u.apps).sort((a, b) => b[1] - a[1]);
    const total = Math.max(1, sum(apps.map((a) => a[1])));
    use.append(el('p', { class: 'ir-note', text: tt.devices(u.devices) }),
      el('ul', { class: 'ir-apps' }, apps.map(([k, v]) => el('li', {}, el('span', { text: tt.apps[k] ?? k }), el('span', { class: 'ir-apps-v', text: `${pct(v, total)}%` })))));
  } else {
    use.append(el('p', { class: 'ir-note', text: tt.labHidden }));
  }
  root.append(use);

  if (r.suppressed.length) {
    root.append(el('section', { class: 'ir-sec ir-left', 'aria-labelledby': 'h-left' },
      el('h2', { id: 'h-left', text: tt.left }),
      el('ul', {}, r.suppressed.map((s) => el('li', { text: tt.leftItem(s.grade, s.group) })))));
  }

  const lm = paired[0]?.paired.level_margin ?? fresh[0]?.new.margin ?? 0;
  const gm = paired[0]?.paired.gain_margin ?? 0;
  root.append(el('section', { class: 'ir-sec ir-caveats', 'aria-labelledby': 'h-cav' },
    el('h2', { id: 'h-cav', text: tt.cavH }),
    el('ol', {}, tt.cav.map((c) => el('li', { text: c.replace('{lm}', lm).replace('{gm}', gm) })))));

  root.append(el('section', { class: 'ir-sec ir-how', 'aria-labelledby': 'h-how' },
    el('h2', { id: 'h-how', text: tt.howH }),
    el('dl', {}, tt.howItems(r).flatMap(([k, v]) => [el('dt', { text: k }), el('dd', { text: v })]))));
}

// ---------- CSV ----------

// Columns: school, period, section, class, area, group_n, bin, value, margin95 (khoj-impact check-csv reads them).
function csv(r) {
  const rows = [['school', 'period', 'section', 'class', 'area', 'group_n', 'bin', 'value', 'margin95']];
  const add = (...c) => rows.push([r.school.code, r.period.id, ...c]);
  const gl = ['-1 or less', '0', '+1', '+2 or more'];
  for (const g of r.grades) {
    if (g.paired) {
      g.paired.baseline.forEach((v, l) => add('level_start_of_year', g.grade, 'overall', g.paired.n, l, v, g.paired.level_margin));
      g.paired.now.forEach((v, l) => add('level_this_term', g.grade, 'overall', g.paired.n, l, v, g.paired.level_margin));
      for (const a of AREAS) g.paired.gains[a].forEach((v, i) => add('gain', g.grade, a, g.paired.n, gl[i], v, g.paired.gain_margin));
    }
    if (g.new) g.new.bins.forEach((v, l) => add('level_first_test', g.grade, 'overall', g.new.n, l, v, g.new.margin));
    if (g.usage) add('practice_minutes', g.grade, '', g.usage.profiles, `${g.usage.weeks} weeks`, g.usage.minutes, g.usage.margin);
  }
  const u = r.usage;
  if (u.profiles > 0) {
    add('practice_minutes', 'all', '', u.profiles, 'term', u.practice_minutes, u.practice_margin);
    if (u.released) {
      add('books_opened', 'all', '', u.profiles, 'term', u.books_opened, 0);
      add('book_minutes', 'all', '', u.profiles, 'term', u.book_minutes, 0);
      add('lab_active_minutes', 'all', '', u.profiles, 'term', u.lab_active_minutes, 0);
      add('lab_on_minutes', 'all', '', u.profiles, 'term', u.lab_on_minutes, 0);
      for (const [k, v] of Object.entries(u.apps)) add('lab_app_minutes', 'all', k, u.profiles, 'term', v, 0);
    }
  }
  const q = (c) => (/[",\n]/.test(String(c)) ? `"${String(c).replace(/"/g, '""')}"` : String(c));
  return `\ufeff${rows.map((row) => row.map(q).join(',')).join('\r\n')}\r\n`;
}

// ---------- page ----------

let current = null;

function applyChrome() {
  const tt = t();
  document.documentElement.lang = lang;
  for (const n of document.querySelectorAll('[data-t]')) n.textContent = tt[n.dataset.t];
  const b = document.getElementById('lang');
  b.textContent = lang === 'hi' ? 'English' : 'हिन्दी';
  b.lang = lang === 'hi' ? 'en' : 'hi';
}

function message(text) {
  document.getElementById('report').replaceChildren(el('p', { class: 'ir-empty', text }));
}

async function show(id) {
  const res = await fetch(`${API}/${encodeURIComponent(id)}`);
  if (!res.ok) throw new Error(`HTTP ${res.status}`);
  const text = await res.text();
  const sig = await verify(text);
  current = { id, report: JSON.parse(text).body, sig };
  render(current.report, sig);
  document.getElementById('csv').disabled = sig === 'bad';
  document.getElementById('pdf').disabled = sig === 'bad';
}

async function start() {
  applyChrome();
  message(t().loading);
  let list;
  try {
    const res = await fetch(API);
    if (!res.ok) throw new Error(`HTTP ${res.status}`);
    list = await res.json();
  } catch {
    message(t().failed);
    return;
  }
  const sel = document.getElementById('term');
  const fill = () => sel.replaceChildren(...list.map((p) => el('option', { value: p.id, text: t().termName(p) })));
  fill();
  if (!list.length) {
    message(t().none);
    document.getElementById('csv').disabled = true;
    document.getElementById('pdf').disabled = true;
    document.getElementById('main').removeAttribute('aria-busy');
    return;
  }
  const want = new URLSearchParams(location.search).get('term');
  sel.value = list.some((p) => p.id === want) ? want : list[0].id;
  sel.addEventListener('change', () => show(sel.value).catch(() => message(t().failed)));
  document.getElementById('lang').addEventListener('click', () => {
    lang = lang === 'hi' ? 'en' : 'hi';
    localStorage.setItem('khoj.lang', lang);
    applyChrome();
    const v = sel.value;
    fill();
    sel.value = v;
    if (current) render(current.report, current.sig);
  });
  document.getElementById('pdf').addEventListener('click', () => window.print());
  // On paper the number tables are part of the report.
  let opened = [];
  addEventListener('beforeprint', () => {
    opened = [...document.querySelectorAll('details.ir-numbers:not([open])')];
    for (const d of opened) d.open = true;
  });
  addEventListener('afterprint', () => { for (const d of opened) d.open = false; });
  document.getElementById('csv').addEventListener('click', () => {
    if (!current) return;
    const a = el('a', { href: URL.createObjectURL(new Blob([csv(current.report)], { type: 'text/csv;charset=utf-8' })),
      download: `khoj-impact-${current.report.school.code}-${current.report.period.id}.csv` });
    document.body.append(a);
    a.click();
    a.remove();
  });
  try {
    await show(sel.value);
  } catch {
    message(t().failed);
  }
  document.getElementById('main').removeAttribute('aria-busy');
}

start();
