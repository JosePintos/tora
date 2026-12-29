# 0011. Write your stories

**Date**: 2026-12-28
**Status**: Accepted

## Summary

Each card gets a Stories page, where you write mnemonics (short texts that help you remember): one for the whole word, one for the meaning of each kanji, and one for each reading of a kanji. A story for a kanji is shared by all your words, so what you write for `間` as `けん` in `世間` is there again in `人間`. Tora finds the right story by turning the sound in a word back into its dictionary reading: `がみ` in `手紙` uses the story of `かみ`.

This spec covers scope feature 20. Showing stories in Study is feature 21.

## Requirements

**User stories**:
- As the learner, I want to write a story for a word, a kanji's meaning or one of its readings, so that I remember it better.
- As the learner, I want a kanji story to follow the kanji into every word, so that I write it once.
- As the learner, I want every story to be optional and private.

**Acceptance criteria**:

The right story
- **AC-1**: `間` can hold different stories for `けん`, `かん` and `あいだ`. The page of `世間` shows the one for `けん`, and `時間` the one for `かん`. One you save on the page of `世間` also shows on the page of `人間`.
- **AC-2**: A changed sound uses the story of its dictionary reading. `手紙` uses `かみ` for `紙`, `日曜日` uses `にち` and `ひ` for `日`, and `一本` uses `いち` and `ほん`. The page says how the reading sounds here, when that differs.
- **AC-3**: A reading with an ending uses the part that belongs to the kanji. `食べる` uses `た` for `食`, and `受ける` and `受付` both use `う` for `受`.
- **AC-4**: This also works for a word you saved before this feature, and for a typed card, if the front and reading can be split.
- **AC-5**: `今日`, which can't be split, shows the story for the word and a meaning story for `今` and `日`, and no readings.

The page
- **AC-6**: Every card has a Stories page at its own address, which survives a reload. Each card in the list links to it. So does the message after you add a card, for that card.
- **AC-7**: Every card except a kanji card has a word story, also typed cards and old ones.
- **AC-8**: The page of a kanji card has the meaning story, the story for the reading on the card, and any other reading of that kanji you have a story for. It has no word story.
- **AC-9**: Each kanji shows up to three dictionary meanings, and the page credits KANJIDIC2 with its date. One line says that kanji stories are shared by all your words with the same kanji and reading.
- **AC-10**: Every story is optional. An empty one shows only a button to write it.

Saving
- **AC-11**: Each story saves by itself. A save that fails keeps your text, shows the error next to it, and leaves the other stories alone. One exception: if your session has expired, the sign in form replaces the page and the text is lost.
- **AC-12**: A story is plain text with its line breaks, at most 1,000 characters. Saving an empty one removes it, and removing it again is no error.
- **AC-13**: If you change one story in two places, the last save wins.
- **AC-14**: Leaving the page with changed text that isn't saved asks first, inside the app and on a reload or a closed tab. Text you didn't change never asks.

Rules
- **AC-15**: Only you can see or change your stories. A card of another user answers like a missing one.
- **AC-16**: The API saves a kanji story only for a kanji and reading that the page of that card shows. It refuses `がみ` for `紙`, and a word story on a kanji card.
- **AC-17**: Deleting a card deletes its word story. Kanji stories stay, also when you delete the kanji card.
- **AC-18**: While no kanji data is loaded, the page shows the word story, the meaning stories without dictionary meanings, and no credit. On a kanji card, readings that already have a story show too.

Quality
- **AC-19**: The page meets spec 0006, AC-18 (375px wide, controls 44px high, WCAG 2.2 AA in light and dark). The browser test writes a word story and a kanji story using only the keyboard, and finds the kanji story again in another word.

**Out of scope**: stories in Study (feature 21), a page for each kanji and a list of words that share one (feature 22), correcting the reading of a kanji in a saved word, sharing stories, formatted text, pictures, stories in search, and a sign in the list that a card has stories.

## Decision

**Chosen option**: Option 1: a new `story` context, with the dictionary reading worked out when the page opens.

**Implementation skills**: `playwright-best-practices` (`currents-dev/playwright-best-practices-skill`, `.claude/skills/playwright-best-practices/`), only for the browser test · `react-router-data-mode` (`remix-run/agent-skills`, `.claude/skills/react-router-data-mode/`), only for blocking navigation. The conventions in `apps/web/AGENTS.md` override parts of both.

## Rationale

Reasoning and options: see [rationale.md](rationale.md).

