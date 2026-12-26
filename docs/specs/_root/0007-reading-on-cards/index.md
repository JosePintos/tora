# 0007. An optional kana reading on each card

**Date**: 2026-12-26
**Status**: Accepted

## Summary

A card gets a third, optional text: how its front is read, in kana. You type `ねこ` next to `猫`, and from then on "neko" finds the card. Study shows the reading together with the answer, so you can check how you read the word without getting it for free. Cards without a reading work exactly as today, and nothing fills them in for you.

This spec covers scope feature 16. It changes these earlier rules:

| Earlier rule | What changes |
|---|---|
| [Spec 0006](../0006-card-management/index.md): the form has Front and Back | A Reading box sits between them (AC-1) |
| Spec 0006, AC-8: every word is somewhere on the front or the back | The reading counts too (AC-6) |
| `updateCard` replaces the front and back | It can also change or remove the reading, and keeps it when the client leaves it out (AC-10) |

## Requirements

**User stories**:
- As the learner, I want to find a kanji card by typing how it sounds, so that I don't need to remember its meaning or its kanji.
- As the learner, I want to see the reading with the answer, so that I can check my pronunciation.
- As the learner, I want to skip the reading on cards that don't need one, so that adding stays quick.

**Acceptance criteria**:

Adding and editing
- **AC-1**: The new card form and the edit form show Front, Reading and Back, in this order. The reading is marked as optional, and says that it takes kana. The keys from spec 0006 work the same in all three boxes: Ctrl+Enter or Cmd+Enter sends, and Enter alone adds a line.
- **AC-2**: You can add a card with or without a reading. After adding, all three boxes are empty and focus is in Front.
- **AC-3**: The edit form opens with the current reading. You can add, change or remove it. Emptying the box and saving removes it.
- **AC-4**: A reading may contain hiragana, katakana (full or half width), spaces, line breaks and punctuation, with at least one kana. Anything else, such as `猫`, "neko" or "1", is refused with `BAD_USER_INPUT` and a message that says what is allowed. Nothing is saved, and the text you typed stays.
- **AC-5**: Spaces at both ends are removed. A reading of only spaces counts as none. A reading longer than 1,000 characters is refused with `BAD_USER_INPUT`.

Finding
- **AC-6**: Search also looks in the reading, with all the rules of spec 0006. "neko", `ねこ`, `ネコ` and `ﾈｺ` find a card with `猫` and the reading `ねこ`. With `にち、ひ`, both "nichi" and "hi" find the card. "neko cat" finds it through the reading and the back together.
- **AC-7**: A card that you add or save and that matches the search only through its reading counts as a match. The message never says that it doesn't match your search.

Showing
- **AC-8**: The card list and the delete dialog show the reading under the front. A card without one shows nothing there, with no empty line or label.
- **AC-9**: Study shows the reading only once the answer is shown, above the back. Before that it is nowhere on the page, also not for a screen reader. A card without a reading looks as today.

The API and old data
- **AC-10**: `updateCard` without `reading`, or with null, keeps the stored reading, even if another request changes it at the same moment. An empty text removes it. A tab from before this change can never erase a reading, and neither can an edit form in which you didn't touch the Reading box.
- **AC-11**: Cards from before this change have no reading, and are otherwise unchanged. Changing a reading keeps the card's schedule and reviews. The API returns null for a card without a reading.
- **AC-12**: Sending the same new card again after a lost reply still leaves one card. If you change only the reading first, it counts as a new card.

Quality
- **AC-13**: The deck page, the dialog and Study still meet spec 0006, AC-18: a 375px wide screen without sideways scrolling, controls at least 44px high, text fields at 16px or more, and WCAG 2.2 AA in light and dark. With 1,000 cards that have a reading, the page still responds to each key within 200 ms on a computer slowed down 4 times.
- **AC-14**: The browser test adds a card with `猫`, a reading and a back using only the keyboard, and finds it by typing "neko". It also studies a card with a reading, and checks that the reading appears only with the answer.

