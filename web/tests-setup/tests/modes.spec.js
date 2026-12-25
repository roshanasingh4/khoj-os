// Device ownership modes in setup (docs/contracts.md, "Device ownership modes"):
// the internet step, the three ownership paths, school enrolment by code, QR,
// school network and signed USB file, the offline safeguards and lab sign-in.
const { test, expect } = require("@playwright/test");
const { PIN, reset, mockState, mockLog, calm, shot, step, expectStep, submitStep, walkToLink, walkToOwner, decodeQr } = require("./helpers");

const T = {
  en: { lab: "School lab computer", issued: "School computer to take home", enrol: "Join your school", signin: "Tap your name",
    handover: "Hand the computer to a parent for this step.", wifi: "Connect to the internet", go: "Enrol this computer" },
  hi: { lab: "स्कूल लैब का कंप्यूटर", issued: "घर ले जाने वाला स्कूल का कंप्यूटर", enrol: "अपने स्कूल से जोड़ें", signin: "अपने नाम पर टैप करें",
    handover: "यह कदम माता-पिता करें। कंप्यूटर उन्हें दें।", wifi: "इंटरनेट से जोड़ें", go: "यह कंप्यूटर जोड़ें" },
};
const OFFLINE = { net: { state: "disconnected", kind: null, ssid: null, strength: null } };
const SCHOOL_LAN = { net: { state: "limited", kind: "ethernet", ssid: null, strength: null } };
const HUBS = [{ name: "Lab 2 hub", url: "http://192.168.4.2:8080", school_name: "Sunrise Public School", fingerprint: "7F3A 91C2 0B4E D8A5", pinned: false }];

test.beforeEach(async ({ page }) => { await calm(page); });

async function chooseOwner(page, ownership) {
  await page.locator(`input[name="ownership"][value="${ownership}"]`).check({ force: true });
  await submitStep(page, "place");
}

