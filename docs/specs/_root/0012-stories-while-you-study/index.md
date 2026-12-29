# 0012. Stories while you study

**Date**: 2026-12-29
**Status**: Accepted

## Summary

Study shows your stories (the short texts you wrote to remember a word or a kanji) under the answer of each card. The story of the word comes first. The stories of a kanji show while you are learning it, and once you know it they hide behind one button, or the key S. Study asks for the stories of one card at a time, when its front shows, so what counts as learned is always current. No table changes: the API adds one field to a query that exists.

This spec covers scope feature 21. It builds on [spec 0011](../0011-write-your-stories/index.md) (stories) and [spec 0003](../0003-study-session/index.md) (the study page), and changes no rule of either. One visible change to the study page: its footer moves below the window, so the rating buttons stay in place (AC-12).

## Requirements

**User stories**:
- As the learner, I want to see my story when I check an answer, so that it helps me the next time.
- As the learner, I want the stories of kanji I know out of the way, but one press away.
- As the learner, I want a kanji's stories back if I forget it.

**Acceptance criteria**:

What shows
- **AC-1**: No story, and no sign that a card has any, shows before the answer. The key S does nothing before it.
- **AC-2**: The answer of a word shows the word's story first, under the back of the card. It shows whatever state the word is in.
- **AC-3**: After it come the stories of the kanji that you haven't learned, in the order of the front. For each kanji, the meaning comes first and then its readings in this word. A label says what each is about, such as "紙 meaning" and "紙 かみ, here がみ".
- **AC-4**: The answer of a kanji card shows the story for the meaning and the one for its own reading. It shows no story for other readings of that kanji. While no kanji data is loaded, it shows only the meaning, because Tora can't tell then which reading is its own.
- **AC-5**: A card without stories looks exactly as it does today: no heading, no button and no empty space.

Learned kanji
- **AC-6**: A kanji is learned while its kanji card is in the `Review` state, or when you marked it "I know it". Every other kanji isn't, also one that never had a card. A kanji card follows the same rule for its own stories.
- **AC-7**: The stories of learned kanji are hidden behind one button, "Show kanji stories". It opens all of them, below the button, so nothing above moves. Pressed again, it hides them. The button is there only if it has a story to show.
- **AC-8**: If you forget a learned kanji, its stories show again without a press, until it is back in `Review`.
- **AC-9**: This is right within one session. If you rate the card `世` and it becomes learned, `世間` hides the stories of `世` a few cards later.

Keys and focus
- **AC-10**: Once the answer shows, S does the same as the button. It follows the rules of the other keys: only while focus is inside the card, never held down, and never with Ctrl, Alt or Meta. The button shows its key as the others do.
- **AC-11**: Opening, hiding or trying again never takes focus out of the card, so 1 to 4 still rate.

Loading
- **AC-12**: The answer and the ratings never wait for the stories. If the stories arrive later, they appear below the answer, and the rating buttons don't move. They don't move either when the button of AC-7 opens or hides stories. This covers windows at least 30rem high, where the ratings stick to the bottom, unless you have scrolled down to the footer.
- **AC-13**: If the stories can't be loaded, a quiet line under the answer says "Couldn't load your stories.", with **Try again**. You can still rate, and the next card tries by itself. A card that was deleted shows no line: rating it already explains that.
- **AC-14**: What shows for a card doesn't change by itself while you look at it, except when its stories first arrive.

Rules and quality
- **AC-15**: Only you see your stories. Another user's card answers like a missing one.
- **AC-16**: Showing a story changes no schedule, review or count.
- **AC-17**: The study page still meets spec 0006, AC-18 (375px wide, controls 44px high, WCAG 2.2 AA in light and dark), also with a story of 1,000 characters without spaces. A screen reader is told when there are stories. The browser test studies a word with a visible and then a hidden kanji story, using only the keyboard.

**Out of scope**: writing or changing a story from Study, a link from Study to the Stories page, showing learned kanji on the Stories page, a setting to always show or hide stories, and the dictionary meanings in Study.

