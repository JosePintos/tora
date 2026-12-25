import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import { apiError, deferred, mockApi, type Reply } from '../test/api'
import { getSession } from '../api/session'
import { AuthScreen } from './AuthScreen'

const BLOCKED = 'too many sign in attempts, try again in a few minutes'
const signedIn: Reply = { data: { login: { token: 'a-token' } } }

async function signIn(user: ReturnType<typeof userEvent.setup>) {
  await user.type(screen.getByLabelText('Username'), 'alice')
  await user.type(screen.getByLabelText('Password'), 'a-password')
  await user.click(screen.getByRole('button', { name: 'Sign in' }))
}

describe('AuthScreen: signing in', () => {
  it('sends what you typed and starts the session', async () => {
    const user = userEvent.setup()
    const sent = mockApi(() => signedIn)
    render(<AuthScreen />)

    await signIn(user)

    await vi.waitFor(() => expect(getSession().token).toBe('a-token'))
    expect(sent).toEqual([{ name: 'Login', variables: { input: { username: 'alice', password: 'a-password' } } }])
  })

  // covers: AC-4
  it('explains the block, stays signed out, and lets you try again later', async () => {
    const user = userEvent.setup()
    let reply = apiError('RATE_LIMITED', BLOCKED)
    mockApi(() => reply)
    render(<AuthScreen />)

    await signIn(user)

    expect(await screen.findByRole('alert')).toHaveTextContent('Too many sign in attempts, try again in a few minutes.')
    expect(getSession().token).toBeNull()

    // What you typed is still there, so one click is enough once the block ends.
    reply = signedIn
    await user.click(screen.getByRole('button', { name: 'Sign in' }))

    await vi.waitFor(() => expect(getSession().token).toBe('a-token'))
    expect(screen.queryByRole('alert')).not.toBeInTheDocument()
  })

  it('says that the server is unreachable without asking about the API', async () => {
    const user = userEvent.setup()
    mockApi(() => {
      throw new TypeError('Failed to fetch')
    })
    render(<AuthScreen />)

    await signIn(user)

    expect(await screen.findByRole('alert')).toHaveTextContent(
      'Could not reach the server. Check your connection, or try again in a few minutes.',
    )
  })

  it('sends once, and keeps focus on the button, when you press it again while it sends', async () => {
    const user = userEvent.setup()
    const reply = deferred<Reply>()
    const sent = mockApi(() => reply.promise)
    render(<AuthScreen />)

    await signIn(user)
    const button = screen.getByRole('button', { name: 'Please wait…' })
    await user.click(button)

    expect(sent).toHaveLength(1)
    expect(button).toHaveFocus()
    reply.resolve(signedIn)
    await vi.waitFor(() => expect(getSession().token).toBe('a-token'))
  })

  it("shows a readable message for the gateway's own limit", async () => {
    const user = userEvent.setup()
    mockApi(() => ({ status: 429 }))
    render(<AuthScreen />)

    await signIn(user)

    expect(await screen.findByRole('alert')).toHaveTextContent('Too many requests. Wait a few seconds and try again.')
  })

  it('hides the details of an internal error and says what to do', async () => {
    const user = userEvent.setup()
    mockApi(() => apiError('INTERNAL_SERVER_ERROR', 'internal server error'))
    render(<AuthScreen />)

    await signIn(user)

    const alert = await screen.findByRole('alert')
    expect(alert).toHaveTextContent(/^Something went wrong on our side\. Try again in a few minutes\.$/)
  })

  it('stops phones from changing the username, and hides the password', () => {
    render(<AuthScreen />)

    const username = screen.getByLabelText('Username')
    expect(username).toHaveAttribute('autocapitalize', 'none')
    expect(username).toHaveAttribute('autocorrect', 'off')
    expect(username).toHaveAttribute('spellcheck', 'false')
    expect(screen.getByLabelText('Password')).toHaveAttribute('type', 'password')
  })
})

describe('AuthScreen: changing between sign in and sign up', () => {
  it('moves focus to the new heading, clears the error and keeps what you typed', async () => {
    const user = userEvent.setup()
    mockApi(() => apiError('UNAUTHENTICATED', 'invalid username or password'))
    render(<AuthScreen />)
    await signIn(user)
    await screen.findByRole('alert')

    await user.click(screen.getByRole('button', { name: 'Create an account' }))

    expect(screen.getByRole('heading', { name: 'Create an account' })).toHaveFocus()
    expect(screen.queryByRole('alert')).not.toBeInTheDocument()
    expect(screen.getByLabelText('Username')).toHaveValue('alice')
    expect(screen.getByLabelText('Password')).toHaveValue('a-password')

    await user.click(screen.getByRole('button', { name: 'Sign in instead' }))
    expect(screen.getByRole('heading', { name: 'Sign in' })).toHaveFocus()
  })

  it('stays on the form while it sends', async () => {
    const user = userEvent.setup()
    const reply = deferred<Reply>()
    mockApi(() => reply.promise)
    render(<AuthScreen />)
    await signIn(user)

    await user.click(screen.getByRole('button', { name: 'Create an account' }))
    expect(screen.getByRole('heading', { name: 'Sign in' })).toBeInTheDocument()

    // Once the reply arrives, the same button works.
    reply.resolve(apiError('UNAUTHENTICATED'))
    await screen.findByRole('alert')
    await user.click(screen.getByRole('button', { name: 'Create an account' }))
    expect(screen.getByRole('heading', { name: 'Create an account' })).toBeInTheDocument()
  })

  it('shows the notice only on sign in', async () => {
    const user = userEvent.setup()
    render(<AuthScreen notice="Your session has expired." />)
    expect(screen.getByRole('status')).toHaveTextContent('Your session has expired.')

    await user.click(screen.getByRole('button', { name: 'Create an account' }))
    expect(screen.queryByRole('status')).not.toBeInTheDocument()
    expect(screen.getByRole('heading', { name: 'Create an account' })).not.toHaveAccessibleDescription()

    await user.click(screen.getByRole('button', { name: 'Sign in instead' }))
    expect(screen.getByRole('status')).toHaveTextContent('Your session has expired.')
  })
})