## Feature design

### Files

| Place | Change |
|---|---|
| `apps/api/migrations/` | `000015`, the two story tables |
| `apps/api/internal/story/` | New context: `domain`, `application/{commands,ports,services}`, `infrastructure/{cardaccess,dictionaryaccess,persistence/postgres}` |
| `apps/api/internal/dictionary/` | `domain.BaseReading`, and `DictionaryService.ExplainWord` |
| `apps/api/internal/card/` | `CardService.GetOwnedWithKanji`, which adds the stored kanji readings to the card |
| `apps/api/sql/queries/` | New `stories.sql`, and one query for `card_kanji` in `cards.sql` |
| `apps/api/internal/interfaces/graphql/`, `platform/server/router.go`, `platform/bootstrap/` | Schema `story.graphqls`, resolvers, mapper, prices, wiring |
| `apps/web/src/api/stories.ts` | The query and the two mutations |
| `apps/web/src/screens/` | New `StoriesScreen` and `StoryEditor`. Changes in `CardRow`, `DeckNotice`, `DeckScreen` |
| `apps/web/src/routes.tsx` | The new address |

### Data model

One migration, only new tables. Every table that exists stays as it is.

| Table | Column | Type | Rules |
|---|---|---|---|
| `card_stories` | `card_id` | `UUID` | Primary key, foreign key to `cards`, `ON DELETE CASCADE` |
| | `story` | `TEXT` | Required, not empty |
| | `updated_at` | `TIMESTAMPTZ` | Required |
| `kanji_stories` | `user_id` | `UUID` | Required, foreign key to `users`, `ON DELETE CASCADE` |
| | `kanji` | `TEXT` | Required, one character |
| | `reading` | `TEXT` | Required. The dictionary reading in hiragana, such as `かみ`. Without one, the sound itself. Empty means the meaning story |
| | `story` | `TEXT` | Required, not empty |
| | `updated_at` | `TIMESTAMPTZ` | Required |

- The primary key of `kanji_stories` is `user_id`, `kanji`, `reading`. It also serves the only read, by user and kanji.
- A card has at most one word story. Its owner is the owner of the card's deck, so the table needs no user.
- `kanji_stories` points to no card and no `dictionary_*` table. Stories outlive cards, and a load replaces every dictionary row.
- No row means no story. An empty text is never stored.

### From a sound to its dictionary reading

`domain.BaseReading(kanji Kanji, sound string) string` is a pure function in the dictionary context, next to `SplitReading`. It answers which listed reading a sound comes from.

1. Turn the sound into hiragana.
2. Go through the readings in the order of the file, the on'yomi first and then the kun'yomi. The **base** of an on'yomi is the whole reading. The base of a kun'yomi is the part before its dot. Both are in hiragana, without any `-`.
3. For each reading, take the same forms and costs as `SplitReading`: the reading, a kun'yomi with its ending, the noun form of a verb, and the sound changes. Allow every sound change, because the place in the word isn't known here.
4. The lowest cost wins. If two share it, the one that comes first in the file wins. So `いっ` is `いち` and not `いつ`.
5. A kun'yomi written as an ending (`-び`) whose base is a voiced form of another kun'yomi's base (`ひ`) has that other base. Without this rule, `日曜日` would use a story for `び`.
6. If nothing matches, the base is the sound itself. That happens with a reading you corrected, and with a word of one kanji, whose sound is whatever the kana leave over: `父` in `お父さん` is `とう`. Such a sound has a story of its own.

| Kanji and sound | From KANJIDIC2 | Base |
|---|---|---|
| `紙` `がみ` | かみ | `かみ` |
| `食` `た` | た.べる | `た` |
| `受` `うけ` | う.ける | `う` |
| `間` `げん` | ケン | `けん` |
| `一` `いっ` | イチ, イツ | `いち` |
| `日` `び` | ひ, -び | `ひ` |
| `本` `ぽん` | ホン | `ほん` |

Share the code for forms and sound changes with `SplitReading`, but don't change what `SplitReading` returns.

### What the page of a card has

`DictionaryService.ExplainWord(ctx, front, reading string, sounds []domain.Part)` returns the date of the kanji data, and for each different kanji of the front, in order: its first three meanings, and its base readings, each with the sounds it has here. It reads the date and the kanji in one read only transaction, as a search does.

