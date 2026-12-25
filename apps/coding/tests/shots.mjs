// Screenshots of the coding apps, served by the installed khoj-coding service (CI only).
// Usage: node shots.mjs http://127.0.0.1:8735 out/
import { chromium } from "playwright";
import { mkdirSync } from "node:fs";

const base = process.argv[2] ?? "http://127.0.0.1:8735";
const out = process.argv[3] ?? "out";
mkdirSync(out, { recursive: true });

const browser = await chromium.launch();
const page = await browser.newPage({ viewport: { width: 1366, height: 768 } });
const errors = [];
page.on("pageerror", (e) => errors.push(String(e)));
page.on("console", (m) => { if (m.type() === "error") errors.push(m.text()); });
// Offline: fail on any request that leaves the app's own origin.
await page.route("**/*", (route) => (route.request().url().startsWith(base) ? route.continue() : (errors.push("external request: " + route.request().url()), route.abort())));

async function runAndWait(expect) {
  await page.locator("#run:not([disabled])").waitFor({ timeout: 120_000 });
  await page.click("#run");
  await page.waitForFunction((t) => document.getElementById("output").textContent.includes(t), expect, { timeout: 60_000 });
  await page.waitForTimeout(300);
}

async function shot(name) {
  await page.screenshot({ path: `${out}/${name}.png` });
  console.log("screenshot", name);
}

await page.goto(`${base}/?lang=en`);
await shot("coding-home-en");

await page.goto(`${base}/python.html?lang=en&lesson=namaste`);
await page.fill("#code", 'print("namaste")\n');
await runAndWait("namaste");
const done = await page.locator(".k-done").isVisible();
if (!done) errors.push("lesson check did not pass for print(\"namaste\")");
await shot("python-namaste-en");

await page.goto(`${base}/python.html?lang=hi&lesson=table`);
await runAndWait("7 x 10 = 70");
await shot("python-table-hi");

await page.goto(`${base}/blocks.html?lang=en&lesson=table`);
await page.locator(".blocklySvg").waitFor();
await runAndWait("7 x 10 = 70");
await shot("blocks-table-en");

await page.goto(`${base}/blocks.html?lang=hi&lesson=repeat`);
await runAndWait("⭐");
await shot("blocks-repeat-hi");

await page.setViewportSize({ width: 800, height: 600 });
await page.goto(`${base}/python.html?lang=en&lesson=marks`);
await runAndWait("Pass");
await shot("python-marks-800x600");

await browser.close();
if (errors.length) {
  console.error(errors.join("\n"));
  process.exit(1);
}
