// Completes every life-skills mission in a real browser, checks the image and PDF tools hit their limits, checks
// My Documents saves to the home folder and refuses ID numbers, and takes screenshots. CI only (GitHub Actions).
// Usage: node missions.mjs http://127.0.0.1:8739 out/
import { chromium } from "playwright";
import { mkdirSync, writeFileSync } from "node:fs";

const base = process.argv[2] ?? "http://127.0.0.1:8739";
const out = process.argv[3] ?? "out";
mkdirSync(out, { recursive: true });

const errors = [];
const results = [];
const check = (ok, what) => {
  results.push(`${ok ? "ok  " : "FAIL"} ${what}`);
  console.log(`${ok ? "ok  " : "FAIL"} ${what}`);
  if (!ok) errors.push(what);
};

const browser = await chromium.launch();
const ctx = await browser.newContext({ viewport: { width: 1366, height: 768 }, deviceScaleFactor: 1, acceptDownloads: false });
const page = await ctx.newPage();
page.setDefaultTimeout(20_000);
page.on("pageerror", (e) => errors.push("page error: " + String(e)));
page.on("console", (m) => {
  // The system bar asks khoj-web for Wi-Fi and policy state; khoj-web is not running in this test.
  if (m.type() === "error" && !/502|Bad Gateway|Failed to load resource/.test(m.text())) errors.push("console: " + m.text());
});
// Offline: fail on any request that leaves the app's own origin.
await page.route("**/*", (route) => {
  const u = route.request().url();
  if (u.startsWith(base) || u.startsWith("blob:") || u.startsWith("data:")) return route.continue();
  errors.push("external request: " + u);
  return route.abort();
});

async function shot(name, opts = {}) {
  await page.waitForTimeout(150);
  await page.screenshot({ path: `${out}/${name}.png`, ...opts });
  console.log("screenshot", name);
}
const T = (id) => page.locator(`[data-test="${id}"]`);

async function open(hash, lang = "en") {
  await page.goto(`${base}/?lang=${lang}#/${hash}`);
  await page.locator("#view > *").first().waitFor();
}

async function taskDone(id) {
  await page.waitForFunction((id) => document.querySelector(`[data-test="task-${id}"]`)?.dataset.done === "1", id, { timeout: 15_000 })
    .then(() => check(true, `task ${id} done`), () => check(false, `task ${id} done`));
}

async function finishQuiz(mission) {
  await T("start-quiz").click();
  for (let i = 0; i < 10; i++) {
    if (await T("badge-earned").isVisible()) break;
    // Try one wrong answer first on the first question, to see the explanation.
    if (i === 0) {
      const wrong = page.locator('[data-test="quiz"] .ls-quiz-opt:not([data-correct])').first();
      await wrong.click();
      await shot(`${mission}-quiz-wrong`);
    }
    await page.locator('[data-test="quiz"] [data-correct="1"]').click();
    await T("quiz-next").click();
  }
  await T("badge-earned").waitFor();
  check(true, `${mission}: quiz passed, badge shown`);
  await shot(`${mission}-badge`);
}

// ---------- Home ----------
await open("");
check(await page.locator(".k-bar").count() === 1, "system bar from the shared design system is shown");
check((await page.locator(".ls-row").count()) === 7, "home lists 7 missions");
await shot("home-en");

// ---------- 1. Application form ----------
await open("m/form");
await T("form-apply").click();
await T("form-summary").waitFor();
await taskDone("empty");
await shot("form-errors-en");
const fill = async (id, v) => page.fill(`#f-${id}`, v);
await fill("name", "1234 5678 9012");
await fill("parent", "Sunita Devi");
// Date of birth is three lists (day, month, year), not a typed mm/dd/yyyy box.
await page.selectOption("#f-dob", "31");
await page.selectOption("#f-dob-m", "2");
await page.selectOption("#f-dob-y", "2011");
await page.selectOption("#f-gender", "f");
await page.selectOption("#f-cls", "9");
await fill("school", "Practice Public School");
await fill("mobile", "98765");
await fill("email", "asha@school");
await fill("income", "1,20,000");
await fill("marks", "78.5");
await T("form-apply").click();
const idErr = await page.locator("#f-name-err").textContent();
check(/ID number/.test(idErr), "form refuses an ID-like number in the name field");
check(/10 digits/.test(await page.locator("#f-mobile-err").textContent()), "form explains a short mobile number");
check(/days/.test(await page.locator("#f-dob-err").textContent()), "form explains 31 February is not a date");
check((await page.locator("#f-dob-m option").nth(5).textContent()).trim() === "May", "month list names the months");
await shot("form-specific-errors-en");
await fill("name", "Asha Kumari");
await page.selectOption("#f-dob", "14");
await page.selectOption("#f-dob-m", "5");
await fill("mobile", "98765" + "43210");
await fill("email", "asha@school.example");
await fill("income", "120000");
await page.check("#f-declare");
await T("form-apply").click();
await T("appno").waitFor();
await taskDone("fix");
const appno = (await T("appno").textContent()).trim();
await T("appno-input").fill(appno.toLowerCase());
await T("appno-check").click();
await taskDone("number");
await shot("form-submitted-en");
await finishQuiz("form");

