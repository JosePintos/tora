import { afterEach, describe, expect, it, vi } from 'vitest'
import { endSession, getSession, startSession } from './session'

const KEY = 'tora.token'

// Signing in, out and following other tabs is tested through the whole app in
// routes.test.tsx. These are the cases a page can't show.
// covers: AC-5, AC-11
describe('session', () => {
  afterEach(() => vi.restoreAllMocks())

  it('ends without a reason when another tab clears all of the storage', () => {
    startSession('a')

    localStorage.clear()
    window.dispatchEvent(new StorageEvent('storage', { key: null }))

    expect(getSession()).toEqual({ token: null, endReason: null })
  })

  it('ignores changes to other keys', () => {
    startSession('a')
    const before = getSession()

    window.dispatchEvent(new StorageEvent('storage', { key: 'something-else', newValue: 'b' }))

    expect(getSession()).toBe(before)
  })

  it('still signs you in and out in this tab when the browser blocks storage', () => {
    for (const method of ['getItem', 'setItem', 'removeItem'] as const) {
      vi.spyOn(Storage.prototype, method).mockImplementation(() => {
        throw new DOMException('blocked', 'SecurityError')
      })
    }

    startSession('a')
    expect(getSession().token).toBe('a')

    endSession('expired')
    expect(getSession()).toEqual({ token: null, endReason: 'expired' })
  })

  it('forgets the stored token when you sign out', () => {
    startSession('a')
    expect(localStorage.getItem(KEY)).toBe('a')

    endSession('signed-out')

    expect(localStorage.getItem(KEY)).toBeNull()
  })
})
