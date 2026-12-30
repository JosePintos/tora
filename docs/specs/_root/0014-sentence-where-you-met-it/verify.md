# Verify: the sentence where you met it · spec 0014 · updated 2026-12-30

_Steps derived from spec 0014 acceptance criteria. `/check verify` runs these; `/test` locks the durable ones._

## UI / manual

- [x] On a deck page, press Tab from Front → Sentence, Reading, Back, in this order. The hint says "Where you met the word." → AC-1
- [x] Add 猫 with the sentence 猫が寝ている。 → the card is in the list without its sentence, and all four boxes are empty → AC-2, AC-7
- [x] Type a sentence, choose a word from the dictionary search, add to the sentence, then press Undo → the sentence stays each time, and Undo stays while you type it → AC-4
- [x] Add a dictionary word with a sentence and two kanji to learn → only the word has the sentence, and the edit form of a kanji card has no Sentence box → AC-2, AC-6
- [x] Edit 猫 → the box holds its sentence. Change it, save and open it again → the new one. Empty it and save → it is gone → AC-3
- [x] Paste 1,001 characters in the box and save → an error, nothing saved, and your text stays → AC-5
- [x] Open the edit form of a card in tab A. Add a sentence to that card in tab B. Change only the back in tab A and save → the sentence from tab B is still there → AC-10
- [x] Search the deck for a text that is only in a sentence → no card. The delete dialog and the Stories page don't show it → AC-7, AC-8
- [x] Study a card with a sentence → it is not on the page, then you show the answer, and it is under the back and above your stories → AC-9
- [x] Study a card without one → no empty space under the back → AC-9
- [x] At 375px, in light and dark, open the edit form and the answer of a card with a sentence of 1,000 characters without spaces → no sideways scrolling → AC-15

## Values and their sources

- [x] `updateCard` without `sentence`, with null, with an empty text and with a text → kept, kept, removed, replaced, and the reply holds the stored one → AC-3, AC-10
- [x] `updateCard` with a sentence on a kanji card → `BAD_USER_INPUT` → AC-6
- [x] `updateCard` with a sentence on another user's card → `NOT_FOUND` → AC-13
- [x] `createCard` twice with one `requestId` and two sentences → one card, with the first sentence → AC-12
- [x] A card from before the migration → `sentence` is null, and its schedule is the same → AC-11
- [x] Fail to add a card by going offline, then add it again with the same texts → one card. With another sentence → a new ID → AC-12

## Commands

- [x] From `apps/api`: `go test -p 1 ./...` → passes, with `postgres-test` running → AC-2, AC-3, AC-5, AC-6, AC-10 to AC-14
- [x] From the repo root: `pnpm --filter web test` → passes → AC-1 to AC-10, AC-12
- [x] From the repo root: `pnpm --filter web e2e` → passes → AC-1, AC-2, AC-7, AC-9, AC-15

## Acceptance criteria coverage

- Every criterion, AC-1 to AC-15, has at least one step above. AC-14 is covered only by a command: the cost tests in `router_hardening_test.go` and `router_dictionary_test.go`.
