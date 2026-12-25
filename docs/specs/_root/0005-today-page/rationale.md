# Rationale for 0005: a Today page

## Context

Tora opens on the list of decks. What you need each day, how much is left and whether to study now, sits in a line of small text in the header. That line repeats on every page except Study, and brings a loading message, an error and a reload button with it.

The scope asks for a page that answers "what should I do now?", with one clear next step in each state. It names a state called "cards waiting" without defining it. It also expected to use only the existing queries. Those queries can't say when the next card is due. They can only say that some cards are in learning, which could mean one minute or ten.

Three forces shape the design:

- **Honest messages.** Spec 0003 made one rule central: never say you are done when a card returns in minutes. A home page that breaks it would undo that work.
- **Clocks.** The device's clock can be wrong, and the API's day is a UTC day. Both can make a time on the page false.
- **One learner, one developer.** The page must stay small, and a rule must not live in two places.

## Options considered

### Option 1: A page that derives its state, with two new values in `studyStats`

The web client works out the state from `studyStats` and `decks`. The API adds the seconds until the next card and until the daily limit resets.

**Pros**:
- Exact times that a wrong device clock can't change.
- The day rule stays in the Go domain.
- The state is a pure function, so each row of the table is a fast test.

**Cons**:
- An API change for what was planned as web work.
- The page needs a timer, with an edge case at long waits.

### Option 2: Only the existing queries

The same page, with "Cards come back in a few minutes" when cards are in learning.

**Pros**:
- No API change, and no timer.
- The same words as the Study page after a reload.

**Cons**:
- You can't tell one minute from ten, so you can't decide whether to wait.
- When you are done, the page can't say when to come back.

### Option 3: A `today` query that returns the state itself

The API decides between ready, waiting, done and the rest, and the page only shows it.

**Pros**:
- Any future client, such as a phone app, gets the same states.
- The web client has almost no logic.

**Cons**:
- "No decks" needs the deck context, so the review context would gain a new port or a query across contexts.
- Which step to suggest is a choice of the page, and each new wording could need an API change.
- The page still needs a timer.

## Rationale

Option 1 is the only one that is both exact and small. Option 2 is cheaper, but the moment after a session is when you most want to know if waiting is worth it, and it can't answer that. Option 3 puts choices about a page into the domain, and couples two contexts for the benefit of a client that doesn't exist.

**The smaller choices:**

| Choice | Why | Runner up |
|---|---|---|
| "Waiting" means back within minutes | The Study page already uses it that way. One word, one meaning | Ready to study now, which "due now" covers |
| Seconds, not a date | A length of time needs no agreement about what time it is now. HTTP's `Retry-After` header has a form in seconds for the same reason | Two dates to subtract, as `answerCard` offers. Safe too, but easy to misuse by comparing one of them with the device's clock |
| The next card in any state | The same value serves "in 8 minutes" and "tomorrow" | Only cards in learning, which leaves Done without a time |
| One hour as the limit for waiting | "In about 40 minutes" is still a break. It also keeps the constant independent of the length of FSRS's steps | 15 minutes, which fits today's steps exactly |
| The reset time from the API | A time zone per user later needs no web change | The next UTC midnight worked out on the page, which copies a domain rule |
| The service sets `At`, not the repository | The repository only reports what the database holds | Passing `now` to the mapper, where the resolver would need a clock |
| The ready number in the header, without errors | Useful while you add cards. An alert about a small number on each page is too loud | No number at all, which is simpler. This was the recommendation, and the engineer chose the number |
| A `ButtonLink` component | Changing page needs a real link, which opens in a new tab and has a link's role | A `Button` that navigates, which breaks both |
| Reusing `waitingText` from the study session | The same words and rounding on both pages | A copy, which would drift |

The engineer also chose the exact time over the recommended "in a few minutes". The cost is moderate: one more value in a query that already reads those rows.
