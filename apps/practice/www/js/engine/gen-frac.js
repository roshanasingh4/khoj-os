// Generators for fractions, decimals, percentages, ratio and proportion, and integers.
import { GEN, L, A, mcq, signChoice, compareStep, par } from './gen.js';
import { Frac, gcd, lcm, dec, fracToDecimal, mixedStr } from './num.js';

const coprimePair = (r, dlo, dhi) => {
  let a, b;
  do { b = r.int(dlo, dhi); a = r.int(1, b - 1); } while (gcd(a, b) !== 1);
  return [a, b];
};
const fstr = f => Frac.of(f).toString();
const decStr = f => fracToDecimal(f);

/* ---------- Fractions ---------- */
GEN.fracshape = (r, p) => {
  const d = r.pick(p.dens ?? [2, 3, 4]), n = p.unit ? 1 : r.int(1, d - 1);
  return {
    prompt: L('What fraction of the shape is shaded?', 'आकृति का कितना भाग रंगा है?'),
    visual: { type: r.chance(0.5) ? 'fracbar' : 'fraccircle', n, d }, answer: A.frac(new Frac(n, d)),
    hints: [L('Count all the equal parts: that is the bottom number.', 'सारे बराबर भाग गिनें: यह नीचे की संख्या (हर) है।'),
      L('Count the shaded parts: that is the top number.', 'रंगे हुए भाग गिनें: यह ऊपर की संख्या (अंश) है।')],
    steps: [L(`${n} of ${d} equal parts are shaded, so the fraction is ${n}/${d}.`, `${d} बराबर भागों में से ${n} रंगे हैं, इसलिए भिन्न ${n}/${d} है।`)],
  };
};

GEN.fracof = (r, p) => {
  const d = r.pick(p.dens ?? [2, 4]), n = p.unit ? 1 : r.int(1, d - 1), W = d * r.int(2, p.maxPart ?? 10), part = W / d, ans = part * n;
  const big = n === 1 && d === 2 ? L(`Half of ${W} = ?`, `${W} का आधा = ?`)
    : n === 1 && d === 4 ? L(`A quarter of ${W} = ?`, `${W} का एक-चौथाई = ?`)
      : L(`${n}/${d} of ${W} = ?`, `${W} का ${n}/${d} = ?`);
  return {
    prompt: L('Find the answer.', 'उत्तर ज्ञात करें।'), big, answer: A.int(ans),
    hints: [L(`First find 1/${d} of ${W}: share ${W} into ${d} equal parts.`, `पहले ${W} का 1/${d} निकालें: ${W} को ${d} बराबर भागों में बाँटें।`)],
    steps: [L(`${W} ÷ ${d} = ${part}.`, `${W} ÷ ${d} = ${part}।`), ...(n > 1 ? [L(`${n} × ${part} = ${ans}.`, `${n} × ${part} = ${ans}।`)] : [])],
  };
};

GEN.fracequiv = (r) => {
  const [a, b] = coprimePair(r, 2, 9), k = r.int(2, 6), top = r.chance(0.6);
  return {
    prompt: L('Fill in the missing number.', 'खाली जगह की संख्या भरें।'),
    big: top ? `${a}/${b} = ?/${b * k}` : `${a}/${b} = ${a * k}/?`, answer: A.int(top ? a * k : b * k),
    hints: [top ? L(`What do you multiply ${b} by to get ${b * k}?`, `${b} को किससे गुणा करें कि ${b * k} मिले?`)
      : L(`What do you multiply ${a} by to get ${a * k}?`, `${a} को किससे गुणा करें कि ${a * k} मिले?`),
    L('Multiply the top and the bottom by the same number.', 'ऊपर और नीचे दोनों को एक ही संख्या से गुणा करें।')],
    steps: [top ? L(`${b} × ${k} = ${b * k}, so multiply the top by ${k} too: ${a} × ${k} = ${a * k}.`, `${b} × ${k} = ${b * k}, इसलिए ऊपर की संख्या को भी ${k} से गुणा करें: ${a} × ${k} = ${a * k}।`)
      : L(`${a} × ${k} = ${a * k}, so multiply the bottom by ${k} too: ${b} × ${k} = ${b * k}.`, `${a} × ${k} = ${a * k}, इसलिए नीचे की संख्या को भी ${k} से गुणा करें: ${b} × ${k} = ${b * k}।`)],
  };
};

GEN.fraccompare = (r, p) => {
  let a, b, c, d;
  if (p.like) { b = d = r.int(3, 12); a = r.int(1, b - 1); c = r.chance(0.1) ? a : r.int(1, b - 1); }
  else {
    const kind = r.pick(['unit', 'samenum', 'general', 'equal']);
    if (kind === 'unit' || kind === 'samenum') { a = c = kind === 'unit' ? 1 : r.int(2, 5); b = r.int(a + 1, 12); do { d = r.int(a + 1, 12); } while (d === b); }
    else if (kind === 'equal') { [a, b] = coprimePair(r, 2, 6); const k = r.int(2, 4); c = a * k; d = b * k; }
    else { [a, b] = coprimePair(r, 2, 10); do { [c, d] = coprimePair(r, 2, 10); } while (d === b); }
    if (r.chance(0.5)) [a, b, c, d] = [c, d, a, b];
  }
  const cmp = new Frac(a, b).cmp(new Frac(c, d)), lc = lcm(b, d);
  const hints = p.like
    ? [L('The bottom numbers are the same, so the pieces are the same size. Compare the top numbers.', 'नीचे की संख्याएँ बराबर हैं, यानी टुकड़े बराबर आकार के हैं। ऊपर की संख्याओं की तुलना करें।')]
    : [L('A bigger bottom number means smaller pieces: 1/8 is less than 1/4.', 'नीचे की बड़ी संख्या का मतलब है छोटे टुकड़े: 1/8, 1/4 से छोटा है।'),
      L('Make the bottom numbers the same first, using a common multiple.', 'पहले साझा गुणज की मदद से नीचे की संख्याएँ बराबर करें।')];
  const steps = p.like ? [] : [L(`${a}/${b} = ${a * lc / b}/${lc} and ${c}/${d} = ${c * lc / d}/${lc}.`, `${a}/${b} = ${a * lc / b}/${lc} और ${c}/${d} = ${c * lc / d}/${lc}।`)];
  steps.push(compareStep(`${a}/${b}`, `${c}/${d}`, cmp));
  return { prompt: L('Which sign goes in the box?', 'खाने में कौन-सा चिह्न आएगा?'), big: `${a}/${b}  ☐  ${c}/${d}`, ...signChoice(cmp), hints, steps };
};

GEN.fracline = (r, p) => {
  const d = r.pick(p.dens ?? [2, 3, 4, 5, 6, 8]), to = p.to ?? 1;
  let k;
  do { k = r.int(1, d * to - 1); } while (k % d === 0);
  return {
    prompt: L('What fraction does the point show?', 'बिंदु कौन-सी भिन्न दिखाता है?'),
    visual: { type: 'numline', from: 0, to, den: d, mark: { n: k, d } }, answer: A.frac(new Frac(k, d)),
    hints: [L('Count the equal gaps between 0 and 1: that is the bottom number.', '0 और 1 के बीच के बराबर हिस्से गिनें: यह नीचे की संख्या है।'),
      L('Count the gaps from 0 to the point: that is the top number.', '0 से बिंदु तक के हिस्से गिनें: यह ऊपर की संख्या है।')],
    steps: [L(`Each whole is cut into ${d} parts. The point is ${k} parts from 0, so it shows ${k}/${d}.`, `हर पूरे को ${d} भागों में काटा गया है। बिंदु 0 से ${k} भाग दूर है, इसलिए यह ${k}/${d} है।`)],
  };
};

