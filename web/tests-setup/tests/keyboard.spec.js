const { test, expect } = require("@playwright/test");
const { PIN, reset, calm, expectStep, tabTo, step } = require("./helpers");

test("complete onboarding with the keyboard only", async ({ page, request }) => {
  await reset(request);
  await calm(page);
  await page.goto("/setup/");
  await expectStep(page, "language");
  await tabTo(page, page.getByTestId("lang-hi"));
  await page.keyboard.press("Shift+Tab");
  await expect(page.getByTestId("lang-en")).toBeFocused();
  await page.keyboard.press("Enter");
  await expectStep(page, "wifi");
  await expect(page.getByRole("heading", { level: 1, name: "Connect to the internet" })).toBeFocused();
  await tabTo(page, step(page, "wifi").locator('button[type="submit"]'));
  await page.keyboard.press("Space");
  await expectStep(page, "welcome");
  await expect(page.getByRole("heading", { level: 1, name: "Welcome to Khoj OS" })).toBeFocused();
  await tabTo(page, step(page, "welcome").locator('button[type="submit"]'));
  await page.keyboard.press("Enter");

  await expectStep(page, "place");
  await tabTo(page, page.locator('input[value="family"]'));
  await page.keyboard.press("ArrowDown"); // moves to and checks "school lab"
  await expect(page.locator('input[value="school_lab"]')).toBeChecked();
  await page.keyboard.press("ArrowUp");
  await expect(page.locator('input[value="family"]')).toBeChecked();
  await tabTo(page, step(page, "place").locator('button[type="submit"]'));
  await page.keyboard.press("Enter");

  await expectStep(page, "name");
  await tabTo(page, page.getByTestId("device-name"));
  await page.keyboard.type("Aarav's computer");
  await page.keyboard.press("Enter");

  await expectStep(page, "pin");
  await tabTo(page, page.getByTestId("pin1"));
  await page.keyboard.type(PIN);
  await page.keyboard.press("Tab");
  await page.keyboard.type(PIN);
  await page.keyboard.press("Enter");

  await expectStep(page, "privacy");
  await tabTo(page, page.getByTestId("consent"));
  await page.keyboard.press("Space");
  await tabTo(page, step(page, "privacy").locator('button[type="submit"]'));
  await page.keyboard.press("Enter");

  await expectStep(page, "link");
  await tabTo(page, page.getByTestId("link-yes"));
  await page.keyboard.press("Enter");
  await tabTo(page, page.getByTestId("dashboard-url"));
  await page.keyboard.press("Control+A");
  await page.keyboard.type("https://dashboard.example.in");
  await tabTo(page, page.getByRole("tab", { name: "Scan a QR code" }));
  await page.keyboard.press("ArrowRight");
  const codeTab = page.getByRole("tab", { name: "Type a pairing code" });
  await expect(codeTab).toBeFocused();
  await expect(codeTab).toHaveAttribute("aria-selected", "true");
  await tabTo(page, page.getByTestId("pairing-code"));
  await page.keyboard.type("TEST2345");
  await page.keyboard.press("Enter");

  await expectStep(page, "ready");
  await tabTo(page, page.getByTestId("start"));
  await page.keyboard.press("Enter");
  await expect(page).toHaveURL(/\/$/);
});

test("guardian and blocked screens work with the keyboard", async ({ page, request }) => {
  await reset(request, { onboarded: true, pin: PIN, now_allowed: false });
  await calm(page);
  await page.goto("/guardian/");
  await expect(page.getByTestId("guardian-pin")).toBeFocused();
  await page.keyboard.type(PIN);
  await page.keyboard.press("Enter");
  await expect(page.locator("#panel")).toBeVisible();
  await tabTo(page, page.getByTestId("exam-toggle"));
  await page.keyboard.press("Enter");
  await expect(page.getByTestId("exam-status")).toHaveText("Exam mode is on.");

  await page.goto("/blocked");
  await tabTo(page, page.getByTestId("extend"));
  await page.keyboard.press("Enter");
  await expect(page.getByTestId("extend-pin")).toBeFocused();
  await page.keyboard.press("Escape");
  await expect(page.getByTestId("extend")).toBeFocused();
});
