// The session token lives in localStorage so a reload keeps you signed in.
// Trade-off accepted for the MVP: any script running on the page (an XSS bug)
// could read it. An httpOnly cookie would hide it from scripts but needs CSRF
// protection and API changes.

const KEY = 'tora.token'

export function loadToken(): string | null {
  try {
    return localStorage.getItem(KEY)
  } catch {
    // Storage can be blocked (private mode, browser settings).
    return null
  }
}

export function saveToken(token: string): void {
  try {
    localStorage.setItem(KEY, token)
  } catch {
    // Still signed in for this tab; it just won't survive a reload.
  }
}

export function clearToken(): void {
  try {
    localStorage.removeItem(KEY)
  } catch {
    // Nothing stored, nothing to clear.
  }
}
