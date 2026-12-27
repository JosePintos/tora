# 0008. Look up a word and save it as a card

**Date**: 2026-12-26
**Status**: In Progress

## Summary

You type a word on the deck page, pick the right entry and meaning, and Tora fills in the card for you. The words come from JMdict, a free Japanese and English dictionary, stored in your own Postgres database. A new read only `dictionary` part of the API searches it, and each saved card remembers which entry it came from. You load the dictionary with one private command, and can repeat it when a new version comes out.

This spec covers scope feature 17. It changes these earlier rules:

| Earlier rule | What changes |
|---|---|
| Scope feature 17: the data comes from JMdict and KANJIDIC2 | Only JMdict now. KANJIDIC2 moves to feature 19, the first one that shows it |
| [Spec 0006](../0006-card-management/index.md): the deck page starts with the new card form | "Find a word" comes before it (AC-1) |
| Spec 0006, AC-3: after adding a card, focus is in Front | A card that came from a search returns you to the search box (AC-14) |
| [Spec 0001](../0001-deploy-to-aws/index.md): the functions reach only the database | The operator function can also read one private S3 bucket |
| `.claude/rules/database.md`: foreign keys also between contexts | `cards.dictionary_entry_id` has none, on purpose |

## Requirements

**User stories**:
- As the learner, I want to find a word however I can type it, so that I don't write its reading and meaning myself.
- As the learner, I want to choose the writing and the meaning, so that the card matches how I met the word.
- As the learner, I want to add many words in a row, so that adding them doesn't take time from studying.
- As the owner, I want to load a new version of the dictionary safely, so that a bad file never breaks the app.

**Acceptance criteria**:

Finding a word
- **AC-1**: The deck page has a "Find a word" box above the new card form. Enter, or its button, runs the search, and one press sends one search. Enter that confirms a word on a Japanese keyboard doesn't.
- **AC-2**: Kanji, hiragana, katakana (full or half width) and romaji find a word: `食べる`, `たべる`, `タベル` and "taberu" all find `食べる`. Spaces and upper or lower case make no difference.
- **AC-3**: Words that match exactly come first, then words that start with what you typed. In each group, common words come first, then shorter ones. The order is always the same for the same data.
- **AC-4**: A search shows at most 20 words. If there are more, it says so and suggests typing more of the word.
- **AC-5**: When nothing matches, the page says so, suggests the dictionary form (`食べる`, not `食べました`), and offers **Add it by hand**. That button puts what you typed in Front and moves focus there.
- **AC-6**: If no dictionary has been loaded, the page says that, and not that the word doesn't exist. If a search fails, it shows why and offers **Try again**. Adding a card by hand works in both cases.
- **AC-7**: A screen reader hears how many words were found. A late reply to an earlier search never replaces the results of a newer one.

Choosing
- **AC-8**: Each result shows its writings with their readings, and its meanings with word type and usage notes in plain English. You can choose one writing, and tick one or more meanings. The first meaning that fits the writing is ticked at the start.
- **AC-9**: The suggested writing is the one you typed, if you typed kanji and the dictionary doesn't mark it as only for searching. Otherwise it is kana when the dictionary says that the word is usually written so, and else the most common writing. If you typed a reading, the suggestion uses that reading.
- **AC-10**: A result says "You have this word" and names the decks, if one of your decks has a card linked to the same entry, or with the same front as one of its usual writings. You can still save it. Another user's cards never count.

Saving
- **AC-11**: **Use this word** fills Front, Reading and Back. Back has one line for each ticked meaning. A word in kana gets no reading. All three stay editable, and nothing is saved until you add the card.
- **AC-12**: If the form held text, it is replaced, and **Undo** brings all of it back.
- **AC-13**: The form shows which dictionary word it is linked to, with a **Remove link** button. Emptying Front removes the link too. A card saved with the link stores the number of the entry, and editing the card later keeps it. A card without a link works as before.
- **AC-14**: After you add a card that came from a search, the search box and the results are empty and focus is in the search box, unless you moved it elsewhere. After a card typed by hand, focus goes to Front, as today.
- **AC-15**: `createCard` refuses an entry that doesn't exist with `BAD_USER_INPUT`, and saves nothing. The form keeps your text. Sending the same new card again after a lost reply still leaves one card.

Data and credit
- **AC-16**: One private command loads a dictionary file, and can be repeated. While it runs, searches work with the old data. Existing cards don't change, also when their entry is gone from the new file.
- **AC-17**: A load changes nothing if the file is unreadable, cut off or not JMdict, if it holds fewer than 90% of the entries you have now, if it is older than the data you have, or if another load is running. You can switch off the 90% check and the date check, each on purpose and for one load.
- **AC-18**: Results credit JMdict and EDRDG, with links to the project and the licence, and the date of the data. An About page with the full credit is linked from every page of a signed in user.
- **AC-19**: Only signed in users can search. The API's database user can read the dictionary but can't change it. Only the operator function can read the bucket, and the bucket isn't public.

