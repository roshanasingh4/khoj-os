// Detector tests on the fixture pages, in headless Chromium. Runs in GitHub Actions only.
//   node detector.test.mjs
// Each fixture says what it expects in <meta name="khoj-expect" content="kind,kind">; negatives expect nothing.
import { chromium } from 'playwright';
import { readdirSync, readFileSync } from 'node:fs';
import { fileURLToPath, pathToFileURL } from 'node:url';
import { dirname, join } from 'node:path';

const here = dirname(fileURLToPath(import.meta.url));
const detector = readFileSync(join(here, '../extension/detector.js'), 'utf8');
const official = readFileSync(join(here, '../www/official-check.js'), 'utf8');
const officialData = JSON.parse(readFileSync(join(here, '../www/data/official.json'), 'utf8'));
const browser = await chromium.launch();
const page = await browser.newPage();
let failed = 0, passed = 0;

function check(name, got, want) {
  const ok = JSON.stringify(got) === JSON.stringify(want);
  console.log(`${ok ? 'ok  ' : 'FAIL'} ${name}: got ${JSON.stringify(got)}${ok ? '' : `, want ${JSON.stringify(want)}`}`);
  ok ? passed++ : failed++;
}

async function detectAt(file, opts = {}) {
  await page.goto(pathToFileURL(file).href);
  await page.waitForTimeout(1500); // fixtures may add fields late, like real scam pages
  await page.addScriptTag({ content: detector });
  return page.evaluate(o => globalThis.KhojSafetyDetector.detect(document, o), opts);
}

for (const kind of ['positive', 'negative']) {
  const dir = join(here, 'fixtures', kind);
  for (const f of readdirSync(dir).filter(f => f.endsWith('.html')).sort()) {
    const html = readFileSync(join(dir, f), 'utf8');
    const want = (html.match(/name="khoj-expect" content="([^"]*)"/)?.[1] || '').split(',').filter(Boolean);
    if (kind === 'positive' && !want.length) { check(`${kind}/${f}`, 'no expectation', 'an expectation'); continue; }
    const r = await detectAt(join(dir, f));
    check(`${kind}/${f}`, r.kinds, want);
  }
}

// On an official site only a UPI PIN request is reported.
check('official site: Aadhaar form', (await detectAt(join(here, 'fixtures/positive/aadhaar-scholarship-hindi.html'), { official: true })).kinds, []);
check('official site: UPI PIN form', (await detectAt(join(here, 'fixtures/positive/upi-pin-scholarship.html'), { official: true })).kinds, ['upi_pin']);
check('lure words found', (await detectAt(join(here, 'fixtures/positive/upi-pin-scholarship.html'))).lure, true);
check('no lure on a plain card form', (await detectAt(join(here, 'fixtures/positive/card-autocomplete.html'))).lure, false);

// "Is this real?" classification.
await page.setContent('<p>x</p>');
await page.addScriptTag({ content: official });
const cases = {
  'scholarships.gov.in': 'official', 'https://www.scholarships.gov.in/fresh/': 'official', 'ncert.nic.in': 'official',
  'jeemain.nta.ac.in': 'official', 'cisce.org': 'official', 'iitb.ac.in': 'academic',
  'scholarships-gov.in': 'lookalike', 'nsp-scholarship.online': 'lookalike', 'gov.in.claim-prize.xyz': 'lookalike',
  'sarkariresult.com': 'lookalike', 'www.gov.uk': 'unknown', 'example.com': 'unknown', '': 'invalid', 'not a site': 'invalid',
};
for (const [host, want] of Object.entries(cases)) {
  const got = await page.evaluate(([h, d]) => globalThis.KhojOfficial.classify(h, d).verdict, [host, officialData]);
  check(`is this real: ${host || '(empty)'}`, got, want);
}

await browser.close();
console.log(`\n${passed} passed, ${failed} failed`);
process.exit(failed ? 1 : 0);
