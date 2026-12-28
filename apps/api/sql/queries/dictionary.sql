-- name: SearchDictionary :many
-- The words with a term that starts with the key. chr(1114111) is the last
-- character that Unicode has, so the range holds every such term. LIKE could skip
-- the index, and would read % and _ in the key as wildcards.
WITH found AS (
    SELECT entry_id,
           MIN(CASE WHEN term = @key AND common THEN 0
                    WHEN term = @key THEN 1
                    WHEN common THEN 2
                    ELSE 3 END) AS rank,
           MIN(char_length(term)) AS length
    FROM dictionary_terms
    WHERE term >= @key AND term < @key || chr(1114111)
    GROUP BY entry_id
    ORDER BY rank, length, entry_id
    LIMIT @max_results
)
SELECT e.id, e.content
FROM found
JOIN dictionary_entries e ON e.id = found.entry_id
ORDER BY found.rank, found.length, e.id;

-- name: DictionaryEntryExists :one
SELECT EXISTS (SELECT 1 FROM dictionary_entries WHERE id = @id);

-- name: ListMissingDictionaryEntries :many
-- Those of the ids that no entry has.
SELECT wanted.id::int AS id
FROM unnest(@ids::int[]) AS wanted(id)
WHERE NOT EXISTS (SELECT 1 FROM dictionary_entries e WHERE e.id = wanted.id);

-- name: GetDictionarySource :one
SELECT * FROM dictionary_source;

-- name: TryLockDictionaryLoad :one
-- Lets one load run at a time. Postgres frees the lock when the transaction ends,
-- also when the program that holds it stops halfway.
SELECT pg_try_advisory_xact_lock(@lock_id::bigint);

-- name: CountDictionaryEntries :one
SELECT count(*) FROM dictionary_entries;

-- name: DeleteDictionaryTerms :exec
DELETE FROM dictionary_terms;

-- name: DeleteDictionaryEntries :exec
DELETE FROM dictionary_entries;

-- name: CopyDictionaryEntries :copyfrom
INSERT INTO dictionary_entries (id, content) VALUES ($1, $2);

-- name: CopyDictionaryTerms :copyfrom
INSERT INTO dictionary_terms (entry_id, term, common) VALUES ($1, $2, $3);

-- name: SetDictionarySource :exec
INSERT INTO dictionary_source (source_date, loaded_at, entry_count)
VALUES ($1, $2, $3)
ON CONFLICT (id) DO UPDATE
SET source_date = EXCLUDED.source_date,
    loaded_at   = EXCLUDED.loaded_at,
    entry_count = EXCLUDED.entry_count;

-- name: GetDictionarySize :one
-- The bytes on disk, with indexes.
SELECT (pg_total_relation_size('dictionary_entries') +
        pg_total_relation_size('dictionary_terms') +
        pg_total_relation_size('dictionary_source'))::bigint AS bytes;

-- name: ListDictionaryEntriesAfter :many
-- One page of all entries, for a check that reads the whole dictionary.
SELECT id, content FROM dictionary_entries
WHERE id > @after
ORDER BY id
LIMIT @max_results;

-- name: GetDictionaryKanjiSource :one
SELECT * FROM dictionary_kanji_source;

-- name: ListDictionaryKanji :many
SELECT literal, content FROM dictionary_kanji WHERE literal = ANY(@literals::text[]);

-- name: ListAllDictionaryKanji :many
SELECT literal, content FROM dictionary_kanji;

-- name: CountDictionaryKanji :one
SELECT count(*) FROM dictionary_kanji;

-- name: DeleteDictionaryKanji :exec
DELETE FROM dictionary_kanji;

-- name: CopyDictionaryKanji :copyfrom
INSERT INTO dictionary_kanji (literal, content) VALUES ($1, $2);

-- name: SetDictionaryKanjiSource :exec
INSERT INTO dictionary_kanji_source (source_date, loaded_at, kanji_count)
VALUES ($1, $2, $3)
ON CONFLICT (id) DO UPDATE
SET source_date = EXCLUDED.source_date,
    loaded_at   = EXCLUDED.loaded_at,
    kanji_count = EXCLUDED.kanji_count;