Quality
- **AC-20**: On the production database with the full dictionary, 95 of 100 searches take under 100 ms in the database, measured from the operator function. In the browser, results show within 1 second once the API is awake, in at least 9 of 10 searches timed from Enter in its performance tools. The size of the tables is recorded in `verify.md`.
- **AC-21**: The new parts meet spec 0006, AC-18: a 375px wide screen without sideways scrolling, controls at least 44px high, text fields at 16px or more, and WCAG 2.2 AA in light and dark.
- **AC-22**: The browser test finds a word by typing romaji, saves it using only the keyboard, and sees "You have this word" when it searches again.

**Out of scope**: turning changed verb forms back into the dictionary form, searching by English meaning, kanji data, names of people and places, languages other than English, linking a card that already exists, changing or removing a link after saving, showing the link on a saved card, a page for each word, a search in the address, and automatic monthly updates (feature 18).

## Decision

**Chosen option**: Option 1: JMdict in your own Postgres, as one JSON document for each entry plus a table of search terms, loaded by the operator function from a private S3 bucket.

**Implementation skills**: `terraform-style-guide` (`hashicorp/agent-skills`, `.claude/skills/terraform-style-guide/`), for the bucket and the network. `playwright-best-practices` (`currents-dev/playwright-best-practices-skill`, `.claude/skills/playwright-best-practices/`), only for the browser test. The conventions in `apps/web/AGENTS.md` override parts of the second.

## Rationale

Reasoning and options: see [rationale.md](rationale.md).

## Feature design

### Files

| Place | Change |
|---|---|
| `apps/api/migrations/000011_create_dictionary.{up,down}.sql` | New: three tables |
| `apps/api/migrations/000012_add_dictionary_entry_to_cards.{up,down}.sql` | New: the column on `cards` |
| `apps/api/sql/queries/dictionary.sql`, `cards.sql` | The search, the load, and the queries for linked cards |
| `apps/api/internal/dictionary/domain/` | `Entry`, the search key, the forms and their order, the size rule |
| `apps/api/internal/dictionary/application/` | `DictionaryService` (search, entry exists), `LoadService`, and their ports |
| `apps/api/internal/dictionary/infrastructure/jmdict/` | Reads the XML. The only place that knows JMdict's format |
| `apps/api/internal/dictionary/infrastructure/persistence/postgres/` | Search and replace |
| `apps/api/internal/dictionary/infrastructure/s3file/` | Opens a file in the bucket. The only place that imports the S3 library |
| `apps/api/internal/card/` | The entry number on `Card`, the `DictionaryAccess` port, its adapter in `infrastructure/dictionaryaccess`, and `FindSavedWords` |
| `apps/api/internal/interfaces/graphql/` | `schema/dictionary.graphqls`, its resolver and mapper, and the new input on `createCard` |
| `apps/api/internal/platform/server/router.go` | The cost of a search |
| `apps/api/internal/platform/dbadmin/` | Read only rights on the dictionary tables |
| `apps/api/internal/platform/bootstrap/` | Wires both new services. It must not import `s3file`, or the API image gets the S3 library. So `cmd/migrate` connects `s3file` itself, an exception to the rule that only bootstrap wires adapters |
| `apps/api/cmd/migrate/` | Operator actions `load_dictionary` and `measure_dictionary` |
| `apps/api/cmd/dictionary/` | New: loads a file into the local database |
| `apps/api/test/dictionary/` | New: the sample file, embedded, with its licence note |
| `apps/api/test/database/cleanup.go`, `cmd/browserdb/` | Clean the new tables, and load the sample for the browser test |
| `infrastructure/production/` | The bucket, the private route to S3, and a role for the operator |
| `apps/web/src/api/dictionary.ts`, `cards.ts` | The search query, and the new input |
| `apps/web/src/screens/` | New `WordSearch`, `WordResult`, `wordChoice.ts` (pure rules) and `AboutScreen`. `NewCardForm` moves out of `DeckScreen.tsx` into its own file |
| `apps/web/src/layout/` | A footer with the About link |

### Data model sketch

One entry has many terms, and many cards can point to one entry.

| `dictionary_entries` | Type | Rules |
|---|---|---|
| `id` | `INTEGER` | Primary key. JMdict's own number (`ent_seq`), above 0 |
| `content` | `JSONB` | Required. The shape below |

| `dictionary_terms` | Type | Rules |
|---|---|---|
| `entry_id` | `INTEGER` | Required, foreign key to `dictionary_entries`, `ON DELETE CASCADE` |
| `term` | `TEXT COLLATE "C"` | Required. The search key of one writing or reading |
| `common` | `BOOLEAN` | Required. True if any writing or reading with this key is common |
| | | Primary key (`entry_id`, `term`). Index on (`term`) `INCLUDE (entry_id, common)` |

