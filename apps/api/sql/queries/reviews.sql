-- name: GetCardSchedule :one
SELECT *
FROM card_schedules
WHERE user_id = $1 AND card_id = $2;

-- ListCardStates leaves out the cards that the user has never reviewed. The primary
-- key (user_id, card_id) serves it.
-- name: ListCardStates :many
SELECT card_id, state
FROM card_schedules
WHERE user_id = @user_id AND card_id = ANY(@card_ids::uuid[]);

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

-- CountFirstReviewsSince is how many cards the user has started since @since:
-- a card's first review is the only one whose previous state is 'new'.
-- name: CountFirstReviewsSince :one
SELECT count(*)
FROM reviews
WHERE user_id = @user_id
  AND reviewed_at >= @since
  AND prev_state = 'new';

-- ListDueCardSchedules is one page of the user's cards that are due by @now,
-- oldest due first. It's keyset pagination: a page starts strictly after the
-- (due, card_id) of the previous page's last row, so it costs the same however
-- deep the page is (OFFSET would read and discard every earlier row). The row
-- comparison and the ORDER BY match idx_card_schedules_user_id_due. The first
-- page passes '-infinity' as @after_due.
--
-- It reads only the review context's own table: schedules are created after an
-- ownership check and are deleted with their card.
-- name: ListDueCardSchedules :many
SELECT *
FROM card_schedules
WHERE user_id = @user_id
  AND due <= @now
  AND (due, card_id) > (@after_due::timestamptz, @after_card_id::uuid)
ORDER BY due, card_id
LIMIT @max_rows;

-- ListNewCards is one page of the user's cards that have never been reviewed,
-- oldest first, with the same keyset pagination on (created_at, id).
--
-- The pages cover only the first @max_total of those cards, which is how the
-- daily limit is applied. The cut comes before the cursor, in the subquery:
-- capping each page instead would let a client pass the limit by asking for
-- the next page.
--
-- Deliberate trade-off (docs/adrs/review-scheduling.md): only this query and
-- GetStudyStats read the card context's tables from the review context. "Cards
-- with no schedule" can't be paginated or counted efficiently across two
-- services, so they join cards and decks here instead of asking the card
-- context for every card ID.
-- name: ListNewCards :many
SELECT n.id, n.created_at
FROM (
    SELECT c.id, c.created_at
    FROM cards c
    JOIN decks d ON d.id = c.deck_id
    WHERE d.owner_id = @user_id
      AND NOT EXISTS (
          SELECT 1
          FROM card_schedules s
          WHERE s.user_id = @user_id AND s.card_id = c.id
      )
    ORDER BY c.created_at, c.id
    LIMIT @max_total
) n
WHERE (n.created_at, n.id) > (@after_created_at::timestamptz, @after_card_id::uuid)
ORDER BY n.created_at, n.id
LIMIT @max_rows;

-- GetStudyStats is every count behind studyStats, in one statement. A statement
-- sees one snapshot of the data, so an answer saved at the same moment is in
-- all the counts or in none of them.
--
-- The conditions must stay the same as in the study queue's queries: due_now as
-- in ListDueCardSchedules, new_cards as in ListNewCards (without the daily cut)
-- and started_today as in CountFirstReviewsSince. An integration test compares
-- them. Like ListNewCards, it reads the card context's tables.
--
-- next_due is the earliest card that is still to come. Its condition is the
-- opposite of due_now's, so a card is in one or the other, never in both. The
-- cast is for sqlc, which can't tell the type of min() with a filter.
-- name: GetStudyStats :one
SELECT s.due_now, s.next_due, s.learning, s.review, s.relearning,
       n.new_cards,
       r.reviewed_today, r.started_today
FROM (
    SELECT count(*) FILTER (WHERE own.due <= @now)            AS due_now,
           (min(own.due) FILTER (WHERE own.due > @now))::timestamptz AS next_due,
           count(*) FILTER (WHERE own.state = 'learning')     AS learning,
           count(*) FILTER (WHERE own.state = 'review')       AS review,
           count(*) FILTER (WHERE own.state = 'relearning')   AS relearning
    FROM card_schedules own
    WHERE own.user_id = @user_id
) s
CROSS JOIN (
    SELECT count(*) AS new_cards
    FROM cards c
    JOIN decks d ON d.id = c.deck_id
    WHERE d.owner_id = @user_id
      AND NOT EXISTS (
          SELECT 1
          FROM card_schedules cs
          WHERE cs.user_id = @user_id AND cs.card_id = c.id
      )
) n
CROSS JOIN (
    SELECT count(*)                                           AS reviewed_today,
           count(*) FILTER (WHERE today.prev_state = 'new')   AS started_today
    FROM reviews today
    WHERE today.user_id = @user_id
      AND today.reviewed_at >= @start_of_day
) r;
