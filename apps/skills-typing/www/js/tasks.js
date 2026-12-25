// Office-skills tasks for CBSE IT (402) practicals: Writer, Calc and Impress. Every starter file is written here
// (original content), and every task checks the student's saved file by reading its ODF XML (odf.js).
// build(variant): 'starter' is what the student gets; 'solved' and 'partial' are for the tests only
// ('partial' is solved except for the one check named in `partialFails`).
import {
  pack, odtStyles, odtContent, pStyle, tStyle, P, H, span, listStyles, list, writerTable, writerTableStyle,
  sheet, odsContent, odsStyles, chartObject, odpStyles, odpContent,
} from './odfwrite.js';

// Texts are catalog keys (i18n/<locale>.json): task.<id>.title, .intro, .step.<n>[.hint], .check.<id>[.hint].
const step = (key, hint) => ({ key, hint: hint ? key + '.hint' : null });
const check = (id, key, test) => ({ id, key, hint: key + '.hint', test });
const near = (a, b) => typeof a === 'number' && Math.abs(a - b) < 0.011;
const has = (f, ...words) => words.every(w => f.includes(w));

// ---------- W1: letter ----------
const LETTER = {
  from: ['Class 9 B', 'Government Senior Secondary School', 'Rampur'],
  date: 'Date: 12 January 2027',
  to: ['To', 'The Principal', 'Government Senior Secondary School', 'Rampur'],
  subject: 'Subject: Application for two days of leave',
  body: [
    'With due respect, I wish to inform you that my elder sister\'s wedding is on 15 January 2027. I have to help my family with the preparations, so I will not be able to come to school on 14 and 15 January.',
    'Kindly grant me leave for these two days. I will complete the classwork I miss with the help of my classmates.',
  ],
};
function w1(variant) {
  const solved = variant !== 'starter';
  const auto = pStyle('PR', { align: 'end' }) + pStyle('PJ', { align: 'justify' }) + pStyle('PB', { bold: true });
  const x = [
    ...LETTER.from.map(t => P(t)), P(''),
    P(LETTER.date, solved ? 'PR' : 'Standard'), P(''),
    ...LETTER.to.map(t => P(t)), P(''),
    P(LETTER.subject, solved && variant !== 'partial' ? 'PB' : 'Standard'), P(''),
    P('Respected Sir/Madam,'),
    ...LETTER.body.map(t => P(t, solved ? 'PJ' : 'Standard')), P(''),
    P('Thanking you,'), P('Yours obediently,'),
    P(solved ? 'Asha Kumari' : '[Your name]'), P(solved ? 'Roll number: 14' : 'Roll number: [Your roll number]'),
  ].join('');
  return pack('odt', { content: odtContent(auto, x), styles: odtStyles() });
}

// ---------- W2: notice with lists ----------
const NOTICE = {
  title: 'Science Exhibition',
  intro: 'All students of classes 6 to 10 are invited to take part in the school science exhibition on Saturday, 6 February 2027, in the school hall.',
  topicsHead: 'Projects can be on these topics:',
  topics: ['Water and how to save it', 'Solar energy at home', 'Healthy food from local crops', 'Simple machines in the kitchen'],
  rulesHead: 'Rules for participants:',
  rules: ['Make a team of two or three students.', 'Give your project name to your class teacher by 30 January.', 'Bring your model to the hall by 9 in the morning.'],
};
function w2(variant) {
  const solved = variant !== 'starter';
  const auto = pStyle('PT', { align: 'center', bold: true, size: 18 }) + listStyles;
  const x = [
    P(NOTICE.title, solved ? 'PT' : 'Standard'), P(NOTICE.intro), P(NOTICE.topicsHead),
    solved ? list(NOTICE.topics, 'L1') : NOTICE.topics.map(t => P(t)).join(''),
    P(NOTICE.rulesHead),
    solved && variant !== 'partial' ? list(NOTICE.rules, 'L2') : NOTICE.rules.map(t => P(t)).join(''),
    P(''), P('Science teacher'),
  ].join('');
  return pack('odt', { content: odtContent(auto, x), styles: odtStyles() });
}

