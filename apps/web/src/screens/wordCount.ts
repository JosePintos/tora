export function countWords(count: number): string {
  if (count === 0) return 'no words'
  return count === 1 ? '1 word' : `${count} words`
}
