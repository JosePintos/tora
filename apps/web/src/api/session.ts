import { useSyncExternalStore } from 'react'

// Who is signed in, and why the last session ended. This is the only module
// that reads or writes the stored token.
//
// The token lives in localStorage so a reload keeps you signed in. Trade-off
// accepted for the MVP: any script running on the page (an XSS bug) could read
// it. An httpOnly cookie would hide it from scripts but needs CSRF protection
// and API changes.

const KEY = 'tora.token'

export type EndReason = 'signed-out' | 'expired'

export type Session = {
  token: string | null
  // Set only when this tab ended the session, because then the reason is known.
  endReason: EndReason | null
}

let session: Session = { token: readStoredToken(), endReason: null }
const listeners = new Set<() => void>()

export function getSession(): Session {
  return session
}

export function useSession(): Session {
  return useSyncExternalStore(subscribe, getSession)
}

export function startSession(token: string): void {
  try {
    localStorage.setItem(KEY, token)
  } catch {
    // Still signed in for this tab; it just won't survive a reload.
  }
  change({ token, endReason: null })
}

export function endSession(reason: EndReason): void {
  const stored = readStoredToken()
  // Another tab has already signed in again, and its `storage` event hasn't
  // arrived yet. Join that session instead of ending it for both tabs.
  if (reason === 'expired' && stored !== null && stored !== session.token) {
    change({ token: stored, endReason: null })
    return
  }
  try {
    localStorage.removeItem(KEY)
  } catch {
    // Nothing stored, nothing to clear.
  }
  change({ token: null, endReason: reason })
}

function change(next: Session): void {
  session = next
  for (const listener of listeners) listener()
}

function subscribe(listener: () => void): () => void {
  listeners.add(listener)
  return () => {
    listeners.delete(listener)
  }
}

function readStoredToken(): string | null {
  try {
    return localStorage.getItem(KEY)
  } catch {
    // Storage can be blocked (private mode, browser settings).
    return null
  }
}

// Browsers send `storage` to the other tabs only, when one of them signs in or
// out. The key is null when all of the storage was cleared.
window.addEventListener('storage', (event) => {
  if (event.key !== KEY && event.key !== null) return
  const token = readStoredToken()
  if (token !== session.token) change({ token, endReason: null })
})