| `dictionary_source` | Type | Rules |
|---|---|---|
| `id` | `BOOLEAN` | Primary key, `DEFAULT TRUE CHECK (id)`, so there is at most one row |
| `source_date` | `DATE` | Required. The date inside the JMdict file |
| `loaded_at` | `TIMESTAMPTZ` | Required |
| `entry_count` | `INTEGER` | Required, above 0 |

| `cards`, new column | Type | Rules |
|---|---|---|
| `dictionary_entry_id` | `INTEGER` | Optional, above 0. **No foreign key**: a load replaces every entry, and a card must outlive its entry. Say so in a comment in the migration |

The shape of `content`, written and read only by the Postgres adapter:

```json
{
  "writings": [{ "text": "世間", "common": true, "notes": [], "searchOnly": false, "demoted": false }],
  "readings": [{ "text": "せけん", "common": true, "notes": [], "searchOnly": false,
                 "demoted": false, "noWriting": false, "onlyWritings": [] }],
  "meanings": [{ "wordTypes": ["noun"], "notes": [], "usuallyKana": false,
                 "glosses": ["world", "society"], "onlyFor": [] }]
}
```

### Reading JMdict

The loader reads the official English file, `JMdict_e.gz`, piece by piece with Go's `encoding/xml`. It accepts the file packed with gzip or not, and tells which by its first two bytes. Memory use must not grow with the file.

- **Short codes.** The file writes word types as XML entities, such as `&vt;`, and defines them at its top. Go's reader doesn't load those definitions. Read them from the `DOCTYPE` directive, and set `Decoder.Entity` so that each code stands for itself. Prove this on the real file first: the rest depends on it.
- **Plain words.** A table in `jmdict` turns the codes into short labels, such as `vt` into "transitive verb". A code that isn't in the table gets the description from the file, so a new code never stops a load.
- **What to keep:**

| JMdict | Tora |
|---|---|
| `ent_seq` | `id` |
| `keb`, `reb` | The text of a writing or a reading |
| `ke_pri`, `re_pri` with `news1`, `ichi1`, `spec1`, `spec2` or `gai1` | `common` |
| `ke_inf`, `re_inf` | `notes`. The codes `sK` and `sk` set `searchOnly` instead. The codes `rK`, `oK`, `iK`, `ok`, `ik` and `rk` (rare, outdated or irregular) also set `demoted` |
| `re_nokanji`, `re_restr` | `noWriting`, `onlyWritings` |
| `pos` | `wordTypes`. A meaning without any takes those of the meaning before it |
| `misc`, `field`, `dial`, `s_inf` | `notes`, in this order. The code `uk` sets `usuallyKana`, and also gives the note "usually written in kana" |
| `gloss` | `glosses`. Keep only English: no `xml:lang`, or `eng` |
| `stagk`, `stagr` | `onlyFor` |

- Leave out a meaning without an English text, and an entry without a meaning or a reading. Skip entry `9999999`, which only describes the file.
- The date comes from the comment `JMdict created: YYYY-MM-DD`. A file without it is refused, and so is one that ends before `</JMdict>`.

### The search key

`domain.SearchKey(text string) (string, error)` is the only function that makes a key. The loader uses it for each writing and reading, and the search for what you typed.

1. Refuse control characters. Postgres refuses the null character, and that would count as an internal error and send you an alert.
2. Normalize with NFKC, which joins full and half width (`golang.org/x/text/unicode/norm`, now a direct dependency).
3. Make it lower case, and remove all spaces.
4. Turn katakana into hiragana: `U+30A1` to `U+30F6`, `U+30FD` and `U+30FE`, each minus `0x60`. The long vowel mark `ー` stays. This is the same rule as `searchKey` in the web client.

**In a search**, the key must have 1 to 100 characters. The service checks this, not `SearchKey`, so a long term in the file is fine. **In a load**, skip a term that can't become a key, count it, and go on. An entry left without any term is skipped and counted too. If two writings or readings of an entry have the same key, store one term, which is common if either is.

Two new errors, both `apperror.Invalid`: `ErrEmptySearch` ("type a word to search for") and `ErrBadSearch` ("search text must be up to 100 characters, without control characters").

**Romaji** becomes kana in the browser, with the rule that the card search already has. Use `searchWords(typed)` from `cardSearch.ts`, which first cleans the text, so "Taberu", wide letters and wide spaces work too. If every word has a `kana`, send them joined. Otherwise send the text as you typed it. Don't call `romajiToKana` directly: it accepts only text that is already clean.

### The search

