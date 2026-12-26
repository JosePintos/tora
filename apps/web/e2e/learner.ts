import { randomUUID } from 'node:crypto'
import { expect, type APIRequestContext } from '@playwright/test'

export type Learner = { username: string; password: string }

// createLearner makes a new user with one deck, through the site's /query.
export async function createLearner(
  request: APIRequestContext,
  deck: { name: string; cards: { front: string; back: string; reading?: string }[] },
): Promise<Learner> {
  const learner = { username: `browser-${randomUUID()}`, password: randomUUID() }

  await send(request, 'mutation Register($input: RegisterInput!) { register(input: $input) { id } }', learner)
  const { login } = await send<{ login: { token: string } }>(
    request,
    'mutation Login($input: LoginInput!) { login(input: $input) { token } }',
    learner,
  )
  const { createDeck } = await send<{ createDeck: { id: string } }>(
    request,
    'mutation CreateDeck($input: CreateDeckInput!) { createDeck(input: $input) { id } }',
    { name: deck.name },
    login.token,
  )
  // One after the other: new cards are studied oldest first.
  for (const card of deck.cards) {
    await send(
      request,
      'mutation CreateCard($input: CreateCardInput!) { createCard(input: $input) { id } }',
      { deckId: createDeck.id, ...card },
      login.token,
    )
  }
  return learner
}

async function send<Data>(
  request: APIRequestContext,
  query: string,
  input: Record<string, string>,
  token?: string,
): Promise<Data> {
  const response = await request.post('/query', {
    data: { query, variables: { input } },
    headers: token ? { Authorization: `Bearer ${token}` } : {},
  })
  const body = await response.text()
  expect(response.status(), `${query}\nreplied: ${body}`).toBe(200)

  const { data, errors } = JSON.parse(body) as { data: Data; errors?: unknown }
  expect(errors, query).toBeUndefined()
  return data
}