for (const lang of ["en", "hi"]) {
  test(`internet step: join Wi-Fi with a password (${lang})`, async ({ page, request }, testInfo) => {
    await reset(request, OFFLINE);
    await page.goto("/setup/");
    await page.getByTestId("lang-" + lang).click();
    await expectStep(page, "wifi");
    await expect(page.getByRole("heading", { level: 1, name: T[lang].wifi })).toBeVisible();
    await expect(page.getByTestId("net-row")).toHaveCount(3);
    await expect(page.getByTestId("wifi-skip")).toBeVisible();
    await shot(page, testInfo, `modes-${lang}-01-wifi-list`);
    await page.getByTestId("net-row").filter({ hasText: "Sharma Home" }).click();
    await page.getByTestId("wifi-pass").fill("wrong-pass");
    await page.getByTestId("wifi-connect").click();
    await expect(page.getByTestId("net-status")).toHaveAttribute("data-state", "connecting");
    await expect(page.getByTestId("wifi-err")).not.toBeEmpty({ timeout: 40_000 });
    await shot(page, testInfo, `modes-${lang}-02-wifi-wrong-password`);
    await page.getByTestId("wifi-pass").fill("chai-time-42");
    await page.getByTestId("wifi-connect").click();
    await expect(page.getByTestId("net-status")).toHaveAttribute("data-state", "connected");
    await expect(page.getByTestId("net-status")).toContainText("Sharma Home");
    await expect(page.getByTestId("wifi-skip")).toBeHidden();
    await shot(page, testInfo, `modes-${lang}-03-wifi-connected`);
    const log = await mockLog(request);
    const joins = log.filter((e) => e.path === "/api/system/wifi/connect");
    expect(joins.map((e) => e.body.ssid)).toEqual(["Sharma Home", "Sharma Home"]);
    await submitStep(page, "wifi");
    await expectStep(page, "welcome");
  });

  test(`family computer set up offline, with a parent-facing guardian step (${lang})`, async ({ page, request }, testInfo) => {
    await reset(request, OFFLINE);
    await walkToLink(page, { lang, offline: true, phone: "98765 43210", testInfo: null });
    // The link step offers "Link later" and no dashboard form while offline.
    await expect(page.getByTestId("link-offline")).toBeVisible();
    await expect(page.locator("#link-widget")).toBeHidden();
    await shot(page, testInfo, `modes-${lang}-10-family-link-later`);
    const onb = (await mockLog(request)).find((e) => e.path === "/v1/onboarding");
    expect(onb.body).toMatchObject({ ownership: "family", guardian_phone: "9876543210", language: lang });
    await page.getByTestId("link-skip").click();
    await expectStep(page, "ready");
    await shot(page, testInfo, `modes-${lang}-11-family-ready`);
  });

  test(`ownership step and guardian step screens (${lang})`, async ({ page, request }, testInfo) => {
    await reset(request);
    await walkToOwner(page, lang);
    await expect(page.getByTestId("place-school")).toContainText(T[lang].lab);
    await expect(page.getByTestId("place-issued")).toContainText(T[lang].issued);
    await shot(page, testInfo, `modes-${lang}-04-owner`);
    await page.getByTestId("place-home").click();
    await submitStep(page, "place");
    await page.getByTestId("device-name").fill(lang === "hi" ? "अनन्या का कंप्यूटर" : "Ananya's computer");
    await submitStep(page, "name");
    await expect(page.getByTestId("handover")).toHaveText(T[lang].handover);
    await page.getByTestId("pin1").fill(PIN);
    await page.getByTestId("pin2").fill(PIN);
    await page.getByTestId("guardian-phone").fill("12345");
    await submitStep(page, "pin");
    await expect(page.locator("#phone-err")).not.toBeEmpty();
    await shot(page, testInfo, `modes-${lang}-05-guardian`);
    await page.getByTestId("guardian-phone").fill("");
    await submitStep(page, "pin");
    await expectStep(page, "privacy");
  });

  test(`school lab enrolled with a code, then student sign-in (${lang})`, async ({ page, request }, testInfo) => {
    await reset(request, { schoolAdminSent: false });
    await walkToOwner(page, lang);
    await chooseOwner(page, "school_lab");
    await expectStep(page, "enrol");
    await expect(page.getByRole("heading", { level: 1, name: T[lang].enrol })).toBeVisible();
    await page.getByTestId("school-url").fill("sunrise.example.in");
    await page.getByTestId("enrol-code").fill("abcd-2345");
    await page.getByTestId("enrol-code-go").click();
    await expect(page.getByTestId("enrol-err")).not.toBeEmpty();
    await shot(page, testInfo, `modes-${lang}-20-lab-code-wrong`);
    await page.getByTestId("enrol-code").fill("kmnp-2345");
    await page.getByTestId("enrol-code-go").click();
    // The school sent no admin PIN: the lab in-charge sets one.
    await expectStep(page, "adminpin");
    await shot(page, testInfo, `modes-${lang}-21-lab-admin-pin`);
    await page.getByTestId("apin1").fill("5791");
    await page.getByTestId("apin2").fill("5791");
    await submitStep(page, "adminpin");
    await expectStep(page, "ready");
    await shot(page, testInfo, `modes-${lang}-22-lab-ready`);
    const enrol = (await mockLog(request)).filter((e) => e.path === "/v1/school/enrol").pop();
    expect(enrol.body).toMatchObject({ method: "code", school_url: "https://sunrise.example.in", code: "KMNP-2345", ownership: "school_lab", language: lang });
    expect((await mockLog(request)).some((e) => e.path === "/v1/onboarding")).toBe(false);
    await submitStep(page, "ready");
    await expect(page).toHaveURL(/\/setup\/signin\/$/);
    await expect(page.getByRole("heading", { level: 1, name: T[lang].signin })).toBeVisible();
  });

  test(`lab sign-in: roster, PIN pad, card and guest (${lang})`, async ({ page, request }, testInfo) => {
    await reset(request, { onboarded: true, mode: "school", ownership: "school_lab", language: lang, device_name: "Lab 2 PC 07", roster: true,
      school: { name: "Sunrise Public School", host: "sunrise.example.in", enrolled: true, fingerprint: "7F3A 91C2 0B4E D8A5", exam: false,
        in_school_hours: true, admin_set: true, config_at: null } });
    await page.goto("/setup/signin/");
    await expect(page.getByTestId("student")).toHaveCount(12);
    await expect(page.getByTestId("school-name")).toHaveText("Sunrise Public School");
    await expect(page.getByTestId("student").first().locator("img")).toBeVisible();
    await shot(page, testInfo, `modes-${lang}-30-signin-roster`);
    // Class chips filter the wall.
    await page.getByTestId("classes").getByRole("tab", { name: "7 B" }).click();
    await expect(page.getByTestId("student")).toHaveCount(4);
    await page.getByTestId("student").filter({ hasText: "Meera Nair" }).click();
    await expect(page.getByTestId("sheet-name")).toHaveText("Meera Nair");
    for (const k of ["1", "1", "1", "1"]) await page.locator(`#pad button[data-k="${k}"]`).click();
    await page.getByTestId("pin-ok").click();
    await expect(page.getByTestId("pin-err")).not.toBeEmpty();
    await shot(page, testInfo, `modes-${lang}-31-signin-pin-wrong`);
    await page.keyboard.type("3816");
    await page.getByTestId("pin-ok").click();
    await expect(page).toHaveURL(/\/$/);
    expect((await mockState(request)).lab).toMatchObject({ student_id: "s-06", name: "Meera Nair" });

    // Back on the sign-in page with a session: sign out (the session is wiped).
    await page.goto("/setup/signin/");
    await expect(page.locator("#active")).toBeVisible();
    await shot(page, testInfo, `modes-${lang}-32-signin-active`);
    await page.getByTestId("signout").click();
    await expect(page.getByTestId("student").first()).toBeVisible();
    expect((await mockState(request)).lab).toBeNull();

    // A QR card read by a USB scanner (it types the card and Enter).
    await page.keyboard.type("KHOJCARD1:s-02:card-secret-0123456789\n", { delay: 5 });
    await expect(page).toHaveURL(/\/$/);
    expect((await mockState(request)).lab).toMatchObject({ student_id: "s-02" });
    await request.post("/__mock/set", { data: { lab: null } });

    // Guest.
    await page.goto("/setup/signin/");
    await page.getByTestId("guest").click();
    await expect(page).toHaveURL(/\/$/);
    expect((await mockState(request)).lab).toMatchObject({ guest: true });
  });

  test(`school take-home computer: parents may add stricter rules (${lang})`, async ({ page, request }, testInfo) => {
    await reset(request);
    await walkToOwner(page, lang);
    await chooseOwner(page, "school_issued");
    await expectStep(page, "enrol");
    await shot(page, testInfo, `modes-${lang}-40-issued-enrol`);
    await page.getByTestId("school-url").fill("https://sunrise.example.in");
    await page.getByTestId("enrol-code").fill("KMNP2345");
    await page.getByTestId("enrol-code-go").click();
    await expectStep(page, "parent");
    await shot(page, testInfo, `modes-${lang}-41-issued-parent`);
    await submitStep(page, "parent");
    await expectStep(page, "ready");
    await shot(page, testInfo, `modes-${lang}-42-issued-ready`);
    expect((await mockLog(request)).find((e) => e.path === "/v1/school/enrol").body.ownership).toBe("school_issued");
  });
}

