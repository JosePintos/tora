-- The dictionary context's tables (docs/specs/_root/0008-look-up-and-save-word/index.md).
-- They hold a copy of JMdict. Only a load changes them, and it replaces every row.

CREATE TABLE dictionary_entries (
    -- JMdict's own number for the word (ent_seq).
    id      INTEGER PRIMARY KEY CHECK (id > 0),
    -- The writings, readings and meanings. One document and not tables of their
    -- own, because an entry is always read whole and never searched inside.
    content JSONB NOT NULL
);

-- The texts that find an entry, as search keys (domain.SearchKey).
CREATE TABLE dictionary_terms (
    entry_id INTEGER NOT NULL REFERENCES dictionary_entries(id) ON DELETE CASCADE,
    -- "C" compares character by character, so an ordinary index can find every
    -- term that starts with a text.
    term     TEXT COLLATE "C" NOT NULL,
    common   BOOLEAN NOT NULL,
    PRIMARY KEY (entry_id, term)
);

-- INCLUDE lets a search choose and order the words from the index alone.
CREATE INDEX idx_dictionary_terms_term ON dictionary_terms(term) INCLUDE (entry_id, common);

-- Which version of JMdict is loaded. The key allows only one row.
CREATE TABLE dictionary_source (
    id          BOOLEAN PRIMARY KEY DEFAULT TRUE CHECK (id),
    source_date DATE NOT NULL,
    loaded_at   TIMESTAMPTZ NOT NULL,
    entry_count INTEGER NOT NULL CHECK (entry_count > 0)
);