**Out of scope**: furigana above each kanji, a list of separate readings, filling in readings from a dictionary or from what the keyboard composed, turning romaji into kana in the box, a filter for cards without a reading, pitch accent, sound, and studying the reading as its own question.

## Decision

**Chosen option**: Option 1: one optional text on the card, checked by the domain, stored in one new column.

The search needs no new rule, because spec 0006 built its matching function to take a list of texts for each card.

**Implementation skills**: `playwright-best-practices` (`currents-dev/playwright-best-practices-skill`, `.claude/skills/playwright-best-practices/`), only for the browser test. The conventions in `apps/web/AGENTS.md` override parts of it.

## Rationale

Reasoning and options: see [rationale.md](rationale.md).

## Feature design

### Files

| File | Change |
|---|---|
| `apps/api/migrations/000010_add_reading_to_cards.{up,down}.sql` | New: the column |
| `apps/api/sql/queries/cards.sql` | `CreateCard` stores the reading. `UpdateCard` changes or keeps it, and returns the row |
| `apps/api/internal/card/domain/card.go` | `Card.Reading`, `SetReading`, `ValidateReading` and two errors |
| `apps/api/internal/card/application/` | `Reading` in both commands. `CardRepository.Update` returns the stored card |
| `apps/api/internal/card/infrastructure/persistence/postgres/` | The mapper and the repository |
| `apps/api/internal/interfaces/graphql/` | `reading` in `card.graphqls`, the resolvers and `mapper/card.go` |
| `apps/api/internal/platform/server/router.go` | Only the comment above `ComplexityLimit` |
| `apps/web/src/api/cards.ts`, `study.ts` | Ask for `reading`, and send it |
| `apps/web/src/screens/CardForm.tsx` | The third box |
| `apps/web/src/screens/cardSearch.ts` | New `cardKeys(card)`: the only place that lists the texts a search covers |
| `apps/web/src/screens/DeckScreen.tsx`, `CardList.tsx` | Use `cardKeys`. The new card's attempts also compare the reading |
| `apps/web/src/screens/CardRow.tsx`, `DeleteCardDialog.tsx`, `StudyCard.tsx` | Show the reading |
| `apps/web/src/components/CardText.tsx` | A third `side`, `reading` |
| `apps/web/src/test/deck.ts`, `apps/web/e2e/` | The fake API, the helpers and the browser test |

### Data model sketch

One new column. A deck still has many cards.

| `cards` column | Type | Rules |
|---|---|---|
| `id` | `UUID` | Primary key |
| `deck_id` | `UUID` | Required, foreign key to `decks` |
| `front`, `back` | `TEXT` | Required, 1 to 1,000 characters |
| `reading` | `TEXT NOT NULL DEFAULT ''` | **New.** Empty means no reading. Otherwise kana, up to 1,000 characters |
| `created_at` | `TIMESTAMPTZ` | Required |
| `request_id` | `UUID` | Optional, unique inside a deck |

- The database has one way to say "no reading": the empty text. `domain.Card.Reading` is a plain `string` with the same meaning.
- Only the GraphQL mapper turns an empty reading into null.
- No index. Search runs in the browser.
- The domain checks the text, as for front and back. The column has no `CHECK`.

### The rule for a reading

In `card/domain`. Trim with `strings.TrimSpace`, which also removes the wide Japanese space. If nothing is left, there is no reading. Then count characters (runes, not bytes), and check each one:

| Group | Characters |
|---|---|
| Kana, at least one needed | `U+3041` to `U+3096`, `U+309D` to `U+309F`, `U+30A1` to `U+30FA`, `U+30FD` to `U+30FF`, `U+31F0` to `U+31FF`, `U+FF66` to `U+FF6F`, `U+FF71` to `U+FF9D` |
| Marks that belong to kana | `U+3099` to `U+309C`, the long vowel mark `U+30FC`, and half width `U+FF70`, `U+FF9E`, `U+FF9F` |
| Spaces and line breaks | `unicode.IsSpace` |
| Punctuation | `unicode.IsPunct`, and `～` (`U+FF5E`) |

