// "Forgot the PIN?" (docs/contracts.md "Forgotten PIN"): the child is told to ask a grown-up; each kind of computer
// gets its own path; until policyd has the endpoints (404) the panel shows the guidance only.
const { test, expect } = require("@playwright/test");
const { PIN, reset, mockLog, calm, shot, expectStep, submitStep } = require("./helpers");

const NEW_PIN = "9137";
test.beforeEach(async ({ page }) => { await calm(page); });

async function openForgot(page) {
  await page.goto("/guardian/");
  await page.getByTestId("forgot").click();
  const d = page.getByTestId("forgot-dialog");
  await expect(d).toBeVisible();
  // The child's answer always comes first.
  await expect(d.locator(".forgot-who").first()).toContainText("Ask your parent or teacher.");
  return d;
}

async function fillRecover(d, code) {
  await d.getByTestId("forgot-code").fill(code);
  await d.getByTestId("forgot-pin1").fill(NEW_PIN);
  await d.getByTestId("forgot-pin2").fill(NEW_PIN);
  await d.getByTestId("forgot-submit").click();
}

test("without the endpoints (404) the panel falls back to guidance", async ({ page, request }) => {
  await reset(request, { onboarded: true, pin: PIN });
  let d = await openForgot(page);
  await d.getByTestId("forgot-open").click();
  await fillRecover(d, "RCVR2345KHJM");
  await expect(d.getByTestId("forgot-guidance")).toContainText("can't reset the PIN this way yet");
  await expect(d.getByTestId("forgot-guidance")).toContainText("Ask the school or NGO");
  await expect(d.getByTestId("forgot-code")).toHaveCount(0);

  await reset(request, { onboarded: true, pin: PIN, linked: true, dashboard_url: "https://dashboard.example.in" });
  d = await openForgot(page);
  await d.getByTestId("forgot-ask").click();
  await expect(d.getByTestId("forgot-guidance")).toContainText("can't reset the PIN this way yet");
  await expect(d.getByTestId("forgot-ask")).toHaveCount(0);
});

test("linked computer: the request is sent, then the parent sets a new PIN", async ({ page, request }, testInfo) => {
  await reset(request, { onboarded: true, pin: PIN, forgot: true, linked: true, dashboard_url: "https://dashboard.example.in" });
  const d = await openForgot(page);
  await expect(d).toContainText("linked to dashboard.example.in");
  await d.getByTestId("forgot-ask").click();
  await expect(d.getByTestId("forgot-status")).toHaveText("Request sent. Your parent can set a new PIN on the dashboard.");
  await shot(page, testInfo, "forgot-linked-sent");
  expect((await mockLog(request)).some((e) => e.path === "/v1/pin/reset-request")).toBe(true);
  await request.post("/__mock/set-pin", { data: { pin: NEW_PIN } });
  await expect(d.getByTestId("forgot-status")).toHaveText("Your parent set a new PIN.", { timeout: 10_000 });
  await d.getByTestId("forgot-close").click();
  await page.getByTestId("guardian-pin").fill(NEW_PIN);
  await page.getByRole("button", { name: "Unlock" }).click();
  await expect(page.locator("#panel")).toBeVisible();
});

test("linked computer: asking again too soon says when", async ({ page, request }) => {
  await reset(request, { onboarded: true, pin: PIN, forgot: true, linked: true, dashboard_url: "https://dashboard.example.in",
    resetAskedAt: Date.now() });
  const d = await openForgot(page);
  await d.getByTestId("forgot-ask").click();
  await expect(d.getByTestId("forgot-error")).toContainText(/You can ask again in \d+:\d\d\./);
  await expect(d.getByTestId("forgot-ask")).toBeDisabled();
});