## Decision

**Chosen option**: Option 1: Study asks `cardStories` for each card when its front shows, and the story context decides which kanji are learned.

**Implementation skills**: `playwright-best-practices` (`currents-dev/playwright-best-practices-skill`, `.claude/skills/playwright-best-practices/`), only for the browser test. The conventions in `apps/web/AGENTS.md` override parts of it.

## Rationale

Reasoning and options: see [rationale.md](rationale.md).

## Feature design

### Files

| Place | Change |
|---|---|
| `apps/api/sql/queries/reviews.sql` | One query: the states of a list of cards |
| `apps/api/internal/card/` | `CardService.LearnerKanji`, with a repository method over the existing SQL query `ListLearnerKanji` |
| `apps/api/internal/review/` | `ReviewService.CardStates`, with its repository method |
| `apps/api/internal/story/` | The learned rule in `domain`, a method on the `CardAccess` port, a new port `ReviewAccess` with its adapter `infrastructure/reviewaccess`, and `StoryService.Page` |
| `apps/api/internal/interfaces/graphql/`, `platform/bootstrap/` | The field `learned`, its mapper, and the wiring |
| `apps/web/src/api/stories.ts` | The query `StudyStories` and its hook |
| `apps/web/src/screens/` | New `StudyStories.tsx`, and `studyStories.ts` with the pure rules. Changes in `StudyCard`, `StudyScreen` and their CSS |

### Data model

No migration. The feature only reads what is stored:

| Table | What it says |
|---|---|
| `card_stories`, `kanji_stories` | The stories (spec 0011) |
| `learner_kanji` | For each learner and kanji: `card_id` is the kanji card, or null for "I know it". No row: neither |
| `card_schedules` | The state of a card. No row: it was never reviewed |

### The learned rule

| `learner_kanji` | State of the kanji card | Learned |
|---|---|---|
| No row (typed cards, older words, deleted kanji cards) | | No |
| Row without a card ("I know it") | | Yes |
| Row with a card | No schedule, `learning` or `relearning` | No |
| Row with a card | `review` | Yes |

- The rule is a function in the `story` domain, without a database. `AddLearned` on the page is its only caller.
- A kanji card that is due stays in `review` until you answer it, so it still counts as learned.
- On a kanji card, the row in `learner_kanji` points to that same card, so no special case is needed.

### API surface

| Operation | Key inputs | Key outputs | Auth | Key errors |
|---|---|---|---|---|
| `cardStories` (query, exists) | `cardId` (required) | As today, plus `learned` for each kanji | bearer, and you must own the card | As today: `NOT_FOUND`, `BAD_USER_INPUT`, `UNAUTHENTICATED` |

```graphql
type KanjiStories {
    # the fields that exist, and:
    """
    Whether the user has learned the kanji: its kanji card is in the REVIEW state, or they
    said that they know it. False for a kanji that never had a card.
    """
    learned: Boolean!
}
```

- The change only adds a field, so the web client of before keeps working.
- `StoriesCost` stays at 100. The query runs two more small reads, and the comment that says "about ten" changes to "about twelve". The new field counts as one more, times 10 kanji.
- `saveKanjiStory` doesn't need `learned`, so it must not run the two reads. Add them in `Page`, not in the shared `kanjiPage`.

### Ports of the story context

| Port | Method | Adapter calls |
|---|---|---|
| `CardAccess` (exists) | New: `LearnerKanji(ctx, userID, kanji)`: for each kanji with a row, whether it is known, or the ID of its card | `CardService.LearnerKanji` |
| `ReviewAccess` (new) | `InReview(ctx, userID, cardIDs)`: which of these cards are in the `Review` state | `ReviewService.CardStates` |

