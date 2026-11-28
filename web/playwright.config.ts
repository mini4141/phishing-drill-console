import { defineConfig } from '@playwright/test';

const baseURL = process.env.E2E_BASE_URL ?? 'http://localhost:5173';
const cloud = Boolean(process.env.E2E_CLOUD);

export default defineConfig({
  testDir: './tests',
  outputDir: 'test-results/artifacts',
  timeout: 90_000,
  workers: 1,
  fullyParallel: false,
  expect: { timeout: 10_000, toHaveScreenshot: { maxDiffPixelRatio: 0.03 } },
  reporter: [
    ['list'],
    ['html', { open: 'never', outputFolder: process.env.PW_REPORT_DIR ?? 'playwright-report' }],
    ['junit', { outputFile: process.env.PW_JUNIT ?? 'test-results/junit.xml' }]
  ],
  use: { baseURL, locale: 'en-US', timezoneId: 'UTC', viewport: { width: 1280, height: 900 }, trace: 'retain-on-failure' },
  // Static server for the built Storybook (used by the storybook project).
  webServer: cloud ? undefined : { command: 'node tests/serve-static.mjs storybook-static 6006', port: 6006, reuseExistingServer: true },
  projects: [
    { name: 'e2e', testDir: './tests/e2e', testMatch: cloud ? /flow\.spec\.ts/ : /.*\.spec\.ts/ },
    // Visual snapshots are platform specific, so CI runs only the e2e and storybook projects.
    { name: 'visual', testDir: './tests/visual', testMatch: /visual\.spec\.ts/ },
    { name: 'storybook', testDir: './tests/visual', testMatch: /stories\.spec\.ts/, use: { baseURL: 'http://localhost:6006' } }
  ]
});
