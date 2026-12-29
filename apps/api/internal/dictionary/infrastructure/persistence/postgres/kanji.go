package postgres

import (
	"context"
	"encoding/json"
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
)

// kanjiLoadLockID is like loadLockID, for the kanji. Words and kanji may load at
// the same time.
const kanjiLoadLockID = 8_000_018

// The shape of dictionary_kanji.content. Only this file writes and reads it.
type kanjiContent struct {
	On       []string `json:"on"`
	Kun      []string `json:"kun"`
	Meanings []string `json:"meanings"`
}

// addKanji adds the kanji of the writings in found. It runs in the transaction of
// the search, so words and kanji come from one moment.
func addKanji(ctx context.Context, queries *sqlc.Queries, found *ports.Found) error {

	seen := map[string]bool{}
	var literals []string
	for _, entry := range found.Entries {
		for _, writing := range entry.Writings {
			if writing.SearchOnly {
				continue
			}
			for _, literal := range domain.KanjiIn(writing.Text) {
				if !seen[literal] {
					seen[literal] = true
					literals = append(literals, literal)
				}
			}
		}
	}
	var err error
	found.KanjiSourceDate, found.Kanji, err = readKanjiData(ctx, queries, literals)
	return err
}

func (r *Repository) FindKanji(ctx context.Context, literals []string) (*time.Time, map[string]domain.Kanji, error) {
	var date *time.Time
	var kanji map[string]domain.Kanji
	// One snapshot for both queries, as in Search.
	err := pgx.BeginTxFunc(ctx, r.db, pgx.TxOptions{
		IsoLevel:   pgx.RepeatableRead,
		AccessMode: pgx.ReadOnly,
	}, func(tx pgx.Tx) error {
		var err error
		date, kanji, err = readKanjiData(ctx, r.queries.WithTx(tx), literals)
		return err
	})
	if err != nil {
		return nil, nil, err
	}
	return date, kanji, nil
}

// readKanjiData returns no date and no kanji when none are loaded, because everything
// else works without them. Run it in a transaction with one snapshot, so the date and
// the kanji belong together.
func readKanjiData(ctx context.Context, queries *sqlc.Queries, literals []string) (*time.Time, map[string]domain.Kanji, error) {
	source, err := queries.GetDictionaryKanjiSource(ctx)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil, nil
	}
	if err != nil {
		return nil, nil, fmt.Errorf("read kanji source: %w", err)
	}
	if len(literals) == 0 {
		return &source.SourceDate.Time, nil, nil
	}
	rows, err := queries.ListDictionaryKanji(ctx, literals)
	if err != nil {
		return nil, nil, fmt.Errorf("list kanji: %w", err)
	}
	kanji, err := kanjiToDomain(rows)
	if err != nil {
		return nil, nil, err
	}
	return &source.SourceDate.Time, kanji, nil
}

// ReplaceKanji follows Replace, and like it uses DELETE so that searches go on.
// It needs no VACUUM of its own: the table is small, and Postgres cleans it up in
// the background.
func (r *Repository) ReplaceKanji(ctx context.Context, source ports.KanjiSource, loadedAt time.Time, accept ports.Accept) (int, error) {
	var stored int
	err := pgx.BeginFunc(ctx, r.db, func(tx pgx.Tx) error {
		queries := r.queries.WithTx(tx)

		locked, err := queries.TryLockDictionaryLoad(ctx, kanjiLoadLockID)
		if err != nil {
			return fmt.Errorf("lock the kanji: %w", err)
		}
		if !locked {
			return ports.ErrLoadRunning
		}

		current, err := queries.GetDictionaryKanjiSource(ctx)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("read kanji source: %w", err)
		}
		if err == nil {
			if err := accept.Date(current.SourceDate.Time, source.Date()); err != nil {
				return err
			}
		}
		before, err := queries.CountDictionaryKanji(ctx)
		if err != nil {
			return fmt.Errorf("count kanji: %w", err)
		}
		if err := queries.DeleteDictionaryKanji(ctx); err != nil {
			return fmt.Errorf("delete old kanji: %w", err)
		}

		rows, err := readKanji(source)
		if err != nil {
			return err
		}
		if _, err := queries.CopyDictionaryKanji(ctx, rows); err != nil {
			return fmt.Errorf("store kanji: %w", err)
		}
		if err := accept.Size(int(before), len(rows)); err != nil {
			return err
		}
		if len(rows) > math.MaxInt32 {
			return fmt.Errorf("too many kanji: %d", len(rows))
		}
		if err := queries.SetDictionaryKanjiSource(ctx, sqlc.SetDictionaryKanjiSourceParams{
			SourceDate: pgtype.Date{Time: source.Date(), Valid: true},
			LoadedAt:   pgtype.Timestamptz{Time: loadedAt, Valid: true},
			KanjiCount: int32(len(rows)), //nolint:gosec // G115: checked just above
		}); err != nil {
			return fmt.Errorf("store kanji source: %w", err)
		}
		stored = len(rows)
		return nil
	})
	if err != nil {
		return 0, err
	}
	return stored, nil
}

// readKanji holds them all in memory: there are only about 13,100 small rows.
func readKanji(source ports.KanjiSource) ([]sqlc.CopyDictionaryKanjiParams, error) {
	var rows []sqlc.CopyDictionaryKanjiParams
	for {
		kanji, err := source.Next()
		if errors.Is(err, io.EOF) {
			return rows, nil
		}
		if err != nil {
			return nil, fmt.Errorf("read kanji: %w", err)
		}
		encoded, err := json.Marshal(kanjiContent{
			On:       list(kanji.On),
			Kun:      list(kanji.Kun),
			Meanings: list(kanji.Meanings),
		})
		if err != nil {
			return nil, fmt.Errorf("encode kanji %s: %w", kanji.Literal, err)
		}
		rows = append(rows, sqlc.CopyDictionaryKanjiParams{Literal: kanji.Literal, Content: encoded})
	}
}

func (r *Repository) AllKanji(ctx context.Context) (map[string]domain.Kanji, error) {
	rows, err := r.queries.ListAllDictionaryKanji(ctx)
	if err != nil {
		return nil, fmt.Errorf("list kanji: %w", err)
	}
	return kanjiToDomain(rows)
}

func (r *Repository) EachEntry(ctx context.Context, use func(*domain.Entry) error) error {
	var after int32
	for {
		rows, err := r.queries.ListDictionaryEntriesAfter(ctx, sqlc.ListDictionaryEntriesAfterParams{
			After:      after,
			MaxResults: batchSize,
		})
		if err != nil {
			return fmt.Errorf("list entries: %w", err)
		}
		if len(rows) == 0 {
			return nil
		}
		for _, row := range rows {
			entry, err := toDomain(row)
			if err != nil {
				return err
			}
			if err := use(entry); err != nil {
				return err
			}
		}
		after = rows[len(rows)-1].ID
	}
}

func kanjiToDomain(rows []sqlc.DictionaryKanji) (map[string]domain.Kanji, error) {
	result := make(map[string]domain.Kanji, len(rows))
	for _, row := range rows {
		var stored kanjiContent
		if err := json.Unmarshal(row.Content, &stored); err != nil {
			return nil, fmt.Errorf("decode kanji %s: %w", row.Literal, err)
		}
		result[row.Literal] = domain.Kanji{
			Literal:  row.Literal,
			On:       stored.On,
			Kun:      stored.Kun,
			Meanings: stored.Meanings,
		}
	}
	return result, nil
}

var (
	_ ports.KanjiStore        = (*Repository)(nil)
	_ ports.DictionaryContent = (*Repository)(nil)
)
