# 0010. Kanji before words

**Date**: 2026-12-28
**Status**: In Progress

## Summary

When you use a word from the dictionary, the new card form also lists its kanji. One press on **Add card** saves a card for each kanji you want to learn, and then the word, so Study shows the parts first. Tora suggests how each kanji sounds in the word, using its own rules and KANJIDIC2 (a free kanji dictionary that joins your weekly update). Each kanji gets one card at most, and one you mark as known is not offered again.

This spec covers scope feature 19. It changes these earlier rules:

| Earlier rule | What changes |
|---|---|
| [Spec 0008](../0008-look-up-and-save-word/index.md), AC-10: a card with the same front as a word counts as "You have this word" | A kanji card never counts, so `水` the kanji isn't taken for `水` the word |
| [Spec 0009](../0009-dictionary-updates/index.md): the weekly update loads one file | It loads two, the words first and then the kanji |
| Spec 0009: the `download` function ignores its input | It accepts one of two fixed names, and nothing else |
| [Spec 0006](../0006-card-management/index.md): you can edit both sides of every card | The front of a kanji card can't change (AC-14) |
| The API's query limit of 1,000 | 1,050, with slightly higher fixed prices for a search and for `studyStats` |

## Requirements

**User stories**:
- As the learner, I want to learn the kanji of a word before the word, so that the word makes sense when I meet it.
- As the learner, I want to skip a kanji I know, once, so that I never study it for nothing.
- As the learner, I want Tora to suggest how each kanji sounds in the word, so that I only correct what is wrong.
- As the owner, I want the kanji data to stay current with the word data, so that I keep to the licence without extra work.

**Acceptance criteria**:

In the form
- **AC-1**: After **Use this word** on `世間`, the form lists `世` with `せ` and `間` with `けん`. A new kanji is set to **Learn**, with its first three meanings in an editable box. Pressing Enter right away saves everything.
- **AC-2**: For a new kanji you can choose **I know it** in place of **Learn**. No card is made, and it is not offered again.
- **AC-3**: A kanji you have or know shows as one short row, with its reading still editable. A known one has a **Learn it after all** button.
- **AC-4**: A word that can't be split by its kanji, such as `今日`, shows one line that says so. Its kanji are not offered, and the word saves as today.
- **AC-5**: A word that is only one kanji, such as `水`, offers no kanji card. Saving `水曜日` later does offer `水`.
- **AC-6**: A kanji without an English meaning shows its reading and "No meaning in the dictionary", and offers no card.
- **AC-7**: If you change Front, the kanji are hidden and not saved. Typing the same front again brings them back with your corrections, unless you emptied Front, which starts a new card as today. **Undo** and **Remove link** treat them as part of the word.

Saving
- **AC-8**: Saving `世間` adds `世`, `間` and `世間`, all in the deck of the word, or adds nothing if any part fails. Study offers them in that order. Sending the same save again after a lost reply adds nothing more.
- **AC-9**: You never have two kanji cards for one kanji, across all your decks, also when two tabs save at the same moment. A save that asks for one you already have still saves the word, and skips that card.
- **AC-10**: The reading of each kanji in the word is stored with the word's card, for new, owned and known kanji. A reading must be kana. One you empty is not stored, and its kanji card then asks only for the meaning.
- **AC-11**: After a save with at least one kanji to learn, the message says "Added 世間 with its kanji." It doesn't say "new", because one of them may have got a card in the meantime.

Afterwards
- **AC-12**: Study shows a kanji card as `間` with "in 世間" under it, before the answer. The answer has the reading and the meaning. The card list shows "in 世間" too.
- **AC-13**: Deleting a kanji card makes the kanji new again, so the next word offers it. Deleting a word leaves its kanji cards alone.
- **AC-14**: The reading and back of a kanji card can be edited. A change to its front is refused with `BAD_USER_INPUT`.
- **AC-15**: Cards typed by hand, and cards from before this feature, work as they do today. So does everything while no kanji data is loaded: the form then shows no kanji and no message about them.
- **AC-16**: A kanji card never makes a search say "You have this word". Another user's cards and known kanji never show.

