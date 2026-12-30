# Rationale for 0014: the sentence where you met a word

## Context

A card says what a word means and how it sounds, but not where you met it. That context is often what brings a word back, and today the only place for it is the back of the card, where it mixes with the meaning. `docs/known-gaps.md` lists this as a gap, and it is the last feature of the current milestone.

Forces that shape the design:

- **The sentence can give the answer away.** It may show the meaning, so it must follow the same rule as the reading and the stories: never before the answer.
- **Most cards won't have one at first.** Adding a card must stay quick, and old cards must work as before.
- **You have the sentence at the moment you add the word.** Later, it is gone.
- **Words change form in a sentence.** `食べる` shows up as `食べました`, so a rule that looks for the front inside the sentence would often be wrong.
- **A card can be a word or a kanji.** You meet words in sentences. A kanji card comes in through a word.
- **Old tabs outlive a deploy**, and two devices can edit the same card.
- **The query cost limit is full.** A page of 50 cards with every field costs exactly 1,050, and the comment there asks for a decision before the next field.

## Options considered

### Option 1: A column on the card

One optional text in `cards`, edited in the card form and saved by `createCard` and `updateCard`, like the reading.

**Pros**:
- One form, one request and one statement, so a card and its sentence are saved together or not at all.
- Every rule it needs (keep, remove, repeat, own) already exists for the reading, with tests.

**Cons**:
- Every query of cards carries the text, also where it isn't shown.
- `cards` gains a text that isn't part of the question or the answer.

### Option 2: A table of its own, like word stories

A row in `card_sentences` for each card that has one, with its own mutation, edited on the Stories page.

**Pros**:
- Closest to `docs/domain.md`, which puts the sentence next to the stories.
- The list of cards stays light, and several sentences for each card would be a small step.

**Cons**:
- You add the card first and the sentence on another page, when the moment has passed.
- A second request in Study or a join in each card query, for a text with exactly one owner and one lifetime.

### Option 3: No change, write it on the back

**Pros**:
- Nothing to build.

**Cons**:
- The search on the deck page would match every particle in it, and the back would no longer be a short answer to compare with.

## Rationale

Option 1 fits how you use it: the sentence is at hand when you add the word, so it belongs in that form, and a text saved with the card belongs in its row. The strongest argument for option 2 is the domain model, but that describes what the sentence *is*, not where it is stored. A story earns its own table because a kanji story is shared by many words and outlives the card. A sentence does neither.

The engineer chose each point below in the design conversation:

| Choice | Why | Runner up |
|---|---|---|
| Every card except kanji cards | You met the word, not the kanji. Typed words count too | Only words from the dictionary |
| In the card form, always visible | One save keeps both | Behind a button, for a shorter form |
| One plain text | Exactly what the scope asks. A source fits on a second line | A second box for the source |
| Always under the back in Study | The context is part of the answer | After the stories |
| Not in the search | Short romaji such as "to" would match almost every sentence | Included, like the reading |
| Not in the list, the dialog or the Stories page | Rows stay easy to scan, and the change stays small | One cut line in the list |
| Any text, up to 1,000 characters | The same limit as the other texts, and changed forms are fine | It must contain the front |
| The word isn't marked | Marking would work for some words and not for others | Marking exact matches |
| A column on `cards` | The same form, statement and lifetime | A table like `card_stories` |
| The limit goes to 1,100 | A page of 50 cards keeps every field | Smaller pages, which changes the API contract |
| Choosing a word keeps the sentence | The dictionary has nothing to put there, and pasting the sentence first is natural | Clearing it, with Undo |
| The box empties after adding | A sentence never lands on the wrong word | Keeping it, for several words of one sentence |
| Right after Front | The Japanese texts stay together. This was not the recommended pick, which was after Back to save a Tab | After Back |
| No box on kanji cards | Nothing to explain | A locked box with a reason |
| Smaller, in the main text colour, without a label | Second to the back, and easy to read | Muted, or with a label |

These smaller choices follow from them:

| Choice | Why | Runner up |
|---|---|---|
| The sentence comes with the study queue | It shows at once with the answer, and changes no rule of loading | Through `cardStories`, which would make it wait and need its own error |
| A type `Keep` in the port | Two `bool` arguments in a row are easy to swap, and the compiler wouldn't notice | A second `bool` |
| Unsure saves are tracked for each text | With one flag, a failed change of one text would send the other, untouched one | One flag, which is simpler but can lose data |
| The sentence stays out of `CardTexts` | The search and Undo then leave it alone without a special rule | A flag in `fill` |
| `SetSentence` refuses kanji cards | The rule holds for every client, not only the web form | A `CHECK` in the database |
| Null characters are refused | Postgres can't store one, and would answer with an internal error. Stories do the same | Removing them silently |
| Prices rise with the limit | Keeps what fits in one request as it is today | Only the limit, which lets one more copy of each operation through |

## Evidence

Measured on 2026-12-30, in a copy of `apps/api` outside the repo, with `sentence` added to the `Card` type:

- With only the limit raised to 1,100, five cost tests of `platform/server` fail: `studyStats`, the dictionary search, two of the three story operations, the kanji pages, and the list of decks with cards.
- With the four prices of the spec, only the list test still fails: its two copies cost 1,080, because it leaves out `reading` and `inWord`.
- With every card field in that test, the whole package passes, including the full page of 50 cards at exactly 1,100.

Read in the code while designing:

- `cleanSides` in `card/domain/card.go` doesn't check for a null character. `CleanStory` in `story/domain` does.
- `fill` in `CardForm.tsx` replaces the three texts of `CardTexts`, and `NewCardForm` drops Undo on each `onEdit`.
- `mayBeStored` in `CardForm.tsx` is one flag, and today only the reading uses it.
- `newKanjiCard` builds its own card, so a word's sentence doesn't reach its kanji cards unless someone copies it there.
- `deploy.yml` applies migrations, then switches the API, then uploads the web app.
- Not checked: how a long sentence looks on a real phone. The browser test covers the width.
