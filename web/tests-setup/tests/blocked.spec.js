const { test, expect } = require("@playwright/test");
const { PIN, reset, calm, shot } = require("./helpers");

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
  await expect(page.getByTestId("next-change")).toHaveText("A parent or teacher can give more time.");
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

test("locked by a parent or teacher: no countdown, PIN unlock", async ({ page, request }, testInfo) => {
  await reset(request, { onboarded: true, pin: PIN, now_allowed: false, locked: true, blocked_reason: "locked", shutdown_at: null });
  await page.goto("/blocked");
  await expect(page.getByRole("heading", { level: 1, name: "Locked by your parent or teacher" })).toBeVisible();
  await expect(page.getByTestId("next-change")).toHaveText("This computer can't be used for now.");
  await expect(page.getByTestId("grace")).toBeHidden();
  await expect(page.getByTestId("extend")).toBeHidden();
  await expect(page.getByTestId("ask-more")).toBeHidden();
  await shot(page, testInfo, "blocked-04-locked-en");

  await page.getByTestId("unlock").click();
  await expect(page.getByRole("heading", { level: 2, name: "Unlock this computer" })).toBeVisible();
  await page.getByTestId("extend-pin").fill("1111");
  await page.getByTestId("extend-pin").press("Enter");
  await expect(page.getByTestId("extend-error")).toContainText("That PIN is not right.");
  await page.getByTestId("extend-pin").fill(PIN);
  await page.getByTestId("extend-pin").press("Enter");
  await expect(page.getByTestId("added")).toHaveText("Unlocked. Opening home…");
  await expect(page).toHaveURL(/\/$/, { timeout: 15_000 });
});

test("locked in Hindi", async ({ page, request }, testInfo) => {
  await reset(request, { onboarded: true, pin: PIN, language: "hi", now_allowed: false, locked: true, blocked_reason: "locked", shutdown_at: null });
  await page.goto("/blocked");
  await expect(page.getByRole("heading", { level: 1, name: "आपके माता-पिता या शिक्षक ने लॉक किया है" })).toBeVisible();
  await expect(page.getByTestId("unlock")).toHaveText("माता-पिता या शिक्षक के लिए: अनलॉक करें");
  await shot(page, testInfo, "blocked-05-locked-hi");
});

test("a lock with a warning: save your work, then locked", async ({ page, request }, testInfo) => {
  await reset(request, { onboarded: true, pin: PIN, lockInSec: 8 });
  await page.goto("/guardian/");
  const warn = page.getByTestId("lock-warning");
  await expect(warn).toBeVisible();
  await expect(warn).toHaveAttribute("role", "alert");
  await expect(warn).toContainText("Save your work");
  await expect(warn).toContainText(/This computer locks in [1-8] seconds?\./);
  await shot(page, testInfo, "lock-warning-en");
  // When the time comes the computer is locked and the notice goes.
  await expect(warn).toBeHidden({ timeout: 15_000 });
  const st = await (await request.get("/api/policyd/v1/state")).json();
  expect(st.locked).toBe(true);
});

test("a lock with a warning in Hindi", async ({ page, request }, testInfo) => {
  await reset(request, { onboarded: true, pin: PIN, language: "hi", lockInSec: 60 });
  await page.goto("/guardian/");
  const warn = page.getByTestId("lock-warning");
  await expect(warn).toContainText("अपना काम सहेज लें");
  await expect(warn).toContainText(/यह कंप्यूटर \d+ सेकंड में लॉक हो जाएगा।/);
  await shot(page, testInfo, "lock-warning-hi");
});

test("the grown-ups' button says who it is for", async ({ page, request }) => {
  await reset(request, { onboarded: true, pin: PIN, now_allowed: false, shutdownInSec: 200 });
  await page.goto("/blocked");
  await expect(page.getByTestId("extend")).toHaveText("For parents and teachers: add 30 minutes");
  await page.getByTestId("extend").click();
  await expect(page.getByTestId("forgot")).toBeVisible();
});