Data
- **AC-17**: On the full dictionary, the rules split at least 90% of the common writings with two or more kanji. Of 100 random splits of those words, at least 98 are right when you check them by eye. If either misses, stop and return to this spec.
- **AC-18**: The weekly update loads KANJIDIC2 after the words. A failure there leaves the new words and the old kanji working, and sends the same email. The load follows the rules of spec 0008, AC-17. SKIP codes are never stored.
- **AC-19**: Every screen that shows data from KANJIDIC2 credits it, the kanji part of the form included, and the About page names it. Saved cards need no credit, as with words today.

Quality
- **AC-20**: In production, 95 of 100 searches still take under 100 ms in the database, with the kanji included.
- **AC-21**: The new parts meet spec 0006, AC-18 (375px wide, controls 44px high, WCAG 2.2 AA in light and dark). The browser test saves a word with its kanji using only the keyboard, and sees them in Study in the right order.

**Out of scope**: stories (features 20 and 21), a page for each kanji (feature 22), a list of known kanji, kanji for old cards or cards typed by hand, splitting a word yourself when Tora can't, a deck only for kanji, and stroke order.

## Decision

**Chosen option**: Option 1: our own splitting rules on KANJIDIC2, with the kanji saved in the same request as the word.

**Implementation skills**: `aws-step-functions` (`aws/agent-toolkit-for-aws`, `.claude/skills/aws-step-functions/`), for the two new steps and `test-state` · `terraform-style-guide` (`hashicorp/agent-skills`, `.claude/skills/terraform-style-guide/`) · `playwright-best-practices` (`currents-dev/playwright-best-practices-skill`, `.claude/skills/playwright-best-practices/`), only for the browser test. The conventions in `apps/web/AGENTS.md` override parts of the last one.

## Rationale

Reasoning and options: see [rationale.md](rationale.md).

## Feature design

### Files

| Place | Change |
|---|---|
| `apps/api/migrations/` | `000013` the kanji dictionary, `000014` the learner's kanji and the new column on `cards` |
| `apps/api/internal/dictionary/domain/` | `Kanji`, and `SplitReading`, the splitting rules |
| `apps/api/internal/dictionary/infrastructure/kanjidic/` | New: reads the XML. The only place that knows the format of KANJIDIC2 |
| `apps/api/internal/dictionary/infrastructure/edrdg/` | A second fixed address |
| `apps/api/internal/dictionary/application/`, `infrastructure/persistence/postgres/` | Kanji in the search result, and a load for kanji |
| `apps/api/internal/card/` | Kanji choices on create, `KanjiStatuses`, the front rule, a `Clock` port |
| `apps/api/internal/interfaces/graphql/`, `platform/server/router.go` | Schema, mappers, prices |
| `apps/api/internal/platform/dbadmin/`, `test/database/cleanup.go`, `cmd/browserdb/` | The new tables: read only rights, cleaning, sample data |
| `apps/api/cmd/{dictionary,download,migrate}/` | Load, download and check kanji |
| `apps/api/test/dictionary/` | A sample of KANJIDIC2, with its licence note |
| `infrastructure/production/dictionary_update.asl.json`, `.tf`, `infrastructure/README.md` | Two more steps, a longer limit, two more failures explained |
| `apps/web/src/screens/` | New `KanjiChoices` and `kanjiChoice.ts` (pure rules). Changes in `NewCardForm`, `CardForm`, `CardRow`, `StudyCard`, `DeckNotice`, `AboutScreen`, `WordSearch` |

### Data model

| Table | Column | Type | Rules |
|---|---|---|---|
| `dictionary_kanji` | `literal` | `TEXT` | Primary key, one character |
| | `content` | `JSONB` | Required: `{"on": ["セ"], "kun": ["よ"], "meanings": ["generation", "world"]}`, as in the file |
| `dictionary_kanji_source` | `id`, `source_date`, `loaded_at`, `kanji_count` | | Same rules as `dictionary_source`: at most one row |
| `learner_kanji` | `user_id` | `UUID` | Foreign key to `users`, `ON DELETE CASCADE` |
| | `kanji` | `TEXT` | Primary key with `user_id` |
| | `card_id` | `UUID` | Optional, unique, foreign key to `cards`, `ON DELETE CASCADE`. Null means "I know it" |
| `card_kanji` | `card_id` | `UUID` | Foreign key to `cards`, `ON DELETE CASCADE` |
| | `position` | `INTEGER` | 0 or more. Primary key with `card_id`. Counts the kanji of the front, from 0 |
| | `kanji` | `TEXT` | Required. For `々`, the kanji it repeats |
| | `reading` | `TEXT` | Required, not empty |
| `cards`, new | `kanji_word` | `TEXT` | Required, `DEFAULT ''`. The word that brought the kanji in. Not empty only on kanji cards |

