import { useImperativeHandle, useRef, useState, type Ref } from 'react'
import type { Card, CardInput, NewCard, useCreateCard } from '../api/cards'
import { GraphQLError, errorMessage, hasCode } from '../api/graphql'
import { CardText } from '../components/CardText'
import { newId } from '../newId'
import { CardForm, type CardFormHandle, type CardTexts } from './CardForm'
import styles from './NewCardForm.module.css'
import type { WordLink } from './wordChoice'

const EMPTY_CARD = { front: '', back: '', reading: null }
const SAFE_TO_REPEAT = "If this card was already saved, adding it again won't make a second one."

export type NewCardFormHandle = {
  // Fills the form with a word from the dictionary, and links the card to it.
  use: (texts: CardTexts, link: WordLink) => void
}

type Props = {
  ref?: Ref<NewCardFormHandle>
  createCard: ReturnType<typeof useCreateCard>
  // Called when a card is sent, before its reply.
  onSending: () => void
  onAdded: (card: Card) => void
}

export function NewCardForm({ ref, createCard, onSending, onAdded }: Props) {
  const formRef = useRef<CardFormHandle>(null)
  const [link, setLink] = useState<WordLink | null>(null)
  // Every card sent without a success. A failed one may still have been saved,
  // with only its reply lost, so the same card goes with the same ID again. All
  // of them and not only the last, because you can go back to an earlier text.
  const unconfirmed = useRef<NewCard[]>([])

  useImperativeHandle(ref, () => ({
    use(texts, link) {
      setLink(link)
      formRef.current?.fill(texts)
    },
  }))

  async function create({ front, back, ...rest }: CardInput) {
    onSending()
    // An emptied box is the same new card as one you never touched. Told apart,
    // they would get two IDs, and could become two cards.
    const reading = rest.reading || undefined
    const dictionaryEntryId = link?.entryId
    let attempt = unconfirmed.current.find(
      (card) =>
        card.front === front &&
        card.back === back &&
        card.reading === reading &&
        // The same texts with another link are a new card.
        card.dictionaryEntryId === dictionaryEntryId,
    )
    if (!attempt) {
      attempt = { front, back, reading, dictionaryEntryId, requestId: newId() }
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
    setLink(null)
    onAdded(card)
  }

  return (
    <CardForm
      ref={formRef}
      title="New card"
      note={
        link && (
          <p className={styles.link}>
            From the dictionary: <CardText side="front" text={link.front} />
          </p>
        )
      }
      initial={EMPTY_CARD}
      submitLabel="Add card"
      submittingLabel="Adding…"
      primary
      onFrontChange={(front) => {
        // An empty front is the start of another card.
        if (front.trim() === '') setLink(null)
      }}
      onSubmit={create}
    />
  )
}
