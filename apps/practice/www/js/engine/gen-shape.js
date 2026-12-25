// Generators for money, time, measurement, shapes, angles and mensuration.
import { GEN, L, A, mcq, NAMES, mulSteps } from './gen.js';
import { dec } from './num.js';

const tt = (h, m) => `${h}:${String(m).padStart(2, '0')}`;

/* ---------- Money ---------- */
GEN.money = (r, p) => {
  const mode = r.pick(p.modes ?? ['count']), n = r.pick(NAMES);
  if (mode === 'count') {
    const denoms = (p.max ?? 20) <= 20 ? [1, 2, 5, 10] : [1, 2, 5, 10, 20, 50];
    const items = [];
    let total = 0;
    const k = r.int(2, 5);
    for (let i = 0; i < k; i++) {
      const v = r.pick(denoms.filter(x => total + x <= (p.max ?? 20)));
      if (!v) break;
      items.push(v); total += v;
    }
    items.sort((a, b) => b - a);
    return {
      prompt: L('How much money is this?', 'यह कितने रुपये हैं?'), visual: { type: 'money', items }, answer: A.int(total),
      hints: [L('Start with the biggest note or coin, then count on.', 'सबसे बड़े नोट या सिक्के से शुरू करें, फिर आगे गिनें।')],
      steps: [L(`₹${items.join(' + ₹')} = ₹${total}.`, `₹${items.join(' + ₹')} = ₹${total}।`)],
    };
  }
  if (mode === 'add') {
    const a = r.int(5, (p.max ?? 100) / 2), b = r.int(5, (p.max ?? 100) / 2);
    return {
      prompt: L(`A pencil box costs ₹${a} and a ruler costs ₹${b}. How much do they cost together?`, `एक पेंसिल बॉक्स ₹${a} का और एक स्केल ₹${b} का है। दोनों कुल कितने रुपये के हैं?`),
      answer: A.int(a + b), hints: [L('Together means add.', 'कुल का मतलब है जोड़ना।')],
      steps: [L(`₹${a} + ₹${b} = ₹${a + b}.`, `₹${a} + ₹${b} = ₹${a + b}।`)],
    };
  }
  if (mode === 'change') {
    const paid = r.pick([50, 100, 200, 500].filter(x => x <= (p.max ?? 500))), c = r.int(Math.ceil(paid / 5), paid - 1);
    return {
      prompt: L(`You buy a notebook for ₹${c} and pay with a ₹${paid} note. How much change do you get?`, `आप ₹${c} की एक कॉपी खरीदते हैं और ₹${paid} का नोट देते हैं। आपको कितने रुपये वापस मिलेंगे?`),
      answer: A.int(paid - c), hints: [L('Change = money paid − price.', 'वापसी = दिए गए रुपये − दाम।')],
      steps: [L(`₹${paid} − ₹${c} = ₹${paid - c}.`, `₹${paid} − ₹${c} = ₹${paid - c}।`)],
    };
  }
  if (mode === 'paise') {
    const R = r.int(1, 20), P = r.pick([0, 25, 50, 75, 10, 5]);
    return {
      prompt: P ? L(`How many paise are in ₹${R} and ${P} paise?`, `₹${R} और ${P} पैसे में कितने पैसे होते हैं?`) : L(`How many paise are in ₹${R}?`, `₹${R} में कितने पैसे होते हैं?`),
      answer: A.int(R * 100 + P), hints: [L('₹1 = 100 paise.', '₹1 = 100 पैसे।')],
      steps: [L(`${R} × 100 = ${R * 100}${P ? `, and ${R * 100} + ${P} = ${R * 100 + P}` : ''} paise.`, `${R} × 100 = ${R * 100}${P ? `, और ${R * 100} + ${P} = ${R * 100 + P}` : ''} पैसे।`)],
    };
  }
  if (mode === 'bill') {
    const x = r.int(8, 45), q = r.int(2, 9), y = r.int(5, 30);
    return {
      prompt: L(`A notebook costs ₹${x}. ${n.en} buys ${q} notebooks and one pen for ₹${y}. How much does ${n.en} pay?`,
        `एक कॉपी ₹${x} की है। ${n.hi} ${q} कॉपियाँ और ₹${y} का एक पेन खरीदती/खरीदता है। कुल कितने रुपये देने होंगे?`),
      answer: A.int(x * q + y),
      hints: [L('First find the cost of the notebooks, then add the pen.', 'पहले कॉपियों का दाम निकालें, फिर पेन का दाम जोड़ें।')],
      steps: [L(`${q} × ₹${x} = ₹${q * x}.`, `${q} × ₹${x} = ₹${q * x}।`), L(`₹${q * x} + ₹${y} = ₹${q * x + y}.`, `₹${q * x} + ₹${y} = ₹${q * x + y}।`)],
    };
  }
  // dec: rupees and paise with a decimal point
  const R = r.int(1, 99), P = r.int(1, 19) * 5;
  return {
    prompt: L(`Write ₹${R} and ${P} paise in rupees, using a decimal point.`, `₹${R} और ${P} पैसे को दशमलव बिंदु लगाकर रुपयों में लिखें।`),
    answer: A.dec(R + P / 100),
    hints: [L('100 paise = ₹1, so 1 paisa = ₹0.01.', '100 पैसे = ₹1, इसलिए 1 पैसा = ₹0.01।'), L('Paise always take two places after the point.', 'पैसे हमेशा बिंदु के बाद दो स्थान लेते हैं।')],
    steps: [L(`${P} paise = ₹${dec(P, 2)}. So the amount is ₹${dec(R * 100 + P, 2)}.`, `${P} पैसे = ₹${dec(P, 2)}। इसलिए राशि ₹${dec(R * 100 + P, 2)} है।`)],
  };
};