No foreign key points to a `dictionary_*` table, because a load replaces every row there. Feature 22 can add an index on `card_kanji(kanji)` when it needs one.

**States of a kanji, for one learner**:

| From | What you do | To |
|---|---|---|
| New (no row) | Save with **Learn** | Has a card |
| New | Save with **I know it** | Known (row without a card) |
| Known | **Learn it after all**, and save | Has a card |
| Has a card | Delete the card | New. The cascade removes the row |

### Splitting a reading

`domain.SplitReading(writing, reading string, readings map[string]Kanji) (parts []Part, ok bool)` is a pure function. A `Part` is a kanji and its sound in this word, in hiragana.

1. Turn katakana into hiragana in both texts. The long vowel mark `ー` stays, and counts as kana. Walk through the writing one character at a time.
2. Kana in the writing must match the reading exactly. `ヶ`, `ヵ` and `ケ` between kanji may also be `か`, `が` or `こ`.
3. **Only one place with a kanji** (`々` counts as a place, so `人々` has two): it gets whatever the kana around it leaves over, so `食べる` gives `た`. This needs no list of readings.
4. **Two or more places**: each kanji must match one of its candidates. `々` uses the candidates of the kanji before it.
5. Pick the split with the lowest total cost. If two different splits share that cost, there is no split. Never guess. Splits are different only if the kana of a part differ: KANJIDIC2 lists some readings twice, such as `て` and `て-`, and that is no tie. Keep only the lowest cost for each text, also in the remembered results.

| Candidate, from KANJIDIC2 | Example | Cost |
|---|---|---|
| An on'yomi, or a kun'yomi before its dot. Leave out any `-` | `世` セ → `せ` | 0 |
| A kun'yomi with its ending | `話` はな.し → `はなし` | 1 |
| The noun form of a verb, only if the ending is in the `う` row: its last kana moves to the `い` row. For `る` after an `い` or `え` sound, also the form without `る` | `込` こ.む → `こみ`, `受` う.ける → `うけ`, `帰` かえ.る → `かえり` | 1 |

| Sound change, added to a candidate | Example | Cost |
|---|---|---|
| The first sound becomes voiced, or `は ひ ふ へ ほ` becomes `ぱ ぴ ぷ ぺ ぽ`. Not at the start of the word | `紙` かみ → `がみ` in `手紙`, `本` ほん → `ぽん` in `一本` | 1 |
| A last `つ`, `ち`, `く` or `き` becomes `っ`. Not at the end of the word | `学` がく → `がっ` in `学校` | 1 |

- There is no split if a character is neither kana nor a kanji with candidates, or if the word has more than 20 different kanji.
- Remember results by position in the word and the reading, so a long word can't take exponential time.
- `今日` and `大人` fail by themselves, because no candidates add up. `明日` as `あした` must fail too: test that `明` and `日` never match by chance.
- Names in KANJIDIC2 (`nanori`) are not candidates. They would create false matches.
- **Check the quality**: `go run ./cmd/dictionary -check-splits` reads the local database. It prints the share of common writings with two or more kanji that split (the number for AC-17), the same share for all common writings with kanji, 100 random splits from the first group (fixed seed), and the common words that failed. A rule may be added in slice 1 to reach AC-17. A list of exceptions kept by hand may not.

### API surface

