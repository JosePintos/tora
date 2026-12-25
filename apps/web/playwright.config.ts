import { randomBytes } from 'node:crypto'
import { defineConfig, devices } from '@playwright/test'

// Browser -> site server (e2e/site.ts) -> API -> Postgres. Run it with
// `pnpm e2e`, which first builds the app and prepares the database.
const SITE_PORT = '4300'
const API_PORT = '4301'
const SITE_URL = `http://127.0.0.1:${SITE_PORT}`
const API_URL = `http://127.0.0.1:${API_PORT}`
// Keep it the same as databaseURL in apps/api/cmd/browserdb/main.go.
const DATABASE_URL = 'postgres://postgres:postgres@localhost:5433/tora_browser?sslmode=disable'

// New for each run. Playwright's workers load this file again and get other
// values, so the test must never use them. Only the main process starts servers.
const randomSecret = () => randomBytes(32).toString('hex')
const ORIGIN_SECRET = randomSecret()

export default defineConfig({
  testDir: 'e2e',
  // Vitest looks for *.test.ts and *.spec.ts, so neither runs the other's files.
  testMatch: '**/*.e2e.ts',
  outputDir: 'test-results',
  reporter: 'list',
  forbidOnly: !!process.env.CI,
  workers: 1,
  // A test that passes on the second try hides a problem.
  retries: 0,
  timeout: 60_000,
  use: {
    baseURL: SITE_URL,
    trace: 'retain-on-failure',
    screenshot: 'only-on-failure',
  },
  projects: [{ name: 'chromium', use: { ...devices['Desktop Chrome'] } }],
  // Relative commands, because the path of the repository can have a space.
  webServer: [
    {
      name: 'API',
      command: process.platform === 'win32' ? '.\\browser-api.exe' : './browser-api',
      // The server loads .env from the folder it starts in. This one has none.
      cwd: '../api/tmp',
      url: `${API_URL}/health`,
      env: {
        APP_ENV: 'production',
        PORT: API_PORT,
        DATABASE_URL,
        JWT_SECRET: randomSecret(),
        ORIGIN_SECRET,
        // Closed in production. The test opens it only to create its user.
        REGISTRATION_ENABLED: 'true',
      },
      // Hidden by default, and the API writes its errors there.
      stdout: 'pipe',
      // A used port must fail, not test an old build.
      reuseExistingServer: false,
    },
    {
      name: 'Site',
      command: 'node e2e/site.ts',
      url: `${SITE_URL}/`,
      env: { SITE_PORT, API_URL, ORIGIN_SECRET },
      stdout: 'pipe',
      reuseExistingServer: false,
    },
  ],
})