// ---------- 2. Email ----------
await open("m/email");
await T("mail-new").click();
await T("c-to").fill("office@school.example");
await T("c-subject").fill("Leave on Monday");
await T("c-body").fill("Please allow me leave on Monday for a family function.");
await T("c-send").click();
await taskDone("compose");
await T("mail-folder-inbox").click();
await T("mail-m1").click();
await T("mail-reply").click();
await T("c-body").fill("Dear teacher, I have attached my science project.");
await T("c-send").click();
check(/attached/.test(await T("c-error").textContent()), "email warns about a missing attachment");
await shot("email-forgot-attachment-en");
await T("c-attach").click();
await T('pick-Science_Project.pdf').click();
await T("c-send").click();
await taskDone("reply");
await T("mail-folder-inbox").click();
await T("mail-m2").click();
await shot("email-phishing-en");
await T("phish-link").click();
await T("phish-trap").waitFor();
check(true, "clicking the phishing link shows the warning");
await shot("email-phishing-trap-en");
await page.locator(".ls-trap .k-btn").click();
await T("mail-report").click();
await taskDone("phish");
await finishQuiz("email");

// ---------- 3. Photo and signature ----------
await open("m/photo");
await page.waitForFunction(() => document.querySelector('[data-test="result-img"]')?.dataset.bytes);
await T("slot-photo-orig").click();
check((await T("slot-photo-status").getAttribute("data-accepted")) === "0", "portal refuses the original photo");
await shot("photo-original-refused-en");
await T("zoom").fill("1.2");
await T("fit").click();
await page.waitForFunction(() => {
  const i = document.querySelector('[data-test="result-img"]');
  return i && i.dataset.width === "200" && +i.dataset.bytes <= 50000 && i.complete && i.naturalWidth === 200;
});
const photo = await page.evaluate(async () => {
  const img = document.querySelector('[data-test="result-img"]');
  const b = await (await fetch(img.src)).blob();
  const bmp = await createImageBitmap(b);
  const head = new Uint8Array(await b.slice(0, 3).arrayBuffer());
  return { bytes: b.size, w: bmp.width, h: bmp.height, jpeg: head[0] === 0xff && head[1] === 0xd8 && head[2] === 0xff };
});
check(photo.w === 200 && photo.h === 230, `photo is 200 x 230 (got ${photo.w} x ${photo.h})`);
check(photo.bytes <= 50000, `photo is under 50 KB (got ${photo.bytes} bytes)`);
check(photo.jpeg, "photo is a JPEG");
await T("upload").click();
check((await T("slot-photo-status").getAttribute("data-accepted")) === "1", "portal accepts the resized photo");
await taskDone("photo");
await T("save-photo").click();
await page.waitForTimeout(500);
await shot("photo-accepted-en");
await T("kind-sign").click();
await page.waitForFunction(() => document.querySelector('[data-test="result-img"]')?.dataset.width === "140");
await T("white").check();
await page.waitForTimeout(400);
await T("fit").click();
await page.waitForFunction(() => {
  const i = document.querySelector('[data-test="result-img"]');
  return i && i.dataset.width === "140" && +i.dataset.bytes <= 20000;
});
const sign = await page.evaluate(async () => {
  const img = document.querySelector('[data-test="result-img"]');
  const b = await (await fetch(img.src)).blob();
  const bmp = await createImageBitmap(b);
  return { bytes: b.size, w: bmp.width, h: bmp.height };
});
check(sign.w === 140 && sign.h === 60, `signature is 140 x 60 (got ${sign.w} x ${sign.h})`);
check(sign.bytes <= 20000, `signature is under 20 KB (got ${sign.bytes} bytes)`);
await T("upload").click();
await taskDone("sign");
await shot("photo-signature-en");
await finishQuiz("photo");

