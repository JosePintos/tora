import type { MouseEvent } from 'react'
import { Link, NavLink, useNavigate } from 'react-router'
import { endSession } from '../api/session'
import { Button } from '../components/Button'
import styles from './Header.module.css'
import { MAIN_ID } from './mainId'
import { ReadyCount } from './ReadyCount'
import { useReadyCountShown } from './readyCountShown'

export function Header() {
  const navigate = useNavigate()
  const showReadyCount = useReadyCountShown()

  function signOut() {
    endSession('signed-out')
    // Whoever signs in next starts from Today, not from this page.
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
      <Link to="/">Tora</Link>
      <nav className={styles.nav} aria-label="Main">
        {/* `end`, or Today would be marked as current on every page, Decks on every
            deck's page, and Kanji on the page of each kanji. */}
        <NavLink to="/" end>
          Today
        </NavLink>
        <NavLink to="/decks" end>
          Decks
        </NavLink>
        <NavLink to="/kanji" end>
          Kanji
        </NavLink>
        <NavLink to="/study">
          Study
          {showReadyCount && <ReadyCount />}
        </NavLink>
      </nav>
      <Button onClick={signOut}>Sign out</Button>
    </header>
  )
}
