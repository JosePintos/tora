import '@testing-library/jest-dom/vitest'
import { cleanup } from '@testing-library/react'
import { afterEach, vi } from 'vitest'
import { endSession } from '../api/session'

// jsdom has no scrolling. React Router scrolls on each page change, and the
// study page on each card.
window.scrollTo = () => {}
Element.prototype.scrollIntoView = () => {}

// jsdom has no showModal and close. This stand in opens the dialog, focuses its
// first button and returns focus, but doesn't make the page behind it inert or
// handle Escape. The browser test checks those.
const focusedBefore = new WeakMap<HTMLDialogElement, Element | null>()
HTMLDialogElement.prototype.showModal = function () {
  focusedBefore.set(this, document.activeElement)
  this.setAttribute('open', '')
  this.querySelector('button')?.focus()
}
HTMLDialogElement.prototype.close = function () {
  if (!this.hasAttribute('open')) return
  this.removeAttribute('open')
  const before = focusedBefore.get(this)
  if (before instanceof HTMLElement && before.isConnected) before.focus()
  // Browsers send the event a little later too.
  setTimeout(() => this.dispatchEvent(new Event('close')))
}

// Without Vitest globals, Testing Library can't register its own cleanup.
afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
  // The session also lives in memory, which clearing the storage doesn't reach.
  endSession('signed-out')
  localStorage.clear()
  sessionStorage.clear()
})