- `ReviewService.CardStates` returns `StateNew` for a card without a schedule. Its SQL reads by `user_id` and a list of card IDs, which the primary key of `card_schedules` serves. It can't return another user's schedule.
- Without kanji in the front, neither port is called. Without kanji cards, `ReviewAccess` isn't called.
- The review context doesn't know about stories, and nothing in it imports `story`.
- If one of the two reads fails, `cardStories` fails as a whole. The page then shows its usual error, and Study the quiet line.

### How Study loads the stories

- The hook `useStudyStories(round, cardId)` runs when a card's front shows. `StudyScreen` passes `round` to `StudyCard`.
- It sends its own query `StudyStories`, with only `wordStory` and `kanji { kanji learned meaningStory readings { reading sounds story } }`.
- **Its cache key** is `['studyStories', round, cardId]`, with `gcTime: 0`, `staleTime: Infinity` and no refetch on window focus, like the study queue. The round is needed because a new round can start with the same card, and the old reply would still be there. A key apart from `['stories', ...]` keeps the Stories page and its rules for saves untouched.
- **It gives up** after 30 seconds, with `giveUp()` joined to the query's own signal by `eitherSignal` in `graphql.ts`. `AbortSignal.any` would do the same, but some browsers that the build supports don't have it. Without the time limit, a request that hangs would never show the line of AC-13. It sets `retry: false`, or the usual repeat after a network error would double that time. **Try again** is there for it.
- **No loading ahead** for the next card. That would read the learned state before you rate the current one, and break AC-9. `StudyScreen` already waits for the saved answer before it shows the next card, so the order is right.
- Study now sends three requests for each card: the answer, the counts and the stories. API Gateway allows 10 a second for everyone together.

### What the card shows

**Design source**: the existing Paper style, from `tokens.css` and `Button`. No new library.

```text
Review
世間
----------------------------
せけん
society

People between worlds.            the word's story, without a label

間 けん
The ken between two gates.        間 isn't learned yet

[ Show kanji stories   S ]        世 is learned
世 せ                              only after pressing it
Say it to the world.
----------------------------
How well did you remember it?
[ Again 1 ] [ Hard 2 ] [ Good 3 ] [ Easy 4 ]
```

- **Place**: a section of its own inside the scrolling part of the card, after the answer block. The answer block takes focus and is read out, so it stays as it is. The section is named "Your stories" for screen readers, and has no visible heading. It isn't on the page when there is nothing to show.
- **Pure rules** in `studyStories.ts`: from the reply, the word's story, the list of visible stories and the list of hidden ones. It leaves out empty stories, and readings without `sounds`, which are the other readings of a kanji card.
- **Labels**: the kanji and "meaning", or the kanji and the reading, with ", here がみ" for sounds that differ. Move `ReadingName` out of `StoriesScreen` and share it. Kanji and kana have `lang="ja"`.
- **Text** shows with its line breaks, always as text, whole, and wraps long words. It has no language mark, as on the Stories page.
- **The button** says "Show kanji stories" or "Hide kanji stories". Because its name changes, it has no `aria-expanded`: a screen reader would say the state twice. It is a plain button, and `keyHint` is `S`.
- **S** goes in `handleKey` of `StudyCard`, with the checks that are there. `s` and `S` both work, for Caps Lock. It does nothing without a button.
- **After opening**, scroll the first opened story into view with `block: 'nearest'`, because the bar with the ratings can cover it on a phone. Focus stays where it was.
- **Each card starts closed**, because `StudyCard` has a new `key` for each one.
- **The rating buttons stay in place** because the study area is at least as tall as the window (`main` while Study shows a card, `min-height: 100dvh`). Today the footer sits below the buttons inside the window, and content that grows past the window pushes them down by its height. With the change, the bar sticks to the bottom of the window from the start, and you scroll to reach the footer. A low window, where the bar doesn't stick, stays as it is.
- **The error line** replaces the section. It shows while there is no data and at least one failure (`data === undefined && errorUpdateCount > 0`), except for a deleted card (`isUnknownCard`). Don't use `isError`: TanStack Query clears the error when it tries again without data, and the focused button would vanish. **Try again** stays on the page with `aria-disabled` while `isFetching`. If it had focus when it goes away, focus moves to the answer block, or the keys would stop working.
- **Screen readers**: a live region in the card, there from the start and empty. Through `useAnnounced`, it gets one text for each outcome, once the answer shows: "Stories below the answer." if any is visible, "Your kanji stories are hidden." if all are hidden, "Couldn't load your stories." after a failure, and nothing without stories. A second failure is said again, and so is a retry that works. Pass `useAnnounced` one object for each outcome, not a new one on each render, or it never speaks. The visible error line has no `role="alert"`, unlike other errors, because it would be read twice.
- **No credit to KANJIDIC2**: Study shows no dictionary meanings, only your stories and the reading that each is stored under. As with saved cards, that needs none.

