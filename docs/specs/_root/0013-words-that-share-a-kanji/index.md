# 0013. Words that share a kanji

**Date**: 2026-12-29
**Status**: Accepted

## Summary

Each kanji gets a page of its own. It shows what the kanji means, its readings, your stories, and your own words that use it, grouped by the reading it has in each. A second page lists all your kanji, and the header links to it. Both pages only read what is already stored, so no table changes: the API gets two new queries, and the story context (the part of the API that knows stories, readings and what you have learned) puts them together.

This spec covers scope feature 22. It builds on [spec 0010](../0010-kanji-before-words/index.md) (kanji and their readings), [spec 0011](../0011-write-your-stories/index.md) (stories) and [spec 0012](../0012-stories-while-you-study/index.md) (what counts as learned), and changes no rule of them.

## Requirements

**User stories**:
- As the learner, I want to see which of my words share a kanji, so that each new word helps me remember the others.
- As the learner, I want them grouped by reading, so that I see when a kanji sounds like けん and when like かん.
- As the learner, I want one list of all my kanji, so that I can find one without remembering a word that has it.

**Acceptance criteria**:

The page of a kanji
- **AC-1**: `/kanji/間` shows the kanji, up to three meanings, and one line with all its on'yomi and kun'yomi from the dictionary. A kun'yomi shows the part written in kana in brackets, such as `た(べる)`. The address survives a reload.
- **AC-2**: It lists each of your cards whose front has the kanji, also typed and old ones, and never a kanji card. A word that is a card in two decks has two rows.
- **AC-3**: The words are grouped by the dictionary reading that the kanji has in them. `世間` is under `けん` and `時間` under `かん`. `人間` is under `けん` too, and says "here げん". A word that uses the kanji with two readings, such as `日曜日`, is under both.
- **AC-4**: The reading with the most words comes first. Ties follow the order of the dictionary, and then the kana. Inside a group, the newest word comes first.
- **AC-5**: Words where Tora can't tell the reading, such as `今日`, are in a last group that says so.
- **AC-6**: Each word shows its front, its reading, its back and a link to its Stories page.
- **AC-7**: Your story for the meaning shows under the meanings, and each reading's story under its title. A reading that has a story but no words shows too, and says that none of your words use it.
- **AC-8**: One line says whether you have learned the kanji, are learning it, or have no card for it. "Learned" follows spec 0012, AC-6. With a kanji card, the link "Stories on its kanji card" opens that card's Stories page. When at least one word is under a reading, with or without a kanji card, a line says: "To write the first story for a reading, use the Stories link of a word with that reading."
- **AC-9**: A kanji that none of your words use still has a page, with "None of your words use it." Anything else without a dot, such as `/kanji/abc` or `/kanji/々`, says "Page not found".
- **AC-10**: The page has at most your 200 newest words with the kanji. If there are more, it says that older ones aren't shown.

The list of all your kanji
- **AC-11**: `/kanji` lists every kanji on the front of your cards, and those you marked "I know it". They are in three parts: learning, learned, and without a card. A part without kanji doesn't show.
- **AC-12**: Each kanji shows its first meaning and how many of your cards use it as part of a word, and links to its page. A word that has the kanji twice counts once. Inside a part, the kanji with the most words come first. Ties follow the age of the first word with it, oldest first.
- **AC-13**: Without any kanji, the page says so and links to your decks.

Ways in
- **AC-14**: The header has "Kanji", between Decks and Study. The title of each kanji on a Stories page links to its page. So does a "Kanji" link on the row of each kanji card in a deck.

Rules and quality
- **AC-15**: Both pages show only your own cards, stories and progress. Without a token, both queries answer `UNAUTHENTICATED`.
- **AC-16**: While no kanji data is loaded, both pages work without meanings, readings or credit. The words are in one group, "Your words". With data, both pages credit KANJIDIC2 with its date.
- **AC-17**: The Stories page and the page of a kanji never disagree about the reading of a kanji in a word.
- **AC-18**: The number of database queries doesn't grow with the number of words or kanji.
- **AC-19**: After you save a story, or add, change or delete a card, both pages show the change when you open them, and never the old text first.
- **AC-20**: Both pages meet spec 0006, AC-18 (375px wide, controls 44px high, WCAG 2.2 AA in light and dark). The browser test goes from a word to its kanji, to another word and back to the list, using only the keyboard.

