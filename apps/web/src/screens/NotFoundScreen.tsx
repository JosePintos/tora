import { Link } from 'react-router'
import { Page } from '../layout/Page'

export const NOT_FOUND_TITLE = 'Page not found'

export function NotFoundScreen() {
  return (
    <Page title={NOT_FOUND_TITLE}>
      <NotFoundMessage />
    </Page>
  )
}

// Also used by the deck page. It never says whether a deck belongs to someone else.
export function NotFoundMessage() {
  return (
    <>
      <p>There is nothing at this address. It may be mistyped, or the page may be gone.</p>
      <p>
        <Link to="/decks">Go to your decks</Link>
      </p>
    </>
  )
}
