import { useId, useState, type FormEvent } from 'react'
import { errorMessage, graphql } from '../api/graphql'

const REGISTER = `
  mutation Register($input: RegisterInput!) {
    register(input: $input) { id }
  }
`

const LOGIN = `
  mutation Login($input: LoginInput!) {
    login(input: $input) { token }
  }
`

type Mode = 'login' | 'register'

type Props = {
  onSignedIn: (token: string) => void
  // Shown above the form, e.g. "Your session expired".
  notice?: string
}

export function AuthScreen({ onSignedIn, notice }: Props) {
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
      }
      // Registering doesn't return a token, so sign in right after.
      const data = await graphql<{ login: { token: string } }>(LOGIN, { input })
      onSignedIn(data.login.token)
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
    <main>
      <h1>Tora</h1>
      <h2>{title}</h2>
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
          {mode === 'register' && <small> At least 8 characters.</small>}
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
    </main>
  )
}