```sql
-- name: SearchDictionary :many
WITH found AS (
    SELECT entry_id,
           MIN(CASE WHEN term = @key AND common THEN 0
                    WHEN term = @key THEN 1
                    WHEN common THEN 2
                    ELSE 3 END) AS rank,
           MIN(char_length(term)) AS length
    FROM dictionary_terms
    WHERE term >= @key AND term < @key || chr(1114111)
    GROUP BY entry_id
    ORDER BY rank, length, entry_id
    LIMIT @max_results
)
SELECT e.id, e.content
FROM found
JOIN dictionary_entries e ON e.id = found.entry_id
ORDER BY found.rank, found.length, e.id;
```

- `chr(1114111)` is the last character Unicode has, so the range holds every term that starts with the key. Don't use `LIKE @key || '%'`: with a parameter, Postgres may not use the index for it, and `%` in the text would act as a wildcard.
- Ask for 21 rows, return 20, and use the last one only for `hasMore`.
- Read the entries and `dictionary_source` in one read only `REPEATABLE READ` transaction. A load that ends in between can't mix two versions then.
- One kana, such as `し`, starts many thousands of terms. Measure it. If it misses AC-20, let a key of one kana match only exactly, and change AC-3 here first.

### Which writing to suggest

`Entry.Forms(key)` in the domain returns the possible fronts, best first, at most 12. A form is a front, an optional reading, `common` and `notes`:
- `common` is the flag of the writing. For a front in kana, it is the flag of the reading.
- `notes` are those of the writing, then those of the reading, each once.

Build them from the parts that aren't `searchOnly`:
- each writing with each reading that may go with it (`noWriting` and `onlyWritings` say which);
- each reading alone, as a front in kana without a reading.

Sort by these rules, in this order. Each one only breaks a tie of those before it:
1. The key has a character that isn't kana, and the front has that key.
2. Kana fronts first if the first meaning is `usuallyKana`. Otherwise writings first.
3. The reading, or the kana front, has the key.
4. A common front, then an ordinary one, then a `demoted` one. Use the mark, never the text of a note.
5. A common reading.
6. The order in the file.

If you type a writing that is `searchOnly`, the word is found, but rule 1 matches no form, so the other rules decide.

`Entry.UsualFronts()` returns the fronts that count for "You have this word": every writing that isn't `searchOnly`. If **any** meaning is `usuallyKana`, or the word has no writing, also every reading that isn't `searchOnly`. (To suggest a writing, only the first meaning counts, because that is the one you most likely want.) Without this limit, a card `こうしょう` would match every word that sounds like it.

### API surface

| Operation | Key inputs | Key outputs | Auth | Key errors |
|---|---|---|---|---|
| `searchDictionary` (query) | `text: String!`, 1 to 100 characters | `sourceDate`, `hasMore`, `entries` | bearer | `UNAUTHENTICATED`, `BAD_USER_INPUT` |
| `createCard` (mutation) | As today, and new: `dictionaryEntryId: ID`, optional | The card, as today | bearer, and you must own the deck | `UNAUTHENTICATED`, `NOT_FOUND`, `BAD_USER_INPUT` |

```graphql
type DictionarySearch {
    "The date of the dictionary data (YYYY-MM-DD). Null when no dictionary is loaded."
    sourceDate: String
    "Whether more entries match than the 20 returned."
    hasMore: Boolean!
    entries: [DictionaryEntry!]!
}

type DictionaryEntry {
    id: ID!
    "The ways to write the word on a card, best first for this search."
    forms: [DictionaryForm!]!
    meanings: [DictionaryMeaning!]!
    "The authenticated user's decks that already have a card for this word."
    savedInDeckIds: [ID!]!
}

type DictionaryForm {
    front: String!
    "In kana. Null when the front is kana."
    reading: String
    common: Boolean!
    notes: [String!]!
}

type DictionaryMeaning {
    wordTypes: [String!]!
    notes: [String!]!
    glosses: [String!]!
    "The writings or readings this meaning is limited to. Empty: it fits all of them."
    onlyFor: [String!]!
}
```

- The entry's number travels as an `ID`, and a new `mapper.ParseEntryID` reads it: a whole number from 1 to 2,147,483,647, else `BAD_USER_INPUT` "invalid id". An `Int` input would report a wrong value as an internal error, which `docs/known-gaps.md` describes.
- **Query cost**: `DictionarySearchCost` is 100. `DictionarySearch.entries` costs its children times 20. The lists inside an entry count as one item, because they arrive in the entry's own row. A full search costs about 340, so two fit in one request and three don't. Cover this in the complexity tests.
- Don't add the entry number to the `Card` type. Nothing reads it yet, and a full page of study cards is already exactly at the cost limit.

