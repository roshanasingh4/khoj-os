// Segmentation rules, run in Node: Devanagari aksharas, snapping, sentences, chunks, and the highlight timeline.
import { test, expect } from '@playwright/test';
import { aksharas, syllables, words, snap, sentences, chunks, detectLang, codePointToIndex } from '../../www/lib/segment.js';
import { timeline, stepAt } from '../../www/lib/timeline.js';

const parts = s => syllables(s).map(a => a.text);

test('aksharas keep conjuncts, vowel signs and nasal marks together', () => {
  expect(parts('क्षत्रिय')).toEqual(['क्ष', 'त्रि', 'य']);
  expect(parts('स्त्री')).toEqual(['स्त्री']);
  expect(parts('हिन्दी')).toEqual(['हि', 'न्दी']);
  expect(parts('मित्रता')).toEqual(['मि', 'त्र', 'ता']);
  expect(parts('धर्म')).toEqual(['ध', 'र्म']);                 // reph goes with the next consonant
  expect(parts('दुःख')).toEqual(['दुः', 'ख']);                  // visarga stays with its syllable
  expect(parts('अँग्रेज़ी')).toEqual(['अँ', 'ग्रे', 'ज़ी']);      // nukta as a separate mark
  expect(parts('अँग्रेज़ी'.normalize('NFC'))).toEqual(['अँ', 'ग्रे', 'ज़ी'.normalize('NFC')]);
  expect(parts('विद्वान्')).toEqual(['वि', 'द्वा', 'न्']);       // final halant
  expect(parts('क\u094D\u200Dष')).toEqual(['क\u094D\u200Dष']);                     // virama + ZWJ (explicit half form) is still one unit
  expect(parts('संगीत')).toEqual(['सं', 'गी', 'त']);
  expect(parts('हँसना')).toEqual(['हँ', 'स', 'ना']);
  expect(parts('school')).toEqual(['school']);                 // other scripts: the whole word
});

test('words keep combining marks; Hindi story words split at spaces and dandas', () => {
  const ws = words('जुम्मन शेख और अलगू चौधरी में गाढ़ी मित्रता थी। साझेमें खेती होती थी।').map(w => w.text);
  expect(ws).toEqual(['जुम्मन', 'शेख', 'और', 'अलगू', 'चौधरी', 'में', 'गाढ़ी', 'मित्रता', 'थी', 'साझेमें', 'खेती', 'होती', 'थी']);
  expect(words("The postmaster's salary was small.").map(w => w.text)).toEqual(["The", "postmaster's", 'salary', 'was', 'small']);
  expect(words('लेन-देनमें').map(w => w.text)).toEqual(['लेन-देनमें']);
});

test('snap never leaves a range inside a cluster', () => {
  const s = 'मित्रता';
  // a mark that starts on the virama of त्र and ends on the vowel sign
  expect(snap(s, 3, 5)).toEqual([2, 5]);
  expect(snap(s, 1, 2)).toEqual([0, 2]);
  const t = 'स्त्री और';
  expect(snap(t, 2, 3)).toEqual([0, 6]);
});

test('sentences end at dandas and full stops; chunks keep whole sentences', () => {
  const s = sentences('एकको दूसरेपर अटल विश्वास था। जुम्मन जब हज करने गये थे। Then he left.');
  expect(s.map(x => x.text)).toEqual(['एकको दूसरेपर अटल विश्वास था।', 'जुम्मन जब हज करने गये थे।', 'Then he left.']);
  const long = Array.from({ length: 30 }, (_, i) => `Sentence number ${i} is here.`).join(' ');
  const cs = chunks(long, 200);
  expect(cs.length).toBeGreaterThan(3);
  for (const c of cs) { expect(c.text.length).toBeLessThanOrEqual(200); expect(c.text).toMatch(/\.$/); }
  expect(cs.map(c => c.text).join(' ')).toBe(long);
});

test('language detection and code point offsets', () => {
  expect(detectLang('यह हिन्दी है, with some English')).toBe('hi');
  expect(detectLang('Mostly English with एक word')).toBe('en');
  expect(codePointToIndex('a😀b', 2)).toBe(3);
});

test('timeline: word marks widen to words; syllables share the word time by weight', () => {
  const text = 'मित्रता का मूलमन्त्र';
  const ws = words(text);
  const marks = ws.map((w, i) => ({ type: 'word', start: w.start + (i === 0 ? 1 : 0), end: w.end, ms: i * 600 }));
  const wsteps = timeline(text, marks, 1800, 'word');
  expect(wsteps.map(s => text.slice(s.start, s.end))).toEqual(['मित्रता', 'का', 'मूलमन्त्र']);
  const ssteps = timeline(text, marks, 1800, 'syllable');
  expect(ssteps.map(s => text.slice(s.start, s.end))).toEqual(['मि', 'त्र', 'ता', 'का', 'मू', 'ल', 'म', 'न्त्र']);
  for (let i = 1; i < ssteps.length; i++) expect(ssteps[i].ms).toBeGreaterThanOrEqual(ssteps[i - 1].ms);
  expect(ssteps[3].ms).toBe(600);                             // a word's first syllable starts at the word mark
  expect(stepAt(ssteps, 0)).toBe(0);
  expect(stepAt(ssteps, 650)).toBe(3);
  // no marks at all: the audio length is shared among the words
  const est = timeline('one two three', [], 3000, 'word');
  expect(est.length).toBe(3);
  expect(est[0].ms).toBe(0);
  expect(est[1].ms).toBeGreaterThan(500);
  expect(est[2].ms).toBeGreaterThan(est[1].ms);
});

test('a Hindi text layer that lost its vowel signs is recognised', async () => {
  const { devanagariLooksBroken } = await import('../../www/lib/pdftext.js');
  const good = 'जुम्मन शेख और अलगू चौधरी में गाढ़ी मित्रता थी। साझेमें खेती होती थी। कुछ लेन-देनमें भी साझा था। एकको दूसरेपर अटल विश्वास था। जुम्मन जब हज करने गये थे तब अपना घर अलगू को सौंप गये थे।';
  const bad = 'जुम्मन शेख और अलगू चौधरी म गाढ़ मत्रता थी। साझेम खेती होती थी। कुछ लेन-देनम भी साझा था। एकको दूसरेपर अटल वास था। जुम्मन जब हज करने गये थे तब अपना घर अलगू को सप गये थे।';
  expect(devanagariLooksBroken(good)).toBe(false);
  expect(devanagariLooksBroken(bad)).toBe(true);
  expect(devanagariLooksBroken('The postmaster first took up his duties.')).toBe(false);
});