### Value sourcing

| Action | Value produced or displayed | Source |
|---|---|---|
| `cardStories` | Whose kanji and schedules | The user in the token, never the input |
| `cardStories` | `learned` | The learned rule, from `learner_kanji.card_id` and `card_schedules.state` |
| `cardStories` | Everything else | As in spec 0011 |
| Study | Which card's stories | `card.id` of the card on screen |
| Study | The word's story | `wordStory`. Null on a kanji card |
| Study | Visible or hidden | `learned` of the kanji |
| Study | Which readings | `readings` with at least one item in `sounds` |
| Study | "here がみ" | `sounds` that differ from `reading` |
| Study | Order | The order of `kanji` and `readings` in the reply, which is that of the front |
| Study | Whether the hidden ones are open | Kept in `StudyCard`, closed for each new card |
| Study | Whether to show the button | At least one hidden story |
| Study | Whether to show the error line | No data, a failure count above zero, and an error other than an unknown card |

### Key invariants

- No story reaches the page before the answer shows. The reply can be in the browser's memory earlier, as the back of the card is.
- `learned` comes only from the server. The client never works it out from the state of the card on screen.
- Reading stories writes nothing.
- The story context reads cards and schedules only through its ports.

### Security model

- `cardStories` already checks the user and the ownership of the card first. The two new reads take the user from the token, and the card IDs from that user's own `learner_kanji` rows.
- Stories are private notes: shown as text, never as HTML, and never logged.
- No regulated data is involved.

### Critical test scenarios

Domain and service, with fakes:
- Every row of the learned table, verifies **AC-6**, **AC-8**
- A front without kanji calls neither port, one without kanji cards doesn't call `ReviewAccess`, and `saveKanjiStory` calls neither, verifies **AC-6**
- Another user's card reads nothing, verifies **AC-15**

Against a real Postgres:
- `CardStates` with a card in each state, one without a schedule, and a card that another user has a schedule for, verifies **AC-6**, **AC-15**

API, over HTTP with the real wiring:
- Save `世間` with its kanji. `世` isn't learned. Rate its card Easy: it is. Move the clock to when it is due and rate it Again: it isn't. A kanji marked as known is learned, verifies **AC-6**, **AC-8**, **AC-9**
- `studyStats` and the card's schedule are the same before and after `cardStories`, verifies **AC-16**

Web:
- Nothing about stories shows before the answer, also when the reply is there and after pressing S, verifies **AC-1**
- The order and the labels for a word with one learned and one new kanji, verifies **AC-2**, **AC-3**, **AC-7**
- A kanji card leaves out a reading without `sounds`, and shows only the meaning when no reading has any, verifies **AC-4**
- No stories: no section and no button, verifies **AC-5**
- S and the button open and hide. A held S, Ctrl+S, and S outside the card do nothing. Rating by key works after each, verifies **AC-10**, **AC-11**
- A reply after the answer appears below it, and one for the card before never shows on the next, verifies **AC-12**, **AC-14**
- A failure shows the line, rating works, and **Try again** by keyboard brings the stories. While the reply is held open, the button is still there and focused. After it, focus is in the card. A second failure is announced again. `NOT_FOUND` shows no line, verifies **AC-11**, **AC-13**
- `StudyStories` for the next card is sent only after the answer is saved, verifies **AC-9**
- A new round that starts with the same card asks again, verifies **AC-8**, **AC-9**

