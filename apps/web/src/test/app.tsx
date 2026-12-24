import { render } from '@testing-library/react'
import { StrictMode } from 'react'
import { createMemoryRouter } from 'react-router'
import { RouterProvider } from 'react-router/dom'
import { startSession } from '../api/session'
import { routes } from '../routes'

type Options = {
  // Null opens the app signed out.
  token?: string | null
  // Runs effects twice, as in development. Off by default, because it also sends
  // the study queue's request twice.
  strict?: boolean
}

// renderApp opens the whole app at an address. Call mockApi first.
export function renderApp(address: string, { token = 'a-token', strict = false }: Options = {}) {
  if (token !== null) startSession(token)
  const router = createMemoryRouter(routes, { initialEntries: [address] })
  const app = <RouterProvider router={router} />
  const view = render(strict ? <StrictMode>{app}</StrictMode> : app)
  return { ...view, router, address: () => router.state.location.pathname }
}