- Name `～` on its own: Japanese keyboards on Windows type it, and Unicode calls it a symbol, not punctuation.
- Don't use `unicode.Hiragana` and `unicode.Katakana`. They leave out the long vowel mark `ー`, so `コーヒー` would be refused.
- Store the text as you typed it. Don't turn katakana into hiragana, or half width into full width. The search already treats them as equal.

Two new errors, both `apperror.Invalid`:

| Error | Message |
|---|---|
| `ErrCardReadingNotKana` | "card reading must be in kana, with spaces and punctuation if you need them" |
| `ErrCardReadingTooLong` | "card reading cannot exceed 1000 characters" |

Leave `NewCard` and `Edit` as they are, and add:

- `(*Card).SetReading(reading string) error`: cleans, checks and sets it. On an error the card is unchanged. An empty text removes the reading.
- `ValidateReading(reading string) error`: lets the service refuse bad input before it loads a card, as `ValidateSides` does.

### API surface

| Operation | Key inputs | Key outputs | Auth | Key errors |
|---|---|---|---|---|
| `createCard` | As today, and new: `reading: String`, optional | The card, with `reading` | bearer, and you must own the deck | `UNAUTHENTICATED`, `NOT_FOUND`, `BAD_USER_INPUT` |
| `updateCard` | As today, and new: `reading: String`, optional | The card, with `reading` | bearer, and you must own the card's deck | The same |
| `cards`, `Deck.cards`, `dueCards`, `newCards` | Unchanged | `Card.reading: String`, null when there is none | Unchanged | Unchanged |
| `deleteCard` | Unchanged | Unchanged | Unchanged | Unchanged |

What a client sends as `reading`:

| Value | `createCard` | `updateCard` |
|---|---|---|
| Left out, or null | No reading | Keeps the stored reading |
| Empty, or only spaces | No reading | Removes the reading |
| Kana | Stores it | Replaces it |

- Write this in the schema's descriptions, because null usually means "remove" elsewhere.
- **Query cost**: a full page of 50 due cards with every field now costs 1,000, exactly `ComplexityLimit`, up from 950. Keep the limit. Correct the comment above it in `router.go`, which says "about 700", and say there that the next field on a card or its schedule needs a decision.
- Both commands get `Reading *string`. Nil means that the client didn't send one.
- A repeated `createCard` still returns the stored card and ignores all the text it carries, also the reading.
- Check all text first, then who owns the card, then save. This is the order today.

**Keeping a reading happens in the database.** The service loads the card before it saves. If it wrote back the reading that it loaded, it could undo a change that another request made in between. This is a **lost update** (one write silently overwrites another). So the statement keeps the column's own value:

```sql
-- name: UpdateCard :one
UPDATE cards
SET front   = @front,
    back    = @back,
    reading = COALESCE(sqlc.narg('reading')::text, reading)
WHERE id = @id
RETURNING *;
```

The port becomes `Update(ctx, card *domain.Card, keepReading bool) (*domain.Card, error)`. It returns the stored card, or `(nil, nil)` when the card doesn't exist, which the service turns into `ErrCardNotFound`. With `keepReading`, the adapter sends no value for the reading. The service returns the **stored** card, not the one it built.

### The form

