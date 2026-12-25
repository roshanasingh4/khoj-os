const { test, expect } = require("@playwright/test");
const { PIN, reset, calm, shot } = require("./helpers");

test.beforeEach(async ({ page, request }) => {
  await reset(request, { onboarded: true, pin: PIN, retryAfter: 4 });
  await calm(page);
});

test("wrong parent or teacher PINs get friendly messages and a short wait", async ({ page }, testInfo) => {
  await page.goto("/guardian/");
  await shot(page, testInfo, "guardian-01-locked");
  const pin = page.getByTestId("guardian-pin");
  const err = page.getByTestId("lock-error");
  await pin.fill("1111");
  await pin.press("Enter");
  await expect(err).toHaveText("That PIN is not right. 2 tries left before a short wait.");
  await expect(pin).toBeFocused();
  await pin.fill("2222");
  await pin.press("Enter");
  await expect(err).toHaveText("That PIN is not right. One more wrong try means a short wait.");
  await pin.fill("3333");
  await pin.press("Enter");
  await expect(err).toContainText("Too many wrong tries. Please wait 0:0");
  await expect(pin).toBeDisabled();
  await shot(page, testInfo, "guardian-02-rate-limited");
  await expect(err).toHaveText("You can try again now.", { timeout: 8000 });
  await expect(pin).toBeEnabled();
  await pin.fill(PIN);
  await pin.press("Enter");
  await expect(page.locator("#panel")).toBeVisible();
});

test("wrong PIN messages in Hindi", async ({ page, request }) => {
  await reset(request, { onboarded: true, pin: PIN, language: "hi" });
  await page.goto("/guardian/");
  await expect(page.getByRole("heading", { level: 1, name: "माता-पिता का PIN डालें" })).toBeVisible();
  const pin = page.getByTestId("guardian-pin");
  await pin.fill("1111");
  await pin.press("Enter");
  await expect(page.getByTestId("lock-error")).toHaveText("यह PIN सही नहीं है। थोड़ी देर रुकने से पहले 2 कोशिशें बाकी हैं।");
});

test("a server rate limit on first try is respected", async ({ page, request }) => {
  await reset(request, { onboarded: true, pin: PIN, lockedUntil: Date.now() + 60_000 });
  await page.goto("/guardian/");
  await page.getByTestId("guardian-pin").fill(PIN);
  await page.getByTestId("guardian-pin").press("Enter");
  await expect(page.getByTestId("lock-error")).toContainText(/Please wait (1:00|0:5\d)/);
});
