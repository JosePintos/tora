import { useEffect, useState } from 'react'

// Long enough for focus to move and a dialog to close.
const ANNOUNCE_AFTER_MS = 500

// useAnnounced gives a live region its message a moment late, and null until
// then. Text that changes just as focus moves can be skipped, and a change made
// while a dialog closes isn't reported to screen readers at all, because the page
// behind it was still inert. Pass a new object for each message, so the same text
// twice is read twice.
export function useAnnounced<T extends object>(message: T | null): T | null {
  const [announced, setAnnounced] = useState<T | null>(null)

  useEffect(() => {
    const timer = setTimeout(() => setAnnounced(message), ANNOUNCE_AFTER_MS)
    return () => clearTimeout(timer)
  }, [message])

  return message === announced ? message : null
}
