-- The review context's tables (docs/adrs/review-scheduling.md).
--
-- card_schedules holds each user's current memory of each card. A row is
-- created on the user's first review of the card: a card with no row is New.
-- reviews is the append-only log of every answer, with the schedule as it was
-- before the answer.
--
-- States and ratings are stored as text, not as numbers. A number would tie
-- the data to the order of Go constants; text stays readable in SQL and can't
-- silently change meaning if the constants are renumbered.

CREATE TABLE card_schedules (
    user_id     UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    card_id     UUID NOT NULL REFERENCES cards(id) ON DELETE CASCADE,
    state       TEXT NOT NULL CHECK (state IN ('learning', 'review', 'relearning')),
    due         TIMESTAMPTZ NOT NULL,
    stability   DOUBLE PRECISION NOT NULL CHECK (stability > 0),
    difficulty  DOUBLE PRECISION NOT NULL CHECK (difficulty > 0),
    steps_left  INTEGER NOT NULL CHECK (steps_left >= 0),
    reps        INTEGER NOT NULL CHECK (reps > 0),
    lapses      INTEGER NOT NULL CHECK (lapses >= 0),
    last_review TIMESTAMPTZ NOT NULL,
    PRIMARY KEY (user_id, card_id)
);

-- "Which of my cards are due?": equality on user_id, then a range and sort on
-- due. card_id breaks ties so pages are stable.
CREATE INDEX idx_card_schedules_user_id_due ON card_schedules(user_id, due, card_id);

-- Deleting a card cascades to its schedules. Without an index on card_id,
-- every card deletion would scan the whole table to find them.
CREATE INDEX idx_card_schedules_card_id ON card_schedules(card_id);

CREATE TABLE reviews (
    id               UUID PRIMARY KEY,
    user_id          UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    card_id          UUID NOT NULL REFERENCES cards(id) ON DELETE CASCADE,
    rating           TEXT NOT NULL CHECK (rating IN ('again', 'hard', 'good', 'easy')),
    reviewed_at      TIMESTAMPTZ NOT NULL,

    -- The schedule before this answer. For the first review of a card it is
    -- the New schedule: no stability yet, and no previous review.
    prev_state       TEXT NOT NULL CHECK (prev_state IN ('new', 'learning', 'review', 'relearning')),
    prev_due         TIMESTAMPTZ NOT NULL,
    prev_stability   DOUBLE PRECISION NOT NULL CHECK (prev_stability >= 0),
    prev_difficulty  DOUBLE PRECISION NOT NULL CHECK (prev_difficulty >= 0),
    prev_steps_left  INTEGER NOT NULL CHECK (prev_steps_left >= 0),
    prev_reps        INTEGER NOT NULL CHECK (prev_reps >= 0),
    prev_lapses      INTEGER NOT NULL CHECK (prev_lapses >= 0),
    prev_last_review TIMESTAMPTZ
);

-- One card's history for one user, in order: undo, statistics, and replaying
-- the log to train per-user FSRS parameters.
CREATE INDEX idx_reviews_user_id_card_id_reviewed_at ON reviews(user_id, card_id, reviewed_at);

CREATE INDEX idx_reviews_card_id ON reviews(card_id);
