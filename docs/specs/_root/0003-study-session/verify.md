# Verify: Study session · spec 0003 · updated 2026-12-24
_Steps derived from spec 0003 acceptance criteria. `/check verify` runs these; `/test` locks the durable ones._

Use the built app with production's security headers (from `infrastructure/production/web.tf`), the real API, and a test account.

## UI / manual

- [x] Study two cards with only Space and 1 to 4 → each new card has focus on Show answer, and the summary counts both answers by rating → AC-1, AC-7
- [x] Focus the Decks link and press 3 → nothing is saved. Click the card and press 3 → one answer is saved → AC-2
- [x] Hold 3 down, then press Ctrl and 3 → nothing is saved → AC-2
- [x] At 375 by 667, open a card longer than the screen, show the answer and scroll → the buttons stay at the bottom, each at least 44px tall, nothing scrolls sideways, and the answer starts at its first line → AC-3
- [x] Press 3 before the answer shows, then double click where Good appears → nothing is saved for 300 ms → AC-4
- [x] Compare "N left" with due now plus new left today on `/decks` → the same number → AC-5
- [x] Block `StudyStats` → only the number answered shows → AC-5
- [x] Answer one card, press Finish, then Keep studying → "N cards are still ready", then the same card with its answer hidden and the numbers kept → AC-6
- [x] Rate the only card Again → "Next card in less than a minute.", then Continue within about a minute, and nothing else moves → AC-8, AC-9
- [x] Repeat with the device clock one hour ahead, then one hour behind → the same messages → AC-8
- [x] Rate a new card Good → "Next card in about 10 minutes.", and the number goes down → AC-8
- [x] While a card waits, delete it in another tab, then press Continue → the page doesn't offer it again → AC-9
- [x] Reload while a card is in learning → the numbers start at zero, and the page says that cards come back in a few minutes → AC-10
- [x] Stop the API, rate a card, start it again and press 3 → an error, then one counted answer → AC-11
- [x] Open a card with line breaks and a very long word on `/study` and in its deck at 375px → the lines show as typed and the page doesn't get wider → AC-12
- [x] Switch the device between light and dark → every page follows, and the front uses the serif font with no error in the console → AC-13
- [x] Block the font files → the text still shows → AC-13
- [x] Zoom to 200% and move with Tab → focus is always visible, and the buttons no longer cover the card → AC-14
- [x] Use a screen reader through a whole session → it reads each new card, the answer and the summary, announces "A card is ready." once, and doesn't read the minutes → AC-9, AC-14
- [x] Open `/study`, then `/decks` → the header counts show only on `/decks` → AC-15

## Commands

- [x] From `apps/web`: `pnpm lint && pnpm test && pnpm build` → all pass → all
- [x] From `apps/web`, after the build: `grep -rl "data:font" dist` → no output → AC-13
- [x] From `apps/web`: `pnpm codegen` → no new change in `src/api/generated/` → AC-8

## Acceptance criteria coverage

Every criterion from AC-1 to AC-15 has at least one step above. Each step names the ones it covers.
