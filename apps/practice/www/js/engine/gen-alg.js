// Generators for algebra and for data handling.
import { GEN, L, A, poly, pretty, par } from './gen.js';
import { Frac } from './num.js';

const VARS = ['x', 'y', 'a', 'm', 'n', 'p'];
const nz = (r, lo, hi) => { let v; do { v = r.int(lo, hi); } while (!v); return v; };

/* ---------- Algebra ---------- */
GEN.evalexpr = (r, p) => {
  if (p.context) {
    const k = r.int(2, 5), c = r.int(1, 3), n = r.int(4, 15);
    return {
      prompt: L(`A pattern of shapes made with matchsticks uses ${k}n + ${c} sticks for n shapes. How many sticks are needed for ${n} shapes?`,
        `तीलियों से बने आकारों के एक पैटर्न में n आकारों के लिए ${k}n + ${c} तीलियाँ लगती हैं। ${n} आकारों के लिए कितनी तीलियाँ लगेंगी?`),
      answer: A.int(k * n + c), hints: [L(`Put n = ${n} in ${k}n + ${c}.`, `${k}n + ${c} में n = ${n} रखें।`)],
      steps: [L(`${k} × ${n} + ${c} = ${k * n} + ${c} = ${k * n + c}.`, `${k} × ${n} + ${c} = ${k * n} + ${c} = ${k * n + c}।`)],
    };
  }
  const v = r.pick(['x', 'y', 'a']), x = p.neg ? nz(r, -6, 6) : r.int(2, 9), form = r.pick(['lin', 'lin', 'sq', 'bracket']);
  const a = r.int(2, 9), b = nz(r, -9, 9);
  let text, val, work;
  if (form === 'sq') { text = poly([[1, `${v}²`], [b, '']]); val = x * x + b; work = `${par(x)}² ${b < 0 ? '−' : '+'} ${Math.abs(b)} = ${x * x} ${b < 0 ? '−' : '+'} ${Math.abs(b)}`; }
  else if (form === 'bracket') { text = `${a}(${poly([[1, v], [b, '']])})`; val = a * (x + b); work = `${a} × (${par(x)} ${b < 0 ? '−' : '+'} ${Math.abs(b)}) = ${a} × ${x + b}`; }
  else { text = poly([[a, v], [b, '']]); val = a * x + b; work = `${a} × ${par(x)} ${b < 0 ? '−' : '+'} ${Math.abs(b)} = ${a * x} ${b < 0 ? '−' : '+'} ${Math.abs(b)}`; }
  return {
    prompt: L(`Find the value of ${pretty(text)} when ${v} = ${x}.`, `जब ${v} = ${x} हो, तो ${pretty(text)} का मान ज्ञात करें।`), answer: A.int(val),
    hints: [L(`Put ${x} in place of ${v}. Multiply before you add.`, `${v} की जगह ${x} रखें। जोड़ने से पहले गुणा करें।`)],
    steps: [L(`${work} = ${val}.`, `${work} = ${val}।`)],
  };
};

GEN.simplify = (r, p) => {
  const two = p.twoVars && r.chance(0.5), v = 'x', w = 'y';
  let a = nz(r, -6, 9), c = nz(r, -6, 9);
  if (a + c === 0) c += 1;
  const b = nz(r, -9, 9);
  let d = nz(r, -9, 9);
  if (two) {
    if (b + d === 0) d += 1;
    const shown = poly([[a, v], [b, w], [c, v], [d, w]]), ans = poly([[a + c, v], [b + d, w]]);
    return {
      prompt: L('Simplify by adding like terms.', 'समान पदों को जोड़कर सरल करें।'), big: pretty(shown), answer: A.expr(ans, 'expanded', 2),
      hints: [L('Like terms have the same letter. Add the x terms together and the y terms together.', 'समान पदों में एक ही अक्षर होता है। x वाले पद आपस में और y वाले पद आपस में जोड़ें।')],
      steps: [L(`x terms: ${a} + ${par(c)} = ${a + c}. y terms: ${b} + ${par(d)} = ${b + d}.`, `x वाले पद: ${a} + ${par(c)} = ${a + c}। y वाले पद: ${b} + ${par(d)} = ${b + d}।`), L(`= ${pretty(ans)}`)],
    };
  }
  const shown = poly([[a, v], [b, ''], [c, v], [d, '']]), ans = poly([[a + c, v], [b + d, '']]);
  return {
    prompt: L('Simplify by adding like terms.', 'समान पदों को जोड़कर सरल करें।'), big: pretty(shown), answer: A.expr(ans, 'expanded', b + d ? 2 : 1),
    hints: [L('Put the x terms together and the numbers together.', 'x वाले पद एक साथ और संख्याएँ एक साथ रखें।')],
    steps: [L(`x terms: ${a} + ${par(c)} = ${a + c}. Numbers: ${b} + ${par(d)} = ${b + d}.`, `x वाले पद: ${a} + ${par(c)} = ${a + c}। संख्याएँ: ${b} + ${par(d)} = ${b + d}।`), L(`= ${pretty(ans)}`)],
  };
};

