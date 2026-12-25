// Exact numbers for items and answer checking: integers, fractions (rationals) and decimals.

export function gcd(a, b) {
  a = Math.abs(a); b = Math.abs(b);
  while (b) [a, b] = [b, a % b];
  return a;
}
export function lcm(a, b) { return a && b ? Math.abs(a / gcd(a, b) * b) : 0; }

/** A rational number n/d, always reduced, d > 0. */
export class Frac {
  constructor(n, d = 1) {
    if (!Number.isFinite(n) || !Number.isFinite(d) || d === 0) throw new RangeError('bad fraction');
    if (!Number.isInteger(n) || !Number.isInteger(d)) throw new RangeError('fraction parts must be integers');
    if (d < 0) { n = -n; d = -d; }
    const g = gcd(n, d) || 1;
    this.n = n / g; this.d = d / g;
    if (!Number.isSafeInteger(this.n) || !Number.isSafeInteger(this.d)) throw new RangeError('fraction too large');
  }
  static of(x) {
    if (x instanceof Frac) return x;
    if (typeof x === 'number') {
      if (Number.isInteger(x)) return new Frac(x, 1);
      // Only for exact decimals made by generators (at most 6 places).
      const s = x.toFixed(6).replace(/0+$/, '');
      return parseDecimal(s);
    }
    if (x && typeof x === 'object' && 'n' in x) return new Frac(x.n, x.d ?? 1);
    throw new TypeError('not a number');
  }
  add(o) { o = Frac.of(o); return new Frac(this.n * o.d + o.n * this.d, this.d * o.d); }
  sub(o) { o = Frac.of(o); return new Frac(this.n * o.d - o.n * this.d, this.d * o.d); }
  mul(o) { o = Frac.of(o); return new Frac(this.n * o.n, this.d * o.d); }
  div(o) { o = Frac.of(o); if (o.n === 0) throw new RangeError('divide by zero'); return new Frac(this.n * o.d, this.d * o.n); }
  neg() { return new Frac(-this.n, this.d); }
  pow(k) {
    if (!Number.isInteger(k)) throw new RangeError('integer powers only');
    let r = new Frac(1), b = k < 0 ? new Frac(1).div(this) : this;
    for (let i = 0; i < Math.abs(k); i++) r = r.mul(b);
    return r;
  }
  eq(o) { o = Frac.of(o); return this.n === o.n && this.d === o.d; }
  cmp(o) { o = Frac.of(o); const l = this.n * o.d, r = o.n * this.d; return l < r ? -1 : l > r ? 1 : 0; }
  isInt() { return this.d === 1; }
  valueOf() { return this.n / this.d; }
  toString() { return this.d === 1 ? String(this.n) : `${this.n}/${this.d}`; }
  toJSON() { return { n: this.n, d: this.d }; }
}

/** "12.375" -> Frac. Returns null if it is not a plain decimal. */
export function parseDecimal(s) {
  const m = /^(-?)(\d*)\.?(\d*)$/.exec(s);
  if (!m || (m[2] === '' && m[3] === '')) return null;
  const sign = m[1] ? -1 : 1, whole = m[2] || '0', frac = m[3] || '';
  const d = 10 ** frac.length;
  return new Frac(sign * (Number(whole) * d + Number(frac || '0')), d);
}

/** Integers: plain up to 4 digits, Indian grouping from 5 digits (12,34,567). */
export function fmt(n) {
  if (!Number.isInteger(n)) return String(n);
  const neg = n < 0, s = String(Math.abs(n));
  if (s.length < 5) return (neg ? '-' : '') + s;
  const last3 = s.slice(-3), rest = s.slice(0, -3).replace(/\B(?=(\d{2})+(?!\d))/g, ',');
  return (neg ? '-' : '') + rest + ',' + last3;
}

/** International grouping (1,234,567), for the Indian and international systems skill. */
export function fmtIntl(n) { return String(n).replace(/\B(?=(\d{3})+(?!\d))/g, ','); }

/** A decimal from an integer count of 10^-places: dec(1275, 2) = "12.75". Keeps trailing zeros. */
export function dec(scaled, places) {
  const neg = scaled < 0, s = String(Math.abs(scaled)).padStart(places + 1, '0');
  const out = places ? `${s.slice(0, -places)}.${s.slice(-places)}` : s;
  return (neg ? '-' : '') + out;
}

