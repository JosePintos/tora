# 0014. The sentence where you met a word

**Date**: 2026-12-30
**Status**: Accepted

## Summary

A word's card gets one more optional text: the sentence where you met the word. You type it in the card form, and Study shows it under the answer, never before it. It is stored as one new column on the card, and works like the reading does today. The API's query cost limit has no room for another card field, so this spec also raises that limit and a few prices that depend on it.

This spec covers scope feature 23. It changes these earlier rules:

| Earlier rule | What changes |
|---|---|
| [Spec 0007](../0007-reading-on-cards/index.md), AC-1: the form shows Front, Reading and Back | A Sentence box sits between Front and Reading (AC-1) |
| Spec 0007, AC-9: Study shows the reading and the back | The sentence follows the back (AC-9) |
| [Spec 0012](../0012-stories-while-you-study/index.md), AC-2: the word's story comes right under the back | The sentence comes between them (AC-9) |
| [Spec 0010](../0010-kanji-before-words/index.md): the query limit is 1,050 | 1,100, with slightly higher fixed prices (AC-14) |

## Requirements

**User stories**:
- As the learner, I want to keep the sentence where I met a word, so that I remember it in its context.
- As the learner, I want to see the sentence only with the answer, so that it doesn't give the meaning away.
- As the learner, I want to skip it on cards that don't need one, so that adding stays quick.

**Acceptance criteria**:

Adding and editing
- **AC-1**: The new card form, and the edit form of a word, show Front, Sentence, Reading and Back, in this order. The label is "Sentence (optional)" and the hint is "Where you met the word." The keys work as in the other boxes: Ctrl+Enter or Cmd+Enter sends, and Enter alone adds a line.
- **AC-2**: You can add a card with or without a sentence, whether you typed the word or found it in the dictionary. After adding, all boxes are empty.
- **AC-3**: The edit form opens with the current sentence. You can add, change or remove it. Emptying the box and saving removes it.
- **AC-4**: Choosing a word from the dictionary search, adding a word by hand from the search, and Undo all leave the sentence as you typed it. Typing in the Sentence box doesn't take Undo away.
- **AC-5**: A sentence may hold any text, with line breaks. Spaces at both ends are removed, and only spaces count as none. More than 1,000 characters, or a null character (one that Postgres can't store), is refused with `BAD_USER_INPUT`. Nothing is saved, and the text you typed stays.
- **AC-6**: A kanji card has no sentence. Its edit form shows no Sentence box, and the API refuses one with `BAD_USER_INPUT`.

Showing and finding
- **AC-7**: The card list, the delete dialog and the Stories page look as they do today, also for a card with a sentence.
- **AC-8**: The search on the deck page ignores sentences.
- **AC-9**: Study shows the sentence once the answer is shown, right under the back and above your stories. Before that it is nowhere on the page, also not for a screen reader. A card without one looks as it does today, with no empty space.

The API and old data
- **AC-10**: `updateCard` without `sentence`, or with null, keeps the stored one, even if another request changes it at the same moment. An empty text removes it. A tab from before this change never erases a sentence, and neither does an edit form in which you didn't touch the box.
- **AC-11**: Cards from before this change have no sentence, and are otherwise unchanged. Changing a sentence keeps the card's schedule and reviews. Changing the front keeps the sentence. The API returns null for a card without one.
- **AC-12**: Sending the same new card again after a lost reply still leaves one card. If you change only the sentence first, it counts as a new card.
- **AC-13**: Only the owner of the deck can read or change a sentence. Another user's card answers `NOT_FOUND`, like a missing one.
- **AC-14**: One request can still ask for a full page of 50 due cards with every field. It can't repeat `studyStats`, `searchDictionary`, the story operations or the kanji pages more often than today.

Quality
- **AC-15**: The deck page and Study still meet spec 0006, AC-18 (375px wide without sideways scrolling, controls at least 44px high, text fields at 16px or more, WCAG 2.2 AA in light and dark), also with a sentence of 1,000 characters without spaces. The browser test adds a card with a sentence using only the keyboard, and checks that Study shows the sentence only with the answer.

**Out of scope**: several sentences for each card, a box for the source or the translation, marking the word inside the sentence, furigana, sound, searching sentences, showing them in the list or on the Stories page, and filling them in from a dictionary.

## Decision

**Chosen option**: Option 1: one optional text column on the card, which follows the pattern of the reading.

**Implementation skills**: `playwright-best-practices` (`currents-dev/playwright-best-practices-skill`, `.claude/skills/playwright-best-practices/`), only for the browser test. The conventions in `apps/web/AGENTS.md` override parts of it.

## Rationale

Reasoning and options: see [rationale.md](rationale.md).

## Feature design

### Files

| File | Change |
|---|---|
| `apps/api/migrations/000016_add_sentence_to_cards.{up,down}.sql` | New: the column |
| `apps/api/sql/queries/cards.sql` | `CreateCard` stores the sentence. `UpdateCard` changes or keeps it |
| `apps/api/internal/card/domain/card.go` | `Card.Sentence`, `SetSentence`, `ValidateSentence` and three errors |
| `apps/api/internal/card/application/` | `Sentence` in both commands, the service, and the new type `Keep` in the port |
| `apps/api/internal/card/infrastructure/persistence/postgres/` | The mapper and the repository |
| `apps/api/internal/interfaces/graphql/` | `sentence` in `card.graphqls`, the resolvers and `mapper/card.go` |
| `apps/api/internal/platform/server/router.go` | The limit, four prices and their comments |
| `apps/web/src/api/cards.ts`, `study.ts` | Ask for `sentence`, and send it |
| `apps/web/src/screens/CardForm.tsx`, `NewCardForm.tsx`, `CardRow.tsx` | The new box |
| `apps/web/src/screens/StudyCard.tsx`, `apps/web/src/components/CardText.tsx`, and the CSS file of each | Show the sentence |
| `apps/web/src/test/deck.ts`, `apps/web/e2e/` | The fake API, the helpers and the browser test |
| `docs/domain.md`, `docs/known-gaps.md` | Say where the sentence is, and remove the gap "Cards know little of their Japanese" |

### Data model sketch

One new column. A deck still has many cards.

| `cards` column | Type | Rules |
|---|---|---|
| `id` | `UUID` | Primary key |
| `deck_id` | `UUID` | Required, foreign key to `decks` |
| `front`, `back` | `TEXT` | Required, 1 to 1,000 characters |
| `reading` | `TEXT NOT NULL DEFAULT ''` | Empty means none |
| `kanji_word` | `TEXT NOT NULL DEFAULT ''` | Filled only on a kanji card |
| `sentence` | `TEXT NOT NULL DEFAULT ''` | **New.** Empty means none. Otherwise any text, up to 1,000 characters. Always empty on a kanji card |

- As for the reading, the database has one way to say "none": the empty text. Only the GraphQL mapper turns it into null.
- No index and no `CHECK`. The domain holds the rules.
- The sentence belongs to the card. The same word on two cards has two sentences.

### The rule for a sentence

In `card/domain`, next to the reading. Trim with `strings.TrimSpace`, which also removes the wide Japanese space. If nothing is left, there is no sentence. Then count characters (runes, not bytes), and refuse a null character.

- `(*Card).SetSentence(sentence string) error`: cleans, checks and sets it. On an error the card is unchanged. On a kanji card it refuses any text, but accepts an empty one, which changes nothing.
- `ValidateSentence(sentence string) error`: the rules of the text alone, so the service can refuse bad input before it loads a card.

| Error, all `apperror.Invalid` | Message |
|---|---|
| `ErrCardSentenceTooLong` | "card sentence cannot exceed 1000 characters" |
| `ErrCardSentenceCharacter` | "card sentence cannot contain a null character" |
| `ErrKanjiSentence` | "a kanji card can't have a sentence, add it to a word" |

`NewCard`, `Edit` and `SetReading` stay as they are.

### API surface

| Operation | Key inputs | Key outputs | Auth | Key errors |
|---|---|---|---|---|
| `createCard` | As today, and new: `sentence: String`, optional | The card, with `sentence` | bearer, and you must own the deck | `UNAUTHENTICATED`, `NOT_FOUND`, `BAD_USER_INPUT` |
| `updateCard` | As today, and new: `sentence: String`, optional | The card, with `sentence` | bearer, and you must own the card's deck | The same |
| `cards`, `Deck.cards`, `dueCards`, `newCards`, `cardStories` | Unchanged | `Card.sentence: String`, null when there is none | Unchanged | Unchanged |

What a client sends as `sentence`:

| Value | `createCard` | `updateCard` |
|---|---|---|
| Left out, or null | No sentence | Keeps the stored one |
| Empty, or only spaces | No sentence | Removes it |
| Any other text | Stores it | Replaces it |

- Write this in the schema's descriptions, as for the reading.
- Both commands get `Sentence *string`. Nil means that the client didn't send one.
- In `createCard`, the sentence goes only to the word. The kanji cards it brings in get none.
- A repeated `createCard` still returns the stored card and ignores all the text it carries.
- Keep the order of checks: all text first, then who owns the card, then the rule for kanji cards, then save.

**Keeping a sentence happens in the database**, for the reason spec 0007 gives: writing back what the service loaded could undo a newer change (a lost update).

```sql
-- name: UpdateCard :one
UPDATE cards
SET front    = @front,
    back     = @back,
    reading  = COALESCE(sqlc.narg('reading')::text, reading),
    sentence = COALESCE(sqlc.narg('sentence')::text, sentence)
WHERE id = @id
RETURNING *;
```

The port takes a small type instead of a second `bool`, because two in a row are easy to swap:

```go
// Keep says which texts Update leaves as they are stored at that moment.
type Keep struct{ Reading, Sentence bool }

Update(ctx context.Context, card *domain.Card, keep Keep) (*domain.Card, error)
```

### Query prices

A page of 50 due cards with every field costs exactly 1,050 today, and `sentence` makes it 1,100. The fixed prices are set against the limit, so they rise a little too. Otherwise one more copy of each operation would fit in a request.

| Constant in `router.go` | Now | New | What fits in one request, as today |
|---|---|---|---|
| `ComplexityLimit` | 1,050 | 1,100 | One full page of 50 cards |
| `StudyStatsCost` | 210 | 220 | Four |
| `DictionarySearchCost` | 105 | 110 | Nine small searches, or two full ones |
| `StoriesCost` | 100 | 105 | Ten |
| `KanjiCost` | 210 | 220 | Four small pages or lists |
| `CredentialsCost`, `KanjiInputCost` | 400, 10 | Unchanged | Two sign ins, and five words with 20 kanji |

- `TestRouter_FullPageOfCardsIsExactlyTheLimit` and the web client's own queries in `TestRouter_WebClientQueriesAreWithinComplexityLimit` gain `sentence`.
- `TestRouter_UnpaginatedListComplexity` says "every field" but leaves some out, so its two copies now cost 1,080 and fit. Ask for every card field in it: `reading`, `inWord` and `sentence` too. The limit still stops two full copies.
- Update the comments that name 1,050. The next field on a card or its schedule needs the same decision again.

### The form

- The box is a text area with `rows={2}` and `lang="ja"`, not `required`, with the same key handler and `readOnly` as the others. Turn off `autoCapitalize`, `autoCorrect` and `spellCheck`.
- Label: "Sentence (optional)". Below the box: "Where you met the word.", tied to it with `aria-describedby`.
- `CardForm` gets a prop that says whether it has the box. `NewCardForm` always has it. `CardRow` has it when `card.inWord` is null.
- Send `sentence` only if the box differs from what it held **when the form opened**, and an empty text if you emptied it. Otherwise leave it out. These are the reading's rules.
- After a failed save that sent the sentence, send it on every later try, except when the API answered `BAD_USER_INPUT`. **Track this for the reading and the sentence separately.** With one shared flag, a failed change of the reading would also send an untouched sentence, and could erase one added on another device. One small helper for both texts keeps the rule in one place.
- The sentence stays outside `CardTexts`, `fill` and `onEdit`. That alone gives AC-4: the search and Undo replace only Front, Reading and Back.
- `NewCardForm` compares front, sentence, reading **and** back, with the link and kanji, when it looks for a failed attempt to repeat. An emptied box counts the same as one you never touched.

### Showing the sentence

- **Design source**: the existing Paper style. There is no design file.
- `CardText` with `side="sentence"` uses the Japanese font and `lang="ja"`, in the main text colour. Add a `.sentence` class to `CardText.module.css` for it: without one the text silently loses the font, and unit tests would not notice. It keeps line breaks and wraps long text, like the others.
- In Study it is a block of its own inside the answer, after the back, at `1rem` with a small space above. It has no label. Focus already moves to the answer, so a screen reader reads the reading, the back and then the sentence.
- `cardKeys` in `cardSearch.ts` stays as it is, so the search ignores sentences.

```text
New card                               Study, answer shown
Front               [ 猫           ]   Review
Sentence (optional) [ 猫が寝ている。]   猫
                    Where you met the word.  ----------------
Reading (optional)  [ ねこ         ]   ねこ
                    In kana, such as ねこ.   cat
Back                [ cat          ]   猫が寝ている。
( Add card  Ctrl+Enter )               (your stories)
```

### Value sourcing

| Action | Value produced or displayed | Source |
|---|---|---|
| `createCard` | The stored sentence | The `sentence` input, cleaned by the domain. For a repeat, the row that exists |
| `updateCard` | The stored sentence | The `sentence` input, or the column's own value when it is left out |
| `updateCard` | Whether the card is a kanji card | `cards.kanji_word`, from the loaded card |
| `updateCard` | The returned card | The row from `RETURNING` |
| Any query | `Card.sentence` | The column `cards.sentence`. Null when it is empty |
| Edit form | Whether the box shows | `inWord` of the card, from the `Cards` query. Null means that it shows |
| Edit form | The first text of the box | `sentence` of the card, from the `Cards` query, or empty |
| New card | Which `requestId` to send | A failed attempt with the same texts, link and kanji, else a new ID |
| Study | The sentence shown | `sentence` from the `StudyQueue` query, once the answer is shown |

### Key invariants

- A stored sentence is empty, or 1 to 1,000 characters without spaces at the ends.
- A kanji card never has a sentence.
- A client that doesn't know about sentences never changes one. The web form changes one only if you changed its box.
- The sentence is never on the Study page before the answer.
- A sentence never affects when a card is due.

### Security model

- Nothing changes in who can do what. The sentence belongs to the card, and the card to its deck's owner, checked by `CardService.GetOwned`. Someone else's card is `NOT_FOUND`.
- It is always shown as text, never as HTML.
- No regulated data is involved, and no new settings or secrets.

### Release

One deploy, in the order `deploy.yml` already has: the migration, the API, then the web app.

- The migration works with the API version before it, which names its columns. The default fills the new one.
- Tabs opened before the deploy keep working (AC-10).
- Going back to an older API while this web app is live breaks the deck page and Study, because that API doesn't know `sentence`. Undo the web app too.
- The down migration deletes all sentences.

### Critical test scenarios

Domain:
- Accepted: Japanese, Latin text, two lines, emoji, and 1,000 characters of 3 bytes each. Spaces at the ends go away, and only spaces means none, verifies **AC-5**
- Refused, with the card unchanged: 1,001 characters, and a null character, verifies **AC-5**
- On a kanji card, a text is refused and an empty one is not, verifies **AC-6**

API:
- `createCard` with a sentence, without one, with null and with an empty text, verifies **AC-2**, **AC-11**
- `updateCard` left out, null, empty and with a text: kept, kept, removed and replaced, verifies **AC-3**, **AC-10**
- A bad sentence is `BAD_USER_INPUT`, loads no card and saves nothing, verifies **AC-5**
- Against a real Postgres: load a card, change its sentence elsewhere, then update only the reading. The newer sentence stays, and is in the returned card. The same the other way round, verifies **AC-10**
- Against a real Postgres: a card inserted without the column has no sentence, and a new front keeps the sentence, verifies **AC-11**
- A word saved with two kanji to learn: only the word has the sentence, verifies **AC-2**, **AC-6**
- The card's schedule is the same before and after its sentence changes, verifies **AC-11**
- The same `requestId` with another sentence returns the first card, verifies **AC-12**
- Another user's card is `NOT_FOUND`, also with a sentence, verifies **AC-13**
- The cost tests of `router_hardening_test.go` and `router_dictionary_test.go`, with the changes above, verifies **AC-14**

Web:
- Tab goes Front, Sentence, Reading, Back. The box has its label and hint, verifies **AC-1**
- Type a sentence, choose a word from the search, then press Undo: the sentence is there each time. Typing in the box keeps the Undo button, verifies **AC-4**
- Add a card with a sentence: the request holds it, and all boxes are empty after it, verifies **AC-2**
- Edit a card: the box holds its sentence. Empty it and save: the request holds an empty text, verifies **AC-3**
- Open an edit form, let a refresh bring a sentence, change only the back and save: the request has no `sentence`, verifies **AC-10**
- Change only the reading, let the save fail, and save again: the request has no `sentence`, verifies **AC-10**
- The edit form of a kanji card has no Sentence box, verifies **AC-6**
- The network fails, then the same texts send the same ID. With only the sentence changed, a new one, verifies **AC-12**
- A search for a text that is only in a sentence finds nothing, and the list and dialog don't show it, verifies **AC-7**, **AC-8**
- Study: the sentence isn't on the page, then you show the answer, and it is, after the back and before the stories. A card without one has no element for it, verifies **AC-9**

Browser test: the keyboard path, Study before and after the answer, and the layout at 375px with a long sentence, verifies **AC-15**.

## Build plan

The order follows Tracer Bullet: one sentence from the form to the database and into Study first, then changing it, then the odd cases and the proof.

**Slice 1: add a sentence and see it in Study**
1. [x] Add migration `000016` and store the sentence in `CreateCard`. Run `sqlc generate`. Update the mapper, with its integration tests, satisfies **AC-2**, **AC-11**
2. [x] Add `Sentence`, `SetSentence` and `ValidateSentence` to the domain with their tests, and use them when creating a card, satisfies **AC-2**, **AC-5**, **AC-6**
3. [x] Add `sentence` to `Card` and `CreateCardInput`, and to the resolver and mapper. Run `go tool gqlgen generate`, satisfies **AC-2**, **AC-11**, **AC-12**, **AC-13**
4. [x] Raise the limit and the four prices, and update the cost tests and comments. In the same change as step 3, or the tests fail, satisfies **AC-14**
5. [x] Add the box to the new card form, and compare it in failed attempts. Run `pnpm codegen`. Give the browser test its extra Tab from Front to Reading, satisfies **AC-1**, **AC-2**, **AC-4**, **AC-5**, **AC-12**
6. [x] Show the sentence in Study with the answer, satisfies **AC-9**, **AC-15**

**Slice 2: change and remove it**

7. [x] Change `UpdateCard`, the port with `Keep`, the service and `UpdateCardInput`, with the integration tests for the lost update, satisfies **AC-3**, **AC-5**, **AC-6**, **AC-10**, **AC-11**, **AC-13**
8. [x] Add the box to the edit form of a word, and track unsure saves for each text, satisfies **AC-1**, **AC-3**, **AC-6**, **AC-10**

**Slice 3: proof**

9. [x] Add the tests that nothing else shows or searches a sentence, satisfies **AC-7**, **AC-8**
10. [x] Extend the browser test: add a card with a sentence by keyboard, study it, and check a long one at 375px, satisfies **AC-15**
11. [x] Update `docs/domain.md`, and remove the resolved entry from `docs/known-gaps.md`, satisfies **AC-2**

Release slices 1 and 2 together. After slice 1 alone, you could add a sentence but not correct it.

## Consequences

**Positive**:
- A word keeps its context, which the card had no place for.
- One pattern for both optional texts of a card, so there is little new to learn or to test.
- Study needs no extra request, and the sentence shows at once with the answer.

**Negative / tradeoffs**:
- One more Tab between Front and Back on every card, also when you never use sentences.
- You can't see in the list which cards have a sentence, and search doesn't find them.
- The deck page loads sentences that it shows only in the edit form. With no pagination (a known gap), a large deck sends more data.
- The delete dialog doesn't say that a sentence goes too.
- The sentence is on one card. If you delete the card, it is gone, unlike a kanji story.
- The query limit is exactly full again, and four other prices had to move with it.
- Null keeps a sentence in `updateCard`, while null often means "remove" in other APIs. Only the schema's description tells you.

**Neutral**:
- `docs/domain.md` calls the sentence the learner's knowledge, and it stays that. Being a column of `cards` is only where it is stored.
- A translation or a source can go on a second line of the same text.

## Follow-up

- [ ] *Bug*, not part of this feature: a null character in a card's front or back passes the domain (`cleanSides` in `card.go`), and Postgres then refuses it, so the API answers `INTERNAL_SERVER_ERROR` and not `BAD_USER_INPUT`. The fix is a few lines and a test
- [ ] Each new card field forces the limit and the fixed prices to move together. If it happens once more, consider writing the prices as a share of `ComplexityLimit`, so one number changes
- [ ] After the build, `/sync` updates `apps/web/AGENTS.md` (`CardText` then shows four texts)
