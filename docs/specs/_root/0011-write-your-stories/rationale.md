# Rationale for 0011: write your stories

## Context

Tora now teaches the kanji of a word before the word, but it gives you nowhere to write down what makes them stick. `docs/vision.md` promises stories that build on each other: you learn a kanji, then meet it again inside words.

Forces that shape the design:

- **A kanji story must follow the kanji.** You write it once and expect it in every word. So Tora needs a stable name for "this kanji with this reading".
- **Words don't have that name.** `card_kanji` stores the sound in the word, such as `がみ`, and not the dictionary reading `かみ`. Spec 0010 left this question open for this feature.
- **Many cards have no stored sounds at all**: typed cards, cards from before feature 19, and words that can't be split.
- **Stories change for other reasons than cards.** `docs/domain.md` keeps the learner's knowledge apart from exercises and from memory. A kanji story outlives any one card.
- **Contexts talk only through ports** (`docs/adrs/context-integration.md`).
- **A word can have many stories.** Two kanji already make five.
- **Showing stories in Study is another feature.** This one must not decide it, but must not block it.

It assumes what exists already: sign in, card ownership, the kanji data and `SplitReading`.

## Options considered

### Option 1: A `story` context, with the reading worked out when the page opens

Stories are stored under the dictionary reading. The word keeps only its sound, and a pure function finds the reading each time.

**Pros**:
- No change to existing tables, and nothing to fill in for old words.
- Better rules help every word at once.

**Cons**:
- The answer depends on the dictionary of today. A story can stop showing in a word after an update.
- Each page and each save does the work again.

### Option 2: A `story` context, with the reading stored next to each sound

A new column on `card_kanji` holds `かみ` next to `がみ`, written when you add the word.

**Pros**:
- Stable, whatever the dictionary does.
- Study could read it with a simple join.

**Cons**:
- Old words need a one time fill in production, with the same function.
- Cards without stored sounds still need the work when the page opens, so both ways would exist.
- A wrong reading stays wrong until something writes it again.

### Option 3: Stories inside the card context, under the exact sound

Two more tables and a few methods in `card`. `がみ` and `かみ` have separate stories.

**Pros**:
- The least code: no new function, no adapters, no dictionary at all.

**Cons**:
- You write almost the same story twice for each changed sound, which are common in Japanese.
- The card context, which already does the most, takes on data that outlives cards.

## Rationale

Option 1 fits because the page needs the dictionary anyway: it shows meanings, and it splits old cards when it opens. Storing the reading would add a column, a fill in production and a second way to get the same answer, to save work that is small. It is also a derived value (one that can be calculated from others), and those go stale when stored. The price, a story that hides after a dictionary change, is rare, because readings of kanji hardly change. It is also visible, because the kanji card still shows it. If Study turns out to need stored readings, feature 21 can add the column then, filled by the same function.

Option 3 is tempting for its size, but it fails the promise of the feature: `手紙` would not know your story for `かみ`.

A new context costs a few adapters. It pays back at once, because kanji stories belong to you and not to a card, and `review` already shows the pattern.

Smaller decisions, each with the runner up:

- **The first reading in the file wins a tie.** `いっ` fits `いち` and `いつ` equally well, and `一本` is too common to have no story. Runner up: no reading box, as `SplitReading` does. There a wrong guess would end up in your memory, but here it only chooses where a story is kept.
- **`-び` counts as `ひ`.** KANJIDIC2 lists both for `日`. Without the rule, one changed sound would behave unlike all the others. It covers only kun'yomi that are marked as endings, because voiced on'yomi such as `シン` and `ジン` for `神` really are two readings.
- **An empty reading for the meaning.** The primary key can then cover all three columns. Runner up: null, which Postgres doesn't allow in a primary key.
- **A save names the card.** It gives the ownership check and the list of allowed readings in one step. Runner up: only kanji and reading, which could store stories that no page shows.
- **Two mutations, not one.** A word story and a kanji story have different inputs and rules. Runner up: one with a kind, where half the fields are empty each time.
- **Mutations return the text.** The page needs only that, and sends the full query behind it. Runner up: the whole page, with a second read for each save.
- **An upsert (insert, or update if it exists) without a request ID.** Saving the same text twice changes nothing.
- **No sign in the card list that a card has stories.** It would add a field to every card, and the page of 50 cards already costs exactly the query limit.
- **`/cards/:cardId/stories`, without the deck.** The card ID is enough, and the address stays right if cards ever move between decks. Runner up: under `/decks/:deckId`, where the two IDs could disagree.
- **50 characters for a reading.** No real reading of one kanji comes near it, and it keeps the key far below what a Postgres index accepts.

What I couldn't confirm: `BaseReading` was checked by hand against the table in the spec. The entries for `日`, `間`, `食`, `一`, `人` and `本` were read in the sample file. Those for `紙` and `受` come from memory, because the sample doesn't have them. The build should add them to the sample, or test with readings written by hand.

## Cross check

A second model read the draft on 2026-12-28 and made 10 findings. You chose to apply its recommended fixes. The main ones: old data in the cache could overwrite a newer story, new data could close a box you were writing in, and a word with stored sounds for only some kanji gave the others no reading.

Two were handled differently:

- **Removing the stored sounds when a reading changes was left out.** Spec 0010 keeps them on purpose, and feature 22 needs them to find your words. The effect is under Consequences.
- **Shortened readings such as `ジュッ` are accepted, not joined.** The proposed rule compared the first kana, which works for `ジュッ` and `ジュウ` but not for `ガッ` and `ゴウ` (these readings come from memory). The check named accepting them as the simpler choice.