**Out of scope**: writing a story on the page of a kanji, a link from Study, words from the dictionary that you haven't saved, searching or filtering the list, stroke order, correcting the reading of a kanji in a saved word, and a new kanji card from this page.

## Decision

**Chosen option**: Option 1: two read only queries in the story context, with the readings worked out when the page opens.

**Implementation skills**: `playwright-best-practices` (`currents-dev/playwright-best-practices-skill`, `.claude/skills/playwright-best-practices/`), only for the browser test. The conventions in `apps/web/AGENTS.md` override parts of it.

## Rationale

Reasoning and options: see [rationale.md](rationale.md).

## Feature design

### Files

| Place | Change |
|---|---|
| `apps/api/sql/queries/cards.sql` | Four queries, below |
| `apps/api/internal/card/` | `CardService.WordsWithKanji` and `CardService.KanjiInUse`, with their repository methods, and a pure function in `domain` that counts kanji over fronts |
| `apps/api/internal/dictionary/` | `DictionaryService.ExplainKanji` and `KanjiMeanings`, and the readings as text in `domain` |
| `apps/api/internal/story/` | `domain/kanji_page.go` (grouping, order, progress), more methods on `CardAccess` and `DictionaryAccess` with their adapters, and `StoryService.ReadKanji` and `ListKanji` |
| `apps/api/internal/interfaces/graphql/`, `platform/server/router.go` | New `kanji.graphqls`, resolvers, mapper and prices |
| `apps/web/src/api/kanji.ts` | The two queries, their hooks, and `forgetKanjiPages` |
| `apps/web/src/screens/` | New `KanjiScreen` and `KanjiListScreen`. Changes in `StoriesScreen` and `CardRow` |
| `apps/web/src/routes.tsx`, `layout/Header.tsx` | Two addresses and one link |

### Data model

No migration. Everything is worked out from what is stored:

| Table | What it says |
|---|---|
| `cards`, through `decks.owner_id` | Your words: `kanji_word = ''`, and the front has the kanji |
| `card_kanji` | How a kanji sounds in a word, if the word was saved with its kanji |
| `learner_kanji` | Your kanji card, or null for "I know it" |
| `card_schedules` | Whether that kanji card is in `review` |
| `kanji_stories` | Your stories |
| `dictionary_kanji`, `dictionary_kanji_source` | Meanings, readings and their date |

No new index. The words are found by reading the cards of your own decks through `idx_cards_deck_id`, as the search of saved words does. An index on `card_kanji(kanji)`, which spec 0010 left open, would miss typed and old cards.

```sql
-- name: ListCardsWithKanji :many
SELECT * FROM cards
WHERE deck_id = ANY(@deck_ids::uuid[]) AND kanji_word = '' AND strpos(front, @kanji::text) > 0
ORDER BY created_at DESC, id DESC
LIMIT @max_rows::int;

-- name: ListReadingsOfKanji :many
SELECT card_id, reading FROM card_kanji
WHERE card_id = ANY(@card_ids::uuid[]) AND kanji = @kanji
ORDER BY card_id, position;

-- name: ListWordFronts :many
SELECT front FROM cards
WHERE deck_id = ANY(@deck_ids::uuid[]) AND kanji_word = ''
ORDER BY created_at, id;

-- name: ListAllLearnerKanji :many
SELECT kanji, card_id FROM learner_kanji WHERE user_id = $1;
```

### Progress of a kanji

| `learner_kanji` | Kanji card | Progress | The page says |
|---|---|---|---|
| No row | | `NO_CARD` | "You have no kanji card for it." |
| Row without a card | | `LEARNED` | "You have learned it." |
| Row with a card | in `review` | `LEARNED` | "You have learned it." |
| Row with a card | any other state, or never answered | `LEARNING` | "You are learning it." |

