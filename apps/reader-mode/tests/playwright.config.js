import { defineConfig } from '@playwright/test';

export default defineConfig({
  testDir: './specs',
  timeout: 90_000,
  expect: { timeout: 15_000 },
  workers: 1,                       // read-aloud timing tests share one audio clock; keep them one at a time
  retries: 0,
  reporter: [['list'], ['html', { outputFolder: 'report', open: 'never' }]],
  globalSetup: './global-setup.js',
  use: {
    baseURL: 'http://127.0.0.1:8730',
    viewport: { width: 1280, height: 800 },
    locale: 'en-IN',
    launchOptions: { args: ['--autoplay-policy=no-user-gesture-required'] },
    trace: 'retain-on-failure',
  },
  webServer: { command: 'node server.mjs', url: 'http://127.0.0.1:8730/test-control', reuseExistingServer: false, timeout: 20_000 },
});