// ---------- 4. Scan to PDF ----------
await open("m/scan");
await T("scan-view").waitFor();
await shot("scan-sideways-en");
await T("rot-left").click();
await taskDone("upright");
await T("clean").check();
await taskDone("clean");
await T("make-pdf").click();
await page.waitForFunction(() => document.querySelector('[data-test="pdf-info"]')?.dataset.bytes);
const pdf = await page.evaluate(async () => {
  const href = document.querySelector('[data-test="pdf-open"]').href;
  const b = await (await fetch(href)).arrayBuffer();
  const text = new TextDecoder("latin1").decode(new Uint8Array(b));
  return { bytes: b.byteLength, header: text.slice(0, 5), pages: (text.match(/\/Type \/Page\b/g) || []).length, eof: text.trimEnd().endsWith("%%EOF") };
});
check(pdf.header === "%PDF-" && pdf.eof, "scan makes a well-formed PDF");
check(pdf.pages === 1, `PDF has 1 page (got ${pdf.pages})`);
check(pdf.bytes <= 300000, `PDF is under 300 KB (got ${pdf.bytes} bytes)`);
await T("upload-pdf").click();
await taskDone("pdf");
await T("save-pdf").click();
await page.waitForTimeout(500);
await shot("scan-pdf-en");
await finishQuiz("scan");

// ---------- 5. Passwords and OTP ----------
await open("m/password");
await T("pw").fill("Rahul2009");
check((await T("pw-level").getAttribute("data-level")) === "weak", "Rahul2009 is rated weak");
await shot("password-weak-en");
await T("pw").fill("tiger-lamp-river-73");
await taskDone("strong");
await T("pick-0").click();
await T("pick-2").click();
await taskDone("pick");
await T("otp-0").click();
await T("otp-2").click();
await taskDone("otp");
await shot("password-otp-en", { fullPage: true });
await finishQuiz("password");

// ---------- 6. Scams ----------
await open("m/scams");
let right = 0;
for (let i = 0; i < 8; i++) {
  const safe = (await T("scam-card").getAttribute("data-safe")) === "1";
  // Get the first one wrong on purpose, to see the explanation.
  const saysafe = i === 0 ? !safe : safe;
  await T(saysafe ? "say-safe" : "say-scam").click();
  if (saysafe === safe) right++;
  if (i === 0) check((await T(saysafe ? "say-safe" : "say-scam").getAttribute("aria-pressed")) === "true", "the chosen Safe/Scam answer stays marked");
  if (i === 0) await shot("scams-wrong-en");
  if (i === 2) await shot("scams-call-en");
  await T("scam-next").click();
}
await T("scam-score").waitFor();
check(+(await T("scam-score").getAttribute("data-right")) === right && right === 7, "scam score counts right answers (7 of 8)");
await taskDone("all");
await taskDone("score");
await shot("scams-score-en");
await finishQuiz("scams");
// "Start again" asks first, then clears the ticks but keeps the badge.
await T("mission-restart").click();
await page.locator("dialog[open]").waitFor();
await shot("scams-restart-confirm-en");
await page.locator("dialog[open] .k-btn--primary").click();
await page.waitForFunction(() => document.querySelector('[data-test="task-all"]')?.dataset.done === "0");
check(true, "Start again clears the mission's ticks after confirming");

// ---------- 7. Safe search and privacy ----------
await open("m/search");
await T("search-settings").click();
await T("safesearch").click();
await taskDone("safe");
await T("search-q").fill("scholarship form");
await T("search-go").click();
await T("result-gov").waitFor();
await shot("search-results-en");
await T("result-fake").click();
check(/gov-in\.online/.test(await T("opened").textContent()), "look-alike address is explained");
await page.locator('[data-test="opened"] .k-btn').click();
await T("result-gov").click();
await taskDone("official");
for (const id of ["p-profile-friends", "p-phone", "p-location", "p-messages-friends", "p-tags", "p-school"]) await T(id).click();
await taskDone("privacy");
await shot("search-privacy-en", { fullPage: true });
await finishQuiz("search");

// ---------- Badges on the home screen ----------
await open("");
check(/7 of 7/.test(await T("badge-count").textContent()), "home shows 7 of 7 badges");
await shot("home-all-badges-en");