1. **Too many kanji**: a front with more than 20 different kanji, such as a pasted text, gets only its word story.
2. **The sounds** are decided for each kanji. If the card has stored sounds for it (`card_kanji`), those count. If not, it gets the ones that `SplitReading` finds in the front and the reading, if it can. A kanji card has no stored ones, and its split is simply its reading. A new front already removes the stored sounds. A new reading keeps them, as spec 0010 decided.
3. A stored sound with anything but kana in it is left out.
4. **No kanji data**: no meanings and no readings. The kanji of the front are still listed, for their meaning stories.
5. Two sounds with the same base are one reading, such as `ひと` and `びと` in `人々`.
6. A base of more than 50 characters is left out. A card's reading may have 1,000, and a key that long doesn't fit in a Postgres index.

`StoryService` then adds your stories. For a kanji card it also adds each reading of that kanji that has a story, after the card's own one, sorted by their kana.

### API surface

| Operation | Key inputs | Key outputs | Auth | Key errors |
|---|---|---|---|---|
| `cardStories` (query) | `cardId` (required) | the card, its word story, its kanji with their stories | bearer, and you must own the card | `NOT_FOUND`, `BAD_USER_INPUT` (not an ID), `UNAUTHENTICATED` |
| `saveWordStory` (mutation) | `cardId`, `story` (required) | the stored text, or null | the same | the same, and `BAD_USER_INPUT` for the rules below |
| `saveKanjiStory` (mutation) | `cardId`, `kanji`, `story` (required), `reading` (optional) | the stored text, or null | the same | the same |

```graphql
"The stories you can write on the page of one card."
type CardStories {
    card: Card!
    "Null when there is none. Always null for a kanji card, which can't have one."
    wordStory: String
    "The kanji of the front, each one once, in order. Empty when it has more than 20."
    kanji: [KanjiStories!]!
    "The date of the kanji data (YYYY-MM-DD). Null when none is loaded."
    kanjiSourceDate: String
}

type KanjiStories {
    kanji: String!
    "From the dictionary, the first three at most."
    meanings: [String!]!
    meaningStory: String
    "Empty when Tora can't tell how the kanji sounds in the front."
    readings: [ReadingStory!]!
}

type ReadingStory {
    "The reading that the story belongs to, in hiragana, such as かみ. From the dictionary, or the sound itself if the dictionary doesn't list it."
    reading: String!
    "How it sounds in this front, such as がみ. Empty for a reading that the front doesn't use."
    sounds: [String!]!
    story: String
}

input SaveWordStoryInput {
    cardId: ID!
    "At most 1,000 characters. Empty, or only spaces: the story is removed."
    story: String!
}

input SaveKanjiStoryInput {
    "The card whose page you write on. The story is for all your cards with this kanji."
    cardId: ID!
    kanji: String!
    "A reading as cardStories returns it. Left out or null: the story is about the meaning."
    reading: String
    "At most 1,000 characters. Empty, or only spaces: the story is removed."
    story: String!
}

extend type Query { cardStories(cardId: ID!): CardStories! }
extend type Mutation {
    "Returns the story as it is stored now, or null if it was removed."
    saveWordStory(input: SaveWordStoryInput!): String
    "Returns the story as it is stored now, or null if it was removed."
    saveKanjiStory(input: SaveKanjiStoryInput!): String
}
```

**Rules of a save.** Each failure is `BAD_USER_INPUT` and changes nothing:
- Trim the text. It has at most 1,000 characters, counted as on a card, and no null character, which Postgres refuses.
- Check the text first, then the card, then the rest.
- A kanji card takes no word story.
- `kanji` must be in the front of the card. An empty `reading` is refused: only null means the meaning.
- To store a story, `cardStories` must return that kanji now, and that `reading` if you send one. A front with more than 20 kanji therefore takes none. If the page changed since you opened it, the message says to load it again.
- To remove a story, the kanji must be in the front, but the reading may be any. So a repeated removal is safe after its box is gone.

**Saving** is one statement: `INSERT ... ON CONFLICT ... DO UPDATE`, or `DELETE`. A repeat gives the same result, so it needs no request ID. If the card is deleted between the check and the insert of a word story, the foreign key fails, and the repository turns that into "card not found". A kanji story is saved then, which does no harm, because it doesn't belong to the card.

**The card in `cardStories`** comes from `CardService.GetOwned` in the resolver, so the story context doesn't carry the texts it doesn't need. That costs two small extra queries.