GEN.lineq = (r, p) => {
  const type = r.pick(p.types ?? ['onestep']), v = r.pick(['x', 'y', 'm', 'n']);
  const x = type === 'onestep' ? r.int(1, 20) : nz(r, -9, 12);
  if (type === 'onestep') {
    const k = r.pick(['add', 'sub', 'mul', 'div']), a = r.int(2, 12);
    if (k === 'add') return { prompt: L(`Solve for ${v}.`, `${v} का मान ज्ञात करें।`), big: `${v} + ${a} = ${x + a}`, answer: A.int(x),
      hints: [L(`Take ${a} away from both sides.`, `दोनों ओर से ${a} घटाएँ।`)], steps: [L(`${v} = ${x + a} − ${a} = ${x}.`, `${v} = ${x + a} − ${a} = ${x}।`)] };
    if (k === 'sub') return { prompt: L(`Solve for ${v}.`, `${v} का मान ज्ञात करें।`), big: `${v} − ${a} = ${x}`, answer: A.int(x + a),
      hints: [L(`Add ${a} to both sides.`, `दोनों ओर ${a} जोड़ें।`)], steps: [L(`${v} = ${x} + ${a} = ${x + a}.`, `${v} = ${x} + ${a} = ${x + a}।`)] };
    if (k === 'mul') return { prompt: L(`Solve for ${v}.`, `${v} का मान ज्ञात करें।`), big: `${a}${v} = ${a * x}`, answer: A.int(x),
      hints: [L(`Divide both sides by ${a}.`, `दोनों ओर ${a} से भाग दें।`)], steps: [L(`${v} = ${a * x} ÷ ${a} = ${x}.`, `${v} = ${a * x} ÷ ${a} = ${x}।`)] };
    return { prompt: L(`Solve for ${v}.`, `${v} का मान ज्ञात करें।`), big: `${v}/${a} = ${x}`, answer: A.int(x * a),
      hints: [L(`Multiply both sides by ${a}.`, `दोनों ओर ${a} से गुणा करें।`)], steps: [L(`${v} = ${x} × ${a} = ${x * a}.`, `${v} = ${x} × ${a} = ${x * a}।`)] };
  }
  if (type === 'twostep') {
    const a = r.int(2, 9), b = nz(r, -15, 15), c = a * x + b;
    return {
      prompt: L(`Solve for ${v}.`, `${v} का मान ज्ञात करें।`), big: `${pretty(poly([[a, v], [b, '']]))} = ${c}`, answer: A.int(x),
      hints: [L(`First ${b > 0 ? `take ${b} away from` : `add ${-b} to`} both sides, then divide by ${a}.`, `पहले दोनों ओर ${b > 0 ? `से ${b} घटाएँ` : `${-b} जोड़ें`}, फिर ${a} से भाग दें।`)],
      steps: [L(`${a}${v} = ${c} ${b > 0 ? '−' : '+'} ${Math.abs(b)} = ${a * x}.`, `${a}${v} = ${c} ${b > 0 ? '−' : '+'} ${Math.abs(b)} = ${a * x}।`), L(`${v} = ${a * x} ÷ ${a} = ${x}.`, `${v} = ${a * x} ÷ ${a} = ${x}।`)],
    };
  }
  let a, c;
  do { a = r.int(2, 9); c = r.int(1, 8); } while (a === c);
  const b = nz(r, -12, 12), d = a * x + b - c * x;
  return {
    prompt: L(`Solve for ${v}.`, `${v} का मान ज्ञात करें।`), big: `${pretty(poly([[a, v], [b, '']]))} = ${pretty(poly([[c, v], [d, '']]))}`, answer: A.int(x),
    hints: [L(`Move the ${v} terms to one side and the numbers to the other.`, `${v} वाले पद एक ओर और संख्याएँ दूसरी ओर ले जाएँ।`)],
    steps: [L(`${a}${v} − ${c}${v} = ${d} − ${par(b)}`), L(`${a - c}${v} = ${d - b}`), L(`${v} = ${d - b} ÷ ${par(a - c)} = ${x}.`, `${v} = ${d - b} ÷ ${par(a - c)} = ${x}।`)],
  };
};

