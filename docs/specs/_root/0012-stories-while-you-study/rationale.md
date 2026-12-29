# Rationale for 0012: stories while you study

## Context

You can write stories since feature 20, but you see them only on the page where you wrote them. A mnemonic helps most right after you try to remember, which happens in Study. `docs/domain.md` already says what should show: the word's story first, and the stories of a kanji until you have learned it.

Forces that shape the design:

- **"Learned" changes while you study.** Kanji come right before their word. You can rate `世` and meet `世間` a few cards later in the same session.
- **The queue is loaded once.** Study loads up to 40 cards and then keeps them unchanged, on purpose.
- **The facts live in three contexts.** Stories are in `story`, "I know it" and the kanji card in `card`, and the state in `review`. Contexts talk only through ports (`docs/adrs/context-integration.md`).
- **Finding the stories of a card takes work.** The reading behind each sound isn't stored, so the dictionary is needed each time (spec 0011).
- **The queue is close to the query limit.** A full page of 50 cards with every field costs exactly the limit of 1,050.
- **Studying must not depend on stories.** They are a help, and the ratings are the point of the page.
- **Most cards have no stories**, so nothing may flash or leave a gap for them.

It assumes what exists already: stories, kanji cards, schedules and the study page.

## Options considered

### Option 1: Ask `cardStories` for each card when its front shows

Study sends one small query for each card. The API adds `learned` to each kanji.

**Pros**:
- The learned state is read after the last answer was saved, so it is right within a session.
- A failure touches only the stories of one card.
- It reuses a query, its ownership check and its price. No batch code.

**Cons**:
- One more request for each card.
- The stories can arrive after the answer on a slow connection.

### Option 2: A stories field on each card of the queue

`ScheduledCard.stories`, loaded for all cards in one batch by a DataLoader (which joins many small loads into one).

**Pros**:
- No extra request, and the stories are always there before the answer.
- Fewer queries in total.

**Cons**:
- The learned state is as old as the queue. `世` still counts as not learned when `世間` comes. The client would have to correct it, so the rule would exist twice.
- An error in stories or in the dictionary fails the whole queue, because the client treats any error as a failed request.
- It needs batch versions of the card, dictionary and story methods, and a new price for the queue.

### Option 3: One extra query for a list of cards

`studyStories(cardIds)`, sent once after the queue arrives.

**Pros**:
- One request for each queue, and a failure there doesn't stop you.

**Cons**:
- The same old learned state as Option 2.
- The same batch code, plus a new operation to protect and to price.

## Rationale

Option 1 is the only one that keeps the learned state right without a second copy of the rule in the browser. The order of cards makes this the normal case and not a rare one: Tora puts kanji just before the word that brought them, and one Easy is enough to move a new kanji to `Review`. The price is one request while you read the front and try to remember, which is usually longer than the request takes. That time was not measured.

Option 2 is what I would pick for a list that many people load at once, because it avoids many small requests (the N+1 problem, seen from the network). Here one person looks at one card at a time, so the batch would save work that nobody waits for.

Smaller decisions, each with the runner up:

- **The learned rule lives in the `story` domain, with two ports.** It is one tested function, and it follows your ADR. Runner up: one SQL join in the story repository, like the exception for `newCards`. That exception exists because a page of cards can't be built from two services. Two reads by key can.
- **`learned: Boolean!`, not the state of the card.** The client needs one answer, and the rule stays on the server. Runner up: the state and the known mark, which every client would have to combine.
- **"I know it" counts as learned.** You said so yourself, and the scope calls a skipped kanji known. Runner up: always show, which could never end, because there is no card to learn.
- **A kanji card follows the same rule for its own stories.** Runner up: always show them there. One rule is easier to predict.
- **Only the card's own reading on a kanji card.** The card asks for that one. The Stories page shows the rest.
- **One button for all learned kanji.** It matches the one tap or key press of the scope. Runner up: one for each kanji, which needs more keys and more space on a phone.
- **Hidden stories open below the button**, not in the order of the word, so nothing you are reading moves.
- **S, and again to hide.** Runner up: K for kanji.
- **Nothing on the page while stories load.** A loading text would flash on every card that has none. Runner up: "Loading stories…".
- **A quiet line with Try again after a failure.** Silence would look the same as having no stories.
- **Stories stay outside the answer block.** That block takes focus, and a screen reader reads it. A live region says when there is more.
- **The button changes its name and has no `aria-expanded`.** Runner up: a fixed name with `aria-expanded`, which is as correct but tells people who see the page less.
- **A cache key apart from the Stories page.** That page needs fresh data on focus, and Study needs data that stays still.
- **No dictionary meanings.** They would need a KANJIDIC2 credit on every card.
- **No writing from Study.** Text boxes, their keys and the question before leaving are a feature of their own. The follow up asks you to decide after using it.

What wasn't checked: how long `cardStories` takes in production, and how often you would show an answer before it arrives.

## Cross check

A second model read the draft on 2026-12-29 and made seven findings. You chose to apply the recommended fix for each. The main ones, checked in the code:

- **The rating buttons would have moved.** Late stories could push them down by the height of the footer, just as you press one. The study area now fills the window. Runner up: promise less in AC-12. But a rating can't be undone, so a button that moves is worse than a footer you scroll to.
- **The error line would have vanished during a retry**, together with the focused button.
- **The browser test needed a word older than the kanji card**, so its setup is now in the spec.
- **Without kanji data, a kanji card doesn't show the story of its reading.** This is accepted. The fix would match readings a second way, for a case that lasts only until the data is loaded.

While applying them, a missing test for AC-16 was added.
