// The answer checker: numbers in every form, Devanagari digits, units, simplest form, ratios, time, algebra.
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { check, parseNumber, equivalent, parseExpr } from '../../www/js/engine/answer.js';
import { Frac } from '../../www/js/engine/num.js';

const st = (spec, r) => check(spec, r).status;

test('integers, with Devanagari digits, commas, units and minus signs', () => {
  const s = { kind: 'int', value: 1250 };
  for (const r of ['1250', ' 1250 ', '१२५०', '1,250', '₹1250', '1250 cm', 'Rs. 1250', '1250.0']) assert.equal(st(s, r), 'right', r);
  for (const r of ['1251', '125', '-1250']) assert.equal(st(s, r), 'wrong', r);
  assert.equal(st(s, 'abc'), 'retry');
  assert.equal(st(s, ''), 'retry');
  assert.equal(st({ kind: 'int', value: -7 }, '−7'), 'right');
  assert.equal(st({ kind: 'int', value: -7 }, '-7'), 'right');
});

test('fractions, decimals and mixed numbers are equal by value', () => {
  const half = { kind: 'num', value: { n: 3, d: 4 } };
  for (const r of ['3/4', '0.75', '.75', '6/8', '75/100']) assert.equal(st(half, r), 'right', r);
  assert.equal(st(half, '4/3'), 'wrong');
  const mixed = { kind: 'num', value: { n: 7, d: 3 }, form: 'mixed' };
  assert.equal(st(mixed, '2 1/3'), 'right');
  assert.equal(st(mixed, '7/3'), 'retry');
  assert.equal(st(mixed, '2 2/3'), 'wrong');
  const dec = { kind: 'num', value: { n: 3, d: 4 }, form: 'decimal' };
  assert.equal(st(dec, '0.75'), 'right');
  assert.equal(st(dec, '3/4'), 'retry');
  const simplest = { kind: 'frac', value: { n: 3, d: 4 }, simplest: true };
  assert.equal(st(simplest, '3/4'), 'right');
  assert.equal(st(simplest, '6/8'), 'retry');
  assert.equal(st(simplest, '5/8'), 'wrong');
  assert.equal(st({ kind: 'frac', value: { n: 2, d: 1 }, simplest: true }, '4/2'), 'retry');
  assert.equal(st({ kind: 'frac', value: { n: 7, d: 3 }, form: 'improper' }, '2 1/3'), 'retry');
  assert.equal(st({ kind: 'frac', value: { n: 7, d: 3 }, form: 'improper' }, '7/3'), 'right');
});

test('percentages', () => {
  const p = { kind: 'pct', value: 12.5 };
  for (const r of ['12.5', '12.5%', '12.5 %', '१२.५']) assert.equal(st(p, r), 'right', r);
  assert.equal(st(p, '13'), 'wrong');
});

test('ratios and times', () => {
  const r = { kind: 'ratio', value: [2, 3], simplest: true };
  assert.equal(st(r, '2:3'), 'right');
  assert.equal(st(r, '2 : 3'), 'right');
  assert.equal(st(r, '4:6'), 'retry');
  assert.equal(st(r, '3:2'), 'wrong');
  const tm = { kind: 'time', h: 3, m: 5 };
  assert.equal(st(tm, '3:05'), 'right');
  assert.equal(st(tm, '15:05'), 'right');
  assert.equal(st(tm, '3.05'), 'right');
  assert.equal(st(tm, '3:50'), 'wrong');
  assert.equal(st({ kind: 'time', h: 7, m: 0 }, '7'), 'right');
});

test('algebra: equivalent expressions, expanded and factored forms', () => {
  assert.ok(equivalent(parseExpr('2(x+3)'), parseExpr('2x+6')));
  assert.ok(equivalent(parseExpr('(x+2)(x+3)'), parseExpr('x^2+5x+6')));
  assert.ok(!equivalent(parseExpr('x^2+5x+6'), parseExpr('x^2+6x+5')));
  const ex = { kind: 'expr', value: 'x^2+5x+6', form: 'expanded', maxTerms: 3 };
  assert.equal(st(ex, 'x²+5x+6'), 'right');
  assert.equal(st(ex, '6+5x+x^2'), 'right');
  assert.equal(st(ex, '(x+2)(x+3)'), 'retry');
  assert.equal(st(ex, 'x^2+5x+7'), 'wrong');
  const fa = { kind: 'expr', value: '(x+2)(x+3)', form: 'factored' };
  assert.equal(st(fa, '(x+3)(x+2)'), 'right');
  assert.equal(st(fa, 'x^2+5x+6'), 'retry');
  assert.equal(st(fa, '(x+1)(x+6)'), 'wrong');
  assert.equal(st({ kind: 'expr', value: '7a+2b', form: 'expanded', maxTerms: 2 }, '2b + 7a'), 'right');
});

test('multiple choice and several parts', () => {
  assert.equal(st({ kind: 'choice', value: 2, n: 4 }, 2), 'right');
  assert.equal(st({ kind: 'choice', value: 2, n: 4 }, 0), 'wrong');
  assert.equal(st({ kind: 'choice', value: 0, n: 4 }, null), 'retry');
  const m = { kind: 'multi', parts: [{ key: 'q', spec: { kind: 'int', value: 12 } }, { key: 'r', spec: { kind: 'int', value: 3 } }] };
  assert.equal(st(m, { q: '12', r: '3' }), 'right');
  assert.equal(st(m, { q: '12', r: '4' }), 'wrong');
  assert.equal(st(m, { q: '12', r: '' }), 'retry');
});

test('parseNumber keeps exact values', () => {
  assert.ok(parseNumber('0.1').value.eq(new Frac(1, 10)));
  assert.ok(parseNumber('-2 1/2').value.eq(new Frac(-5, 2)));
  assert.equal(parseNumber('1/0'), null);
});
