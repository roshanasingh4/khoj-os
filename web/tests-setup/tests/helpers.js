const fs = require("fs");
const path = require("path");
const { expect } = require("@playwright/test");

const PIN = "2580";

async function reset(request, over = {}) {
  const r = await request.post("/__mock/reset", { data: over });
  expect(r.ok()).toBeTruthy();
}
async function mockState(request) { return (await request.get("/__mock/state")).json(); }
async function mockLog(request) { return (await request.get("/__mock/log")).json(); }

async function calm(page) { await page.emulateMedia({ reducedMotion: "reduce" }); }

async function shot(page, testInfo, name) {
  const dir = path.join(__dirname, "..", "screenshots", testInfo.project.name);
  fs.mkdirSync(dir, { recursive: true });
  await page.evaluate(() => document.fonts && document.fonts.ready);
  await page.waitForTimeout(120);
  await page.screenshot({ path: path.join(dir, name + ".png") });
}

const step = (page, id) => page.locator(`.step[data-step="${id}"]`);
async function expectStep(page, id) { await expect(step(page, id)).toBeVisible(); }
async function submitStep(page, id) { await step(page, id).locator('button[type="submit"]').click(); }

// Tick the guardian consent box on the privacy step (compliance/CONSENT.md).
async function agreeConsent(page) { await page.getByTestId("consent").check(); }

// Walk the family setup flow up to the link step. Screenshots when testInfo is given.
// The mock network starts on a cable; offline: true skips the internet step (the link step then says "link later").
// Online, the link step first asks whether there is a dashboard; linkNow answers "Yes, link now" (the default).
async function walkToLink(page, { lang = "en", name = "Aarav's computer", pin = PIN, phone = "", offline = false, testInfo = null, linkNow = true } = {}) {
  const s = async (n) => { if (testInfo) await shot(page, testInfo, `setup-${lang}-${n}`); };
  await page.goto("/setup/");
  await expectStep(page, "language");
  await s("01-language");
  await page.getByTestId("lang-" + lang).click();
  await expectStep(page, "wifi");
  await expect(page.locator("html")).toHaveAttribute("lang", lang);
  await s("02-wifi");
  if (offline) await page.getByTestId("wifi-skip").click();
  else await submitStep(page, "wifi");
  await expectStep(page, "welcome");
  await s("03-welcome");
  await submitStep(page, "welcome");
  await expectStep(page, "place");
  await page.getByTestId("place-home").click();
  await s("04-owner");
  await submitStep(page, "place");
  await expectStep(page, "name");
  await page.getByTestId("device-name").fill(name);
  await s("04-name");
  await submitStep(page, "name");
  await expectStep(page, "pin");
  await page.getByTestId("pin1").fill(pin);
  await page.getByTestId("pin2").fill(pin);
  if (phone) await page.getByTestId("guardian-phone").fill(phone);
  await s("06-guardian");
  await submitStep(page, "pin");
  await expectStep(page, "privacy");
  await s("06-privacy");
  await agreeConsent(page);
  await submitStep(page, "privacy");
  await expectStep(page, "link");
  await s("07-link-ask");
  if (offline || !linkNow) return;
  await page.getByTestId("link-yes").click();
  await expect(page.getByTestId("dashboard-url")).toBeVisible();
  await s("08-link");
}

// From the language step to the ownership step (online, on the mock's cable).
async function walkToOwner(page, lang = "en") {
  await page.goto("/setup/");
  await page.getByTestId("lang-" + lang).click();
  await expectStep(page, "wifi");
  await submitStep(page, "wifi");
  await expectStep(page, "welcome");
  await submitStep(page, "welcome");
  await expectStep(page, "place");
}

// Draw the QR SVG on a canvas in the page and decode it with jsQR in Node.
async function decodeQr(page, selector = ".lk-qr-tile svg") {
  const jsQR = require("jsqr");
  const px = 400;
  const data = await page.evaluate(async ({ selector, px }) => {
    const svg = document.querySelector(selector).outerHTML;
    const im = new Image();
    im.src = "data:image/svg+xml;charset=utf-8," + encodeURIComponent(svg);
    await im.decode();
    const c = document.createElement("canvas");
    c.width = c.height = px;
    const ctx = c.getContext("2d");
    ctx.imageSmoothingEnabled = false;
    ctx.drawImage(im, 0, 0, px, px);
    return Array.from(ctx.getImageData(0, 0, px, px).data);
  }, { selector, px });
  const code = jsQR(Uint8ClampedArray.from(data), px, px);
  return code ? code.data : null;
}

async function tabTo(page, locator, max = 25) {
  for (let i = 0; i < max; i++) {
    await page.keyboard.press("Tab");
    if (await locator.evaluate((el) => el === document.activeElement)) return;
  }
  throw new Error("Could not reach element with Tab: " + locator);
}

module.exports = { PIN, reset, mockState, mockLog, calm, shot, step, expectStep, submitStep, walkToLink, walkToOwner, decodeQr, tabTo, agreeConsent };
