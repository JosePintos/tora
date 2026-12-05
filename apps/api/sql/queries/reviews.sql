-- name: GetCardSchedule :one
SELECT *
FROM card_schedules
WHERE user_id = $1 AND card_id = $2;

-- InsertCardSchedule creates the schedule on a card's first review. If another
-- request created it first, nothing is inserted and 0 rows are reported, which
-- the repository turns into a conflict.
-- name: InsertCardSchedule :execrows
INSERT INTO card_schedules (
    user_id, card_id, state, due, stability, difficulty,
    steps_left, reps, lapses, last_review
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
ON CONFLICT (user_id, card_id) DO NOTHING;

-- UpdateCardSchedule is an optimistic compare-and-set: it updates the schedule
-- only if it still has the last review the caller read. 0 rows means another
-- review got there first.
-- name: UpdateCardSchedule :execrows
UPDATE card_schedules
SET state       = @state,
    due         = @due,
    stability   = @stability,
    difficulty  = @difficulty,
    steps_left  = @steps_left,
    reps        = @reps,
    lapses      = @lapses,
    last_review = @last_review
WHERE user_id = @user_id
  AND card_id = @card_id
  AND last_review = @prev_last_review;

-- name: InsertReview :exec
INSERT INTO reviews (
    id, user_id, card_id, rating, reviewed_at,
    prev_state, prev_due, prev_stability, prev_difficulty,
    prev_steps_left, prev_reps, prev_lapses, prev_last_review
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13);

-- name: ListReviewsByCard :many
SELECT *
FROM reviews
WHERE user_id = $1 AND card_id = $2
ORDER BY reviewed_at, id;
