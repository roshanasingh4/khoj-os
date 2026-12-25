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
  await page.locator('#status[data-state="finished"]').waitFor({ timeout: 60_000 });
  await page.waitForTimeout(300);
}

async function shot(name) {
  await page.screenshot({ path: `${out}/${name}.png` });
  console.log("screenshot", name);
}

await page.goto(`${base}/?lang=en`);
await shot("coding-home-en");

// The lesson check: never "Well done" for the untouched starter, always once the task is done.
async function expectDone(want, what) {
  const done = await page.locator(".k-done").isVisible();
  if (done !== want) errors.push(`lesson check ${want ? "did not pass" : "passed"} for ${what}`);
}
const tableOf = (n) => Array.from({ length: 10 }, (_, k) => `print(${n}, "x", ${k + 1}, "=", ${n * (k + 1)})`).join("\n");

await page.goto(`${base}/python.html?lang=en&lesson=namaste`);
await page.fill("#code", 'print("namaste")\n');
await runAndWait("namaste");
await expectDone(false, "the namaste starter");
await page.fill("#code", 'print("namaste")\nprint("Asha")\n');
await runAndWait("Asha");
await expectDone(true, "print(\"namaste\") and a name");
await shot("python-namaste-en");

await page.goto(`${base}/python.html?lang=hi&lesson=table`);
await runAndWait("7 x 10 = 70");
await expectDone(false, "the table-of-7 starter");
await page.fill("#code", 'for i in range(1, 11):\n    print(12, "x", i, "=", 12 * i)\n');
await runAndWait("12 x 10 = 120");
await expectDone(true, "the table of 12");
await shot("python-table-hi");
await page.fill("#code", tableOf(12) + "\n");
await runAndWait("12 x 10 = 120");
await expectDone(true, "the table of 12 written out");

await page.goto(`${base}/blocks.html?lang=en&lesson=table`);
await page.locator(".blocklySvg").waitFor();
await runAndWait("7 x 10 = 70");
await expectDone(false, "the blocks table-of-7 starter");
if ((await page.locator("#peek").textContent()).includes("None")) errors.push("the Python under the blocks starts with \"i = None\"");
await page.evaluate(() => {
  for (const b of window.Blockly.getMainWorkspace().getAllBlocks(false)) {
    if (b.type === "math_number" && Number(b.getFieldValue("NUM")) === 7) b.setFieldValue(9, "NUM");
    if (b.type === "text" && b.getFieldValue("TEXT") === "7 x ") b.setFieldValue("9 x ", "TEXT");
  }
});
await runAndWait("9 x 10 = 90");
await expectDone(true, "the blocks table of 9");
await shot("blocks-table-en");

await page.goto(`${base}/blocks.html?lang=hi&lesson=repeat`);
await runAndWait("⭐");
await expectDone(false, "the repeat-5 starter");
await page.evaluate(() => {
  for (const b of window.Blockly.getMainWorkspace().getAllBlocks(false)) {
    if (b.type === "math_number" && Number(b.getFieldValue("NUM")) === 5) b.setFieldValue(10, "NUM");
  }
});
await runAndWait("⭐");
await expectDone(true, "repeat 10 times");
await shot("blocks-repeat-hi");

await page.setViewportSize({ width: 800, height: 600 });
await page.goto(`${base}/python.html?lang=en&lesson=marks`);
await runAndWait("Pass");
await expectDone(false, "the marks = 72 starter");
await page.fill("#code", 'marks = 20\nif marks >= 33:\n    print("Pass")\nelse:\n    print("Try again")\n');
await runAndWait("Try again");
await expectDone(true, "marks = 20");
await shot("python-marks-800x600");
// At 800x600 the bar, Run and the output must all be on screen without scrolling.
async function inView(what) {
  for (const sel of [".k-bar", "#run", "#output"]) {
    const box = await page.locator(sel).boundingBox();
    if (!box || box.y < 0 || box.y + Math.min(box.height, 40) > 600 || box.x + Math.min(box.width, 40) > 800) {
      errors.push(`${sel} is not on screen at 800x600 (${what}): ${JSON.stringify(box)}`);
    }
  }
}
await inView("Python");
await page.goto(`${base}/blocks.html?lang=hi&lesson=table`);
await page.locator(".blocklySvg").waitFor();
await runAndWait("x 10 =");
await inView("Blocks");
await shot("blocks-table-hi-800x600");

// A Python error: one plain line first, the traceback folded under "Details".
await page.setViewportSize({ width: 1366, height: 768 });
await page.goto(`${base}/python.html?lang=en&lesson=namaste`);
await page.fill("#code", "print(namste)\n");
await runAndWait("namste");
const plain = await page.locator(".k-err-plain").textContent();
if (!plain.includes("doesn’t know the word ‘namste’")) errors.push("no plain NameError line: " + plain);
if (await page.locator(".k-err-details > .k-err").isVisible()) errors.push("the full error message is not folded away");
await page.click(".k-err-details summary");
// The "toggle" event fires after the click, so wait for the new label.
await page.waitForFunction(() => document.querySelector(".k-err-details summary").textContent === "Hide details", null, { timeout: 5_000 })
  .catch(() => errors.push("the open Details toggle does not say Hide details"));
if (!(await page.locator(".k-err-details > .k-err").textContent()).includes("NameError")) errors.push("Details has no traceback");
await shot("python-error-en");

// "Start this lesson again": asks first, then brings back the starter code.
await page.click(".k-restart");
await page.locator(".k-dialog").waitFor();
await shot("python-restart-en");
await page.click(".k-dialog .k-danger");
await page.waitForLoadState("load");
await page.waitForFunction(() => document.getElementById("code").value === 'print("namaste")\n', null, { timeout: 30_000 });

await browser.close();
if (errors.length) {
  console.error(errors.join("\n"));
  process.exit(1);
}
