// Item generators. Every item is made from a skill's generator, its parameters and a seed, so items are fully
// original (no textbook text) and can be made again exactly. An item is:
//   { prompt: {en,hi}, big?: string|{en,hi}, visual?: spec, answer: spec (see answer.js), choices?: [{en,hi}],
//     hints: [{en,hi}], steps: [{en,hi}] }
// hints are nudges shown one at a time; steps are the worked solution, shown after a wrong answer or on request.

import { rng } from './rng.js';
import { Frac, gcd, lcm, fmt, fmtIntl, dec, fracToDecimal, mixedStr, sup, wordEn, wordHi } from './num.js';

const L = (en, hi = en) => ({ en, hi });

/* ---------------- Answer specs ---------------- */
const A = {
  int: v => ({ kind: 'int', value: v, display: String(v) }),
  num: (f, form) => {
    f = Frac.of(f);
    const display = form === 'decimal' ? fracToDecimal(f) : form === 'mixed' ? mixedStr(f) : f.toString();
    return { kind: 'num', value: f.toJSON(), form, display };
  },
  dec: (f) => A.num(f, 'decimal'),
  frac: (f, simplest = false, form) => {
    f = Frac.of(f);
    return { kind: 'frac', value: f.toJSON(), simplest, form, display: f.toString() };
  },
  pct: v => ({ kind: 'pct', value: v, display: `${v}%` }),
  time: (h, m) => ({ kind: 'time', h, m, display: `${h}:${String(m).padStart(2, '0')}` }),
  ratio: (a, b, simplest = true) => ({ kind: 'ratio', value: [a, b], simplest, display: `${a}:${b}` }),
  expr: (text, form, maxTerms) => ({ kind: 'expr', value: text, form, maxTerms, display: text }),
  multi: parts => ({ kind: 'multi', parts, display: parts.map(p => p.spec.display).join(', ') }),
};

/** Multiple choice: the correct label first, then distractors (duplicates dropped), up to n options. */
function mcq(r, correct, distractors, { n = 4, shuffle = true } = {}) {
  const seen = new Set([correct.en]), opts = [correct];
  for (const d of distractors) {
    if (opts.length >= n) break;
    if (!seen.has(d.en)) { seen.add(d.en); opts.push(d); }
  }
  const choices = shuffle ? r.shuffle(opts) : opts;
  const index = choices.indexOf(correct);
  return { choices, answer: { kind: 'choice', value: index, display: correct.en, n: choices.length } };
}
const SIGNS = [L('>'), L('<'), L('=')];
const signOf = c => (c > 0 ? 0 : c < 0 ? 1 : 2);
function signChoice(c) {
  const i = signOf(c);
  return { choices: SIGNS, answer: { kind: 'choice', value: i, display: SIGNS[i].en, n: 3 } };
}
const SIGN_WORD = { en: ['is greater than', 'is less than', 'is equal to'], hi: ['से बड़ा है', 'से छोटा है', 'के बराबर है'] };
function compareStep(a, b, c) {
  const i = signOf(c);
  return L(`${a} ${SIGN_WORD.en[i]} ${b}, so ${a} ${SIGNS[i].en} ${b}.`, `${a}, ${b} ${SIGN_WORD.hi[i]}, इसलिए ${a} ${SIGNS[i].en} ${b}।`);
}

/* ---------------- Shared words ---------------- */
const PLACE = {
  en: ['ones', 'tens', 'hundreds', 'thousands', 'ten thousands', 'lakhs', 'ten lakhs', 'crores', 'ten crores'],
  hi: ['इकाई', 'दहाई', 'सैकड़ा', 'हज़ार', 'दस हज़ार', 'लाख', 'दस लाख', 'करोड़', 'दस करोड़'],
};
const NAMES = [L('Riya', 'रिया'), L('Aman', 'अमन'), L('Salma', 'सलमा'), L('Arjun', 'अर्जुन'), L('Meena', 'मीना'),
  L('Tenzin', 'तेनज़िन'), L('Joseph', 'जोसेफ़'), L('Gurpreet', 'गुरप्रीत'), L('Kavya', 'काव्या'), L('Imran', 'इमरान')];
const OBJS = [
  { en: 'marbles', hi: 'कंचे', f: false }, { en: 'mangoes', hi: 'आम', f: false }, { en: 'pencils', hi: 'पेंसिलें', f: true },
  { en: 'stamps', hi: 'टिकटें', f: true }, { en: 'laddoos', hi: 'लड्डू', f: false }, { en: 'bangles', hi: 'चूड़ियाँ', f: true },
  { en: 'books', hi: 'किताबें', f: true },
];
const kitne = o => (o.f ? 'कितनी' : 'कितने');
const par = n => (n < 0 ? `(${n})` : String(n));
const digitsOf = n => String(n).split('').reverse().map(Number);   // ones first
const nDigits = (r, d) => r.int(10 ** (d - 1), 10 ** d - 1);

/* ---------------- Worked steps for column methods ---------------- */
function addSteps(a, b) {
  const da = digitsOf(a), db = digitsOf(b), n = Math.max(da.length, db.length), out = [];
  let carry = 0;
  for (let i = 0; i < n; i++) {
    const x = da[i] ?? 0, y = db[i] ?? 0, s = x + y + carry;
    const parts = `${x} + ${y}${carry ? ` + ${carry}` : ''} = ${s}`;
    const pe = PLACE.en[i], ph = PLACE.hi[i];
    const capE = pe[0].toUpperCase() + pe.slice(1);
    if (s >= 10 && i < n - 1) out.push(L(`${capE}: ${parts}. Write ${s % 10} and carry 1.`, `${ph}: ${parts}। ${s % 10} लिखें और 1 हासिल आगे ले जाएँ।`));
    else out.push(L(`${capE}: ${parts}. Write ${s}.`, `${ph}: ${parts}। ${s} लिखें।`));
    carry = s >= 10 ? 1 : 0;
  }
  out.push(L(`So ${a} + ${b} = ${a + b}.`, `इसलिए ${a} + ${b} = ${a + b}।`));
  return out;
}

function subSteps(a, b) {
  const da = digitsOf(a), db = digitsOf(b), out = [];
  let borrow = 0;
  for (let i = 0; i < da.length; i++) {
    let x = da[i] - borrow;
    const y = db[i] ?? 0;
    if (i >= db.length && borrow === 0 && i > 0) break;
    const pe = PLACE.en[i], ph = PLACE.hi[i], capE = pe[0].toUpperCase() + pe.slice(1);
    const lent = borrow ? ` (${da[i]} − 1 lent = ${x})` : '', lentH = borrow ? ` (${da[i]} − 1 उधार = ${x})` : '';
    if (x < y) {
      out.push(L(`${capE}${lent}: ${x} is less than ${y}, so borrow 1 from the next place: ${x + 10} − ${y} = ${x + 10 - y}.`,
        `${ph}${lentH}: ${x}, ${y} से छोटा है, इसलिए अगले स्थान से 1 उधार लें: ${x + 10} − ${y} = ${x + 10 - y}।`));
      borrow = 1;
    } else {
      out.push(L(`${capE}${lent}: ${x} − ${y} = ${x - y}.`, `${ph}${lentH}: ${x} − ${y} = ${x - y}।`));
      borrow = 0;
    }
  }
  out.push(L(`So ${a} − ${b} = ${a - b}.`, `इसलिए ${a} − ${b} = ${a - b}।`));
  return out;
}