**Prices**: `StoriesCost = 100`, a fixed price for each of the three operations on top of its fields, because each one runs several queries. `CardStories.kanji` costs its children times 10, like `DictionarySearch.kanji`. `readings` counts as one item. Without this, about 500 copies of `cardStories` would fit in one request. Extend the cost tests.

### Ports of the story context

| Port | Method | Adapter calls |
|---|---|---|
| `CardAccess` | `Card(ctx, userID, cardID)`: front, reading, whether it is a kanji card, stored sounds | `CardService.GetOwnedWithKanji`, and turns its error into `story` "card not found" |
| `DictionaryAccess` | `Explain(ctx, card)` | `DictionaryService.ExplainWord` |
| `StoryRepository` | Read the stories of a card and of a list of kanji, save, remove | sqlc |
| `Clock` | `Now()` | `platform/clock` |

### The page

**Design source**: the existing Paper style, from `tokens.css`, `Button`, `ButtonLink`, `CardText` and `Field.module.css`. No new library.

**Address**: `/cards/:cardId/stories`. The CloudFront rule already serves the app there. The link back goes to `/decks/:deckId`, from the card.

```text
← Back to the deck
Stories for 手紙
てがみ · letter

The word
  Hands fold the paper, and it is a letter.      [ Edit ]

Its kanji
These stories are shared by all your words with the same kanji and reading.

 手   hand
      Meaning   [ Write a story ]
      て        [ Write a story ]
 紙   paper
      Meaning   A thread that ...                [ Edit ]
      かみ, here がみ   [ Write a story ]

Kanji: KANJIDIC2 by EDRDG, CC BY-SA 4.0, 2026-12-28.
```

- **Headings**: `h1` for the page, `h2` for the word and for the kanji, `h3` for each kanji. A front without kanji has no kanji part. A kanji card has no word part, and says "in 世間" under its title.
- **Each story** is text with **Edit**, or only **Write a story**. The full name of a button says what it is for: "Write a story for 紙 as かみ".
- **Editing** opens a labelled text box with **Save** and **Cancel**, and the hint "At most 1,000 characters. Empty it to remove the story." The text box gets focus. Several can be open at once.
- **After Save or Cancel**, focus goes back to the button of that story, unless you moved it elsewhere. If the reading left the page because you removed its story, focus goes to the heading of the kanji. A live region says "Saved." or "Removed.".
- **Keys**: Ctrl+Enter or Cmd+Enter sends, Enter adds a line, and nothing sends while a Japanese keyboard composes. Take these rules from `CardForm`, moved to a shared place, not copied. A held Enter follows `ignoreHeldEnter`.
- **While a save runs**, the text box is read only, **Save** and **Cancel** have `aria-disabled` and do nothing, and the keys don't send again. `CardForm` works the same way.
- **Cancel** drops your text without asking, as in the card forms.
- **An open box stays**, with your text, whatever the page loads behind it. Its kanji and reading keep showing even if the new data no longer has them, or says that the card is gone. They go away when you close the box.
- **Leaving**: one `useBlocker` for the whole page, and a `beforeunload` listener only while there is something to lose. "Changed" compares the trimmed text with the one the box opened with. The dialog says "Leave without saving?", with **Stay** first, so it has focus, and **Leave**. Use the browser's own modal dialog, as `DeleteCardDialog` does. While a save runs, the text still counts as not saved.
- **Sign out and an expired session don't ask.** They replace the page without changing the address. Sign out is your own choice, and the session lasts 24 hours.
- **After a save**, write the returned text into the page's own data, and fetch that page again behind it. Remove every other stored `cardStories` result, because a kanji story shows on other pages too. The cache shows old data first, so without this you could open a box with old text and save it over the new story. The helper `refresh` matches only a whole key, so it can't do this. Editing or deleting a card removes the stored result of that card.
- **Unknown card**, not yours, or not an ID: the "Page not found" page, but never while a box is open. If the card disappears while you write, keep the text and say that the card was deleted.
- **Loading and errors** look and work as on the deck page, with a button to try again.
- **Stories have no language mark**, like the back of a card, because they usually mix two languages. Headings with kanji or kana have `lang="ja"` on that part.
- **In the card list**, each card has a link **Stories** next to **Edit** and **Delete**, named "Stories for 手紙 (letter)".
- **In the message** after adding a card, the link "Write its stories" is a sibling of the text. Its full name is "Write its stories for 手紙". The visible text of `DeckNotice` is hidden from screen readers, and a link must not be inside it. Focus stays where it goes today. `CardNotice` gets the ID of the card.