| Operation | New inputs | New outputs | Auth | Key errors |
|---|---|---|---|---|
| `searchDictionary` (query) | none | `kanjiSourceDate`, `kanji`, and `parts` on each form | bearer | as today |
| `createCard` (mutation) | `kanji: [CardKanjiInput!]`, optional | none, it still returns the word's card | bearer, and you must own the deck | `BAD_USER_INPUT`, `NOT_FOUND`, `UNAUTHENTICATED` |
| `updateCard` (mutation) | none | none | as today | `BAD_USER_INPUT` for a new front on a kanji card |
| Every `Card` | | `inWord`: null unless it is a kanji card | as today | |

```graphql
# Added to the existing type DictionarySearch:
type DictionarySearch {
    "The date of the kanji data (YYYY-MM-DD). Null when none is loaded: then `kanji` is empty and every `parts` is null."
    kanjiSourceDate: String
    "Every kanji in any `parts`, each one once. One that KANJIDIC2 lacks has no meanings, and its real status."
    kanji: [DictionaryKanji!]!
}

type DictionaryKanji {
    literal: String!
    "The first three at most. Empty when the dictionary has none in English."
    meanings: [String!]!
    status: KanjiStatus!
}

"What the authenticated user has for a kanji."
enum KanjiStatus { NEW HAS_CARD KNOWN }

# On DictionaryForm:
#   "How each kanji of the front sounds, in order. Empty without kanji. Null when the word can't be split."
#   parts: [KanjiPart!]
type KanjiPart {
    "For the repeat mark 々, the kanji that it repeats."
    kanji: String!
    reading: String!
}

input CardKanjiInput {
    kanji: String!
    "One for each time the kanji is in the front, in order. An empty text: no reading."
    readings: [String!]!
    "Left out or null: nothing changes for this kanji. Only its readings are stored."
    choice: KanjiChoice
    "The back of the kanji card. Required with LEARN, ignored otherwise."
    meaning: String
}

enum KanjiChoice { LEARN KNOWN }
```

**Rules of `createCard` with `kanji`**, in the card domain. Each failure is `BAD_USER_INPUT` and saves nothing:
- `kanji` needs a `dictionaryEntryId`.
- Each `kanji` is exactly one kanji character and never `々`. It appears once in the list, is in the front, and has as many readings as places in the front. `々` counts as the kanji before it. At most 20 kanji.
- Each reading follows the card's own reading rule, and each meaning the rule for a card's back.
- `LEARN` is refused when the front is only that kanji.
- The parts don't have to add up to the reading. That is on purpose: the learner is trusted with odd words.

The contexts must not import each other, so the card domain has its own small `isKanji`, based on `unicode.Han`. Prove with a test that Go counts `々` in it.

**Prices** (`router.go`). A page of 50 full cards costs exactly 1,000 today, and `inWord` makes it 1,050:

| Constant | Now | New | Why |
|---|---|---|---|
| `ComplexityLimit` | 1,000 | 1,050 | One more field on 50 cards |
| `StudyStatsCost` | 200 | 210 | At 200, five would fit in a request, and today four do |
| `DictionarySearchCost` | 100 | 105 | At 100, ten would fit, and today nine do. A search also does more work now |
| `KanjiInputCost` | none | 10 | `createCard` pays this for each kanji, at most 20 times. Five words with 20 kanji fit in a request, and six don't |

`DictionarySearch.kanji` costs its children times 10. `parts` counts as one item, like the other lists inside an entry. Two full searches still fit in one request and three don't. Extend the cost tests, and update the comments that name 1,000.

### Search

- The repository reads the kanji rows in the same read only transaction as the entries, with one query: `literal = ANY(...)`, for the kanji of every writing that isn't `searchOnly`. So a load in between can't mix versions.
- `DictionaryService` calls `SplitReading` for each form with a reading.
- The resolver then calls `CardService.KanjiStatuses(ctx, userID, literals)` once for the page, next to `FindSavedWords`. Skip it when there are no kanji.
- `ListCardsForWords` matches a front only where `kanji_word = ''` (AC-16).

### Saving

`CardService.Create` checks all input, then the deck, then the entry, as today. Then one repository method runs one transaction (`pgx.BeginFunc`, so the repository takes the pool):

1. Insert the word's card, with today's `ON CONFLICT` on the request ID. If the returned card isn't the new one, this is a repeat: return it and stop.
2. Insert its `card_kanji` rows. Skip empty readings.
3. For each kanji with a choice, **sorted by the kanji**, claim its row:

```sql
-- name: ClaimLearnerKanji :one
-- The update changes nothing. It locks the row, so a second save of the same
-- kanji waits here and then sees the card that the first one made.
INSERT INTO learner_kanji (user_id, kanji) VALUES ($1, $2)
ON CONFLICT (user_id, kanji) DO UPDATE SET kanji = EXCLUDED.kanji
RETURNING card_id;
```

4. With `LEARN` and no `card_id`: insert the kanji card, and set `card_id`. With `KNOWN`, or with a `card_id` already there: nothing more.

- Always claim in sorted order. Two saves that share two kanji could otherwise wait for each other forever (a deadlock).
- **The order in Study** comes from `created_at`, which `newCards` already sorts by. The word gets `now`. The kanji get `now` minus 1 microsecond for the last one, minus 2 for the one before it, and so on, in the order in which each first appears in the front. One microsecond is the smallest step that Postgres stores. The review context doesn't change.
- **Time** comes from a new `Clock` port in the card context, and `NewCard` takes `now`. The project's rules ask for this when the context changes. The `user` and `deck` domains stay as they are.
- **A kanji card** has the kanji as its front, its first stored reading in this word, the meaning as its back, and the word's front in `kanji_word`. It has no dictionary entry and no request ID.
- **Editing a word's front** deletes its `card_kanji` rows in the same transaction, because they describe the old writing. Editing anything else keeps them.
- `Card.Edit` returns the new `ErrKanjiFront` (`apperror.Invalid`, "the front of a kanji card can't change, delete the card instead") if the front differs.

### Loading KANJIDIC2

- **Address**: `https://www.edrdg.org/pub/Nihongo/kanjidic2.xml.gz`. Checked on 2026-12-28 by its headers only: HTTPS, 1.5 MB, made that day. The file itself was not opened.
- **Prove first**: the header has a date (`date_of_creation` from memory), and a meaning without `m_lang` is English. Stop if there is no date.
- **Keep** `literal`, the readings `ja_on` and `ja_kun`, and the English meanings. Leave out everything else, the SKIP codes above all: they have their own terms, which forbid commercial use.
- **Load**: one transaction with its own lock number. Delete, copy, compare, commit. Reuse `CheckDate`, `CheckSize` and `SkipUnchanged`. About 13,100 small rows need no `VACUUM` of their own.
- `kanjidic` has its own errors for a file that is cut off, has no date or isn't KANJIDIC2. Add them to `refusals`, so they become `LoadRefused`.
- A file in which fewer than half of the kanji have a Japanese reading is refused too (`domain.ErrNoReading`), because its format probably changed. No option skips this check.

| Function and action | Input | Result |
|---|---|---|
| `download` | `dictionary`: `words` or `kanji`. Left out means `words`. Anything else is refused | `file`, `bytes`. The kanji file is `updates/kanjidic2-<UTC day>.xml.gz` |
| `dictionary`, `update_kanji` | `file` | `sourceDate`, `unchanged`, and after a load `kanji` (how many) and `seconds` |
| `operator`, `load_kanji` | `file`, `allowSmaller`, `allowOlder` | The same, without `unchanged` |
| `go run ./cmd/dictionary -kanji <path>` | A local file | The same. Refuses a database on another machine |

- **Workflow**: `Download`, `Load`, `DownloadKanji`, `LoadKanji`, one after another. The new steps copy the time limits and retries of the first two. The whole workflow gets 8 hours in place of 4, because the slowest possible run takes about 7 and a half.
- The failure alarm covers all four steps. There is no age alarm for kanji: the one for words already notices a workflow that stopped, and nobody has confirmed how often the kanji date changes.
- No new role or setting. Both functions already have the right to `updates/*`.

### The page

**Design source**: the existing Paper style. The kanji go between Back and **Add card**, so they are next to the button that has focus.

```text
Back     [ world; society                  ]

Kanji in this word
 世  Reading [ せ   ]   (•) Learn  ( ) I know it
     Meaning [ generation; world            ]
 間  Reading [ けん ]   You have it.

( Add card )
```

