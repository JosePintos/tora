import { useLayoutEffect, useRef, type RefObject } from 'react'

// useLatest is for code that runs after a request: a plain variable there still
// has the value from when you pressed the button.
export function useLatest<T>(value: T): Readonly<RefObject<T>> {
  const latest = useRef(value)
  useLayoutEffect(() => {
    latest.current = value
  })
  return latest
}
