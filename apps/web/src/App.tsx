import { useCallback, useState } from 'react'
import { clearToken, loadToken, saveToken } from './api/token'
import type { Deck } from './api/types'
import { AuthScreen } from './screens/AuthScreen'
import { DeckScreen } from './screens/DeckScreen'
import { DecksScreen } from './screens/DecksScreen'
import { StudyScreen } from './screens/StudyScreen'
import { StudyStatsBar } from './StudyStatsBar'

// Which screen is showing. Plain state instead of a router: a few screens
// don't need URLs yet, and it avoids a dependency.
type View = { name: 'decks' } | { name: 'deck'; deck: Pick<Deck, 'id' | 'name'> } | { name: 'study' }

function App() {
  const [token, setToken] = useState<string | null>(loadToken)
  const [view, setView] = useState<View>({ name: 'decks' })
  const [notice, setNotice] = useState<string | undefined>()
  // Bumping this fetches the counts in the header again.
  const [statsVersion, setStatsVersion] = useState(0)

  const refreshStats = useCallback(() => setStatsVersion((n) => n + 1), [])

  // Cards become due as time passes, so each screen opens with fresh counts.
  function goTo(next: View) {
    setView(next)
    refreshStats()
  }

  const signIn = useCallback((newToken: string) => {
    saveToken(newToken)
    setToken(newToken)
    setNotice(undefined)
    setView({ name: 'decks' })
  }, [])

  const signOut = useCallback(() => {
    clearToken()
    setToken(null)
  }, [])

  // Any request answered with UNAUTHENTICATED (expired or invalid token) lands
  // here. Stable identity, because screens list it as an effect dependency.
  const handleUnauthenticated = useCallback(() => {
    clearToken()
    setToken(null)
    setNotice('Your session has expired. Please sign in again.')
  }, [])

  if (!token) {
    return <AuthScreen onSignedIn={signIn} notice={notice} />
  }

  return (
    <>
      <header>
        <strong>Tora</strong>{' '}
        <button type="button" onClick={signOut}>
          Sign out
        </button>
        <StudyStatsBar version={statsVersion} onUnauthenticated={handleUnauthenticated} />
      </header>
      {view.name === 'decks' && (
        <DecksScreen
          onOpenDeck={(deck) => goTo({ name: 'deck', deck: { id: deck.id, name: deck.name } })}
          onStudy={() => goTo({ name: 'study' })}
          onUnauthenticated={handleUnauthenticated}
        />
      )}
      {view.name === 'study' && (
        <StudyScreen
          onBack={() => goTo({ name: 'decks' })}
          onCountsChanged={refreshStats}
          onUnauthenticated={handleUnauthenticated}
        />
      )}
      {view.name === 'deck' && (
        <DeckScreen
          deck={view.deck}
          onBack={() => goTo({ name: 'decks' })}
          onCountsChanged={refreshStats}
          onUnauthenticated={handleUnauthenticated}
        />
      )}
    </>
  )
}

export default App