- **Each new kanji** is a `fieldset` whose legend is the kanji, with `lang="ja"`. The meaning box shows only with **Learn**, and is `required` then.
- **Known**: "You know it." and **Learn it after all**, which turns the row into a new one set to **Learn**. Move focus to its meaning box, because the button goes away.
- **A kanji that appears twice**, such as `日` in `日曜日`, has one row with a box for each place: "Reading of 日, 1 of 2".
- **Which list shows**: the kanji belong to the front you used. Show and send them only while Front, trimmed, is that text. Keep your corrections while they are hidden.
- **A word that is only one kanji**, such as `水` but not `食べる`, shows no section. Send its reading from the Reading box, if there is one, so feature 22 finds it later.
- **Can't split**: "今日 can't be split by its kanji." Only if `kanjiSourceDate` isn't null, and the front has kanji.
- **Keys**: the new boxes work like the others in the form. Only Ctrl+Enter or Cmd+Enter sends, and never while a Japanese keyboard composes.
- **Statuses** are those of the moment you pressed **Use this word**. If you got a card for the kanji since, the API skips it (AC-9). If you marked it as known in another tab since, an old **Learn** still adds a card. That is accepted: it is rare, and you can delete the card.
- **Repeating a failed save**: the same request ID goes again only if the kanji choices are the same too. Otherwise it is a new card, as with the texts today.
- **After a save**, the list refreshes as today and brings the kanji cards. The message can't give a number, because the API returns only the word's card.
- **Study**: "in 世間" is part of the question, so it goes inside the `h2`, on its own line and smaller. `StudyQueue`, `Cards`, `CreateCard` and `UpdateCard` ask for `inWord`, or an edited kanji card would lose the line.
- **Card list**: "in 世間" under the front, and in the names of the Edit and Delete buttons, so two cards `水` can be told apart. The edit form shows the front of a kanji card as read only, with a short reason.
- **Credit**: the line under the results stays as it is. The kanji section has its own, because it can outlive the results: "Kanji: KANJIDIC2 by EDRDG, CC BY-SA 4.0, 2026-12-28.", with the same links and `kanjiSourceDate`. The About page adds KANJIDIC2 to its statement. The project page of KANJIDIC2 has moved. Its link was checked on 2026-12-28, and works.

### Value sourcing

| Action | Value produced or displayed | Source |
|---|---|---|
| Search | `parts` | `SplitReading` of the form, with `dictionary_kanji.content` |
| Search | `meanings` | The first three in `dictionary_kanji.content` |
| Search | `status` | `learner_kanji` of the user in the token: no row, a row with a card, or a row without |
| Search | `kanjiSourceDate` | `dictionary_kanji_source.source_date`. No row: null |
| Form | Meaning box | `meanings`, joined with `; ` |
| Form | Date in the credit | `kanjiSourceDate` |
| Form | "can't be split" | `parts` is null, and `kanjiSourceDate` isn't |
| Save | Deck of the kanji cards | The word's `deckId` |
| Save | Reading of the kanji card | The first reading in its `readings` that isn't empty |
| Save | `kanji_word` | The word's front, trimmed |
| Save | `position` | The place of the kanji in the front |
| Save | `created_at` | `Clock`, minus the steps above |
| Message | "with its kanji" | The request had at least one `LEARN` |
| Study, card list | "in 世間" | `cards.kanji_word` as `inWord` |
| Quality check | Which words are common | The `common` flag of the writing in `dictionary_entries.content` |

### Key invariants

- One learner has at most one kanji card for each kanji. The primary key of `learner_kanji` enforces it.
- A row in `learner_kanji` with a card always points to a card whose front is that kanji.
- A word, its readings and its kanji cards are saved together or not at all.
- Only a load changes `dictionary_kanji`, and a load never changes a card.
- The dictionary context knows nothing about learners or cards.

### Security model

- The user ID for `learner_kanji` comes only from the token. A test with two users proves AC-16.
- Ownership of the deck is checked before the entry and before any write, and another user's deck gives `NOT_FOUND`.
- `dictionary_kanji` and `dictionary_kanji_source` join `readOnlyTables`, so the API can't change them.
- `download` still can't be sent to another address: its input only picks one of two constants.
- No personal or regulated data is added, beyond which kanji a learner knows.

