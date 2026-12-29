-- The stories that a learner writes to remember a word, a kanji's meaning or one of
-- its readings (docs/specs/_root/0011-write-your-stories/index.md). No row means no
-- story: an empty one is never stored.

-- The story of a whole word. It belongs to the owner of the card's deck, so it needs
-- no user of its own.
CREATE TABLE card_stories (
    card_id    UUID PRIMARY KEY REFERENCES cards(id) ON DELETE CASCADE,
    story      TEXT NOT NULL CHECK (story <> ''),
    updated_at TIMESTAMPTZ NOT NULL
);

-- The stories of a kanji, shared by all the learner's words. Nothing points to cards
-- or to the dictionary, on purpose: a story outlives the card it was written on, and
-- loading a new kanji dictionary replaces every row there.
CREATE TABLE kanji_stories (
    user_id    UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    kanji      TEXT NOT NULL CHECK (char_length(kanji) = 1),
    -- The dictionary reading in hiragana, such as かみ. Without one, the sound itself.
    -- Empty means that the story is about the meaning.
    reading    TEXT NOT NULL,
    story      TEXT NOT NULL CHECK (story <> ''),
    updated_at TIMESTAMPTZ NOT NULL,
    PRIMARY KEY (user_id, kanji, reading)
);
