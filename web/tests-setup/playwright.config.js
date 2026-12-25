// @ts-check
const { defineConfig } = require("@playwright/test");

module.exports = defineConfig({
  testDir: "./tests",
  // One mock server holds the device state, so tests run one at a time.
  workers: 1,
  fullyParallel: false,
  retries: 0,
  timeout: 60_000,
  expect: { timeout: 8_000 },
  reporter: [["list"], ["html", { open: "never", outputFolder: "playwright-report" }]],
  use: {
    baseURL: "http://127.0.0.1:8730",
    trace: "retain-on-failure",
    screenshot: "only-on-failure",
    locale: "en-IN",
    timezoneId: "Asia/Kolkata",
  },
  projects: [
    { name: "desktop-1366x768", use: { browserName: "chromium", viewport: { width: 1366, height: 768 } } },
    { name: "netbook-1024x600", use: { browserName: "chromium", viewport: { width: 1024, height: 600 } } },
  ],
  webServer: {
    command: "node mock-server.js",
    url: "http://127.0.0.1:8730/__mock/state",
    reuseExistingServer: false,
    stdout: "pipe",
  },
});
