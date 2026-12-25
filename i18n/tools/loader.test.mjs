// Unit tests for the shared JS loader. Run in CI: node --test i18n/tools/
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { LANGUAGES, chain, format, parse, placeholders, catalog, normalize, load } from '../../web/www/shared/i18n/i18n.js';

test('eight languages, each in its own script', () => {
  assert.deepEqual(LANGUAGES.map(l => l.name), ['English', 'हिन्दी', 'मराठी', 'বাংলা', 'தமிழ்', 'తెలుగు', 'ગુજરાતી', 'ಕನ್ನಡ']);
});

test('JS and Go language lists agree', () => {
  const go = readFileSync(new URL('../languages.go', import.meta.url), 'utf8');
  for (const l of LANGUAGES) {
    assert.ok(go.includes(`{"${l.code}", "${l.name}", "${l.english}", "${l.script}", "${l.bcp47}", "${l.posix}", "${l.font}"}`), l.code);
  }
});

test('fallback chain', () => {
  assert.deepEqual(chain('mr'), ['mr', 'hi', 'en']);
  assert.deepEqual(chain('ta_IN.UTF-8'), ['ta', 'en']);
  assert.deepEqual(chain('ta', 'hi'), ['ta', 'hi', 'en']);
  assert.deepEqual(chain('mr', { mr: 'en' }), ['mr', 'en']);
  assert.deepEqual(chain('en'), ['en']);
  assert.deepEqual(chain('xx'), ['en']);
  assert.equal(normalize('KN-in'), 'kn');
});

test('ICU subset', () => {
  const p = '{count, plural, =0 {No books} one {# book} other {# books}}';
  assert.equal(format('Hello, {name}!', { name: 'Asha' }), 'Hello, Asha!');
  assert.equal(format(p, { count: 0 }), 'No books');
  assert.equal(format(p, { count: 1 }), '1 book');
  assert.equal(format(p, { count: 123456 }), '1,23,456 books');
  assert.equal(format('{n, plural, one {# किताब} other {# किताबें}}', { n: 0 }, 'hi'), '0 किताब');
  assert.equal(format('{n, plural, one {# पुस्तक} other {# पुस्तके}}', { n: 0 }, 'mr'), '0 पुस्तके');
  assert.equal(format('{g, select, female {She} male {He} other {They}} left', { g: 'female' }), 'She left');
  assert.equal(format('{g, select, female {She} male {He} other {They}} left', {}), 'They left');
  assert.equal(format("It''s '{literal}'"), "It's {literal}");
  assert.equal(format("don't"), "don't");
  assert.equal(format('{n, selectordinal, one {#st} two {#nd} few {#rd} other {#th}}', { n: 22 }), '22nd');
  assert.equal(format('{n, plural, other {{g, select, other {# x}}}}', { n: 3 }), '3 x');
  assert.equal(format('{n, number}', { n: 1234567 }, 'mr'), '12,34,567');
});

test('bad syntax is rejected by parse', () => {
  for (const m of ['{', '}', '{n, plural, one {x}}', '{n, bogus}', '{n, select, other {x}']) assert.throws(() => parse(m), SyntaxError, m);
});

test('placeholders', () => {
  const p = placeholders('{name} has {count, plural, one {# book} other {# books}}');
  assert.deepEqual([...p.keys()].sort(), ['count', 'name']);
  assert.deepEqual([...p.get('count')], ['plural']);
});

test('catalog lookup along the chain', async () => {
  const files = { 'x/en.json': { '@meta': {}, a: 'A', b: 'B', n: '{n} left' }, 'x/hi.json': { a: 'अ', n: '{n} बचे' }, 'x/mr.json': { n: '{n} उरले' } };
  const fetch = async url => (files[url] ? { ok: true, json: async () => files[url] } : { ok: false });
  const cat = await load('x/', 'mr', { fetch });
  assert.equal(cat.t('a'), 'अ');
  assert.equal(cat.source('a'), 'hi');
  assert.equal(cat.t('n', { n: 3 }), '3 उरले');
  assert.equal(cat.t('b'), 'B');
  assert.equal(cat.t('zzz'), 'zzz');
  assert.equal(catalog('ta', { en: { a: 'A' }, hi: { a: 'अ' } }).t('a'), 'A');
  await assert.rejects(load('none/', 'hi', { fetch }));
});