### Value sourcing

| Action | Value produced or displayed | Source |
|---|---|---|
| `cardStories` | Whose stories | The user in the token, never the input |
| `cardStories` | `card` | `CardService.GetOwned` |
| `cardStories` | `wordStory` | `card_stories.story` of the card. No row: null |
| `cardStories` | Which kanji | The front, with `dictionary.KanjiIn`. `々` adds none |
| `cardStories` | `meanings` | The first three in `dictionary_kanji.content` |
| `cardStories` | `sounds` | For each kanji: `card_kanji.reading`, or else `SplitReading` of front and reading. In hiragana, in the order of the front |
| `cardStories` | `reading` | `BaseReading` of each sound. On a kanji card also `kanji_stories.reading` |
| `cardStories` | `meaningStory`, `story` | `kanji_stories.story` for user, kanji and reading. The meaning has an empty reading |
| `cardStories` | `kanjiSourceDate` | `dictionary_kanji_source.source_date`. No row: null |
| Page | The line under the title | `card.reading` and `card.back`. Without a reading, only the back. A long back is cut after 3 lines by CSS |
| Page | "in 世間" on a kanji card | `card.inWord` |
| Page | Order of readings and sounds | Where each first appears in the front. `日曜日`: `にち`, then `ひ` |
| Page | "here がみ" | `sounds`, only those that differ from `reading` |
| Page | Whether it is a kanji card | `card.inWord` isn't null |
| Page | Address of the link back | `card.deckId` |
| Save | `updated_at` | The `Clock` port |
| Save | Text on the page after a save | The reply of the mutation |
| Message | Address of "Write its stories" | The ID that `createCard` returns, which is the word's card |

### Key invariants

- One learner has at most one story for each kanji and reading, and a card at most one story. The primary keys enforce it.
- Every stored reading is one that `BaseReading` returned, or empty for the meaning.
- A stored story is never empty.
- Saving a story never changes a card, its schedule or its reviews.
- The story context reads cards and the dictionary only through its ports. Neither of them knows about stories.

### Security model

- Each resolver starts with `auth.UserIDFromContext`. `kanji_stories.user_id` comes only from there.
- Card ownership is checked before any story is read or written, and another user's card gives the same `NOT_FOUND` as a missing one (this prevents IDOR, reaching someone's data by trying IDs).
- Stories show as text, never as HTML.
- Stories are private notes. Don't log them, also not in errors.
- No regulated data is involved.

### Critical test scenarios

`BaseReading`, with a table of real kanji:
- Every row of the table above, a sound that no reading matches, and katakana, verifies **AC-2**, **AC-3**

Service, with fakes:
- Stored sounds win over a split, for each kanji. One without them gets its sound from the split. `今日` gives meanings only. No kanji data gives neither, verifies **AC-4**, **AC-5**, **AC-18**
- A front with 21 kanji gives only the word story. A reading of 51 characters gives no box, verifies **AC-7**, **AC-16**
- `がみ` for `紙`, an empty reading, a kanji that isn't in the front, a word story on a kanji card, 1,001 characters and a null character are all refused, and nothing is saved, verifies **AC-12**, **AC-16**
- Removing twice works, also after the reading left the page, verifies **AC-12**

Against a real Postgres:
- Save, change and remove both kinds. Save the same key twice at the same moment: one row and no error, verifies **AC-12**, **AC-13**
- Delete a word: its story is gone, and the kanji stories stay. Delete a kanji card: its stories stay, verifies **AC-17**
- A word story for a card that was just deleted gives "card not found", verifies **AC-15**

API:
- The stories of `世間`, `時間` and `人間` as in AC-1, over HTTP, verifies **AC-1**
- Another user sees none of your stories for the same kanji. All three operations are in `assertHidden`. No token gives `UNAUTHENTICATED`, verifies **AC-15**
- Many copies of each operation in one request are refused, verifies **AC-15**

Web:
- Save `けん` on the page of `世間`, then open `人間`, which was open before: it never shows the old story, verifies **AC-1**, **AC-13**
- New data without the reading, or `NOT_FOUND`, arrives while its box is open: the box and the text stay, verifies **AC-11**, **AC-14**
- Two boxes open and one save fails: its text and error stay, and the other box is untouched, verifies **AC-11**
- Changed text asks on a link and on Back. Unchanged text, a saved one and a cancelled one don't, verifies **AC-14**
- A kanji card, a word without kanji, `今日`, no kanji data and an unknown card, verifies **AC-5**, **AC-8**, **AC-10**, **AC-18**
- The link in the message goes to the word's card, not to one of its kanji, verifies **AC-6**