**Checking the entry.** The card context gets the port `DictionaryAccess.EnsureEntryExists(ctx, id int32) error`. Its adapter calls `DictionaryService.EntryExists`. A missing entry becomes `ports.ErrEntryNotFound`, an `apperror.Invalid`: "this word is no longer in the dictionary, search for it again or remove the link". `CardService.Create` checks the texts, then the deck, then the entry, then saves.

**"You have this word".** The `searchDictionary` resolver first calls `DictionaryService.Search`, then `CardService.FindSavedWords(ctx, userID, words)` once for the whole page. Each word is an entry number with its usual fronts. That keeps users out of the dictionary context, and it is one call for up to 20 results, so it needs no DataLoader.
- `DeckAccess` gets `OwnedDeckIDs(ctx, userID)`, which uses `DeckService.ListByOwner`. Ownership stays the deck context's rule.
- One query then finds the cards in those decks with one of the entry numbers or one of the fronts. The service matches them to the words, with each deck once, in the order of the deck list.
- Skip both queries when there are no results.

### Loading

`LoadService.Load(ctx, source, options)` uses two ports of the dictionary context:
- `EntrySource` gives the date of the file, then its entries one at a time. `jmdict` implements it over any `io.Reader`.
- `DictionaryStore.Replace(ctx, source, loadedAt, accept)` replaces everything. This one repository method owns the transaction, as the database rules ask. It calls `accept` with the dates and the counts before and after, so the rules themselves stay in the domain.

`Replace` runs all of this in **one transaction**:

1. Take `pg_try_advisory_xact_lock` with a fixed number. If it is taken, stop with "a load is already running".
2. Read the stored date, and count the entries there are now. Refuse a file with an earlier date, unless `allowOlder` is set. The same date is fine. Delete the terms, then the entries.
3. Read the file, and store each 1,000 entries and their terms with `COPY` (`pgx.CopyFrom`).
4. Compare the counts. `domain.CheckSize(before, after)` refuses fewer than 90%, unless `allowSmaller` is set, and always refuses 0.
5. Replace the row in `dictionary_source`, and commit.

Any error rolls everything back. Searches keep reading the old rows until the commit, because a Postgres reader never sees another transaction's unfinished work. Don't use `TRUNCATE`: it would block every search until the load ends. After the commit, run `VACUUM (ANALYZE)` on both tables. If only that fails, the load still counts, and the result says so.

| Command | Input | Result |
|---|---|---|
| Operator `load_dictionary` | `file` (the name in the bucket), `allowSmaller` and `allowOlder` (both optional) | `sourceDate`, `entries`, `terms`, `bytes` (size of the tables), `seconds`, `skipped` (terms and entries without a usable key), `warning` |
| Operator `measure_dictionary` | none | `searches`, `p50Ms`, `p95Ms`, `maxMs`, the slowest key, and `bytes`. It runs 50 fixed keys 20 times each through the real search. A Go constant lists them: 10 of one kana, 15 of two kana, 15 whole words in kana and 10 with kanji, with `し` and `こう` among them |
| `go run ./cmd/dictionary <path>` | A local file, `-allow-smaller` and `-allow-older` | The same as `load_dictionary`. Like `cmd/seed`, it refuses a database that isn't on this machine |

- `aws lambda invoke` gives up after 60 seconds and then **tries again**. Call the operator with `--cli-read-timeout 0`. The lock makes a second try harmless.
- The browser test doesn't touch S3: `cmd/browserdb` loads the sample through `LoadService`.

### Infrastructure

- **Bucket**: private and encrypted, with all public access blocked. It holds only dictionary files, and you upload them.
- **Private route to S3**: a gateway endpoint (a free route from your network to S3, without internet) on the main route table. Its policy allows only `s3:GetObject` on this bucket. The functions' security group also needs an outgoing rule for port 443 to the endpoint's prefix list, because today it allows only Postgres.
- **Rights**: the three functions share one role today. Give the operator its own, with the same network rights plus `s3:GetObject` on this bucket, so the API and migrate can't read it.
- **Operator function**: a timeout of 900 seconds, up from 300. Keep 512 MB, and raise it only if a load needs it.
- **Database user**: `dbadmin` gives `tora_app` rights on all tables at each deploy. In the same transaction, revoke `INSERT`, `UPDATE` and `DELETE` on the three dictionary tables. Skip a table that doesn't exist, because some tests use other migrations.

### The page

**Design source**: the existing Paper style. There is no design file.

```text
Find a word   [ せけん                     ] ( Find )
              Kanji, kana or romaji, such as sekai.

3 words found.
+--------------------------------------------------+
| 世間  せけん                                      |
| You have this word, in Reading list.             |
| Writing  (•) 世間 せけん   ( ) せけん              |
| Meanings [x] world; society            noun      |
|          [ ] people; the public        noun      |
| ( Use this word )                                |
+--------------------------------------------------+
Data: JMdict by EDRDG, CC BY-SA 4.0, 2026-12-01.

New card
From the dictionary: 世間   ( Remove link ) ( Undo )
Front ...
```

