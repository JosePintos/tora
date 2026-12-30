import { useImperativeHandle, useRef, useState, type Ref } from 'react'
import type { Card, CardInput, NewCard, useCreateCard } from '../api/cards'
import { GraphQLError, errorMessage, hasCode } from '../api/graphql'
import { Button } from '../components/Button'
import { CardText } from '../components/CardText'
import { newId } from '../newId'
import { KanjiChoices } from './KanjiChoices'
import { isOneKanji, kanjiInput, sameKanji, type WordKanji } from './kanjiChoice'
import { CardForm, type CardFormHandle, type CardTexts } from './CardForm'
import styles from './NewCardForm.module.css'
import type { WordLink } from './wordChoice'

const EMPTY_CARD = { front: '', back: '', reading: null, sentence: null }
// Only for the form as it is. After a new search the kanji that were saved with the
// card say "You have it", which makes it a different card.
const SAFE_TO_REPEAT = "If this card was already saved, pressing Add card again now won't make a second one."

// Where the texts in the form come from. A word that you add by hand after a
// search has no link, but still came from it.
type Origin = { link: WordLink | null; fromSearch: boolean }
const TYPED: Origin = { link: null, fromSearch: false }

export type NewCardFormHandle = {
  // Fills the form with a word from the dictionary, and links the card to it.
  use: (texts: CardTexts, link: WordLink) => void
  // Starts a card for a word that the dictionary doesn't have.
  addByHand: (front: string) => void
}

type Props = {
  ref?: Ref<NewCardFormHandle>
  createCard: ReturnType<typeof useCreateCard>
  // Called when a card is sent, before its reply.
  onSending: () => void
  // `withKanji` when at least one kanji to learn went with it. It may already have
  // had a card, which the reply doesn't say.
  onAdded: (card: Card, from: { search: boolean; withKanji: boolean }) => void
  // Where focus goes after a card that came from a search.
  focusSearch: () => void
}

export function NewCardForm({ ref, createCard, onSending, onAdded, focusSearch }: Props) {
  const formRef = useRef<CardFormHandle>(null)
  const [origin, setOrigin] = useState(TYPED)
  const { link, fromSearch } = origin
  // What the form held before a search filled it, until your next change.
  const [replaced, setReplaced] = useState<{ texts: CardTexts; origin: Origin } | null>(null)
  const busy = createCard.isPending
  // Every card sent without a success. A failed one may still have been saved,
  // with only its reply lost, so the same card goes with the same ID again. All
  // of them and not only the last, because you can go back to an earlier text.
  const unconfirmed = useRef<NewCard[]>([])

  function fill(texts: CardTexts, next: Origin, focus: 'front' | 'submit') {
    const before = formRef.current?.fill(texts, focus)
    setOrigin(next)
    if (!before) return
    // A double click fills the same word twice. The second time there is nothing
    // to bring back, and it must not cost you what the first one replaced.
    const same = before.front === texts.front && before.reading === texts.reading && before.back === texts.back
    // Your changes to its kanji can come back too.
    if (same && sameKanji(origin.link?.kanji, next.link?.kanji)) return
    const heldText = [before.front, before.reading, before.back].some((text) => text.trim() !== '')
    setReplaced(heldText ? { texts: before, origin } : null)
  }

  useImperativeHandle(ref, () => ({
    use: (texts, link) => fill(texts, { link, fromSearch: true }, 'submit'),
    addByHand: (front) => fill({ front, reading: '', back: '' }, { link: null, fromSearch: true }, 'front'),
  }))

  function undo() {
    if (busy || !replaced) return
    formRef.current?.fill(replaced.texts, 'front')
    setOrigin(replaced.origin)
    setReplaced(null)
  }

  function removeLink() {
    if (busy) return
    setOrigin(TYPED)
    // The button goes away, and focus with it.
    formRef.current?.focusFront()
  }

  function changeKanji(kanji: WordKanji) {
    setReplaced(null)
    setOrigin((origin) => (origin.link ? { ...origin, link: { ...origin.link, kanji } } : origin))
  }

  async function create({ front, back, ...rest }: CardInput) {
    onSending()
    // An emptied box, or one with only spaces, is the same new card as one you never
    // touched. Told apart, they would get two IDs, and could become two cards.
    const reading = rest.reading?.trim() ? rest.reading : undefined
    const sentence = rest.sentence?.trim() ? rest.sentence : undefined
    const dictionaryEntryId = link?.entryId
    const kanji = kanjiInput(link, front, reading)
    let attempt = unconfirmed.current.find(
      (card) =>
        card.front === front &&
        card.back === back &&
        card.reading === reading &&
        card.sentence === sentence &&
        // The same texts with another link or other kanji are a new card.
        card.dictionaryEntryId === dictionaryEntryId &&
        sameKanji(card.kanji, kanji),
    )
    if (!attempt) {
      attempt = { front, back, reading, sentence, dictionaryEntryId, kanji, requestId: newId() }
      unconfirmed.current.push(attempt)
    }
    let card: Card
    try {
      card = await createCard.mutateAsync(attempt)
    } catch (err) {
      if (!hasCode(err, 'NETWORK_ERROR')) throw err
      throw new GraphQLError(`${errorMessage(err)} ${SAFE_TO_REPEAT}`, 'NETWORK_ERROR')
    }
    unconfirmed.current = unconfirmed.current.filter((other) => other !== attempt)
    setOrigin(TYPED)
    setReplaced(null)
    onAdded(card, { search: fromSearch, withKanji: kanji?.some(({ choice }) => choice === 'LEARN') ?? false })
  }

  return (
    <CardForm
      ref={formRef}
      title="New card"
      note={
        (link || replaced) && (
          <div className={styles.origin}>
            {link && (
              <p className={styles.link}>
                From the dictionary: <CardText side="front" text={link.front} />
              </p>
            )}
            {link && (
              <Button aria-disabled={busy} onClick={removeLink}>
                Remove link
              </Button>
            )}
            {replaced && (
              <Button aria-disabled={busy} onClick={undo}>
                Undo
              </Button>
            )}
          </div>
        )
      }
      // Only while Front is the word that they belong to. Your changes stay.
      belowBack={(front) =>
        link?.kanji &&
        front.trim() === link.front &&
        !isOneKanji(link.front) && (
          <KanjiChoices front={link.front} kanji={link.kanji} busy={busy} onChange={changeKanji} />
        )
      }
      withSentence
      initial={EMPTY_CARD}
      submitLabel="Add card"
      submittingLabel="Adding…"
      primary
      onEdit={({ front }) => {
        setReplaced(null)
        // An empty front is the start of another card.
        if (front.trim() === '') setOrigin(TYPED)
      }}
      onSubmit={create}
      focusAfterSave={fromSearch ? focusSearch : undefined}
    />
  )
}
