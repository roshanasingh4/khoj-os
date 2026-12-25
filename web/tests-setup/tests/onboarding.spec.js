const { test, expect } = require("@playwright/test");
const { PIN, reset, mockState, mockLog, calm, shot, expectStep, submitStep, walkToLink, decodeQr, step } = require("./helpers");

test.beforeEach(async ({ page, request }) => { await reset(request); await calm(page); });

test("full onboarding in English, linked by QR code", async ({ page, request }, testInfo) => {
  await walkToLink(page, { lang: "en", testInfo });

  const log = await mockLog(request);
  const onb = log.find((e) => e.path === "/v1/onboarding");
  expect(onb.body).toEqual({ mode: "home", language: "en", device_name: "Aarav's computer", guardian_pin: PIN,
    consent: { notice: "2026-12-v1", language: "en" } });
  expect((await mockState(request)).consent).toMatchObject({ notice: "2026-12-v1", language: "en" });

  await expect(page.getByRole("heading", { level: 1, name: "Link with a parent dashboard" })).toBeVisible();
  await page.getByTestId("dashboard-url").fill("https://dashboard.example.in");
  await page.getByRole("button", { name: "Show QR code" }).click();
  await expect(page.getByTestId("qr").locator("svg")).toBeVisible();
  await expect(page.getByTestId("qr-status")).toHaveText("Waiting for approval on your phone…");
  await expect(page.getByTestId("qr-expiry")).toContainText("This QR code works for");
  const st = await mockState(request);
  await expect(page.getByTestId("pairing-hint")).toHaveText(st.link.hint);
  await shot(page, testInfo, "setup-en-09-link-qr");

  const start = (await mockLog(request)).find((e) => e.path === "/v1/link/start");
  expect(start.body).toEqual({ dashboard_url: "https://dashboard.example.in", guardian_pin: PIN });
  expect(await decodeQr(page)).toBe(`https://dashboard.example.in/link?c=${st.link.token}`);

  await request.post("/__mock/approve");
  await expect(page.locator("#lk-ok")).toHaveText("Linked to dashboard.example.in");
  await expectStep(page, "ready");
  await expect(page.locator("#ready-lead")).toContainText("is linked to dashboard.example.in");
  const rules = page.getByTestId("ready-rules");
  await expect(rules).toContainText("Mon to Fri, 6:00 AM to 9:00 PM");
  await expect(rules).toContainText("Can't be installed");
  await expect(rules).toContainText("SafeSearch on");
  await shot(page, testInfo, "setup-en-10-ready");
  await submitStep(page, "ready");
  await expect(page).toHaveURL(/\/$/);
});

test("full onboarding in Hindi, school, linked by pairing code", async ({ page, request }, testInfo) => {
  await walkToLink(page, { lang: "hi", mode: "school", name: "लैब PC 3", testInfo });
  await expect(page.getByRole("heading", { level: 1, name: "अपने स्कूल के डैशबोर्ड से जोड़ें" })).toBeVisible();
  await page.getByTestId("dashboard-url").fill("dashboard.school.example.in");
  await page.getByRole("tab", { name: "पेयरिंग कोड लिखें" }).click();
  await page.getByTestId("pairing-code").fill("test2345");
  await expect(page.getByTestId("pairing-code")).toHaveValue("TEST-2345");
  await shot(page, testInfo, "setup-hi-09-link-code");
  await page.getByRole("button", { name: "यह कंप्यूटर जोड़ें" }).click();
  await expectStep(page, "ready");
  await expect(page.getByRole("heading", { level: 1, name: "सब तैयार है" })).toBeVisible();
  await expect(page.getByTestId("ready-rules")).toContainText("सोम से शुक्र");
  await shot(page, testInfo, "setup-hi-10-ready");

  const log = await mockLog(request);
  expect(log.find((e) => e.path === "/v1/onboarding").body).toEqual({ mode: "school", language: "hi", device_name: "लैब PC 3", guardian_pin: PIN,
    consent: { notice: "2026-12-v1", language: "hi" } });
  expect(log.find((e) => e.path === "/v1/link/code").body).toEqual({ dashboard_url: "https://dashboard.school.example.in", pairing_code: "TEST-2345", guardian_pin: PIN });
});

