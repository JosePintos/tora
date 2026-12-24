import { describe, expect, it } from 'vitest'
import webTf from '../../../infrastructure/production/web.tf?raw'

// The CloudFront Function lives inside web.tf. It is tested here because it
// decides which addresses reach this app in production, and must agree with the
// routes. It runs as plain JavaScript, not in CloudFront's own runtime.
const code = /"page_address"[\s\S]*?<<-JS\r?\n([\s\S]*?)\r?\n\s*JS\b/.exec(webTf)?.[1]

function servedFor(uri: string): string {
  if (!code) throw new Error('page_address was not found in web.tf')
  const handler = new Function(`${code}; return handler`)() as (event: {
    request: { uri: string }
  }) => { uri: string }
  return handler({ request: { uri } }).uri
}

// covers: AC-2
describe('page addresses in production', () => {
  it.each(['/', '/decks', '/decks/', '/decks/2f0c1a', '/decks/abc.', '/decks/a.b', '/study', '/nowhere', '/a.b/c'])(
    '%s gets the app',
    (uri) => {
      expect(servedFor(uri)).toBe('/index.html')
    },
  )

  // A missing one must fail, not return the app's HTML.
  it.each(['/index.html', '/favicon.svg', '/assets/index-Cxhg0RfS.js', '/assets/missing.js', '/a.b'])(
    '%s stays a request for that file',
    (uri) => {
      expect(servedFor(uri)).toBe(uri)
    },
  )

  it('is attached to the default behaviour only, so /query never reaches it', () => {
    const uses = [...webTf.matchAll(/function_arn\s*=\s*aws_cloudfront_function\.page_address\.arn/g)]
    const start = webTf.indexOf('default_cache_behavior {')
    const end = webTf.indexOf('ordered_cache_behavior {')

    expect(start).toBeGreaterThan(-1)
    expect(end).toBeGreaterThan(start)
    expect(uses).toHaveLength(1)
    expect(uses[0].index).toBeGreaterThan(start)
    expect(uses[0].index).toBeLessThan(end)
  })
})
