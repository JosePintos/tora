-- request_id is the ID that the client sent with the request that created the
-- card. Sending that request again returns this card instead of adding another
-- (docs/specs/_root/0006-card-management/index.md).
--
-- Unique inside a deck, not across the table, so a client can never learn that
-- another user's ID exists. Postgres never treats two NULLs as equal, so cards
-- without one don't clash.
ALTER TABLE cards ADD COLUMN request_id UUID;

CREATE UNIQUE INDEX idx_cards_deck_id_request_id ON cards(deck_id, request_id);
