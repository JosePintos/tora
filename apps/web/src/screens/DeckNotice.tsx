import { useEffect, useState } from 'react'
import hidden from '../styles/visuallyHidden.module.css'
import { cutText } from './cardName'
import styles from './DeckNotice.module.css'

const REASONS = {
  'no-match': "It isn't shown, because it doesn't match your search.",
  'further-down': 'It is further down the list.',
}

// Long enough for focus to move and the delete dialog to close.
const ANNOUNCE_AFTER_MS = 500

export type CardNotice = {
  action: 'Added' | 'Saved' | 'Deleted'
  front: string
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
// Screen readers get their own copy, a moment later. Text that changes just as
// focus moves can be skipped, and a change made while the dialog closes isn't
// reported to them at all, because the page behind it was still inert.
export function DeckNotice({ notice }: { notice: Notice | null }) {
  const [announced, setAnnounced] = useState<Notice | null>(null)

  useEffect(() => {
    const timer = setTimeout(() => setAnnounced(notice), ANNOUNCE_AFTER_MS)
    return () => clearTimeout(timer)
  }, [notice])

  return (
    <>
      <p aria-hidden="true" className={styles.notice}>
        {notice && <NoticeText notice={notice} />}
      </p>
      <p role="status" className={hidden.visuallyHidden}>
        {/* Empty until its turn, so the same text twice is read twice. */}
        {notice && notice === announced && <NoticeText notice={notice} />}
      </p>
    </>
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
