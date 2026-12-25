// @ts-check
// Overflow pass (docs/i18n.md, "CI"). KHOJ_LOCALE picks one language (CI runs one job per language); unset, all eight.
const { defineConfig } = require("@playwright/test");

module.exports = defineConfig({
  testDir: ".",
  testMatch: /.*\.spec\.js/,
  workers: 1, // one mock server holds the device state
  retries: 0,
  timeout: 120_000,
  reporter: [["list"]],
  use: { baseURL: "http://127.0.0.1:8730", locale: "en-IN", timezoneId: "Asia/Kolkata", browserName: "chromium" },
  projects: [
    { name: "1024x600", use: { viewport: { width: 1024, height: 600 } } },
    { name: "390x844", use: { viewport: { width: 390, height: 844 }, isMobile: false } },
  ],
  webServer: [
    {
      // policyd mock and the setup, guardian and time-over screens
      command: "node ../../web/tests-setup/mock-server.js",
      url: "http://127.0.0.1:8730/__mock/state",
      reuseExistingServer: false,
      stdout: "pipe",
    },
    {
      // the real khoj-web, for the home and Books screens (khoj-web.sh)
      command: "./khoj-web.sh",
      url: "http://127.0.0.1:8750/shared/i18n/en.json",
      reuseExistingServer: false,
      stdout: "pipe",
    },
  ],
});
