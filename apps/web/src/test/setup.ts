import '@testing-library/jest-dom/vitest'
import { cleanup } from '@testing-library/react'
import { afterEach, vi } from 'vitest'
import { endSession } from '../api/session'

// jsdom has no scrolling, and React Router scrolls on each page change.
window.scrollTo = () => {}

// Without Vitest globals, Testing Library can't register its own cleanup.
afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
  // The session also lives in memory, which clearing the storage doesn't reach.
  endSession('signed-out')
  localStorage.clear()
  sessionStorage.clear()
})