GEN.fracadd = (r, p) => {
  const ops = p.ops ?? ['+', '-'], op = r.pick(ops);
  let a, b, c, d;
  if (p.like) {
    b = d = r.int(3, 12);
    if (op === '+') { a = r.int(1, b - 2); c = r.int(1, b - 1 - a); } else { a = r.int(2, b - 1); c = r.int(1, a - 1); }
  } else {
    do { b = r.int(2, 10); d = r.int(2, 10); } while (b === d);
    a = r.int(1, b - 1); c = r.int(1, d - 1);
    if (op === '-' && new Frac(a, b).cmp(new Frac(c, d)) <= 0) { [a, b, c, d] = [c, d, a, b]; }
    if (op === '-' && new Frac(a, b).eq(new Frac(c, d))) { a = b - 1; c = 1; d = b; }
  }
  const f1 = new Frac(a, b), f2 = new Frac(c, d), res = op === '+' ? f1.add(f2) : f1.sub(f2), sym = op === '+' ? '+' : '−';
  const lc = lcm(b, d), n1 = a * lc / b, n2 = c * lc / d, raw = op === '+' ? n1 + n2 : n1 - n2;
  const steps = [];
  if (b !== d) steps.push(L(`Common denominator ${lc}: ${a}/${b} = ${n1}/${lc} and ${c}/${d} = ${n2}/${lc}.`, `साझा हर ${lc}: ${a}/${b} = ${n1}/${lc} और ${c}/${d} = ${n2}/${lc}।`));
  steps.push(L(`${n1}/${lc} ${sym} ${n2}/${lc} = ${raw}/${lc}.`, `${n1}/${lc} ${sym} ${n2}/${lc} = ${raw}/${lc}।`));
  if (fstr(res) !== `${raw}/${lc}`) steps.push(L(`In simplest form: ${fstr(res)}.`, `सरलतम रूप में: ${fstr(res)}।`));
  return {
    prompt: L(op === '+' ? 'Add.' : 'Subtract.', op === '+' ? 'जोड़ें।' : 'घटाएँ।'), big: `${a}/${b} ${sym} ${c}/${d} = ?`, answer: A.frac(res),
    hints: p.like
      ? [L(`The bottom numbers are the same: ${op === '+' ? 'add' : 'subtract'} the top numbers and keep the bottom. Do not ${op === '+' ? 'add' : 'subtract'} the bottoms.`,
        `नीचे की संख्याएँ बराबर हैं: ऊपर की संख्याएँ ${op === '+' ? 'जोड़ें' : 'घटाएँ'} और नीचे वाली वही रखें। नीचे वाली संख्याएँ ${op === '+' ? 'न जोड़ें' : 'न घटाएँ'}।`)]
      : [L('Change both fractions to the same denominator first (use the LCM).', 'पहले दोनों भिन्नों का हर बराबर करें (ल.स. का उपयोग करें)।'),
        L('Then work with the top numbers and keep the common bottom.', 'फिर ऊपर की संख्याओं से हल करें और साझा हर वही रखें।')],
    steps,
  };
};

GEN.fracsimplify = (r) => {
  const [a, b] = coprimePair(r, 2, 12), k = r.int(2, 9);
  return {
    prompt: L('Write in simplest form.', 'सरलतम रूप में लिखें।'), big: `${a * k}/${b * k} = ?`, answer: A.frac(new Frac(a, b), true),
    hints: [L('Find the biggest number that divides both the top and the bottom (the HCF).', 'ऊपर और नीचे दोनों को बाँटने वाली सबसे बड़ी संख्या (म.स.) ढूँढें।')],
    steps: [L(`The HCF of ${a * k} and ${b * k} is ${k}.`, `${a * k} और ${b * k} का म.स. ${k} है।`),
      L(`${a * k} ÷ ${k} = ${a} and ${b * k} ÷ ${k} = ${b}, so the answer is ${a}/${b}.`, `${a * k} ÷ ${k} = ${a} और ${b * k} ÷ ${k} = ${b}, इसलिए उत्तर ${a}/${b} है।`)],
  };
};

GEN.mixed = (r) => {
  const d = r.int(2, 9), w = r.int(1, 5), rem = r.int(1, d - 1), n = w * d + rem, f = new Frac(n, d);
  const rn = n / gcd(n, d), rd = d / gcd(n, d);
  if (r.chance(0.5)) return {
    prompt: L('Write as a mixed fraction.', 'मिश्र भिन्न के रूप में लिखें।'), big: `${n}/${d} = ?`, answer: A.num(f, 'mixed'),
    hints: [L(`How many whole groups of ${d} are in ${n}? What is left over?`, `${n} में ${d} के कितने पूरे समूह हैं? कितना बचता है?`), L('Write it like 2 3/4, with a space.', 'इसे 2 3/4 की तरह, बीच में खाली जगह देकर लिखें।')],
    steps: [L(`${n} ÷ ${d} = ${w}, remainder ${rem}.`, `${n} ÷ ${d} = ${w}, शेषफल ${rem}।`), L(`So ${n}/${d} = ${mixedStr(f)}.`, `इसलिए ${n}/${d} = ${mixedStr(f)}।`)],
  };
  return {
    prompt: L('Write as an improper fraction.', 'विषम भिन्न के रूप में लिखें।'), big: `${w} ${rem}/${d} = ?`, answer: { ...A.frac(f, false, 'improper'), display: `${rn}/${rd}` },
    hints: [L(`Each whole is ${d}/${d}. How many parts are in ${w} wholes?`, `हर पूरा ${d}/${d} है। ${w} पूरों में कितने भाग हैं?`)],
    steps: [L(`${w} × ${d} + ${rem} = ${n}, so ${w} ${rem}/${d} = ${n}/${d}.`, `${w} × ${d} + ${rem} = ${n}, इसलिए ${w} ${rem}/${d} = ${n}/${d}।`)],
  };
};

GEN.fracmul = (r, p) => {
  if (p.whole || r.chance(0.3)) {
    const [a, b] = coprimePair(r, 2, 9), W = r.int(2, 12), res = new Frac(W * a, b);
    return {
      prompt: L('Multiply.', 'गुणा करें।'), big: `${W} × ${a}/${b} = ?`, answer: A.frac(res),
      hints: [L(`Multiply the whole number by the top number and keep the bottom.`, 'पूर्ण संख्या को ऊपर की संख्या से गुणा करें और नीचे वाली वही रखें।')],
      steps: [L(`${W} × ${a} = ${W * a}, so it is ${W * a}/${b}${fstr(res) !== `${W * a}/${b}` ? ` = ${fstr(res)}` : ''}.`, `${W} × ${a} = ${W * a}, यानी ${W * a}/${b}${fstr(res) !== `${W * a}/${b}` ? ` = ${fstr(res)}` : ''}।`)],
    };
  }
  const [a, b] = coprimePair(r, 2, 9), [c, d] = coprimePair(r, 2, 9), res = new Frac(a * c, b * d);
  return {
    prompt: L('Multiply.', 'गुणा करें।'), big: `${a}/${b} × ${c}/${d} = ?`, answer: A.frac(res),
    hints: [L('Multiply the top numbers together and the bottom numbers together.', 'ऊपर की संख्याओं का आपस में और नीचे की संख्याओं का आपस में गुणा करें।')],
    steps: [L(`${a} × ${c} = ${a * c} and ${b} × ${d} = ${b * d}: ${a * c}/${b * d}${fstr(res) !== `${a * c}/${b * d}` ? ` = ${fstr(res)}` : ''}.`,
      `${a} × ${c} = ${a * c} और ${b} × ${d} = ${b * d}: ${a * c}/${b * d}${fstr(res) !== `${a * c}/${b * d}` ? ` = ${fstr(res)}` : ''}।`)],
  };
};

