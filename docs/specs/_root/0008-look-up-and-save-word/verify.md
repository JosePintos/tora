# Verify: Look up and save a word · spec 0008 · updated 2026-12-27
_Steps derived from spec 0008 acceptance criteria. `/check verify` runs these; `/test` locks the durable ones. They cover all four slices. Load the full dictionary first (`apps/api/README.md`, step 6)._

## UI / manual

Finding a word
- [x] Open a deck → "Find a word" is above the new card form → AC-1
- [x] Type "taberu" and press Enter, then use the **Find** button → one press sends one `SearchDictionary` request → AC-1
- [x] Type `せかい` with a Japanese keyboard and confirm with Enter → the word is confirmed and nothing is sent. The next Enter searches → AC-1
- [x] Search `食べる`, `たべる`, `タベル`, `ﾀﾍﾞﾙ`, "taberu" and " TABERU " → each finds `食べる` first → AC-2
- [x] Search "asu" → `明日` read as `あす` comes first, before longer words that start with it. Search again → the same order → AC-3
- [x] Search `し` → 20 words, and a message that suggests typing more → AC-4
- [ ] With a screen reader, search "sekai" → you hear how many words were found → AC-7
- [x] On a slow network, search "sekai" and then "taberu" at once → only the words for "taberu" stay → AC-7

Choosing and saving
- [x] Search `有り難う`, then `ありがとう` → the first suggests `有り難う`, the second suggests kana → AC-9
- [x] Press **Use this word** on `食べる` → Front, Reading and Back hold `食べる`, `たべる` and `to eat`, focus is on **Add card**, and nothing is saved yet → AC-11
- [x] Use a word whose suggestion is kana → Reading is empty → AC-11
- [x] Use a word, then empty Front → "From the dictionary" goes away, and the card you add has no link → AC-13
- [x] Use a word, change Back, add the card, then edit it → `dictionary_entry_id` in `cards` holds the entry number, also after the edit → AC-13
- [x] Use a word, turn the network off, add it, turn it on and add it again → one card → AC-15

Credit and quality
- [x] Look below the results → JMdict, EDRDG, the licence and the date of the data, and both links open → AC-18
- [x] Search "taberu" on a 375px wide screen, in light and dark → no sideways scrolling, buttons at least 44px high, and text is easy to read → AC-21

## Backend

- [x] `createCard` with `dictionaryEntryId: "5"`, then with "abc" → `BAD_USER_INPUT` for both, and no card → AC-15
- [x] `searchDictionary` without a token → `UNAUTHENTICATED` → AC-19
- [x] Load the file while you search in the app → searches keep working with the old words, and your cards are unchanged → AC-16
- [x] Load a file cut in half, and then a text file → each is refused, and searches still work → AC-17 (slice 3 below has the other rules)

## Where each value comes from

- [x] In the network tab, search "sekai", then "sekai です" → the first is sent as `せかい`, the second as you typed it → AC-2
- [x] Compare the date in the credit with `source_date` in `dictionary_source`, and with "JMdict created" in the file → the same day → AC-18
- [x] Empty the dictionary tables of a throwaway database, then search → "No dictionary is loaded yet. You can still add cards by hand.", and not that the word doesn't exist → AC-6
- [x] Use a word, make the save fail, remove the link by emptying Front, type the same texts and add → another `requestId` is sent → AC-15

## Slice 2: choose well and add many (build plan tasks 6 to 9)

Choosing
- [x] Search `明日` → every writing shows its reading and notes, the first writing is chosen, and the first meaning that fits it is ticked → AC-8, AC-9
- [x] Choose `明日` with `あす`, tick two meanings in reverse order, then **Use this word** → Reading is `あす`, and Back has one line for each meaning, in the order of the dictionary → AC-8, AC-11
- [x] Untick every meaning, then **Use this word** → the form stays as it was, and a message asks for at least one → AC-8
- [x] Search `かける` and press the button that shows more meanings → focus is on the first new one → AC-8, AC-21

Changing your mind
- [x] Type a card by hand, use a word, then **Undo** → all three texts are back, without a link → AC-12
- [x] Use a word, use another, then **Undo** → the first word is back, with its link → AC-12, AC-13
- [x] Use a word, then edit any field → **Undo** goes away and the link stays → AC-12
- [x] Use a word, **Remove link**, add the card → `dictionary_entry_id` is empty, and focus goes to Front → AC-13, AC-14

Adding many
- [x] Find, use and add a word with only the keyboard → the search box is empty and has focus, ready for the next word → AC-14
- [x] Add a card typed by hand while results show → the results and your choices stay, and focus goes to Front → AC-14

