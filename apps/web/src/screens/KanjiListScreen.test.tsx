import { screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it } from 'vitest'
import type { ListedKanji } from '../api/kanji'
import { apiError, mockApi, studyStats, type Reply } from '../test/api'
import { renderApp } from '../test/app'

const item = (kanji: string, progress: ListedKanji['progress'], wordCount: number, meaning: string | null = null): ListedKanji => ({
  kanji,
  progress,
  wordCount,
  meaning,
})

async function open(kanji: ListedKanji[], kanjiSourceDate: string | null = '2026-12-28', failures = 0) {
  mockApi((op): Reply => {
    if (op.name !== 'MyKanji') return studyStats()
    return failures-- > 0 ? apiError('INTERNAL_SERVER_ERROR') : { data: { myKanji: { kanjiSourceDate, kanji } } }
  })
  renderApp('/kanji')
  expect(screen.getByRole('heading', { level: 1, name: 'Your kanji' })).toBeVisible()
  await waitFor(() => expect(screen.queryByText('Loading your kanji…')).not.toBeInTheDocument())
}

const headings = () => screen.queryAllByRole('heading', { level: 2 }).map((heading) => heading.textContent)
const links = (part: string) =>
  within(screen.getByRole('region', { name: part }))
    .getAllByRole('link')
    .map((link) => link.textContent)

// covers: spec 0013 AC-11, AC-12, AC-13, AC-16
describe('the list of your kanji', () => {
  it('has three parts, each in the order of the API', async () => {
    await open([
      item('人', 'LEARNED', 4, 'person'),
      item('間', 'LEARNING', 3, 'interval'),
      item('世', 'LEARNING', 2, 'generation'),
      item('曜', 'NO_CARD', 1, 'weekday'),
      item('水', 'LEARNED', 0, 'water'),
      item('鬱', 'NO_CARD', 1),
    ])

    expect(headings()).toEqual(['Learning', 'Learned', 'Without a card'])
    expect(links('Learning')).toEqual(['間 interval, 3 words', '世 generation, 2 words'])
    expect(links('Learned')).toEqual(['人 person, 4 words', '水 water, no words'])
    expect(links('Without a card')).toEqual(['曜 weekday, 1 word', '鬱 1 word'])
    expect(screen.getByRole('link', { name: '間 interval, 3 words' })).toHaveAttribute('href', '/kanji/%E9%96%93')
    expect(screen.getByText('間')).toHaveAttribute('lang', 'ja')
    expect(screen.getByText(/^Kanji:/)).toHaveTextContent('2026-12-28.')
  })

  it('leaves out a part without kanji, and the credit without kanji data', async () => {
    await open([item('曜', 'NO_CARD', 1)], null)
    expect(headings()).toEqual(['Without a card'])
    expect(links('Without a card')).toEqual(['曜 1 word'])
    expect(screen.queryByText(/^Kanji:/)).not.toBeInTheDocument()
  })

  it('says where kanji come from when you have none', async () => {
    await open([])
    expect(screen.getByText('You have no kanji yet. They come with the words you add.')).toBeVisible()
    expect(screen.getByRole('link', { name: 'Go to your decks' })).toHaveAttribute('href', '/decks')
    expect(headings()).toEqual([])
  })

  it('shows an error, and tries again', async () => {
    await open([item('曜', 'NO_CARD', 1)], null, 1)
    expect(await screen.findByRole('alert')).toHaveTextContent("Couldn't load your kanji")
    await userEvent.setup().click(screen.getByRole('button', { name: 'Try again' }))
    expect(await screen.findByRole('link', { name: '曜 1 word' })).toBeVisible()
  })
})