/* ---------- Time ---------- */
GEN.clock = (r, p) => {
  const step = p.step ?? 60, h = r.int(1, 12), m = step >= 60 ? 0 : step * r.int(0, 60 / step - 1);
  const pos = m / 5 || 12;
  return {
    prompt: L('What time does the clock show?', 'घड़ी में क्या समय हो रहा है?'), visual: { type: 'clock', h, m }, answer: A.time(h, m),
    hints: [L('The short hand shows the hour. The long hand shows the minutes.', 'छोटी सुई घंटा बताती है। लंबी सुई मिनट बताती है।'),
      L('For the long hand, each number on the clock is 5 minutes.', 'लंबी सुई के लिए घड़ी का हर अंक 5 मिनट है।')],
    steps: [L(`The short hand is ${m ? `just past ${h}` : `at ${h}`}, so the hour is ${h}.`, `छोटी सुई ${h} ${m ? 'से थोड़ा आगे' : 'पर'} है, इसलिए घंटा ${h} है।`),
      L(`The long hand is at ${pos}: ${m} minutes. The time is ${tt(h, m)}.`, `लंबी सुई ${pos} पर है: ${m} मिनट। समय ${tt(h, m)} है।`)],
  };
};

GEN.elapsed = (r, p) => {
  const h = r.int(7, 10), m = 5 * r.int(0, 11), dur = 5 * r.int(4, 19);
  const endT = h * 60 + m + dur, eh = Math.floor(endT / 60), em = endT % 60, eh12 = ((eh - 1) % 12) + 1;
  const toHour = 60 - m;
  if (r.pick(p.modes ?? ['end', 'dur']) === 'end') return {
    prompt: L(`A class starts at ${tt(h, m)} and lasts ${dur} minutes. At what time does it end?`, `एक कक्षा ${tt(h, m)} पर शुरू होती है और ${dur} मिनट चलती है। वह कितने बजे खत्म होगी?`),
    answer: A.time(eh12, em),
    hints: [L('Count on to the next full hour first, then add the rest.', 'पहले अगले पूरे घंटे तक आगे गिनें, फिर बचे मिनट जोड़ें।')],
    steps: dur >= toHour && m
      ? [L(`From ${tt(h, m)} to ${tt(h + 1, 0)} is ${toHour} minutes.`, `${tt(h, m)} से ${tt(h + 1, 0)} तक ${toHour} मिनट हैं।`),
        L(`${dur} − ${toHour} = ${dur - toHour} minutes more, so it ends at ${tt(eh12, em)}.`, `${dur} − ${toHour} = ${dur - toHour} मिनट और, इसलिए यह ${tt(eh12, em)} पर खत्म होगी।`)]
      : [L(`${tt(h, m)} + ${dur} minutes = ${tt(eh12, em)}.`, `${tt(h, m)} + ${dur} मिनट = ${tt(eh12, em)}।`)],
  };
  return {
    prompt: L(`A train leaves at ${tt(h, m)} and arrives at ${tt(eh12, em)}. How many minutes is the journey?`, `एक रेलगाड़ी ${tt(h, m)} पर चलती है और ${tt(eh12, em)} पर पहुँचती है। यात्रा कितने मिनट की है?`),
    answer: A.int(dur),
    hints: [L('Count on to the next full hour first.', 'पहले अगले पूरे घंटे तक आगे गिनें।')],
    steps: dur >= toHour && m
      ? [L(`From ${tt(h, m)} to ${tt(h + 1, 0)} is ${toHour} minutes. From ${tt(h + 1, 0)} to ${tt(eh12, em)} is ${dur - toHour} minutes.`,
        `${tt(h, m)} से ${tt(h + 1, 0)} तक ${toHour} मिनट। ${tt(h + 1, 0)} से ${tt(eh12, em)} तक ${dur - toHour} मिनट।`),
        L(`${toHour} + ${dur - toHour} = ${dur} minutes.`, `${toHour} + ${dur - toHour} = ${dur} मिनट।`)]
      : [L(`${tt(eh12, em)} − ${tt(h, m)} = ${dur} minutes.`, `${tt(eh12, em)} − ${tt(h, m)} = ${dur} मिनट।`)],
  };
};