This is `OwnedKanji.isLearned` from spec 0012, with one more answer for a missing row. Don't write the rule a second time. A card that you typed with only `水` on it is a word, not a kanji card.

### API surface

| Operation | Key inputs | Key outputs | Auth | Key errors |
|---|---|---|---|---|
| `kanjiPage` (query) | `kanji` (required) | meanings, readings, stories, progress, your words | bearer | `BAD_USER_INPUT` (not exactly one kanji), `UNAUTHENTICATED` |
| `myKanji` (query) | none | all your kanji, in order | bearer | `UNAUTHENTICATED` |

```graphql
type KanjiPage {
    kanji: String!
    "From the dictionary, the first three at most."
    meanings: [String!]!
    "In katakana, in the order of the dictionary."
    onReadings: [String!]!
    "In hiragana. The part that is written in kana is in brackets: た(べる)."
    kunReadings: [String!]!
    "The date of the kanji data (YYYY-MM-DD). Null when none is loaded: then every word is in otherWords."
    kanjiSourceDate: String
    progress: KanjiProgress!
    "The user's kanji card. Null when they have none, also for a kanji that they said they know."
    kanjiCardId: ID
    meaningStory: String
    "The readings that the user's words use or that have a story, most words first."
    readings: [KanjiPageReading!]!
    "Words where Tora can't tell how the kanji sounds, newest first."
    otherWords: [KanjiWord!]!
    "Whether the user has more words with the kanji than the 200 newest, which are the ones here."
    hasMore: Boolean!
}

type KanjiPageReading {
    "The dictionary reading in hiragana, as in ReadingStory."
    reading: String!
    story: String
    "Newest first. Empty for a reading that only has a story."
    words: [KanjiWord!]!
}

"One of the user's cards that has the kanji in its front. Never a kanji card."
type KanjiWord {
    cardId: ID!
    front: String!
    reading: String
    back: String!
    "How the kanji sounds in this word for this reading, such as げん. Empty in otherWords."
    sounds: [String!]!
}

"Where the user is with a kanji."
enum KanjiProgress {
    "They have a kanji card that isn't in the REVIEW state."
    LEARNING
    "Their kanji card is in the REVIEW state, or they said that they know the kanji."
    LEARNED
    "They have no kanji card, and never said that they know it."
    NO_CARD
}

type MyKanji {
    "The date of the kanji data (YYYY-MM-DD). Null when none is loaded."
    kanjiSourceDate: String
    "Most words first."
    kanji: [MyKanjiItem!]!
}

type MyKanjiItem {
    kanji: String!
    "The first one in the dictionary. Null when it has none."
    meaning: String
    "How many of the user's cards have it in their front. Kanji cards don't count."
    wordCount: Int!
    progress: KanjiProgress!
}

extend type Query {
    "One kanji, with the authenticated user's stories and words for it."
    kanjiPage(kanji: String!): KanjiPage!
    "Every kanji in the authenticated user's cards, and those that they said they know."
    myKanji: MyKanji!
}
```

**Prices** (`router.go`). A new `KanjiCost` of 210 for each of the two, on top of their fields. Like `studyStats`, both read all of the user's cards, so with one field selected (`kanjiPage(kanji: "間") { hasMore }`, `myKanji { kanjiSourceDate }`) four copies fit in a request and five don't. `KanjiPage.readings`, `KanjiPageReading.words`, `KanjiPage.otherWords` and `MyKanji.kanji` use `listComplexity`. With all its fields, the page costs 789, so it fits once in the limit of 1,050 and not twice, and the list costs 251. The limit doesn't change.

### How the page of a kanji is put together

`StoryService.ReadKanji(ctx, userID, kanji)`:

1. Check that the text is exactly one kanji, and not `々`. Share the check that `Card.HasKanji` has. If not, return the new `ErrNotOneKanji` (`apperror.Invalid`). Nothing is read before this.
2. `CardAccess.WordsWithKanji` returns up to 200 words, newest first, each with its stored sounds for this kanji, and whether there are more. The card service gets the user's decks from `OwnedDeckIDs`, asks for 201 cards, and then reads the stored readings of all of them at once.
3. `DictionaryAccess.ExplainKanji` returns the meanings, the readings, and for each word the readings that the kanji has in it.
4. `StoryRepository.KanjiStories`, `CardAccess.LearnerKanji` and, only with a kanji card, `ReviewAccess.InReview`. All three exist.
5. A pure function in the domain groups and sorts.

The steps are separate reads, not one transaction. A card deleted in between leaves a row whose Stories page says that it was deleted.

**`DictionaryService.ExplainKanji(ctx, literal, words)`** is the batch form of `ExplainWord` for one kanji:

- It calls `FindKanji` **once**, for the kanji of the page and all kanji of the words that need a split. A word needs one if it has no stored sound for this kanji, the same condition as in `ExplainWord`. One call for each word would be an N+1 query (one query for the list, then one more for each row).
- Both methods must share the code that goes from a word to its readings: stored sounds first, then `SplitReading`, then `BaseReading`, with the same limits (20 different kanji, 50 characters). Move that part out of `ExplainWord` without changing its results. This is what keeps AC-17 true.
- A word with more than 20 different kanji has no readings, and goes to `otherWords`.
- It also returns the different base readings of the kanji in the order of the dictionary, which decides ties.
- **Readings as text**: remove any `-` and keep the script of the file, so on'yomi stay in katakana. Don't use `cleanReading`, which turns them into hiragana. In a kun'yomi, what follows the dot goes in brackets. Then drop repeats, because the file lists some twice, such as `て` and `て-`.

**Grouping**: one group for each reading that has a word or a story. Sort by number of words, then by place in the dictionary, then by kana for a reading that the dictionary doesn't list.

### How the list is put together

`StoryService.ListKanji(ctx, userID)`:

1. `CardAccess.KanjiInUse` returns each kanji with its number of words, and everything in `learner_kanji`. The card service reads the fronts of all your words, oldest first. A pure function counts the different kanji of each front, and remembers the order in which each first appeared. It uses the card domain's own `isKanji`, and skips `々`.
2. `ReviewAccess.InReview` for the kanji cards, in one query.
3. `DictionaryAccess.KanjiMeanings` for all of them, in one query.
4. Sort by number of words, then by first appearance. Kanji without words come last, sorted by the kanji itself.

The API returns one sorted list. The page divides it by `progress`, which keeps the order inside each part.

### The pages

**Design source**: the existing Paper style, from `tokens.css`, `Button`, `ButtonLink`, `CardText`, `Credit` and the layout of the Stories page. No new library.

```text
Tora   Today  Decks  Kanji  Study (3)            [Sign out]
-----------------------------------------------------------
← All your kanji

間
interval; space
On: カン、ケン   Kun: あいだ、ま、あい
You are learning it.
An interval you can walk through.          your meaning story
[ Stories on its kanji card ]
To write the first story for a reading, use the
Stories link of a word with that reading.

けん                                       2 words
The ken between two gates.
  人間  にんげん · here げん
  human being                              [ Stories ]
  世間  せけん
  society                                  [ Stories ]

かん                                       1 word
  時間  じかん
  time                                     [ Stories ]

Kanji: KANJIDIC2 by EDRDG, CC BY-SA 4.0, 2026-12-28.
```

```text
Your kanji

Learning
[ 間 interval, 3 words ]  [ 世 generation, 2 words ]

Learned
[ 人 person, 4 words ]

Without a card
[ 曜 weekday, 1 word ]
```

