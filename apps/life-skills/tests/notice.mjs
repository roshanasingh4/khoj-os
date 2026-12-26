// A lab notice (docs/contracts.md, "Lab mode, notices and recovery") shows on Life skills opened on its own port: the
// shared runtime asks this server, which passes khoj-web's list through. CI only, with a stand-in khoj-web on 8730.
// Usage: node notice.mjs http://127.0.0.1:8739 out/ <lang> <title it must show>
import { chromium } from "playwright";
import { mkdirSync } from "node:fs";

const [base, out, lang, want] = process.argv.slice(2);
mkdirSync(out, { recursive: true });
const browser = await chromium.launch();
const page = await browser.newPage({ viewport: { width: 1024, height: 600 }, deviceScaleFactor: 1 });
const errors = [];
page.on("pageerror", (e) => errors.push("page error: " + String(e)));
await page.goto(`${base}/?lang=${lang}#/docs`);
const sel = '.k-toast[data-notice="ups-power"]';
await page.waitForSelector(sel, { timeout: 10_000 }).catch(() => errors.push("the notice was not shown"));
const text = (await page.locator(sel).first().textContent().catch(() => "")) || "";
console.log(`${lang}: ${text.trim()}`);
if (!text.includes(want)) errors.push(`the notice does not say ${JSON.stringify(want)}: ${JSON.stringify(text)}`);
// Once, however often the page asks.
await page.waitForTimeout(4500);
const n = await page.locator(sel).count();
if (n !== 1) errors.push(`shown ${n} times`);
const box = await page.locator(sel).first().boundingBox().catch(() => null);
if (box && (box.x < 0 || box.x + box.width > 1024 || box.y + box.height > 600)) errors.push(`does not fit 1024x600: ${JSON.stringify(box)}`);
await page.screenshot({ path: `${out}/notice-${lang}-1024x600.png` });
await browser.close();
if (errors.length) {
  console.error(errors.join("\n"));
  process.exit(1);
}
