-- dictionary_entry_id is the word that the card was made from. NULL means that
-- the card was typed by hand (docs/specs/_root/0008-look-up-and-save-word/index.md).
--
-- No foreign key, on purpose: loading a new version of the dictionary replaces
-- every entry, and a card must outlive its entry. Code that reads this column
-- must treat a missing entry as normal.
ALTER TABLE cards ADD COLUMN dictionary_entry_id INTEGER CHECK (dictionary_entry_id > 0);
