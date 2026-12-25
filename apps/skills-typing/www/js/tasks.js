// Office-skills tasks for CBSE IT (402) practicals: Writer, Calc and Impress. Every starter file is written here
// (original content), and every task checks the student's saved file by reading its ODF XML (odf.js).
// build(variant): 'starter' is what the student gets; 'solved' and 'partial' are for the tests only
// ('partial' is solved except for the one check named in `partialFails`).
import {
  pack, odtStyles, odtContent, pStyle, tStyle, P, H, span, listStyles, list, writerTable, writerTableStyle,
  sheet, odsContent, odsStyles, chartObject, odpStyles, odpContent,
} from './odfwrite.js';

const T = (en, hi) => ({ en, hi });
const step = (en, hi, hen = '', hhi = '') => ({ en, hi, hint: hen ? { en: hen, hi: hhi } : null });
const check = (id, en, hi, hen, hhi, test) => ({ id, en, hi, hint: { en: hen, hi: hhi }, test });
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
const SAVE = step('Save with Ctrl+S. If LibreOffice asks, choose "Use ODF Format!".',
  'Ctrl+S से सहेजें। अगर LibreOffice पूछे, तो "Use ODF Format!" चुनें।',
  'Keep the same file name, so the checker can see your changes.', 'फ़ाइल का नाम वही रखें, ताकि जाँच आपके बदलाव देख सके।');

