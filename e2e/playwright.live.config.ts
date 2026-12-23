import { defineConfig, devices } from '@playwright/test'

// Lauf gegen fiskaly TEST, siehe scripts/test-tse-live.sh. Traces, Bilder und
// Videos enthielten API-Key, PUK und PIN, deshalb zeichnet er nichts auf.
export default defineConfig({
  testDir: './live',
  timeout: 10 * 60_000,
  expect: { timeout: 15_000 },
  fullyParallel: false,
  workers: 1,
  forbidOnly: !!process.env.CI,
  retries: 0,
  reporter: 'line',
  use: {
    ...devices['Pixel 7'],
    baseURL: process.env.E2E_BASE_URL ?? 'http://localhost:8094',
    trace: 'off',
    screenshot: 'off',
    video: 'off',
  },
})