### Critical test scenarios

Splitting, with a table of real words:
- `世間`, `手紙`, `学校`, `一本`, `食べる`, `人々`, `日曜日`, `受付`, `一ヶ月` split as expected. `今日`, `大人`, `明日` as `あした`, and `ＣＤ` don't, verifies **AC-1**, **AC-4**
- Two equally cheap splits give none. A word with 20 kanji ends quickly, verifies **AC-4**
- The check on the full dictionary, by hand, verifies **AC-17**

Against a real Postgres:
- Save `世間`, then list new cards: `世`, `間`, `世間`. Save `世界`: only `界` and `世界` are added, verifies **AC-8**, **AC-9**
- Two saves at the same moment that share two kanji in opposite order: both words are saved, each kanji once, and no deadlock, verifies **AC-9**
- The same request twice, also at the same moment, adds one set of cards, verifies **AC-8**
- A failure at the last kanji leaves no card and no row, verifies **AC-8**
- Known, then learned, then the card deleted: the status is `KNOWN`, `HAS_CARD`, `NEW`, verifies **AC-2**, **AC-3**, **AC-13**
- A refused, cut off or too small kanji file leaves the old kanji, and the words untouched, verifies **AC-18**
- `tora_app` can't write to the two new dictionary tables, verifies **AC-18**

API:
- Each broken rule of `createCard` gives `BAD_USER_INPUT`, and nothing is saved. Another user's deck gives `NOT_FOUND`. No token gives `UNAUTHENTICATED`, verifies **AC-8**, **AC-10**
- Another user's `世` doesn't change your status. A kanji card `水` doesn't mark the word `水` as saved, verifies **AC-16**
- A new front on a kanji card is refused. A new front on a word deletes its readings, verifies **AC-10**, **AC-14**
- A full page of 50 cards fits. Five `studyStats`, ten small searches and three full ones don't, verifies **AC-12**, **AC-20**

Web:
- Use `世間` and press Enter: the request has both kanji, verifies **AC-1**, **AC-11**
- Change Front and change it back: the corrections are still there. Empty it, and they are gone. Undo brings back the earlier word with its kanji, verifies **AC-7**
- No kanji data: no section and no message, verifies **AC-15**
- `水` shows no kanji section and sends its reading. `水曜日` offers `水`, verifies **AC-5**
- A kanji without a meaning shows its reading and no choice, and sends no choice, verifies **AC-6**

Browser test: the keyboard path from the search to Study, 375px, accessibility and the credit, verifies **AC-12**, **AC-19**, **AC-21**.

## Migration plan

**Strategy**: only additions, so the API version before works with the new tables.

**Phases**:
1. Deploy the API and the web app. Until kanji data is loaded, everything looks as today (AC-15).
2. Apply Terraform after the deploy, not before it and not shortly before Monday 12:00 UTC. The new steps need the new code: the old `download` ignores its input and would fetch the words again.
3. Start the update by hand, and read its result.
4. Run `measure_dictionary`, and write the numbers in `verify.md`.

**Rollback**: revert the code of the API and the web app, but **keep both migration files**, and deploy. Without the files, the migration step fails, because the database is ahead of them. Don't use the workflow's own way back to an earlier API version: it moves only the API, and the new web app needs `inWord`. A deploy whose check fails is no problem, because the web app isn't uploaded then. Kanji cards then look like ordinary cards, without "in 世間", and can still be studied. Put the workflow back too, or its last two steps fail each week.

**Risks**: an older API could change the front of a kanji card, or leave readings behind when a word's front changes. Both are harmless and rare.

## Build plan

The order follows Tracer Bullet: one word and its kanji from the file to Study first, on local data. The quality check comes early, because everything rests on it.

