-- name: CreateCard :one
-- A repeat of a request returns the card that the first one created. One
-- statement, because two repeats at the same moment would both pass a check
-- first. The update changes nothing: DO NOTHING would return no row.
INSERT INTO cards (id, deck_id, front, back, reading, created_at, request_id, dictionary_entry_id)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
ON CONFLICT (deck_id, request_id) DO UPDATE SET request_id = EXCLUDED.request_id
RETURNING *;

-- name: UpdateCard :one
-- Without a reading, the column keeps its own value. Writing back the one that
-- was loaded before could undo a change made in between (a lost update).
UPDATE cards
SET front   = @front,
    back    = @back,
    reading = COALESCE(sqlc.narg('reading')::text, reading)
WHERE id = @id
RETURNING *;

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

-- name: ListCardsForWords :many
-- The cards in these decks that are linked to one of the dictionary entries, or
-- have one of the fronts. The deck index limits what it reads, so the two other
-- conditions need no index of their own.
SELECT *
FROM cards
WHERE deck_id = ANY(@deck_ids::uuid[])
  AND (dictionary_entry_id = ANY(@entry_ids::int[]) OR front = ANY(@fronts::text[]));

-- name: CountCardsByEntry :many
-- How many cards point to each dictionary entry, over all users. Only the owner's
-- private commands need it, so it may read the whole table.
SELECT dictionary_entry_id::int AS entry_id, COUNT(*)::int AS card_count
FROM cards
WHERE dictionary_entry_id IS NOT NULL
GROUP BY dictionary_entry_id;

-- name: GetCardByID :one
SELECT *
FROM cards
WHERE id = $1;

-- name: ListCardsByIDs :many
-- Cards by ID in one query (used by the DataLoader for ScheduledCard.card).
SELECT *
FROM cards
WHERE id = ANY(@ids::uuid[]);
