# Verify: Card management · spec 0006 · updated 2026-12-26
_Steps derived from spec 0006 acceptance criteria. `/check verify` runs these; `/test` locks the durable ones._

Use the built app, the real API and a test account.

To fill a deck with 1,000 cards, run this on the **development** database, with your deck's ID:

```sql
INSERT INTO cards (id, deck_id, front, back, created_at)
SELECT gen_random_uuid(), '<deck id>', 'カード' || n, 'card number ' || n, now() + n * interval '1 millisecond'
FROM generate_series(1, 1000) AS n;
```

## UI / manual

- [x] Open a deck → the form, the search, the count, then the newest card first. Open an empty deck → no search → AC-1
- [x] Add five cards using only the keyboard, two of them with a line break → each appears first, and focus is in Front each time → AC-2, AC-3, AC-4
- [x] With a Japanese keyboard, type a word in Front and confirm the kanji with Enter → nothing is sent → AC-2
- [x] Hold Ctrl+Enter → one card → AC-2, AC-3
- [x] Stop the reply after the API saved the card (for example, stop the API with a breakpoint, or drop the reply in a proxy), then press Add card again → the message for a lost reply, then one card in the deck → AC-5, AC-6
- [x] Make a request hang (for example, pause the API in a debugger) and add a card, then delete one → after 30 seconds the form and the dialog unlock with a reason → AC-5, AC-15
- [x] Search `ねこ`, `ネコ`, `ﾈｺ`, `ＣＡＴ`, and a word with an accent without typing it → the right cards → AC-7
- [x] Search `neko`, `gakkou`, `ko-hi-` and `take` → the cards with that kana, and for `take` also the English → AC-7
- [x] Search one word from the front and one from the back → the card → AC-8
- [x] Search on an Android phone and with a Japanese keyboard → the list changes while you type → AC-8
- [x] Search, then reload, wait a second between steps, open Today and press Back, and let the session expire and sign in → the search is still there. Press Back from the deck → you leave the page at once → AC-10
- [x] Search with the page scrolled down → the page doesn't jump → AC-10
- [x] Add, then edit, a card so that it doesn't match the search → it isn't shown, and the message says why → AC-11
- [x] Type in an edit form, then search for something else → the form and the text stay → AC-11
- [x] With 1,000 cards, press Show 50 more with the keyboard → focus is on the 51st card's Edit button → AC-12
- [x] With 1,000 cards and the CPU slowed down 4 times in the browser's performance tools, type in the form and in the search → each key takes at most 200 ms (Interaction to Next Paint) → AC-13
- [x] Open the dialog with the keyboard, press Tab several times, then Escape → focus starts on Cancel, never reaches the page behind (the browser's own toolbar is fine), and returns to Delete → AC-14
- [x] Hold Enter on a Delete button → nothing is deleted → AC-14
- [x] Slow the network down, press Delete, then Escape twice → the dialog stays until the reply → AC-15
- [x] Stop the API and delete → the reason shows in the dialog → AC-15
- [x] Delete three cards in a row using only the keyboard → focus moves to the next Delete each time → AC-16
- [x] Scroll down and save a card → the message is visible at the top, and the focused button isn't under it → AC-17
- [x] With a screen reader, add the same card twice, save, delete and search → each message is read once, and the number of matches only after you stop typing → AC-9, AC-17
- [x] On a real phone, add a card with the keyboard open → the message is visible, and tapping a field doesn't zoom → AC-17, AC-18
- [x] At 375px, at 200% zoom, in light and in dark, with a card of 1,000 characters without spaces → no sideways scrolling, on the deck page, in the dialog and on the Decks page → AC-18

## Commands

- [x] From `apps/api`, with postgres-test running: `go test -p 1 ./...` → all pass → AC-6
- [x] From `apps/api`: `migrate` down one and up again on the test database → no error → AC-6
- [x] From `apps/api`: `sqlc generate` and `go tool gqlgen generate` → no new changes → AC-6
- [x] From `apps/web`: `pnpm codegen` → no new change in `src/api/generated/` → AC-6
- [x] From `apps/web`: `pnpm lint && pnpm test && pnpm build` → all pass, and note how much `wanakana` adds to the build → all
- [x] From `apps/web`: `pnpm e2e` → all pass → AC-14, AC-18, AC-19

## Acceptance criteria coverage

Every criterion from AC-1 to AC-19 has at least one step above. Each step names the ones it covers.