GEN.lineqword = (r) => {
  const kind = r.pick(['think', 'consec', 'age', 'rect']);
  if (kind === 'think') {
    const n = r.int(2, 20), a = r.int(2, 9), b = r.int(1, 20), c = n * a + b;
    return {
      prompt: L(`I think of a number. I multiply it by ${a} and add ${b}. The answer is ${c}. What is my number?`, `मैं एक संख्या सोचता हूँ। उसे ${a} से गुणा करके ${b} जोड़ता हूँ। उत्तर ${c} आता है। मेरी संख्या क्या है?`),
      answer: A.int(n), hints: [L(`Let the number be x. Then ${a}x + ${b} = ${c}.`, `मान लें संख्या x है। तब ${a}x + ${b} = ${c}।`)],
      steps: [L(`${a}x = ${c} − ${b} = ${c - b}.`, `${a}x = ${c} − ${b} = ${c - b}।`), L(`x = ${c - b} ÷ ${a} = ${n}.`, `x = ${c - b} ÷ ${a} = ${n}।`)],
    };
  }
  if (kind === 'consec') {
    const n = r.int(5, 60);
    return {
      prompt: L(`The sum of two consecutive numbers is ${2 * n + 1}. What is the smaller number?`, `दो क्रमागत संख्याओं का योग ${2 * n + 1} है। छोटी संख्या क्या है?`),
      answer: A.int(n), hints: [L('Let the numbers be x and x + 1.', 'मान लें संख्याएँ x और x + 1 हैं।')],
      steps: [L(`x + x + 1 = ${2 * n + 1}, so 2x = ${2 * n}.`, `x + x + 1 = ${2 * n + 1}, इसलिए 2x = ${2 * n}।`), L(`x = ${n}.`, `x = ${n}।`)],
    };
  }
  if (kind === 'age') {
    const s = r.int(4, 15), k = r.int(3, 5);
    return {
      prompt: L(`A mother is ${k} times as old as her son. Together their ages add up to ${s * (k + 1)} years. How old is the son?`, `एक माँ की उम्र उसके बेटे की उम्र की ${k} गुना है। दोनों की उम्र का योग ${s * (k + 1)} वर्ष है। बेटा कितने वर्ष का है?`),
      answer: A.int(s), hints: [L(`Let the son be x years old. The mother is ${k}x.`, `मान लें बेटा x वर्ष का है। माँ ${k}x वर्ष की है।`)],
      steps: [L(`x + ${k}x = ${s * (k + 1)}, so ${k + 1}x = ${s * (k + 1)}.`, `x + ${k}x = ${s * (k + 1)}, इसलिए ${k + 1}x = ${s * (k + 1)}।`), L(`x = ${s}.`, `x = ${s}।`)],
    };
  }
  const l = r.int(6, 30), b = r.int(2, l - 1);
  return {
    prompt: L(`The perimeter of a rectangle is ${2 * (l + b)} cm and its length is ${l} cm. What is its breadth?`, `एक आयत का परिमाप ${2 * (l + b)} सेमी और लंबाई ${l} सेमी है। उसकी चौड़ाई कितनी है?`),
    answer: A.int(b), hints: [L(`Let the breadth be x. Then 2(${l} + x) = ${2 * (l + b)}.`, `मान लें चौड़ाई x है। तब 2(${l} + x) = ${2 * (l + b)}।`)],
    steps: [L(`${l} + x = ${l + b}, so x = ${b} cm.`, `${l} + x = ${l + b}, इसलिए x = ${b} सेमी।`)],
  };
};

