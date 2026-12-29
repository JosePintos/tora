// ReadingName is the dictionary's reading, and how it sounds in this word when
// that differs: かみ, here がみ.
export function ReadingName({ reading, sounds }: { reading: string; sounds: string[] }) {
  const changed = sounds.filter((sound) => sound !== reading)
  return (
    <>
      <span lang="ja">{reading}</span>
      {changed.length > 0 && (
        <>
          , here <span lang="ja">{changed.join('、')}</span>
        </>
      )}
    </>
  )
}
