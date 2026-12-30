/* eslint-disable react-refresh/only-export-components --
 * The route table and its root belong together. The price: in development,
 * editing this file reloads the whole page. */
import { QueryClientProvider } from '@tanstack/react-query'
import { useEffect, useEffectEvent, useRef, useState } from 'react'
import { Outlet, ScrollRestoration, useLocation, type RouteObject } from 'react-router'
import { createQueryClient } from './api/queryClient'
import { useSession } from './api/session'
import { useRefreshStudyStats } from './api/study'
import { Footer } from './layout/Footer'
import { Header } from './layout/Header'
import { Page } from './layout/Page'
import { useReadyCountShown } from './layout/readyCountShown'
import { AboutScreen } from './screens/AboutScreen'
import { AuthScreen } from './screens/AuthScreen'
import { DeckScreen } from './screens/DeckScreen'
import { DecksScreen } from './screens/DecksScreen'
import { KanjiListScreen } from './screens/KanjiListScreen'
import { KanjiScreen } from './screens/KanjiScreen'
import { NotFoundScreen } from './screens/NotFoundScreen'
import { StoriesScreen } from './screens/StoriesScreen'
import { StudyScreen } from './screens/StudyScreen'
import { TodayScreen } from './screens/TodayScreen'
import { loadCardFont } from './styles/cardFont'

// No loaders or actions: TanStack Query fetches the data, and two systems would
// mean two sets of rules. Addresses must not start with /query, which goes to
// the API, and must not have a dot in their last part, which CloudFront reads as
// a file.
export const routes: RouteObject[] = [
  {
    path: '/',
    element: <Root />,
    errorElement: <ErrorScreen />,
    children: [
      { index: true, element: <TodayScreen /> },
      { path: 'decks', element: <DecksScreen /> },
      { path: 'decks/:deckId', element: <DeckScreen /> },
      { path: 'cards/:cardId/stories', element: <StoriesScreen /> },
      { path: 'kanji', element: <KanjiListScreen /> },
      { path: 'kanji/:kanji', element: <KanjiScreen /> },
      { path: 'study', element: <StudyScreen /> },
      { path: 'about', element: <AboutScreen /> },
      { path: '*', element: <NotFoundScreen /> },
    ],
  },
]

// Without a session, the sign in form replaces the page and the address stays,
// so signing in shows that page.
function Root() {
  const { token, endReason } = useSession()
  const { pathname } = useLocation()

  // A link leaves focus on itself, or nowhere once it's gone. Moving it to the
  // heading tells screen readers which page this is.
  useOnPageChange(token ? pathname : 'sign-in', () => {
    document.querySelector('h1')?.focus({ preventScroll: true })
  })

  return (
    <>
      {token ? (
        // The key gives each session its own cache.
        <SignedIn key={token} />
      ) : (
        <AuthScreen
          notice={endReason === 'expired' ? 'Your session has expired. Please sign in again.' : undefined}
        />
      )}
      <ScrollRestoration />
    </>
  )
}

function SignedIn() {
  const [queryClient] = useState(createQueryClient)
  const showReadyCount = useReadyCountShown()

  useEffect(loadCardFont, [])

  return (
    <QueryClientProvider client={queryClient}>
      {/* Only between pages that have the number in the header. Any other change
          shows the counts in another component, which fetches them by itself.
          Refreshing too would ask twice. */}
      {showReadyCount && <RefreshCountsOnPageChange />}
      <Header />
      <Outlet />
      <Footer />
    </QueryClientProvider>
  )
}

// Cards become due as time passes, so each page opens with fresh counts.
function RefreshCountsOnPageChange() {
  const { pathname } = useLocation()
  const refreshStats = useRefreshStudyStats()
  useOnPageChange(pathname, refreshStats)
  return null
}

// useOnPageChange skips the first page. It compares with the previous page
// instead of using a "first render" flag, because StrictMode runs effects twice
// in development.
function useOnPageChange(page: string, onChange: () => void) {
  const previous = useRef<string | null>(null)
  const changed = useEffectEvent(onChange)

  useEffect(() => {
    const last = previous.current
    previous.current = page
    if (last !== null && last !== page) changed()
  }, [page])
}

// Shown when rendering fails, which would otherwise leave a blank page.
function ErrorScreen() {
  return (
    <Page title="Something went wrong">
      <p>Tora ran into a problem and can't show this page.</p>
      <button type="button" onClick={() => window.location.reload()}>
        Reload
      </button>
    </Page>
  )
}
