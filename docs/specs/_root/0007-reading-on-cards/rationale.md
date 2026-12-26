# Rationale for 0007: reading on cards

## Context

Search on the deck page understands kana and romaji, but only in the text that a card holds. A card with `猫` and "cat" says nothing about how it sounds, so "neko" doesn't find it. The only way around it is to write the reading on the back, where it mixes with the meaning. The gap grows with every kanji card you add.

Forces that shape the design:

- **Sound is part of the word.** Knowing `猫` means knowing its meaning and how to read it. Anything that shows the reading too early takes away half of the exercise.
- **Many cards don't need one.** Cards in kana, and most grammar cards, have nothing to add. Spec 0006 worked hard to make adding 30 words quick.
- **Readings can't be guessed safely.** `日` can be `にち` or `ひ`, and `今日` can be `きょう` or `こんにち`.
- **Search depends on clean text.** Its rules turn romaji into kana, so a reading with Latin letters or kanji would silently not match.
- **Old tabs outlive a deploy.** A page that was open before it keeps sending the old request, without a reading.
- **The base is there.** The matching function already takes a list of texts, and `deploy.yml` already runs the migration first.

## Options considered

### Option 1: One optional text on the card

A new column holds one reading for the whole front. The domain allows only kana, spaces and punctuation.

**Pros**:
- The smallest change that solves the problem, with one meaning in every layer.
- Several readings fit in one box, as in `にち、ひ`.

**Cons**:
- The app can't tell which part of the reading belongs to which kanji.
- It can't treat two readings of one word as separate answers.

### Option 2: Furigana in the front

You mark the reading inside the front, for example `猫[ねこ]`, and the app draws it above the kanji. Anki has add ons that work this way.

**Pros**:
- Exact, also for sentences, and no new column.

**Cons**:
- A small language to learn, to check and to draw, and hard to type on a phone.
- Everything that uses the front must remove the marks first: the search, the messages, the button names and Study, which must hide the reading until the answer.

### Option 3: A table of readings

Each card has many readings, one row each.

**Pros**:
- Clean data, ready for a quiz on each reading.

**Cons**:
- A second table, another list to load for each card, and buttons to add and remove rows.
- Nothing in the app needs separate readings today.

### Option 4: A dictionary fills it in

The app looks up the front and stores what it finds.

**Pros**:
- No typing, and old cards get a reading too.

**Cons**:
- A large file or an outside service, and wrong guesses for words with several readings.
- You would need the box from option 1 anyway, to correct it.

## Rationale

Option 1 solves the whole problem as stated: finding a card by its sound, and checking the sound while you study. Options 2 and 3 store more structure than anything in the app would use, and both make adding a card slower, against the goal of spec 0006. Option 4 builds on option 1, so choosing option 1 now doesn't close that door.

The engineer chose each point below in the design conversation:

| Choice | Why | Runner up |
|---|---|---|
| Study shows the reading with the answer | You still recall the sound yourself, then check it | With the front, which is easier but gives it away |
| Kana only | Search can rely on it, and a mistake shows at once | Turning romaji into kana, which guesses wrong around `ん` and long vowels |
| Any punctuation | `にち、ひ` and `にち, ひ` both work, whatever the keyboard | Japanese punctuation only |
| Old cards stay as they are | Nothing is guessed, and nothing breaks | A filter that lists them. It can come later |
| Front, Reading, Back | The order in which you think of a word | Reading last, which saves a Tab but separates it from its word |
| One text for several readings | No extra controls, and search finds each one | A list of readings |
| Shown in the list and the dialog | It explains why "neko" found `猫` | Only in the list |
| Left out means keep | An old tab can't erase data without telling you | Replace everything, which is more uniform |
| 1,000 characters | The same limit as the sides | 3,000, for the reading of a completely full front |
| A text area, one line high | Enter means the same in all three boxes | A one line input, where Enter alone would send the form |
| Empty text, not null, in the database | One way to say "none", and no rule needed to forbid a second | A nullable column with a check |

These smaller choices follow from them:

| Choice | Why | Runner up |
|---|---|---|
| Null also means keep | One pointer in Go covers it | Telling null and left out apart, which needs a wrapper type for the input in gqlgen, for a difference that no client uses |
| The database keeps the reading | The service reads and then writes, so writing back what it read could undo a newer change | Accepting it, because the moment is short. The project's database rules ask to guard such writes, and here it costs one line |
| The form sends the reading only if you changed it | A form left open can't erase what another device added. Found in the cross check | Always sending it, which is simpler but loses that reading without a word |
| The query cost limit stays at 1,000 | A full page still fits, and a test now guards it | Raising it now, before any query needs it |
| `SetReading` next to `NewCard` and `Edit` | Three texts in a row are easy to swap by mistake, and about 25 calls in tests stay as they are | A struct with named fields. Better if a fourth text ever comes |
| The rule only in the API | One rule, one place | Checking in the browser too, which is quicker but can drift |
| Explicit character ranges | `unicode.Katakana` leaves out `ー`, so `コーヒー` would fail | The Unicode tables plus a list of exceptions |
| One `cardKeys` function | Three places decide if a card matches, and two lists of texts exist today | Adding the reading to each |

## Evidence

Checked while designing, on 2026-12-26:

- `unicode.IsPunct` in Go accepts `、` `。` `・` `「` `」` `…` `〜` and the Latin comma and slash. It refuses `～` (`U+FF5E`), `ー` and `゛`, so the rule names those.
- The search key of `ﾈｺ` is `ねこ`, and `か` plus a separate mark gives `が`. A reading can be stored as typed.
- The generated SQL names each column, also for `SELECT *`. The API version before this one therefore ignores the new column.
- `deploy.yml` applies migrations, then switches the API, then uploads the web app.
- `matches` in `cardSearch.ts` takes any number of keys. `keysOf` in `CardList.tsx` and `added` in `DeckScreen.tsx` each list front and back on their own.
- The query cost, with a temporary test on the real router: a full page of 50 due cards passes with one more field, and with two more it is refused at 1,050.
- Not checked: speed with 1,000 readings in a browser. It is in the build plan, step 11.
