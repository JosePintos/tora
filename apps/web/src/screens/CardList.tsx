import { useEffect, useEffectEvent, useId, useMemo, useRef, useState } from 'react'
import { flushSync } from 'react-dom'
import { useDeleteCard, useDropCard, type Card } from '../api/cards'
import { Button } from '../components/Button'
import fields from '../components/Field.module.css'
import { focusIsFree } from '../focusIsFree'
import { ignoreHeldEnter } from '../ignoreHeldEnter'
import hidden from '../styles/visuallyHidden.module.css'
import { useLatest } from '../useLatest'
import styles from './CardList.module.css'
import { CardRow } from './CardRow'
import { matches, searchKey, type SearchWord } from './cardSearch'
import { DeleteCardDialog } from './DeleteCardDialog'
import type { CardNotice, Notice } from './DeckNotice'
import { MAX_SEARCH_LENGTH, type Search } from './useSearchText'

// Drawing many rows is slow. Searching them isn't, so the search covers all.
const PAGE_SIZE = 50
const ANNOUNCE_AFTER_MS = 700

// A card whose edit form is open, and the IDs of the rows above it. Not its row
// number, which goes wrong when a row above it disappears.
type OpenEdit = { card: Card; above: string[] }

const idsAbove = (rows: Card[], position: number) => rows.slice(0, position).map((row) => row.id)

// withOpenEdits is the API's list plus the cards you are editing that it no
// longer has, each below the closest row that was above it. Without them, a refresh that finds a card
// deleted would remove its form and the text you typed.
function withOpenEdits(cards: Card[], openEdits: OpenEdit[]): Card[] {
  const rows = [...cards]
  const missing = openEdits.filter(({ card }) => !cards.some((c) => c.id === card.id))
  // From the top down, so a form can follow another one.
  for (const { card, above } of missing.sort((a, b) => a.above.length - b.above.length)) {
    // -1, so the first row, when nothing above it is left.
    const previous = rows.findLastIndex((row) => above.includes(row.id))
    rows.splice(previous + 1, 0, card)
  }
  return rows
}

const keysOf = ({ front, back }: Card) => [front, back].map(searchKey)

const sameWords = (a: SearchWord[], b: SearchWord[]) =>
  a.length === b.length && a.every((word, index) => word.typed === b[index].typed)

type Props = {
  deckId: string
  // As the API returns them, oldest first.
  cards: Card[]
  search: Search
  onNotice: (notice: Notice | null) => void
  // For when no card is left to take focus.
  focusTitle: () => void
}