GEN.fracdiv = (r) => {
  const [a, b] = coprimePair(r, 2, 9), [c, d] = coprimePair(r, 2, 9);
  const whole = r.chance(0.3), W = r.int(2, 9);
  const left = whole ? `${W}` : `${a}/${b}`, lf = whole ? new Frac(W) : new Frac(a, b), res = lf.mul(new Frac(d, c));
  return {
    prompt: L('Divide.', 'भाग दें।'), big: `${left} ÷ ${c}/${d} = ?`, answer: A.frac(res),
    hints: [L('Dividing by a fraction is the same as multiplying by its reciprocal (turn it upside down).', 'किसी भिन्न से भाग देना उसके व्युत्क्रम (उलटी भिन्न) से गुणा करने के बराबर है।')],
    steps: [L(`${left} ÷ ${c}/${d} = ${left} × ${d}/${c}.`, `${left} ÷ ${c}/${d} = ${left} × ${d}/${c}।`), L(`= ${fstr(res)}.`, `= ${fstr(res)}।`)],
  };
};

/* ---------- Decimals ---------- */
GEN.decgrid = (r, p) => {
  const size = p.size ?? 100, s = size === 10 ? r.int(1, 9) : r.int(1, 99), places = size === 10 ? 1 : 2;
  return {
    prompt: L('Write the shaded part as a decimal.', 'रंगे हुए भाग को दशमलव में लिखें।'),
    visual: { type: 'grid', shaded: s, size }, answer: A.dec(new Frac(s, size)),
    hints: [size === 10 ? L('The whole strip is 1 and has 10 parts. Each part is 0.1.', 'पूरी पट्टी 1 है और उसके 10 भाग हैं। हर भाग 0.1 है।')
      : L('The whole grid is 1 and has 100 small squares. Each square is 0.01.', 'पूरी जाली 1 है और उसमें 100 छोटे वर्ग हैं। हर वर्ग 0.01 है।')],
    steps: [L(`${s} out of ${size} = ${s}/${size} = ${dec(s, places)}.`, `${size} में से ${s} = ${s}/${size} = ${dec(s, places)}।`)],
  };
};

GEN.decfromfrac = (r, p) => {
  const mode = r.pick(p.modes ?? ['tenths']);
  if (mode === 'tofrac') {
    const n = r.pick([2, 4, 5, 20, 25, 50]), k = r.int(1, n - 1), f = new Frac(k, n);
    if (!f.toString().includes('/')) return GEN.decfromfrac(r, p);
    return {
      prompt: L('Write as a fraction in simplest form.', 'सरलतम रूप में भिन्न के रूप में लिखें।'), big: `${decStr(f)} = ?`, answer: A.frac(f, true),
      hints: [L('Read the decimal as tenths or hundredths, then simplify.', 'दशमलव को दशांश या शतांश के रूप में पढ़ें, फिर सरल करें।')],
      steps: [L(`${decStr(f)} = ${Math.round(f.valueOf() * 100)}/100 = ${fstr(f)}.`, `${decStr(f)} = ${Math.round(f.valueOf() * 100)}/100 = ${fstr(f)}।`)],
    };
  }
  if (mode === 'other') {
    const n = r.pick([2, 4, 5, 20, 25]), k = r.int(1, n - 1), f = new Frac(k, n), m = 100 / n;
    return {
      prompt: L('Write as a decimal.', 'दशमलव के रूप में लिखें।'), big: `${k}/${n} = ?`, answer: A.dec(f),
      hints: [L(`Make the bottom 100: multiply top and bottom by ${m}.`, `नीचे की संख्या 100 बनाएँ: ऊपर और नीचे दोनों को ${m} से गुणा करें।`)],
      steps: [L(`${k}/${n} = ${k * m}/100 = ${decStr(f)}.`, `${k}/${n} = ${k * m}/100 = ${decStr(f)}।`)],
    };
  }
  const d = mode === 'tenths' ? 10 : r.pick([100, 1000]), k = r.int(1, d - 1), places = String(d).length - 1;
  return {
    prompt: L('Write as a decimal.', 'दशमलव के रूप में लिखें।'), big: `${k}/${d} = ?`, answer: A.dec(new Frac(k, d)),
    hints: [L(`/${d} means ${places} place${places > 1 ? 's' : ''} after the decimal point.`, `/${d} का मतलब है दशमलव बिंदु के बाद ${places} स्थान।`)],
    steps: [L(`${k}/${d} = ${dec(k, places)}.`, `${k}/${d} = ${dec(k, places)}।`)],
  };
};

const DPLACE = { en: ['tenths', 'hundredths', 'thousandths'], hi: ['दशांश', 'शतांश', 'सहस्रांश'] };
GEN.decpv = (r) => {
  const ds = r.shuffle([1, 2, 3, 4, 5, 6, 7, 8, 9]), w = ds[0], f = [ds[1], ds[2], ds[3]], places = r.int(2, 3);
  const text = `${w}.${f.slice(0, places).join('')}`, k = r.int(0, places - 1);
  if (r.chance(0.5)) return {
    prompt: L(`Which digit is in the ${DPLACE.en[k]} place of ${text}?`, `${text} में ${DPLACE.hi[k]} के स्थान पर कौन-सा अंक है?`), answer: A.int(f[k]),
    hints: [L('After the point the places are tenths, hundredths, thousandths.', 'बिंदु के बाद स्थान हैं: दशांश, शतांश, सहस्रांश।')],
    steps: [L(`In ${text}, the ${DPLACE.en[k]} digit is ${f[k]}.`, `${text} में ${DPLACE.hi[k]} का अंक ${f[k]} है।`)],
  };
  const v = new Frac(f[k], 10 ** (k + 1));
  return {
    prompt: L(`What is the value of the digit ${f[k]} in ${text}?`, `${text} में अंक ${f[k]} का मान क्या है?`), answer: A.dec(v),
    hints: [L('After the point the places are tenths, hundredths, thousandths.', 'बिंदु के बाद स्थान हैं: दशांश, शतांश, सहस्रांश।')],
    steps: [L(`${f[k]} is in the ${DPLACE.en[k]} place, so its value is ${decStr(v)}.`, `${f[k]} ${DPLACE.hi[k]} के स्थान पर है, इसलिए इसका मान ${decStr(v)} है।`)],
  };
};