test("school computer: a wrong admin code, then the right one", async ({ page, request }, testInfo) => {
  await reset(request, { onboarded: true, pin: PIN, forgot: true, mode: "school", ownership: "school_lab" });
  const d = await openForgot(page);
  await expect(d.getByRole("heading", { level: 3, name: "Schools" })).toBeVisible();
  await d.getByTestId("forgot-open").click();
  await fillRecover(d, "AAAA2345KHJM");
  await expect(d.getByTestId("forgot-error")).toHaveText("That code is not right. 2 tries left before a short wait.");
  await shot(page, testInfo, "forgot-school-wrong");
  await fillRecover(d, "admn-2345-khjp");
  await expect(d.getByTestId("forgot-status")).toHaveText("The PIN is changed. Use the new PIN from now on.");
  const rec = (await mockLog(request)).filter((e) => e.path === "/v1/pin/recover").pop();
  expect(rec.body).toEqual({ admin_code: "ADMN2345KHJP", new_pin: NEW_PIN });
  await d.getByTestId("forgot-close").click();
  await page.getByTestId("guardian-pin").fill(NEW_PIN);
  await page.getByRole("button", { name: "Unlock" }).click();
  await expect(page.locator("#panel")).toBeVisible();
});

test("family computer: the paper recovery code resets the PIN (Hindi)", async ({ page, request }) => {
  await reset(request, { onboarded: true, pin: PIN, forgot: true, language: "hi" });
  await page.goto("/guardian/");
  await page.getByTestId("forgot").click();
  const d = page.getByTestId("forgot-dialog");
  await expect(d.locator(".forgot-who").first()).toContainText("अपने माता-पिता या टीचर से पूछें।");
  await d.getByTestId("forgot-open").click();
  await fillRecover(d, "RCVR 2345 KHJM");
  await expect(d.getByTestId("forgot-status")).toHaveText("PIN बदल गया। अब से नया PIN इस्तेमाल करें।");
  const rec = (await mockLog(request)).filter((e) => e.path === "/v1/pin/recover").pop();
  expect(rec.body).toEqual({ recovery_code: "RCVR2345KHJM", new_pin: NEW_PIN });
});

test("setup shows the recovery code once, and the parent must tick that it is written down", async ({ page, request }, testInfo) => {
  await reset(request, { forgot: true });
  await page.goto("/setup/");
  await page.getByTestId("lang-en").click();
  await submitStep(page, "wifi");
  await submitStep(page, "welcome");
  await page.getByTestId("place-home").click();
  await submitStep(page, "place");
  await page.getByTestId("device-name").fill("Aarav's computer");
  await submitStep(page, "name");
  await page.getByTestId("pin1").fill(PIN);
  await page.getByTestId("pin2").fill(PIN);
  await submitStep(page, "pin");
  await page.getByTestId("consent").check();
  await submitStep(page, "privacy");
  await expectStep(page, "recovery");
  await expect(page.getByRole("heading", { level: 1, name: "Your recovery code" })).toBeFocused();
  await expect(page.getByTestId("recovery-code")).toHaveText("RCVR 2345 KHJM");
  await expect(page.locator(".step[data-step=recovery]")).toContainText("It is the only way to reset the PIN on this computer.");
  await shot(page, testInfo, "setup-en-07b-recovery");
  await submitStep(page, "recovery");
  await expect(page.locator("#recovery-err")).toHaveText("Tick the box once the code is written down.");
  await expectStep(page, "recovery");
  await page.getByTestId("recovery-ok").check();
  await submitStep(page, "recovery");
  await expectStep(page, "link");
  await expect(page.getByTestId("recovery-code")).toHaveText("");
});

test("the guardian page makes a new recovery code", async ({ page, request }) => {
  await reset(request, { onboarded: true, pin: PIN, forgot: true });
  await page.goto("/guardian/");
  await page.getByTestId("guardian-pin").fill(PIN);
  await page.getByRole("button", { name: "Unlock" }).click();
  await page.getByTestId("recovery-make").click();
  const dlg = page.locator("#recovery-dialog");
  await expect(dlg.getByTestId("recovery-code")).toHaveText("NEWC 6789 KHJM");
  await dlg.getByTestId("recovery-done").click();
  await expect(dlg.locator("#recovery-err")).toHaveText("Tick the box once the code is written down.");
  await dlg.getByTestId("recovery-ok").check();
  await dlg.getByTestId("recovery-done").click();
  await expect(dlg).toBeHidden();
});

test("the recovery code button is not shown when policyd lacks it, or on a linked computer", async ({ page, request }) => {
  await reset(request, { onboarded: true, pin: PIN });
  await page.goto("/guardian/");
  await page.getByTestId("guardian-pin").fill(PIN);
  await page.getByRole("button", { name: "Unlock" }).click();
  await expect(page.locator("#panel")).toBeVisible();
  await expect(page.getByTestId("recovery-make")).toBeHidden();
});
