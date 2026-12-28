import { JMDICT_URL, KANJIDIC_URL, LICENCE_URL } from '../edrdg'
import { Page } from '../layout/Page'

// The licence of the dictionary asks for the second part. Its wording follows
// the sample on EDRDG's site.
export function AboutScreen() {
  return (
    <Page title="About">
      <p>Tora helps you learn Japanese with cards that come back just before you forget them.</p>
      <h2>Dictionary data</h2>
      <p>
        Tora uses the <a href={JMDICT_URL}>JMdict</a> and <a href={KANJIDIC_URL}>KANJIDIC2</a> dictionary files. They
        are the property of the{' '}
        <a href="https://www.edrdg.org/">Electronic Dictionary Research and Development Group</a> (EDRDG), and are used
        in conformance with the Group's <a href={LICENCE_URL}>licence</a>.
      </p>
      <p>
        That licence is{' '}
        <a href="https://creativecommons.org/licenses/by-sa/4.0/">Creative Commons Attribution-ShareAlike 4.0</a>. It
        also covers the words and kanji from these files that Tora shows you.
      </p>
    </Page>
  )
}
