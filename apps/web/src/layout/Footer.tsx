import { NavLink } from 'react-router'
import styles from './Footer.module.css'

// Footer is on every page of a signed in user.
export function Footer() {
  return (
    <footer className={styles.footer}>
      <NavLink to="/about">About</NavLink>
    </footer>
  )
}
