import type { Page } from '@playwright/test'

// collectProblems lists everything that goes wrong in the browser, even when
// the page looks right. Call it before the first page opens. The list grows
// while the test runs.
//
// Add no exceptions: nothing in this flow should fail, so fix the cause.
export function collectProblems(page: Page): string[] {
  const problems: string[] = []

  // Chromium also reports blocks by the Content Security Policy here.
  page.on('console', (message) => {
    if (message.type() !== 'error') return
    problems.push(`Console error at ${message.location().url || page.url()}: ${message.text()}`)
  })
  page.on('pageerror', (error) => {
    problems.push(`Uncaught error at ${page.url()}: ${error.stack ?? error.message}`)
  })
  page.on('requestfailed', (request) => {
    problems.push(`Failed request: ${request.method()} ${request.url()}: ${request.failure()?.errorText}`)
  })
  page.on('response', (response) => {
    if (response.status() < 400) return
    problems.push(`Status ${response.status()}: ${response.request().method()} ${response.url()}`)
  })
  return problems
}