- The box is a text area with `rows={1}`, `lang="ja"` and no `required`. It uses the same key handler and `readOnly` as the other two.
- Label: "Reading (optional)". Below the box: "In kana, such as ねこ.", tied to it with `aria-describedby`. Mark `ねこ` with `lang="ja"`.
- Turn off `autoCapitalize`, `autoCorrect` and `spellCheck`.
- The web client checks nothing itself. The rule lives in the domain, and its message shows in the form's error line, as for front and back today.
- The form sends `reading` only if the box differs from what it held **when the form opened**, and an empty text if you emptied it. Otherwise it leaves `reading` out. Without this, a form left open on one device erases a reading that you added on another.
- Compare with the value from when the form opened, not with the live `initial`, which follows each refresh of the list.
- Once a save that sent the reading has failed, send it on every later try from that form. Its reply may be the only thing that was lost, so leaving it out could keep a value you have since changed back. A save refused with `BAD_USER_INPUT` doesn't count, because it stored nothing: sending an empty reading after it could erase one that you added on another device.
- New cards follow the same rule. An empty box is left out, which means no reading.
- In the form, a reading is always a text. Turn null from the API into `''` where the form gets its first values.
- `NewCardForm` compares front, reading **and** back when it looks for a failed attempt to repeat.

### Search

- Move `keysOf` out of `CardList.tsx` into `cardSearch.ts` as `cardKeys({ front, back, reading })`. It returns the search key of each text, and leaves out a missing reading.
- Use it in all three places that decide if a card matches: the list, `whyHidden` in `CardList.tsx`, and `added` in `DeckScreen.tsx`. That last one has its own copy of the list today, so AC-7 fails if you miss it.
- `searchKey`, `searchWords` and `matches` stay as they are.

### Showing the reading

- **Design source**: the existing Paper style. There is no design file.
- `CardText` with `side="reading"` uses the Japanese font, `lang="ja"` and `--color-muted`. It keeps line breaks and wraps long text, like the others.
- Give each reading a block element of its own, beside the elements of the front and back and never inside them. `CardText` is an inline `span`, so without this Study would show `ねこcat` on one line, and unit tests wouldn't notice.
- **Card list**: on its own line under the front, at `1rem`, in the front's column.
- **Delete dialog**: under the front, outside its wrapper, which cuts after 3 lines. Cut the reading after 1 line by CSS, so a long card still leaves the buttons on the screen.
- **Study**: the first line inside the answer, above the back. Focus already moves to the answer, so a screen reader reads the reading and then the back. Don't put it in the `h2`.
- Buttons and messages still name a card by its front and back.

```text
New card                              Study, answer shown
Front              [ 猫           ]   Review
Reading (optional) [ ねこ         ]   猫
                   In kana, such as ねこ.   ----------------
Back               [ cat          ]   ねこ
( Add card  Ctrl+Enter )              cat

猫              cat
ねこ
(Edit) (Delete)
```

### Value sourcing

| Action | Value produced or displayed | Source |
|---|---|---|
| `createCard` | The stored reading | The `reading` input, cleaned by the domain. For a repeat, the row that exists |
| `updateCard` | The stored reading | The `reading` input, or the column's own value when it is left out |
| `updateCard` | The returned card | The row from `RETURNING` |
| Any query | `Card.reading` | The column `cards.reading`. Null when it is empty |
| Edit form | The first text of the box | `reading` of the card in the list, or empty |
| New card | Which `requestId` to send | A failed attempt with the same front, reading and back, else a new ID |
| List, "Added" and "Saved" messages | Whether the card matches | `cardKeys` of the card, and the search words as they are when the reply arrives |
| Card list, dialog | The reading shown | `reading` from the `Cards` query. The dialog keeps its own copy of the card |
| Study | The reading shown | `reading` from the `StudyQueue` query, once the answer is shown |

### Key invariants

- A stored reading is empty, or holds at least one kana and nothing outside the rule.
- A client that doesn't know about readings never changes one. The web form changes one only if you changed its box.
- The reading is never on the Study page before the answer.
- One function lists the texts that a search covers.
- A reading never affects when a card is due.

### Security model

- Nothing changes in who can do what. The reading belongs to the card, and the card to its deck's owner. Someone else's card is still `NOT_FOUND`.
- The reading is always shown as text, never as HTML.
- No regulated data is involved.

