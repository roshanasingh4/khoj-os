const { test, expect } = require("@playwright/test");
const AxeBuilder = require("@axe-core/playwright").default;
const { PIN, reset, calm, expectStep, submitStep } = require("./helpers");

const TAGS = ["wcag2a", "wcag2aa", "wcag21a", "wcag21aa"];
async function axe(page, label) {
  const r = await new AxeBuilder({ page }).withTags(TAGS).analyze();
  const v = r.violations.map((x) => `${label}: ${x.id} (${x.nodes.length}) ${x.nodes.map((n) => n.target.join(" ")).slice(0, 3).join(", ")}`);
  expect(v, v.join("\n")).toEqual([]);
}

test("setup steps pass axe in English and Hindi", async ({ page, request }) => {
  for (const lang of ["en", "hi"]) {
    await reset(request);
    await calm(page);
    await page.goto("/setup/");
    await axe(page, "language");
    await page.getByTestId("lang-" + lang).click();
    await expectStep(page, "wifi"); await expect(page.getByTestId("net-row").first()).toBeVisible(); await axe(page, lang + " wifi"); await submitStep(page, "wifi");
    await expectStep(page, "welcome"); await axe(page, lang + " welcome"); await submitStep(page, "welcome");
    await expectStep(page, "place"); await axe(page, lang + " place");
    await page.getByTestId("place-home").click(); await submitStep(page, "place");
    await expectStep(page, "name"); await page.getByTestId("device-name").fill("PC"); await axe(page, lang + " name"); await submitStep(page, "name");
    await expectStep(page, "pin"); await page.getByTestId("pin1").fill(PIN); await page.getByTestId("pin2").fill(PIN); await axe(page, lang + " pin"); await submitStep(page, "pin");
    await expectStep(page, "privacy"); await axe(page, lang + " privacy"); await page.getByTestId("consent").check(); await submitStep(page, "privacy");
    await expectStep(page, "link"); await axe(page, lang + " link-ask");
    await page.getByTestId("link-yes").click(); await axe(page, lang + " link");
    await page.getByTestId("dashboard-url").fill("https://dashboard.example.in");
    await page.locator("#lk-qr-show").click();
    await expect(page.getByTestId("qr").locator("svg")).toBeVisible();
    await axe(page, lang + " link-qr");
    await page.getByTestId("link-skip").click();
    await expectStep(page, "ready"); await axe(page, lang + " ready");
  }
});

test("guardian and blocked pass axe", async ({ page, request }) => {
  await reset(request, { onboarded: true, pin: PIN, now_allowed: false, shutdownInSec: 200 });
  await calm(page);
  await page.goto("/guardian/");
  await axe(page, "guardian locked");
  await page.getByTestId("guardian-pin").fill("1111");
  await page.getByTestId("guardian-pin").press("Enter");
  await expect(page.getByTestId("lock-error")).not.toBeEmpty();
  await axe(page, "guardian error");
  await page.getByTestId("guardian-pin").fill(PIN);
  await page.getByTestId("guardian-pin").press("Enter");
  await expect(page.locator("#panel")).toBeVisible();
  await axe(page, "guardian unlocked");
  await page.goto("/blocked");
  await expect(page.getByTestId("countdown")).not.toBeEmpty();
  await axe(page, "blocked");
  await page.getByTestId("extend").click();
  await axe(page, "blocked dialog");
  await page.getByTestId("forgot").click();
  await axe(page, "forgot the PIN");
});