GEN.expandexpr = (r, p) => {
  const v = 'x', type = r.pick(p.types ?? ['mono', 'binom']);
  if (type === 'mono') {
    const a = nz(r, -6, 7), b = r.int(1, 6), c = nz(r, -9, 9);
    const shown = `${a === 1 ? '' : a === -1 ? '-' : a}${v}(${poly([[b, v], [c, '']])})`, ans = poly([[a * b, `${v}²`], [a * c, v]]);
    return {
      prompt: L('Expand.', 'प्रसार करें (कोष्ठक खोलें)।'), big: pretty(shown), answer: A.expr(ans, 'expanded', 2),
      hints: [L(`Multiply ${a}${v} by each term inside the bracket.`, `${a}${v} को कोष्ठक के हर पद से गुणा करें।`)],
      steps: [L(`${a}${v} × ${b}${v} = ${a * b}${v}², and ${a}${v} × ${par(c)} = ${a * c}${v}.`, `${a}${v} × ${b}${v} = ${a * b}${v}², और ${a}${v} × ${par(c)} = ${a * c}${v}।`), L(`= ${pretty(ans)}`)],
    };
  }
  const a = nz(r, -9, 9), b = nz(r, -9, 9), ans = poly([[1, `${v}²`], [a + b, v], [a * b, '']]);
  return {
    prompt: L('Expand.', 'प्रसार करें (कोष्ठक खोलें)।'), big: pretty(`(${poly([[1, v], [a, '']])})(${poly([[1, v], [b, '']])})`), answer: A.expr(ans, 'expanded', 3),
    hints: [L('Multiply each term of the first bracket by each term of the second.', 'पहले कोष्ठक के हर पद को दूसरे कोष्ठक के हर पद से गुणा करें।')],
    steps: [L(`${v}² + ${par(b)}${v} + ${par(a)}${v} + ${par(a)} × ${par(b)}`), L(`= ${pretty(ans)}`)],
  };
};

GEN.identity = (r) => {
  const v = r.pick(['x', 'a', 'y']), a = r.int(1, 9), kind = r.pick(['plus', 'minus', 'diff', 'coef']);
  let shown, ans, rule;
  if (kind === 'plus') { shown = `(${v} + ${a})²`; ans = poly([[1, `${v}²`], [2 * a, v], [a * a, '']]); rule = L('(a + b)² = a² + 2ab + b²'); }
  else if (kind === 'minus') { shown = `(${v} - ${a})²`; ans = poly([[1, `${v}²`], [-2 * a, v], [a * a, '']]); rule = L('(a − b)² = a² − 2ab + b²'); }
  else if (kind === 'diff') { shown = `(${v} + ${a})(${v} - ${a})`; ans = poly([[1, `${v}²`], [-a * a, '']]); rule = L('(a + b)(a − b) = a² − b²'); }
  else { const k = r.int(2, 5); shown = `(${k}${v} + ${a})²`; ans = poly([[k * k, `${v}²`], [2 * k * a, v], [a * a, '']]); rule = L('(a + b)² = a² + 2ab + b²'); }
  return {
    prompt: L('Expand using an identity.', 'सर्वसमिका का उपयोग करके प्रसार करें।'), big: pretty(shown), answer: A.expr(ans, 'expanded', 3),
    hints: [rule], steps: [rule, L(`= ${pretty(ans)}`)],
  };
};

