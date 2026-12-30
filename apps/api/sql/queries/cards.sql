-- name: CreateCard :one
-- A repeat of a request returns the card that the first one created. One
-- statement, because two repeats at the same moment would both pass a check
-- first. The update changes nothing: DO NOTHING would return no row.
INSERT INTO cards (id, deck_id, front, back, reading, created_at, request_id, dictionary_entry_id, kanji_word, sentence)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
ON CONFLICT (deck_id, request_id) DO UPDATE SET request_id = EXCLUDED.request_id
RETURNING *;

-- name: CreateCardKanji :copyfrom
INSERT INTO card_kanji (card_id, position, kanji, reading) VALUES ($1, $2, $3, $4);

-- name: ListCardKanji :many
-- How the kanji of one card sound in it, in the order of the front.
SELECT position, kanji, reading FROM card_kanji WHERE card_id = $1 ORDER BY position;

-- name: ClaimLearnerKanji :one
-- The update changes nothing. It locks the row, so a second save of the same
-- kanji waits here and then sees the card that the first one made.
INSERT INTO learner_kanji (user_id, kanji) VALUES ($1, $2)
ON CONFLICT (user_id, kanji) DO UPDATE SET kanji = EXCLUDED.kanji
RETURNING card_id;

-- name: SetLearnerKanjiCard :exec
UPDATE learner_kanji SET card_id = @card_id WHERE user_id = @user_id AND kanji = @kanji;

-- name: ListLearnerKanji :many
SELECT kanji, card_id FROM learner_kanji
WHERE user_id = @user_id AND kanji = ANY(@kanji::text[]);

-- name: ListAllLearnerKanji :many
SELECT kanji, card_id FROM learner_kanji WHERE user_id = $1;

-- name: LockCardFront :one
-- The lock keeps the front the same until the transaction ends.
SELECT front FROM cards WHERE id = $1 FOR UPDATE;

-- name: DeleteCardKanji :exec
DELETE FROM card_kanji WHERE card_id = $1;

-- name: UpdateCard :one
-- Without a reading or a sentence, its column keeps its own value. Writing back the
-- one that was loaded before could undo a change made in between (a lost update).
UPDATE cards
SET front    = @front,
    back     = @back,
    reading  = COALESCE(sqlc.narg('reading')::text, reading),
    sentence = COALESCE(sqlc.narg('sentence')::text, sentence)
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
-- have one of the fronts. The front of a kanji card doesn't count, because it
-- stands for the kanji and not for a word. The deck index limits what it reads, so the two other
-- conditions need no index of their own.
SELECT *
FROM cards
WHERE deck_id = ANY(@deck_ids::uuid[])
  AND (dictionary_entry_id = ANY(@entry_ids::int[]) OR (front = ANY(@fronts::text[]) AND kanji_word = ''));

-- name: ListCardsWithKanji :many
-- The words in these decks that have the kanji in their front, newest first. The deck
-- index limits what it reads. An index on card_kanji would miss the cards that were
-- typed by hand.
SELECT *
FROM cards
WHERE deck_id = ANY(@deck_ids::uuid[])
  AND kanji_word = ''
  AND strpos(front, @kanji::text) > 0
ORDER BY created_at DESC, id DESC
LIMIT @max_rows::int;

-- name: ListReadingsOfKanji :many
-- How one kanji sounds in several cards, in the order of each front.
SELECT card_id, reading FROM card_kanji
WHERE card_id = ANY(@card_ids::uuid[]) AND kanji = @kanji
ORDER BY card_id, position;

-- name: ListWordFronts :many
-- The fronts of all words in these decks, oldest first. Kanji cards aren't words.
SELECT front FROM cards
WHERE deck_id = ANY(@deck_ids::uuid[]) AND kanji_word = ''
ORDER BY created_at, id;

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
