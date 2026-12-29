# Verify: stories while you study · spec 0012 · updated 2026-12-29

_Steps derived from the acceptance criteria of spec 0012. `/check verify` runs these; `/test` locks the durable ones._

Setup: load the dictionary and the kanji data. Add `世間` (せけん) by typing it, then save `世界` from the dictionary with `世` and `界` to learn. On the Stories page, write a story for the word `世間`, for the meaning of `間`, for `間` as けん, and for `世` as せ.

## UI / manual

- [x] Open Study on `世間`, wait, and press S → nothing about stories shows, and the answer stays hidden → AC-1
- [x] Press Space → the word's story comes first, without a label. Then `世 せ`, `間 meaning` and `間 けん` → AC-2, AC-3
- [x] Study a word where the sound differs, such as `手紙` with a story for `紙` as かみ → the label says "紙 かみ, here がみ" → AC-3
- [x] Write stories for `間` as けん and as かん (from `時間`), and study the kanji card `間` from `世間` → only the meaning and けん show → AC-4
- [x] The same kanji card in a database without kanji data → only the meaning shows → AC-4
- [x] Study a card without stories → no heading, button or empty space → AC-5
- [x] Rate the card `世` Easy, then reach `世界` in the same session → its story is hidden behind "Show kanji stories" → AC-6, AC-7, AC-9
- [x] Save a word and choose "I know it" for a kanji that has a story → the story is hidden → AC-6
- [x] When the card `世` is due, study a word with `世` before you rate it → the story is still hidden → AC-6
- [x] Rate `世` Again, then study a word with it → the story shows without a press → AC-8
- [x] Press S twice, then the button twice → it opens and hides each time. Keys 1 to 4 still rate → AC-10, AC-11
- [x] Hold S, press Ctrl+S, and press S with focus on a link in the header → nothing opens → AC-10
- [x] Slow the network down, and show the answer at once → the stories appear later, and the rating buttons don't move → AC-12
- [x] Open a long story, scroll to its end, and hide it → the rating buttons don't move → AC-12
- [x] Block `StudyStories` in the browser → "Couldn't load your stories." shows, and rating works. Unblock it and press **Try again** with Enter → the stories show, and 1 to 4 still work → AC-11, AC-13
- [x] Delete the card in another tab before Study shows it → no line about stories. Rating it says that it was deleted → AC-13
- [x] Show an answer, change its story in another tab, and come back → the text on the card stays the same → AC-14
- [ ] With a screen reader, show an answer with visible, with only hidden, and with no stories → "Stories below the answer.", "Your kanji stories are hidden.", and nothing → AC-17
- [x] At 375px, in light and dark, with a story of 1,000 characters without spaces → no sideways scrolling → AC-17

## Commands

- [x] From `apps/api`: `go test -p 1 ./internal/story/... ./internal/review/... ./internal/card/...` → pass → AC-6, AC-8, AC-15
- [x] From `apps/api`: `go test ./test/e2e -run "TestLearnedKanji|TestStudyLoop"` → pass → AC-6, AC-8, AC-9, AC-15, AC-16
- [x] From `apps/web`: `pnpm test` → pass → AC-1 to AC-14, AC-17
- [x] From `apps/web`: `pnpm e2e` → pass → AC-1, AC-7, AC-9 to AC-12, AC-17

## Where each value comes from

- [x] Whose kanji and schedules: another user learns `世` → your `世` doesn't change → AC-6, AC-15
- [x] `learned`: change only the state of the kanji card → only that flag changes, not the one of another kanji → AC-6
- [x] Which card's stories: rate quickly on a slow network → a card never shows the stories of the one before → AC-14
- [x] The word's story: a kanji card never shows one → AC-4
- [x] Which readings, and "here がみ": from the sounds in this front, as in the `手紙` step → AC-3, AC-4
- [x] Order: that of the front, with the meaning before the readings → AC-3
- [x] Open or hidden: open the stories, rate, and reach the next card with hidden ones → it starts closed → AC-7
- [x] The button: a learned kanji without a story → no button → AC-7
- [x] The error line: a failure shows it, and a deleted card doesn't → AC-13

## Acceptance criteria coverage

AC-1 to AC-14 and AC-17 are covered by the UI steps. AC-15 and AC-16 are covered by the commands.