When the search can't help
- [x] Search `食べました` → it suggests the dictionary form. **Add it by hand** puts `食べました` in Front, with focus there → AC-5
- [x] Stop the API and search → you see why, and **Add it by hand**. Start it and press **Try again** → the words show → AC-6
- [x] Empty the dictionary tables of a throwaway database, then search → it says that no dictionary is loaded, and you can still add by hand → AC-6

Words you already have (where `savedInDeckIds` and the deck names come from)
- [x] Add a linked card, change its Front, and search the word again → "You have this word" still names the deck → AC-10
- [x] Add `世間` by hand in a second deck, then search it → both decks are named, in the order of the deck list → AC-10
- [x] Delete those cards, then search again → the line is gone → AC-10
- [x] Sign in as another user and search the same word → nothing says that you have it → AC-10

## Slice 3: safe to load, and credited (build plan tasks 10 to 13)

Loading. Run these from `apps/api`, on a throwaway database. Set `DATABASE_URL` for that one terminal.
- [x] Load `test/dictionary/JMdict_sample.xml` twice → both work, because the same date is fine → AC-16
- [x] Load a copy with an earlier date after "JMdict created" → refused, with both dates. With `-allow-smaller` it is still refused, and with `-allow-older` it loads → AC-17
- [x] Load a copy with only 5 of its words → refused, with both counts. With `-allow-older` it is still refused, and with `-allow-smaller` it loads → AC-17
- [x] Load a copy cut in half → refused → AC-17
- [x] After each refusal, read `source_date` in `dictionary_source` and count `dictionary_entries` → both are as before → AC-17
- [x] Start two loads of the full file at once → the second says "a load is already running" → AC-17

Credit and phone
- [x] Follow **About** at the bottom of Today, Decks, a deck and Study → the page credits JMdict and EDRDG, and every link opens → AC-18
- [x] Sign out → no footer, because only signed in pages have one → AC-18
- [x] Study on a 375 by 667 screen → the card, the rating buttons and the footer fit without scrolling → AC-21

Commands
- [x] `go test -p 1 ./internal/platform/dbadmin ./internal/dictionary/...`, from `apps/api` → passes. It signs in as `tora_app`, which reads the dictionary but can't change it → AC-16, AC-17, AC-19
- [x] `pnpm --filter web e2e` → passes, with a word found by romaji, saved with the keyboard, and "You have this word" → AC-18, AC-21, AC-22

## Slice 4: production (build plan tasks 14 to 16)

Run these around the release, from the root of the repository. The commands are in `infrastructure/README.md`, "Load the dictionary".

Before the release
- [ ] `terraform -chdir=infrastructure/production plan` → it adds the bucket, the endpoint, the outgoing rule and the operator's role, changes the operator in place, and destroys nothing → AC-16, AC-19
- [x] `go list -deps ./cmd/server`, from `apps/api` → nothing from `aws-sdk-go-v2`, so the API has no S3 library → AC-19

After the apply and the deploy
- [ ] Search a word before the first load → "No dictionary is loaded yet" → AC-6
- [ ] Upload the file and run `load_dictionary` → `sourceDate` is the date after "JMdict created" in the file, `entries` is about 219,000, and there is no `warning` → AC-16
- [ ] Run it again while you search on the site → searches keep working, and your cards are unchanged → AC-16
- [ ] Run it with a name that doesn't exist, and without a `file` → each fails with a message that says what to check, and searches still work → AC-17
- [ ] Start two loads at once, in two terminals → the second says "a load is already running" → AC-17
- [ ] Send `{"action":"load_dictionary","file":"x"}` to `tora-production-migrate` → refused, because only the operator has the private commands → AC-19
- [x] Open the file's address in the bucket in a private browser window → "Access Denied" → AC-19
- [x] In IAM, open the role `tora-production-functions` → it has no S3 right. `tora-production-operator` has only `s3:GetObject` on this bucket → AC-19
- [x] Run `measure_dictionary` → `searches` is 1000 and `p95Ms` is under 100. Write the reply in the table below → AC-20
- [ ] On the site, time 10 searches from Enter in the browser's performance tools, once the API is awake → at least 9 show results within 1 second → AC-20

| Measured in production | Value |
|---|---|
| Date of the data, entries and terms | 2026-12-27, 219,573 entries, 488,351 terms, none skipped |
| Seconds that the load took | 48 |
| Size of the tables, in bytes | 208,863,232 (about 209 MB), 2026-12-27 |
| p50, p95 and slowest search, in ms | 5.3, 14.1 and 75.9 (`し`), over 1,000 searches, 2026-12-27 |
| Browser searches within 1 second, of 10 | 10, timed by the owner, 2026-12-27 |

For comparison, on a laptop with the full dictionary (2026-12-27): p50 2.1 ms, p95 7.4 ms, slowest 129 ms for `し`, 418 MB after several loads.