// ---------- W3: timetable table ----------
const DAYS = ['Monday', 'Tuesday', 'Wednesday', 'Thursday', 'Friday'];
const SUBJ = ['Maths', 'Science', 'English', 'Hindi', 'Social Science', 'Computer', 'Art', 'Sports'];
function w3(variant) {
  const solved = variant !== 'starter';
  const auto = pStyle('PB', { bold: true }) + pStyle('PT', { align: 'center', bold: true, size: 16 }) + writerTableStyle('Timetable');
  const rows = [['Day', 'Period 1', 'Period 2', 'Period 3', 'Period 4'],
    ...DAYS.map((d, i) => [d, ...[0, 1, 2, 3].map(j => SUBJ[(i * 3 + j) % SUBJ.length])])];
  const x = [
    P('Class 8 Timetable', 'PT'),
    P('Make the timetable for your class in a table below this line.'),
    solved ? writerTable('Timetable', rows, { headBold: variant !== 'partial' }) : P(''),
  ].join('');
  return pack('odt', { content: odtContent(auto, x), styles: odtStyles() });
}

// ---------- W4: page setup ----------
const SPORTS = [
  'Annual Sports Day 2027',
  'Our school held its annual sports day on 20 January. Students from all four houses took part in races, the long jump, the shot put and a tug of war. The day began with a march past and the lighting of the sports torch.',
  'Neel House won the overall trophy with 86 points. Pawan of Class 10 won the 400 metre race, and Gargi of Class 9 set a new school record in the long jump. The chief guest, a former state athlete, gave away the medals.',
  'The day ended with the national anthem. The sports teacher thanked the students, the teachers and the parents who helped to run the events.',
];
function w4(variant) {
  const solved = variant !== 'starter';
  const auto = pStyle('PT', { bold: true, size: 16 });
  const x = [P(SPORTS[0], 'PT'), ...SPORTS.slice(1).map(t => P(t))].join('');
  return pack('odt', { content: odtContent(auto, x), styles: odtStyles(solved ? { landscape: true, header: 'Gyan Jyoti Vidyalaya', footerPageNumber: variant !== 'partial' } : {}) });
}

// ---------- W5: headings and table of contents ----------
const SOLAR = [
  ['The Sun', 1, 'Our Sun is a star, a huge ball of hot gas. Its light takes about eight minutes to reach the Earth.'],
  ['The Planets', 1, 'Eight planets move around the Sun. Each one takes a different time to go around once.'],
  ['Rocky planets', 2, 'Mercury, Venus, Earth and Mars are small and made of rock and metal.'],
  ['Gas giants', 2, 'Jupiter, Saturn, Uranus and Neptune are much bigger and are made mostly of gas and ice.'],
  ['Moons', 1, 'Many planets have moons. The Earth has one moon, while Saturn has more than a hundred.'],
];
function w5(variant) {
  const solved = variant !== 'starter';
  const auto = pStyle('PT', { align: 'center', bold: true, size: 20 }) + pStyle('PB', { bold: true });
  const toc = '<text:table-of-content text:name="Table of Contents1" text:protected="true"><text:table-of-content-source text:outline-level="10">'
    + '<text:index-title-template>Contents</text:index-title-template>'
    + [1, 2].map(l => `<text:table-of-content-entry-template text:outline-level="${l}"><text:index-entry-text/><text:index-entry-tab-stop style:type="right" style:leader-char="."/><text:index-entry-page-number/></text:table-of-content-entry-template>`).join('')
    + '</text:table-of-content-source><text:index-body><text:index-title text:name="Table of Contents1_Head"><text:p>Contents</text:p></text:index-title>'
    + SOLAR.map(([t]) => `<text:p>${t}<text:tab/>1</text:p>`).join('') + '</text:index-body></text:table-of-content>';
  const x = [
    P('Our Solar System', 'PT'), P('A project by Class 7'),
    solved && variant !== 'partial' ? toc : '',
    ...SOLAR.flatMap(([t, l, b]) => [solved ? H(t, l) : P(t, 'PB'), P(b)]),
  ].join('');
  return pack('odt', { content: odtContent(auto, x), styles: odtStyles() });
}

