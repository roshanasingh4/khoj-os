// Answer checking. Every answer is checked by value (numeric equality of exact rationals) or, for algebra, by
// symbolic equivalence (both expressions agree at many points, in exact arithmetic). Form rules (simplest form,
// "write it as a decimal", "factorise") only ask the student to try again; they never count as wrong.

import { Frac, gcd, parseDecimal, fromIndicDigits } from './num.js';

/** Clean typed text: Indic digits, Unicode minus, spaces, thousands commas, units and the rupee sign. */
export function normalise(s) {
  return fromIndicDigits(String(s ?? ''))
    .replace(/[\u2212\u2013\u2014]/g, '-')      // minus signs and dashes
    .replace(/[\u00D7\u22C5\u00B7]/g, '*')       // × ⋅ ·
    .replace(/\u00F7/g, '/')                      // ÷
    .replace(/\u2044/g, '/')                      // fraction slash
    .replace(/\s+/g, ' ')
    .trim();
}

const UNIT_RE = /^(?:₹|rs\.?|rupees?|रु\.?|रुपये)\s*|\s*(?:₹|rs\.?|rupees?|रुपये|रु\.?|paise|पैसे|cm|mm|km|m|kg|g|ml|l|°|degrees?|डिग्री|सेमी|मिमी|किमी|मी|किग्रा|ग्रा|मिली|ली|sq\.?\s*cm|cm2|cm²|m²|cm³|मिनट|minutes?|min|days?|दिन|hours?|घंटे)\.?$/i;

function stripUnits(s) {
  let prev;
  do { prev = s; s = s.replace(UNIT_RE, '').trim(); } while (s !== prev);
  return s;
}

/**
 * Parse a number the student typed. Returns { value: Frac, form } or null.
 * Forms: 'int', 'decimal', 'fraction', 'mixed', 'percent'.
 */
export function parseNumber(raw, { allowPercent = false } = {}) {
  let s = stripUnits(normalise(raw)).replace(/(\d),(?=\d)/g, '$1');
  let percent = false;
  if (s.endsWith('%')) { percent = true; s = s.slice(0, -1).trim(); }
  if (percent && !allowPercent) return null;
  let m, value, form;
  try {
    if ((m = /^(-?)\s*(\d+)\s+(\d+)\s*\/\s*(\d+)$/.exec(s))) {          // mixed: 2 3/4
      const d = +m[4];
      if (d === 0) return null;
      value = new Frac(+m[2] * d + +m[3], d);
      if (m[1]) value = value.neg();
      form = 'mixed';
    } else if ((m = /^(-?)\s*(\d+)\s*\/\s*(-?)\s*(\d+)$/.exec(s))) {    // fraction: 3/4, -3/4, 3/-4
      if (+m[4] === 0) return null;
      value = new Frac((m[1] ? -1 : 1) * (m[3] ? -1 : 1) * +m[2], +m[4]);
      form = 'fraction';
    } else if (/^-?\d+$/.test(s)) {
      value = new Frac(parseInt(s, 10));
      form = 'int';
    } else if (/^-?\d*\.\d+$/.test(s) || /^-?\d+\.$/.test(s)) {
      value = parseDecimal(s.replace(/\.$/, ''));
      form = 'decimal';
    } else return null;
  } catch { return null; }
  if (percent) { value = value.div(100); form = 'percent'; }
  return { value, form, text: s };
}

/** Is the typed fraction text already in lowest terms? ("6/8" is not.) */
function typedInLowestTerms(text) {
  const m = /(\d+)\s*\/\s*-?\s*(\d+)$/.exec(text);
  if (!m) return true;
  return gcd(+m[1], +m[2]) === 1;
}

/* ---------------- Expressions (algebra) ---------------- */

// Grammar: sum := term (('+'|'-') term)*; term := unary (('*'|'/'|implicit) unary)*; unary := '-' unary | power;
// power := atom ('^' unary)?; atom := number | letter | '(' sum ')'.
function tokenize(s) {
  const out = [];
  let i = 0;
  while (i < s.length) {
    const c = s[i];
    if (c === ' ') { i++; continue; }
    if (/[0-9.]/.test(c)) {
      let j = i;
      while (j < s.length && /[0-9.]/.test(s[j])) j++;
      const t = s.slice(i, j);
      if ((t.match(/\./g) || []).length > 1) throw new SyntaxError('number');
      out.push({ t: 'num', v: parseDecimal(t) });
      i = j; continue;
    }
    if (/[a-zA-Z]/.test(c)) { out.push({ t: 'var', v: c.toLowerCase() }); i++; continue; }
    if ('+-*/^()'.includes(c)) { out.push({ t: c }); i++; continue; }
    if ('²³'.includes(c)) { out.push({ t: '^' }, { t: 'num', v: new Frac(c === '²' ? 2 : 3) }); i++; continue; }
    throw new SyntaxError('char ' + c);
  }
  return out;
}