/** Split the number with more digits into place parts and multiply each: 34 × 6 = 30 × 6 + 4 × 6. */
function mulSteps(a, b) {
  const [big, small] = a >= b ? [a, b] : [b, a];
  const splitBy = small >= 10 ? small : big, other = splitBy === small ? big : small;
  const parts = digitsOf(splitBy).map((d, i) => d * 10 ** i).filter(Boolean).reverse();
  const prods = parts.map(p => p * other);
  const s1 = parts.map(p => `${other} × ${p}`).join(' + ');
  return [
    L(`Split ${splitBy} into ${parts.join(' + ')}.`, `${splitBy} को ${parts.join(' + ')} में तोड़ें।`),
    L(`${other} × ${splitBy} = ${s1} = ${prods.join(' + ')}.`, `${other} × ${splitBy} = ${s1} = ${prods.join(' + ')}।`),
    L(`So ${a} × ${b} = ${a * b}.`, `इसलिए ${a} × ${b} = ${a * b}।`),
  ];
}

/** Long division narrated digit by digit. */
function divSteps(N, d) {
  const ds = String(N).split('').map(Number), out = [];
  let cur = 0, started = false;
  for (let i = 0; i < ds.length; i++) {
    cur = cur * 10 + ds[i];
    if (!started && cur < d && i < ds.length - 1) continue;
    started = true;
    const q = Math.floor(cur / d), left = cur - q * d;
    out.push(L(`${cur} ÷ ${d} = ${q}, because ${d} × ${q} = ${d * q}. ${left} is left over.`,
      `${cur} ÷ ${d} = ${q}, क्योंकि ${d} × ${q} = ${d * q}। ${left} बचा।`));
    cur = left;
  }
  return out;
}

function primeFactors(n) {
  const f = [];
  for (let p = 2; p * p <= n; p++) while (n % p === 0) { f.push(p); n /= p; }
  if (n > 1) f.push(n);
  return f;
}
const isPrime = n => n > 1 && primeFactors(n).length === 1;

/* ---------------- Algebra text ---------------- */
/** Terms [[coef, 'x²'], [coef, 'x'], [coef, '']] to text "2x² + 3x - 5" (ASCII minus, so it can be typed). */
function poly(terms) {
  let s = '';
  for (const [c, v] of terms) {
    if (!c) continue;
    const abs = Math.abs(c), body = v ? (abs === 1 ? v : `${abs}${v}`) : String(abs);
    if (!s) s = (c < 0 ? '-' : '') + body;
    else s += (c < 0 ? ' - ' : ' + ') + body;
  }
  return s || '0';
}
const pretty = s => s.replace(/-/g, '−');   // display minus

/* =============================== Generators =============================== */
export const GEN = {};

/* ---------- Number sense ---------- */
GEN.count = (r, p) => {
  const n = r.int(p.min ?? 1, p.max ?? 9);
  const rows = Array(Math.floor(n / 5)).fill(5);
  if (n % 5) rows.push(n % 5);
  return {
    prompt: L('How many dots are there?', 'कितनी बिंदियाँ हैं?'),
    visual: { type: 'dots', n },
    answer: A.int(n),
    hints: [L('Touch each dot and count aloud: 1, 2, 3, …', 'हर बिंदी को छूकर ज़ोर से गिनें: 1, 2, 3, …'),
      L('Each full row has 5 dots. Count the rows in fives, then count on.', 'हर पूरी पंक्ति में 5 बिंदियाँ हैं। पंक्तियों को 5-5 करके गिनें, फिर आगे गिनें।')],
    steps: [L(`${rows.join(' + ')} = ${n}. There are ${n} dots.`, `${rows.join(' + ')} = ${n}। ${n} बिंदियाँ हैं।`)],
  };
};

GEN.numread = (r, p) => {
  const n = r.int(p.min ?? 1, p.max ?? 9);
  const dis = [];
  if (n >= 10) {
    const rev = Number(String(n).split('').reverse().join(''));
    if (rev !== n && n % 10 !== 0) dis.push(rev);
    dis.push(n + 10, n - 10, n + 1, n - 1);
  } else dis.push(n === 6 ? 9 : n === 9 ? 6 : n + 1, n - 1, n + 2, n + 3);
  const ok = dis.filter(x => x >= 1 && x <= 99 && x !== n).map(x => L(String(x)));
  const { choices, answer } = mcq(r, L(String(n)), ok);
  const t = Math.floor(n / 10), o = n % 10;
  return {
    prompt: L(`Choose the number “${wordEn(n)}”.`, `संख्या “${wordHi(n)}” चुनें।`),
    choices, answer,
    hints: n >= 10
      ? [L(`${wordEn(n)[0].toUpperCase() + wordEn(n).slice(1)} has ${t} tens and ${o} ones.`, `${wordHi(n)} में ${t} दहाई और ${o} इकाई हैं।`)]
      : [L(`Count up to ${wordEn(n)} on your fingers.`, `उँगलियों पर ${wordHi(n)} तक गिनें।`)],
    steps: [n >= 10
      ? L(`${t} tens and ${o} ones is written ${n}.`, `${t} दहाई और ${o} इकाई को ${n} लिखते हैं।`)
      : L(`“${wordEn(n)}” is written ${n}.`, `“${wordHi(n)}” को ${n} लिखते हैं।`)],
  };
};

GEN.neighbour = (r, p) => {
  const max = p.max ?? 20, n = r.int(2, max - 1), mode = r.pick(p.modes ?? ['after', 'before', 'between']);
  if (mode === 'after') return {
    prompt: L(`What number comes just after ${n}?`, `${n} के ठीक बाद कौन-सी संख्या आती है?`), answer: A.int(n + 1),
    hints: [L('Just after means one more.', 'ठीक बाद का मतलब है एक ज़्यादा।')],
    steps: [L(`${n} + 1 = ${n + 1}.`, `${n} + 1 = ${n + 1}।`)],
  };
  if (mode === 'before') return {
    prompt: L(`What number comes just before ${n}?`, `${n} से ठीक पहले कौन-सी संख्या आती है?`), answer: A.int(n - 1),
    hints: [L('Just before means one less.', 'ठीक पहले का मतलब है एक कम।')],
    steps: [L(`${n} − 1 = ${n - 1}.`, `${n} − 1 = ${n - 1}।`)],
  };
  return {
    prompt: L(`What number comes between ${n - 1} and ${n + 1}?`, `${n - 1} और ${n + 1} के बीच कौन-सी संख्या आती है?`), answer: A.int(n),
    hints: [L(`Count: ${n - 1}, …, ${n + 1}.`, `गिनें: ${n - 1}, …, ${n + 1}।`)],
    steps: [L(`${n - 1} + 1 = ${n}, and ${n} + 1 = ${n + 1}.`, `${n - 1} + 1 = ${n}, और ${n} + 1 = ${n + 1}।`)],
  };
};

