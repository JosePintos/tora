import { useMatch } from 'react-router'

// useReadyCountShown tells whether the header has the number of ready cards.
// Today and Study show their own counts, and load them.
export function useReadyCountShown(): boolean {
  const onToday = useMatch('/') !== null
  const studying = useMatch('/study') !== null
  return !onToday && !studying
}