### Release

One deploy, in the order `deploy.yml` already has: the migration, the API, then the web app.

- The migration works with the API version before it. That version names its columns, so it ignores the new one, and the default fills it.
- Tabs opened before the deploy keep working (AC-10).
- Going back to an older API by hand while this web app is live breaks **the deck page and Study**, not only adding, because that API doesn't know `reading`. Undo the web app too.
- The down migration deletes all readings.

### Critical test scenarios

Domain:
- Accepted: `ねこ`, `ネコ`, `ﾈｺ`, `コーヒー`, `が` written as `か` plus a mark, `にち、ひ`, `にち, ひ`, `〜さん`, `～さん`, and two lines, verifies **AC-4**
- Refused, with the card unchanged: `猫`, `ねこ猫`, "neko", "ねこ1", "、", "ー", and a hidden character such as `U+200B`, verifies **AC-4**
- 1,000 kana (3,000 bytes) pass and 1,001 don't. Wide spaces at the ends go away. Only spaces means none, verifies **AC-5**

API:
- `createCard` with a reading, without one, with null and with an empty text: the reply holds the reading, or null, verifies **AC-2**, **AC-11**
- `updateCard` left out, null, empty and with kana: kept, kept, removed and replaced, verifies **AC-3**, **AC-10**
- A bad reading is `BAD_USER_INPUT`, loads no card and saves nothing, verifies **AC-4**
- Against a real Postgres: load a card, change its reading elsewhere, then update with `keepReading`. The newer reading stays, and is in the returned card, verifies **AC-10**
- Against a real Postgres: a card inserted without the column has no reading, verifies **AC-11**
- Another user's card is `NOT_FOUND`, also with a reading, verifies **AC-10**
- The card's schedule is the same before and after its reading changes, verifies **AC-11**
- The same `requestId` with another reading returns the first card, verifies **AC-12**
- The complexity limit still allows a full page of 50 due cards with every field, now with `reading`, and the web client's own queries. Add the field to `TestRouter_PaginatedComplexity` and `TestRouter_WebClientQueriesAreWithinComplexityLimit`, verifies **AC-6**, **AC-9**

Web:
- `猫` with `ねこ`: found by "neko", `ネコ`, "neko cat" and `猫`. Without a reading, "neko" doesn't find it, verifies **AC-6**
- `日` with `にち、ひ`: found by "nichi" and by "hi", verifies **AC-6**
- During the search "neko", add and then save a card that matches only by its reading: it shows, and the message gives no reason, verifies **AC-7**
- Tab goes Front, Reading, Back. Ctrl+Enter sends from Reading, and Enter alone doesn't, verifies **AC-1**
- The label says that the reading is optional, and the box is described by the kana hint, verifies **AC-1**
- After adding a card with a reading, all three boxes are empty and focus is in Front, verifies **AC-2**
- The edit form opens with the card's reading. Empty the box and save: the request holds an empty text, and the row shows no reading, verifies **AC-3**, **AC-8**
- Open an edit form on a card without a reading, let a refresh bring one, then change only the back and save: the request has no `reading`, verifies **AC-10**
- Change the reading, let the save fail, change it back and save: the request holds the first reading, verifies **AC-3**
- The API refuses a reading: its message shows, and all three texts stay, verifies **AC-4**
- The network fails, then the same three texts send the same ID. With only the reading changed, a new one, verifies **AC-12**
- The list and the dialog show the reading in an element of its own. For a card without one, that element isn't there, verifies **AC-8**
- Study: the reading isn't on the page, then you show the answer, and it is. A card without one shows only its back, verifies **AC-9**

Browser test: the keyboard path, romaji through the reading, Study, the layout at 375px and accessibility, verifies **AC-13**, **AC-14**.

## Build plan

The order follows Tracer Bullet: one reading from the form to the database and back into the search first, then the rest of editing, then showing it.

