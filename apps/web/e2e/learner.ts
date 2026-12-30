import { randomUUID } from 'node:crypto'
import { expect, type APIRequestContext } from '@playwright/test'

export type Learner = { username: string; password: string }

type Card = {
  front: string
  back: string
  reading?: string
  sentence?: string
  // A word from the sample dictionary, with kanji to learn before it.
  dictionaryEntryId?: string
  kanji?: { kanji: string; readings: string[]; choice: 'LEARN' | 'KNOWN'; meaning?: string }[]
}

// A story that is about the word, or about one reading of a kanji.
type Story = { story: string; kanji?: string; reading?: string }

// createLearner makes a new user with one deck, through the site's /query.
export async function createLearner(
  request: APIRequestContext,
  deck: { name: string; cards: (Card & { stories?: Story[] })[] },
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
  for (const { stories = [], ...card } of deck.cards) {
    const { createCard } = await send<{ createCard: { id: string } }>(
      request,
      'mutation CreateCard($input: CreateCardInput!) { createCard(input: $input) { id } }',
      { deckId: createDeck.id, ...card },
      login.token,
    )
    for (const story of stories) {
      const [type, field] = story.kanji ? ['SaveKanjiStoryInput', 'saveKanjiStory'] : ['SaveWordStoryInput', 'saveWordStory']
      const save = `mutation Save($input: ${type}!) { ${field}(input: $input) }`
      await send(request, save, { cardId: createCard.id, ...story }, login.token)
    }
  }
  return learner
}

async function send<Data>(
  request: APIRequestContext,
  query: string,
  input: Record<string, unknown>,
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
