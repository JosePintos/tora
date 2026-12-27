// Package postgres stores the dictionary in PostgreSQL.
package postgres

import (
	"context"
	"errors"
	"fmt"
	"io"
	"math"
	"time"

	"github.com/JosePintos/tora/apps/api/internal/dictionary/application/ports"
	"github.com/JosePintos/tora/apps/api/internal/dictionary/domain"
	"github.com/JosePintos/tora/apps/api/internal/platform/database/sqlc"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

// batchSize is how many entries a load holds in memory before it stores them.
const batchSize = 1000

type Repository struct {
	db      *pgxpool.Pool
	queries *sqlc.Queries
}

// New takes the pool and not only the queries, because a search and a load each
// need a transaction.
func New(db *pgxpool.Pool) *Repository {
	return &Repository{db: db, queries: sqlc.New(db)}
}

func (r *Repository) Search(ctx context.Context, key string, limit int) (ports.Found, error) {
	var found ports.Found
	// One snapshot for both queries, so a load that ends in between can't mix two
	// versions of the dictionary.
	err := pgx.BeginTxFunc(ctx, r.db, pgx.TxOptions{
		IsoLevel:   pgx.RepeatableRead,
		AccessMode: pgx.ReadOnly,
	}, func(tx pgx.Tx) error {
		queries := r.queries.WithTx(tx)

		source, err := queries.GetDictionarySource(ctx)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil // No dictionary is loaded, so there is nothing to search.
		}
		if err != nil {
			return fmt.Errorf("read dictionary source: %w", err)
		}
		found.SourceDate = &source.SourceDate.Time

		rows, err := queries.SearchDictionary(ctx, sqlc.SearchDictionaryParams{
			Key:        key,
			MaxResults: int32(max(0, min(limit, math.MaxInt32))), //nolint:gosec // G115: within range, just above
		})
		if err != nil {
			return fmt.Errorf("search dictionary: %w", err)
		}
		for _, row := range rows {
			entry, err := toDomain(row)
			if err != nil {
				return err
			}
			found.Entries = append(found.Entries, entry)
		}
		return nil
	})
	if err != nil {
		return ports.Found{}, err
	}
	return found, nil
}

func (r *Repository) EntryExists(ctx context.Context, id int32) (bool, error) {
	return r.queries.DictionaryEntryExists(ctx, id)
}

// Replace deletes the old rows instead of using TRUNCATE, which would block every
// search until the load ends. Searches read the old rows until the commit.
func (r *Repository) Replace(ctx context.Context, source ports.EntrySource, loadedAt time.Time) (ports.Replaced, error) {
	var replaced ports.Replaced
	err := pgx.BeginFunc(ctx, r.db, func(tx pgx.Tx) error {
		queries := r.queries.WithTx(tx)

		// The terms first, so deleting an entry has none left to look for.
		if err := queries.DeleteDictionaryTerms(ctx); err != nil {
			return fmt.Errorf("delete old terms: %w", err)
		}
		if err := queries.DeleteDictionaryEntries(ctx); err != nil {
			return fmt.Errorf("delete old entries: %w", err)
		}

		if err := copyEntries(ctx, queries, source, &replaced); err != nil {
			return err
		}

		if replaced.Entries > math.MaxInt32 {
			return fmt.Errorf("too many entries: %d", replaced.Entries)
		}
		if err := queries.SetDictionarySource(ctx, sqlc.SetDictionarySourceParams{
			SourceDate: pgtype.Date{Time: source.Date(), Valid: true},
			LoadedAt:   pgtype.Timestamptz{Time: loadedAt, Valid: true},
			EntryCount: int32(replaced.Entries), //nolint:gosec // G115: checked just above
		}); err != nil {
			return fmt.Errorf("store dictionary source: %w", err)
		}

		size, err := queries.GetDictionarySize(ctx)
		if err != nil {
			return fmt.Errorf("measure tables: %w", err)
		}
		replaced.Bytes = size
		return nil
	})
	if err != nil {
		return ports.Replaced{}, err
	}
	return replaced, nil
}

// copyEntries reads the source to its end and stores it in batches.
func copyEntries(ctx context.Context, queries *sqlc.Queries, source ports.EntrySource, replaced *ports.Replaced) error {
	entries := make([]sqlc.CopyDictionaryEntriesParams, 0, batchSize)
	var terms []sqlc.CopyDictionaryTermsParams

	store := func() error {
		if _, err := queries.CopyDictionaryEntries(ctx, entries); err != nil {
			return fmt.Errorf("store entries: %w", err)
		}
		if _, err := queries.CopyDictionaryTerms(ctx, terms); err != nil {
			return fmt.Errorf("store terms: %w", err)
		}
		replaced.Entries += len(entries)
		replaced.Terms += len(terms)
		entries, terms = entries[:0], terms[:0]
		return nil
	}

	for {
		entry, err := source.Next()
		if errors.Is(err, io.EOF) {
			return store()
		}
		if err != nil {
			return fmt.Errorf("read dictionary: %w", err)
		}

		entryTerms, skipped := entry.Terms()
		replaced.Skipped += skipped
		if len(entryTerms) == 0 {
			// Nothing could ever find it.
			replaced.Skipped++
			continue
		}
		row, err := toDB(entry)
		if err != nil {
			return err
		}
		entries = append(entries, row)
		terms = append(terms, termsToDB(entry.ID, entryTerms)...)

		if len(entries) == batchSize {
			if err := store(); err != nil {
				return err
			}
		}
	}
}

var (
	_ ports.DictionaryRepository = (*Repository)(nil)
	_ ports.DictionaryStore      = (*Repository)(nil)
)

func termsToDB(entryID int32, terms []domain.Term) []sqlc.CopyDictionaryTermsParams {
	rows := make([]sqlc.CopyDictionaryTermsParams, len(terms))
	for i, term := range terms {
		rows[i] = sqlc.CopyDictionaryTermsParams{EntryID: entryID, Term: term.Key, Common: term.Common}
	}
	return rows
}
