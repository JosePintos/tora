# Verify: Reading on cards · spec 0007 · updated 2026-12-26
_Steps derived from spec 0007 acceptance criteria. `/check verify` runs these; `/test` locks the durable ones._

## UI / manual

Adding and editing
- [x] Open a deck and press Tab from Front → focus goes to "Reading (optional)", then Back. The hint says "In kana, such as ねこ." → AC-1
- [x] Type `ねこ` in the box with a Japanese keyboard, and confirm with Enter → the word is confirmed and nothing is sent. Ctrl+Enter then sends → AC-1
- [x] Add `猫` / `ねこ` / `cat`, then `水` / no reading / `water` → both are added, all boxes are empty, and focus is in Front → AC-2
- [x] Edit `猫`: change the reading and save, then empty the box and save → the new reading shows, then none → AC-3
- [x] Add a card with the reading "neko", then `猫`, then "1" → each is refused with a message that says what is allowed, and your text stays → AC-4
- [x] Add a card with a reading of only spaces → it is added without a reading → AC-5
- [x] Add a card with a reading of 1,001 kana → refused, with the limit in the message → AC-5

Finding
- [x] Search "neko", `ねこ`, `ネコ`, `ﾈｺ` and "neko cat" → each finds `猫` with the reading `ねこ` → AC-6
- [x] Give `日` the reading `にち、ひ`, then search "nichi" and "hi" → each finds it → AC-6
- [x] Search "neko", then add a card that matches only by its reading, and edit and save it → it shows, and no message says that it doesn't match → AC-7

Showing
- [x] Look at the list and the delete dialog, for a card with a reading and one without → the reading is under the front, or there is nothing, with no empty line → AC-8
- [x] Study a card with a reading → the reading is nowhere before the answer, and then above the back → AC-9
- [x] The same with a screen reader → you hear the reading and then the back, and no reading before the answer → AC-9
- [x] Study a card without a reading → it looks as before → AC-9

Where each value comes from
- [x] Open an edit form on one device, add a reading to that card on another, then change only the back in the first form and save → the reading stays → AC-10
- [x] Change a reading with the network off, so the save fails. Turn it on, change the reading back and save → the first reading is stored → AC-3
- [x] Add a card with the network off, then again with it on and the same three texts → one card → AC-12
- [x] The same, but change only the reading before the second try → it counts as a new card, with another `requestId` → AC-12
- [x] Add a card with the network off, add a reading and try again, then empty the box and try again → the last try has the `requestId` of the first → AC-12
- [x] Study a card, note when it is due, then change its reading → the due time is the same → AC-11

Quality
- [x] Open the deck page, the dialog and Study on a real phone → no sideways scrolling, no zoom when a box gets focus, and buttons that are easy to press → AC-13
- [x] Search a deck of 1,000 cards with readings, with the processor slowed down 4 times → each key shows within 200 ms → AC-13

## Commands

From `apps/api`, with `postgres-test` running:
- [x] `go test ./internal/card/domain ./internal/card/application/services ./internal/platform/server` → pass → AC-2 to AC-5, AC-10, AC-11
- [x] `go test -p 1 ./internal/card/infrastructure/persistence/postgres ./test/e2e` → pass → AC-3, AC-10, AC-11
- [x] Send `updateCard` without `reading`, with null, and with `""` → kept, kept, removed (the reply holds null) → AC-10, AC-11
- [x] Send `updateCard` with a reading for another user's card → `NOT_FOUND` → AC-10

From `apps/web`:
- [x] `pnpm test` → pass → AC-1 to AC-4, AC-6 to AC-10, AC-12
- [x] `pnpm e2e` → pass → AC-6, AC-8, AC-9, AC-13, AC-14

## Acceptance-criteria coverage
- AC-1, AC-2, AC-3, AC-4, AC-5: Adding and editing · AC-6, AC-7: Finding · AC-8, AC-9: Showing
- AC-10, AC-11, AC-12: Where each value comes from, and Commands
- AC-13: Quality, and `pnpm e2e` · AC-14: `pnpm e2e`