/* ---------- Measurement ---------- */
const UNIT = {
  cm: L('cm', 'सेमी'), m: L('m', 'मी'), km: L('km', 'किमी'), mm: L('mm', 'मिमी'),
  g: L('g', 'ग्रा'), kg: L('kg', 'किग्रा'), ml: L('ml', 'मिली'), l: L('l', 'ली'),
};
const UNIT_NAME = {
  cm: L('centimetre', 'सेंटीमीटर'), m: L('metre', 'मीटर'), km: L('kilometre', 'किलोमीटर'), g: L('gram', 'ग्राम'), kg: L('kilogram', 'किलोग्राम'),
};
const FACTOR = { 'm-cm': 100, 'km-m': 1000, 'kg-g': 1000, 'l-ml': 1000, 'cm-mm': 10 };

GEN.unitchoice = (r, p) => {
  const things = {
    length: [['the length of a pencil', 'एक पेंसिल की लंबाई', 'cm'], ['the length of a classroom', 'कक्षा की लंबाई', 'm'],
      ['the length of a saree', 'एक साड़ी की लंबाई', 'm'], ['the distance from Delhi to Agra', 'दिल्ली से आगरा की दूरी', 'km'],
      ['the length of an eraser', 'एक रबड़ की लंबाई', 'cm'], ['the distance between two towns', 'दो कस्बों के बीच की दूरी', 'km'],
      ['the height of a door', 'एक दरवाज़े की ऊँचाई', 'm']],
    weight: [['an apple', 'एक सेब', 'g'], ['a sack of rice', 'चावल की एक बोरी', 'kg'], ['a pencil', 'एक पेंसिल', 'g'],
      ['a watermelon', 'एक तरबूज़', 'kg'], ['a letter', 'एक चिट्ठी', 'g'], ['a bag of cement', 'सीमेंट की एक बोरी', 'kg']],
  };
  const kind = r.pick(p.kinds ?? ['length', 'weight']), [en, hi, u] = r.pick(things[kind]);
  const opts = (kind === 'length' ? ['cm', 'm', 'km'] : ['g', 'kg']).map(k => UNIT_NAME[k]);
  const { choices, answer } = mcq(r, UNIT_NAME[u], opts, { shuffle: false });
  return {
    prompt: kind === 'length'
      ? L(`Which unit is best to measure ${en}?`, `${hi} नापने के लिए कौन-सी इकाई सबसे ठीक है?`)
      : L(`Which unit is best to weigh ${en}?`, `${hi} तौलने के लिए कौन-सी इकाई सबसे ठीक है?`),
    choices, answer,
    hints: [kind === 'length'
      ? L('Small things: centimetres. Rooms and cloth: metres. Long journeys: kilometres.', 'छोटी चीज़ें: सेंटीमीटर। कमरे और कपड़ा: मीटर। लंबी यात्रा: किलोमीटर।')
      : L('Light things: grams. Heavy things: kilograms.', 'हल्की चीज़ें: ग्राम। भारी चीज़ें: किलोग्राम।')],
    steps: [L(`For ${en}, use ${UNIT_NAME[u].en}s.`, `${hi} के लिए ${UNIT_NAME[u].hi} ठीक है।`)],
  };
};

GEN.convert = (r, p) => {
  const pair = r.pick(p.pairs ?? ['m-cm']), [bigU, smallU] = pair.split('-'), f = FACTOR[pair];
  const B = UNIT[bigU], S = UNIT[smallU];
  const mode = r.pick(p.modes ?? ['toSmall', 'toBig']);
  if (mode === 'mixed') {
    const a = r.int(1, 9), b = r.int(1, f - 1);
    return {
      prompt: L('Fill in the missing number.', 'खाली जगह की संख्या भरें।'),
      big: L(`${a} ${B.en} ${b} ${S.en} = ? ${S.en}`, `${a} ${B.hi} ${b} ${S.hi} = ? ${S.hi}`), answer: A.int(a * f + b),
      hints: [L(`1 ${B.en} = ${f} ${S.en}.`, `1 ${B.hi} = ${f} ${S.hi}।`)],
      steps: [L(`${a} × ${f} = ${a * f}, and ${a * f} + ${b} = ${a * f + b}.`, `${a} × ${f} = ${a * f}, और ${a * f} + ${b} = ${a * f + b}।`)],
    };
  }
  const x = r.int(2, p.max ?? 9);
  if (mode === 'toSmall') return {
    prompt: L('Fill in the missing number.', 'खाली जगह की संख्या भरें।'),
    big: L(`${x} ${B.en} = ? ${S.en}`, `${x} ${B.hi} = ? ${S.hi}`), answer: A.int(x * f),
    hints: [L(`1 ${B.en} = ${f} ${S.en}.`, `1 ${B.hi} = ${f} ${S.hi}।`)],
    steps: [L(`${x} × ${f} = ${x * f}, so ${x} ${B.en} = ${x * f} ${S.en}.`, `${x} × ${f} = ${x * f}, इसलिए ${x} ${B.hi} = ${x * f} ${S.hi}।`)],
  };
  return {
    prompt: L('Fill in the missing number.', 'खाली जगह की संख्या भरें।'),
    big: L(`${x * f} ${S.en} = ? ${B.en}`, `${x * f} ${S.hi} = ? ${B.hi}`), answer: A.int(x),
    hints: [L(`${f} ${S.en} make 1 ${B.en}, so divide by ${f}.`, `${f} ${S.hi} से 1 ${B.hi} बनता है, इसलिए ${f} से भाग दें।`)],
    steps: [L(`${x * f} ÷ ${f} = ${x}, so ${x * f} ${S.en} = ${x} ${B.en}.`, `${x * f} ÷ ${f} = ${x}, इसलिए ${x * f} ${S.hi} = ${x} ${B.hi}।`)],
  };
};