GEN.compare = (r, p) => {
  const lo = p.min ?? 1, hi = p.max ?? 20;
  const a = r.int(lo, hi);
  let b;
  const roll = r.next();
  if (roll < 0.15) b = a;
  else if (roll < 0.5 && a >= 10) {
    const ds = String(a).split(''), i = r.int(1, ds.length - 1);
    ds[i] = String((+ds[i] + r.int(1, 9)) % 10);
    b = Number(ds.join(''));
    if (b === a) b = a + 1;
  } else b = r.int(lo, hi);
  return {
    prompt: L('Which sign goes in the box?', 'खाने में कौन-सा चिह्न आएगा?'),
    big: `${fmt(a)}  ☐  ${fmt(b)}`,
    ...signChoice(a - b),
    hints: [L('The open side of > or < faces the bigger number.', '> या < का खुला मुँह बड़ी संख्या की ओर होता है।'),
      L('Compare from the left: first the number of digits, then the biggest place.', 'बाईं ओर से तुलना करें: पहले अंकों की गिनती, फिर सबसे बड़ा स्थान।')],
    steps: [compareStep(fmt(a), fmt(b), a - b)],
  };
};

GEN.placevalue = (r, p) => {
  const d = p.digits ?? 3;
  if (p.mode === 'tens') {
    const n = r.int(11, 99), t = Math.floor(n / 10), o = n % 10;
    return {
      prompt: L(`How many tens are in ${n}?`, `${n} में कितनी दहाइयाँ हैं?`),
      visual: { type: 'tens', tens: t, ones: o }, answer: A.int(t),
      hints: [L('Each bundle has 10 sticks. The loose sticks are ones.', 'हर गट्ठर में 10 तीलियाँ हैं। खुली तीलियाँ इकाई हैं।')],
      steps: [L(`${n} = ${t} tens and ${o} ones.`, `${n} = ${t} दहाई और ${o} इकाई।`)],
    };
  }
  // A number with distinct digits, so "the digit 7" means one place only.
  const pool = r.shuffle([0, 1, 2, 3, 4, 5, 6, 7, 8, 9]);
  if (pool[0] === 0) pool.push(pool.shift());
  const n = Number(pool.slice(0, d).join(''));
  if (p.mode === 'intl') {
    const right = L(fmtIntl(n));
    const { choices, answer } = mcq(r, right, [L(fmt(n)), L(fmtIntl(n * 10)), L(fmtIntl(Math.floor(n / 10)))]);
    return {
      prompt: L(`Which shows ${fmt(n)} in the international system?`, `${fmt(n)} को अंतरराष्ट्रीय पद्धति में कौन-सा विकल्प दिखाता है?`),
      choices, answer,
      hints: [L('The international system puts a comma after every 3 digits from the right.', 'अंतरराष्ट्रीय पद्धति में दाईं ओर से हर 3 अंकों के बाद अल्पविराम लगता है।')],
      steps: [L(`Group in threes from the right: ${fmtIntl(n)}.`, `दाईं ओर से तीन-तीन अंकों के समूह: ${fmtIntl(n)}।`)],
    };
  }
  const ds = digitsOf(n);
  const places = ds.map((x, i) => i).filter(i => ds[i] !== 0 && (i > 0 || d <= 2));
  const k = r.pick(places), dg = ds[k], v = dg * 10 ** k;
  return {
    prompt: L(`What is the place value of the digit ${dg} in ${fmt(n)}?`, `${fmt(n)} में अंक ${dg} का स्थानीय मान क्या है?`),
    answer: A.int(v),
    hints: [L('Name the places from the right: ones, tens, hundreds, thousands, …', 'दाईं ओर से स्थानों के नाम लें: इकाई, दहाई, सैकड़ा, हज़ार, …')],
    steps: [L(`${dg} is in the ${PLACE.en[k]} place.`, `${dg} ${PLACE.hi[k]} के स्थान पर है।`),
      L(`Its value is ${dg} × ${fmt(10 ** k)} = ${fmt(v)}.`, `इसका मान ${dg} × ${fmt(10 ** k)} = ${fmt(v)} है।`)],
  };
};

GEN.expand = (r, p) => {
  const n = nDigits(r, p.digits ?? 3);
  const parts = digitsOf(n).map((x, i) => x * 10 ** i).filter(Boolean).reverse();
  return {
    prompt: L('Write the number.', 'संख्या लिखें।'),
    big: `${parts.map(fmt).join(' + ')} = ?`,
    answer: A.int(n),
    hints: [L('Each part is one place: thousands, hundreds, tens and ones.', 'हर भाग एक स्थान है: हज़ार, सैकड़ा, दहाई और इकाई।'),
      L('If a place is missing, write 0 there.', 'अगर कोई स्थान नहीं है, तो वहाँ 0 लिखें।')],
    steps: [L(`Put the digits in their places: ${fmt(n)}.`, `अंकों को उनके स्थान पर लिखें: ${fmt(n)}।`)],
  };
};

GEN.pattern = (r, p) => {
  const s = r.pick(p.steps ?? [1, 2]), down = p.down && r.chance(0.4);
  const start = down ? r.int(s * 6, s * 6 + (p.start ?? 20)) : r.int(p.min ?? 1, p.start ?? 20);
  const seq = Array.from({ length: 5 }, (_, i) => start + (down ? -1 : 1) * s * i);
  const k = p.anywhere ? r.int(1, 4) : 4;
  const shown = seq.map((x, i) => (i === k ? '?' : fmt(x)));
  const known = k === 4 ? seq[3] : seq[k - 1];
  return {
    prompt: L('What number is missing?', 'कौन-सी संख्या छूट गई है?'),
    big: shown.join(',  '), answer: A.int(seq[k]),
    hints: [L(`Find how much it ${down ? 'goes down' : 'goes up'} each time.`, `हर बार कितना ${down ? 'घटता' : 'बढ़ता'} है, देखें।`)],
    steps: [L(`It ${down ? 'goes down' : 'goes up'} by ${s} each time.`, `हर बार ${s} ${down ? 'घटता' : 'बढ़ता'} है।`),
      L(`${known} ${down ? '−' : '+'} ${s} = ${seq[k]}.`, `${known} ${down ? '−' : '+'} ${s} = ${seq[k]}।`)],
  };
};

