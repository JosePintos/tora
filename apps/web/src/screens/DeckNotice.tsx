import { Link } from 'react-router'
import hidden from '../styles/visuallyHidden.module.css'
import { useAnnounced } from '../useAnnounced'
import { cutText } from './cardName'
import styles from './DeckNotice.module.css'

const REASONS = {
  'no-match': "It isn't shown, because it doesn't match your search.",
  'further-down': 'It is further down the list.',
}

export type CardNotice = {
  action: 'Added' | 'Saved' | 'Deleted'
  front: string
  // The ID of the card, to link to the page where you write its stories.
  storiesOf?: string
  // Whether it went with kanji to learn. Each has a card now, new or from before.
  withKanji?: boolean
  // Why you can't see the card, if you can't.
  reason?: keyof typeof REASONS
}

export type Notice = CardNotice | { action: 'Renamed'; name: string }

// DeckNotice says that a change worked, and stays until your next action. Keep
// it on the page also without a notice: a live region that arrives with its text
// is often not read.
//
// Screen readers get their own copy, a moment later: see useAnnounced. The link
// is beside the texts, because the visible one is hidden from them.
export function DeckNotice({ notice }: { notice: Notice | null }) {
  const announced = useAnnounced(notice)
  const card = notice && notice.action !== 'Renamed' && notice.storiesOf ? notice : null

  return (
    <div className={notice ? `${styles.notice} ${styles.shown}` : styles.notice}>
      <p aria-hidden="true" className={styles.text}>
        {notice && <NoticeText notice={notice} />}
      </p>
      <p role="status" className={hidden.visuallyHidden}>
        {/* Empty until its turn, so the same text twice is read twice. */}
        {announced && <NoticeText notice={announced} />}
      </p>
      {card && (
        <Link
          className={styles.link}
          to={`/cards/${card.storiesOf}/stories`}
          aria-label={`Write its stories for ${cutText(card.front)}`}
        >
          Write its stories
        </Link>
      )}
    </div>
  )
}

function NoticeText({ notice }: { notice: Notice }) {
  if (notice.action === 'Renamed') return <>Renamed the deck to {cutText(notice.name)}.</>
  const { action, front, withKanji, reason } = notice
  return (
    <>
      {action} <span lang="ja">{cutText(front)}</span>
      {withKanji && ' with its kanji'}.{reason && ` ${REASONS[reason]}`}
    </>
  )
}