export const TASKS = [
  {
    id: 'w1-letter', app: 'writer', ext: 'odt', file: 'khoj-letter.odt', build: w1, partialFails: 'subject-bold',
    title: T('Format a leave letter', 'छुट्टी का पत्र सजाएँ'),
    intro: T('A formal letter to the principal is typed, but not formatted. Make it look like a proper letter.',
      'प्रधानाचार्य को लिखा एक औपचारिक पत्र टाइप है, पर सजा हुआ नहीं है। इसे सही पत्र जैसा बनाइए।'),
    steps: [
      step('Replace [Your name] and [Your roll number] with your own name and roll number.', '[Your name] और [Your roll number] की जगह अपना नाम और रोल नंबर लिखें।',
        'Double-click a word to select it, then type.', 'किसी शब्द पर दो बार क्लिक करके उसे चुनें, फिर टाइप करें।'),
      step('Make the subject line bold.', 'विषय (Subject) वाली पंक्ति को बोल्ड करें।', 'Select the whole line, then press Ctrl+B.', 'पूरी पंक्ति चुनें, फिर Ctrl+B दबाएँ।'),
      step('Align the date to the right.', 'तारीख को दाईं ओर करें।', 'Click in the date line and press Ctrl+R.', 'तारीख की पंक्ति में क्लिक करके Ctrl+R दबाएँ।'),
      step('Justify the two paragraphs of the letter body.', 'पत्र के दोनों अनुच्छेदों को जस्टिफ़ाई करें।', 'Select both paragraphs and press Ctrl+J.', 'दोनों अनुच्छेद चुनकर Ctrl+J दबाएँ।'),
      SAVE,
    ],
    checks: [
      check('name', 'Your name and roll number are filled in', 'आपका नाम और रोल नंबर भरा है', 'Look for the words in square brackets at the end.', 'अंत में कोष्ठक [ ] वाले शब्द ढूँढें।',
        d => !/\[your (name|roll number)\]/i.test(d.allText())),
      check('subject-bold', 'The subject line is bold', 'विषय की पंक्ति बोल्ड है', 'Select the whole subject line, including "Subject:".', '"Subject:" समेत पूरी पंक्ति चुनें।',
        d => d.styled(LETTER.subject, 'bold')),
      check('date-right', 'The date is on the right', 'तारीख दाईं ओर है', 'Use Format > Align Text > Right, or Ctrl+R.', 'Format > Align Text > Right या Ctrl+R।',
        d => { const p = d.find('12 January 2027'); return !!p && d.align(p) === 'end'; }),
      check('body-justified', 'Both body paragraphs are justified', 'दोनों अनुच्छेद जस्टिफ़ाई हैं', 'Justify sets both edges straight: Ctrl+J.', 'जस्टिफ़ाई से दोनों किनारे सीधे होते हैं: Ctrl+J।',
        d => ['With due respect', 'Kindly grant me leave'].every(t => { const p = d.find(t); return p && d.align(p) === 'justify'; })),
      check('kept', 'The letter text is all still there', 'पत्र का पूरा पाठ मौजूद है', 'If something was deleted, press Ctrl+Z to undo.', 'कुछ मिट गया हो तो Ctrl+Z से वापस लाएँ।',
        d => ['Yours obediently', 'With due respect', 'The Principal'].every(t => d.find(t))),
    ],
  },
  {
    id: 'w2-notice', app: 'writer', ext: 'odt', file: 'khoj-notice.odt', build: w2, partialFails: 'rules-numbered',
    title: T('Make a notice with lists', 'सूचियों वाली सूचना बनाएँ'),
    intro: T('Turn this notice for the science exhibition into a clear notice with a heading and lists.',
      'विज्ञान प्रदर्शनी की इस सूचना को शीर्षक और सूचियों के साथ साफ़-सुथरा बनाइए।'),
    steps: [
      step('Make the title "Science Exhibition" bold, centred and 18 pt.', 'शीर्षक "Science Exhibition" को बोल्ड, बीच में और 18 pt करें।',
        'Ctrl+B for bold, Ctrl+E to centre, and the font size box on the toolbar.', 'बोल्ड के लिए Ctrl+B, बीच के लिए Ctrl+E, और टूलबार में फ़ॉन्ट साइज़ का बॉक्स।'),
      step('Make the four project topics a bulleted list.', 'प्रोजेक्ट के चारों विषयों की बुलेट सूची बनाएँ।', 'Select the four lines, then Format > Bullets and Numbering, or the bullet button.', 'चारों पंक्तियाँ चुनें, फिर Format > Bullets and Numbering या बुलेट वाला बटन।'),
      step('Make the three rules a numbered list.', 'तीनों नियमों की क्रमांकित (नंबर वाली) सूची बनाएँ।', 'Select the three rules and press F12.', 'तीनों नियम चुनकर F12 दबाएँ।'),
      SAVE,
    ],
    checks: [
      check('title-center', 'The title is centred', 'शीर्षक बीच में है', 'Click in the title and press Ctrl+E.', 'शीर्षक में क्लिक करके Ctrl+E दबाएँ।',
        d => { const p = d.find(NOTICE.title); return !!p && d.align(p) === 'center'; }),
      check('title-bold', 'The title is bold', 'शीर्षक बोल्ड है', 'Select the title and press Ctrl+B.', 'शीर्षक चुनकर Ctrl+B दबाएँ।', d => d.styled(NOTICE.title, 'bold')),
      check('title-size', 'The title is at least 16 pt', 'शीर्षक कम से कम 16 pt का है', 'Choose 18 in the font size box.', 'फ़ॉन्ट साइज़ के बॉक्स में 18 चुनें।', d => d.sizeOf(NOTICE.title) >= 16),
      check('topics-bullets', 'The four topics are a bulleted list', 'चारों विषय बुलेट सूची में हैं', 'All four lines must be in the same list.', 'चारों पंक्तियाँ एक ही सूची में होनी चाहिए।',
        d => d.lists().some(l => l.ordered === false && NOTICE.topics.every(t => l.items.some(i => i.includes(t))))),
      check('rules-numbered', 'The three rules are a numbered list', 'तीनों नियम नंबर वाली सूची में हैं', 'Use numbering (F12), not bullets, for the rules.', 'नियमों के लिए बुलेट नहीं, नंबर (F12) लगाएँ।',
        d => d.lists().some(l => l.ordered === true && NOTICE.rules.every(t => l.items.some(i => i.includes(t.slice(0, 20)))))),
    ],
  },
  {
    id: 'w3-timetable', app: 'writer', ext: 'odt', file: 'khoj-timetable.odt', build: w3, partialFails: 'head-bold',
    title: T('Make a timetable table', 'समय-सारणी की तालिका बनाएँ'),
    intro: T('Make your class timetable as a table: days down the side, periods across the top.',
      'अपनी कक्षा की समय-सारणी तालिका में बनाइए: बाईं ओर दिन, ऊपर पीरियड।'),
    steps: [
      step('Click on the empty line, then Table > Insert Table: 5 columns and 6 rows.', 'खाली पंक्ति पर क्लिक करें, फिर Table > Insert Table: 5 कॉलम और 6 पंक्तियाँ।', 'Ctrl+F12 also opens Insert Table.', 'Ctrl+F12 से भी Insert Table खुलता है।'),
      step('In the first row type: Day, Period 1, Period 2, Period 3, Period 4.', 'पहली पंक्ति में लिखें: Day, Period 1, Period 2, Period 3, Period 4।', 'Press Tab to move to the next cell.', 'अगले खाने में जाने के लिए Tab दबाएँ।'),
      step('In the first column type Monday to Friday, and fill in your subjects.', 'पहले कॉलम में Monday से Friday लिखें और अपने विषय भरें।'),
      step('Make the first row bold.', 'पहली पंक्ति को बोल्ड करें।', 'Drag across the first row to select it, then Ctrl+B.', 'पहली पंक्ति पर खींचकर चुनें, फिर Ctrl+B।'),
      SAVE,
    ],
    checks: [
      check('table', 'There is a table with at least 6 rows and 5 columns', 'कम से कम 6 पंक्तियों और 5 कॉलम की तालिका है', 'Table > Insert Table, then set columns and rows.', 'Table > Insert Table, फिर कॉलम और पंक्तियाँ चुनें।',
        d => d.tables().some(t => t.rows.length >= 6 && t.rows[0].length >= 5)),
      check('head', 'The first row says Day, Period 1 … Period 4', 'पहली पंक्ति में Day, Period 1 … Period 4 है', 'Check the spelling in each cell of the first row.', 'पहली पंक्ति के हर खाने की वर्तनी जाँचें।',
        d => d.tables().some(t => /^day$/i.test(t.rows[0][0].text) && [1, 2, 3, 4].every(n => t.rows[0].some(c => c.text.toLowerCase() === `period ${n}`)))),
      check('days', 'The first column has Monday to Friday', 'पहले कॉलम में Monday से Friday है', 'One day in each row, under "Day".', 'हर पंक्ति में एक दिन, "Day" के नीचे।',
        d => d.tables().some(t => DAYS.every(day => t.rows.some(r => r[0]?.text.toLowerCase() === day.toLowerCase())))),
      check('filled', 'The periods are filled in', 'पीरियड भरे हुए हैं', 'Type a subject in each period cell.', 'हर पीरियड के खाने में एक विषय लिखें।',
        d => d.tables().some(t => t.rows.slice(1).flatMap(r => r.slice(1, 5)).filter(c => c.text).length >= 15)),
      check('head-bold', 'The first row is bold', 'पहली पंक्ति बोल्ड है', 'Select all of the first row, then Ctrl+B.', 'पूरी पहली पंक्ति चुनकर Ctrl+B।',
        d => d.tables().some(t => t.rows.length >= 6 && t.rows[0].slice(0, 5).every(c => d.cellBold(c.el)))),
    ],
  },
  {
    id: 'w4-page', app: 'writer', ext: 'odt', file: 'khoj-sports-report.odt', build: w4, partialFails: 'footer-page',
    title: T('Page setup: landscape, header and footer', 'पेज सेटअप: लैंडस्केप, हेडर और फ़ुटर'),
    intro: T('Set up the page of this sports day report, as a school magazine page would be.',
      'खेल दिवस की इस रिपोर्ट का पेज वैसे सेट कीजिए, जैसे स्कूल पत्रिका का पेज होता है।'),
    steps: [
      step('Turn the page to landscape.', 'पेज को लैंडस्केप (आड़ा) करें।', 'Format > Page Style > Page tab > Orientation: Landscape.', 'Format > Page Style > Page टैब > Orientation: Landscape।'),
      step('Turn on the header and type the school name: Gyan Jyoti Vidyalaya.', 'हेडर चालू करें और स्कूल का नाम लिखें: Gyan Jyoti Vidyalaya।', 'Insert > Header and Footer > Header > Default Page Style.', 'Insert > Header and Footer > Header > Default Page Style।'),
      step('Turn on the footer and put the page number in it.', 'फ़ुटर चालू करें और उसमें पेज नंबर डालें।', 'Click in the footer, then Insert > Page Number.', 'फ़ुटर में क्लिक करें, फिर Insert > Page Number।'),
      SAVE,
    ],
    checks: [
      check('landscape', 'The page is landscape', 'पेज लैंडस्केप है', 'Format > Page Style > Page, then choose Landscape.', 'Format > Page Style > Page, फिर Landscape चुनें।',
        d => d.usedMasterPages().some(m => { const l = d.pageLayout(m); return l && (l.orientation === 'landscape' || l.width > l.height); })),
      check('header', 'The header has the school name', 'हेडर में स्कूल का नाम है', 'Type exactly: Gyan Jyoti Vidyalaya', 'ठीक ऐसे लिखें: Gyan Jyoti Vidyalaya',
        d => d.headerFooter('header').some(h => /gyan jyoti vidyalaya/i.test(h.textContent))),
      check('footer-page', 'The footer has the page number', 'फ़ुटर में पेज नंबर है', 'Insert the page number as a field, do not type "1".', 'पेज नंबर फ़ील्ड की तरह डालें, "1" टाइप न करें।',
        d => d.headerFooter('footer').some(f => f.getElementsByTagNameNS('urn:oasis:names:tc:opendocument:xmlns:text:1.0', 'page-number').length > 0)),
      check('kept', 'The report text is all still there', 'रिपोर्ट का पूरा पाठ मौजूद है', 'Press Ctrl+Z to bring back deleted text.', 'मिटा पाठ Ctrl+Z से वापस लाएँ।',
        d => ['Neel House', 'national anthem', 'march past'].every(t => d.find(t))),
    ],
  },
  {
    id: 'w5-contents', app: 'writer', ext: 'odt', file: 'khoj-solar-system.odt', build: w5, partialFails: 'toc',
    title: T('Headings and a table of contents', 'शीर्षक और विषय-सूची'),
    intro: T('Give this project its headings with styles, then let Writer make the table of contents.',
      'इस प्रोजेक्ट में स्टाइल से शीर्षक लगाइए, फिर Writer से विषय-सूची बनवाइए।'),
    steps: [
      step('Apply Heading 1 to "The Sun", "The Planets" and "Moons".', '"The Sun", "The Planets" और "Moons" पर Heading 1 लगाएँ।', 'Click in the line and press Ctrl+1.', 'पंक्ति में क्लिक करके Ctrl+1 दबाएँ।'),
      step('Apply Heading 2 to "Rocky planets" and "Gas giants".', '"Rocky planets" और "Gas giants" पर Heading 2 लगाएँ।', 'Click in the line and press Ctrl+2.', 'पंक्ति में क्लिक करके Ctrl+2 दबाएँ।'),
      step('Put the cursor after "A project by Class 7" and insert a table of contents.', '"A project by Class 7" के बाद कर्सर रखें और विषय-सूची डालें।', 'Insert > Table of Contents and Index > Table of Contents, Index or Bibliography, then OK.', 'Insert > Table of Contents and Index > Table of Contents, Index or Bibliography, फिर OK।'),
      SAVE,
    ],
    checks: [
      check('h1', 'Three Heading 1 titles', 'तीन Heading 1 शीर्षक', 'Use the style box (Ctrl+1), not just bold.', 'सिर्फ़ बोल्ड नहीं, स्टाइल (Ctrl+1) लगाएँ।',
        d => SOLAR.filter(s => s[1] === 1).every(([t]) => d.paragraphs().some(p => d.text(p).trim().toLowerCase() === t.toLowerCase() && d.headingLevel(p) === 1))),
      check('h2', 'Two Heading 2 titles', 'दो Heading 2 शीर्षक', 'Use Ctrl+2 for the smaller headings.', 'छोटे शीर्षकों के लिए Ctrl+2।',
        d => SOLAR.filter(s => s[1] === 2).every(([t]) => d.paragraphs().some(p => d.text(p).trim().toLowerCase() === t.toLowerCase() && d.headingLevel(p) === 2))),
      check('toc', 'A table of contents lists the headings', 'विषय-सूची में शीर्षक हैं', 'Insert > Table of Contents and Index. If it is empty, right-click it and choose Update Index.', 'Insert > Table of Contents and Index। खाली हो तो राइट-क्लिक करके Update Index चुनें।',
        d => { const t = d.hasTOC(); return !!t && SOLAR.every(([s]) => t.entries.some(e => e.includes(s))); }),
    ],
  },
  {
    id: 'c1-marks', app: 'calc', ext: 'ods', file: 'khoj-marks.ods', build: c1, partialFails: 'total-sum',
    title: T('Marks sheet with SUM and AVERAGE', 'SUM और AVERAGE से अंक-पत्र'),
    intro: T('Ten students\' marks in five subjects are entered. Let Calc add them up and find each subject\'s average.',
      'दस विद्यार्थियों के पाँच विषयों के अंक भरे हैं। Calc से कुल और हर विषय का औसत निकलवाइए।'),
    steps: [
      step('In G2 type =SUM(B2:F2) and press Enter.', 'G2 में =SUM(B2:F2) लिखकर Enter दबाएँ।', 'Every formula starts with =.', 'हर फ़ॉर्मूला = से शुरू होता है।'),
      step('Copy G2 down to G11.', 'G2 को G11 तक नीचे कॉपी करें।', 'Drag the small square at the corner of G2 down to G11.', 'G2 के कोने के छोटे चौकोर को G11 तक खींचें।'),
      step('In B12 type =AVERAGE(B2:B11), then copy it across to F12.', 'B12 में =AVERAGE(B2:B11) लिखें, फिर उसे F12 तक दाईं ओर कॉपी करें।'),
      step('Make the first row bold.', 'पहली पंक्ति बोल्ड करें।', 'Click the row number 1, then Ctrl+B.', 'पंक्ति नंबर 1 पर क्लिक करें, फिर Ctrl+B।'),
      SAVE,
    ],
    checks: [
      check('total-sum', 'Each total in G2:G11 is a SUM formula', 'G2:G11 का हर कुल SUM फ़ॉर्मूला है', 'Type the formula; do not type the answer yourself.', 'फ़ॉर्मूला लिखें, उत्तर खुद न लिखें।',
        d => { const s = d.sheets()[0]; return MARKS.every((r, i) => { const c = s.cell('G' + (i + 2)); return /SUM\(/.test(c.formula) && near(c.value, r.slice(1).reduce((a, b) => a + b, 0)); }); }),
      check('avg', 'Each average in B12:F12 is an AVERAGE formula', 'B12:F12 का हर औसत AVERAGE फ़ॉर्मूला है', 'Use rows 2 to 11 for every subject.', 'हर विषय के लिए पंक्ति 2 से 11 लें।',
        d => { const s = d.sheets()[0]; return [...COLS].every((c, j) => { const x = s.cell(c + '12'); return /AVERAGE\(/.test(x.formula) && near(x.value, MARKS.reduce((a, r) => a + r[j + 1], 0) / MARKS.length); }); }),
      check('head-bold', 'The first row is bold', 'पहली पंक्ति बोल्ड है', 'Select A1 to G1 and press Ctrl+B.', 'A1 से G1 चुनकर Ctrl+B दबाएँ।',
        d => { const s = d.sheets()[0]; return [...'ABCDEFG'].every(c => s.bold(c + '1')); }),
    ],
  },
  {
    id: 'c2-result', app: 'calc', ext: 'ods', file: 'khoj-result.ods', build: c2, partialFails: 'result-if',
    title: T('Result sheet with IF, MAX and MIN', 'IF, MAX और MIN से परिणाम-पत्र'),
    intro: T('Work out each student\'s percentage, whether they pass (33% or more), and the highest and lowest totals.',
      'हर विद्यार्थी का प्रतिशत, पास (33% या ज़्यादा) या फ़ेल, और सबसे ज़्यादा व सबसे कम कुल निकालिए।'),
    steps: [
      step('In C2 type =B2/5, then copy it down to C9.', 'C2 में =B2/5 लिखें, फिर C9 तक कॉपी करें।', 'The total is out of 500, so dividing by 5 gives the percentage.', 'कुल 500 में से है, इसलिए 5 से भाग देने पर प्रतिशत मिलता है।'),
      step('In D2 type =IF(C2>=33;"Pass";"Fail"), then copy it down to D9.', 'D2 में =IF(C2>=33;"Pass";"Fail") लिखें, फिर D9 तक कॉपी करें।', 'A comma also works in place of ; in English LibreOffice.', 'अंग्रेज़ी LibreOffice में ; की जगह कॉमा भी चलता है।'),
      step('In B11 type =MAX(B2:B9) and in B12 type =MIN(B2:B9).', 'B11 में =MAX(B2:B9) और B12 में =MIN(B2:B9) लिखें।'),
      SAVE,
    ],
    checks: [
      check('pct', 'Percentages in C2:C9 come from a formula', 'C2:C9 के प्रतिशत फ़ॉर्मूले से हैं', 'Each row uses its own total: C3 is =B3/5.', 'हर पंक्ति अपना कुल लेती है: C3 में =B3/5।',
        d => { const s = d.sheets()[0]; return RESULT.every(([, t], i) => { const c = s.cell('C' + (i + 2)); return c.formula.includes('B' + (i + 2)) && near(c.value, t / 5); }); }),
      check('result-if', 'Pass or Fail in D2:D9 comes from IF', 'D2:D9 में Pass/Fail, IF से है', 'Use IF; typing Pass or Fail by hand does not count.', 'IF लगाएँ; हाथ से Pass/Fail लिखना नहीं गिना जाता।',
        d => { const s = d.sheets()[0]; return RESULT.every(([, t], i) => { const c = s.cell('D' + (i + 2)); return /IF\(/.test(c.formula) && String(c.value) === (t / 5 >= 33 ? 'Pass' : 'Fail'); }); }),
      check('max', 'B11 has the highest total, using MAX', 'B11 में MAX से सबसे ज़्यादा कुल है', 'Type =MAX(B2:B9) in B11.', 'B11 में =MAX(B2:B9) लिखें।',
        d => { const c = d.sheets()[0].cell('B11'); return /MAX\(/.test(c.formula) && near(c.value, 467); }),
      check('min', 'B12 has the lowest total, using MIN', 'B12 में MIN से सबसे कम कुल है', 'Type =MIN(B2:B9) in B12.', 'B12 में =MIN(B2:B9) लिखें।',
        d => { const c = d.sheets()[0].cell('B12'); return /MIN\(/.test(c.formula) && near(c.value, 156); }),
    ],
  },
  {
    id: 'c3-chart', app: 'calc', ext: 'ods', file: 'khoj-rainfall.ods', build: c3, partialFails: 'title',
    title: T('Make a column chart', 'कॉलम चार्ट बनाएँ'),
    intro: T('Show the monthly rainfall of a year as a column chart, so the monsoon months stand out.',
      'एक साल की मासिक बारिश को कॉलम चार्ट में दिखाइए, ताकि मानसून के महीने साफ़ दिखें।'),
    steps: [
      step('Select A1 to B13.', 'A1 से B13 तक चुनें।'),
      step('Insert > Chart, choose Column, then Finish.', 'Insert > Chart, Column चुनें, फिर Finish।'),
      step('Give the chart the title "Monthly rainfall".', 'चार्ट का शीर्षक "Monthly rainfall" रखें।', 'In the Chart Wizard it is on the Chart Elements step. Later: double-click the chart, then Insert > Titles.', 'चार्ट विज़ार्ड में यह Chart Elements वाले चरण में है। बाद में: चार्ट पर दो बार क्लिक करें, फिर Insert > Titles।'),
      SAVE,
    ],
    checks: [
      check('chart', 'There is a chart', 'एक चार्ट है', 'Select the data first, then Insert > Chart.', 'पहले डेटा चुनें, फिर Insert > Chart।', async d => (await d.charts()).length > 0),
      check('column', 'It is a column chart', 'यह कॉलम चार्ट है', 'In the wizard, choose Column (the first type).', 'विज़ार्ड में Column (पहला प्रकार) चुनें।', async d => (await d.charts()).some(c => c.class === 'bar')),
      check('title', 'The chart title says Monthly rainfall', 'चार्ट का शीर्षक Monthly rainfall है', 'Double-click the chart, then Insert > Titles.', 'चार्ट पर दो बार क्लिक करें, फिर Insert > Titles।',
        async d => (await d.charts()).some(c => /monthly rainfall/i.test(c.title))),
    ],
  },
  {
    id: 'c4-library', app: 'calc', ext: 'ods', file: 'khoj-library.ods', build: c4, partialFails: 'filter',
    title: T('Sort and filter a book list', 'किताबों की सूची छाँटें और फ़िल्टर करें'),
    intro: T('The class library list is in no order. Sort it by title, and turn on AutoFilter so anyone can find a book quickly.',
      'कक्षा पुस्तकालय की सूची बेतरतीब है। इसे शीर्षक के क्रम में लगाइए और ऑटोफ़िल्टर चालू कीजिए, ताकि किताब जल्दी मिले।'),
    steps: [
      step('Select A1 to D13.', 'A1 से D13 तक चुनें।', 'Select all four columns, so each book keeps its author.', 'चारों कॉलम चुनें, ताकि हर किताब के साथ उसका लेखक रहे।'),
      step('Data > Sort: sort by Title, ascending (A to Z).', 'Data > Sort: Title के हिसाब से, आरोही (A से Z)।'),
      step('Data > AutoFilter.', 'Data > AutoFilter।', 'Small arrows appear in the first row.', 'पहली पंक्ति में छोटे तीर दिखेंगे।'),
      SAVE,
    ],
    checks: [
      check('sorted', 'Titles are in A to Z order', 'शीर्षक A से Z के क्रम में हैं', 'Sort by the Title column, ascending.', 'Title कॉलम से आरोही क्रम में छाँटें।',
        d => { const v = d.sheets()[0].column('A', 2, 13).map(c => String(c.text)); return v.length === 12 && v.every((t, i) => !i || v[i - 1].localeCompare(t, 'en', { sensitivity: 'base' }) <= 0); }),
      check('rows', 'Every book still has its own author', 'हर किताब के साथ उसका अपना लेखक है', 'Select all columns before sorting. Undo with Ctrl+Z and sort again.', 'छाँटने से पहले सभी कॉलम चुनें। Ctrl+Z से वापस करके फिर छाँटें।',
        d => { const s = d.sheets()[0]; return BOOKS.every(([t, a]) => { for (let r = 2; r <= 13; r++) if (s.cell('A' + r).text === t) return s.cell('B' + r).text === a; return false; }); }),
      check('filter', 'AutoFilter is on', 'ऑटोफ़िल्टर चालू है', 'Data > AutoFilter, with a cell of the list selected.', 'सूची का कोई खाना चुनकर Data > AutoFilter।', d => d.autofilter()),
    ],
  },
  {
    id: 'p1-slides', app: 'impress', ext: 'odp', file: 'khoj-my-village.odp', build: p1, partialFails: 'transition',
    title: T('A three-slide presentation', 'तीन स्लाइड की प्रस्तुति'),
    intro: T('Make a short presentation about your village or town, with a title slide, a list and a slide transition.',
      'अपने गाँव या शहर पर छोटी प्रस्तुति बनाइए: शीर्षक स्लाइड, एक सूची और स्लाइड ट्रांज़िशन के साथ।'),
    steps: [
      step('On slide 1, replace [Your name] with your name and class.', 'स्लाइड 1 पर [Your name] की जगह अपना नाम और कक्षा लिखें।'),
      step('Add slide 2 with the title "Places in my village" and at least three points.', 'स्लाइड 2 जोड़ें: शीर्षक "Places in my village" और कम से कम तीन बिंदु।', 'Slide > New Slide. Choose the "Title, Content" layout.', 'Slide > New Slide। "Title, Content" लेआउट चुनें।'),
      step('Add slide 3 with the title "What I like most" and one sentence.', 'स्लाइड 3 जोड़ें: शीर्षक "What I like most" और एक वाक्य।'),
      step('Add a transition to every slide.', 'हर स्लाइड पर ट्रांज़िशन लगाएँ।', 'Slide > Slide Transition, pick one, then "Apply Transition to All Slides".', 'Slide > Slide Transition, कोई एक चुनें, फिर "Apply Transition to All Slides"।'),
      SAVE,
    ],
    checks: [
      check('three', 'There are at least three slides', 'कम से कम तीन स्लाइड हैं', 'Slide > New Slide adds one.', 'Slide > New Slide से नई स्लाइड जुड़ती है।', d => d.slides().length >= 3),
      check('name', 'Slide 1 has your name', 'स्लाइड 1 पर आपका नाम है', 'Click the "[Your name]" box and type.', '"[Your name]" वाले बॉक्स में क्लिक करके लिखें।',
        d => { const s = d.slides()[0]; return !!s && !s.texts.join(' ').includes('[Your name]') && s.texts.length >= 2; }),
      check('places', 'A slide is titled "Places in my village" and has three or more points', '"Places in my village" शीर्षक वाली स्लाइड में तीन या ज़्यादा बिंदु हैं', 'Use the "Title, Content" layout and press Enter after each point.', '"Title, Content" लेआउट लें और हर बिंदु के बाद Enter दबाएँ।',
        d => d.slides().some(s => /places in my village/i.test(s.title) && s.bullets.length >= 3)),
      check('like', 'A slide is titled "What I like most"', '"What I like most" शीर्षक वाली स्लाइड है', 'Type the title in the title box of slide 3.', 'स्लाइड 3 के शीर्षक बॉक्स में लिखें।',
        d => d.slides().some(s => /what i like most/i.test(s.title))),
      check('transition', 'Every slide has a transition', 'हर स्लाइड पर ट्रांज़िशन है', 'Click "Apply Transition to All Slides" in the Slide Transition panel.', 'Slide Transition पैनल में "Apply Transition to All Slides" दबाएँ।',
        d => { const s = d.slides(); return s.length > 0 && s.every(x => x.transition); }),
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
