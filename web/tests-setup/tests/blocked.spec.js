const { test, expect } = require("@playwright/test");
const { PIN, reset, calm, shot, mockLog } = require("./helpers");

function tomorrowAt(h) {
  // Asia/Kolkata is UTC+5:30 with no DST; build tomorrow h:00 IST.
  const now = new Date(Date.now() + 5.5 * 3600e3);
  const t = Date.UTC(now.getUTCFullYear(), now.getUTCMonth(), now.getUTCDate() + 1, h, 0) - 5.5 * 3600e3;
  return new Date(t).toISOString();
}

test.beforeEach(async ({ page }) => { await calm(page); });

test("time over: next time, grace countdown, add 30 minutes", async ({ page, request }, testInfo) => {
  await reset(request, { onboarded: true, pin: PIN, now_allowed: false, next_change: tomorrowAt(6), shutdownInSec: 272 });
  await page.goto("/blocked");
  await expect(page.getByRole("heading", { level: 1, name: "Computer time is over" })).toBeVisible();
  await expect(page.getByTestId("next-change")).toHaveText("You can use it again tomorrow at 6:00 AM.");
  await expect(page.getByTestId("countdown")).toHaveText(/^4:[23]\d$/);
  await shot(page, testInfo, "blocked-01-en");

  await page.getByTestId("extend").click();
  await page.getByTestId("extend-pin").fill("1111");
  await page.getByTestId("extend-pin").press("Enter");
  await expect(page.getByTestId("extend-error")).toContainText("That PIN is not right.");
  await shot(page, testInfo, "blocked-02-pin-wrong");
  await page.getByTestId("extend-pin").fill(PIN);
  await page.getByTestId("extend-pin").press("Enter");
  await expect(page.getByTestId("added")).toHaveText("30 minutes added. Opening home…");
  await expect(page).toHaveURL(/\/$/, { timeout: 5000 });
});

test("time over in Hindi", async ({ page, request }, testInfo) => {
  await reset(request, { onboarded: true, pin: PIN, language: "hi", now_allowed: false, next_change: tomorrowAt(6), shutdownInSec: 200 });
  await page.goto("/blocked");
  await expect(page.getByRole("heading", { level: 1, name: "कंप्यूटर का समय पूरा हुआ" })).toBeVisible();
  await expect(page.getByTestId("next-change")).toHaveText("आप इसे फिर से कल सुबह 6:00 बजे चला सकते हैं।");
  await shot(page, testInfo, "blocked-03-hi");
});

test("no shutdown time from policyd: falls back to a 5 minute grace", async ({ page, request }) => {
  await reset(request, { onboarded: true, pin: PIN, now_allowed: false, omitShutdownAt: true });
  await page.goto("/blocked");
  await expect(page.getByTestId("next-change")).toHaveText("A guardian can give more time.");
  await expect(page.getByTestId("countdown")).toHaveText(/^(5:00|4:5\d)$/);
});

test("outside the grace period there is no countdown; returns home when allowed", async ({ page, request }) => {
  await reset(request, { onboarded: true, pin: PIN, now_allowed: false, shutdown_at: null, next_change: tomorrowAt(6) });
  await page.goto("/blocked");
  await expect(page.getByTestId("grace")).toBeHidden();
  await page.evaluate(() => {});
  await request.post("/__mock/reset", { data: { onboarded: true, pin: PIN, now_allowed: true } });
  await expect(page).toHaveURL(/\/$/, { timeout: 15_000 });
});

test("ask for more time: the request goes to Requests, the guardian says yes", async ({ page, request }, testInfo) => {
  await reset(request, { onboarded: true, pin: PIN, linked: true, now_allowed: false, next_change: tomorrowAt(6), shutdownInSec: 272, requests: [] });
  await page.goto("/blocked");
  await expect(page.getByTestId("ask-more")).toBeVisible();
  await page.getByTestId("ask-more").click();
  await expect(page.getByTestId("ask-15")).toBeFocused();
  await shot(page, testInfo, "blocked-04-ask-choices");
  await page.getByTestId("ask-30").click();
  await expect(page.getByTestId("ask-status")).toHaveText("Asked for 30 more minutes. Waiting for your guardian.");
  await expect(page.getByTestId("ask-more")).toBeHidden();
  await shot(page, testInfo, "blocked-05-ask-waiting");
  const log = await mockLog(request);
  expect(log.find((e) => e.path === "/requests/v1/requests").body).toEqual({ kind: "more_time", minutes: 30 });
  await request.post("/__mock/decide", { data: { state: "approved" } });
  await expect(page).toHaveURL(/\/$/, { timeout: 15_000 });
});

test("ask for more time: a no is shown, in Hindi", async ({ page, request }, testInfo) => {
  await reset(request, { onboarded: true, pin: PIN, linked: true, language: "hi", now_allowed: false, next_change: tomorrowAt(6), requests: [] });
  await page.goto("/blocked");
  await page.getByTestId("ask-more").click();
  await page.getByTestId("ask-15").click();
  await expect(page.getByTestId("ask-status")).toHaveText("15 मिनट और माँगे। अभिभावक के जवाब का इंतज़ार है।");
  await request.post("/__mock/decide", { data: { state: "denied" } });
  await expect(page.getByTestId("ask-status")).toHaveText("अभिभावक ने इस बार मना किया।", { timeout: 15_000 });
  await expect(page.getByTestId("ask-more")).toBeVisible();
  await shot(page, testInfo, "blocked-06-ask-denied-hi");
});

test("no ask button without the Requests service, or when a guardian locked the computer", async ({ page, request }) => {
  await reset(request, { onboarded: true, pin: PIN, now_allowed: false, next_change: tomorrowAt(6) });
  await page.goto("/blocked");
  await expect(page.getByTestId("next-change")).toBeVisible();
  await page.waitForTimeout(500);
  await expect(page.getByTestId("ask-more")).toBeHidden();
  await reset(request, { onboarded: true, pin: PIN, linked: true, now_allowed: false, blocked_reason: "locked", requests: [] });
  await page.goto("/blocked");
  await page.waitForTimeout(500);
  await expect(page.getByTestId("ask-more")).toBeHidden();
});