GEN.factorise = (r) => {
  const v = 'x', kind = r.pick(['common', 'quad', 'diff']);
  if (kind === 'common') {
    let k, b, c;
    do { k = r.int(2, 9); b = r.int(1, 9); c = nz(r, -9, 9); } while (gcdN(b, Math.abs(c)) !== 1);
    const ans = `${k}(${poly([[b, v], [c, '']])})`;
    return {
      prompt: L('Factorise.', 'गुणनखंड करें।'), big: pretty(poly([[k * b, v], [k * c, '']])), answer: A.expr(ans, 'factored'),
      hints: [L('Take out the biggest common factor of both terms.', 'दोनों पदों का सबसे बड़ा साझा गुणनखंड बाहर निकालें।')],
      steps: [L(`Both terms are divisible by ${k}: ${pretty(ans)}.`, `दोनों पद ${k} से विभाज्य हैं: ${pretty(ans)}।`)],
    };
  }
  if (kind === 'diff') {
    const a = r.int(1, 12), ans = `(${v} + ${a})(${v} - ${a})`;
    return {
      prompt: L('Factorise.', 'गुणनखंड करें।'), big: pretty(poly([[1, `${v}²`], [-a * a, '']])), answer: A.expr(ans, 'factored'),
      hints: [L('a² − b² = (a + b)(a − b).')], steps: [L(`${v}² − ${a * a} = ${v}² − ${a}² = ${pretty(ans)}.`, `${v}² − ${a * a} = ${v}² − ${a}² = ${pretty(ans)}।`)],
    };
  }
  const p1 = nz(r, -8, 9), q1 = nz(r, -8, 9), ans = `(${poly([[1, v], [p1, '']])})(${poly([[1, v], [q1, '']])})`;
  return {
    prompt: L('Factorise.', 'गुणनखंड करें।'), big: pretty(poly([[1, `${v}²`], [p1 + q1, v], [p1 * q1, '']])), answer: A.expr(ans, 'factored'),
    hints: [L(`Find two numbers that multiply to ${p1 * q1} and add to ${p1 + q1}.`, `ऐसी दो संख्याएँ ढूँढें जिनका गुणनफल ${p1 * q1} और योग ${p1 + q1} हो।`)],
    steps: [L(`${par(p1)} × ${par(q1)} = ${p1 * q1} and ${par(p1)} + ${par(q1)} = ${p1 + q1}.`, `${par(p1)} × ${par(q1)} = ${p1 * q1} और ${par(p1)} + ${par(q1)} = ${p1 + q1}।`), L(`So it is ${pretty(ans)}.`, `इसलिए उत्तर ${pretty(ans)} है।`)],
  };
};
function gcdN(a, b) { while (b) [a, b] = [b, a % b]; return a; }

/* ---------- Data handling ---------- */
GEN.mean = (r) => {
  const m = r.int(10, 60), dev = [r.int(-8, 8), r.int(-8, 8), r.int(-8, 8), r.int(-8, 8)];
  const last = -dev.reduce((s, x) => s + x, 0);
  const vals = r.shuffle([...dev, last].map(d => m + d));
  if (vals.some(x => x <= 0)) return GEN.mean(r);
  const ctx = r.pick([L('runs scored in 5 matches', '5 मैचों में बनाए गए रन'), L('marks in 5 tests', '5 परीक्षाओं के अंक'), L('mangoes picked on 5 days', '5 दिनों में तोड़े गए आम')]);
  const sum = vals.reduce((s, x) => s + x, 0);
  return {
    prompt: L(`These are the ${ctx.en}: ${vals.join(', ')}. What is the mean?`, `ये ${ctx.hi} हैं: ${vals.join(', ')}। माध्य (औसत) क्या है?`), answer: A.int(m),
    hints: [L('Mean = sum of the values ÷ how many values.', 'माध्य = सभी मानों का योग ÷ मानों की संख्या।')],
    steps: [L(`${vals.join(' + ')} = ${sum}.`, `${vals.join(' + ')} = ${sum}।`), L(`${sum} ÷ 5 = ${m}.`, `${sum} ÷ 5 = ${m}।`)],
  };
};

GEN.medianmode = (r) => {
  if (r.chance(0.5)) {
    const vals = r.shuffle(Array.from({ length: 7 }, () => r.int(10, 60)));
    const sorted = [...vals].sort((a, b) => a - b), med = sorted[3];
    return {
      prompt: L(`Find the median of: ${vals.join(', ')}.`, `इनकी माध्यिका ज्ञात करें: ${vals.join(', ')}।`), answer: A.int(med),
      hints: [L('Put the numbers in order. The median is the one in the middle.', 'संख्याओं को क्रम में लगाएँ। बीच वाली संख्या माध्यिका है।')],
      steps: [L(`In order: ${sorted.join(', ')}.`, `क्रम में: ${sorted.join(', ')}।`), L(`The 4th of 7 numbers is in the middle: ${med}.`, `7 संख्याओं में चौथी बीच में है: ${med}।`)],
    };
  }
  const mode = r.int(1, 20), others = [];
  while (others.length < 5) { const x = r.int(1, 20); if (x !== mode && !others.includes(x)) others.push(x); }
  const vals = r.shuffle([mode, mode, mode, ...others, others[0]]);
  return {
    prompt: L(`Find the mode of: ${vals.join(', ')}.`, `इनका बहुलक ज्ञात करें: ${vals.join(', ')}।`), answer: A.int(mode),
    hints: [L('The mode is the value that comes most often.', 'बहुलक वह मान है जो सबसे ज़्यादा बार आता है।')],
    steps: [L(`${mode} comes 3 times, more than any other, so the mode is ${mode}.`, `${mode} तीन बार आता है, बाकी सबसे ज़्यादा, इसलिए बहुलक ${mode} है।`)],
  };
};

