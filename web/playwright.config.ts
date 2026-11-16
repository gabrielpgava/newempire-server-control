import { join } from 'node:path'
import { defineConfig, devices } from '@playwright/test'

const appDirectory = process.env.NEC_E2E_APP_DIR
const dataDirectory = process.env.NEC_E2E_DATA_DIR
const baseURL = process.env.NEC_E2E_BASE_URL
const evidenceDirectory = process.env.NEC_E2E_EVIDENCE_DIR

if (!appDirectory || !dataDirectory || !baseURL || !evidenceDirectory) {
  throw new Error('Run npm run test:e2e to create the isolated app and data directories.')
}

const address = new URL(baseURL)

export default defineConfig({
  testDir: '.',
  testMatch: ['e2e/**/*.pw.ts', 'tests/e2e/**/*.spec.ts'],
  testIgnore: ['**/.stryker-tmp/**'],
  outputDir: join(appDirectory, 'web', '.playwright', 'test-results'),
  workers: 1,
  timeout: 60_000,
  expect: { timeout: 10_000 },
  reporter: [
    ['list'],
    ['json', { outputFile: join(evidenceDirectory, 'playwright-results.json') }],
  ],
  projects: [{ name: 'chromium', use: { ...devices['Desktop Chrome'] } }],
  use: {
    baseURL,
    screenshot: 'only-on-failure',
    trace: 'retain-on-failure',
  },
  webServer: {
    command: './bin/new-empire-control serve',
    cwd: appDirectory,
    url: `${baseURL}/healthz`,
    reuseExistingServer: false,
    timeout: 30_000,
    gracefulShutdown: { signal: 'SIGTERM', timeout: 1_000 },
    env: {
      PATH: process.env.PATH ?? '',
      HOME: process.env.HOME ?? '',
      TMPDIR: process.env.TMPDIR ?? '',
      LANG: process.env.LANG ?? 'C',
      NEC_DATA_DIR: dataDirectory,
      NEC_LISTEN: `${address.hostname}:${address.port}`,
      NEC_PUBLIC_URL: baseURL,
    },
  },
})