- **Search box**: a form with `role="search"`, and a single line input with `lang="ja"`, without autocorrect or capital letters. Ignore Enter while a Japanese keyboard composes, with the same check as `CardForm`, key code 229 included. An empty box sends nothing.
- **Data**: `useQuery` with the key `['dictionary', text]`, which starts only once you search. The key keeps late replies apart. Turn off the refresh when you return to the tab, and set `retry: false`, because the app's default sends a failed request twice. Limit each request to 30 seconds with `giveUp()`. Searching for the same text again calls `refetch()`, because the key doesn't change.
- **Keep "You have this word" right**: after a card is added, edited or deleted, call `invalidateQueries({ queryKey: ['dictionary'] })`. It covers every search, and loads the one on the screen again. The `refresh` helper matches only exact keys, so it doesn't fit here. After a card typed by hand, the results stay, and your choices in them too.
- **Results**: a list with one heading for each word. Writings are a radio group, shown only if there is more than one form. Show the first 5 meanings, and a button for the rest. Show `onlyFor` as "only for …".
- **First tick**: the first meaning whose `onlyFor` is empty, or holds the front or reading of the chosen form. If none fits, the first one. Changing the form later doesn't change your ticks.
- **Use this word** without a ticked meaning fills nothing, and says to tick at least one. It is `aria-disabled` while a card is being added.
- **Back text**: the ticked meanings in the order of the entry, one on each line, with their glosses joined by `; `. A text over 1,000 characters is left to the API's own message.
- **After Use this word**: focus moves to **Add card**, so a second Enter saves it. Use `ignoreHeldEnter`, or one long press would do both. The results stay, so you can change your mind.
- **Filling the form**: give `CardForm` a handle with a `fill(texts)` method that returns the texts it replaced. Don't pass the word as `initial`: the form goes back to `initial` after a save, and it sends a reading only if it differs from `initial`, so the reading would be lost.
- **Undo** shows only if the form held text. It restores the three texts and the earlier link, and goes away once you edit, add or fill again.
- **The link** lives in `NewCardForm`, next to the failed attempts. Compare it there too: the same texts with another link are a new card.
- **Focus after saving**: the card "came from a search" if it was sent with a link, or if **Add it by hand** filled the form. **Remove link** and emptying Front end that, and Undo restores what was true before. `CardForm` moves focus to Front by itself today, so let its caller choose another target. Keep its `focusIsFree` check.
- **Deck names** in "You have this word" come from the deck list that the page already loads. If a name isn't there, say only "You have this word".
- **Credit**: under the results, only when there are any. The About page, at `/about`, has the full statement, without a date: "Tora uses the JMdict dictionary file. It is the property of the Electronic Dictionary Research and Development Group (EDRDG), and is used in conformance with the Group's licence." Link JMdict to `https://www.edrdg.org/wiki/index.php/JMdict-EDICT_Dictionary_Project`, and the licence to `https://www.edrdg.org/edrdg/licence.html`. The text and both links are from memory: **check them on EDRDG's site before you publish**. The link to About is in a small footer on every signed in page. Check that Study, which fills the height of the screen, still fits.

### Value sourcing

| Action | Value produced or displayed | Source |
|---|---|---|
| Search | The text that is sent | What you typed, turned into kana if all of it is romaji |
| Search | The key | `SearchKey` of `text` |
| Search | Order and `hasMore` | The query above, with 21 rows |
| Search | `sourceDate` | `dictionary_source.source_date`. No row: null |
| Search | Forms, meanings and notes | `dictionary_entries.content`, with `Forms(key)` |
| Search | `savedInDeckIds` | `cards.dictionary_entry_id` or `cards.front`, in the decks that the user in the token owns |
| Result | Deck names | The `Decks` query, by ID |
| Result | "No dictionary is loaded" | `sourceDate` is null |
| Use this word | Front and Reading | The chosen form. No reading: empty |
| Use this word | Back | The glosses of the ticked meanings |
| Form | "From the dictionary: …" | The front of the form you used, kept next to the entry number |
| `createCard` | `dictionary_entry_id` | The `dictionaryEntryId` input, once the entry is found |
| `createCard` | Which `requestId` to send | A failed attempt with the same three texts and the same link, else a new ID |
| After adding | Where focus goes | The search box if the card was sent with a link or **Add it by hand** filled the form, else Front. See "Focus after saving" |
| Load | `source_date` | The comment in the file |
| Load | `loaded_at` | A `Clock` port of the dictionary context |
| Load | The bucket | `DICTIONARY_BUCKET`, from Terraform. The file name is the `file` input |
| Load | The date and number of entries before | `dictionary_source.source_date`, and a count, both inside the transaction |
| Measure | Times and size | The clock around each search, and `pg_total_relation_size` |