const CATS = [
  { labels: [L('Mango', 'आम'), L('Banana', 'केला'), L('Guava', 'अमरूद'), L('Orange', 'संतरा')],
    en: ['mangoes', 'bananas', 'guavas', 'oranges'],
    value: (x) => L(`How many students like ${x.en} best?`, `कितने विद्यार्थियों को ${x.hi} सबसे ज़्यादा पसंद है?`),
    diff: (x, y) => L(`How many more students like ${x.en} best than ${y.en}?`, `${x.hi} पसंद करने वाले विद्यार्थी ${y.hi} पसंद करने वालों से कितने ज़्यादा हैं?`) },
  { labels: [L('Bus', 'बस'), L('Cycle', 'साइकिल'), L('On foot', 'पैदल'), L('Auto', 'ऑटो')],
    en: ['by bus', 'by cycle', 'on foot', 'by auto'],
    value: (x) => L(`How many students come to school ${x.en}?`, `कितने विद्यार्थी ${x.hi} स्कूल आते हैं?`),
    diff: (x, y) => L(`How many more students come to school ${x.en} than ${y.en}?`, `${x.hi} आने वाले विद्यार्थी ${y.hi} आने वालों से कितने ज़्यादा हैं?`) },
  { labels: [L('Kabaddi', 'कबड्डी'), L('Cricket', 'क्रिकेट'), L('Kho-kho', 'खो-खो'), L('Football', 'फ़ुटबॉल')],
    en: ['kabaddi', 'cricket', 'kho-kho', 'football'],
    value: (x) => L(`How many students play ${x.en}?`, `कितने विद्यार्थी ${x.hi} खेलते हैं?`),
    diff: (x, y) => L(`How many more students play ${x.en} than ${y.en}?`, `${x.hi} खेलने वाले विद्यार्थी ${y.hi} खेलने वालों से कितने ज़्यादा हैं?`) },
];
GEN.barchart = (r, p) => {
  const cat = r.pick(CATS), labels = cat.labels, scale = r.pick(p.scales ?? [1]), max = p.max ?? 10;
  const values = r.distinct(4, 1, max).map(v => v * scale);
  const ask = r.pick(p.asks ?? ['value']);
  const i = r.int(0, 3);
  let j; do { j = r.int(0, 3); } while (j === i);
  const phrase = k => ({ en: cat.en[k], hi: cat === CATS[1] ? (k === 2 ? 'पैदल' : `${labels[k].hi} से`) : labels[k].hi });
  const unit = L('Number of students', 'विद्यार्थियों की संख्या');
  const base = { visual: { type: 'bars', labels, values, unit } };
  const note = scale > 1 ? [L(`Read the scale on the left carefully: the lines go up in steps.`, 'बाईं ओर का पैमाना ध्यान से पढ़ें: रेखाएँ कदमों में बढ़ती हैं।')] : [];
  if (ask === 'diff') {
    const [hi, lo] = values[i] >= values[j] ? [i, j] : [j, i];
    return {
      ...base, prompt: cat.diff(phrase(hi), phrase(lo)), answer: A.int(values[hi] - values[lo]),
      hints: [L('Read both bars, then subtract.', 'दोनों बार पढ़ें, फिर घटाएँ।'), ...note],
      steps: [L(`${labels[hi].en}: ${values[hi]}, ${labels[lo].en}: ${values[lo]}.`, `${labels[hi].hi}: ${values[hi]}, ${labels[lo].hi}: ${values[lo]}।`),
        L(`${values[hi]} − ${values[lo]} = ${values[hi] - values[lo]}.`, `${values[hi]} − ${values[lo]} = ${values[hi] - values[lo]}।`)],
    };
  }
  if (ask === 'total') {
    const tot = values.reduce((s, x) => s + x, 0);
    return {
      ...base, prompt: L('How many students are shown in the chart in all?', 'चार्ट में कुल कितने विद्यार्थी दिखाए गए हैं?'), answer: A.int(tot),
      hints: [L('Read every bar and add.', 'हर बार पढ़ें और जोड़ें।'), ...note],
      steps: [L(`${values.join(' + ')} = ${tot}.`, `${values.join(' + ')} = ${tot}।`)],
    };
  }
  return {
    ...base, prompt: cat.value(phrase(i)), answer: A.int(values[i]),
    hints: [L('Find the bar, then read across to the numbers on the left.', 'बार ढूँढें, फिर बाईं ओर की संख्याओं तक सीधा पढ़ें।'), ...note],
    steps: [L(`The ${labels[i].en} bar reaches ${values[i]}.`, `${labels[i].hi} वाला बार ${values[i]} तक जाता है।`)],
  };
};

