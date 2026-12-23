import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import { apiError, mockApi, type Reply } from '../test/api'
import { AuthScreen } from './AuthScreen'

const BLOCKED = 'too many sign in attempts, try again in a few minutes'
const signedIn: Reply = { data: { login: { token: 'a-token' } } }

async function signIn(user: ReturnType<typeof userEvent.setup>) {
  await user.type(screen.getByLabelText('Username'), 'alice')
  await user.type(screen.getByLabelText('Password'), 'a-password')
  await user.click(screen.getByRole('button', { name: 'Sign in' }))
}

describe('AuthScreen: signing in', () => {
  it('sends what you typed and hands over the token', async () => {
    const user = userEvent.setup()
    const onSignedIn = vi.fn()
    const sent = mockApi(() => signedIn)
    render(<AuthScreen onSignedIn={onSignedIn} />)

    await signIn(user)

    await vi.waitFor(() => expect(onSignedIn).toHaveBeenCalledExactlyOnceWith('a-token'))
    expect(sent).toEqual([{ name: 'Login', variables: { input: { username: 'alice', password: 'a-password' } } }])
  })

  // covers: AC-4
  it('explains the block, stays signed out, and lets you try again later', async () => {
    const user = userEvent.setup()
    const onSignedIn = vi.fn()
    let reply = apiError('RATE_LIMITED', BLOCKED)
    mockApi(() => reply)
    render(<AuthScreen onSignedIn={onSignedIn} />)

    await signIn(user)

    expect(await screen.findByRole('alert')).toHaveTextContent(BLOCKED)
    expect(onSignedIn).not.toHaveBeenCalled()

    // What you typed is still there, so one click is enough once the block ends.
    reply = signedIn
    await user.click(screen.getByRole('button', { name: 'Sign in' }))

    await vi.waitFor(() => expect(onSignedIn).toHaveBeenCalledExactlyOnceWith('a-token'))
    expect(screen.queryByRole('alert')).not.toBeInTheDocument()
  })

  it("shows a readable message for the gateway's own limit", async () => {
    const user = userEvent.setup()
    mockApi(() => ({ status: 429 }))
    render(<AuthScreen onSignedIn={vi.fn()} />)

    await signIn(user)

    expect(await screen.findByRole('alert')).toHaveTextContent('Too many requests. Wait a few seconds and try again.')
  })
})
