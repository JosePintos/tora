import type { KeyboardEvent } from 'react'

// ignoreHeldEnter stops a held Enter from pressing a button again and again. It
// matters where focus moves to another button, which the same press would hit.
// Text areas keep it, because there it adds lines.
export function ignoreHeldEnter(event: KeyboardEvent) {
  if (event.repeat && event.key === 'Enter' && (event.target as Element).closest('button')) event.preventDefault()
}
