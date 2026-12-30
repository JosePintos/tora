# Rationale for 0013: words that share a kanji

## Context

You can save words with their kanji, and write stories that all words with the same kanji and reading share. But nothing shows you those words together. `docs/known-gaps.md` says it: nothing tells you yet that `世間` and `世界` share `世`. Seeing them side by side is what turns separate words into a pattern.

Forces that shape the design:

- **Most readings aren't stored.** `card_kanji` has them only for words saved from the dictionary since feature 19. For typed and older cards, Tora works them out from the front and the reading.
- **That work exists for one card at a time.** Doing it for a list the same way would run a few queries for each word.
- **The facts live in four contexts.** Words and kanji cards are in `card`, readings in `dictionary`, stories in `story`, and states in `review`. Contexts talk only through ports (`docs/adrs/context-integration.md`).
- **Two pages must agree.** The Stories page already says which reading a word uses. A second answer that differs would be worse than none.
- **One learner, and a small server.** Your cards count in the hundreds or thousands, and nothing has been measured as slow.
- **A story is saved through a card.** `saveKanjiStory` accepts only a kanji and reading that the page of that card shows.

It assumes what exists already: stories, kanji cards, the kanji data and its weekly update.

## Options considered

### Option 1: Two queries in the story context, worked out when the page opens

Find your words by their front, decide their readings in one batch, and group them in the story domain.

**Pros**:
- Covers every card, also typed and old ones, without a migration.
- The story context already has ports to cards, the dictionary and reviews, and owns the rule for "learned".
- It shares the code of the Stories page, so the two can't disagree.

**Cons**:
- Each visit reads all your cards.
- The story context becomes the home of a page that is about more than stories.

### Option 2: Store the kanji of every card, with an index

Fill `card_kanji` for typed and old cards too, and look words up by kanji.

**Pros**:
- Fast at any size, because an index finds the words.
- The list of all kanji becomes a simple count in SQL.

**Cons**:
- Needs a migration, a job that fills in old cards, and code that keeps the rows right each time a front or reading changes.
- Stored results get old. The weekly kanji update or a better splitting rule would change what Tora works out, but not the rows.
- It solves a speed problem that nobody has seen.

### Option 3: A new `kanji` context

The same work as Option 1, in a bounded context of its own.

**Pros**:
- The name says what it does.

**Cons**:
- It needs its own ports and adapters to four contexts, stories included.
- The rule for "learned" would move, or exist twice.

### Option 4: GraphQL fields that each ask their own context

A `Kanji` type whose fields load meanings, stories and words separately.

**Pros**:
- Natural in GraphQL, and clients pay only for the fields they ask for.

**Cons**:
- Grouping words by reading needs the words and the dictionary together. That rule would end up in a resolver, where your project doesn't allow rules.
- One page becomes several loaders.

## Rationale

Option 1 fits because the hard part, deciding a reading, already exists and must not exist twice. The story context has everything the page needs behind ports, so the new code is mostly one batch method and one pure function. The cost is reading all your cards on each visit. `studyStats` does the same after every answer you give in Study, so this adds nothing new in kind.

Option 2 is what I would pick with many thousands of cards for each learner. It is a cache of something Tora can work out, and a cache needs a rule for when it is wrong. Without a measured problem, that rule only costs. The door stays open: the API wouldn't change.

Option 3 is right if the kanji pages start to have rules of their own, such as notes or groups that you make. Today they would only pass data along.

You chose these in the conversation:

- **Every card with the kanji counts**, also typed ones. Runner up: only words from the dictionary.
- **Grouped by reading.** Runner up: one flat list.
- **Stories are read here and edited on the Stories page.** Runner up: editing in both places, with the question before leaving on both.
- **One line with all readings**, and a group only for those in use or with a story. Runner up: a group for each reading, mostly empty.
- **Three ways in**: the kanji titles on a Stories page, kanji cards in a deck, and a page with all your kanji in the header. Study has no link, because leaving it ends the session's numbers.
- **The list is grouped by progress**, most words first inside each part.
- **A row for each card**, so the same word in two decks shows twice.
- **A kanji without words keeps its page.** Your stories for it stay readable.
- **The 200 newest words.** Runner up: no limit, which is already a known gap for decks and cards.
- **A word with two readings shows under both.**

Smaller decisions, each with the runner up:

- **One dictionary call for the whole page.** Runner up: `ExplainWord` for each word, which is correct but is the N+1 problem.
- **Words found with `strpos` in your own decks.** Runner up: a trigram index (one that finds text inside text). Postgres builds those from three characters at a time, so a search for one kanji gains little from it.
- **Counting kanji in Go, not in SQL.** The rule for what a kanji is, `々` included, already lives in the card domain. Runner up: a regular expression in Postgres.
- **`KanjiWord` has its own fields, not a `Card`.** The story context then returns the whole reply, and no second read of the cards is needed. Runner up: `card: Card!`, loaded by a DataLoader.
- **`progress` with three values, beside the `learned` that exists.** A yes or no can't tell "learning" from "no card". Runner up: the state of the card and the known mark, which every client would have to combine.
- **`BAD_USER_INPUT` for anything that isn't one kanji**, shown as "Page not found". Runner up: `NOT_FOUND`. The input is wrong, and nothing was looked for.
- **A fixed price of 210**, the one of `studyStats`, because both read all your cards. Runner up: the 100 of the stories, which would let ten copies in.
- **`forgetKanjiPages` instead of trusting the refresh.** The cache shows old data first and then replaces it. After you edit a story and go back, you would see the old text for a moment.
- **No refresh after a rating.** Study would do extra work after each card, for a line on another page that corrects itself.
- **The link says "Stories on its kanji card"**, with a hint for new stories. Runner up: "Write or edit these stories", which promises boxes that the kanji card's page doesn't have.

What wasn't checked: how long both queries take in production, and whether the header still fits on one line at 375px with a fourth link.

## Cross check

A second model read the draft on 2026-12-29 and found six things, none of them a blocker. You chose to apply the recommended fix for each. The main ones, compared with the code:

- **On'yomi would have shown in hiragana**, because the spec pointed to `cleanReading`, which changes the script.
- **The edit link promised too much.** A kanji card made from `世間` has a place for the story of `けん`, but none for `かん`. The link has a new name, and a hint says where to write the first story for a reading.
- **The prices were only right for a query with one field.** The full page fits once in a request.
- **A card saved with its reply lost** could have left old data on the new pages.