// ---------- C1: marks sheet ----------
const MARKS = [
  ['Aarav', 78, 65, 92, 81, 70], ['Diya', 88, 91, 76, 85, 90], ['Kabir', 54, 60, 48, 62, 58], ['Meera', 95, 89, 98, 94, 91],
  ['Rohan', 67, 72, 81, 69, 74], ['Sana', 82, 78, 65, 88, 80], ['Tanvi', 71, 84, 59, 73, 77], ['Vikram', 60, 55, 70, 66, 61],
  ['Ishaan', 90, 86, 94, 92, 88], ['Nisha', 76, 80, 83, 79, 85],
];
const SUBJECTS = ['Hindi', 'English', 'Maths', 'Science', 'Social Science'];
const COLS = 'BCDEF';
function c1(variant) {
  const solved = variant !== 'starter';
  const head = ['Name', ...SUBJECTS, 'Total'].map(v => (solved ? { v, bold: true } : v));
  const rows = MARKS.map((r, i) => {
    const tot = r.slice(1).reduce((a, b) => a + b, 0);
    const g = !solved ? '' : variant === 'partial' ? tot : { f: `of:=SUM([.B${i + 2}:.F${i + 2}])`, v: tot };
    return [...r, g];
  });
  const avg = ['Average', ...[...COLS].map((c, j) => {
    const v = MARKS.reduce((a, r) => a + r[j + 1], 0) / MARKS.length;
    return solved ? { f: `of:=AVERAGE([.${c}2:.${c}11])`, v } : '';
  })];
  return pack('ods', { content: odsContent(sheet('Marks', [head, ...rows, avg])), styles: odsStyles() });
}

// ---------- C2: result with IF, MAX, MIN ----------
const RESULT = [['Anjali', 412], ['Bharat', 156], ['Chetan', 298], ['Farah', 467], ['Gopal', 160], ['Harleen', 365], ['Imran', 221], ['Jaya', 389]];
function c2(variant) {
  const solved = variant !== 'starter';
  const rows = [['Name', 'Total (out of 500)', 'Percentage', 'Result'],
    ...RESULT.map(([n, t], i) => {
      const r = i + 2, pct = t / 5;
      if (!solved) return [n, t, '', ''];
      return [n, t, { f: `of:=[.B${r}]/5`, v: pct }, variant === 'partial' ? (pct >= 33 ? 'Pass' : 'Fail') : { f: `of:=IF([.C${r}]>=33;"Pass";"Fail")`, v: pct >= 33 ? 'Pass' : 'Fail' }];
    }),
    [''], ['Highest total', solved ? { f: 'of:=MAX([.B2:.B9])', v: 467 } : ''], ['Lowest total', solved ? { f: 'of:=MIN([.B2:.B9])', v: 156 } : '']];
  return pack('ods', { content: odsContent(sheet('Result', rows)), styles: odsStyles() });
}

// ---------- C3: chart ----------
const RAIN = [['January', 18], ['February', 22], ['March', 15], ['April', 9], ['May', 30], ['June', 140], ['July', 290], ['August', 260], ['September', 170], ['October', 60], ['November', 12], ['December', 8]];
function c3(variant) {
  const solved = variant !== 'starter';
  const rows = [['Month', 'Rainfall (mm)'], ...RAIN];
  const title = variant === 'partial' ? 'Chart' : 'Monthly rainfall';
  const shapes = solved ? '<table:shapes><draw:frame draw:z-index="0" svg:width="12cm" svg:height="7.5cm" svg:x="4.6cm" svg:y="0.5cm"><draw:object draw:notify-on-update-of-ranges="Rainfall.A1:Rainfall.B13" xlink:href="./Object 1" xlink:type="simple" xlink:show="embed" xlink:actuate="onLoad"/></draw:frame></table:shapes>' : '';
  const objects = solved ? [['Object 1', { 'content.xml': chartObject('Rainfall', 'A1:B13', 'A2:A13', 'B2:B13', 'B1', title) }, 'application/vnd.oasis.opendocument.chart']] : [];
  return pack('ods', { content: odsContent(sheet('Rainfall', rows, { shapes })), styles: odsStyles(), objects });
}