/** Parse an expression into a tree. Throws SyntaxError on bad input. */
export function parseExpr(raw) {
  const toks = tokenize(normalise(raw));
  let p = 0;
  const peek = () => toks[p], take = () => toks[p++];
  const startsAtom = tk => tk && (tk.t === 'num' || tk.t === 'var' || tk.t === '(');
  function sum() {
    let left = term();
    while (peek() && (peek().t === '+' || peek().t === '-')) {
      const op = take().t;
      left = { op, a: left, b: term() };
    }
    return left;
  }
  function term() {
    let left = unary();
    for (;;) {
      const tk = peek();
      if (tk && (tk.t === '*' || tk.t === '/')) { take(); left = { op: tk.t, a: left, b: unary() }; }
      else if (startsAtom(tk)) left = { op: '*', a: left, b: power(), implicit: true };
      else break;
    }
    return left;
  }
  function unary() {
    if (peek()?.t === '-') { take(); return { op: 'neg', a: unary() }; }
    if (peek()?.t === '+') { take(); return unary(); }
    return power();
  }
  function power() {
    const base = atom();
    if (peek()?.t === '^') { take(); return { op: '^', a: base, b: unary() }; }
    return base;
  }
  function atom() {
    const tk = take();
    if (!tk) throw new SyntaxError('end');
    if (tk.t === 'num') return { op: 'num', v: tk.v };
    if (tk.t === 'var') return { op: 'var', v: tk.v };
    if (tk.t === '(') {
      const e = sum();
      if (take()?.t !== ')') throw new SyntaxError(')');
      return { op: 'paren', a: e };
    }
    throw new SyntaxError('unexpected ' + tk.t);
  }
  const tree = sum();
  if (p !== toks.length) throw new SyntaxError('trailing');
  return tree;
}

export function evalExpr(node, env) {
  switch (node.op) {
    case 'num': return node.v;
    case 'var': if (!(node.v in env)) throw new RangeError('unknown variable'); return env[node.v];
    case 'paren': return evalExpr(node.a, env);
    case 'neg': return evalExpr(node.a, env).neg();
    case '+': return evalExpr(node.a, env).add(evalExpr(node.b, env));
    case '-': return evalExpr(node.a, env).sub(evalExpr(node.b, env));
    case '*': return evalExpr(node.a, env).mul(evalExpr(node.b, env));
    case '/': return evalExpr(node.a, env).div(evalExpr(node.b, env));
    case '^': {
      const e = evalExpr(node.b, env);
      if (!e.isInt() || Math.abs(e.n) > 12) throw new RangeError('exponent');
      return evalExpr(node.a, env).pow(e.n);
    }
  }
  throw new RangeError('node');
}

export function varsOf(node, s = new Set()) {
  if (node.op === 'var') s.add(node.v);
  for (const k of ['a', 'b']) if (node[k]) varsOf(node[k], s);
  return s;
}

const POINTS = [[2, 3, 5], [-3, 7, 2], [5, -2, 11], [7, 4, -3], [-1, -5, 6], [11, 13, 1], [3, 1, 2], [4, 9, -7]];
/** Do two expression trees agree everywhere? Checked exactly at 8 points (enough for school polynomials). */
export function equivalent(t1, t2) {
  const vars = [...new Set([...varsOf(t1), ...varsOf(t2)])].sort();
  if (vars.length > 3) return false;
  let tried = 0;
  for (const pt of POINTS) {
    const env = {};
    vars.forEach((v, i) => { env[v] = new Frac(pt[i]); });
    let a, b;
    try { a = evalExpr(t1, env); b = evalExpr(t2, env); } catch { continue; }
    tried++;
    if (!a.eq(b)) return false;
  }
  return tried >= 5;
}

function hasParens(n) { return n.op === 'paren' || ['a', 'b'].some(k => n[k] && hasParens(n[k])); }
function topTerms(n) {
  if (n.op === '+' || n.op === '-') return topTerms(n.a) + topTerms(n.b);
  return 1;
}
function isProduct(n) {
  if (n.op === 'neg') return isProduct(n.a);
  if (n.op === '^') return n.a.op === 'paren';
  return n.op === '*' && (hasParens(n));
}

/* ---------------- Checking ---------------- */

/**
 * Check a response against an answer spec. Returns
 *   { status: 'right' } | { status: 'wrong' } | { status: 'retry', why: 'empty'|'format'|'simplest'|'decimal'|'fraction'|'mixed'|'expanded'|'factored' }
 * Specs (made by the generators):
 *   { kind: 'int', value }                      a whole number (typed "12", "12.0", "₹12" all count)
 *   { kind: 'num', value: {n,d}, form? }        any number; form 'decimal'|'fraction'|'mixed' asks for that way of writing it
 *   { kind: 'frac', value: {n,d}, simplest? }   a fraction; simplest asks for lowest terms
 *   { kind: 'pct', value }                      a percentage ("25" or "25%")
 *   { kind: 'choice', value: index }            multiple choice
 *   { kind: 'ratio', value: [a,b], simplest? }  "a:b"
 *   { kind: 'time', h, m }                      a clock time "h:mm" (12-hour)
 *   { kind: 'expr', value: 'text', form? }      algebra; form 'expanded' (with maxTerms) or 'factored'
 *   { kind: 'multi', parts: [{ key, spec }] }   several blanks; response is { key: text }
 */