// ---------- My Documents ----------
await open("docs");
await T("id-warning").waitFor();
check(/Aadhaar/.test(await T("id-warning").textContent()), "My Documents warns about Aadhaar and ID numbers");
await page.waitForFunction(() => document.querySelectorAll('[data-test="doc-item"]').length >= 2);
const names = await page.$$eval('[data-test="doc-item"]', (els) => els.map((e) => e.dataset.name));
check(names.includes("Photo.jpg") && names.includes("Marksheet_Class10_2026.pdf"), `missions saved into My Documents (${names.join(", ")})`);
await T("doc-sample").click();
await page.waitForFunction(() => document.querySelector('[data-test="doc-name"]').value === "Marksheet_Class10_2026.pdf");
await T("doc-name").fill("Aadhaar 1234 5678 9012.pdf");
check(await T("doc-name-error").isVisible(), "My Documents refuses a file name with an ID number");
await shot("docs-id-refused-en");
await T("doc-name").fill("Marksheet_Class10_2026_copy.pdf");
await page.selectOption('[data-test="doc-size"]', "200");
await T("doc-save").click();
await page.locator('[data-test="doc-item"][data-name="Marksheet_Class10_2026_copy.pdf"]').waitFor();
const saved = +(await page.locator('[data-test="doc-item"][data-name="Marksheet_Class10_2026_copy.pdf"]').getAttribute("data-size"));
check(saved > 0 && saved <= 200000, `document saved under 200 KB (got ${saved} bytes)`);
await shot("docs-en");
const api = await page.evaluate(async () => {
  const jpeg = new Uint8Array([0xff, 0xd8, 0xff, 0xe0, 1, 2, 3, 4]);
  const r = await fetch("api/docs/v1/files/other/Card_123412341234.jpg", { method: "PUT", body: jpeg, headers: { "Content-Type": "image/jpeg" } });
  const list = await (await fetch("api/docs/v1/files")).json();
  return { status: r.status, error: (await r.json()).error, location: list.location, count: list.files.length };
});
check(api.status === 400 && api.error === "id_number", "server refuses ID-like file names (400 id_number)");
check(api.location === "Documents/My Documents" && api.count === 3, `server lists 3 documents in ${api.location}`);
// Delete one, through the confirm dialog.
await page.locator('[data-test="doc-item"][data-name="Marksheet_Class10_2026_copy.pdf"] [data-test="doc-delete"]').click();
await shot("docs-delete-confirm-en");
await page.locator("dialog[open] .k-btn--danger").click();
const copy = page.locator('[data-test="doc-item"][data-name="Marksheet_Class10_2026_copy.pdf"]');
await copy.waitFor({ state: "detached" });
check(true, "document deleted after confirming");
// Deleting can be undone for a few seconds: the file comes back from the hidden trash.
await T("doc-undo").waitFor();
await shot("docs-deleted-undo-en");
await T("doc-undo").click();
await copy.waitFor();
check(+(await copy.getAttribute("data-size")) === saved, "Undo brings the deleted document back, unchanged");
await copy.locator('[data-test="doc-delete"]').click();
await page.locator("dialog[open] .k-btn--danger").click();
await copy.waitFor({ state: "detached" });
const gone = await page.evaluate(async () => (await (await fetch("api/docs/v1/files")).json()).files.map((f) => f.name));
check(!gone.includes("Marksheet_Class10_2026_copy.pdf") && gone.length === 2, "a deleted document is not listed");

// ---------- Hindi ----------
await open("", "hi");
await shot("home-hi");
await open("m/form", "hi");
await T("form-apply").click();
check(await page.locator("#f-dob").count() === 1 && await page.locator('input[type="date"]').count() === 0, "Hindi form has day, month and year lists, no mm/dd/yyyy box");
check((await page.locator("#f-dob-m option").nth(1).textContent()).trim() === "जनवरी", "Hindi month list says जनवरी");
await shot("form-errors-hi");
await open("m/scams", "hi");
await shot("scams-hi");
await open("docs", "hi");
await page.waitForTimeout(500);
await shot("docs-hi");
await open("m/photo", "hi");
await page.waitForFunction(() => document.querySelector('[data-test="result-img"]')?.dataset.bytes);
await shot("photo-hi");
const untranslated = await page.evaluate(() => [...document.querySelectorAll("[data-i18n]")].filter((e) => e.textContent === e.dataset.i18n).map((e) => e.dataset.i18n));
check(untranslated.length === 0, `every label has text (missing: ${untranslated.join(", ") || "none"})`);

// ---------- Small screens ----------
await page.setViewportSize({ width: 375, height: 812 });
await open("", "en");
await shot("home-phone-en", { fullPage: true });
await open("m/email", "en");
await shot("email-phone-en", { fullPage: true });
await page.setViewportSize({ width: 1024, height: 600 });
await open("m/scan", "en");
await shot("scan-1024x600-en");

await browser.close();
writeFileSync(`${out}/results.txt`, results.join("\n") + "\n" + (errors.length ? "\nErrors:\n" + errors.join("\n") + "\n" : ""));
if (errors.length) {
  console.error("\n" + errors.join("\n"));
  process.exit(1);
}
console.log(`\nall ${results.length} checks passed`);