/* ---------- Perimeter, area and volume ---------- */
const POLY = { 5: L('pentagon', 'पंचभुज'), 6: L('hexagon', 'षट्भुज'), 8: L('octagon', 'अष्टभुज') };
GEN.perimeter = (r, p) => {
  const kind = r.pick(p.shapes ?? ['rect']);
  if (kind === 'square') {
    const s = r.int(3, 25);
    return {
      prompt: L('Find the perimeter of this square.', 'इस वर्ग का परिमाप ज्ञात करें।'), visual: { type: 'rect', w: s, h: s }, answer: A.int(4 * s),
      hints: [L('A square has 4 equal sides. Perimeter is the length all the way around.', 'वर्ग की 4 भुजाएँ बराबर होती हैं। परिमाप चारों ओर की कुल लंबाई है।')],
      steps: [L(`4 × ${s} = ${4 * s} cm.`, `4 × ${s} = ${4 * s} सेमी।`)],
    };
  }
  if (kind === 'poly') {
    const n = r.pick([5, 6, 8]), s = r.int(3, 15);
    return {
      prompt: L(`Each side of a regular ${POLY[n].en} is ${s} cm. What is its perimeter?`, `एक सम ${POLY[n].hi} की हर भुजा ${s} सेमी है। उसका परिमाप क्या है?`),
      answer: A.int(n * s), hints: [L(`A ${POLY[n].en} has ${n} sides, all equal.`, `${POLY[n].hi} की ${n} भुजाएँ हैं, सभी बराबर।`)],
      steps: [L(`${n} × ${s} = ${n * s} cm.`, `${n} × ${s} = ${n * s} सेमी।`)],
    };
  }
  if (kind === 'inverse') {
    const s = r.int(3, 25);
    return {
      prompt: L(`A square has a perimeter of ${4 * s} cm. How long is each side?`, `एक वर्ग का परिमाप ${4 * s} सेमी है। उसकी हर भुजा कितनी लंबी है?`),
      answer: A.int(s), hints: [L('Perimeter of a square = 4 × side.', 'वर्ग का परिमाप = 4 × भुजा।')],
      steps: [L(`${4 * s} ÷ 4 = ${s} cm.`, `${4 * s} ÷ 4 = ${s} सेमी।`)],
    };
  }
  const l = r.int(4, 20), w = r.int(2, l - 1);
  return {
    prompt: L('Find the perimeter of this rectangle.', 'इस आयत का परिमाप ज्ञात करें।'), visual: { type: 'rect', w: l, h: w }, answer: A.int(2 * (l + w)),
    hints: [L('Perimeter is the length all the way around: add all four sides.', 'परिमाप चारों ओर की कुल लंबाई है: चारों भुजाएँ जोड़ें।')],
    steps: [L(`${l} + ${w} + ${l} + ${w} = ${2 * (l + w)} cm.`, `${l} + ${w} + ${l} + ${w} = ${2 * (l + w)} सेमी।`)],
  };
};

GEN.squares = (r) => {
  const w = r.int(2, 6), h = r.int(2, 5);
  return {
    prompt: L('Each small square is 1 square cm. What is the area of the shape?', 'हर छोटा वर्ग 1 वर्ग सेमी है। आकृति का क्षेत्रफल क्या है?'),
    visual: { type: 'squares', w, h }, answer: A.int(w * h),
    hints: [L('Count the squares in one row, then count the rows.', 'एक पंक्ति के वर्ग गिनें, फिर पंक्तियाँ गिनें।')],
    steps: [L(`${w} squares in each row, ${h} rows: ${w} × ${h} = ${w * h} square cm.`, `हर पंक्ति में ${w} वर्ग, ${h} पंक्तियाँ: ${w} × ${h} = ${w * h} वर्ग सेमी।`)],
  };
};

GEN.area = (r, p) => {
  const mode = r.pick(p.modes ?? ['rect']);
  const l = r.int(4, 25), w = r.int(2, 15);
  if (mode === 'square') return {
    prompt: L('Find the area of this square.', 'इस वर्ग का क्षेत्रफल ज्ञात करें।'), visual: { type: 'rect', w, h: w }, answer: A.int(w * w),
    hints: [L('Area of a square = side × side.', 'वर्ग का क्षेत्रफल = भुजा × भुजा।')],
    steps: [L(`${w} × ${w} = ${w * w} square cm.`, `${w} × ${w} = ${w * w} वर्ग सेमी।`)],
  };
  if (mode === 'inverse') return {
    prompt: L(`A rectangle has an area of ${l * w} square cm and a length of ${l} cm. What is its breadth?`, `एक आयत का क्षेत्रफल ${l * w} वर्ग सेमी और लंबाई ${l} सेमी है। उसकी चौड़ाई कितनी है?`),
    answer: A.int(w), hints: [L('Area = length × breadth, so breadth = area ÷ length.', 'क्षेत्रफल = लंबाई × चौड़ाई, इसलिए चौड़ाई = क्षेत्रफल ÷ लंबाई।')],
    steps: [L(`${l * w} ÷ ${l} = ${w} cm.`, `${l * w} ÷ ${l} = ${w} सेमी।`)],
  };
  return {
    prompt: L('Find the area of this rectangle.', 'इस आयत का क्षेत्रफल ज्ञात करें।'), visual: { type: 'rect', w: l, h: w }, answer: A.int(l * w),
    hints: [L('Area of a rectangle = length × breadth.', 'आयत का क्षेत्रफल = लंबाई × चौड़ाई।')],
    steps: [L(`${l} × ${w} = ${l * w} square cm.`, `${l} × ${w} = ${l * w} वर्ग सेमी।`)],
  };
};

