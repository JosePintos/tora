import { Link, type LinkProps } from 'react-router'
import styles from './Button.module.css'

type Props = Omit<LinkProps, 'className'> & {
  // `primary` is for the one main action on the page.
  variant?: 'primary' | 'plain'
}

// ButtonLink looks like Button and changes page. A real link, so it opens in a
// new tab and a screen reader calls it a link.
export function ButtonLink({ variant = 'plain', ...rest }: Props) {
  return <Link className={`${styles.button} ${styles[variant]}`} {...rest} />
}
