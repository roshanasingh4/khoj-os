// My Documents in lab mode: the page says where documents are kept, as the server reports it (My work, or the home
// folder until the next restart). Takes a 1024x600 screenshot. CI only (GitHub Actions), after missions.mjs.
// Usage: node labdocs.mjs http://127.0.0.1:8739 out/ <screenshot name> <lang> <text the "where" line must contain>
import { chromium } from "playwright";
import { mkdirSync } from "node:fs";

const [base, out, name, lang, want] = process.argv.slice(2);
mkdirSync(out, { recursive: true });
const browser = await chromium.launch();
const page = await browser.newPage({ viewport: { width: 1024, height: 600 }, deviceScaleFactor: 1 });
const errors = [];
page.on("pageerror", (e) => errors.push("page error: " + String(e)));
await page.route("**/*", (route) => {
  const u = route.request().url();
  if (u.startsWith(base) || u.startsWith("blob:") || u.startsWith("data:")) return route.continue();
  errors.push("external request: " + u);
  return route.abort();
});
await page.goto(`${base}/?lang=${lang}#/docs`);
const where = page.locator('[data-test="docs-where"]');
await page.waitForFunction(() => document.querySelector('[data-test="docs-where"]')?.textContent.trim(), null, { timeout: 20_000 });
const text = (await where.textContent()).trim();
console.log(`${name}: ${text}`);
if (!text.includes(want)) errors.push(`the "where" line does not say ${JSON.stringify(want)}: ${JSON.stringify(text)}`);
// Readable at 1024x600: the line fits the page width (no sideways scrolling) and is not cut off.
const box = await where.boundingBox();
const vw = await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth);
if (!box || box.x < 0 || box.x + box.width > 1024 || !vw) errors.push(`the "where" line overflows at 1024x600: ${JSON.stringify(box)}`);
await where.scrollIntoViewIfNeeded();
await page.waitForTimeout(200);
await page.screenshot({ path: `${out}/${name}.png` });
await browser.close();
if (errors.length) {
  console.error(errors.join("\n"));
  process.exit(1);
}