describe('AuthScreen: creating an account', () => {
  async function signUp(user: ReturnType<typeof userEvent.setup>) {
    await user.click(screen.getByRole('button', { name: 'Create an account' }))
    await user.type(screen.getByLabelText('Username'), 'alice')
    await user.type(screen.getByLabelText('Password'), 'a-password')
    await user.click(screen.getByRole('button', { name: 'Create an account' }))
  }

  it('creates the account and signs you in with what you typed', async () => {
    const user = userEvent.setup()
    const sent = mockApi((op) => (op.name === 'Register' ? { data: { register: { id: 'u1' } } } : signedIn))
    render(<AuthScreen />)

    await signUp(user)

    await vi.waitFor(() => expect(getSession().token).toBe('a-token'))
    const variables = { input: { username: 'alice', password: 'a-password' } }
    expect(sent).toEqual([
      { name: 'Register', variables },
      { name: 'Login', variables },
    ])
  })

  it('states the password rule with the field, only for a new password', async () => {
    const user = userEvent.setup()
    render(<AuthScreen />)
    expect(screen.getByLabelText('Password')).not.toHaveAccessibleDescription()

    await user.click(screen.getByRole('button', { name: 'Create an account' }))

    expect(screen.getByLabelText('Password')).toHaveAccessibleDescription(
      '8 to 72 characters. Japanese characters count as 3 each.',
    )
  })

  it('shows the reason as a sentence when the API refuses what you typed, and stays on sign up', async () => {
    const user = userEvent.setup()
    const sent = mockApi(() => apiError('BAD_USER_INPUT', 'user password is too short'))
    render(<AuthScreen />)

    await signUp(user)

    expect(await screen.findByRole('alert')).toHaveTextContent(/^User password is too short\.$/)
    expect(screen.getByRole('heading', { name: 'Create an account' })).toBeInTheDocument()
    expect(sent.map((op) => op.name)).toEqual(['Register'])
    expect(getSession().token).toBeNull()
  })

  it('says that registration is closed and leads back to sign in', async () => {
    const user = userEvent.setup()
    const sent = mockApi(() => apiError('FORBIDDEN', 'registration is closed'))
    render(<AuthScreen />)

    await signUp(user)

    expect(await screen.findByRole('heading', { name: 'New accounts are closed' })).toHaveFocus()
    expect(screen.queryByLabelText('Password')).not.toBeInTheDocument()
    expect(sent.map((op) => op.name)).toEqual(['Register'])

    await user.click(screen.getByRole('button', { name: 'Go to sign in' }))
    expect(screen.getByRole('heading', { name: 'Sign in' })).toHaveFocus()
    expect(screen.getByRole('button', { name: 'Sign in' })).toBeInTheDocument()
    // The refused password belongs to no account. The username may be yours.
    expect(screen.getByLabelText('Password')).toHaveValue('')
    expect(screen.getByLabelText('Username')).toHaveValue('alice')
  })

  it('says that a username is taken', async () => {
    const user = userEvent.setup()
    mockApi(() => apiError('CONFLICT', 'username is already taken'))
    render(<AuthScreen />)

    await signUp(user)

    expect(await screen.findByRole('alert')).toHaveTextContent('That username is already taken. Choose another one.')
  })

  it('says that the account exists when only signing in failed, and then signs in without registering again', async () => {
    const user = userEvent.setup()
    let login: Reply = { status: 502 }
    const sent = mockApi((op) => (op.name === 'Register' ? { data: { register: { id: 'u1' } } } : login))
    render(<AuthScreen />)

    await signUp(user)
    expect(await screen.findByRole('alert')).toHaveTextContent(
      'Your account was created, but signing in failed. Could not reach the server.',
    )

    login = signedIn
    await user.click(screen.getByRole('button', { name: 'Sign in' }))
    await vi.waitFor(() => expect(getSession().token).toBe('a-token'))
    expect(sent.map((op) => op.name)).toEqual(['Register', 'Login', 'Login'])
  })

  it('tells password managers whether the password is new', async () => {
    const user = userEvent.setup()
    render(<AuthScreen />)

    expect(screen.getByLabelText('Username')).toHaveAttribute('autocomplete', 'username')
    expect(screen.getByLabelText('Password')).toHaveAttribute('autocomplete', 'current-password')

    await user.click(screen.getByRole('button', { name: 'Create an account' }))
    expect(screen.getByLabelText('Password')).toHaveAttribute('autocomplete', 'new-password')
  })
})