### Key invariants

- Only a load changes the dictionary, and a search sees one whole version of it.
- A key is made by one function, for the data and for the search.
- A load or an update never changes a card.
- A card's link never decides if the card works. Any code that reads it treats a missing entry as normal.
- The dictionary context knows nothing about users, decks or cards.

### Security model

- Every signed in user reads the same dictionary. It holds no personal data, and no regulated data is involved.
- `savedInDeckIds` comes only from the decks of the user in the token. A test with two users proves it.
- Meanings are shown as text, never as HTML.
- What you search for isn't stored or logged.
- The operator still can't be called by the deploy workflow.

### Configuration required

- `DICTIONARY_BUCKET`: the bucket's name, on the operator function only. Without it, `load_dictionary` stops with a clear message, and the other actions work.
- You need the file `JMdict_e.gz` from EDRDG. Before you publish, check its licence page for the exact credit it asks for.

### Release

1. Apply Terraform: the bucket, the route, the role and the timeout.
2. Deploy as usual. Both migrations work with the API version before them. Until the first load, the search says that no dictionary is loaded.
3. Upload the file, run `load_dictionary`, then `measure_dictionary`.

- The licence asks for a regular update, so the first load in production starts that clock. Decide feature 18 within a month of it. Until then, repeat step 3 by hand.
- Going back to an older API by hand while this web app is live breaks the search, and adding a linked card. Undo the web app too.

### Critical test scenarios

Domain and loader:
- The same key for `タベル`, `ﾀﾍﾞﾙ`, `たべる` and `た べる`. Refused: nothing, only spaces, 101 characters, a null character, verifies **AC-2**
- Forms: `有り難う` typed suggests that writing, and `ありがとう` suggests kana. `あす` suggests `明日` with `あす`. A reading limited to one writing never pairs with another. A search only form is found but not offered, verifies **AC-8**, **AC-9**
- The sample file: codes become labels, an unknown code gets its description, and word types carry over to the next meaning, verifies **AC-8**
- Every reading in the full file passes the card's own reading rule, or is listed. Run by hand, verifies **AC-11**

Against a real Postgres:
- Exact before longer, common before rare, and a stable order. 21 matches give 20 and `hasMore`. `%` and `_` match only themselves, verifies **AC-3**, **AC-4**
- The query plan of a prefix search uses the index with the full dictionary. Checked by hand with `EXPLAIN ANALYZE`, verifies **AC-20**
- A load that fails halfway, a cut off file and one with 89% of the entries leave the old data. So does an older file. `allowSmaller` and `allowOlder` each let in only their own case, verifies **AC-17**
- A term that can't become a key is skipped and counted, and two spellings with the same key give one term, verifies **AC-16**
- While a load is open, a search returns the old data, and a second load is refused, verifies **AC-16**, **AC-17**
- A card whose entry is gone after a load can be listed, studied, edited and deleted, verifies **AC-13**, **AC-16**
- `tora_app` can read the three tables but gets an error when it writes to them, verifies **AC-19**

API:
- Without a token: `UNAUTHENTICATED`, and nothing is read, verifies **AC-19**
- Another user's card for the same word doesn't show in `savedInDeckIds`. A card typed by hand with the same front does, verifies **AC-10**
- `createCard` with an unknown entry, "0", "abc" and a number that is too large: `BAD_USER_INPUT`, and nothing is saved. For a deck that isn't yours: `NOT_FOUND`, before the entry is checked, verifies **AC-15**
- The same `requestId` twice with a link leaves one card. Updating the card keeps the link, verifies **AC-13**, **AC-15**
- One search calls the card service once, whatever the number of results. Two searches fit in one request and three don't, verifies **AC-10**, **AC-20**

Web:
- "sekai", "Sekai" and wide "ｓｅｋａｉ" send `せかい`, "CD" sends "CD", and "ohayou gozaimasu" sends `おはようございます`, verifies **AC-2**
- Enter while composing sends nothing. The same text again sends one more request, a network error sends no second one, and an earlier reply that arrives late isn't shown, verifies **AC-1**, **AC-7**
- Use a word, change your mind and use another, then Undo: the first word is back, with its link, verifies **AC-12**, **AC-13**
- Use a word and add it: the request has the reading and the entry number. Everything is empty, and focus is in the search box, verifies **AC-11**, **AC-14**
- The network fails, then the same card is sent with the same ID. After **Remove link**, with a new one, verifies **AC-15**
- Nothing found, no dictionary, and a failed search each show their own message, and adding by hand works, verifies **AC-5**, **AC-6**

