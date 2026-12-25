import fs from 'node:fs';
import { expect } from '@playwright/test';

export const SHOTS = new URL('../shots/', import.meta.url).pathname;
fs.mkdirSync(SHOTS, { recursive: true });

export async function control(page, body) {
  const r = await page.request.post('/test-control', { data: body });
  expect(r.ok()).toBeTruthy();
}

export async function openStory(page, lang = 'en', { settings, theme } = {}) {
  await page.addInitScript(([s, th]) => {
    localStorage.setItem('khoj.reader', JSON.stringify(s || {}));
    localStorage.setItem('khoj.a11y', JSON.stringify(th || {}));
  }, [settings, theme]);
  await page.goto(`/test/story.html?lang=${lang}`);
  await page.waitForSelector('html[data-ready="1"]');
}

export async function shot(page, name, opts = {}) {
  await page.waitForTimeout(150);
  await page.screenshot({ path: `${SHOTS}${name}.png`, ...opts });
}

/** Run axe-core on the page with the WCAG 2.0/2.1/2.2 A and AA rules and best practices. Returns the violations. */
const AXE = fs.readFileSync(new URL('../node_modules/axe-core/axe.min.js', import.meta.url), 'utf8');
export async function axe(page, { exclude = [] } = {}) {
  if (!(await page.evaluate(() => !!window.axe))) await page.evaluate(AXE);   // evaluate is not blocked by the page CSP
  // Colours are checked as they end up, not halfway through a theme change.
  await page.addStyleTag({ content: '*, *::before, *::after { transition: none !important; animation: none !important; }' });
  const res = await page.evaluate(async exc => {
    const r = await window.axe.run(exc.length ? { exclude: exc.map(e => [e]) } : document, {
      runOnly: { type: 'tag', values: ['wcag2a', 'wcag2aa', 'wcag21a', 'wcag21aa', 'wcag22aa', 'best-practice'] },
      resultTypes: ['violations'],
    });
    return r.violations.map(v => ({ id: v.id, impact: v.impact, help: v.help, nodes: v.nodes.slice(0, 5).map(n => n.target.join(' ') + ': ' + n.failureSummary) }));
  }, exclude);
  if (res.length) console.log('axe violations:\n' + JSON.stringify(res, null, 1));
  return res;
}