GEN.deccompare = (r) => {
  let A1, B1;   // [scaled, places]
  const kind = r.pick(['short-long', 'zero', 'same', 'equal']);
  const w = r.int(0, 9);
  if (kind === 'short-long') { const x = r.int(2, 9); A1 = [w * 10 + x, 1]; B1 = [w * 100 + r.int(1, x * 10 - 1), 2]; }
  else if (kind === 'zero') { const x = r.int(1, 9); A1 = [w * 10 + x, 1]; B1 = [w * 100 + x, 2]; }
  else if (kind === 'equal') { const x = r.int(1, 9); A1 = [w * 10 + x, 1]; B1 = [w * 100 + x * 10, 2]; }
  else { A1 = [w * 100 + r.int(10, 99), 2]; B1 = [w * 100 + r.int(10, 99), 2]; }
  if (r.chance(0.5)) [A1, B1] = [B1, A1];
  const fa = new Frac(A1[0], 10 ** A1[1]), fb = new Frac(B1[0], 10 ** B1[1]), sa = dec(...A1), sb = dec(...B1);
  const pa = dec(A1[0] * 10 ** (2 - A1[1]), 2), pb = dec(B1[0] * 10 ** (2 - B1[1]), 2);
  return {
    prompt: L('Which sign goes in the box?', 'खाने में कौन-सा चिह्न आएगा?'), big: `${sa}  ☐  ${sb}`, ...signChoice(fa.cmp(fb)),
    hints: [L('Write both with the same number of decimal places, for example 0.5 = 0.50.', 'दोनों को दशमलव के बाद बराबर स्थानों में लिखें, जैसे 0.5 = 0.50।'),
      L('A longer decimal is not always bigger.', 'लंबा दशमलव हमेशा बड़ा नहीं होता।')],
    steps: [L(`${sa} = ${pa} and ${sb} = ${pb}.`, `${sa} = ${pa} और ${sb} = ${pb}।`), compareStep(sa, sb, fa.cmp(fb))],
  };
};

GEN.decadd = (r, p) => {
  const op = r.pick(p.ops ?? ['+', '-']);
  const pa = r.int(1, 2), pb = r.int(1, 2);
  let a = r.int(10 ** pa, 99 * 10 ** pa), b = r.int(10 ** pb, 99 * 10 ** pb);
  let fa = new Frac(a, 10 ** pa), fb = new Frac(b, 10 ** pb);
  let A1 = [a, pa], B1 = [b, pb];
  if (op === '-' && fa.cmp(fb) < 0) { [fa, fb] = [fb, fa]; [A1, B1] = [B1, A1]; }
  const res = op === '+' ? fa.add(fb) : fa.sub(fb), sym = op === '+' ? '+' : '−';
  const sa = dec(...A1), sb = dec(...B1), P = Math.max(pa, pb);
  const la = dec(A1[0] * 10 ** (P - A1[1]), P), lb = dec(B1[0] * 10 ** (P - B1[1]), P);
  return {
    prompt: L(op === '+' ? 'Add.' : 'Subtract.', op === '+' ? 'जोड़ें।' : 'घटाएँ।'), big: `${sa} ${sym} ${sb} = ?`, answer: A.dec(res),
    hints: [L('Line up the decimal points. Fill empty places with 0.', 'दशमलव बिंदुओं को एक सीध में रखें। खाली स्थानों में 0 लिखें।')],
    steps: [L(`${la} ${sym} ${lb}`), L(`= ${dec(Math.round(res.valueOf() * 10 ** P), P)}.`, `= ${dec(Math.round(res.valueOf() * 10 ** P), P)}।`)],
  };
};

GEN.decunits = (r) => {
  const mode = r.pick(['cm-m', 'g-kg', 'mixed-kg', 'mixed-m', 'ml-l']);
  if (mode === 'cm-m') { const c = r.int(5, 399); return {
    prompt: L('Write in metres.', 'मीटर में लिखें।'), big: L(`${c} cm = ? m`, `${c} सेमी = ? मी`), answer: A.dec(new Frac(c, 100)),
    hints: [L('100 cm = 1 m, so divide by 100.', '100 सेमी = 1 मी, इसलिए 100 से भाग दें।')],
    steps: [L(`${c} ÷ 100 = ${decStr(new Frac(c, 100))} m.`, `${c} ÷ 100 = ${decStr(new Frac(c, 100))} मी।`)] }; }
  if (mode === 'g-kg' || mode === 'ml-l') {
    const g = r.int(5, 2999), [u, U, uh, Uh] = mode === 'g-kg' ? ['g', 'kg', 'ग्रा', 'किग्रा'] : ['ml', 'l', 'मिली', 'ली'];
    return {
      prompt: L(`Write in ${U === 'kg' ? 'kilograms' : 'litres'}.`, `${U === 'kg' ? 'किलोग्राम' : 'लीटर'} में लिखें।`), big: L(`${g} ${u} = ? ${U}`, `${g} ${uh} = ? ${Uh}`), answer: A.dec(new Frac(g, 1000)),
      hints: [L(`1000 ${u} = 1 ${U}, so divide by 1000.`, `1000 ${uh} = 1 ${Uh}, इसलिए 1000 से भाग दें।`)],
      steps: [L(`${g} ÷ 1000 = ${decStr(new Frac(g, 1000))} ${U}.`, `${g} ÷ 1000 = ${decStr(new Frac(g, 1000))} ${Uh}।`)],
    };
  }
  if (mode === 'mixed-kg') { const a = r.int(1, 9), b = r.int(1, 999), f = new Frac(a * 1000 + b, 1000); return {
    prompt: L('Write in kilograms.', 'किलोग्राम में लिखें।'), big: L(`${a} kg ${b} g = ? kg`, `${a} किग्रा ${b} ग्रा = ? किग्रा`), answer: A.dec(f),
    hints: [L('1000 g = 1 kg. Grams take three places after the point.', '1000 ग्रा = 1 किग्रा। ग्राम दशमलव के बाद तीन स्थान लेते हैं।')],
    steps: [L(`${b} g = ${decStr(new Frac(b, 1000))} kg, so ${a} kg ${b} g = ${decStr(f)} kg.`, `${b} ग्रा = ${decStr(new Frac(b, 1000))} किग्रा, इसलिए ${a} किग्रा ${b} ग्रा = ${decStr(f)} किग्रा।`)] }; }
  const a = r.int(1, 20), b = r.int(1, 99), f = new Frac(a * 100 + b, 100);
  return {
    prompt: L('Write in metres.', 'मीटर में लिखें।'), big: L(`${a} m ${b} cm = ? m`, `${a} मी ${b} सेमी = ? मी`), answer: A.dec(f),
    hints: [L('100 cm = 1 m. Centimetres take two places after the point.', '100 सेमी = 1 मी। सेंटीमीटर दशमलव के बाद दो स्थान लेते हैं।')],
    steps: [L(`${b} cm = ${dec(b, 2)} m, so ${a} m ${b} cm = ${dec(a * 100 + b, 2)} m.`, `${b} सेमी = ${dec(b, 2)} मी, इसलिए ${a} मी ${b} सेमी = ${dec(a * 100 + b, 2)} मी।`)],
  };
};