GEN.evenodd = (r, p) => {
  const n = r.int(p.min ?? 10, p.max ?? 99), even = n % 2 === 0;
  const { choices, answer } = mcq(r, even ? L('Even', 'सम') : L('Odd', 'विषम'), [even ? L('Odd', 'विषम') : L('Even', 'सम')], { shuffle: false });
  return {
    prompt: L(`Is ${n} even or odd?`, `${n} सम संख्या है या विषम?`), choices, answer,
    hints: [L('Look only at the ones digit.', 'केवल इकाई का अंक देखें।')],
    steps: [L(`The ones digit is ${n % 10}. Numbers ending in 0, 2, 4, 6 or 8 are even, so ${n} is ${even ? 'even' : 'odd'}.`,
      `इकाई का अंक ${n % 10} है। 0, 2, 4, 6 या 8 पर खत्म होने वाली संख्याएँ सम होती हैं, इसलिए ${n} ${even ? 'सम' : 'विषम'} है।`)],
  };
};

GEN.round = (r, p) => {
  const to = r.pick(p.to ?? [10]), n = nDigits(r, p.digits ?? 3);
  const ans = Math.round(n / to) * to, rem = n % to;
  return {
    prompt: L(`Round ${fmt(n)} to the nearest ${fmt(to)}.`, `${fmt(n)} को निकटतम ${fmt(to)} तक पूर्णांकित करें।`),
    answer: A.int(ans),
    hints: [L(`Which two multiples of ${fmt(to)} is it between?`, `यह ${fmt(to)} के किन दो गुणजों के बीच है?`),
      L('Halfway or more rounds up.', 'आधा या उससे ज़्यादा हो तो ऊपर की ओर जाएँ।')],
    steps: [L(`${fmt(n)} is between ${fmt(n - rem)} and ${fmt(n - rem + to)}.`, `${fmt(n)}, ${fmt(n - rem)} और ${fmt(n - rem + to)} के बीच है।`),
      L(`It is ${rem * 2 >= to ? 'halfway or closer to' : 'closer to'} ${fmt(ans)}, so it rounds to ${fmt(ans)}.`,
        `यह ${fmt(ans)} के ज़्यादा पास${rem * 2 === to ? ' (ठीक आधे पर)' : ''} है, इसलिए उत्तर ${fmt(ans)} है।`)],
  };
};

GEN.estimate = (r, p) => {
  if (p.op === '*') {
    const a = r.int(11, 99), b = r.int(11, 99), ra = Math.round(a / 10) * 10, rb = Math.round(b / 10) * 10;
    return {
      prompt: L(`Estimate ${a} × ${b} by rounding each number to the nearest ten.`, `हर संख्या को निकटतम दहाई तक पूर्णांकित करके ${a} × ${b} का अनुमान लगाएँ।`),
      answer: A.int(ra * rb),
      hints: [L(`${a} is about ${ra}.`, `${a} लगभग ${ra} है।`)],
      steps: [L(`${a} ≈ ${ra} and ${b} ≈ ${rb}.`, `${a} ≈ ${ra} और ${b} ≈ ${rb}।`), L(`${ra} × ${rb} = ${ra * rb}.`, `${ra} × ${rb} = ${ra * rb}।`)],
    };
  }
  const a = r.int(110, 989), b = r.int(110, 989), ra = Math.round(a / 100) * 100, rb = Math.round(b / 100) * 100;
  return {
    prompt: L(`Estimate ${a} + ${b} by rounding each number to the nearest hundred.`, `हर संख्या को निकटतम सैकड़े तक पूर्णांकित करके ${a} + ${b} का अनुमान लगाएँ।`),
    answer: A.int(ra + rb),
    hints: [L(`${a} is about ${ra}.`, `${a} लगभग ${ra} है।`)],
    steps: [L(`${a} ≈ ${ra} and ${b} ≈ ${rb}.`, `${a} ≈ ${ra} और ${b} ≈ ${rb}।`), L(`${ra} + ${rb} = ${ra + rb}.`, `${ra} + ${rb} = ${ra + rb}।`)],
  };
};

/* ---------- Addition and subtraction ---------- */
function columnsCarry(a, b) { const da = digitsOf(a), db = digitsOf(b); return da.some((x, i) => x + (db[i] ?? 0) >= 10); }
function columnsBorrow(a, b) { const da = digitsOf(a), db = digitsOf(b); return db.some((y, i) => da[i] < y); }

GEN.add = (r, p) => {
  let a, b;
  if (p.max) { a = r.int(1, p.max - 1); b = r.int(1, p.max - a); }
  else {
    for (let i = 0; i < 200; i++) {
      a = nDigits(r, p.digits); b = nDigits(r, p.digits2 ?? p.digits);
      if (p.carry === undefined || columnsCarry(a, b) === p.carry) break;
    }
  }
  const small = !!p.max;
  return {
    prompt: L('Add.', 'जोड़ें।'), big: `${a} + ${b} = ?`, answer: A.int(a + b),
    hints: small
      ? [L(`Start at ${Math.max(a, b)} and count on ${Math.min(a, b)} more.`, `${Math.max(a, b)} से शुरू करके ${Math.min(a, b)} और आगे गिनें।`)]
      : [L('Write the numbers one under the other. Add the ones first.', 'संख्याओं को एक के नीचे एक लिखें। पहले इकाई जोड़ें।'),
        L('When a column makes 10 or more, carry 1 to the next place.', 'जब किसी स्तंभ का जोड़ 10 या ज़्यादा हो, तो 1 हासिल अगले स्थान में ले जाएँ।')],
    steps: small ? [L(`${a} + ${b} = ${a + b}.`, `${a} + ${b} = ${a + b}।`)] : addSteps(a, b),
  };
};

GEN.sub = (r, p) => {
  let a, b;
  if (p.max) { a = r.int(2, p.max); b = r.int(1, a - 1); }
  else {
    for (let i = 0; i < 200; i++) {
      a = nDigits(r, p.digits); b = nDigits(r, p.digits2 ?? p.digits);
      if (b > a) [a, b] = [b, a];
      if (a === b) continue;
      if (p.borrow === undefined || columnsBorrow(a, b) === p.borrow) break;
    }
  }
  const small = !!p.max;
  return {
    prompt: L('Subtract.', 'घटाएँ।'), big: `${a} − ${b} = ?`, answer: A.int(a - b),
    hints: small
      ? [L(`Start at ${a} and count back ${b}. Or think: ${b} + ? = ${a}.`, `${a} से ${b} पीछे गिनें। या सोचें: ${b} + ? = ${a}।`)]
      : [L('Write the bigger number on top. Subtract the ones first.', 'बड़ी संख्या ऊपर लिखें। पहले इकाई घटाएँ।'),
        L('If the top digit is smaller, borrow 1 from the next place: it becomes 10 more.', 'अगर ऊपर का अंक छोटा है, तो अगले स्थान से 1 उधार लें: वह 10 ज़्यादा हो जाता है।')],
    steps: small ? [L(`${a} − ${b} = ${a - b}. Check: ${b} + ${a - b} = ${a}.`, `${a} − ${b} = ${a - b}। जाँच: ${b} + ${a - b} = ${a}।`)] : subSteps(a, b),
  };
};

