import { useId, useState, type FormEvent } from 'react'
import { gql } from '../api/generated'
import { errorMessage, graphql } from '../api/graphql'
import { startSession } from '../api/session'
import { Page } from '../layout/Page'

const REGISTER = gql(`
  mutation Register($input: RegisterInput!) {
    register(input: $input) { id }
  }
`)

const LOGIN = gql(`
  mutation Login($input: LoginInput!) {
    login(input: $input) { token }
  }
`)

type Mode = 'login' | 'register'

type Props = {
  // Shown above the form, e.g. "Your session expired".
  notice?: string
}

export function AuthScreen({ notice }: Props) {
  const [mode, setMode] = useState<Mode>('login')
  const [username, setUsername] = useState('')
  const [password, setPassword] = useState('')
  const [submitting, setSubmitting] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const usernameId = useId()
  const passwordId = useId()

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    setSubmitting(true)
    setError(null)
    const input = { username, password }
    try {
      if (mode === 'register') {
        await graphql(REGISTER, { input })
        // The account exists now. If the login below fails (network drop),
        // a retry must sign in, not register again and hit CONFLICT.
        setMode('login')
      }
      // Registering doesn't return a token, so sign in right after.
      const data = await graphql(LOGIN, { input })
      startSession(data.login.token)
    } catch (err) {
      setError(errorMessage(err))
      setSubmitting(false)
    }
  }

  function switchMode() {
    setMode(mode === 'login' ? 'register' : 'login')
    setError(null)
  }

  const title = mode === 'login' ? 'Sign in' : 'Create an account'

  return (
    <Page title={title}>
      {notice && <p role="status">{notice}</p>}
      <form onSubmit={handleSubmit} aria-busy={submitting}>
        <p>
          <label htmlFor={usernameId}>Username</label>
          <br />
          <input
            id={usernameId}
            name="username"
            autoComplete="username"
            required
            value={username}
            onChange={(e) => setUsername(e.target.value)}
          />
        </p>
        <p>
          <label htmlFor={passwordId}>Password</label>
          <br />
          <input
            id={passwordId}
            name="password"
            type="password"
            autoComplete={mode === 'login' ? 'current-password' : 'new-password'}
            required
            value={password}
            onChange={(e) => setPassword(e.target.value)}
          />
          {/* The server counts bytes (bcrypt's limit is 72 bytes), so minLength and
              maxLength, which count characters, would disagree with it for
              Japanese text. The hint states the rule instead. */}
          {mode === 'register' && (
            <small> 8 to 72 characters. Japanese characters count as 3 each.</small>
          )}
        </p>
        {error && <p role="alert">{error}</p>}
        <button type="submit" disabled={submitting}>
          {submitting ? 'Please wait…' : title}
        </button>
      </form>
      <p>
        {mode === 'login' ? 'New here? ' : 'Already have an account? '}
        <button type="button" onClick={switchMode} disabled={submitting}>
          {mode === 'login' ? 'Create an account' : 'Sign in instead'}
        </button>
      </p>
    </Page>
  )
}
