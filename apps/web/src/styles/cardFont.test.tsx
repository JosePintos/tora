import { screen } from '@testing-library/react'
import { expect, it, vi } from 'vitest'
import { mockApi, studyStats, studyStories } from '../test/api'
import { renderApp } from '../test/app'

const load = vi.hoisted(() => vi.fn(() => {
  throw new Error('offline')
}))
vi.mock('@fontsource/noto-serif-jp/400.css', load)

// covers: spec 0003 AC-13. Vitest also fails on an unhandled rejection.
it('shows cards when the font cannot load', async () => {
  const card = { card: { id: 'a', front: '猫', back: 'cat', reading: null, sentence: null, inWord: null }, schedule: { state: 'NEW' } }
  mockApi((op) => {
    if (op.name === 'StudyStats') return studyStats()
    if (op.name === 'StudyStories') return studyStories()
    return { data: { dueCards: { edges: [], pageInfo: { hasNextPage: false } }, newCards: { edges: [{ node: card }] } } }
  })

  renderApp('/study')

  expect(await screen.findByRole('heading', { name: '猫' })).toBeInTheDocument()
  await vi.waitFor(() => expect(load).toHaveBeenCalled())
})
