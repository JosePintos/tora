# review-scheduling

### Decision

Schedule reviews with **FSRS** (Free Spaced Repetition Scheduler), using the `github.com/open-spaced-repetition/go-fsrs/v4` library (FSRS-6) behind a port. Don't use SM-2.

- **New `review` bounded context.** It owns what a user has learned: each card's scheduling state, and the log of every review. The `card` context keeps owning content (front and back). A card's text and how well someone knows it change for different reasons and at different rates.
- **The domain owns the vocabulary, not the library.** `review/domain` defines:
  - a `Rating` with four values, `Again`, `Hard`, `Good` and `Easy`;
  - a `Schedule` holding stability, difficulty, state (`New`, `Learning`, `Review`, `Relearning`), due date, repetitions, lapses and last review time;
  - `Review`, an entry in the review log.

  None of these import go-fsrs.
- **The algorithm is a port.** `review/application/ports` defines a `Scheduler`: given a `Schedule`, a `Rating` and `now`, it returns the next `Schedule`. `review/infrastructure/fsrs` implements it and maps between our types and the library's. Nothing else imports go-fsrs.
- **Time comes from a `Clock` port.** The service gets `now` from a `Clock` and passes it down. Scheduling never calls `time.Now()` itself, so tests can review a card "three days later" deterministically.
- **Schedules are per user and card**, with `(user_id, card_id)` as the key. Today every deck has one owner, so `card_id` alone would do. `docs/domain.md` lists deck visibility, though, and once decks can be shared, two learners of the same card need separate schedules. Changing a primary key later is a painful migration.
- **The review log is append-only.** Every answer inserts a row: card, user, rating, `reviewed_at`, and the state and due date before the review. Schedules can be recomputed from it, and it feeds progress statistics. It's also what FSRS's optimizer trains on, and it makes "undo last answer" possible.
- **New cards have no schedule row.** A card without a schedule is `New` and due now. The row is created on the first review, so creating a card doesn't touch the `review` context.
- **Defaults:**
  - desired retention of 90%;
  - interval fuzzing on, so cards added together don't all fall due on the same day (the library leaves it off by default, so the adapter sets it explicitly);
  - FSRS-6's default parameters for everyone.

  Per-user parameters, trained from the review log, can come later.

### Status

Accepted

### Reason

- **FSRS schedules better.** SM-2 (SuperMemo, 1987) gives every card an ease factor that changes by fixed amounts per answer. It doesn't model how memory decays, so the intervals it picks don't follow from any estimate of forgetting. FSRS models each card's memory with three variables:
  - **Difficulty:** how hard the card is for this learner.
  - **Stability:** how many days until recall probability drops to 90%.
  - **Retrievability:** the probability of recalling it right now.

  FSRS then schedules the next review for when retrievability falls to the desired retention. On the FSRS project's published benchmarks, it predicts recall more accurately than SM-2, which for the same retention means fewer reviews. Anki has offered FSRS since version 23.10.
- **One tunable knob users understand.** "Remember 90% of cards" is an honest promise. SM-2 has no equivalent; it can only be tuned by changing its ease constants.
- **A small, stable library.** go-fsrs v4 is MIT-licensed, has no dependencies, and takes `now` as a parameter instead of reading the clock. It's maintained by the same organization that publishes the algorithm and its reference implementations.
- **The port contains the risk.** The library's types stop at the adapter. If it's abandoned, if a later FSRS version changes the model, or if we write our own, only `review/infrastructure/fsrs` changes.
- **Separate context, same reasoning as `context-integration.md`.** The `review` context asks the `card` context only for what it needs, through its own ports: whether the user may review a card, and which cards are in the user's decks.

### Alternatives

- **SM-2, written by hand.** About 30 lines, easy to explain, and a good exercise. But it schedules worse, has no notion of a retention target, and its 0–5 grade scale is harder for users than four buttons. Fine for a prototype, and it would be easy to add later as a second `Scheduler` implementation.
- **FSRS, written by hand.** The best learning exercise, but FSRS-6 has 21 parameters and several formulas. Correctness would depend on matching reference test vectors. It's a good follow-up exercise *behind the same port*, compared against the library's results.
- **go-fsrs types directly in the domain.** Less mapping code, but the domain would depend on a third-party library and its versioning, and the database schema would follow the library's field names.
- **Scheduling fields on the `cards` table.** One table and no join for due cards, but content and learning progress would be mixed, and shared decks would be impossible without a later split.
- **Leitner boxes.** Very simple (a card moves up a box when answered correctly, back to box 1 when wrong). The intervals are fixed and not personal, so it isn't a real option for a spaced-repetition product.

### Consequences

- **New schema.** A new migration adds two tables:
  - `card_schedules`: primary key `(user_id, card_id)`, foreign keys to `users` and to `cards` with `ON DELETE CASCADE`, and an index on `(user_id, due)` for the due-cards query;
  - `reviews`: append-only, indexed by `(user_id, card_id, reviewed_at)`.
- **The due-cards query crosses contexts.** It means "the user's cards with no schedule, or a schedule due by now". That needs the card context's data, through a port. The first version can be simple (one query in the adapter that joins both tables, documented as a deliberate trade-off). It needs pagination from the start, since due lists grow quickly.
- **Two writes per answer.** Updating the schedule and inserting the log row must happen in one transaction. That will be the project's first transaction, so the repository needs a way to run both writes together, for example a `WithTx` method or a unit-of-work.
- **Concurrency.** Two answers for the same card at the same time, for example from two devices, could both read the old schedule. An optimistic check (`UPDATE ... WHERE last_review = $old`) or `SELECT ... FOR UPDATE` prevents lost updates. Which one to use is decided during implementation. *Implemented:* the optimistic check. A losing answer saves nothing and returns `ErrReviewConflict` (`CONFLICT`), which the service returns to the client instead of retrying, since only the client knows what the user saw. An answer timed before the stored last review (a race between reading the clock and loading the schedule, or clocks a few milliseconds apart across instances) returns the same `ErrReviewConflict`, not an internal error. Answering a card before it is due is allowed; FSRS counts the shorter interval.
- **The `Clock` port starts here.** The `review` context uses it from day one. Moving the existing contexts' `time.Now()` calls onto it (a known gap) is separate work.
- **New dependency.** go-fsrs v4 requires Go 1.26, which the project already uses. Dependabot keeps it updated. Because FSRS versions change the model, a major version bump must be reviewed rather than merged automatically.
- **Not decided here:** study sessions (`StudySession` in `docs/domain.md`), daily limits on new cards, and per-user parameter training. Each can build on the review log without changing this decision.