GEN.decmul = (r, p) => {
  const mode = r.pick(p.modes ?? ['pow10', 'whole']);
  if (mode === 'pow10') {
    const pl = r.int(1, 2), x = r.int(11, 999), fx = new Frac(x, 10 ** pl), k = r.pick([10, 100, 1000]), mul = r.chance(0.5);
    const res = mul ? fx.mul(k) : fx.div(k), z = String(k).length - 1;
    return {
      prompt: L(mul ? 'Multiply.' : 'Divide.', mul ? 'गुणा करें।' : 'भाग दें।'), big: `${dec(x, pl)} ${mul ? '×' : '÷'} ${k} = ?`, answer: A.dec(res),
      hints: [mul ? L(`Multiplying by ${k} moves the decimal point ${z} place${z > 1 ? 's' : ''} to the right.`, `${k} से गुणा करने पर दशमलव बिंदु ${z} स्थान दाईं ओर खिसकता है।`)
        : L(`Dividing by ${k} moves the decimal point ${z} place${z > 1 ? 's' : ''} to the left.`, `${k} से भाग देने पर दशमलव बिंदु ${z} स्थान बाईं ओर खिसकता है।`)],
      steps: [L(`${dec(x, pl)} ${mul ? '×' : '÷'} ${k} = ${decStr(res)}.`, `${dec(x, pl)} ${mul ? '×' : '÷'} ${k} = ${decStr(res)}।`)],
    };
  }
  if (mode === 'dec') {
    const a = r.int(1, 9), b = r.int(2, 9), pa = r.int(1, 2), res = new Frac(a * b, 10 ** (pa + 1));
    return {
      prompt: L('Multiply.', 'गुणा करें।'), big: `${dec(a, pa)} × ${dec(b, 1)} = ?`, answer: A.dec(res),
      hints: [L('Multiply as whole numbers, then count the decimal places in both numbers.', 'पूर्ण संख्याओं की तरह गुणा करें, फिर दोनों संख्याओं के दशमलव स्थान गिनें।')],
      steps: [L(`${a} × ${b} = ${a * b}. There are ${pa + 1} decimal places in all, so the answer is ${decStr(res)}.`, `${a} × ${b} = ${a * b}। कुल ${pa + 1} दशमलव स्थान हैं, इसलिए उत्तर ${decStr(res)} है।`)],
    };
  }
  const pl = r.int(1, 2), x = r.int(11, 99 * 10 ** pl), k = r.int(2, 9), res = new Frac(x * k, 10 ** pl);
  return {
    prompt: L('Multiply.', 'गुणा करें।'), big: `${dec(x, pl)} × ${k} = ?`, answer: A.dec(res),
    hints: [L('Multiply as whole numbers, then put the point back with the same number of decimal places.', 'पूर्ण संख्याओं की तरह गुणा करें, फिर उतने ही दशमलव स्थान रखकर बिंदु लगाएँ।')],
    steps: [L(`${x} × ${k} = ${x * k}. With ${pl} decimal place${pl > 1 ? 's' : ''}: ${decStr(res)}.`, `${x} × ${k} = ${x * k}। ${pl} दशमलव स्थान के साथ: ${decStr(res)}।`)],
  };
};

/* ---------- Percentages ---------- */
GEN.pctconvert = (r, p) => {
  const mode = r.pick(p.modes ?? ['p2f', 'f2p', 'd2p']);
  if (mode === 'p2f') {
    const pc = r.pick([5, 10, 12, 15, 20, 25, 30, 35, 40, 45, 60, 75, 80]), f = new Frac(pc, 100);
    return {
      prompt: L('Write as a fraction in simplest form.', 'सरलतम रूप में भिन्न के रूप में लिखें।'), big: `${pc}% = ?`, answer: A.frac(f, true),
      hints: [L('Per cent means “out of 100”.', 'प्रतिशत का मतलब है “100 में से”।')],
      steps: [L(`${pc}% = ${pc}/100 = ${fstr(f)}.`, `${pc}% = ${pc}/100 = ${fstr(f)}।`)],
    };
  }
  if (mode === 'd2p') {
    const k = r.int(1, 99), f = new Frac(k, 100);
    return {
      prompt: L('Write as a percentage.', 'प्रतिशत के रूप में लिखें।'), big: `${dec(k, 2)} = ?%`, answer: A.pct(k),
      hints: [L('Multiply by 100.', '100 से गुणा करें।')],
      steps: [L(`${dec(k, 2)} × 100 = ${k}%.`, `${dec(k, 2)} × 100 = ${k}%।`)],
    };
  }
  const n = r.pick([2, 4, 5, 10, 20, 25, 50]), k = r.int(1, n - 1), pc = k * 100 / n;
  return {
    prompt: L('Write as a percentage.', 'प्रतिशत के रूप में लिखें।'), big: `${k}/${n} = ?%`, answer: A.pct(pc),
    hints: [L(`Make the bottom 100: multiply top and bottom by ${100 / n}.`, `नीचे की संख्या 100 बनाएँ: ऊपर और नीचे दोनों को ${100 / n} से गुणा करें।`)],
    steps: [L(`${k}/${n} = ${pc}/100 = ${pc}%.`, `${k}/${n} = ${pc}/100 = ${pc}%।`)],
  };
};

GEN.pctof = (r) => {
  const pc = r.pick([5, 10, 15, 20, 25, 30, 40, 50, 60, 75]), unit = 100 / gcd(pc, 100), Q = unit * r.int(1, Math.max(1, Math.floor(600 / unit)));
  const ans = pc * Q / 100;
  return {
    prompt: L('Find the answer.', 'उत्तर ज्ञात करें।'), big: L(`${pc}% of ${Q} = ?`, `${Q} का ${pc}% = ?`), answer: A.int(ans),
    hints: [L(`${pc}% means ${pc} out of every 100. You can find 10% first by dividing by 10.`, `${pc}% का मतलब है हर 100 में से ${pc}। पहले 10 से भाग देकर 10% निकाल सकते हैं।`)],
    steps: [L(`${pc}/100 × ${Q} = ${pc * Q}/100 = ${ans}.`, `${pc}/100 × ${Q} = ${pc * Q}/100 = ${ans}।`)],
  };
};

GEN.pctfind = (r) => {
  const whole = r.pick([20, 25, 40, 50, 80, 200, 250, 400, 500]);
  const options = [5, 10, 20, 25, 30, 40, 50, 60, 75, 80].filter(pc => (pc * whole) % 100 === 0);
  const pc = r.pick(options), part = pc * whole / 100;
  return {
    prompt: L(`What percentage of ${whole} is ${part}?`, `${part}, ${whole} का कितना प्रतिशत है?`), answer: A.pct(pc),
    hints: [L('Write it as a fraction, part over whole, then multiply by 100.', 'इसे भिन्न (भाग/पूरा) के रूप में लिखें, फिर 100 से गुणा करें।')],
    steps: [L(`${part}/${whole} × 100 = ${pc}%.`, `${part}/${whole} × 100 = ${pc}%।`)],
  };
};

