import { useRef, useState, type FormEvent } from 'react'
import { flushSync } from 'react-dom'
import { gql } from '../api/generated'
import { errorMessage, graphql, hasCode } from '../api/graphql'
import { startSession } from '../api/session'
import { Button } from '../components/Button'
import fields from '../components/Field.module.css'
import { Page } from '../layout/Page'
import styles from './AuthScreen.module.css'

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

// `closed` replaces the sign up form once the API says that registration is
// closed, because trying again can't work.
type Mode = 'login' | 'register' | 'closed'

const TITLES: Record<Mode, string> = {
  login: 'Sign in',
  register: 'Create an account',
  closed: 'New accounts are closed',
}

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
  const headingRef = useRef<HTMLHeadingElement>(null)
  const shownNotice = mode === 'login' ? notice : undefined

  // These are pages to the reader, so focus moves to the heading as it does
  // between addresses. The new title must be on the page before it gets focus,
  // or a screen reader could read the old one.
  function open(next: Mode) {
    flushSync(() => {
      setMode(next)
      setError(null)
    })
    headingRef.current?.focus({ preventScroll: true })
  }

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    if (submitting) return
    setSubmitting(true)
    setError(null)
    const input = { username, password }
    let created = false
    try {
      if (mode === 'register') {
        await graphql(REGISTER, { input })
        created = true
      }
      // Registering doesn't return a token, so sign in right after.
      const data = await graphql(LOGIN, { input })
      startSession(data.login.token)
    } catch (err) {
      setSubmitting(false)
      if (mode === 'register' && !created && hasCode(err, 'FORBIDDEN')) {
        // This password belongs to no account, so don't carry it to sign in.
        setPassword('')
        open('closed')
        return
      }
      // The account exists now, so a retry must sign in, not register again and
      // hit CONFLICT.
      if (created) setMode('login')
      setError(created ? `Your account was created, but signing in failed. ${problem(err)}` : problem(err))
    }
  }

  return (
    <>
      <header className={styles.brand}>
        <p className={styles.name}>Tora</p>
        <p className={styles.tagline}>Learn Japanese with flashcards that come back when it's time to review them.</p>
      </header>
      <Page title={TITLES[mode]} headingRef={headingRef} headingDescribedBy={shownNotice && 'sign-in-notice'}>
        {mode === 'closed' ? (
          <>
            <p>Tora isn't accepting new accounts right now, so yours wasn't created.</p>
            <p>If you already have an account, you can still sign in.</p>
            <Button variant="primary" onClick={() => open('login')}>
              Go to sign in
            </Button>
          </>
        ) : (
          <>
            {/* It arrives with its text, so a screen reader may not announce it
                as a status. The heading, which gets focus, points at it too. */}
            {shownNotice && (
              <p id="sign-in-notice" role="status">
                {shownNotice}
              </p>
            )}
            <form className={styles.form} onSubmit={handleSubmit} aria-busy={submitting}>
              {/* Password managers find the fields by these names and by
                  autocomplete, so keep the ids fixed. */}
              <div className={fields.field}>
                <label htmlFor="username">Username</label>
                <input
                  id="username"
                  name="username"
                  autoComplete="username"
                  // Usernames are matched exactly, and phones capitalise and
                  // correct what you type.
                  autoCapitalize="none"
                  autoCorrect="off"
                  spellCheck={false}
                  required
                  value={username}
                  onChange={(e) => setUsername(e.target.value)}
                />
              </div>
              <div className={fields.field}>
                <label htmlFor="password">Password</label>
                <input
                  id="password"
                  name="password"
                  type="password"
                  autoComplete={mode === 'login' ? 'current-password' : 'new-password'}
                  aria-describedby={mode === 'register' ? 'password-hint' : undefined}
                  required
                  value={password}
                  onChange={(e) => setPassword(e.target.value)}
                />
                {/* The server counts bytes (bcrypt's limit is 72 bytes), so minLength and
                    maxLength, which count characters, would disagree with it for
                    Japanese text. The hint states the rule instead. */}
                {mode === 'register' && (
                  <p id="password-hint" className={styles.hint}>
                    8 to 72 characters. Japanese characters count as 3 each.
                  </p>
                )}
              </div>
              {error && (
                <p role="alert" className={fields.error}>
                  {error}
                </p>
              )}
              {/* Not disabled while it sends, so it keeps focus. */}
              <Button type="submit" variant="primary" aria-disabled={submitting}>
                {submitting ? 'Please wait…' : TITLES[mode]}
              </Button>
            </form>
            <p className={styles.other}>
              {mode === 'login' ? 'New here?' : 'Already have an account?'}
              <Button
                aria-disabled={submitting}
                onClick={() => {
                  if (!submitting) open(mode === 'login' ? 'register' : 'login')
                }}
              >
                {mode === 'login' ? 'Create an account' : 'Sign in instead'}
              </Button>
            </p>
          </>
        )}
      </Page>
    </>
  )
}

// problem says what went wrong and what to do about it. The API's own messages
// are short and lower case, so the common ones get words of their own here.
function problem(err: unknown): string {
  // Never say which of the two is wrong: the API hides that on purpose, so
  // nobody can find out which usernames exist.
  if (hasCode(err, 'UNAUTHENTICATED')) return 'Wrong username or password. Check both and try again.'
  if (hasCode(err, 'CONFLICT')) return 'That username is already taken. Choose another one.'
  if (hasCode(err, 'INTERNAL_SERVER_ERROR')) return 'Something went wrong on our side. Try again in a few minutes.'
  return asSentence(errorMessage(err))
}

function asSentence(text: string): string {
  const start = text.charAt(0).toUpperCase() + text.slice(1)
  return /[.!?]$/.test(start) ? start : `${start}.`
}
