import { JMDICT_URL, KANJIDIC_URL, LICENCE_URL } from '../edrdg'
import styles from './Credit.module.css'

const SOURCES = {
  words: { label: 'Data', name: 'JMdict', url: JMDICT_URL },
  kanji: { label: 'Kanji', name: 'KANJIDIC2', url: KANJIDIC_URL },
}

// Credit names the file that the data next to it comes from. The licence asks for
// this wherever the data is shown.
export function Credit({ of, date }: { of: keyof typeof SOURCES; date: string | null }) {
  const { label, name, url } = SOURCES[of]
  return (
    <p className={styles.credit}>
      {label}: <a href={url}>{name}</a> by EDRDG, <a href={LICENCE_URL}>CC BY-SA 4.0</a>
      {date && `, ${date}`}.
    </p>
  )
}
