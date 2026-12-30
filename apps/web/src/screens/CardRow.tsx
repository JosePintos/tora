import { useState } from 'react'
import { useUpdateCard, type Card, type CardInput } from '../api/cards'
import { GraphQLError, hasCode } from '../api/graphql'
import { Button } from '../components/Button'
import { ButtonLink } from '../components/ButtonLink'
import { CardText } from '../components/CardText'
import { InWord } from '../components/InWord'
import { CardForm } from './CardForm'
import { describe } from './cardName'
import styles from './CardRow.module.css'
import { kanjiAddress } from './kanjiAddress'

const DELETED_ELSEWHERE =
  "This card was deleted, so your changes can't be saved. Copy any text you want to keep, then press Cancel to remove the card from the list."

const KANJI_FRONT = "The front of a kanji card can't change. Delete the card instead."

type Props = {
  deckId: string
  card: Card
  editing: boolean
  onEdit: () => void
  // Called when a change is sent, before its reply.
  onSending: () => void
  // Called with the card as the API saved it. The list closes the form, because
  // it knows where focus goes when this row leaves the page.
  onSaved: (card: Card) => void
  // `gone` when saving found out that the card no longer exists.
  onCancel: (gone: boolean) => void
  onDelete: () => void
}

// The list finds a row by data-card, and its buttons by data-action, to move
// focus after a change.
export function CardRow({ deckId, card, editing, onEdit, onSending, onSaved, onCancel, onDelete }: Props) {
  const updateCard = useUpdateCard(deckId)
  const [gone, setGone] = useState(false)

  async function save(input: CardInput) {
    onSending()
    let saved: Card
    try {
      saved = await updateCard.mutateAsync({ cardId: card.id, ...input })
    } catch (err) {
      if (!hasCode(err, 'NOT_FOUND')) throw err
      // Keep the form open, so the text you typed isn't lost with the card.
      setGone(true)
      throw new GraphQLError(DELETED_ELSEWHERE, 'NOT_FOUND')
    }
    onSaved(saved)
  }

  if (editing) {
    return (
      <li className={styles.row} data-card={card.id}>
        <CardForm
          title="Edit card"
          headingLevel={3}
          frontLocked={card.inWord === null ? undefined : KANJI_FRONT}
          withSentence={card.inWord === null}
          initial={card}
          submitLabel="Save"
          submittingLabel="Saving…"
          autoFocus
          onSubmit={save}
          onCancel={() => onCancel(gone)}
        />
      </li>
    )
  }

  return (
    <li className={styles.row} data-card={card.id}>
      <div className={styles.sides}>
        <div>
          <div className={styles.front}>
            <CardText side="front" text={card.front} />
          </div>
          {card.inWord !== null && (
            <div className={styles.inWord}>
              <InWord word={card.inWord} />
            </div>
          )}
          {card.reading && (
            <div>
              <CardText side="reading" text={card.reading} />
            </div>
          )}
        </div>
        <div>
          <CardText side="back" text={card.back} />
        </div>
      </div>
      <div className={styles.actions}>
        <Button data-action="edit" aria-label={`Edit ${describe(card)}`} onClick={onEdit}>
          Edit
        </Button>
        <ButtonLink to={`/cards/${card.id}/stories`} aria-label={`Stories for ${describe(card)}`}>
          Stories
        </ButtonLink>
        {card.inWord !== null && (
          <ButtonLink to={kanjiAddress(card.front)} aria-label={`Kanji page for ${describe(card)}`}>
            Kanji
          </ButtonLink>
        )}
        <Button data-action="delete" aria-label={`Delete ${describe(card)}`} onClick={onDelete}>
          Delete
        </Button>
      </div>
    </li>
  )
}
