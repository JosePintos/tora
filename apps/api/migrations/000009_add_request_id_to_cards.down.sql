DROP INDEX IF EXISTS idx_cards_deck_id_request_id;
ALTER TABLE cards DROP COLUMN IF EXISTS request_id;