Browser test: romaji, the keyboard path, "You have this word", the credit, the About page, the layout at 375px and accessibility, verifies **AC-18**, **AC-21**, **AC-22**.

## Build plan

The order follows Tracer Bullet: one word from the file to a saved card first, on the sample data. Then the choices, the safety of the load, and production.

**Slice 1: one word from the dictionary to a card**
1. [x] Prove that Go reads the real `JMdict_e.gz` piece by piece, with its codes and its date. Then pick about 30 real entries for the sample, with the licence note, satisfies **AC-16**, **AC-18**
2. [x] Add migration `000011`, the `Entry` type, `SearchKey`, the JMdict reader, and `LoadService` with its single transaction. Add `cmd/dictionary`, satisfies **AC-2**, **AC-8**, **AC-16**
3. [x] Add the search query, `Forms`, `DictionaryService` and `searchDictionary` with its cost, without `savedInDeckIds`, satisfies **AC-2**, **AC-3**, **AC-4**, **AC-9**, **AC-19**
4. [x] Add migration `000012`, the link on `Card`, the `DictionaryAccess` port, and `dictionaryEntryId` on `createCard`, satisfies **AC-13**, **AC-15**
5. [x] Add the search box and the results with the suggested writing and the first meaning, and **Use this word**, which fills the form and links the card. Show the credit under the results, satisfies **AC-1**, **AC-2**, **AC-4**, **AC-7**, **AC-11**, **AC-13**, **AC-15**, **AC-18**

**Slice 2: choose well and add many**

6. [ ] Let the learner choose the writing and the meanings, satisfies **AC-8**, **AC-9**, **AC-11**
7. [ ] Add Undo, **Remove link**, and the focus after saving, satisfies **AC-12**, **AC-13**, **AC-14**
8. [ ] Add the messages for nothing found, no dictionary and a failed search, with **Add it by hand**, satisfies **AC-5**, **AC-6**
9. [ ] Add `FindSavedWords` and `savedInDeckIds`, and show "You have this word", satisfies **AC-10**

**Slice 3: safe to load, and credited**

10. [ ] Add the size and date rules, the lock and the vacuum to the load, with their tests, satisfies **AC-16**, **AC-17**
11. [ ] Make the dictionary tables read only for `tora_app`, satisfies **AC-19**
12. [ ] Add the About page and the footer, satisfies **AC-18**, **AC-21**
13. [ ] Load the sample in `cmd/browserdb`, and add the word to the browser test, satisfies **AC-18**, **AC-21**, **AC-22**

**Slice 4: production**

14. [ ] Add the bucket, the private route, the operator's role and its timeout to Terraform, satisfies **AC-16**, **AC-19**
15. [ ] Add `load_dictionary` and `measure_dictionary` to the operator, and explain both in `infrastructure/README.md`, satisfies **AC-16**, **AC-17**, **AC-20**
16. [ ] Release, load the full dictionary, and write the measured sizes and times in `verify.md`, satisfies **AC-20**

## Consequences

**Positive**:
- A new word takes a search and a few key presses, with no reading or meaning to type.
- Search works without any outside service, so no one else's outage or price change can stop it.
- Features 18 to 23 get what they build on: the data, the loader, and cards that know their word.

**Negative / tradeoffs**:
- The database holds a lot of data that you will never look up, and backups grow with it. A load briefly needs about twice the space.
- Nothing in the database stops a link to a missing entry, so each feature that reads links must handle one.
- `食べました` finds nothing until a later feature turns it back into `食べる`.
- Long vowels must be typed as in kana: "toukyou" and "ko-hi-", not "tokyo" or "kohi". A word written in capitals that reads as romaji, such as "NATO", is searched as kana.
- "You have this word" can be wrong for two words with the same writing.
- If a reply is lost and an update removes that entry before you try again, the second try is refused although the card exists. This is very unlikely.
- AWS gets a bucket, a route and a role more to look after, and you load each new version by hand for now.
- The database can't check the shape of an entry's JSON. Only the code that writes it does.

**Neutral**:
- Cards you already have stay without a link.
- A label for a word type is stored with the entry, so changing one needs a new load.

## Follow-up

- [ ] Design feature 18, dictionary updates, within a month of the first load in production. The loader here covers a repeatable load and a safe failure. What is left is who starts it, how the file arrives, and how you hear about a failure
- [ ] When feature 19 is designed, include loading KANJIDIC2 without the SKIP codes
- [ ] Consider a feature that turns changed verb forms back into the dictionary form, if you often search for words as you met them
- [ ] Declined on 2026-12-26: searching for Agent Skills and MCP servers for the AWS SDK for Go. `/sync` can add it to the `Declined:` line in `AGENTS.md`
- [ ] After the build, `/sync` adds the `dictionary` context to `AGENTS.md`, and the exception about foreign keys to `.claude/rules/database.md`
