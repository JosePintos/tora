-- sentence is where the learner met the word. An empty text means that the card has
-- none, as for the reading (docs/specs/_root/0014-sentence-where-you-met-it/index.md).
--
-- The default fills the cards that exist, and the ones that the API version
-- before this column still adds during a deploy.
ALTER TABLE cards ADD COLUMN sentence TEXT NOT NULL DEFAULT '';