// ---------- C4: sort and filter ----------
const BOOKS = [
  ['River of Stars', 'Kavya Rao', 2019, 3], ['Bicycle Summer', 'Arjun Das', 2021, 2], ['The Clever Crow', 'Lata Iyer', 2015, 5],
  ['Monsoon Diaries', 'Neha Gill', 2020, 1], ['A Kite for Meera', 'Sameer Khan', 2018, 4], ['Hills of Home', 'Pooja Nair', 2022, 2],
  ['Grandma\'s Garden', 'Tara Sen', 2016, 3], ['Electric Ideas', 'Dev Mehta', 2023, 2], ['Number Magic', 'Ritu Bose', 2017, 6],
  ['Quiet Lanterns', 'Imran Ali', 2014, 1], ['Under the Banyan', 'Ravi Joshi', 2019, 4], ['Desert Song', 'Uma Singh', 2021, 2],
];
function c4(variant) {
  const solved = variant !== 'starter';
  const sorted = solved ? [...BOOKS].sort((a, b) => a[0].localeCompare(b[0], 'en', { sensitivity: 'base' })) : BOOKS;
  const rows = [['Title', 'Author', 'Year', 'Copies'], ...sorted];
  const filter = solved && variant !== 'partial'
    ? '<table:database-ranges><table:database-range table:name="__Anonymous_Sheet_DB__0" table:target-range-address="Library.A1:Library.D13" table:display-filter-buttons="true"/></table:database-ranges>' : '';
  return pack('ods', { content: odsContent(sheet('Library', rows), filter), styles: odsStyles() });
}

// ---------- P1: presentation ----------
function p1(variant) {
  if (variant === 'starter') return pack('odp', { content: odpContent([{ title: 'My Village', subtitle: '[Your name]' }]), styles: odpStyles() });
  const slides = [
    { title: 'My Village', subtitle: 'Asha Kumari, Class 9' },
    { title: 'Places in my village', bullets: ['The old banyan tree', 'The weekly market', 'Our school and its library'] },
    { title: 'What I like most', body: 'In the evening everyone meets near the pond and the children play.' },
  ];
  return pack('odp', { content: odpContent(slides, { transition: variant !== 'partial' }), styles: odpStyles() });
}

// ---------- The tasks ----------
const SAVE = step('task.save', true);

