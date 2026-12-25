const { test, expect } = require("@playwright/test");
const { PIN, reset, mockState, mockLog, calm, shot } = require("./helpers");

async function unlock(page) {
  await page.goto("/guardian/");
  await page.getByTestId("guardian-pin").fill(PIN);
  await page.getByRole("button", { name: "Unlock" }).click();
  await expect(page.locator("#panel")).toBeVisible();
}

test.beforeEach(async ({ page, request }) => {
  await reset(request, { onboarded: true, pin: PIN, device_name: "Aarav's computer" });
  await calm(page);
});

test("edit local rules when not linked", async ({ page, request }, testInfo) => {
  await unlock(page);
  await expect(page.getByTestId("link-status")).toHaveText("Not linked. You set the rules here, on this computer.");
  await shot(page, testInfo, "guardian-03-unlocked");
  await page.getByTestId("limit").selectOption({ label: "2 hours" });
  await page.getByTestId("installs").check();
  await page.getByRole("checkbox", { name: "Coding" }).uncheck();
  await expect(page.getByRole("checkbox", { name: /Khoj browser/ })).toBeDisabled();
  await page.getByRole("button", { name: "Add more hours" }).click();
  await page.getByTestId("sites").fill("not a site!");
  await page.getByTestId("save").click();
  await expect(page.locator("#sites-err")).toHaveText("This is not a website name: not a site!");
  await page.getByTestId("sites").fill("https://games.example.com/play\nvideos.example.org");
  await page.getByTestId("safe").uncheck();
  await page.getByTestId("save").click();
  await expect(page.locator("#rules-ok")).toHaveText("Rules saved.");
  await page.locator("#rules-ok").scrollIntoViewIfNeeded();
  await shot(page, testInfo, "guardian-04-saved");
  const p = (await mockState(request)).policy;
  expect(p.daily_limit_minutes).toBe(120);
  expect(p.install_allowed).toBe(true);
  expect(p.allowed_apps).toEqual(["khoj-browser", "khoj-books", "khoj-tutor"]);
  expect(p.blocked_sites).toEqual(["games.example.com", "videos.example.org"]);
  expect(p.safe_search).toBe(false);
  expect(p.run_hours).toEqual([
    { days: ["mon", "tue", "wed", "thu", "fri"], start: "06:00", end: "21:00" },
    { days: ["sat", "sun"], start: "08:00", end: "20:00" },
  ]);
  const put = (await mockLog(request)).find((e) => e.method === "PUT");
  expect(put.body.guardian_pin).toBe(PIN);
});

test("hours must make sense", async ({ page }) => {
  await unlock(page);
  const rule = page.locator(".g-rule").first();
  for (const d of ["Mon", "Tue", "Wed", "Thu", "Fri"]) await rule.getByText(d, { exact: true }).click();
  await page.getByTestId("save").click();
  await expect(rule.locator(".field-error")).toHaveText("Choose at least one day.");
  await rule.getByText("Sat", { exact: true }).click();
  await rule.getByLabel("To").fill("05:00");
  await page.getByTestId("save").click();
  await expect(rule.locator(".field-error")).toHaveText("The end time must be after the start time.");
});

test("turn exam mode on and off", async ({ page, request }, testInfo) => {
  await unlock(page);
  await expect(page.getByTestId("exam-status")).toHaveText("Exam mode is off.");
  await page.getByTestId("exam-toggle").click();
  await expect(page.getByTestId("exam-status")).toHaveText("Exam mode is on.");
  expect((await mockState(request)).policy.exam_mode).toBe(true);
  await shot(page, testInfo, "guardian-05-exam-on");
  await page.getByTestId("exam-toggle").click();
  await expect(page.getByTestId("exam-status")).toHaveText("Exam mode is off.");
});

test("linked device: read-only rules and unlink", async ({ page, request }, testInfo) => {
  await reset(request, { onboarded: true, pin: PIN, linked: true, dashboard_url: "https://dashboard.example.in", policy: { daily_limit_minutes: 90 } });
  await unlock(page);
  await expect(page.getByTestId("link-status")).toHaveText("Linked to dashboard.example.in. Rules are set on the dashboard.");
  await expect(page.locator("#rules-read")).toContainText("1 h 30 min");
  await expect(page.locator("#rules-form")).toBeHidden();
  await expect(page.getByTestId("exam-toggle")).toBeHidden();
  await shot(page, testInfo, "guardian-06-linked");
  await page.getByRole("button", { name: "Unlink this computer" }).click();
  await expect(page.getByRole("dialog")).toBeVisible();
  await shot(page, testInfo, "guardian-07-unlink-confirm");
  await page.getByTestId("unlink-confirm").click();
  await expect(page.getByTestId("link-status")).toHaveText("Not linked. You set the rules here, on this computer.");
  expect((await mockState(request)).linked).toBe(false);
});

test("Hindi guardian screen", async ({ page, request }, testInfo) => {
  await reset(request, { onboarded: true, pin: PIN, language: "hi" });
  await page.goto("/guardian/");
  await page.getByTestId("guardian-pin").fill(PIN);
  await page.getByRole("button", { name: "खोलें" }).click();
  await expect(page.getByRole("heading", { level: 1, name: "अभिभावक सेटिंग्स" })).toBeVisible();
  await expect(page.getByTestId("exam-toggle")).toHaveText("परीक्षा मोड चालू करें");
  await shot(page, testInfo, "guardian-08-hindi");
});

test("delete my child's data: linked computer", async ({ page, request }, testInfo) => {
  await reset(request, { onboarded: true, pin: PIN, linked: true, dashboard_url: "https://dashboard.example.in",
    device_name: "Aarav's computer", consent: { notice: "2026-12-v1", language: "en", at: "2027-01-05T10:00:00+05:30" } });
  await unlock(page);
  await expect(page.getByTestId("consent-status")).toHaveText("You agreed to the privacy notice on 5 January 2027.");
  await page.getByTestId("erase").click();
  await expect(page.getByRole("dialog")).toBeVisible();
  await expect(page.getByRole("dialog")).toContainText("This cannot be undone.");
  await shot(page, testInfo, "guardian-09-erase-confirm");
  await page.getByTestId("erase-confirm").click();
  await expect(page.locator("#panel-ok")).toHaveText("Your child's data was deleted on this computer, and the dashboard was asked to delete its copy.");
  await expect(page.getByTestId("consent-status")).toHaveText("No consent is recorded on this computer.");
  await expect(page.getByTestId("link-status")).toHaveText("Not linked. You set the rules here, on this computer.");
  const st = await mockState(request);
  expect(st.linked).toBe(false);
  expect(st.consent).toBe(null);
  expect(st.erasedFrom).toBe("https://dashboard.example.in");
  const erase = (await mockLog(request)).find((e) => e.path === "/v1/erase");
  expect(erase.body).toEqual({ guardian_pin: PIN });
});

test("delete my child's data: cancel keeps everything", async ({ page, request }) => {
  await unlock(page);
  await page.getByTestId("erase").click();
  await page.getByRole("dialog").getByRole("button", { name: "Cancel" }).click();
  await expect(page.getByTestId("erase")).toBeFocused();
  expect((await mockLog(request)).some((e) => e.path === "/v1/erase")).toBe(false);
  expect((await mockState(request)).device_name).toBe("Aarav's computer");
});
