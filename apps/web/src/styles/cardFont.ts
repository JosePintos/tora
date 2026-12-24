// loadCardFont adds the serif Japanese font. It loads apart from the first page,
// because its list of pieces is 110 KB. The browser then downloads only the
// pieces your characters need. Without it, the fallback fonts show.
export function loadCardFont() {
  import('@fontsource/noto-serif-jp/400.css').catch(() => {})
}