GEN.areatp = (r) => {
  const b = r.int(4, 20);
  let h = r.int(3, 12);
  if (r.chance(0.5)) return {
    prompt: L(`A parallelogram has a base of ${b} cm and a height of ${h} cm. What is its area?`, `एक समांतर चतुर्भुज का आधार ${b} सेमी और ऊँचाई ${h} सेमी है। उसका क्षेत्रफल क्या है?`),
    answer: A.int(b * h), hints: [L('Area of a parallelogram = base × height.', 'समांतर चतुर्भुज का क्षेत्रफल = आधार × ऊँचाई।')],
    steps: [L(`${b} × ${h} = ${b * h} square cm.`, `${b} × ${h} = ${b * h} वर्ग सेमी।`)],
  };
  if ((b * h) % 2) h += 1;
  return {
    prompt: L(`A triangle has a base of ${b} cm and a height of ${h} cm. What is its area?`, `एक त्रिभुज का आधार ${b} सेमी और ऊँचाई ${h} सेमी है। उसका क्षेत्रफल क्या है?`),
    answer: A.int(b * h / 2), hints: [L('Area of a triangle = ½ × base × height.', 'त्रिभुज का क्षेत्रफल = ½ × आधार × ऊँचाई।')],
    steps: [L(`${b} × ${h} = ${b * h}, and half of ${b * h} is ${b * h / 2} square cm.`, `${b} × ${h} = ${b * h}, और ${b * h} का आधा ${b * h / 2} वर्ग सेमी है।`)],
  };
};

GEN.circle = (r) => {
  const k = r.int(1, 3), rad = 7 * k;
  if (r.chance(0.5)) return {
    prompt: L(`A circle has a radius of ${rad} cm. Find its circumference. Use π = 22/7.`, `एक वृत्त की त्रिज्या ${rad} सेमी है। उसकी परिधि ज्ञात करें। π = 22/7 लें।`),
    answer: A.int(44 * k), hints: [L('Circumference = 2 × π × radius.', 'परिधि = 2 × π × त्रिज्या।')],
    steps: [L(`2 × 22/7 × ${rad} = 2 × 22 × ${k} = ${44 * k} cm.`, `2 × 22/7 × ${rad} = 2 × 22 × ${k} = ${44 * k} सेमी।`)],
  };
  return {
    prompt: L(`A circle has a radius of ${rad} cm. Find its area. Use π = 22/7.`, `एक वृत्त की त्रिज्या ${rad} सेमी है। उसका क्षेत्रफल ज्ञात करें। π = 22/7 लें।`),
    answer: A.int(154 * k * k), hints: [L('Area of a circle = π × radius × radius.', 'वृत्त का क्षेत्रफल = π × त्रिज्या × त्रिज्या।')],
    steps: [L(`22/7 × ${rad} × ${rad} = 22 × ${k} × ${rad} = ${154 * k * k} square cm.`, `22/7 × ${rad} × ${rad} = 22 × ${k} × ${rad} = ${154 * k * k} वर्ग सेमी।`)],
  };
};

GEN.trapezium = (r) => {
  const a = r.int(3, 15), b = r.int(a + 1, 25);
  let h = r.int(2, 12);
  if (((a + b) * h) % 2) h += 1;
  return {
    prompt: L(`A trapezium has parallel sides of ${a} cm and ${b} cm, and a height of ${h} cm. What is its area?`,
      `एक समलंब की समांतर भुजाएँ ${a} सेमी और ${b} सेमी हैं, और ऊँचाई ${h} सेमी है। उसका क्षेत्रफल क्या है?`),
    answer: A.int((a + b) * h / 2),
    hints: [L('Area of a trapezium = ½ × (sum of the parallel sides) × height.', 'समलंब का क्षेत्रफल = ½ × (समांतर भुजाओं का योग) × ऊँचाई।')],
    steps: [L(`${a} + ${b} = ${a + b}. ${a + b} × ${h} = ${(a + b) * h}. Half of that is ${(a + b) * h / 2} square cm.`,
      `${a} + ${b} = ${a + b}। ${a + b} × ${h} = ${(a + b) * h}। इसका आधा ${(a + b) * h / 2} वर्ग सेमी है।`)],
  };
};