test("skip linking shows the local rules", async ({ page }, testInfo) => {
  await walkToLink(page);
  await page.getByTestId("link-skip").click();
  await expectStep(page, "ready");
  await expect(page.locator("#ready-lead")).toContainText("A parent or teacher can change them with the PIN");
  await shot(page, testInfo, "setup-en-10-ready-local");
});

test("the link step asks first, and \"No, continue\" is the main button", async ({ page, request }, testInfo) => {
  await walkToLink(page, { linkNow: false });
  await expect(page.getByRole("heading", { level: 1, name: "Do you have a dashboard address from your school or NGO?" })).toBeFocused();
  await expect(page.getByTestId("dashboard-url")).toBeHidden();
  await expect(page.getByTestId("link-no")).toHaveClass(/btn-primary/);
  await expect(page.getByTestId("link-yes")).not.toHaveClass(/btn-primary/);
  await shot(page, testInfo, "setup-en-08-link-ask");
  await page.getByTestId("link-no").click();
  await expectStep(page, "ready");
  expect((await mockLog(request)).some((e) => e.path.startsWith("/v1/link"))).toBe(false);
});

test("setup has eight steps and no Wi-Fi step; the consent line follows home or school", async ({ page }) => {
  await page.goto("/setup/");
  await expect(page.locator(".step")).toHaveCount(10); // eight steps, the recovery code (only when given) and "already set up"
  await expect(page.locator('.step[data-step="wifi"]')).toHaveCount(0);
  await page.getByTestId("lang-en").click();
  await submitStep(page, "welcome");
  await page.getByTestId("place-school").click();
  await submitStep(page, "place");
  await expect(page.locator("#progress-text")).toHaveText("Step 4 of 8");
  await expect(page.getByTestId("device-name")).toHaveAttribute("maxlength", "64");
  await page.getByTestId("device-name").fill("Lab PC 3");
  await submitStep(page, "name");
  await expect(step(page, "pin")).toContainText("Write this PIN on paper and keep it safe");
  await expect(page.getByText("PIN (4 to 6 numbers)")).toBeVisible();
  await page.getByTestId("pin1").fill(PIN);
  await page.getByTestId("pin2").fill(PIN);
  await submitStep(page, "pin");
  await expect(step(page, "privacy").locator(".consent-check")).toContainText("I am setting up this computer for the school.");
  await page.locator("#oobe [data-back]:visible").click();
  await page.locator("#oobe [data-back]:visible").click();
  await page.locator("#oobe [data-back]:visible").click();
  await page.getByTestId("place-home").click();
  await submitStep(page, "place");
  await submitStep(page, "name");
  await submitStep(page, "pin");
  await expect(step(page, "privacy").locator(".consent-check")).toContainText("I am this child's parent or legal guardian, and I agree.");
});

test("language can be switched mid-flow and every string changes", async ({ page }) => {
  await page.goto("/setup/");
  await page.getByTestId("lang-en").click();
  await expect(page.getByRole("heading", { level: 1, name: "Welcome to Khoj OS" })).toBeVisible();
  await page.locator("#lang-switch").click();
  await expect(page.locator(".k-pop [data-lang]")).toHaveCount(8);
  await page.locator('.k-pop [data-lang="hi"]').click();
  await expect(page.getByRole("heading", { level: 1, name: "Khoj OS में आपका स्वागत है" })).toBeVisible();
  await expect(page.locator("#progress-text")).toHaveText("चरण 2 / 8");
});

test("the language step lists the eight languages, each in its own script", async ({ page }) => {
  await page.goto("/setup/");
  const names = await page.locator(".lang-choice").allTextContents();
  expect(names.map((n) => n.trim())).toEqual(["English", "हिन्दी", "मराठी", "বাংলা", "தமிழ்", "తెలుగు", "ગુજરાતી", "ಕನ್ನಡ"]);
  await page.getByTestId("lang-te").click();
  await expect(page.locator("html")).toHaveAttribute("lang", "te");
  await expect(page.locator("#lang-switch")).toHaveText("తెలుగు");
});