/** Shortest decimal text for a Frac whose denominator divides a power of ten (else null). */
export function fracToDecimal(f) {
  f = Frac.of(f);
  for (let p = 0; p <= 8; p++) {
    const scale = 10 ** p;
    if ((f.n * scale) % f.d === 0) return dec(f.n * scale / f.d, p);
  }
  return null;
}

/** Fraction text, with a minus sign in front: "-3/4". */
export function fs(n, d) { return d === 1 ? String(n) : `${n}/${d}`; }

/** Mixed number text: 11/4 -> "2 3/4". */
export function mixedStr(f) {
  f = Frac.of(f);
  const w = Math.trunc(f.n / f.d), r = Math.abs(f.n % f.d);
  if (r === 0) return String(w);
  if (w === 0) return f.toString();
  return `${w} ${r}/${f.d}`;
}

const DEVA = '०१२३४५६७८९';
/** Western digits to Devanagari digits (for display, when chosen). */
export function toDeva(s) { return String(s).replace(/[0-9]/g, c => DEVA[c]); }
/** Devanagari (and other Indic) digits to Western digits (for input). */
export function fromIndicDigits(s) {
  return String(s).replace(/[\u0966-\u096F]/g, c => String(c.charCodeAt(0) - 0x966))   // Devanagari
    .replace(/[\u09E6-\u09EF]/g, c => String(c.charCodeAt(0) - 0x9E6))                 // Bengali
    .replace(/[\u0AE6-\u0AEF]/g, c => String(c.charCodeAt(0) - 0xAE6))                 // Gujarati
    .replace(/[\u0A66-\u0A6F]/g, c => String(c.charCodeAt(0) - 0xA66));                // Gurmukhi
}

/** Superscript for exponents in item text: sup(3) = "³". */
export function sup(k) {
  const m = { '-': '⁻', 0: '⁰', 1: '¹', 2: '²', 3: '³', 4: '⁴', 5: '⁵', 6: '⁶', 7: '⁷', 8: '⁸', 9: '⁹' };
  return String(k).split('').map(c => m[c] ?? c).join('');
}

const EN_ONES = ['zero', 'one', 'two', 'three', 'four', 'five', 'six', 'seven', 'eight', 'nine', 'ten', 'eleven', 'twelve',
  'thirteen', 'fourteen', 'fifteen', 'sixteen', 'seventeen', 'eighteen', 'nineteen'];
const EN_TENS = ['', '', 'twenty', 'thirty', 'forty', 'fifty', 'sixty', 'seventy', 'eighty', 'ninety'];
/** English number name, 0 to 999. */
export function wordEn(n) {
  if (n < 20) return EN_ONES[n];
  if (n < 100) return EN_TENS[Math.floor(n / 10)] + (n % 10 ? '-' + EN_ONES[n % 10] : '');
  const h = Math.floor(n / 100), r = n % 100;
  return `${EN_ONES[h]} hundred${r ? ' and ' + wordEn(r) : ''}`;
}

// Hindi number names are irregular from 1 to 99, so they are listed.
const HI = ('शून्य एक दो तीन चार पाँच छह सात आठ नौ दस ग्यारह बारह तेरह चौदह पंद्रह सोलह सत्रह अठारह उन्नीस बीस ' +
  'इक्कीस बाईस तेईस चौबीस पच्चीस छब्बीस सत्ताईस अट्ठाईस उनतीस तीस इकतीस बत्तीस तैंतीस चौंतीस पैंतीस छत्तीस सैंतीस ' +
  'अड़तीस उनतालीस चालीस इकतालीस बयालीस तैंतालीस चवालीस पैंतालीस छियालीस सैंतालीस अड़तालीस उनचास पचास इक्यावन बावन ' +
  'तिरपन चौवन पचपन छप्पन सत्तावन अट्ठावन उनसठ साठ इकसठ बासठ तिरसठ चौंसठ पैंसठ छियासठ सड़सठ अड़सठ उनहत्तर सत्तर ' +
  'इकहत्तर बहत्तर तिहत्तर चौहत्तर पचहत्तर छिहत्तर सतहत्तर अठहत्तर उन्यासी अस्सी इक्यासी बयासी तिरासी चौरासी पचासी ' +
  'छियासी सत्तासी अट्ठासी नवासी नब्बे इक्यानवे बानवे तिरानवे चौरानवे पचानवे छियानवे सत्तानवे अट्ठानवे निन्यानवे').split(' ');
/** Hindi number name, 0 to 999. */
export function wordHi(n) {
  if (n < 100) return HI[n];
  const h = Math.floor(n / 100), r = n % 100;
  return `${HI[h]} सौ${r ? ' ' + HI[r] : ''}`;
}
