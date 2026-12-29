-- name: GetCardStory :one
SELECT story FROM card_stories WHERE card_id = $1;

-- name: SaveCardStory :exec
INSERT INTO card_stories (card_id, story, updated_at) VALUES ($1, $2, $3)
ON CONFLICT (card_id) DO UPDATE
SET story      = EXCLUDED.story,
    updated_at = EXCLUDED.updated_at;

-- name: DeleteCardStory :exec
DELETE FROM card_stories WHERE card_id = $1;

-- name: ListKanjiStories :many
SELECT kanji, reading, story FROM kanji_stories
WHERE user_id = @user_id AND kanji = ANY(@kanji::text[]);

-- name: SaveKanjiStory :exec
INSERT INTO kanji_stories (user_id, kanji, reading, story, updated_at) VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (user_id, kanji, reading) DO UPDATE
SET story      = EXCLUDED.story,
    updated_at = EXCLUDED.updated_at;

-- name: DeleteKanjiStory :exec
DELETE FROM kanji_stories WHERE user_id = @user_id AND kanji = @kanji AND reading = @reading;