Browser test: write both kinds by keyboard, find the kanji story in another word, 375px, accessibility and the credit, verifies **AC-9**, **AC-19**.

## Build plan

The order follows Tracer Bullet: first one word story from the page to the database, then the kanji.

**Slice 1: a story for a word**
1. [x] Add migration `000015` with both tables, and `stories.sql`, satisfies **AC-12**, **AC-17**
2. [x] Add the `story` context with the word story: text rules, ports, card adapter, repository and wiring, satisfies **AC-7**, **AC-12**, **AC-13**, **AC-15**, **AC-17**
3. [x] Add `cardStories` with `card` and `wordStory`, `saveWordStory`, the prices and the ownership tests, satisfies **AC-15**, **AC-16**
4. [x] Add the page with the word story, its editor, and the link in the card list, satisfies **AC-6**, **AC-10**, **AC-11**, **AC-12**

**Slice 2: stories for its kanji**

5. [x] Add `BaseReading`, with the table of real kanji, satisfies **AC-2**, **AC-3**
6. [x] Add `ExplainWord` and `GetOwnedWithKanji`, satisfies **AC-4**, **AC-5**, **AC-18**
7. [x] Add the kanji to `cardStories`, and `saveKanjiStory` with its rules, satisfies **AC-1**, **AC-2**, **AC-8**, **AC-16**, **AC-17**
8. [x] Show the kanji on the page, with meanings, the sound here, the line about sharing, and the credit, satisfies **AC-1**, **AC-2**, **AC-5**, **AC-8**, **AC-9**, **AC-10**, **AC-18**

**Slice 3: comfortable and proven**

9. [x] Ask before leaving with changed text, satisfies **AC-14**
10. [x] Add the link in the message after adding a card, satisfies **AC-6**
11. [x] Extend the browser test, satisfies **AC-1**, **AC-9**, **AC-19**
12. [x] Update `docs/domain.md` (a story belongs to the dictionary reading, not to the exact sound) and `docs/known-gaps.md` (you can't correct the reading of a kanji in a saved word, and "There are no stories" is no longer true), satisfies **AC-2**

**Release**: an ordinary deploy. The migration only adds tables, so the API version before works with it. To go back, revert the code but keep the migration files, as in spec 0010.

## Consequences

**Positive**:
- You write a story for a kanji once, and it follows the kanji into every word, also into words you saved long ago.
- Nothing about readings is stored twice, so a better `BaseReading` helps all your words at once.
- Features 21 and 22 get a context of their own to build on.

**Negative / tradeoffs**:
- One more set of dictionary rules is yours to maintain: `BaseReading` can pick a reading you wouldn't.
- If a dictionary update or a changed rule gives a sound another base, its story stops showing in the word. It isn't lost, and the page of the kanji card still shows it.
- The rule about endings follows the dictionary, not your ear. `話` alone (`はなし`) and `話す` (`はな`) have different stories, because KANJIDIC2 lists `はなし` as a reading of its own.
- If Tora split a saved word wrongly, you can't correct it. You can delete the card and add it again, which loses its schedule.
- Changing only the reading of a word keeps the stored sounds of its kanji, so the page can show the old ones. Removing them would also hide the word from feature 22.
- Some shortened sounds are readings of their own in KANJIDIC2, such as `ジュッ` for `十`, so they keep a story apart from `じゅう`. Others, such as `がっ` in `学校`, use the full reading.
- Changing the front of a card keeps its word story, which may then describe the old word.
- Opening the page runs about ten small queries, and each save checks the page again.
- An expired session loses text you haven't saved.

**Neutral**:
- Stories of a kanji whose cards you deleted stay in the database until you delete your user. They show again when you add a word with that kanji.
- Study doesn't show stories yet. Until feature 21, the page is the only place.

## Follow-up

- [ ] When feature 21 is designed, decide how Study gets the stories of 50 cards at once. `BaseReading` and `SplitReading` are pure, so one query for all kanji is possible. A full page of cards already costs the whole query limit
- [ ] When feature 22 is designed, link its kanji page and the Stories page to each other
- [ ] After the build, `/sync` adds the `story` context to the list in `AGENTS.md`