GEN.cuboid = (r, p) => {
  const mode = r.pick(p.modes ?? ['vol', 'surface', 'cube']);
  const l = r.int(2, 12), b = r.int(2, 10), h = r.int(2, 9);
  if (mode === 'cube') {
    const s = r.int(2, 12);
    return {
      prompt: L(`A cube has edges of ${s} cm. What is its volume?`, `एक घन का हर किनारा ${s} सेमी है। उसका आयतन क्या है?`),
      answer: A.int(s ** 3), hints: [L('Volume of a cube = edge × edge × edge.', 'घन का आयतन = किनारा × किनारा × किनारा।')],
      steps: [L(`${s} × ${s} × ${s} = ${s ** 3} cubic cm.`, `${s} × ${s} × ${s} = ${s ** 3} घन सेमी।`)],
    };
  }
  if (mode === 'surface') {
    const S = 2 * (l * b + b * h + h * l);
    return {
      prompt: L(`A cuboid is ${l} cm long, ${b} cm wide and ${h} cm high. What is its total surface area?`, `एक घनाभ ${l} सेमी लंबा, ${b} सेमी चौड़ा और ${h} सेमी ऊँचा है। उसका कुल पृष्ठीय क्षेत्रफल क्या है?`),
      answer: A.int(S), hints: [L('A cuboid has 6 faces in 3 matching pairs: 2 × (lb + bh + hl).', 'घनाभ के 6 फलक हैं, 3 जोड़ों में: 2 × (lb + bh + hl)।')],
      steps: [L(`${l} × ${b} = ${l * b}, ${b} × ${h} = ${b * h}, ${h} × ${l} = ${h * l}.`, `${l} × ${b} = ${l * b}, ${b} × ${h} = ${b * h}, ${h} × ${l} = ${h * l}।`),
        L(`2 × (${l * b} + ${b * h} + ${h * l}) = ${S} square cm.`, `2 × (${l * b} + ${b * h} + ${h * l}) = ${S} वर्ग सेमी।`)],
    };
  }
  return {
    prompt: L(`A box is ${l} cm long, ${b} cm wide and ${h} cm high. What is its volume?`, `एक डिब्बा ${l} सेमी लंबा, ${b} सेमी चौड़ा और ${h} सेमी ऊँचा है। उसका आयतन क्या है?`),
    answer: A.int(l * b * h), hints: [L('Volume of a cuboid = length × breadth × height.', 'घनाभ का आयतन = लंबाई × चौड़ाई × ऊँचाई।')],
    steps: [L(`${l} × ${b} = ${l * b}, and ${l * b} × ${h} = ${l * b * h} cubic cm.`, `${l} × ${b} = ${l * b}, और ${l * b} × ${h} = ${l * b * h} घन सेमी।`)],
  };
};

/* ---------- Shapes and angles ---------- */
const SHAPE = {
  circle: L('Circle', 'वृत्त'), triangle: L('Triangle', 'त्रिभुज'), square: L('Square', 'वर्ग'), rectangle: L('Rectangle', 'आयत'),
  pentagon: L('Pentagon', 'पंचभुज'), hexagon: L('Hexagon', 'षट्भुज'),
};
const SIDES = { triangle: 3, square: 4, rectangle: 4, pentagon: 5, hexagon: 6 };
GEN.shapename = (r) => {
  const name = r.pick(['circle', 'triangle', 'square', 'rectangle']);
  const { choices, answer } = mcq(r, SHAPE[name], ['circle', 'triangle', 'square', 'rectangle'].map(k => SHAPE[k]));
  const why = name === 'circle' ? L('It is round, with no corners.', 'यह गोल है, इसका कोई कोना नहीं है।')
    : name === 'triangle' ? L('It has 3 sides and 3 corners.', 'इसकी 3 भुजाएँ और 3 कोने हैं।')
      : name === 'square' ? L('It has 4 equal sides and 4 square corners.', 'इसकी 4 बराबर भुजाएँ और 4 समकोण कोने हैं।')
        : L('It has 4 sides; the opposite sides are equal and the corners are square.', 'इसकी 4 भुजाएँ हैं; आमने-सामने की भुजाएँ बराबर हैं और कोने समकोण हैं।');
  return {
    prompt: L('What is the name of this shape?', 'इस आकृति का नाम क्या है?'), visual: { type: 'shape', name }, choices, answer,
    hints: [L('Count the sides and the corners.', 'भुजाएँ और कोने गिनें।')],
    steps: [why, L(`It is a ${SHAPE[name].en.toLowerCase()}.`, `यह ${SHAPE[name].hi} है।`)],
  };
};

GEN.sides = (r) => {
  const name = r.pick(Object.keys(SIDES)), corners = r.chance(0.5), n = SIDES[name];
  return {
    prompt: corners ? L('How many corners does this shape have?', 'इस आकृति के कितने कोने हैं?') : L('How many sides does this shape have?', 'इस आकृति की कितनी भुजाएँ हैं?'),
    visual: { type: 'shape', name }, answer: A.int(n),
    hints: [L('Put a finger on one corner and count as you go round.', 'एक कोने पर उँगली रखें और घूमते हुए गिनें।')],
    steps: [L(`A ${SHAPE[name].en.toLowerCase()} has ${n} sides and ${n} corners.`, `${SHAPE[name].hi} की ${n} भुजाएँ और ${n} कोने होते हैं।`)],
  };
};

