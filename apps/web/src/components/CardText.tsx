import styles from './CardText.module.css'

type Props = {
  side: 'front' | 'reading' | 'back' | 'sentence'
  text: string
}

// CardText shows one text of a card as you typed it. Always as text, never as
// HTML. It is inline, so give each one a block element of its own.
export function CardText({ side, text }: Props) {
  if (side === 'back') return <span className={styles.text}>{text}</span>
  return (
    <span className={`${styles.text} ${styles[side]}`} lang="ja">
      {text}
    </span>
  )
}
