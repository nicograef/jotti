import { defineConfig, devices } from '@playwright/test'

// Läuft gegen eine frisch eingerichtete jotti.exe: in der CI auf demselben Rechner,
// bei `make windows-vm-test` gegen die VM. Ohne Test-API und nur einmal je Installation.
const isCI = !!process.env.CI

export default defineConfig({
  testDir: './einzeldatei',
  // Die Prüfung des Exports baut das Backend, und der Windows-Runner ist langsam.
  timeout: 600_000,
  expect: { timeout: 30_000 },
  workers: 1,
  forbidOnly: isCI,
  retries: 0,
  reporter: isCI ? [['github'], ['list']] : 'list',
  use: {
    baseURL: process.env.E2E_BASE_URL ?? 'https://127.0.0.1',
    ignoreHTTPSErrors: true,
    ...devices['Desktop Chrome'],
    locale: 'de-DE',
    actionTimeout: 30_000,
    // Ein Trace enthielte den Anmelde-Code und die Passwörter.
    trace: 'off',
    screenshot: 'only-on-failure',
  },
})
