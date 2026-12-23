-- name: CreateCard :one
INSERT INTO cards (id, deck_id, front, back, created_at)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: UpdateCard :execrows
UPDATE cards
SET front = @front,
    back  = @back
WHERE id = @id;

-- DeleteCard also deletes the card's schedules and reviews, through the
-- ON DELETE CASCADE of their foreign keys.
-- name: DeleteCard :execrows
DELETE FROM cards
WHERE id = $1;

-- name: ListCardsByDeck :many
SELECT *
FROM cards
WHERE deck_id = $1
-- id breaks ties so the order is deterministic even when timestamps are equal.
ORDER BY created_at ASC, id ASC;

-- name: ListCardsByDecks :many
-- Cards of several decks in one query (used by the DataLoader for Deck.cards).
-- Same order as ListCardsByDeck within each deck.
SELECT *
FROM cards
WHERE deck_id = ANY(@deck_ids::uuid[])
ORDER BY deck_id, created_at ASC, id ASC;

-- name: CountCardsByDecks :many
-- Card counts of several decks in one query (used by the DataLoader for
-- Deck.cardCount). Decks without cards have no row. The idx_cards_deck_id
-- index answers it without reading card contents.
SELECT deck_id, COUNT(*)::int AS card_count
FROM cards
WHERE deck_id = ANY(@deck_ids::uuid[])
GROUP BY deck_id;

-- name: GetCardByID :one
SELECT *
FROM cards
WHERE id = $1;

-- name: ListCardsByIDs :many
-- Cards by ID in one query (used by the DataLoader for ScheduledCard.card).
SELECT *
FROM cards
WHERE id = ANY(@ids::uuid[]);