test("setup validates name and PIN with clear messages", async ({ page }, testInfo) => {
  await page.goto("/setup/");
  await page.getByTestId("lang-en").click();
  await submitStep(page, "welcome");
  await submitStep(page, "place");
  await expect(page.locator("#place-err")).toHaveText("Choose home or school to continue.");
  await page.getByTestId("place-home").click();
  await submitStep(page, "place");
  await submitStep(page, "name");
  await expect(page.locator("#name-err")).toHaveText("Please type a name.");
  await page.getByTestId("device-name").fill("Aarav's computer");
  await submitStep(page, "name");
  await page.getByTestId("pin1").fill("1234");
  await page.getByTestId("pin2").fill("1234");
  await submitStep(page, "pin");
  await expect(page.locator("#pin-err")).toHaveText("This PIN is easy to guess. Try different numbers.");
  await page.getByTestId("pin1").fill("12");
  await submitStep(page, "pin");
  await expect(page.locator("#pin-err")).toHaveText("Use 4 to 6 numbers only.");
  await page.getByTestId("pin1").fill("2580");
  await page.getByTestId("pin2").fill("2581");
  await submitStep(page, "pin");
  await expect(page.locator("#pin-err")).toHaveText("The two PINs are different. Type them again.");
  await expect(page.getByTestId("pin2")).toBeFocused();
  await shot(page, testInfo, "setup-en-06-pin-error");
});

test("onboarding error is shown and can be retried", async ({ page, request }, testInfo) => {
  await page.route("**/api/policyd/v1/onboarding", (route) => route.abort(), { times: 1 });
  await page.goto("/setup/");
  await page.getByTestId("lang-en").click();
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
  await expect(page.locator("#privacy-err")).toContainText("couldn't reach its settings service");
  await shot(page, testInfo, "setup-en-07-privacy-error");
  await submitStep(page, "privacy");
  await expectStep(page, "link");
  expect((await mockState(request)).onboarded).toBe(true);
});

test("an onboarded device shows the already-set-up screen", async ({ page, request }, testInfo) => {
  await reset(request, { onboarded: true, pin: PIN, device_name: "Lab PC 3" });
  await page.goto("/setup/");
  await expectStep(page, "done");
  await shot(page, testInfo, "setup-en-11-already");
});

test("guardian consent is required before setup goes on", async ({ page, request }, testInfo) => {
  await page.goto("/setup/");
  await page.getByTestId("lang-en").click();
  await submitStep(page, "welcome");
  await page.getByTestId("place-home").click();
  await submitStep(page, "place");
  await page.getByTestId("device-name").fill("Aarav's computer");
  await submitStep(page, "name");
  await page.getByTestId("pin1").fill(PIN);
  await page.getByTestId("pin2").fill(PIN);
  await submitStep(page, "pin");
  await expectStep(page, "privacy");
  await expect(page.getByRole("heading", { level: 1, name: "Before your child uses this computer" })).toBeVisible();
  for (const h of ["Stored on this computer", "Sent to your dashboard, only if you link one", "Your rights"])
    await expect(step(page, "privacy").getByRole("heading", { level: 2, name: h })).toBeVisible();
  await submitStep(page, "privacy");
  await expect(page.locator("#consent-err")).toHaveText(/Tick the box to agree/);
  await expect(page.getByTestId("consent")).toBeFocused();
  expect((await mockLog(request)).some((e) => e.path === "/v1/onboarding")).toBe(false);
  await page.getByTestId("notice-more").locator("summary").click();
  await expect(page.getByTestId("notice-more")).toContainText("Cloudflare for Families");
  await shot(page, testInfo, "setup-en-07-consent-required");
  await page.getByTestId("consent").check();
  await expect(page.locator("#consent-err")).toHaveText("");
  await submitStep(page, "privacy");
  await expectStep(page, "link");
});

test("times and durations read naturally in Hindi (the shared formatter)", async ({ page }) => {
  await page.goto("/setup/");
  const out = await page.evaluate(async () => {
    const m = await import("/setup/common/i18n.js");
    await m.setLang("hi");
    return [m.minutesLabel(60), m.minutesLabel(120), m.minutesLabel(80), m.minutesLabel(45), m.clock("21:00"), m.clock("06:30"),
      m.dateLabel(new Date(2026, 11, 25)), m.mmss(125)];
  });
  expect(out).toEqual(["1 घंटा", "2 घंटे", "1 घंटा 20 मिनट", "45 मिनट", "रात 9:00", "सुबह 6:30", "25 दिसंबर", "2:05"]);
});
