import type { ComponentProps } from 'react'
import styles from './Button.module.css'

type Props = Omit<ComponentProps<'button'>, 'className'> & {
  // `primary` is for the one main action on the page.
  variant?: 'primary' | 'plain'
  // The key that does the same, as aria-keyshortcuts names it. Shown only where
  // there is likely a keyboard. The page must handle the key itself.
  keyHint?: string
  // What people see instead, when the name for assistive tools isn't what is
  // printed on the keyboard.
  keyHintText?: string
}

export function Button({ variant = 'plain', keyHint, keyHintText = keyHint, children, ...rest }: Props) {
  return (
    <button type="button" className={`${styles.button} ${styles[variant]}`} aria-keyshortcuts={keyHint} {...rest}>
      {children}
      {keyHint && (
        <kbd className={styles.hint} aria-hidden="true">
          {keyHintText}
        </kbd>
      )}
    </button>
  )
}
