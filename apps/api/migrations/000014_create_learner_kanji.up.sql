-- What a learner has for each kanji, and how the kanji of a card sound in it
-- (docs/specs/_root/0010-kanji-before-words/index.md).
--
-- No foreign key points to dictionary_kanji, on purpose: loading a new version of
-- the kanji dictionary replaces every row there.

-- kanji_word is the word that brought a kanji card in. An empty text means that
-- the card isn't a kanji card. The default fills the cards that exist, and the
-- ones that the API version before this column still adds during a deploy.
ALTER TABLE cards ADD COLUMN kanji_word TEXT NOT NULL DEFAULT '';

-- A kanji without a row here is new to the learner.
CREATE TABLE learner_kanji (
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    kanji   TEXT NOT NULL CHECK (char_length(kanji) = 1),
    -- The learner's card for the kanji. NULL means "I know it". Deleting the card
    -- deletes the row, which makes the kanji new again.
    card_id UUID UNIQUE REFERENCES cards(id) ON DELETE CASCADE,
    PRIMARY KEY (user_id, kanji)
);

CREATE TABLE card_kanji (
    card_id  UUID NOT NULL REFERENCES cards(id) ON DELETE CASCADE,
    -- Counts the kanji of the front, from 0.
    position INTEGER NOT NULL CHECK (position >= 0),
    -- For the repeat mark 々, the kanji that it repeats.
    kanji    TEXT NOT NULL CHECK (char_length(kanji) = 1),
    reading  TEXT NOT NULL CHECK (reading <> ''),
    PRIMARY KEY (card_id, position)
);
