import { useEffect, useMemo, useRef, useState } from 'react'
import { useSearchParams } from 'react-router'
import { searchWords } from './cardSearch'

// A Japanese character takes 9 characters in an address, and CloudFront refuses
// very long ones.
export const MAX_SEARCH_LENGTH = 200

const WRITE_AFTER_MS = 300

// useSearchText holds the search field's text and keeps a copy in the address,
// as ?q=, so it survives a reload. The address is read once, when the page
// opens. After that the field leads and the address follows.
export function useSearchText() {
  const [params, setParams] = useSearchParams()
  const [text, setText] = useState(() => (params.get('q') ?? '').slice(0, MAX_SEARCH_LENGTH))
  const words = useMemo(() => searchWords(text), [text])
  const waiting = useRef<number | undefined>(undefined)

  // A write that is still waiting would land on the next page's address.
  useEffect(() => () => clearTimeout(waiting.current), [])

  function write(value: string) {
    clearTimeout(waiting.current)
    const q = searchWords(value).length > 0 ? value : null
    if (q !== params.get('q')) put(q)
  }

  function put(q: string | null) {
    setParams(
      (current) => {
        if (q === null) current.delete('q')
        else current.set('q', q)
        return current
      },
      // No new step for the Back button, and no jump to the top of the page.
      { replace: true, preventScrollReset: true },
    )
  }

  return {
    text,
    words,
    // Not on every key: Safari refuses too many address changes in a short time.
    change(value: string) {
      setText(value)
      clearTimeout(waiting.current)
      waiting.current = window.setTimeout(() => write(value), WRITE_AFTER_MS)
    },
    writeNow: () => write(text),
    clear() {
      clearTimeout(waiting.current)
      setText('')
      // Without comparing first. The click on Clear search also takes focus from
      // the field, which writes the search, and `params` may not show that yet.
      put(null)
    },
  }
}

export type Search = ReturnType<typeof useSearchText>