**Slice 1: add a reading and find the card by it**
1. [x] Add migration `000010`, and store the reading in `CreateCard`. Run `sqlc generate`. Update the mapper, with the integration tests, satisfies **AC-11**
2. [x] Add `Reading`, `SetReading` and `ValidateReading` to the domain with their tests, and use them when creating a card, satisfies **AC-2**, **AC-4**, **AC-5**
3. [x] Add `reading` to `Card` and `CreateCardInput`, and to the resolver and mapper. Run `go tool gqlgen generate`. Add the field to the two complexity tests, and correct the comment in `router.go`, satisfies **AC-2**, **AC-6**, **AC-9**, **AC-11**, **AC-12**
4. [x] Add the Reading box to the form for new cards, and compare it in failed attempts. Run `pnpm codegen`. Give the browser test its second Tab from Front to Back, or it fails and blocks the deploy, satisfies **AC-1**, **AC-2**, **AC-4**, **AC-12**
5. [x] Add `cardKeys` and use it in all three places, satisfies **AC-6**, **AC-7**

**Slice 2: change and remove a reading**

6. [x] Change `UpdateCard`, the port, the service and `UpdateCardInput`, with the integration test for the lost update, satisfies **AC-3**, **AC-4**, **AC-10**, **AC-11**
7. [x] Send the reading from the edit form, only when you changed it, satisfies **AC-1**, **AC-3**, **AC-7**, **AC-10**

**Slice 3: show it, and proof in a browser**

8. [x] Show the reading in the list and the delete dialog, satisfies **AC-8**, **AC-13**
9. [x] Show it in Study with the answer, satisfies **AC-9**, **AC-13**
10. [x] Add a card with a reading to the browser test, and check the reading in Study, satisfies **AC-13**, **AC-14**
11. [x] Check by hand: a Japanese keyboard in the new box, a real phone, a screen reader in Study, and 1,000 cards with readings on a slowed down computer, satisfies **AC-1**, **AC-9**, **AC-13**

Build and release slices 1 and 2 together. After slice 1 alone, the edit form shows a Reading box that saves nothing.

## Consequences

**Positive**:
- "neko" finds `猫`, which was the largest gap in the search.
- You no longer need to write the reading on the back, where it mixed with the meaning.
- Search can trust every reading, because the domain checks it.

**Negative / tradeoffs**:
- One more Tab on each card without a reading.
- Your old cards stay hard to find by sound until you edit them one by one.
- Short romaji finds more cards than before, because there is more kana to match. "to" also finds every reading with `と`.
- A space inside a reading splits it for the search: "ohayougozaimasu" doesn't find `おはよう ございます`, but "ohayou gozaimasu" does.
- Null keeps a reading in `updateCard`, while null often means "remove" in other APIs. Only the schema's description tells you.
- A few rare kana, such as `ㇰ` and `ヷ`, are accepted but romaji doesn't find them. The Latin `~` is refused, because Unicode calls it a symbol. Japanese keyboards type `〜` or `～`, which work.
- A full page of study cards now sits exactly at the query cost limit.
- You learn that a reading isn't kana only after you press Add card.
- Three sets of generated files change again.

**Neutral**:
- Readings that you wrote on the back stay there. Moving them is up to you.
- A card in kana can have a reading too, but doesn't need one.
- `docs/domain.md` lists furigana on a kanji card. This reading covers the whole front, and doesn't rule that out later.

## Follow-up

- [ ] If editing old cards one by one gets tedious, consider a filter for cards without a reading. It is in the scope's Deferred list
- [ ] The card domain still calls `time.Now()`, which `docs/known-gaps.md` lists. This feature doesn't need it changed, so it stays a separate task
- [ ] After the build, `/sync` updates the scope and `apps/web/AGENTS.md` (`CardText` then shows three texts, and `cardKeys` owns what a search covers)