GEN.prob = (r) => {
  if (r.chance(0.5)) {
    const red = r.int(1, 9), blue = r.int(1, 9), f = new Frac(red, red + blue);
    return {
      prompt: L(`A bag has ${red} red and ${blue} blue balls. One ball is taken out without looking. What is the probability that it is red?`,
        `एक थैले में ${red} लाल और ${blue} नीली गेंदें हैं। बिना देखे एक गेंद निकाली जाती है। उसके लाल होने की प्रायिकता क्या है?`),
      answer: A.frac(f), hints: [L('Probability = favourable outcomes ÷ all outcomes.', 'प्रायिकता = अनुकूल परिणाम ÷ कुल परिणाम।')],
      steps: [L(`${red} red out of ${red + blue} balls: ${red}/${red + blue}${f.toString() !== `${red}/${red + blue}` ? ` = ${f}` : ''}.`, `${red + blue} गेंदों में से ${red} लाल: ${red}/${red + blue}${f.toString() !== `${red}/${red + blue}` ? ` = ${f}` : ''}।`)],
    };
  }
  const evs = [[L('an even number', 'सम संख्या'), 3], [L('a number greater than 4', '4 से बड़ी संख्या'), 2], [L('a 6', '6'), 1], [L('a number less than 3', '3 से छोटी संख्या'), 2], [L('an odd number', 'विषम संख्या'), 3]];
  const [ev, k] = r.pick(evs), f = new Frac(k, 6);
  return {
    prompt: L(`A die is rolled once. What is the probability of getting ${ev.en}?`, `एक पासा एक बार फेंका जाता है। ${ev.hi} आने की प्रायिकता क्या है?`),
    answer: A.frac(f), hints: [L('A die has 6 faces: 1, 2, 3, 4, 5, 6.', 'पासे के 6 फलक हैं: 1, 2, 3, 4, 5, 6।')],
    steps: [L(`${k} of the 6 faces work: ${k}/6${f.toString() !== `${k}/6` ? ` = ${f}` : ''}.`, `6 में से ${k} फलक अनुकूल हैं: ${k}/6${f.toString() !== `${k}/6` ? ` = ${f}` : ''}।`)],
  };
};

GEN.pie = (r) => {
  if (r.chance(0.5)) {
    const pc = r.pick([10, 20, 25, 30, 40, 50, 5, 15, 35, 45]);
    return {
      prompt: L(`In a pie chart, one group is ${pc}% of the total. What is its central angle?`, `एक पाई चार्ट में एक समूह कुल का ${pc}% है। उसका केंद्रीय कोण कितना है?`),
      answer: A.int(360 * pc / 100), hints: [L('The whole circle is 360°.', 'पूरा वृत्त 360° का होता है।')],
      steps: [L(`${pc}/100 × 360° = ${360 * pc / 100}°.`, `${pc}/100 × 360° = ${360 * pc / 100}°।`)],
    };
  }
  const total = r.pick([36, 60, 72, 90, 120, 180]);
  const parts = []; for (let i = 1; i < total; i++) if (total % i === 0 && (360 * i) % total === 0) parts.push(i);
  const part = r.pick(parts.filter(x => x < total));
  return {
    prompt: L(`${total} students were asked about their favourite game. ${part} chose kabaddi. What central angle does kabaddi get in a pie chart?`,
      `${total} विद्यार्थियों से उनका पसंदीदा खेल पूछा गया। ${part} ने कबड्डी चुनी। पाई चार्ट में कबड्डी का केंद्रीय कोण कितना होगा?`),
    answer: A.int(360 * part / total), hints: [L('Central angle = part ÷ total × 360°.', 'केंद्रीय कोण = भाग ÷ कुल × 360°।')],
    steps: [L(`${part}/${total} × 360° = ${360 * part / total}°.`, `${part}/${total} × 360° = ${360 * part / total}°।`)],
  };
};
