import { defineConfig, devices } from '@playwright/test'

// Nur der Stack aus docker-compose.e2e.yml schaltet die Test-API frei.
// scripts/e2e-stack.sh setzt E2E_BASE_URL selbst.
const baseURL = process.env.E2E_BASE_URL ?? 'http://localhost:8080'

// Auch lokal ohne Wiederholung, damit Flakiness sichtbar bleibt.
const isCI = !!process.env.CI

export default defineConfig({
  testDir: './tests',
  timeout: 60_000,
  expect: { timeout: 15_000 },
  // POST /api/test/reset-and-seed setzt globalen DB-Zustand zurück; Spec-Dateien
  // dürfen sich deshalb nicht überlappen.
  fullyParallel: false,
  workers: 1,
  forbidOnly: isCI,
  retries: 0,
  reporter: isCI
    ? [['github'], ['html', { open: 'never' }]]
    : [['list'], ['html', { open: 'never' }]],
  use: {
    baseURL,
    trace: 'retain-on-failure',
    screenshot: 'only-on-failure',
    video: 'off',
  },
  projects: [
    {
      name: 'desktop-admin',
      use: { ...devices['Desktop Chrome'] },
      testMatch: /admin-.*\.spec\.ts$/,
    },
    {
      name: 'mobile-service',
      use: { ...devices['Pixel 7'] },
      testIgnore: /admin-.*\.spec\.ts$/,
    },
  ],
})
