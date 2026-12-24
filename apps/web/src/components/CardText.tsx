import styles from './CardText.module.css'

type Props = {
  side: 'front' | 'back'
  text: string
}

// CardText shows one side of a card as you typed it. Always as text, never as HTML.
export function CardText({ side, text }: Props) {
  if (side === 'back') return <span className={styles.text}>{text}</span>
  return (
    <span className={`${styles.text} ${styles.front}`} lang="ja">
      {text}
    </span>
  )
}