export const TASKS = [
  {
    id: 'w1-letter', app: 'writer', ext: 'odt', file: 'khoj-letter.odt', build: w1, partialFails: 'subject-bold',
    title: 'task.w1-letter.title',
    intro: 'task.w1-letter.intro',
    steps: [
      step('task.w1-letter.step.1', true),
      step('task.w1-letter.step.2', true),
      step('task.w1-letter.step.3', true),
      step('task.w1-letter.step.4', true),
      SAVE,
    ],
    checks: [
      check('name', 'task.w1-letter.check.name', d => !/\[your (name|roll number)\]/i.test(d.allText())),
      check('subject-bold', 'task.w1-letter.check.subject-bold', d => d.styled(LETTER.subject, 'bold')),
      check('date-right', 'task.w1-letter.check.date-right', d => { const p = d.find('12 January 2027'); return !!p && d.align(p) === 'end'; }),
      check('body-justified', 'task.w1-letter.check.body-justified', d => ['With due respect', 'Kindly grant me leave'].every(t => { const p = d.find(t); return p && d.align(p) === 'justify'; })),
      check('kept', 'task.w1-letter.check.kept', d => ['Yours obediently', 'With due respect', 'The Principal'].every(t => d.find(t))),
    ],
  },
  {
    id: 'w2-notice', app: 'writer', ext: 'odt', file: 'khoj-notice.odt', build: w2, partialFails: 'rules-numbered',
    title: 'task.w2-notice.title',
    intro: 'task.w2-notice.intro',
    steps: [
      step('task.w2-notice.step.1', true),
      step('task.w2-notice.step.2', true),
      step('task.w2-notice.step.3', true),
      SAVE,
    ],
    checks: [
      check('title-center', 'task.w2-notice.check.title-center', d => { const p = d.find(NOTICE.title); return !!p && d.align(p) === 'center'; }),
      check('title-bold', 'task.w2-notice.check.title-bold', d => d.styled(NOTICE.title, 'bold')),
      check('title-size', 'task.w2-notice.check.title-size', d => d.sizeOf(NOTICE.title) >= 16),
      check('topics-bullets', 'task.w2-notice.check.topics-bullets', d => d.lists().some(l => l.ordered === false && NOTICE.topics.every(t => l.items.some(i => i.includes(t))))),
      check('rules-numbered', 'task.w2-notice.check.rules-numbered', d => d.lists().some(l => l.ordered === true && NOTICE.rules.every(t => l.items.some(i => i.includes(t.slice(0, 20)))))),
    ],
  },
  {
    id: 'w3-timetable', app: 'writer', ext: 'odt', file: 'khoj-timetable.odt', build: w3, partialFails: 'head-bold',
    title: 'task.w3-timetable.title',
    intro: 'task.w3-timetable.intro',
    steps: [
      step('task.w3-timetable.step.1', true),
      step('task.w3-timetable.step.2', true),
      step('task.w3-timetable.step.3', false),
      step('task.w3-timetable.step.4', true),
      SAVE,
    ],
    checks: [
      check('table', 'task.w3-timetable.check.table', d => d.tables().some(t => t.rows.length >= 6 && t.rows[0].length >= 5)),
      check('head', 'task.w3-timetable.check.head', d => d.tables().some(t => /^day$/i.test(t.rows[0][0].text) && [1, 2, 3, 4].every(n => t.rows[0].some(c => c.text.toLowerCase() === `period ${n}`)))),
      check('days', 'task.w3-timetable.check.days', d => d.tables().some(t => DAYS.every(day => t.rows.some(r => r[0]?.text.toLowerCase() === day.toLowerCase())))),
      check('filled', 'task.w3-timetable.check.filled', d => d.tables().some(t => t.rows.slice(1).flatMap(r => r.slice(1, 5)).filter(c => c.text).length >= 15)),
      check('head-bold', 'task.w3-timetable.check.head-bold', d => d.tables().some(t => t.rows.length >= 6 && t.rows[0].slice(0, 5).every(c => d.cellBold(c.el)))),
    ],
  },
  {
    id: 'w4-page', app: 'writer', ext: 'odt', file: 'khoj-sports-report.odt', build: w4, partialFails: 'footer-page',
    title: 'task.w4-page.title',
    intro: 'task.w4-page.intro',
    steps: [
      step('task.w4-page.step.1', true),
      step('task.w4-page.step.2', true),
      step('task.w4-page.step.3', true),
      SAVE,
    ],
    checks: [
      check('landscape', 'task.w4-page.check.landscape', d => d.usedMasterPages().some(m => { const l = d.pageLayout(m); return l && (l.orientation === 'landscape' || l.width > l.height); })),
      check('header', 'task.w4-page.check.header', d => d.headerFooter('header').some(h => /gyan jyoti vidyalaya/i.test(h.textContent))),
      check('footer-page', 'task.w4-page.check.footer-page', d => d.headerFooter('footer').some(f => f.getElementsByTagNameNS('urn:oasis:names:tc:opendocument:xmlns:text:1.0', 'page-number').length > 0)),
      check('kept', 'task.w4-page.check.kept', d => ['Neel House', 'national anthem', 'march past'].every(t => d.find(t))),
    ],
  },
  {
    id: 'w5-contents', app: 'writer', ext: 'odt', file: 'khoj-solar-system.odt', build: w5, partialFails: 'toc',
    title: 'task.w5-contents.title',
    intro: 'task.w5-contents.intro',
    steps: [
      step('task.w5-contents.step.1', true),
      step('task.w5-contents.step.2', true),
      step('task.w5-contents.step.3', true),
      SAVE,
    ],
    checks: [
      check('h1', 'task.w5-contents.check.h1', d => SOLAR.filter(s => s[1] === 1).every(([t]) => d.paragraphs().some(p => d.text(p).trim().toLowerCase() === t.toLowerCase() && d.headingLevel(p) === 1))),
      check('h2', 'task.w5-contents.check.h2', d => SOLAR.filter(s => s[1] === 2).every(([t]) => d.paragraphs().some(p => d.text(p).trim().toLowerCase() === t.toLowerCase() && d.headingLevel(p) === 2))),
      check('toc', 'task.w5-contents.check.toc', d => { const t = d.hasTOC(); return !!t && SOLAR.every(([s]) => t.entries.some(e => e.includes(s))); }),
    ],
  },
  {
    id: 'c1-marks', app: 'calc', ext: 'ods', file: 'khoj-marks.ods', build: c1, partialFails: 'total-sum',
    title: 'task.c1-marks.title',
    intro: 'task.c1-marks.intro',
    steps: [
      step('task.c1-marks.step.1', true),
      step('task.c1-marks.step.2', true),
      step('task.c1-marks.step.3', false),
      step('task.c1-marks.step.4', true),
      SAVE,
    ],
    checks: [
      check('total-sum', 'task.c1-marks.check.total-sum', d => { const s = d.sheets()[0]; return MARKS.every((r, i) => { const c = s.cell('G' + (i + 2)); return /SUM\(/.test(c.formula) && near(c.value, r.slice(1).reduce((a, b) => a + b, 0)); }); }),
      check('avg', 'task.c1-marks.check.avg', d => { const s = d.sheets()[0]; return [...COLS].every((c, j) => { const x = s.cell(c + '12'); return /AVERAGE\(/.test(x.formula) && near(x.value, MARKS.reduce((a, r) => a + r[j + 1], 0) / MARKS.length); }); }),
      check('head-bold', 'task.c1-marks.check.head-bold', d => { const s = d.sheets()[0]; return [...'ABCDEFG'].every(c => s.bold(c + '1')); }),
    ],
  },
  {
    id: 'c2-result', app: 'calc', ext: 'ods', file: 'khoj-result.ods', build: c2, partialFails: 'result-if',
    title: 'task.c2-result.title',
    intro: 'task.c2-result.intro',
    steps: [
      step('task.c2-result.step.1', true),
      step('task.c2-result.step.2', true),
      step('task.c2-result.step.3', false),
      SAVE,
    ],
    checks: [
      check('pct', 'task.c2-result.check.pct', d => { const s = d.sheets()[0]; return RESULT.every(([, t], i) => { const c = s.cell('C' + (i + 2)); return c.formula.includes('B' + (i + 2)) && near(c.value, t / 5); }); }),
      check('result-if', 'task.c2-result.check.result-if', d => { const s = d.sheets()[0]; return RESULT.every(([, t], i) => { const c = s.cell('D' + (i + 2)); return /IF\(/.test(c.formula) && String(c.value) === (t / 5 >= 33 ? 'Pass' : 'Fail'); }); }),
      check('max', 'task.c2-result.check.max', d => { const c = d.sheets()[0].cell('B11'); return /MAX\(/.test(c.formula) && near(c.value, 467); }),
      check('min', 'task.c2-result.check.min', d => { const c = d.sheets()[0].cell('B12'); return /MIN\(/.test(c.formula) && near(c.value, 156); }),
    ],
  },
  {
    id: 'c3-chart', app: 'calc', ext: 'ods', file: 'khoj-rainfall.ods', build: c3, partialFails: 'title',
    title: 'task.c3-chart.title',
    intro: 'task.c3-chart.intro',
    steps: [
      step('task.c3-chart.step.1', false),
      step('task.c3-chart.step.2', false),
      step('task.c3-chart.step.3', true),
      SAVE,
    ],
    checks: [
      check('chart', 'task.c3-chart.check.chart', async d => (await d.charts()).length > 0),
      check('column', 'task.c3-chart.check.column', async d => (await d.charts()).some(c => c.class === 'bar')),
      check('title', 'task.c3-chart.check.title', async d => (await d.charts()).some(c => /monthly rainfall/i.test(c.title))),
    ],
  },
  {
    id: 'c4-library', app: 'calc', ext: 'ods', file: 'khoj-library.ods', build: c4, partialFails: 'filter',
    title: 'task.c4-library.title',
    intro: 'task.c4-library.intro',
    steps: [
      step('task.c4-library.step.1', true),
      step('task.c4-library.step.2', false),
      step('task.c4-library.step.3', true),
      SAVE,
    ],
    checks: [
      check('sorted', 'task.c4-library.check.sorted', d => { const v = d.sheets()[0].column('A', 2, 13).map(c => String(c.text)); return v.length === 12 && v.every((t, i) => !i || v[i - 1].localeCompare(t, 'en', { sensitivity: 'base' }) <= 0); }),
      check('rows', 'task.c4-library.check.rows', d => { const s = d.sheets()[0]; return BOOKS.every(([t, a]) => { for (let r = 2; r <= 13; r++) if (s.cell('A' + r).text === t) return s.cell('B' + r).text === a; return false; }); }),
      check('filter', 'task.c4-library.check.filter', d => d.autofilter()),
    ],
  },
  {
    id: 'p1-slides', app: 'impress', ext: 'odp', file: 'khoj-my-village.odp', build: p1, partialFails: 'transition',
    title: 'task.p1-slides.title',
    intro: 'task.p1-slides.intro',
    steps: [
      step('task.p1-slides.step.1', false),
      step('task.p1-slides.step.2', true),
      step('task.p1-slides.step.3', false),
      step('task.p1-slides.step.4', true),
      SAVE,
    ],
    checks: [
      check('three', 'task.p1-slides.check.three', d => d.slides().length >= 3),
      check('name', 'task.p1-slides.check.name', d => { const s = d.slides()[0]; return !!s && !s.texts.join(' ').includes('[Your name]') && s.texts.length >= 2; }),
      check('places', 'task.p1-slides.check.places', d => d.slides().some(s => /places in my village/i.test(s.title) && s.bullets.length >= 3)),
      check('like', 'task.p1-slides.check.like', d => d.slides().some(s => /what i like most/i.test(s.title))),
      check('transition', 'task.p1-slides.check.transition', d => { const s = d.slides(); return s.length > 0 && s.every(x => x.transition); }),
    ],
  },
];

export const taskById = (id) => TASKS.find(t => t.id === id);
const KIND = { writer: 'odt', calc: 'ods', impress: 'odp' };

/** Check a file against a task. Returns { passed, score, total, results: [{ id, ok }], error? } */
export async function runChecks(task, buf, openODF) {
  let doc;
  try { doc = await openODF(buf); } catch (e) { return { passed: false, score: 0, total: task.checks.length, results: [], error: e.code || 'not_odf' }; }
  if (doc.kind !== KIND[task.app]) return { passed: false, score: 0, total: task.checks.length, results: [], error: 'wrong_kind', kind: doc.kind };
  const results = [];
  for (const c of task.checks) {
    let ok = false;
    try { ok = !!(await c.test(doc)); } catch (e) { ok = false; console.warn('check', task.id, c.id, e); }
    results.push({ id: c.id, ok });
  }
  const score = results.filter(r => r.ok).length;
  return { passed: score === results.length, score, total: results.length, results };
}

export { has };