GEN.profit = (r) => {
  const mode = r.pick(['amount', 'percent', 'sp']);
  if (mode === 'amount') {
    const cp = 10 * r.int(5, 90), d = 5 * r.int(1, 20), gain = r.chance(0.5), sp = gain ? cp + d : cp - d;
    return {
      prompt: gain ? L(`A shopkeeper buys a fan for ₹${cp} and sells it for ₹${sp}. What is the profit?`, `एक दुकानदार ₹${cp} में पंखा खरीदकर ₹${sp} में बेचता है। लाभ कितना है?`)
        : L(`A shopkeeper buys a fan for ₹${cp} and sells it for ₹${sp}. What is the loss?`, `एक दुकानदार ₹${cp} में पंखा खरीदकर ₹${sp} में बेचता है। हानि कितनी है?`),
      answer: A.int(d),
      hints: [gain ? L('Profit = selling price − cost price.', 'लाभ = विक्रय मूल्य − क्रय मूल्य।') : L('Loss = cost price − selling price.', 'हानि = क्रय मूल्य − विक्रय मूल्य।')],
      steps: [gain ? L(`₹${sp} − ₹${cp} = ₹${d}.`, `₹${sp} − ₹${cp} = ₹${d}।`) : L(`₹${cp} − ₹${sp} = ₹${d}.`, `₹${cp} − ₹${sp} = ₹${d}।`)],
    };
  }
  const pc = r.pick([5, 10, 20, 25]), cp = 100 * r.int(2, 20), gain = pc * cp / 100;
  if (mode === 'percent') return {
    prompt: L(`A bicycle bought for ₹${cp} is sold for ₹${cp + gain}. What is the profit percentage?`, `₹${cp} में खरीदी गई साइकिल ₹${cp + gain} में बेची जाती है। लाभ प्रतिशत कितना है?`),
    answer: A.pct(pc), hints: [L('Profit % = profit ÷ cost price × 100.', 'लाभ % = लाभ ÷ क्रय मूल्य × 100।')],
    steps: [L(`Profit = ₹${gain}. ${gain}/${cp} × 100 = ${pc}%.`, `लाभ = ₹${gain}। ${gain}/${cp} × 100 = ${pc}%।`)],
  };
  return {
    prompt: L(`A bicycle bought for ₹${cp} is sold at a profit of ${pc}%. What is the selling price?`, `₹${cp} में खरीदी गई साइकिल ${pc}% लाभ पर बेची जाती है। विक्रय मूल्य क्या है?`),
    answer: A.int(cp + gain), hints: [L('Find the profit first, then add it to the cost price.', 'पहले लाभ निकालें, फिर उसे क्रय मूल्य में जोड़ें।')],
    steps: [L(`${pc}% of ₹${cp} = ₹${gain}.`, `₹${cp} का ${pc}% = ₹${gain}।`), L(`₹${cp} + ₹${gain} = ₹${cp + gain}.`, `₹${cp} + ₹${gain} = ₹${cp + gain}।`)],
  };
};

GEN.si = (r) => {
  const P = 500 * r.int(1, 40), R = r.int(2, 12), T = r.int(1, 5), I = P * R * T / 100;
  const amount = r.chance(0.3);
  return {
    prompt: amount ? L(`₹${P} is deposited at ${R}% simple interest a year for ${T} year${T > 1 ? 's' : ''}. What is the amount at the end?`,
      `₹${P} को ${R}% वार्षिक साधारण ब्याज पर ${T} वर्ष के लिए जमा किया गया। अंत में कुल राशि कितनी होगी?`)
      : L(`Find the simple interest on ₹${P} at ${R}% a year for ${T} year${T > 1 ? 's' : ''}.`, `₹${P} पर ${R}% वार्षिक दर से ${T} वर्ष का साधारण ब्याज ज्ञात करें।`),
    answer: A.int(amount ? P + I : I),
    hints: [L('Simple interest = P × R × T ÷ 100.', 'साधारण ब्याज = P × R × T ÷ 100।')],
    steps: [L(`${P} × ${R} × ${T} ÷ 100 = ₹${I}.`, `${P} × ${R} × ${T} ÷ 100 = ₹${I}।`), ...(amount ? [L(`₹${P} + ₹${I} = ₹${P + I}.`, `₹${P} + ₹${I} = ₹${P + I}।`)] : [])],
  };
};

GEN.ci = (r) => {
  const R = r.pick([5, 10]), P = (R === 5 ? 400 : 100) * r.int(5, 50);
  const y1 = P + P * R / 100, y2 = y1 + y1 * R / 100;
  const askCI = r.chance(0.5);
  return {
    prompt: askCI ? L(`Find the compound interest on ₹${P} at ${R}% a year for 2 years, compounded yearly.`, `₹${P} पर ${R}% वार्षिक दर से 2 वर्ष का चक्रवृद्धि ब्याज ज्ञात करें (वार्षिक संयोजन)।`)
      : L(`₹${P} grows at ${R}% compound interest a year. What is the amount after 2 years?`, `₹${P} पर ${R}% वार्षिक चक्रवृद्धि ब्याज लगता है। 2 वर्ष बाद राशि कितनी होगी?`),
    answer: A.int(askCI ? y2 - P : y2),
    hints: [L('Work year by year: each year, interest is on the new amount.', 'साल-दर-साल हल करें: हर साल ब्याज नई राशि पर लगता है।')],
    steps: [L(`Year 1: ₹${P} + ${R}% = ₹${y1}.`, `पहला वर्ष: ₹${P} + ${R}% = ₹${y1}।`), L(`Year 2: ₹${y1} + ${R}% = ₹${y2}.`, `दूसरा वर्ष: ₹${y1} + ${R}% = ₹${y2}।`),
      ...(askCI ? [L(`Interest = ₹${y2} − ₹${P} = ₹${y2 - P}.`, `ब्याज = ₹${y2} − ₹${P} = ₹${y2 - P}।`)] : [])],
  };
};

GEN.discount = (r) => {
  const M = 100 * r.int(2, 50);
  if (r.chance(0.5)) {
    const d = r.pick([5, 10, 15, 20, 25, 30, 40, 50]), off = d * M / 100;
    return {
      prompt: L(`A jacket is marked ₹${M}. The shop gives a ${d}% discount. What is the sale price?`, `एक जैकेट का अंकित मूल्य ₹${M} है। दुकान ${d}% छूट देती है। विक्रय मूल्य क्या है?`),
      answer: A.int(M - off), hints: [L('Find the discount first, then subtract it from the marked price.', 'पहले छूट निकालें, फिर उसे अंकित मूल्य से घटाएँ।')],
      steps: [L(`${d}% of ₹${M} = ₹${off}.`, `₹${M} का ${d}% = ₹${off}।`), L(`₹${M} − ₹${off} = ₹${M - off}.`, `₹${M} − ₹${off} = ₹${M - off}।`)],
    };
  }
  const g = r.pick([5, 12, 18, 28]), tax = g * M / 100;
  return {
    prompt: L(`A school bag costs ₹${M} before GST. GST is ${g}%. What is the price with GST?`, `एक स्कूल बैग का दाम GST से पहले ₹${M} है। GST ${g}% है। GST के साथ दाम क्या है?`),
    answer: A.int(M + tax), hints: [L('Find the GST amount, then add it.', 'GST की राशि निकालें, फिर उसे जोड़ें।')],
    steps: [L(`${g}% of ₹${M} = ₹${tax}.`, `₹${M} का ${g}% = ₹${tax}।`), L(`₹${M} + ₹${tax} = ₹${M + tax}.`, `₹${M} + ₹${tax} = ₹${M + tax}।`)],
  };
};

GEN.pctchange = (r) => {
  const a = r.pick([20, 40, 50, 80, 200, 250, 400, 500]);
  const pc = r.pick([5, 10, 20, 25, 40, 50].filter(x => (x * a) % 100 === 0)), ch = pc * a / 100, up = r.chance(0.5);
  const b = up ? a + ch : a - ch;
  return {
    prompt: up ? L(`The price of a book goes up from ₹${a} to ₹${b}. What is the percentage increase?`, `एक किताब का दाम ₹${a} से बढ़कर ₹${b} हो जाता है। प्रतिशत वृद्धि कितनी है?`)
      : L(`The number of students in a club falls from ${a} to ${b}. What is the percentage decrease?`, `एक क्लब में विद्यार्थियों की संख्या ${a} से घटकर ${b} हो जाती है। प्रतिशत कमी कितनी है?`),
    answer: A.pct(pc), hints: [L('Percentage change = change ÷ original × 100.', 'प्रतिशत बदलाव = बदलाव ÷ मूल मान × 100।')],
    steps: [L(`Change = ${ch}. ${ch}/${a} × 100 = ${pc}%.`, `बदलाव = ${ch}। ${ch}/${a} × 100 = ${pc}%।`)],
  };
};