const ANGLE = [L('Acute angle', 'न्यून कोण'), L('Right angle', 'समकोण'), L('Obtuse angle', 'अधिक कोण'), L('Straight angle', 'ऋजु कोण')];
GEN.angletype = (r) => {
  const k = r.pick([0, 0, 1, 2, 2, 3]);
  const deg = k === 0 ? 5 * r.int(4, 16) : k === 1 ? 90 : k === 2 ? 5 * r.int(20, 34) : 180;
  const { choices, answer } = mcq(r, ANGLE[k], ANGLE, { shuffle: false });
  const why = [L('It is less than a right angle (less than 90°).', 'यह समकोण से छोटा है (90° से कम)।'), L('It is exactly 90°, like the corner of a page.', 'यह ठीक 90° है, जैसे किसी पन्ने का कोना।'),
    L('It is more than 90° but less than 180°.', 'यह 90° से ज़्यादा और 180° से कम है।'), L('It is 180°: the arms make a straight line.', 'यह 180° है: दोनों भुजाएँ एक सीधी रेखा बनाती हैं।')][k];
  return {
    prompt: L('What kind of angle is this?', 'यह किस प्रकार का कोण है?'), visual: { type: 'angle', deg }, choices, answer,
    hints: [L('Compare it with the corner of a page, which is a right angle (90°).', 'इसकी तुलना किसी पन्ने के कोने से करें, जो समकोण (90°) होता है।')],
    steps: [why, L(`So it is an ${ANGLE[k].en.toLowerCase()}.`.replace('an right', 'a right').replace('an straight', 'a straight'), `इसलिए यह ${ANGLE[k].hi} है।`)],
  };
};

GEN.turns = (r) => {
  const turns = [[L('a quarter turn', 'चौथाई चक्कर'), 1], [L('a half turn', 'आधा चक्कर'), 2], [L('a three-quarter turn', 'तीन-चौथाई चक्कर'), 3], [L('a full turn', 'पूरा चक्कर'), 4]];
  const [t, k] = r.pick(turns);
  if (r.chance(0.5)) return {
    prompt: L(`How many right angles make ${t.en}?`, `${t.hi} में कितने समकोण होते हैं?`), answer: A.int(k),
    hints: [L('A quarter turn is one right angle.', 'चौथाई चक्कर एक समकोण होता है।')],
    steps: [L(`${t.en[0].toUpperCase() + t.en.slice(1)} is ${k} quarter turn${k > 1 ? 's' : ''}, so ${k} right angle${k > 1 ? 's' : ''}.`, `${t.hi} में ${k} चौथाई चक्कर हैं, यानी ${k} समकोण।`)],
  };
  return {
    prompt: L(`How many degrees is ${t.en}?`, `${t.hi} कितने अंश (डिग्री) का होता है?`), answer: A.int(90 * k),
    hints: [L('A full turn is 360°.', 'पूरा चक्कर 360° का होता है।')],
    steps: [L(`${k} × 90° = ${90 * k}°.`, `${k} × 90° = ${90 * k}°।`)],
  };
};

GEN.triangle = (r) => {
  const a = 5 * r.int(4, 18), b = 5 * r.int(4, Math.max(4, Math.floor((170 - a) / 5)));
  const c = 180 - a - b;
  return {
    prompt: L('Find the missing angle of the triangle.', 'त्रिभुज का छूटा हुआ कोण ज्ञात करें।'),
    visual: { type: 'triangle', labels: [`${a}°`, `${b}°`, '?'] }, answer: A.int(c),
    hints: [L('The three angles of a triangle add up to 180°.', 'त्रिभुज के तीनों कोणों का योग 180° होता है।')],
    steps: [L(`${a}° + ${b}° = ${a + b}°.`, `${a}° + ${b}° = ${a + b}°।`), L(`180° − ${a + b}° = ${c}°.`, `180° − ${a + b}° = ${c}°।`)],
  };
};

GEN.exterior = (r) => {
  const a = 5 * r.int(5, 16), b = 5 * r.int(5, 16);
  return {
    prompt: L(`Two interior angles of a triangle are ${a}° and ${b}°. What is the exterior angle at the third corner?`,
      `एक त्रिभुज के दो अंतः कोण ${a}° और ${b}° हैं। तीसरे शीर्ष पर बना बहिष्कोण कितना है?`),
    answer: A.int(a + b),
    hints: [L('An exterior angle equals the sum of the two interior opposite angles.', 'बहिष्कोण दोनों अंतः सम्मुख कोणों के योग के बराबर होता है।')],
    steps: [L(`${a}° + ${b}° = ${a + b}°.`, `${a}° + ${b}° = ${a + b}°।`)],
  };
};