export function check(spec, response) {
  if (spec.kind === 'multi') {
    const results = spec.parts.map(p => check(p.spec, response?.[p.key]));
    const retry = results.find(r => r.status === 'retry');
    if (retry) return retry;
    return { status: results.every(r => r.status === 'right') ? 'right' : 'wrong' };
  }
  if (spec.kind === 'choice') {
    if (response === null || response === undefined || response === '') return { status: 'retry', why: 'empty' };
    return { status: Number(response) === spec.value ? 'right' : 'wrong' };
  }
  const text = normalise(response);
  if (!text) return { status: 'retry', why: 'empty' };

  switch (spec.kind) {
    case 'int': {
      const p = parseNumber(text);
      if (!p) return { status: 'retry', why: 'format' };
      return { status: p.value.eq(new Frac(spec.value)) ? 'right' : 'wrong' };
    }
    case 'pct': {
      const p = parseNumber(text.endsWith('%') ? text : text + '%', { allowPercent: true });
      if (!p) return { status: 'retry', why: 'format' };
      return { status: p.value.eq(Frac.of(spec.value).div(100)) ? 'right' : 'wrong' };
    }
    case 'num':
    case 'frac': {
      const p = parseNumber(text);
      if (!p) return { status: 'retry', why: 'format' };
      const want = Frac.of(spec.value);
      if (!p.value.eq(want)) return { status: 'wrong' };
      const form = spec.form || (spec.kind === 'frac' ? 'fraction' : null);
      if (form === 'decimal' && !(p.form === 'decimal' || p.form === 'int')) return { status: 'retry', why: 'decimal' };
      if (form === 'fraction' && p.form === 'decimal' && !want.isInt()) return { status: 'retry', why: 'fraction' };
      if (form === 'mixed' && Math.abs(want.n) > want.d && !want.isInt() && p.form !== 'mixed') return { status: 'retry', why: 'mixed' };
      if (form === 'improper' && !want.isInt() && p.form !== 'fraction') return { status: 'retry', why: 'fraction' };
      if (spec.simplest && !typedInLowestTerms(p.text)) return { status: 'retry', why: 'simplest' };
      if (spec.simplest && p.form === 'fraction' && want.isInt()) return { status: 'retry', why: 'simplest' };
      return { status: 'right' };
    }
    case 'ratio': {
      const m = /^(\d+(?:\.\d+)?)\s*[:∶]\s*(\d+(?:\.\d+)?)$/.exec(text);
      if (!m) return { status: 'retry', why: 'format' };
      const a = parseDecimal(m[1]), b = parseDecimal(m[2]);
      if (b.n === 0) return { status: 'wrong' };
      const [wa, wb] = spec.value;
      if (!a.mul(wb).eq(b.mul(wa))) return { status: 'wrong' };
      if (spec.simplest && !(a.isInt() && b.isInt() && gcd(a.n, b.n) === 1)) return { status: 'retry', why: 'simplest' };
      return { status: 'right' };
    }
    case 'time': {
      const m = /^(\d{1,2})(?:\s*[:.]\s*(\d{2}))?$/.exec(text.replace(/\s*(am|pm|बजे)$/i, ''));
      if (!m) return { status: 'retry', why: 'format' };
      const h = +m[1], mi = m[2] ? +m[2] : 0;
      const norm = x => ((x % 12) + 12) % 12;
      return { status: norm(h) === norm(spec.h) && mi === spec.m ? 'right' : 'wrong' };
    }
    case 'expr': {
      let got, want;
      try { got = parseExpr(text); } catch { return { status: 'retry', why: 'format' }; }
      want = parseExpr(spec.value);
      if (!equivalent(got, want)) return { status: 'wrong' };
      if (spec.form === 'expanded' && (hasParens(got) || topTerms(got) > (spec.maxTerms ?? 99))) return { status: 'retry', why: 'expanded' };
      if (spec.form === 'factored' && !isProduct(got)) return { status: 'retry', why: 'factored' };
      return { status: 'right' };
    }
  }
  throw new Error('unknown answer kind ' + spec.kind);
}

/** The response that a perfect student would give, for tests and the test hooks. */
export function canonicalResponse(spec) {
  if (spec.kind === 'multi') return Object.fromEntries(spec.parts.map(p => [p.key, canonicalResponse(p.spec)]));
  if (spec.kind === 'choice') return spec.value;
  return spec.display;
}