const WORD = {
  '+': [
    (n, o, a, b) => L(`${n.en} has ${a} ${o.en} and gets ${b} more. How many ${o.en} does ${n.en} have now?`,
      `${n.hi} के पास ${a} ${o.hi} हैं। उसे ${b} और मिलते हैं। अब ${n.hi} के पास ${kitne(o)} ${o.hi} हैं?`),
    (n, o, a, b) => L(`A school library has ${a} Hindi books and ${b} English books. How many books does it have in all?`,
      `एक स्कूल पुस्तकालय में ${a} हिंदी और ${b} अंग्रेज़ी की किताबें हैं। कुल कितनी किताबें हैं?`),
  ],
  '-': [
    (n, o, a, b) => L(`${n.en} has ${a} ${o.en} and gives ${b} to a friend. How many ${o.en} are left?`,
      `${n.hi} के पास ${a} ${o.hi} हैं। वह ${b} अपने दोस्त को दे देता/देती है। ${kitne(o)} ${o.hi} ${o.f ? 'बचीं' : 'बचे'}?`),
    (n, o, a, b) => L(`A train has ${a} passengers. ${b} get off at a station. How many are still on the train?`,
      `एक रेलगाड़ी में ${a} यात्री हैं। एक स्टेशन पर ${b} यात्री उतर जाते हैं। अब रेलगाड़ी में कितने यात्री हैं?`),
  ],
  '*': [
    (n, o, a, b) => L(`One box holds ${a} ${o.en}. How many ${o.en} are in ${b} boxes?`,
      `एक डिब्बे में ${a} ${o.hi} ${o.f ? 'आती' : 'आते'} हैं। ${b} डिब्बों में ${kitne(o)} ${o.hi} ${o.f ? 'होंगी' : 'होंगे'}?`),
    (n, o, a, b) => L(`A bus ticket costs ₹${a}. How much do ${b} tickets cost?`, `बस के एक टिकट का दाम ₹${a} है। ${b} टिकटों का दाम कितना होगा?`),
  ],
  '/': [
    (n, o, N, d) => L(`${N} ${o.en} are shared equally among ${d} children. How many does each child get?`,
      `${N} ${o.hi} ${d} बच्चों में बराबर ${o.f ? 'बाँटी जाती' : 'बाँटे जाते'} हैं। हर बच्चे को ${kitne(o)} ${o.f ? 'मिलेंगी' : 'मिलेंगे'}?`),
    (n, o, N, d) => L(`${N} students sit in rows of ${d}. How many rows are there?`, `${N} विद्यार्थी ${d}-${d} की पंक्तियों में बैठते हैं। कितनी पंक्तियाँ बनेंगी?`),
  ],
};
const WORD_HINT = {
  '+': L('Putting together or getting more means add.', 'मिलाने या और मिलने का मतलब है जोड़ना।'),
  '-': L('Giving away, or getting off, means subtract.', 'दे देने या उतर जाने का मतलब है घटाना।'),
  '*': L('Many equal groups means multiply.', 'कई बराबर समूहों का मतलब है गुणा करना।'),
  '/': L('Sharing equally means divide.', 'बराबर बाँटने का मतलब है भाग देना।'),
};
GEN.word = (r, p) => {
  const op = r.pick(p.ops ?? ['+', '-']), d = p.digits ?? 2, n = r.pick(NAMES), o = r.pick(OBJS);
  let a, b, ans, sym;
  if (op === '+') { a = nDigits(r, d); b = nDigits(r, d); ans = a + b; sym = '+'; }
  else if (op === '-') { a = nDigits(r, d); b = nDigits(r, d); if (b > a) [a, b] = [b, a]; if (a === b) a += 1; ans = a - b; sym = '−'; }
  else if (op === '*') { a = nDigits(r, Math.max(1, d - 1)); b = r.int(2, 9); ans = a * b; sym = '×'; }
  else { b = r.int(2, 9); const q = r.int(Math.max(2, Math.ceil(10 ** (d - 1) / b)), Math.floor((10 ** d - 1) / b)); a = q * b; ans = q; sym = '÷'; }
  return {
    prompt: r.pick(WORD[op])(n, o, a, b), answer: A.int(ans),
    hints: [WORD_HINT[op], L(`Write it as: ${a} ${sym} ${b}.`, `इसे ऐसे लिखें: ${a} ${sym} ${b}।`)],
    steps: [L(`${a} ${sym} ${b} = ${ans}.`, `${a} ${sym} ${b} = ${ans}।`), L(`The answer is ${ans}.`, `उत्तर ${ans} है।`)],
  };
};

/* ---------- Multiplication and division ---------- */
GEN.mul = (r, p) => {
  let a, b;
  if (p.aDigits) { a = nDigits(r, p.aDigits); b = nDigits(r, p.bDigits ?? 1); if (b < 2) b = 2; }
  else { a = r.int(...(p.a ?? [2, 10])); b = r.int(...(p.b ?? [1, 10])); }
  const table = !p.aDigits;
  const multiples = table ? Array.from({ length: b }, (_, i) => a * (i + 1)) : [];
  return {
    prompt: L('Multiply.', 'गुणा करें।'), big: `${a} × ${b} = ?`, answer: A.int(a * b),
    hints: table
      ? [L(`Count in ${a}s, ${b} times.`, `${a}-${a} करके ${b} बार गिनें।`)]
      : [L('Break the bigger number into tens and ones (and hundreds), multiply each part, then add.', 'बड़ी संख्या को सैकड़ा, दहाई और इकाई में तोड़ें, हर भाग से गुणा करें, फिर जोड़ें।')],
    steps: table
      ? [L(`${multiples.join(', ')}.`, `${multiples.join(', ')}।`), L(`So ${a} × ${b} = ${a * b}.`, `इसलिए ${a} × ${b} = ${a * b}।`)]
      : mulSteps(a, b),
  };
};

