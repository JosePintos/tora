import { expect, test } from '@playwright/test'
import { collectProblems } from './browserProblems.ts'

// The study test passes when the list of problems is empty. That proves nothing
// if the list can't fill, so this causes one problem of each kind.
//
// In a real browser, because what matters is what Chromium reports: a block by
// the security policy, for example, arrives as a console error.

// covers: AC-6
test('the problem list catches everything that goes wrong in the browser', async ({ page }) => {
  const { found: problems, settle } = collectProblems(page)
  await page.goto('/study')
  await expect(page.getByRole('heading', { name: 'Sign in' })).toBeVisible()
  await settle()
  expect(problems, 'a healthy page').toEqual([])

  const causes: { name: string; cause: () => void; listed: RegExp }[] = [
    {
      name: 'a console error',
      cause: () => console.error('something broke'),
      listed: /^Console error at .*: something broke/,
    },
    {
      name: 'an uncaught error',
      cause: () => void setTimeout(() => { throw new Error('nobody caught this') }),
      listed: /^Uncaught error at .*nobody caught this/,
    },
    {
      name: 'a missing file',
      cause: () => void fetch('/missing.js'),
      listed: /^Status 403: GET .*\/missing\.js$/,
    },
    {
      name: 'an error of the API, with status 200',
      // Needs a user, and nobody is signed in.
      cause: () =>
        void fetch('/query', {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({ query: 'query StudyStats { studyStats { dueNow } }' }),
        }),
      listed: /^GraphQL error: query StudyStats: ./,
    },
    {
      name: 'a reply of the API that is not JSON',
      cause: () => void fetch('/query?html'),
      listed: /^Unreadable reply to an unnamed operation: ./,
    },
    {
      name: 'a failed request',
      // Cancelled by the page, so it never gets a reply.
      cause: () => {
        const controller = new AbortController()
        fetch('/favicon.svg', { signal: controller.signal, cache: 'no-store' }).catch(() => {})
        controller.abort()
      },
      listed: /^Failed request: GET .*\/favicon\.svg/,
    },
    {
      name: 'a style blocked by the security policy',
      cause: () => {
        const style = document.createElement('style')
        style.textContent = 'body { color: red }'
        document.head.append(style)
      },
      listed: /^Console error at .*Content Security Policy/,
    },
  ]

  // The real API always answers with JSON.
  await page.route('/query?html', (route) => route.fulfill({ contentType: 'text/html', body: '<h1>Sorry</h1>' }))

  for (const { name, cause, listed } of causes) {
    await test.step(name, async () => {
      // Only what this cause adds counts.
      problems.length = 0
      await page.evaluate(cause)
      await expect.poll(() => problems, name).toContainEqual(expect.stringMatching(listed))
    })
  }
})
