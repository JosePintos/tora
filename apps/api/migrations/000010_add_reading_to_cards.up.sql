-- reading is how the front of the card is read, in kana. An empty text means
-- that the card has no reading, so there is one way to say it and not two
-- (docs/specs/_root/0007-reading-on-cards/index.md).
--
-- The default fills the cards that exist, and the ones that the API version
-- before this column still adds during a deploy.
ALTER TABLE cards ADD COLUMN reading TEXT NOT NULL DEFAULT '';
