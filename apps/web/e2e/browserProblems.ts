import type { Page, Request } from '@playwright/test'

export type Problems = {
  found: string[]
  // Waits for the replies of the API, which are read apart from the test. Call
  // it before the last look at the list.
  settle: () => Promise<unknown>
}

// collectProblems lists everything that goes wrong in the browser, even when
// the page looks right. Call it before the first page opens. The list grows
// while the test runs.
//
// Add no exceptions: nothing in this flow should fail, so fix the cause.
export function collectProblems(page: Page): Problems {
  const problems: string[] = []
  const replies: Promise<void>[] = []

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
  // GraphQL reports most errors with status 200.
  page.on('request', (request) => {
    if (new URL(request.url()).pathname !== '/query') return
    replies.push(
      graphqlErrors(request).then(
        (errors) => void problems.push(...errors),
        (error) => void problems.push(`Unreadable reply to ${operation(request)}: ${error}`),
      ),
    )
  })
  return { found: problems, settle: () => Promise.all(replies) }
}

async function graphqlErrors(request: Request): Promise<string[]> {
  const response = await request.response()
  // Both are listed above.
  if (response === null || response.status() >= 400) return []

  const { errors = [] } = (await response.json()) as { errors?: { message: string }[] }
  return errors.map(({ message }) => `GraphQL error: ${operation(request)}: ${message}`)
}

// Such as "query StudyStats". The address is the same for all of them.
function operation(request: Request): string {
  return /(query|mutation) \w+/.exec(request.postData() ?? '')?.[0] ?? 'an unnamed operation'
}