**Slice 1: 世間 and its kanji, from the file to Study**
1. [x] Prove the date and the format on the real `kanjidic2.xml.gz`, and pick the kanji of the sample, with its licence note, satisfies **AC-18**
2. [x] Add migration `000013`, `Kanji`, the `kanjidic` reader, the load and `cmd/dictionary -kanji`, satisfies **AC-18**
3. [x] Add `SplitReading` and `-check-splits`. Measure on the full dictionary, and stop if AC-17 misses, satisfies **AC-4**, **AC-17**
4. [x] Add migration `000014`, the `Clock` port, and the transaction in `createCard` with its rules, satisfies **AC-8**, **AC-9**, **AC-10**
5. [x] Add `kanji`, `parts` and `kanjiSourceDate` to the search, `inWord` to `Card`, and the new prices, satisfies **AC-1**, **AC-12**, **AC-16**, **AC-20**
6. [x] Show the kanji in the form with **Learn**, save them, and show "in 世間" in Study. Credit KANJIDIC2 in the kanji section, satisfies **AC-1**, **AC-11**, **AC-12**, **AC-19**

**Slice 2: the choices and the odd cases**

7. [x] Add **I know it**, **You have it** and **Learn it after all**, satisfies **AC-2**, **AC-3**
8. [x] Add the line for words that can't be split, words of one kanji, kanji without a meaning, and the state without kanji data, satisfies **AC-4**, **AC-5**, **AC-6**, **AC-15**
9. [x] Handle an edited front, Undo, **Remove link** and a repeated save, satisfies **AC-7**, **AC-8**
10. [x] Refuse a new front on a kanji card, clear readings when a word's front changes, and show "in 世間" in the card list, satisfies **AC-10**, **AC-12**, **AC-13**, **AC-14**

**Slice 3: proven and in production**

11. [x] Load the sample in `cmd/browserdb`, extend the browser test, and add KANJIDIC2 to the About page, satisfies **AC-19**, **AC-21**
12. [x] Add `update_kanji`, `load_kanji`, the second download, the two steps of the workflow, the read only rights, and the README, satisfies **AC-18**
13. [ ] Release with the plan above, and measure, satisfies **AC-18**, **AC-20**

## Consequences

**Positive**:
- You meet the parts before the word, with no typing in the usual case.
- Features 20 to 22 get what they build on: one card for each kanji, and the reading of each kanji in each word.
- The time in new cards comes from a clock that tests can control, which closes part of a known gap.

**Negative / tradeoffs**:
- A word with two new kanji uses 3 of your 20 new cards for the day.
- The splitting rules are yours to maintain. They will miss some words that a person could split, and those kanji are then not offered.
- A split can be wrong and still look right. Only your eye catches it.
- "in 世間" hints at the meaning a little, so the kanji alone may feel harder later.
- `createCard` now does several things, and is the longest transaction for a learner's data.
- The weekly update has twice as many steps that can fail.
- Feature 22 will not know the kanji of words you saved before this.

**Neutral**:
- Known kanji are saved only together with a word, so closing the form forgets the choice.
- The kanji card keeps "in 世間" also after you delete that word.

## Follow-up

- [ ] After the build, update `docs/known-gaps.md`: the entries about `time.Now()` in the card domain and about cards that don't know their Japanese
- [ ] After the build, `/sync` checks `.claude/rules/database.md` and the names of the private commands in the docs
- [ ] When feature 20 is designed, decide how `がみ` finds the story of `かみ`. `SplitReading` knows the link while it runs, but the database stores only `がみ`
- [ ] If many words you meet can't be split, consider letting the learner split them by hand

## References

**Project sources**:
- `AGENTS.md` and `.claude/rules/`: layers, ports, the clock, query prices, migrations
- `docs/domain.md`: one card for each kanji, no locked words, the order of learning
- `docs/adrs/context-integration.md`, `docs/adrs/review-scheduling.md`
- Specs 0006, 0008 and 0009

**Practices**: idempotency keys · one lock order to avoid deadlocks · one transaction for one user action · additive migrations

**Links** (checked on 2026-12-28):
- [EDRDG licence](https://www.edrdg.org/edrdg/licence.html): covers KANJIDIC2, asks for credit on each screen and a monthly update
- [KANJIDIC project page, saved copy](https://www.edrdg.org/wiki/KANJIDIC_Project.html): format, 13,108 kanji, terms of the SKIP codes
- [JmdictFurigana](https://github.com/Doublevil/JmdictFurigana): the ready made list that was not chosen
