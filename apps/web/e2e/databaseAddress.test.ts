import { expect, it } from 'vitest'
import browserdb from '../../api/cmd/browserdb/main.go?raw'
import playwrightConfig from '../playwright.config.ts'

// The address is written twice. If the two differ, the browser test writes to
// another database than the one that was just emptied. main_test.go checks the
// same, but it doesn't run when only playwright.config.ts changes, and this
// doesn't run when only main.go changes.
//
// covers: AC-9
it('the API of the browser test uses the database that browserdb empties', () => {
  const emptied = /^\s*databaseURL = "([^"]+)"/m.exec(browserdb)?.[1]
  expect(emptied).toBeDefined()

  const api = [playwrightConfig.webServer ?? []].flat().find((server) => server.name === 'API')
  expect(api?.env?.DATABASE_URL).toBe(emptied)
})
