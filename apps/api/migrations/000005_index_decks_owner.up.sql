-- ListDecksByOwner filters on owner_id and sorts by created_at. A composite
-- index answers both: Postgres finds one owner's decks and reads them already
-- in order, without a separate sort step.
CREATE INDEX idx_decks_owner_id_created_at ON decks(owner_id, created_at);