- **Addresses**: `kanji` and `kanji/:kanji` in `routes.tsx`. Build links with `encodeURIComponent`. Links in the app never have a dot, so the CloudFront rule needs no change. A typed `/kanji/a.b` is read as a file there and fails, like any other such address. Add both to `pageAddress.test.ts`, the second one encoded.
- **Page**: the `h1` is the kanji, with `lang="ja"`. The browser title is the kanji too. Each reading is an `h2`, and each list of words a `ul` with `role="list"`.
- **Key**: `KanjiScreen` uses the kanji as its `key`, as `StoriesScreen` does with the card.
- **"here げん"**: `sounds` that differ from the reading of the group.
- **A long back or story**: a back shows three lines at most, as on the Stories page. A story shows whole, with its line breaks, always as text, and wraps long words. It has no language mark.
- **Stories link of a word**: a `ButtonLink` "Stories", with the label `Stories for 世間 (society)` from `describe`.
- **Last group**: "Other words", with "Tora can't tell how 間 sounds in these." Without kanji data it is "Your words", without that line.
- **A reading with a story and no words**: "None of your words use this reading." If `hasMore`, say "None of these words use this reading." Without kanji data, say nothing, because Tora doesn't know.
- **No meanings**: "No meaning in the dictionary.", only when kanji data is loaded. Leave out the line of an empty kind of reading.
- **More than 200**: "These are your 200 newest words with 間. Older ones aren't shown."
- **The list**: one `h2` for each part, and a grid of links, each at least 44px high. The whole tile is the link, and its text is its name. Zero words reads "no words".
- **Empty list**: "You have no kanji yet. They come with the words you add.", with a link to the decks.
- **Header**: `NavLink` to `/kanji` with `end`, as Decks has. On a phone the header may wrap to one more line.
- **Stories page**: the link goes inside the `h3`, which keeps `data-kanji` and `tabIndex={-1}`, because focus goes there when a box closes. Leaving with changed text asks first, as any link there does.
- **Deck list**: on a kanji card, a `ButtonLink` "Kanji" with the label `Kanji page for 間 in 世間 (interval)`.
- **Where to write**: the kanji card's Stories page has a place only for the meaning, for its own reading, and for readings that already have a story. That is why the hint shows beside the link too. Without a word under a reading, the hint doesn't show, because no Stories link leads to a place for one.
- **Loading and errors**: "Loading…" with `aria-busy`, and `LoadError` with **Try again**. `BAD_USER_INPUT` shows the usual not found page, and isn't asked again when you come back to the tab.
- **Credit**: `Credit of="kanji"` at the end of both pages, only with a date.

**The cache**. The keys are `['kanji', kanji]` and `['myKanji']`, with the usual defaults. `forgetKanjiPages(client)` drops both kinds from the cache, or refreshes one that is on the screen, as `forgetOtherPages` does in `stories.ts`. Call it:
- where `useSaveStory` calls `forgetOtherPages`, after success and after an unsure failure;
- after every create, change or delete of a card in `cards.ts`, and when one turns out to be deleted. Also after a failed one, unless the API answered `BAD_USER_INPUT`, because it may have been saved with only its reply lost. The three mutations have no `onError` today.

A rating in Study doesn't call it. The page then shows the old progress for a moment, until its usual refresh arrives.

### Value sourcing

| Action | Value produced or displayed | Source |
|---|---|---|
| Both | Whose cards, stories and progress | The user in the token, never the input |
| `kanjiPage` | The kanji | The `kanji` input, after the check |
| `kanjiPage` | `meanings`, `onReadings`, `kunReadings` | `dictionary_kanji.content`. The first three meanings |
| Both | `kanjiSourceDate` | `dictionary_kanji_source.source_date`. No row: null |
| `kanjiPage` | Which words | `cards` of your decks with `kanji_word = ''` and the kanji in `front` |
| `kanjiPage` | Front, reading and back of a word | The columns of the card |
| `kanjiPage` | The reading and sounds of a word | `card_kanji`, or else `SplitReading` of the front and the reading, then `BaseReading` |
| `kanjiPage` | `meaningStory`, `story` | `kanji_stories` by user, kanji and reading. An empty reading is the meaning |
| `kanjiPage` | Order of the groups | Number of words among those returned, then the dictionary, then kana |
| `kanjiPage` | Order of the words | `cards.created_at`, newest first, then `id` |
| `kanjiPage` | `hasMore` | A 201st card was found |
| Both | `progress` | `learner_kanji.card_id` and `card_schedules.state`, by the table above |
| `kanjiPage` | `kanjiCardId` | `learner_kanji.card_id` |
| `myKanji` | Which kanji | The fronts of your words, and all your rows in `learner_kanji` |
| `myKanji` | `wordCount` | Your words that have the kanji at least once |
| `myKanji` | `meaning` | The first meaning in `dictionary_kanji.content` |
| `myKanji` | Ties in the order | The first word with the kanji, by `created_at` and `id` |
| Page | "2 words" beside a reading | The length of `words` |
| Page | The link to the kanji card | `kanjiCardId` |
| Page | The hint about the first story | Whether any reading has a word |