test("school lab enrolled by QR pairing: the admin approves on a phone", async ({ page, request }, testInfo) => {
  await reset(request);
  await walkToOwner(page, "en");
  await chooseOwner(page, "school_lab");
  await page.getByTestId("way-qr").click();
  await page.getByTestId("school-url-qr").fill("https://sunrise.example.in");
  await page.getByTestId("pair-qr-go").click();
  await expect(page.getByTestId("pair-qr").locator("svg")).toBeVisible();
  await expect(page.getByTestId("pair-match")).toHaveText("418203");
  expect(await decodeQr(page, "[data-testid=pair-qr] svg")).toMatch(/^https:\/\/sunrise\.example\.in\/pair\?c=/);
  await shot(page, testInfo, "modes-en-23-lab-qr");
  await request.post("/__mock/approve-pair");
  await expectStep(page, "ready");
});

test("school lab on the school network without internet: LAN pairing with a hub", async ({ page, request }, testInfo) => {
  await reset(request, { ...SCHOOL_LAN, hubs: HUBS });
  await page.goto("/setup/");
  await page.getByTestId("lang-en").click();
  await expect(page.getByTestId("net-status")).toHaveAttribute("data-state", "limited");
  await submitStep(page, "wifi");
  await submitStep(page, "welcome");
  await chooseOwner(page, "school_lab");
  // Without internet the school network way is chosen; code and QR say why they can't be used.
  await expect(page.getByTestId("way-lan")).toHaveAttribute("aria-selected", "true");
  await page.getByTestId("lan-find").click();
  await expect(page.getByTestId("hub")).toHaveCount(1);
  await expect(page.getByTestId("hub")).toContainText("7F3A 91C2 0B4E D8A5");
  await shot(page, testInfo, "modes-en-24-lab-lan-hubs");
  await page.getByTestId("hub").click();
  await expect(page.getByTestId("pair-lan-status")).toContainText("Lab 2, Sunrise Public School");
  await expect(page.getByTestId("pair-lan-match")).toHaveText("418203");
  await shot(page, testInfo, "modes-en-25-lab-lan-waiting");
  const start = (await mockLog(request)).find((e) => e.path === "/v1/school/pair/start");
  expect(start.body).toMatchObject({ school_url: "http://192.168.4.2:8080", lan: true });
  await page.getByTestId("way-code").click();
  await expect(page.getByTestId("enrol-offline")).toBeVisible();
  await expect(page.getByTestId("enrol-code-go")).toBeDisabled();
  await page.getByTestId("way-lan").click();
  await request.post("/__mock/approve-pair");
  await expectStep(page, "ready");
});

