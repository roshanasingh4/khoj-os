// @ts-check
const { defineConfig } = require("@playwright/test");

module.exports = defineConfig({
  testDir: "./tests",
  // One mock server holds the read-aloud switch, so tests run one at a time.
  workers: 1,
  fullyParallel: false,
  retries: 0,
  timeout: 180_000,
  expect: { timeout: 10_000 },
  reporter: [["list"], ["html", { open: "never", outputFolder: "playwright-report" }]],
  use: {
    baseURL: "http://127.0.0.1:8730",
    trace: "retain-on-failure",
    screenshot: "only-on-failure",
    locale: "en-IN",
    timezoneId: "Asia/Kolkata",
    colorScheme: "light",
  },
  projects: [
    { name: "desktop-1366x768", use: { browserName: "chromium", viewport: { width: 1366, height: 768 } } },
    { name: "netbook-1024x600", use: { browserName: "chromium", viewport: { width: 1024, height: 600 } } },
  ],
  webServer: {
    command: "node server.js",
    url: "http://127.0.0.1:8730/__mock/tts",
    reuseExistingServer: false,
    stdout: "pipe",
  },
});