GEN.groups = (r, p) => {
  const g = r.int(...(p.groups ?? [2, 5])), k = r.int(...(p.each ?? [2, 5]));
  return {
    prompt: L(`There are ${g} groups with ${k} in each. How many are there in all?`, `${g} समूह हैं, हर समूह में ${k} हैं। कुल कितने हैं?`),
    visual: { type: 'groups', groups: g, each: k }, answer: A.int(g * k),
    hints: [L(`Add ${k}, ${g} times.`, `${k} को ${g} बार जोड़ें।`)],
    steps: [L(`${Array(g).fill(k).join(' + ')} = ${g * k}.`, `${Array(g).fill(k).join(' + ')} = ${g * k}।`),
      L(`So ${g} × ${k} = ${g * k}.`, `इसलिए ${g} × ${k} = ${g * k}।`)],
  };
};

GEN.div = (r, p) => {
  let d, q, rem = 0, N;
  if (p.dividendDigits) {
    d = p.divisorDigits === 2 ? r.int(11, 39) : r.int(...(p.divisor ?? [2, 9]));
    if (p.remainder) rem = r.int(1, d - 1);
    const lo = Math.ceil((10 ** (p.dividendDigits - 1) - rem) / d), hi = Math.floor((10 ** p.dividendDigits - 1 - rem) / d);
    q = r.int(Math.max(lo, 2), hi);
  } else { d = r.int(...(p.divisor ?? [2, 10])); q = r.int(...(p.quotient ?? [1, 10])); }
  N = d * q + rem;
  const facts = !p.dividendDigits;
  const answer = rem || p.remainder
    ? A.multi([{ key: 'q', label: L('Quotient', 'भागफल'), spec: A.int(q) }, { key: 'r', label: L('Remainder', 'शेषफल'), spec: A.int(rem) }])
    : A.int(q);
  return {
    prompt: p.remainder ? L('Divide. Write the quotient and the remainder.', 'भाग दें। भागफल और शेषफल लिखें।') : L('Divide.', 'भाग दें।'),
    big: `${N} ÷ ${d} = ?`, answer,
    hints: facts
      ? [L(`Think: ${d} × ? = ${N}. Use the ${d} times table.`, `सोचें: ${d} × ? = ${N}। ${d} का पहाड़ा याद करें।`)]
      : [L('Divide from the left, one digit at a time.', 'बाईं ओर से एक-एक अंक लेकर भाग दें।'),
        L(`At each step ask: how many ${d}s fit?`, `हर कदम पर पूछें: इसमें ${d} कितनी बार आता है?`)],
    steps: [
      ...(facts ? [] : divSteps(N, d)),
      L(`${N} ÷ ${d} = ${q}${rem ? `, remainder ${rem}` : ''}.`, `${N} ÷ ${d} = ${q}${rem ? `, शेषफल ${rem}` : ''}।`),
      L(`Check: ${d} × ${q}${rem ? ` + ${rem}` : ''} = ${N}.`, `जाँच: ${d} × ${q}${rem ? ` + ${rem}` : ''} = ${N}।`),
    ],
  };
};

/* ---------- Factors and multiples ---------- */
GEN.multiple = (r, p) => {
  const k = r.int(3, 12), m = r.int(2, 12), right = k * m;
  const dis = [right + 1, right - 1, right + 2, right + Math.ceil(k / 2), right - Math.ceil(k / 2)].filter(x => x % k !== 0 && x > 0).map(x => L(String(x)));
  const { choices, answer } = mcq(r, L(String(right)), dis);
  return {
    prompt: L(`Which of these is a multiple of ${k}?`, `इनमें से कौन-सी संख्या ${k} का गुणज है?`), choices, answer,
    hints: [L(`A multiple of ${k} is in the ${k} times table.`, `${k} का गुणज ${k} के पहाड़े में आता है।`)],
    steps: [L(`${k} × ${m} = ${right}, so ${right} is a multiple of ${k}.`, `${k} × ${m} = ${right}, इसलिए ${right}, ${k} का गुणज है।`)],
  };
};

GEN.factor = (r, p) => {
  const N = r.pick([12, 18, 20, 24, 28, 30, 36, 40, 42, 45, 48, 54, 56, 60, 63, 72, 84, 90, 96]);
  const fs = [], non = [];
  for (let i = 2; i < N; i++) (N % i === 0 ? fs : non).push(i);
  const f = r.pick(fs);
  const { choices, answer } = mcq(r, L(String(f)), r.shuffle(non.filter(x => x < 20 || r.chance(0.2))).map(x => L(String(x))));
  return {
    prompt: L(`Which of these is a factor of ${N}?`, `इनमें से कौन-सी संख्या ${N} का गुणनखंड है?`), choices, answer,
    hints: [L(`A factor divides ${N} with nothing left over.`, `गुणनखंड ${N} को पूरा-पूरा बाँटता है, कुछ नहीं बचता।`)],
    steps: [L(`${N} ÷ ${f} = ${N / f} with nothing left over, so ${f} is a factor of ${N}.`, `${N} ÷ ${f} = ${N / f}, कुछ नहीं बचा, इसलिए ${f}, ${N} का गुणनखंड है।`)],
  };
};

const RULES = {
  2: L('A number is divisible by 2 if its last digit is 0, 2, 4, 6 or 8.', 'कोई संख्या 2 से विभाज्य है अगर उसका अंतिम अंक 0, 2, 4, 6 या 8 हो।'),
  3: L('A number is divisible by 3 if the sum of its digits is divisible by 3.', 'कोई संख्या 3 से विभाज्य है अगर उसके अंकों का योग 3 से विभाज्य हो।'),
  4: L('A number is divisible by 4 if its last two digits make a number divisible by 4.', 'कोई संख्या 4 से विभाज्य है अगर उसके अंतिम दो अंकों से बनी संख्या 4 से विभाज्य हो।'),
  5: L('A number is divisible by 5 if its last digit is 0 or 5.', 'कोई संख्या 5 से विभाज्य है अगर उसका अंतिम अंक 0 या 5 हो।'),
  9: L('A number is divisible by 9 if the sum of its digits is divisible by 9.', 'कोई संख्या 9 से विभाज्य है अगर उसके अंकों का योग 9 से विभाज्य हो।'),
  10: L('A number is divisible by 10 if its last digit is 0.', 'कोई संख्या 10 से विभाज्य है अगर उसका अंतिम अंक 0 हो।'),
};
GEN.divrule = (r, p) => {
  const k = r.pick(p.by ?? [2, 3, 4, 5, 9, 10]);
  const right = k * r.int(Math.ceil(100 / k), Math.floor(9999 / k));
  const dis = [];
  while (dis.length < 6) { const x = r.int(100, 9999); if (x % k) dis.push(L(String(x))); }
  const { choices, answer } = mcq(r, L(String(right)), dis);
  const sum = String(right).split('').reduce((s, c) => s + +c, 0);
  return {
    prompt: L(`Which number is divisible by ${k}?`, `कौन-सी संख्या ${k} से विभाज्य है?`), choices, answer,
    hints: [RULES[k]],
    steps: [k === 3 || k === 9
      ? L(`Digits of ${right} add up to ${sum}, and ${sum} is divisible by ${k}.`, `${right} के अंकों का योग ${sum} है, और ${sum}, ${k} से विभाज्य है।`)
      : L(`${right} ÷ ${k} = ${right / k} with nothing left over.`, `${right} ÷ ${k} = ${right / k}, कुछ नहीं बचा।`)],
  };
};

