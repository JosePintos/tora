-- The kanji of the dictionary context (docs/specs/_root/0010-kanji-before-words/index.md).
-- They hold a part of KANJIDIC2. Only a load changes them, and it replaces every row.

CREATE TABLE dictionary_kanji (
    literal TEXT PRIMARY KEY CHECK (char_length(literal) = 1),
    -- The readings and English meanings, as in the file. One document, because a
    -- kanji is always read whole.
    content JSONB NOT NULL
);

-- Which version of KANJIDIC2 is loaded. The key allows only one row.
CREATE TABLE dictionary_kanji_source (
    id          BOOLEAN PRIMARY KEY DEFAULT TRUE CHECK (id),
    source_date DATE NOT NULL,
    loaded_at   TIMESTAMPTZ NOT NULL,
    kanji_count INTEGER NOT NULL CHECK (kanji_count > 0)
);
