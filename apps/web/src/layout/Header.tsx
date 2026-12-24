import type { MouseEvent } from 'react'
import { Link, NavLink, useMatch, useNavigate } from 'react-router'
import { endSession } from '../api/session'
import { StudyStatsBar } from '../StudyStatsBar'
import styles from './Header.module.css'
import { MAIN_ID } from './mainId'

export function Header() {
  const navigate = useNavigate()
  // The study page has its own progress line.
  const studying = useMatch('/study') !== null

  function signOut() {
    endSession('signed-out')
    // Whoever signs in next starts from the deck list, not from this page.
    navigate('/')
  }

  // Following the link would leave #main in the address, so only move focus.
  function skipToContent(event: MouseEvent<HTMLAnchorElement>) {
    event.preventDefault()
    document.getElementById(MAIN_ID)?.focus()
  }

  return (
    <header className={styles.header}>
      <a className={styles.skip} href={`#${MAIN_ID}`} onClick={skipToContent}>
        Skip to content
      </a>
      {/* Not `/`: its redirect would add a second /decks to the history. */}
      <Link to="/decks">Tora</Link>
      <nav className={styles.nav} aria-label="Main">
        {/* `end`, or Decks would be marked as current on every deck's page too. */}
        <NavLink to="/decks" end>
          Decks
        </NavLink>
        <NavLink to="/study">Study</NavLink>
      </nav>
      <button type="button" onClick={signOut}>
        Sign out
      </button>
      {!studying && (
        <div className={styles.stats}>
          <StudyStatsBar />
        </div>
      )}
    </header>
  )
}