const PRIMES = [2, 3, 5, 7, 11, 13, 17, 19, 23, 29, 31, 37, 41, 43, 47, 53, 59, 61, 67, 71, 73, 79, 83, 89, 97];
const ODD_COMPOSITES = [9, 15, 21, 27, 33, 35, 39, 45, 49, 51, 57, 63, 65, 69, 77, 81, 87, 91, 93, 95];
GEN.prime = (r) => {
  const pr = r.pick(PRIMES.slice(3));
  const dis = r.shuffle(ODD_COMPOSITES).slice(0, 3);
  const { choices, answer } = mcq(r, L(String(pr)), dis.map(x => L(String(x))));
  const c = dis[0], f = primeFactors(c);
  return {
    prompt: L('Which of these is a prime number?', 'इनमें से कौन-सी अभाज्य संख्या है?'), choices, answer,
    hints: [L('A prime number has exactly two factors: 1 and itself.', 'अभाज्य संख्या के ठीक दो गुणनखंड होते हैं: 1 और वह खुद।'),
      L('Try dividing each number by 3, 5 and 7.', 'हर संख्या को 3, 5 और 7 से भाग देकर देखें।')],
    steps: [L(`${c} = ${f[0]} × ${c / f[0]}, so ${c} is not prime.`, `${c} = ${f[0]} × ${c / f[0]}, इसलिए ${c} अभाज्य नहीं है।`),
      L(`${pr} has only the factors 1 and ${pr}, so ${pr} is prime.`, `${pr} के गुणनखंड केवल 1 और ${pr} हैं, इसलिए ${pr} अभाज्य है।`)],
  };
};

GEN.hcf = (r) => {
  let g, x, y;
  do { g = r.int(2, 15); x = r.int(2, 9); y = r.int(2, 9); } while (x === y || gcd(x, y) !== 1);
  const a = g * x, b = g * y;
  return {
    prompt: L(`Find the HCF of ${a} and ${b}.`, `${a} और ${b} का म.स. (HCF) ज्ञात करें।`), answer: A.int(g),
    hints: [L('Write each number as a product of primes.', 'हर संख्या को अभाज्य गुणनखंडों के गुणनफल के रूप में लिखें।'),
      L('Multiply the primes that both have.', 'जो अभाज्य गुणनखंड दोनों में हैं, उन्हें गुणा करें।')],
    steps: [L(`${a} = ${primeFactors(a).join(' × ')}`), L(`${b} = ${primeFactors(b).join(' × ')}`),
      L(`The common part is ${primeFactors(g).join(' × ')} = ${g}, so the HCF is ${g}.`, `साझा भाग ${primeFactors(g).join(' × ')} = ${g} है, इसलिए म.स. ${g} है।`)],
  };
};

GEN.lcm = (r) => {
  let a, b;
  do { a = r.int(2, 18); b = r.int(2, 18); } while (a === b || a % b === 0 || b % a === 0 || lcm(a, b) > 200);
  const big = Math.max(a, b), small = Math.min(a, b), l = lcm(a, b);
  const list = []; for (let m = big; m <= l; m += big) list.push(m);
  return {
    prompt: L(`Find the LCM of ${a} and ${b}.`, `${a} और ${b} का ल.स. (LCM) ज्ञात करें।`), answer: A.int(l),
    hints: [L(`List the multiples of ${big} until you reach one that ${small} also divides.`, `${big} के गुणज लिखते जाएँ, जब तक ऐसा गुणज न मिले जिसे ${small} भी बाँटे।`)],
    steps: [L(`Multiples of ${big}: ${list.join(', ')}.`, `${big} के गुणज: ${list.join(', ')}।`),
      L(`${l} is the first one that ${small} divides, so the LCM is ${l}.`, `${l} पहला गुणज है जिसे ${small} बाँटता है, इसलिए ल.स. ${l} है।`)],
  };
};

/* ---------- Powers and roots ---------- */
GEN.power = (r, p) => {
  let base, e;
  do { base = r.int(2, 10); e = r.int(2, 6); } while (base ** e > 100000 || (base === 10 && e > 5));
  const v = base ** e;
  if (p.mode === 'asPower') return {
    prompt: L(`Write ${fmt(v)} as a power of ${base}.`, `${fmt(v)} को ${base} की घात के रूप में लिखें।`),
    big: `${fmt(v)} = ${base}^?`, answer: A.int(e),
    hints: [L(`Keep multiplying by ${base}: ${base}, ${base * base}, …`, `${base} से गुणा करते जाएँ: ${base}, ${base * base}, …`)],
    steps: [L(`${Array(e).fill(base).join(' × ')} = ${fmt(v)}, so ${fmt(v)} = ${base}${sup(e)}.`, `${Array(e).fill(base).join(' × ')} = ${fmt(v)}, इसलिए ${fmt(v)} = ${base}${sup(e)}।`)],
  };
  return {
    prompt: L('Find the value.', 'मान ज्ञात करें।'), big: `${base}${sup(e)} = ?`, answer: A.int(v),
    hints: [L(`${base}${sup(e)} means ${base} multiplied by itself ${e} times.`, `${base}${sup(e)} का मतलब है ${base} को ${e} बार आपस में गुणा करना।`)],
    steps: [L(`${Array(e).fill(base).join(' × ')} = ${fmt(v)}.`, `${Array(e).fill(base).join(' × ')} = ${fmt(v)}।`)],
  };
};

