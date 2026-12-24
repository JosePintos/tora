import '@testing-library/jest-dom/vitest'
import { cleanup } from '@testing-library/react'
import { afterEach, vi } from 'vitest'
import { endSession } from '../api/session'

// jsdom has no scrolling. React Router scrolls on each page change, and the
// study page on each card.
window.scrollTo = () => {}
Element.prototype.scrollIntoView = () => {}

// Without Vitest globals, Testing Library can't register its own cleanup.
afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
  // The session also lives in memory, which clearing the storage doesn't reach.
  endSession('signed-out')
  localStorage.clear()
  sessionStorage.clear()
})