### Key invariants

- Both queries write nothing: no schedule, story, card or count changes.
- A word in the reply always belongs to a deck of the user in the token.
- The reading of a kanji in a word is decided in one place, for the Stories page and for this one.
- The rule for "learned" exists once, in the story domain.
- The story context reads cards, schedules and the dictionary only through its ports.

### Security model

- Both resolvers take the user from the token and refuse without one. Neither takes the ID of a card or a deck, so there is no ID to probe.
- The deck IDs for the SQL queries come only from `OwnedDeckIDs`. A test with two users proves AC-15.
- Any signed in user can ask for any kanji. That shows only dictionary data, which is public.
- Fronts, backs and stories show as text, never as HTML, and are never logged.
- The input is checked before any read, and goes to SQL only as a parameter.
- No regulated data is involved.

### Critical test scenarios

Domain and service, with fakes:
- Grouping: most words first, ties by the dictionary and then by kana, a word under two readings, a reading with only a story, and words without a reading, verifies **AC-3**, **AC-4**, **AC-5**, **AC-7**
- Each row of the progress table, verifies **AC-8**, **AC-11**
- Kana, two kanji, `々`, a letter and an empty text are refused, and nothing is read, verifies **AC-9**
- `ExplainKanji` and `ExplainWord` give the same readings for `世間`, `人間`, `時間`, `日曜日`, `人々`, `今日`, a stored sound that the learner corrected, and a front with 21 kanji, verifies **AC-17**
- `ExplainKanji` calls the repository once for 3 and for 200 words, verifies **AC-18**
- Readings as text: `カン` stays in katakana, `た.べる`, `-び`, and `て` beside `て-`, verifies **AC-1**
- Counting: a kanji twice in one front counts once, `々` never counts, and ties keep the oldest first, verifies **AC-12**

Against a real Postgres:
- `ListCardsWithKanji` leaves out kanji cards and other decks, sorts, and stops at the limit, verifies **AC-2**, **AC-10**, **AC-15**
- The stored readings of several cards come back in the order of each front, verifies **AC-3**

API, over HTTP with the real wiring:
- With typed `世間` and `時間` and a saved `人間`, `kanjiPage` for `間` has `けん` and then `かん`. After a story, a rating and a deleted card, it follows, verifies **AC-2**, **AC-3**, **AC-7**, **AC-8**
- A second learner with the same words sees only their own cards, stories, progress and counts. Without a token, both say `UNAUTHENTICATED`, verifies **AC-15**
- Without kanji data, both still answer, verifies **AC-16**
- With one field selected, four copies of each query fit in a request and five don't. The web client's queries fit once, and two full pages don't, verifies **AC-18**

Web:
- The page with two groups, a changed sound, a story without words, and other words, verifies **AC-3**, **AC-5**, **AC-6**, **AC-7**
- Each progress line, the link with and without a kanji card, and the hint with words, without words, and with only words whose reading Tora can't tell, verifies **AC-8**
- No words, a refused address, more than 200, and no kanji data, verifies **AC-9**, **AC-10**, **AC-16**
- The list with three parts, with one, and empty, verifies **AC-11**, **AC-12**, **AC-13**
- After you save a story or delete a card, neither page shows the old data first, also with a slow reply or a lost one, verifies **AC-19**
- The three ways in, and focus still returns to the kanji title on the Stories page after a box closes, verifies **AC-14**