GEN.explaw = (r) => {
  const a = r.int(2, 9), m = r.int(2, 9), n = r.int(2, 6), mode = r.pick(['mul', 'div', 'pow', 'zero']);
  if (mode === 'zero') return {
    prompt: L('Find the value.', 'मान ज्ञात करें।'), big: `${a}${sup(m)} ÷ ${a}${sup(m)} = ${a}⁰ = ?`, answer: A.int(1),
    hints: [L('Any number divided by itself is 1.', 'कोई भी संख्या खुद से भाग देने पर 1 देती है।')],
    steps: [L(`${a}${sup(m)} ÷ ${a}${sup(m)} = ${a}${sup(m - m)} = 1.`, `${a}${sup(m)} ÷ ${a}${sup(m)} = ${a}${sup(0)} = 1।`)],
  };
  const big = mode === 'mul' ? `${a}${sup(m)} × ${a}${sup(n)} = ${a}^?` : mode === 'div' ? `${a}${sup(m + n)} ÷ ${a}${sup(n)} = ${a}^?` : `(${a}${sup(m)})${sup(n)} = ${a}^?`;
  const ans = mode === 'mul' ? m + n : mode === 'div' ? m : m * n;
  const law = {
    mul: L('When you multiply powers of the same base, add the exponents.', 'एक ही आधार की घातों का गुणा करते समय घातांक जोड़ें।'),
    div: L('When you divide powers of the same base, subtract the exponents.', 'एक ही आधार की घातों का भाग करते समय घातांक घटाएँ।'),
    pow: L('A power of a power: multiply the exponents.', 'घात की घात में घातांकों का गुणा करें।'),
  }[mode];
  const calc = mode === 'mul' ? `${m} + ${n} = ${ans}` : mode === 'div' ? `${m + n} − ${n} = ${ans}` : `${m} × ${n} = ${ans}`;
  return {
    prompt: L('Find the missing exponent.', 'छूटा हुआ घातांक ज्ञात करें।'), big, answer: A.int(ans), hints: [law],
    steps: [L(`${calc}, so the answer is ${a}${sup(ans)}.`, `${calc}, इसलिए उत्तर ${a}${sup(ans)} है।`)],
  };
};

GEN.negexp = (r, p) => {
  const mode = r.pick(p.modes ?? ['value', 'small', 'large']);
  if (mode === 'value') {
    const a = r.int(2, 5), n = r.int(1, 3);
    return {
      prompt: L('Find the value as a fraction.', 'मान भिन्न के रूप में ज्ञात करें।'), big: `${a}${sup(-n)} = ?`, answer: A.frac(new Frac(1, a ** n)),
      hints: [L(`A negative exponent means 1 divided by the power: ${a}${sup(-n)} = 1/${a}${sup(n)}.`, `ऋणात्मक घातांक का मतलब है 1 को घात से भाग: ${a}${sup(-n)} = 1/${a}${sup(n)}।`)],
      steps: [L(`${a}${sup(-n)} = 1/${a}${sup(n)} = 1/${a ** n}.`, `${a}${sup(-n)} = 1/${a}${sup(n)} = 1/${a ** n}।`)],
    };
  }
  const m1 = r.int(1, 9), m2 = r.int(1, 9), k = r.int(2, 6);
  const mant = `${m1}.${m2}`, scaled = m1 * 10 + m2;
  if (mode === 'small') {
    const text = dec(scaled, k + 1);   // e.g. 0.00045
    return {
      prompt: L(`Write ${text} in standard form.`, `${text} को मानक रूप में लिखें।`), big: `${text} = ${mant} × 10^?`, answer: A.int(-k),
      hints: [L('Count how many places the decimal point moves to the right to make a number between 1 and 10.', '1 और 10 के बीच की संख्या बनाने के लिए दशमलव बिंदु दाईं ओर कितने स्थान खिसकता है, गिनें।')],
      steps: [L(`The point moves ${k} places to the right, so the exponent is −${k}: ${mant} × 10${sup(-k)}.`, `बिंदु ${k} स्थान दाईं ओर खिसकता है, इसलिए घातांक −${k} है: ${mant} × 10${sup(-k)}।`)],
    };
  }
  const v = scaled * 10 ** (k - 1);
  return {
    prompt: L(`Write ${fmt(v)} in standard form.`, `${fmt(v)} को मानक रूप में लिखें।`), big: `${fmt(v)} = ${mant} × 10^?`, answer: A.int(k),
    hints: [L('Count how many places the decimal point moves to the left to make a number between 1 and 10.', '1 और 10 के बीच की संख्या बनाने के लिए दशमलव बिंदु बाईं ओर कितने स्थान खिसकता है, गिनें।')],
    steps: [L(`The point moves ${k} places to the left: ${mant} × 10${sup(k)}.`, `बिंदु ${k} स्थान बाईं ओर खिसकता है: ${mant} × 10${sup(k)}।`)],
  };
};

GEN.roots = (r, p) => {
  const mode = r.pick(p.modes ?? ['square']);
  if (mode === 'square') { const n = r.int(11, 30); return {
    prompt: L('Find the square.', 'वर्ग ज्ञात करें।'), big: `${n}² = ?`, answer: A.int(n * n),
    hints: [L(`${n}² = ${n} × ${n}.`, `${n}² = ${n} × ${n}।`)], steps: mulSteps(n, n) }; }
  if (mode === 'sqrt') { const n = r.int(11, 40); return {
    prompt: L('Find the square root.', 'वर्गमूल ज्ञात करें।'), big: `√${n * n} = ?`, answer: A.int(n),
    hints: [L(`Which number times itself makes ${n * n}? Its last digit gives a clue.`, `कौन-सी संख्या खुद से गुणा होकर ${n * n} बनाती है? अंतिम अंक से सुराग मिलता है।`),
      L(`${Math.floor(n / 10) * 10}² = ${(Math.floor(n / 10) * 10) ** 2}, so the root is a little more than ${Math.floor(n / 10) * 10}.`,
        `${Math.floor(n / 10) * 10}² = ${(Math.floor(n / 10) * 10) ** 2}, इसलिए मूल ${Math.floor(n / 10) * 10} से थोड़ा ज़्यादा है।`)],
    steps: [L(`${n} × ${n} = ${n * n}, so √${n * n} = ${n}.`, `${n} × ${n} = ${n * n}, इसलिए √${n * n} = ${n}।`)] }; }
  if (mode === 'cube') { const n = r.int(2, 12); return {
    prompt: L('Find the cube.', 'घन ज्ञात करें।'), big: `${n}³ = ?`, answer: A.int(n ** 3),
    hints: [L(`${n}³ = ${n} × ${n} × ${n}.`, `${n}³ = ${n} × ${n} × ${n}।`)],
    steps: [L(`${n} × ${n} = ${n * n}, and ${n * n} × ${n} = ${n ** 3}.`, `${n} × ${n} = ${n * n}, और ${n * n} × ${n} = ${n ** 3}।`)] }; }
  const n = r.int(2, 12);
  return {
    prompt: L('Find the cube root.', 'घनमूल ज्ञात करें।'), big: `∛${fmt(n ** 3)} = ?`, answer: A.int(n),
    hints: [L('Which number multiplied by itself three times gives this?', 'कौन-सी संख्या तीन बार आपस में गुणा होकर यह देती है?')],
    steps: [L(`${n} × ${n} × ${n} = ${n ** 3}, so the cube root is ${n}.`, `${n} × ${n} × ${n} = ${n ** 3}, इसलिए घनमूल ${n} है।`)],
  };
};

// Helpers for the other generator files (gen-*.js).
export { L, A, mcq, signChoice, compareStep, NAMES, OBJS, kitne, par, poly, pretty, primeFactors, isPrime, digitsOf, nDigits,
  mulSteps, divSteps, addSteps, subSteps, PLACE };
