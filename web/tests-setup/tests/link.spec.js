const { test, expect } = require("@playwright/test");
const { PIN, reset, mockState, mockLog, calm, shot, decodeQr } = require("./helpers");

async function unlockGuardian(page) {
  await page.goto("/guardian/");
  await page.getByTestId("guardian-pin").fill(PIN);
  await page.getByRole("button", { name: "Unlock" }).click();
  await expect(page.locator("#panel")).toBeVisible();
}

test.beforeEach(async ({ page, request }) => {
  await reset(request, { onboarded: true, pin: PIN, device_name: "Aarav's computer" });
  await calm(page);
});

test("QR code expires and a new one can be made", async ({ page, request }, testInfo) => {
  await reset(request, { onboarded: true, pin: PIN, linkTtlSec: 3 });
  await unlockGuardian(page);
  await page.getByRole("button", { name: "Link with a dashboard" }).click();
  await page.getByTestId("dashboard-url").fill("https://dashboard.example.in");
  await page.getByRole("button", { name: "Show QR code" }).click();
  await expect(page.getByTestId("qr-status")).toHaveText("Waiting for approval on your phone…");
  const first = (await mockState(request)).link.token;
  await expect(page.getByTestId("qr-status")).toHaveText("This QR code has expired.", { timeout: 10_000 });
  await expect(page.locator(".lk-qr")).toHaveClass(/is-expired/);
  await shot(page, testInfo, "link-qr-expired");
  await page.getByRole("button", { name: "Make a new QR code" }).click();
  await expect(page.getByTestId("qr-status")).toHaveText("Waiting for approval on your phone…");
  const second = (await mockState(request)).link.token;
  expect(second).not.toBe(first);
  expect(await decodeQr(page)).toContain(second);
});

test("QR link failure from the dashboard offers a retry", async ({ page, request }) => {
  await unlockGuardian(page);
  await page.getByRole("button", { name: "Link with a dashboard" }).click();
  await page.getByTestId("dashboard-url").fill("https://dashboard.example.in");
  await page.getByRole("button", { name: "Show QR code" }).click();
  await expect(page.getByTestId("qr-status")).toHaveText("Waiting for approval on your phone…");
  await request.post("/__mock/fail-link");
  await expect(page.getByTestId("qr-status")).toContainText("could not link this computer");
  await expect(page.getByRole("button", { name: "Make a new QR code" })).toBeVisible();
});

test("QR flow from guardian links the device", async ({ page, request }, testInfo) => {
  await unlockGuardian(page);
  await page.getByRole("button", { name: "Link with a dashboard" }).click();
  await page.getByTestId("dashboard-url").fill("https://dashboard.example.in");
  await page.getByRole("button", { name: "Show QR code" }).click();
  await expect(page.getByTestId("qr").locator("svg")).toBeVisible();
  await shot(page, testInfo, "guardian-link-qr");
  await request.post("/__mock/approve");
  await expect(page.getByTestId("link-status")).toHaveText("Linked to dashboard.example.in. Rules are set on the dashboard.");
});

test("pairing code: wrong code, then the right one", async ({ page, request }, testInfo) => {
  await unlockGuardian(page);
  await page.getByRole("button", { name: "Link with a dashboard" }).click();
  await page.getByTestId("dashboard-url").fill("https://dashboard.example.in");
  const codeTab = page.getByRole("tab", { name: "Type a pairing code" });
  await codeTab.click();
  await expect(codeTab).toHaveAttribute("aria-selected", "true");
  await page.getByTestId("pairing-code").fill("ABC");
  await page.getByRole("button", { name: "Link this computer" }).click();
  await expect(page.locator("#lk-code-err")).toHaveText("The code has 8 letters and numbers, like ABCD-2345.");
  await page.getByTestId("pairing-code").fill("ABCD-2345");
  await page.getByRole("button", { name: "Link this computer" }).click();
  await expect(page.locator("#lk-err")).toContainText("That code didn't work.");
  await shot(page, testInfo, "link-code-wrong");
  await page.getByTestId("pairing-code").fill("TEST-2345");
  await page.getByRole("button", { name: "Link this computer" }).click();
  await expect(page.getByTestId("link-status")).toContainText("Linked to dashboard.example.in", { timeout: 10_000 });
  expect((await mockState(request)).linked).toBe(true);
});

test("dashboard address is checked before linking", async ({ page }) => {
  await unlockGuardian(page);
  await page.getByRole("button", { name: "Link with a dashboard" }).click();
  const url = page.getByTestId("dashboard-url");
  await expect(url).toHaveValue("https://");
  await page.getByRole("button", { name: "Show QR code" }).click();
  await expect(page.locator("#lk-url-err")).toHaveText("Type the dashboard address.");
  await url.fill("http://dashboard.example.in");
  await page.getByRole("button", { name: "Show QR code" }).click();
  await expect(page.locator("#lk-url-err")).toHaveText("The address must start with https:// so the link stays private.");
  await url.fill("not a url");
  await page.getByRole("button", { name: "Show QR code" }).click();
  await expect(page.locator("#lk-url-err")).toContainText("doesn't look like a web address");
  await url.fill("dashboard.example.in/");
  await page.getByRole("button", { name: "Show QR code" }).click();
  await expect(url).toHaveValue("https://dashboard.example.in");
  await expect(page.getByTestId("qr").locator("svg")).toBeVisible();
});

test("unreachable dashboard gives a clear message", async ({ page }) => {
  await unlockGuardian(page);
  await page.getByRole("button", { name: "Link with a dashboard" }).click();
  await page.getByTestId("dashboard-url").fill("https://unreachable.example.in");
  await page.getByRole("button", { name: "Show QR code" }).click();
  await expect(page.locator("#lk-err")).toContainText("Couldn't reach the dashboard.");
});
