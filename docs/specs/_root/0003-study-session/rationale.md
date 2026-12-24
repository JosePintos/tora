# 0003. Rationale: a study session with keys, progress and an honest ending

The build spec is in [index.md](index.md). This file records why.

## Context

The study page works, but it is the plainest screen in the app and the one used every day. It shows a card, waits for "Show answer", saves a rating and moves on. It never says how far you are, and it ends with "You're done for now".

That ending is often wrong. The scheduler uses learning steps of 1 and 10 minutes, and a forgotten card returns after 10 or 15. Unless you rate it Easy, a new card comes back within 10 minutes. So most sessions with new cards end while some are about to return. The API lists only cards that are due now, and the page ignores the due time that `answerCard` returns.

These forces shape the choice:

- **A wrong answer can't be undone.** The review log only grows, FSRS learns from it, and undo is out of scope. A stray press does lasting harm.
- **Two very different ways to use it.** On a phone, one thumb must reach everything. On a computer, the hands stay on the keys. Both must meet WCAG 2.2 AA.
- **Rules already in place.** Spec 0002 says that the queue always loads its first page, is never cached and never changes under you, that saves are never repeated, and that study data isn't saved in the browser.
- **The production security policy allows only the site's own files.** Fonts from another site, or embedded in the CSS, are blocked.
- **The device clock can't be trusted** to compare with the server's times.
- **Four more web features follow** and will reuse the look and components chosen here.

If nothing changes, learners stop before the step that fixes a new word in memory, and later pages have no style to follow.

## Options considered

### Option 1: Improve the screen in place, with the session in the page's memory

Keep the queue and its rounds. Track answers and returning cards in the study page's state, and use `studyStats` to stay honest after a reload.

**Pros**:
- No API or database change, and it keeps the rules of spec 0002.
- The session's rules are pure functions, so they are easy to test.

**Cons**:
- Leaving the page loses the numbers and the exact return time.

### Option 2: Keep the session until sign out

Hold the same data above the pages, next to the query cache.

**Pros**:
- Numbers and times survive a visit to another page.

**Cons**:
- It needs a rule for when an old session ends and a new one starts, and any rule will surprise someone.
- A reload still loses it, so the message based on `studyStats` is needed anyway.

### Option 3: A session on the server

Add the `StudySession` from `docs/domain.md`, with a start, an end and results.

**Pros**:
- Survives everything, works across devices, and could feed history and streaks.

**Cons**:
- New tables, mutations and rules for sessions nobody closes, for one summary screen.
- History and streaks are deferred in the scope, so it would be designed before anyone knows what it must answer.

## Rationale

Option 1 fixes the real problem, a false ending, with data the API already returns. The key fact is that a card in learning always returns within minutes. `studyStats` already counts those cards, so the page stays honest after a reload with no saved session. That removes the main reason for Options 2 and 3. Option 3 is the right place to look again when streaks and history are designed.

Your choices in the design conversation, with the reason for each:

- **Continue is a button.** A card that appears by itself changes the screen under you. Studying early was also possible, but FSRS would see a shorter gap, and the step would do less.
- **Space does nothing special after the answer.** Anki rates Good with it, which is faster, but a double press would save a rating that can't be undone.
- **Keys work only inside the card.** WCAG 2.1.4 allows that without a setting. The runner up, keys that work anywhere, needs an off switch and a place to remember it.
- **The 300 ms guard.** Show answer and the ratings share the same spot, so a double tap could do both. Moving the buttons apart would cost thumb travel on every card.
- **Equal ratings.** A highlighted Good pulls people towards it, and FSRS is only as good as the ratings.
- **Only ready cards count as left.** It is what you can do now. The summary explains the rest.
- **Host the font.** You preferred the same look on every device to the device's own fonts, which was the first recommendation because it costs nothing. Hosting works with the security policy. The price is one package and more files.

Smaller calls made while writing, with the runner up for each:

- **Learning state decides what is "soon".** Runner up: a limit such as one hour, which adds a number to explain. The state is also what `studyStats` counts, so both messages agree.
- **The gap between two server times, added to the device's time.** Runner up: compare `due` with the device's clock, which is wrong whenever that clock is.
- **Counts are up to date if they arrived after the round began.** Runner up: wait while any refresh runs, which makes the text flicker each time you return to the tab.
- **Keep loading by rounds.** A card due after 1 minute may wait for the rest of the round. Runner up: load the queue after every answer, which doubles the requests against a limit of 10 a second shared by everyone.
- **`aria-disabled` while saving.** Runner up: `disabled`, used today, which can drop focus and so stop the keys.
- **A normal font package.** Runner up: the variable version, whose pieces are about twice as large and include weights Tora doesn't use.
- **A Vite setting against embedded fonts.** Runner up: a build check that searches for them. The setting prevents the problem instead of reporting it.
- **Colours by media query.** Runner up: the CSS `light-dark()` function, which is shorter but newer.
- **The "All decks" link goes.** The header has the same link, and a phone screen needs the space.
