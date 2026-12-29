import { useEffect, type ReactNode, type Ref } from 'react'
import { MAIN_ID } from './mainId'
import styles from './Page.module.css'

type Props = {
  // The h1, and the start of the browser title.
  title: string
  // The h1 when it needs more than plain text, such as Japanese marked as such.
  heading?: ReactNode
  headingRef?: Ref<HTMLHeadingElement>
  // The id of text to read out with the h1 when it gets focus.
  headingDescribedBy?: string
  // For a page that needs the space: a small h1, and a main whose children can
  // grow to fill the height that is left.
  compact?: boolean
  children: ReactNode
}

// Page is the frame of every page. Render it while loading too: when you change
// page, focus moves to its h1.
export function Page({ title, heading, headingRef, headingDescribedBy, compact = false, children }: Props) {
  // Not React's <title>: index.html already has one, and browsers read the first.
  useEffect(() => {
    document.title = `${title} · Tora`
  }, [title])

  return (
    <main id={MAIN_ID} className={compact ? styles.compact : undefined} tabIndex={-1}>
      <h1 className={styles.title} ref={headingRef} tabIndex={-1} aria-describedby={headingDescribedBy}>
        {heading ?? title}
      </h1>
      {children}
    </main>
  )
}