Browser test, by keyboard at 375px, with the accessibility checks. The order of the cards needs this setup: first a typed `世間` (せけん), then `世界` saved from the dictionary with `世` and `界` to learn, then a story for `世` as せ. Study then offers `世間`, `世`, `界` and `世界`.
- `世間` shows the story, because `世` isn't learned. Rate `世` Easy. `世界` hides the story, and S opens it, verifies **AC-9**, **AC-10**, **AC-17**
- With the reply for the stories held back until the answer shows, and a story of 1,000 characters, the **Good** button is at the same place in the window before and after, verifies **AC-12**, **AC-17**

## Build plan

The order follows Tracer Bullet: first a story from the database to the study card, then the rule about learned kanji, then the comfort around it. Until slice 2 is done, every kanji counts as not learned.

**Slice 1: stories under the answer**
1. [x] Add `StudyStories` and its hook, and give the fake API of the study tests a default reply for it, satisfies **AC-12**, **AC-14**, **AC-15**
2. [x] Add the pure rules and the section with the word's and the kanji's stories, and share `ReadingName`, satisfies **AC-1**, **AC-2**, **AC-3**, **AC-4**, **AC-5**, **AC-16**

**Slice 2: learned kanji step aside**

3. [x] Add `CardService.LearnerKanji` and `ReviewService.CardStates`, with their repository methods and the SQL query, satisfies **AC-6**, **AC-15**
4. [x] Add the learned rule, the ports, the adapter and the wiring, and the field `learned`, satisfies **AC-6**, **AC-8**, **AC-15**
5. [x] Hide the stories of learned kanji behind the button, satisfies **AC-7**, **AC-8**, **AC-9**

**Slice 3: comfortable and proven**

6. [x] Make the study area as tall as the window, and add the key S, the scrolling and the focus rules, satisfies **AC-1**, **AC-10**, **AC-11**, **AC-12**
7. [x] Add the error line, the time limit and the live region, satisfies **AC-11**, **AC-13**, **AC-17**
8. [x] Extend the API test over HTTP and the browser test, satisfies **AC-6**, **AC-8**, **AC-9**, **AC-10**, **AC-12**, **AC-16**, **AC-17**
9. [x] Update `docs/domain.md` (a kanji you marked as known counts as learned, and one press opens all hidden stories) and `docs/known-gaps.md` ("Study doesn't show stories" is no longer true), satisfies **AC-6**

**Release**: an ordinary deploy, without a migration. If the new web client meets the old API for a moment, the field is unknown, and Study shows the quiet line. To go back, revert the code.

## Consequences

**Positive**:
- A story is there when you check yourself, and steps aside once you know the kanji.
- A failure in stories or in the dictionary can't stop you from studying.
- Feature 22 can use `learned` too.

**Negative / tradeoffs**:
- One more request for each card, with about twelve small queries behind it. For one learner that is fine. With many, the shared request limit would feel it first.
- The footer of Study, with the About link, is below the window, so you scroll to reach it.
- On a slow connection, a quick press on Space shows the answer before its stories.
- The story context now depends on two more facts of its neighbours, and `cardStories` does two reads that the Stories page doesn't use.
- Words you typed, or saved before feature 19, have no kanji cards. The stories of their kanji always show, unless another word gave the kanji a card or you marked it as known.
- One "Again" on a kanji card brings its stories back in every word until it returns to `Review`.
- You see that a story is wrong while you study, but you fix it on the Stories page, and leaving Study ends the session's numbers.

**Neutral**:
- S works only once the answer shows, so it can't be used as a hint.

## Follow-up

- [ ] Use Study for a week or two, and then decide whether you miss a way to write a story from it
- [ ] After the build, `/sync` adds `StudyStories` and the key S to `apps/web/AGENTS.md`
