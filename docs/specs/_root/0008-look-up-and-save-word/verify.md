# Verify: Look up and save a word · spec 0008 · updated 2026-12-26
_Steps derived from spec 0008 acceptance criteria. `/check verify` runs these; `/test` locks the durable ones. They cover slices 1 and 2, build plan tasks 1 to 9. Load the full dictionary first (`apps/api/README.md`, step 6)._

## UI / manual

Finding a word
- [ ] Open a deck → "Find a word" is above the new card form → AC-1
- [ ] Type "taberu" and press Enter, then use the **Find** button → one press sends one `SearchDictionary` request → AC-1
- [ ] Type `せかい` with a Japanese keyboard and confirm with Enter → the word is confirmed and nothing is sent. The next Enter searches → AC-1
- [ ] Search `食べる`, `たべる`, `タベル`, `ﾀﾍﾞﾙ`, "taberu" and " TABERU " → each finds `食べる` first → AC-2
- [ ] Search "asu" → `明日` read as `あす` comes first, before longer words that start with it. Search again → the same order → AC-3
- [ ] Search `し` → 20 words, and a message that suggests typing more → AC-4
- [ ] With a screen reader, search "sekai" → you hear how many words were found → AC-7
- [ ] On a slow network, search "sekai" and then "taberu" at once → only the words for "taberu" stay → AC-7

Choosing and saving
- [ ] Search `有り難う`, then `ありがとう` → the first suggests `有り難う`, the second suggests kana → AC-9
- [ ] Press **Use this word** on `食べる` → Front, Reading and Back hold `食べる`, `たべる` and `to eat`, focus is on **Add card**, and nothing is saved yet → AC-11
- [ ] Use a word whose suggestion is kana → Reading is empty → AC-11
- [ ] Use a word, then empty Front → "From the dictionary" goes away, and the card you add has no link → AC-13
- [ ] Use a word, change Back, add the card, then edit it → `dictionary_entry_id` in `cards` holds the entry number, also after the edit → AC-13
- [ ] Use a word, turn the network off, add it, turn it on and add it again → one card → AC-15

Credit and quality
- [ ] Look below the results → JMdict, EDRDG, the licence and the date of the data, and both links open → AC-18
- [ ] Search "taberu" on a 375px wide screen, in light and dark → no sideways scrolling, buttons at least 44px high, and text is easy to read → AC-21

## Backend

- [ ] `createCard` with `dictionaryEntryId: "5"`, then with "abc" → `BAD_USER_INPUT` for both, and no card → AC-15
- [ ] `searchDictionary` without a token → `UNAUTHENTICATED` → AC-19
- [ ] Load the file while you search in the app → searches keep working with the old words, and your cards are unchanged → AC-16
- [ ] Load a file cut in half, and then a text file → each is refused, and searches still work → AC-17 (the 90%, date and lock rules come with task 10)

## Where each value comes from

- [ ] In the network tab, search "sekai", then "sekai です" → the first is sent as `せかい`, the second as you typed it → AC-2
- [ ] Compare the date in the credit with `source_date` in `dictionary_source`, and with "JMdict created" in the file → the same day → AC-18
- [ ] Empty the dictionary tables of a throwaway database, then search → "No dictionary is loaded yet. You can still add cards by hand.", and not that the word doesn't exist → AC-6
- [ ] Use a word, make the save fail, remove the link by emptying Front, type the same texts and add → another `requestId` is sent → AC-15

## Slice 2: choose well and add many (build plan tasks 6 to 9)

Choosing
- [ ] Search `明日` → every writing shows its reading and notes, the first writing is chosen, and the first meaning that fits it is ticked → AC-8, AC-9
- [ ] Choose `明日` with `あす`, tick two meanings in reverse order, then **Use this word** → Reading is `あす`, and Back has one line for each meaning, in the order of the dictionary → AC-8, AC-11
- [ ] Untick every meaning, then **Use this word** → the form stays as it was, and a message asks for at least one → AC-8
- [ ] Search `かける` and press the button that shows more meanings → focus is on the first new one → AC-8, AC-21

Changing your mind
- [ ] Type a card by hand, use a word, then **Undo** → all three texts are back, without a link → AC-12
- [ ] Use a word, use another, then **Undo** → the first word is back, with its link → AC-12, AC-13
- [ ] Use a word, then edit any field → **Undo** goes away and the link stays → AC-12
- [ ] Use a word, **Remove link**, add the card → `dictionary_entry_id` is empty, and focus goes to Front → AC-13, AC-14

Adding many
- [ ] Find, use and add a word with only the keyboard → the search box is empty and has focus, ready for the next word → AC-14
- [ ] Add a card typed by hand while results show → the results and your choices stay, and focus goes to Front → AC-14

When the search can't help
- [ ] Search `食べました` → it suggests the dictionary form. **Add it by hand** puts `食べました` in Front, with focus there → AC-5
- [ ] Stop the API and search → you see why, and **Add it by hand**. Start it and press **Try again** → the words show → AC-6
- [ ] Empty the dictionary tables of a throwaway database, then search → it says that no dictionary is loaded, and you can still add by hand → AC-6

Words you already have (where `savedInDeckIds` and the deck names come from)
- [ ] Add a linked card, change its Front, and search the word again → "You have this word" still names the deck → AC-10
- [ ] Add `世間` by hand in a second deck, then search it → both decks are named, in the order of the deck list → AC-10
- [ ] Delete those cards, then search again → the line is gone → AC-10
- [ ] Sign in as another user and search the same word → nothing says that you have it → AC-10

## Left for later slices

The load rules (AC-17), the read only database user (AC-19), the About page (AC-18), the production times (AC-20) and the browser test (AC-22).