// CardList is the search and the cards. It stays on the page when the deck is
// empty, and so does its dialog. It moves focus after a change, because the row
// that was changed can be gone by then.
export function CardList({ deckId, cards, search, onNotice, focusTitle }: Props) {
  const deleteCard = useDeleteCard(deckId)
  const dropCard = useDropCard(deckId)
  // The same array until the cards change, which the comparison below needs.
  const newestFirst = useMemo(() => [...cards].reverse(), [cards])
  const [openEdits, setOpenEdits] = useState<OpenEdit[]>([])
  const [lastCards, setLastCards] = useState(newestFirst)
  // The card in the dialog, as it was when it opened, and the cards that can
  // take focus once it's deleted, best first.
  const [deleting, setDeleting] = useState<{ card: Card; next: string[]; opening: number } | null>(null)
  const openings = useRef(0)
  const listRef = useRef<HTMLUListElement>(null)
  const searchRef = useRef<HTMLInputElement>(null)
  const searchId = useId()

  const rows = withOpenEdits(newestFirst, openEdits)
  const isOpen = (id: string) => openEdits.some(({ card }) => card.id === id)

  // The list changed around the open forms, so note where they are now.
  if (newestFirst !== lastCards) {
    setLastCards(newestFirst)
    setOpenEdits(
      openEdits.map(({ card }) => {
        const position = rows.findIndex((row) => row.id === card.id)
        return { card: rows[position], above: idsAbove(rows, position) }
      }),
    )
  }

  // A new search starts from the top.
  const { words } = search
  const [limit, setLimit] = useState(PAGE_SIZE)
  const [lastWords, setLastWords] = useState(words)
  if (words !== lastWords) {
    setLastWords(words)
    if (!sameWords(words, lastWords)) setLimit(PAGE_SIZE)
  }

  const keys = useMemo(() => new Map(newestFirst.map((card) => [card, keysOf(card)])), [newestFirst])
  const matching = useMemo(
    () => newestFirst.filter((card) => matches(keys.get(card)!, words)),
    [newestFirst, keys, words],
  )
  const withinLimit = new Set(matching.slice(0, limit).map((card) => card.id))
  // An open form always stays, or your text would be lost.
  const shown = rows.filter((row) => withinLimit.has(row.id) || isOpen(row.id))

  const searching = words.length > 0
  const total = `${cards.length.toLocaleString()} ${cards.length === 1 ? 'card' : 'cards'}`
  const count = searching ? `${matching.length.toLocaleString()} of ${total}` : total
  const more = Math.min(PAGE_SIZE, matching.length - limit)

  const latest = useLatest({ newestFirst, words, limit, shown })

  // A search that you can't see would hide the next card you add.
  const empty = rows.length === 0
  const clearUnseenSearch = useEffectEvent(() => {
    if (search.text !== '') search.clear()
  })
  useEffect(() => {
    if (empty) clearUnseenSearch()
  }, [empty])

  // Read out once you stop typing. Only you changing the search counts, so this
  // follows the number of changes and not the number of matches.
  const [searchChanges, setSearchChanges] = useState(0)
  const [matchNews, setMatchNews] = useState('')
  const announceMatches = useEffectEvent(() => {
    setMatchNews(matching.length === 0 ? 'No cards match your search.' : count)
  })
  useEffect(() => {
    if (searchChanges === 0) return
    const timer = setTimeout(announceMatches, ANNOUNCE_AFTER_MS)
    return () => clearTimeout(timer)
  }, [searchChanges])

  function searchChanged() {
    onNotice(null)
    // Emptied first, or the same number twice isn't read.
    setMatchNews('')
    setSearchChanges((changes) => changes + 1)
  }

  function clearSearch() {
    search.clear()
    searchChanged()
    searchRef.current?.focus()
  }

  const findRow = (id: string) =>
    [...(listRef.current?.children ?? [])].find((row) => row.getAttribute('data-card') === id) ?? null

  // Cards with an open form, or no longer on the page, don't have the button.
  function focusFirst(action: 'edit' | 'delete', ids: string[]) {
    for (const id of ids) {
      const button = findRow(id)?.querySelector<HTMLElement>(`[data-action="${action}"]`)
      if (button) return button.focus()
    }
    focusTitle()
  }

  // The rows below the card, then those above it from the closest one.
  function neighbours(id: string): string[] {
    const ids = latest.current.shown.map((card) => card.id)
    const position = ids.indexOf(id)
    return position === -1 ? ids : [...ids.slice(position + 1), ...ids.slice(0, position).reverse()]
  }

  function openEdit(card: Card) {
    onNotice(null)
    const above = idsAbove(
      rows,
      rows.findIndex((row) => row.id === card.id),
    )
    setOpenEdits((edits) => [...edits, { card, above }])
  }

  // closeEdit returns focus to the card's Edit button, or to the closest one
  // when the search or the limit hides the card. Not if you moved on meanwhile.
  function closeEdit(id: string, alsoUpdate?: () => void) {
    const free = focusIsFree(findRow(id))
    const next = neighbours(id)
    flushSync(() => {
      setOpenEdits((edits) => edits.filter((edit) => edit.card.id !== id))
      alsoUpdate?.()
    })
    if (free) focusFirst('edit', [id, ...next])
  }

  function saved(card: Card) {
    closeEdit(card.id, () => onNotice({ action: 'Saved', front: card.front, reason: whyHidden(card) }))
  }

  // With the search and the limit as they are now, not when you pressed Save.
  function whyHidden(card: Card): CardNotice['reason'] {
    const { newestFirst, words, limit } = latest.current
    if (!matches(keysOf(card), words)) return 'no-match'
    const position = newestFirst
      .filter((other) => other.id === card.id || matches(keysOf(other), words))
      .findIndex((other) => other.id === card.id)
    return position >= limit ? 'further-down' : undefined
  }

  function cancelEdit(card: Card, gone: boolean) {
    onNotice(null)
    if (!gone && cards.some((c) => c.id === card.id)) return closeEdit(card.id)
    // The row was only here to keep your text.
    flushSync(() => setOpenEdits((edits) => edits.filter((edit) => edit.card.id !== card.id)))
    dropCard(card.id)
    focusTitle()
  }

  function askToDelete(card: Card) {
    onNotice(null)
    openings.current += 1
    setDeleting({ card, next: neighbours(card.id), opening: openings.current })
  }

  function deleted({ card, next }: { card: Card; next: string[] }) {
    flushSync(() => {
      setDeleting(null)
      onNotice({ action: 'Deleted', front: card.front })
    })
    focusFirst('delete', next)
  }

  function showMore() {
    onNotice(null)
    const first = matching[limit]
    flushSync(() => setLimit(limit + PAGE_SIZE))
    // The Edit button, or Front when the card's form is open.
    findRow(first.id)?.querySelector<HTMLElement>('textarea, button')?.focus()
  }

  return (
    <section className={styles.cards} aria-labelledby="cards-title">
      <h2 id="cards-title" className={styles.title}>
        Cards
      </h2>

      {empty ? (
        <p>This deck has no cards yet.</p>
      ) : (
        <div role="search" className={`${fields.field} ${styles.search}`}>
          <label htmlFor={searchId}>Search cards</label>
          <input
            id={searchId}
            ref={searchRef}
            type="search"
            // So kanji get their Japanese shapes.
            lang="ja"
            autoComplete="off"
            autoCapitalize="none"
            autoCorrect="off"
            spellCheck={false}
            maxLength={MAX_SEARCH_LENGTH}
            value={search.text}
            onChange={(e) => {
              search.change(e.target.value)
              searchChanged()
            }}
            onBlur={search.writeNow}
          />
        </div>
      )}

      {/* Typing must not move the page, also when fewer cards match. */}
      <div className={searching ? styles.results : undefined}>
        {!empty && (
          <>
            <div className={styles.count}>
              <p>{count}</p>
              {searching && <Button onClick={clearSearch}>Clear search</Button>}
            </div>
            {matching.length === 0 && searching && <p>No cards match your search.</p>}
          </>
        )}

        <p role="status" className={hidden.visuallyHidden}>
          {matchNews}
        </p>

        {shown.length > 0 && (
          // Safari drops the role of a list without markers.
          <ul ref={listRef} role="list" className={styles.list} aria-labelledby="cards-title" onKeyDown={ignoreHeldEnter}>
            {shown.map((card) => (
              <CardRow
                key={card.id}
                deckId={deckId}
                card={card}
                editing={isOpen(card.id)}
                onEdit={() => openEdit(card)}
                onSending={() => onNotice(null)}
                onSaved={saved}
                onCancel={(gone) => cancelEdit(card, gone)}
                onDelete={() => askToDelete(card)}
              />
            ))}
          </ul>
        )}

        {more > 0 && (
          <div className={styles.more}>
            <p>
              Showing {limit.toLocaleString()} of {matching.length.toLocaleString()}
            </p>
            <Button onClick={showMore}>Show {more} more</Button>
          </div>
        )}
      </div>

      {/* One for the list and not one in each row, so it survives a refresh that
          removes the row. */}
      {deleting && (
        <DeleteCardDialog
          // A new dialog each time, also for the same card. The browser reports a
          // close a moment later, and by then you can have opened it again: that
          // late event must not reach the new one.
          key={deleting.opening}
          card={deleting.card}
          onDelete={() => {
            onNotice(null)
            return deleteCard.mutateAsync(deleting.card.id)
          }}
          onDeleted={() => deleted(deleting)}
          onClosed={(dialog) => {
            const free = focusIsFree(dialog)
            setDeleting(null)
            if (free) focusTitle()
          }}
        />
      )}
    </section>
  )
}
