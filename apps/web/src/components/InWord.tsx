import { CardText } from './CardText'

// InWord says which word brought a kanji card in. Inline, like CardText.
export function InWord({ word }: { word: string }) {
  return (
    <>
      in <CardText side="front" text={word} />
    </>
  )
}