Browser test, by keyboard at 375px, with the accessibility checks. It uses typed `世間`, `時間` and `人間`, a story for `間` as けん, and the sample dictionary:
- From the Stories page of `世間` to `間`, then the Stories page of `時間`, and through the header to the list. Reload `/kanji/間`, verifies **AC-1**, **AC-3**, **AC-7**, **AC-14**, **AC-20**

## Build plan

The order follows Tracer Bullet: first the words of one kanji, from the database to the page. Then what the page says about you, and last the list.

**Slice 1: the words of a kanji**
1. [x] Add `WordsWithKanji` in the card context, with its two SQL queries, satisfies **AC-2**, **AC-10**, **AC-15**, **AC-18**
2. [x] Share the way from a word to its readings, and add `ExplainKanji` and the readings as text, satisfies **AC-1**, **AC-3**, **AC-17**, **AC-18**
3. [x] Add `ReadKanji` with the grouping, the ports and adapters, the query `kanjiPage` and its price, satisfies **AC-3**, **AC-4**, **AC-5**, **AC-9**, **AC-15**
4. [x] Add the page and its address, and the link from the Stories page, satisfies **AC-1**, **AC-6**, **AC-14**

**Slice 2: your stories, your progress and the odd cases**

5. [x] Add the stories, the progress, the link to the kanji card and the hint, satisfies **AC-7**, **AC-8**
6. [x] Add the page without words, without kanji data and with more than 200, and the not found page, satisfies **AC-5**, **AC-9**, **AC-10**, **AC-16**
7. [x] Add `forgetKanjiPages` where stories and cards change, and the link on kanji cards, satisfies **AC-14**, **AC-19**

**Slice 3: all your kanji, and proof**

8. [x] Add `KanjiInUse`, `KanjiMeanings`, `ListKanji` and the query `myKanji` with its price, satisfies **AC-11**, **AC-12**, **AC-15**, **AC-16**, **AC-18**
9. [x] Add the list page and the link in the header, satisfies **AC-11**, **AC-12**, **AC-13**, **AC-14**, **AC-19**
10. [x] Extend the API test over HTTP and the browser test, satisfies **AC-1**, **AC-3**, **AC-7**, **AC-14**, **AC-15**, **AC-20**
11. [x] Update `docs/known-gaps.md` (words that share a kanji now show, and `myKanji` has no pages), satisfies **AC-14**

**Release**: an ordinary deploy, without a migration. If the new web client meets the old API for a moment, the two new pages show their usual error with **Try again**. To go back, revert the code.

## Consequences

**Positive**:
- Every word you add makes the pages of its kanji more useful, also words you typed long ago.
- Nothing new is stored, so nothing can go out of date, and there is nothing to migrate or repair.
- Your kanji stories have one place where you see them together.

**Negative / tradeoffs**:
- Both queries read all your cards each time. That is fine for thousands of cards. At a larger scale, store the kanji of every card with an index.
- `myKanji` has no pages, so it returns every kanji you have. Everyday Japanese uses about 2,100, which is acceptable. It joins the "No pagination" gap.
- A word that Tora split wrongly is under the wrong reading here too, and you still can't correct it.
- A typed sentence counts as a word.
- To write the first story for a reading, you go through a word with that reading. A story for a reading that no word uses can't be edited if you have no kanji card for it.
- The story context now does more than its name says.
- One more link in the header, which may take a second line on a phone.

**Neutral**:
- On'yomi show in katakana in the line of readings, and in hiragana as titles of the groups, because stories are stored under hiragana.

## Follow-up

- [ ] After the release, measure both queries in production with your own cards, as nobody has timed them yet
- [ ] Use the pages for a week or two, and then decide whether you miss writing stories there
- [ ] After the build, `/sync` adds `src/api/kanji.ts`, the two screens and `forgetKanjiPages` to `apps/web/AGENTS.md`, and `KanjiCost` to `.claude/rules/graphql.md`