/* ---------- Ratio and proportion ---------- */
GEN.ratio = (r, p) => {
  let x, y;
  do { x = r.int(1, 9); y = r.int(1, 9); } while (x === y || gcd(x, y) !== 1);
  const k = r.int(2, 12);
  if (r.pick(p.modes ?? ['simplify']) === 'share') {
    const T = (x + y) * k;
    return {
      prompt: L(`Share ₹${T} between Asha and Ravi in the ratio ${x} : ${y}. How much does Asha get?`, `₹${T} को आशा और रवि में ${x} : ${y} के अनुपात में बाँटें। आशा को कितने रुपये मिलेंगे?`),
      answer: A.int(x * k), hints: [L(`There are ${x} + ${y} = ${x + y} equal shares in all.`, `कुल ${x} + ${y} = ${x + y} बराबर हिस्से हैं।`)],
      steps: [L(`One share = ₹${T} ÷ ${x + y} = ₹${k}.`, `एक हिस्सा = ₹${T} ÷ ${x + y} = ₹${k}।`), L(`Asha gets ${x} × ₹${k} = ₹${x * k}.`, `आशा को ${x} × ₹${k} = ₹${x * k} मिलेंगे।`)],
    };
  }
  return {
    prompt: L('Write the ratio in simplest form, like 2:3.', 'अनुपात को सरलतम रूप में लिखें, जैसे 2:3।'), big: `${x * k} : ${y * k} = ?`, answer: A.ratio(x, y),
    hints: [L('Divide both numbers by their HCF.', 'दोनों संख्याओं को उनके म.स. से भाग दें।')],
    steps: [L(`The HCF is ${k}. ${x * k} ÷ ${k} = ${x} and ${y * k} ÷ ${k} = ${y}, so ${x}:${y}.`, `म.स. ${k} है। ${x * k} ÷ ${k} = ${x} और ${y * k} ÷ ${k} = ${y}, इसलिए ${x}:${y}।`)],
  };
};

GEN.unitary = (r) => {
  const things = [L('pens', 'पेन'), L('notebooks', 'कॉपियाँ'), L('kg of rice', 'किलो चावल'), L('bananas', 'केले')];
  const t = r.pick(things), n = r.int(2, 9), u = r.int(3, 60), m = r.int(2, 15);
  return {
    prompt: L(`${n} ${t.en} cost ₹${n * u}. How much do ${m} ${t.en} cost?`, `${n} ${t.hi} का दाम ₹${n * u} है। ${m} ${t.hi} का दाम कितना होगा?`),
    answer: A.int(m * u), hints: [L('Find the cost of one first.', 'पहले एक का दाम निकालें।')],
    steps: [L(`One costs ₹${n * u} ÷ ${n} = ₹${u}.`, `एक का दाम ₹${n * u} ÷ ${n} = ₹${u}।`), L(`${m} cost ${m} × ₹${u} = ₹${m * u}.`, `${m} का दाम ${m} × ₹${u} = ₹${m * u}।`)],
  };
};

GEN.proportion = (r) => {
  const a = r.int(1, 9), b = r.int(2, 12), k = r.int(2, 9);
  return {
    prompt: L('The two ratios are in proportion. Find the missing number.', 'दोनों अनुपात समानुपात में हैं। छूटी हुई संख्या ज्ञात करें।'),
    big: `${a} : ${b} = ${a * k} : ?`, answer: A.int(b * k),
    hints: [L(`What was ${a} multiplied by to get ${a * k}?`, `${a} को किससे गुणा करने पर ${a * k} मिला?`)],
    steps: [L(`${a} × ${k} = ${a * k}, so ${b} × ${k} = ${b * k}.`, `${a} × ${k} = ${a * k}, इसलिए ${b} × ${k} = ${b * k}।`)],
  };
};

GEN.direct = (r) => {
  const t1 = r.int(2, 6), sp = 10 * r.int(3, 9), t2 = r.int(2, 9);
  if (r.chance(0.5)) return {
    prompt: L(`A car travels ${sp * t1} km in ${t1} hours. At the same speed, how far does it travel in ${t2} hours?`, `एक कार ${t1} घंटे में ${sp * t1} किमी चलती है। उसी गति से वह ${t2} घंटे में कितनी दूरी तय करेगी?`),
    answer: A.int(sp * t2), hints: [L('More time, more distance: the same distance each hour.', 'ज़्यादा समय, ज़्यादा दूरी: हर घंटे बराबर दूरी।')],
    steps: [L(`In 1 hour: ${sp * t1} ÷ ${t1} = ${sp} km.`, `1 घंटे में: ${sp * t1} ÷ ${t1} = ${sp} किमी।`), L(`In ${t2} hours: ${t2} × ${sp} = ${sp * t2} km.`, `${t2} घंटे में: ${t2} × ${sp} = ${sp * t2} किमी।`)],
  };
  const kg1 = r.int(2, 6), price = 10 * r.int(4, 20), kg2 = r.int(2, 9);
  return {
    prompt: L(`${kg1} kg of apples cost ₹${kg1 * price}. How much do ${kg2} kg cost?`, `${kg1} किलो सेब का दाम ₹${kg1 * price} है। ${kg2} किलो का दाम कितना होगा?`),
    answer: A.int(kg2 * price), hints: [L('The cost goes up in the same ratio as the weight.', 'दाम उसी अनुपात में बढ़ता है जिसमें वज़न।')],
    steps: [L(`1 kg costs ₹${price}.`, `1 किलो का दाम ₹${price}।`), L(`${kg2} × ₹${price} = ₹${kg2 * price}.`, `${kg2} × ₹${price} = ₹${kg2 * price}।`)],
  };
};

GEN.inverse = (r) => {
  const total = r.pick([24, 36, 48, 60, 72, 120]);
  const divs = []; for (let i = 2; i < total; i++) if (total % i === 0 && total / i <= 30) divs.push(i);
  const w1 = r.pick(divs); let w2; do { w2 = r.pick(divs); } while (w2 === w1);
  return {
    prompt: L(`${w1} workers can paint a school in ${total / w1} days. How many days will ${w2} workers take, working at the same rate?`,
      `${w1} मज़दूर एक स्कूल को ${total / w1} दिन में रंग सकते हैं। उसी गति से ${w2} मज़दूर कितने दिन लेंगे?`),
    answer: A.int(total / w2),
    hints: [L('More workers take fewer days. Workers × days stays the same.', 'ज़्यादा मज़दूर कम दिन लेते हैं। मज़दूर × दिन बराबर रहता है।')],
    steps: [L(`${w1} × ${total / w1} = ${total} worker-days.`, `${w1} × ${total / w1} = ${total} मज़दूर-दिन।`), L(`${total} ÷ ${w2} = ${total / w2} days.`, `${total} ÷ ${w2} = ${total / w2} दिन।`)],
  };
};