for (const lang of ["en", "hi"]) {
  test(`school lab set up offline from the signed USB file (${lang})`, async ({ page, request }, testInfo) => {
    await reset(request, { ...OFFLINE, usbFile: "unsigned" });
    await page.goto("/setup/");
    await page.getByTestId("lang-" + lang).click();
    await page.getByTestId("wifi-skip").click();
    await submitStep(page, "welcome");
    await chooseOwner(page, "school_lab");
    await expect(page.getByTestId("way-file")).toHaveAttribute("aria-selected", "true");
    // An unsigned file is refused.
    await expect(page.getByTestId("enrol-err")).not.toBeEmpty();
    await expect(page.getByTestId("file-found")).toBeHidden();
    await shot(page, testInfo, `modes-${lang}-26-lab-usb-unsigned`);
    await request.post("/__mock/set", { data: { usbFile: "signed" } });
    await page.getByTestId("file-check").click();
    await expect(page.getByTestId("file-found")).toContainText("Sunrise Public School");
    await expect(page.getByTestId("file-trust")).not.toBeEmpty();
    await shot(page, testInfo, `modes-${lang}-27-lab-usb-signed`);
    await page.getByTestId("file-go").click();
    await expectStep(page, "ready");
    expect((await mockLog(request)).find((e) => e.path === "/v1/school/enrol").body.method).toBe("file");
  });
}

test("safeguard: a computer with a school file can't be set up as a family computer", async ({ page, request }, testInfo) => {
  await reset(request, { ...OFFLINE, usbFile: "signed" });
  await walkToOwnerOffline(page);
  await page.getByTestId("place-home").click();
  await submitStep(page, "place");
  await page.getByTestId("device-name").fill("PC");
  await submitStep(page, "name");
  await page.getByTestId("pin1").fill(PIN);
  await page.getByTestId("pin2").fill(PIN);
  await submitStep(page, "pin");
  await page.getByTestId("consent").check();
  await submitStep(page, "privacy");
  await expect(page.locator("#privacy-err")).toHaveText("This is a school computer. Only the school's admin can change this.");
  await shot(page, testInfo, "modes-en-50-safeguard-school-file");
  expect((await mockState(request)).onboarded).toBe(false);
});

async function walkToOwnerOffline(page) {
  await page.goto("/setup/");
  await page.getByTestId("lang-en").click();
  await page.getByTestId("wifi-skip").click();
  await submitStep(page, "welcome");
  await expectStep(page, "place");
}

test("guardian screen: classroom hub on school computers, link reminder on new family ones", async ({ page, request }, testInfo) => {
  await reset(request, { onboarded: true, pin: PIN, onboarded_at: new Date().toISOString() });
  await page.goto("/guardian/");
  await page.getByTestId("guardian-pin").fill(PIN);
  await page.getByTestId("guardian-pin").press("Enter");
  await expect(page.getByTestId("link-reminder")).toBeVisible();
  await expect(page.getByTestId("hub-open")).toBeHidden();
  await shot(page, testInfo, "modes-en-60-guardian-family-reminder");
  await reset(request, { onboarded: true, pin: PIN, mode: "school", ownership: "school_issued",
    school: { name: "Sunrise Public School", host: "sunrise.example.in", enrolled: true, fingerprint: "7F3A 91C2 0B4E D8A5" } });
  await page.goto("/guardian/");
  await page.getByTestId("guardian-pin").fill(PIN);
  await page.getByTestId("guardian-pin").press("Enter");
  await expect(page.getByTestId("hub-open")).toHaveAttribute("href", "http://127.0.0.1:8736/");
  await expect(page.getByTestId("link-reminder")).toBeHidden();
  await expect(page.getByTestId("labmode-status")).toBeHidden();
  await shot(page, testInfo, "modes-en-61-guardian-school-hub");
  // A lab computer shows the school's lab mode, read-only.
  await reset(request, { onboarded: true, pin: PIN, mode: "school", ownership: "school_lab",
    school: { name: "Sunrise Public School", host: "sunrise.example.in", enrolled: true, fingerprint: "7F3A 91C2 0B4E D8A5" } });
  await page.goto("/guardian/");
  await page.getByTestId("guardian-pin").fill(PIN);
  await page.getByTestId("guardian-pin").press("Enter");
  await expect(page.getByTestId("labmode-status")).toHaveText("On");
  await page.getByTestId("labmode-status").scrollIntoViewIfNeeded();
  await shot(page, testInfo, "modes-en-62-guardian-lab-mode");
});