GEN.compsupp = (r) => {
  if (r.chance(0.5)) {
    const a = r.int(5, 85);
    return {
      prompt: L(`What is the complement of ${a}°?`, `${a}° का पूरक कोण क्या है?`), answer: A.int(90 - a),
      hints: [L('Complementary angles add up to 90°.', 'पूरक कोणों का योग 90° होता है।')],
      steps: [L(`90° − ${a}° = ${90 - a}°.`, `90° − ${a}° = ${90 - a}°।`)],
    };
  }
  const a = r.int(10, 170);
  return {
    prompt: L(`What is the supplement of ${a}°?`, `${a}° का संपूरक कोण क्या है?`), answer: A.int(180 - a),
    hints: [L('Supplementary angles add up to 180°.', 'संपूरक कोणों का योग 180° होता है।')],
    steps: [L(`180° − ${a}° = ${180 - a}°.`, `180° − ${a}° = ${180 - a}°।`)],
  };
};

GEN.pythag = (r) => {
  const [x, y, z] = r.pick([[3, 4, 5], [5, 12, 13], [8, 15, 17], [7, 24, 25], [6, 8, 10], [9, 12, 15], [20, 21, 29], [12, 16, 20]]);
  if (r.chance(0.6)) return {
    prompt: L(`A right triangle has sides of ${x} cm and ${y} cm around the right angle. How long is the longest side?`,
      `एक समकोण त्रिभुज में समकोण बनाने वाली भुजाएँ ${x} सेमी और ${y} सेमी हैं। सबसे लंबी भुजा कितनी है?`),
    answer: A.int(z),
    hints: [L('(longest side)² = (one side)² + (other side)².', '(सबसे लंबी भुजा)² = (एक भुजा)² + (दूसरी भुजा)²।')],
    steps: [L(`${x}² + ${y}² = ${x * x} + ${y * y} = ${z * z}.`, `${x}² + ${y}² = ${x * x} + ${y * y} = ${z * z}।`), L(`√${z * z} = ${z} cm.`, `√${z * z} = ${z} सेमी।`)],
  };
  return {
    prompt: L(`In a right triangle the longest side is ${z} cm and one other side is ${x} cm. How long is the third side?`,
      `एक समकोण त्रिभुज में सबसे लंबी भुजा ${z} सेमी और एक दूसरी भुजा ${x} सेमी है। तीसरी भुजा कितनी है?`),
    answer: A.int(y),
    hints: [L('(third side)² = (longest side)² − (other side)².', '(तीसरी भुजा)² = (सबसे लंबी भुजा)² − (दूसरी भुजा)²।')],
    steps: [L(`${z}² − ${x}² = ${z * z} − ${x * x} = ${y * y}.`, `${z}² − ${x}² = ${z * z} − ${x * x} = ${y * y}।`), L(`√${y * y} = ${y} cm.`, `√${y * y} = ${y} सेमी।`)],
  };
};

GEN.polygon = (r) => {
  if (r.chance(0.5)) {
    const n = r.int(4, 10);
    return {
      prompt: L(`What is the sum of the interior angles of a polygon with ${n} sides?`, `${n} भुजाओं वाले बहुभुज के अंतः कोणों का योग क्या है?`),
      answer: A.int((n - 2) * 180),
      hints: [L(`A polygon with n sides can be cut into n − 2 triangles from one corner.`, 'n भुजाओं वाले बहुभुज को एक कोने से n − 2 त्रिभुजों में काटा जा सकता है।')],
      steps: [L(`${n} − 2 = ${n - 2} triangles. ${n - 2} × 180° = ${(n - 2) * 180}°.`, `${n} − 2 = ${n - 2} त्रिभुज। ${n - 2} × 180° = ${(n - 2) * 180}°।`)],
    };
  }
  const a = 5 * r.int(10, 30), b = 5 * r.int(10, 30), c = 5 * r.int(10, Math.min(30, Math.floor((350 - a - b) / 5)));
  const d = 360 - a - b - c;
  return {
    prompt: L(`Three angles of a quadrilateral are ${a}°, ${b}° and ${c}°. What is the fourth angle?`, `एक चतुर्भुज के तीन कोण ${a}°, ${b}° और ${c}° हैं। चौथा कोण क्या है?`),
    answer: A.int(d), hints: [L('The angles of a quadrilateral add up to 360°.', 'चतुर्भुज के कोणों का योग 360° होता है।')],
    steps: [L(`${a}° + ${b}° + ${c}° = ${a + b + c}°.`, `${a}° + ${b}° + ${c}° = ${a + b + c}°।`), L(`360° − ${a + b + c}° = ${d}°.`, `360° − ${a + b + c}° = ${d}°।`)],
  };
};

GEN.coords = (r) => {
  const x = r.int(1, 7), y = r.int(1, 7);
  return {
    prompt: L('Write the coordinates of the point.', 'बिंदु के निर्देशांक लिखें।'), visual: { type: 'coords', x, y },
    answer: A.multi([{ key: 'x', label: L('x'), spec: A.int(x) }, { key: 'y', label: L('y'), spec: A.int(y) }]),
    hints: [L('Go along the bottom first for x, then up for y.', 'x के लिए पहले नीचे वाली रेखा पर चलें, फिर y के लिए ऊपर।')],
    steps: [L(`The point is ${x} along and ${y} up, so it is (${x}, ${y}).`, `बिंदु ${x} आगे और ${y} ऊपर है, इसलिए यह (${x}, ${y}) है।`)],
  };
};

// Kept for generators that reuse the column method in measurement contexts.
export { mulSteps };