/* ---------- Integers and rational numbers ---------- */
GEN.intcompare = (r) => {
  let a = r.int(-30, 30), b = r.int(-30, 30);
  if (a >= 0 && b >= 0) a = -a - 1;
  return {
    prompt: L('Which sign goes in the box?', 'खाने में कौन-सा चिह्न आएगा?'), big: `${a}  ☐  ${b}`, ...signChoice(a - b),
    hints: [L('On the number line, numbers to the right are bigger. −2 is bigger than −9.', 'संख्या रेखा पर दाईं ओर की संख्याएँ बड़ी होती हैं। −2, −9 से बड़ा है।')],
    steps: [compareStep(String(a), String(b), a - b)],
  };
};

GEN.intadd = (r, p) => {
  const op = r.pick(p.ops ?? ['+', '-']);
  let a, b;
  do { a = r.int(-20, 20); b = r.int(-20, 20); } while (!a || !b || (a > 0 && b > 0));
  const ans = op === '+' ? a + b : a - b;
  return {
    prompt: L('Find the answer.', 'उत्तर ज्ञात करें।'), big: `${par(a)} ${op === '+' ? '+' : '−'} ${par(b)} = ?`, answer: A.int(ans),
    hints: op === '+'
      ? [L('Same signs: add and keep the sign. Different signs: subtract and keep the sign of the bigger one.', 'एक जैसे चिह्न: जोड़ें और वही चिह्न रखें। अलग चिह्न: घटाएँ और बड़ी संख्या का चिह्न रखें।')]
      : [L(`Subtracting a number is the same as adding its opposite: ${par(a)} − ${par(b)} = ${par(a)} + ${par(-b)}.`, `किसी संख्या को घटाना उसकी उलटी संख्या जोड़ने जैसा है: ${par(a)} − ${par(b)} = ${par(a)} + ${par(-b)}।`)],
    steps: [op === '-' ? L(`${par(a)} − ${par(b)} = ${par(a)} + ${par(-b)} = ${ans}.`, `${par(a)} − ${par(b)} = ${par(a)} + ${par(-b)} = ${ans}।`)
      : L(`${par(a)} + ${par(b)} = ${ans}.`, `${par(a)} + ${par(b)} = ${ans}।`)],
  };
};

GEN.intmul = (r) => {
  let a, b;
  do { a = r.int(-12, 12); b = r.int(-12, 12); } while (!a || !b || (a > 0 && b > 0));
  const div = r.chance(0.5), N = a * b;
  const sign = L('Same signs give a positive answer. Different signs give a negative answer.', 'एक जैसे चिह्न से धनात्मक उत्तर मिलता है। अलग चिह्न से ऋणात्मक।');
  if (div) return {
    prompt: L('Divide.', 'भाग दें।'), big: `${par(N)} ÷ ${par(b)} = ?`, answer: A.int(a), hints: [sign],
    steps: [L(`${Math.abs(N)} ÷ ${Math.abs(b)} = ${Math.abs(a)}, and the sign is ${a < 0 ? 'negative' : 'positive'}: ${a}.`, `${Math.abs(N)} ÷ ${Math.abs(b)} = ${Math.abs(a)}, और चिह्न ${a < 0 ? 'ऋणात्मक' : 'धनात्मक'} है: ${a}।`)],
  };
  return {
    prompt: L('Multiply.', 'गुणा करें।'), big: `${par(a)} × ${par(b)} = ?`, answer: A.int(N), hints: [sign],
    steps: [L(`${Math.abs(a)} × ${Math.abs(b)} = ${Math.abs(N)}, and the sign is ${N < 0 ? 'negative' : 'positive'}: ${N}.`, `${Math.abs(a)} × ${Math.abs(b)} = ${Math.abs(N)}, और चिह्न ${N < 0 ? 'ऋणात्मक' : 'धनात्मक'} है: ${N}।`)],
  };
};

GEN.rational = (r) => {
  const [a, b] = coprimePair(r, 2, 9), k = r.int(2, 6);
  if (r.chance(0.5)) {
    const topNeg = r.chance(0.5), shown = topNeg ? `${-a * k}/${b * k}` : `${a * k}/${-b * k}`;
    return {
      prompt: L('Write in standard form (simplest form, minus sign on top).', 'मानक रूप में लिखें (सरलतम रूप, ऋण चिह्न ऊपर)।'), big: `${shown} = ?`, answer: A.frac(new Frac(-a, b), true),
      hints: [L('Divide the top and the bottom by their HCF, and keep the minus sign on the top.', 'ऊपर और नीचे को उनके म.स. से भाग दें, और ऋण चिह्न ऊपर रखें।')],
      steps: [L(`HCF of ${a * k} and ${b * k} is ${k}: ${shown} = ${-a}/${b}.`, `${a * k} और ${b * k} का म.स. ${k} है: ${shown} = ${-a}/${b}।`)],
    };
  }
  let [c, d] = coprimePair(r, 2, 9);
  if (c * b === a * d) [c, d] = [d - 1 || 1, d];
  const fa = new Frac(-a, b), fb = new Frac(-c, d), cmp = fa.cmp(fb), lc = lcm(b, d);
  return {
    prompt: L('Which sign goes in the box?', 'खाने में कौन-सा चिह्न आएगा?'), big: `${-a}/${b}  ☐  ${-c}/${d}`, ...signChoice(cmp),
    hints: [L('Make the denominators the same. For negative numbers, the one closer to 0 is bigger.', 'हर बराबर करें। ऋणात्मक संख्याओं में जो 0 के ज़्यादा पास है, वह बड़ी है।')],
    steps: [L(`${-a}/${b} = ${-a * lc / b}/${lc} and ${-c}/${d} = ${-c * lc / d}/${lc}.`, `${-a}/${b} = ${-a * lc / b}/${lc} और ${-c}/${d} = ${-c * lc / d}/${lc}।`), compareStep(`${-a}/${b}`, `${-c}/${d}`, cmp)],
  };
};

GEN.ratops = (r) => {
  const [a, b] = coprimePair(r, 2, 9), [c, d] = coprimePair(r, 2, 9), sa = r.sign(), sc = r.sign(), op = r.pick(['+', '-', '×']);
  const f1 = new Frac(sa * a, b), f2 = new Frac(sc * c, d), res = op === '+' ? f1.add(f2) : op === '-' ? f1.sub(f2) : f1.mul(f2);
  const t1 = `${sa * a}/${b}`, t2 = sc < 0 ? `(${-c}/${d})` : `${c}/${d}`;
  const lc = lcm(b, d);
  return {
    prompt: L('Find the answer.', 'उत्तर ज्ञात करें।'), big: `${t1} ${op === '-' ? '−' : op} ${t2} = ?`, answer: A.frac(res),
    hints: op === '×' ? [L('Multiply tops and bottoms. Then decide the sign.', 'ऊपर-ऊपर और नीचे-नीचे गुणा करें। फिर चिह्न तय करें।')]
      : [L(`Use the common denominator ${lc}.`, `साझा हर ${lc} का उपयोग करें।`)],
    steps: op === '×'
      ? [L(`${sa * a} × ${sc * c} = ${sa * sc * a * c} and ${b} × ${d} = ${b * d}, so ${fstr(res)}.`, `${sa * a} × ${sc * c} = ${sa * sc * a * c} और ${b} × ${d} = ${b * d}, इसलिए ${fstr(res)}।`)]
      : [L(`${sa * a * lc / b}/${lc} ${op === '-' ? '−' : '+'} ${par(sc * c * lc / d)}/${lc} = ${fstr(res)}.`, `${sa * a * lc / b}/${lc} ${op === '-' ? '−' : '+'} ${par(sc * c * lc / d)}/${lc} = ${fstr(res)}।`)],
  };
};
