import { describe, expect, it } from 'vitest'
import webTf from '../../../infrastructure/production/web.tf?raw'
import { readSiteRules } from '../e2e/webTf.ts'

// The CloudFront Function lives inside web.tf. It is tested here because it
// decides which addresses reach this app in production, and must agree with the
// routes. That it is attached is tested in e2e/webTf.test.ts.
const { pageAddress } = readSiteRules(webTf)

function servedFor(uri: string): string {
  return pageAddress({ request: { uri, headers: {} }, viewer: { ip: '192.0.2.1' } }).uri
}

// covers: AC-2
describe('page addresses in production', () => {
  it.each(['/', '/decks', '/decks/', '/decks/2f0c1a', '/decks/abc.', '/decks/a.b', '/cards/2f0c1a/stories', '/kanji', '/kanji/%E9%96%93', '/study', '/about', '/nowhere', '/a.b/c'])(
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
})
