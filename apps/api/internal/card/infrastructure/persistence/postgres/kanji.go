package postgres

import (
	"cmp"
	"context"
	"fmt"
	"slices"

	"github.com/JosePintos/tora/apps/api/internal/card/domain"
	"github.com/JosePintos/tora/apps/api/internal/platform/database/sqlc"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

// createKanji stores what a new word brings in. It runs in the transaction that
// stores the word.
func createKanji(ctx context.Context, queries *sqlc.Queries, wordID uuid.UUID, kanji domain.WordKanji) error {
	if len(kanji.Readings) > 0 {
		rows := make([]sqlc.CreateCardKanjiParams, len(kanji.Readings))
		for i, reading := range kanji.Readings {
			rows[i] = sqlc.CreateCardKanjiParams{
				CardID:   toUUID(wordID),
				Position: int32(reading.Position), //nolint:gosec // G115: a place in a front of at most 1000 characters
				Kanji:    reading.Kanji,
				Reading:  reading.Reading,
			}
		}
		if _, err := queries.CreateCardKanji(ctx, rows); err != nil {
			return fmt.Errorf("store kanji readings: %w", err)
		}
	}

	// Always in the same order. Two saves that share two kanji could otherwise each
	// hold one and wait for the other forever (a deadlock).
	sorted := slices.SortedFunc(slices.Values(kanji.Chosen), func(a, b domain.ChosenKanji) int {
		return cmp.Compare(a.Kanji, b.Kanji)
	})
	for _, chosen := range sorted {
		cardID, err := queries.ClaimLearnerKanji(ctx, sqlc.ClaimLearnerKanjiParams{
			UserID: toUUID(kanji.UserID),
			Kanji:  chosen.Kanji,
		})
		if err != nil {
			return fmt.Errorf("claim kanji: %w", err)
		}
		if chosen.Card == nil || cardID.Valid {
			continue
		}
		if _, err := queries.CreateCard(ctx, toDB(chosen.Card, nil)); err != nil {
			return fmt.Errorf("store kanji card: %w", err)
		}
		if err := queries.SetLearnerKanjiCard(ctx, sqlc.SetLearnerKanjiCardParams{
			CardID: toUUID(chosen.Card.ID),
			UserID: toUUID(kanji.UserID),
			Kanji:  chosen.Kanji,
		}); err != nil {
			return fmt.Errorf("link kanji card: %w", err)
		}
	}
	return nil
}

func (r *Repository) ListKanjiStatuses(ctx context.Context, userID uuid.UUID, kanji []string) (map[string]domain.KanjiStatus, error) {
	rows, err := r.queries.ListLearnerKanji(ctx, sqlc.ListLearnerKanjiParams{UserID: toUUID(userID), Kanji: kanji})
	if err != nil {
		return nil, err
	}
	statuses := make(map[string]domain.KanjiStatus, len(rows))
	for _, row := range rows {
		statuses[row.Kanji] = domain.KanjiKnown
		if row.CardID.Valid {
			statuses[row.Kanji] = domain.KanjiHasCard
		}
	}
	return statuses, nil
}

func (r *Repository) ListLearnerKanji(ctx context.Context, userID uuid.UUID, kanji []string) (map[string]domain.LearnerKanji, error) {
	rows, err := r.queries.ListLearnerKanji(ctx, sqlc.ListLearnerKanjiParams{UserID: toUUID(userID), Kanji: kanji})
	if err != nil {
		return nil, err
	}
	learner := make(map[string]domain.LearnerKanji, len(rows))
	for _, row := range rows {
		var own domain.LearnerKanji
		if row.CardID.Valid {
			id := uuid.UUID(row.CardID.Bytes)
			own.CardID = &id
		}
		learner[row.Kanji] = own
	}
	return learner, nil
}

func (r *Repository) ListKanjiReadings(ctx context.Context, cardID uuid.UUID) ([]domain.KanjiReading, error) {
	rows, err := r.queries.ListCardKanji(ctx, toUUID(cardID))
	if err != nil {
		return nil, err
	}
	readings := make([]domain.KanjiReading, len(rows))
	for i, row := range rows {
		readings[i] = domain.KanjiReading{Position: int(row.Position), Kanji: row.Kanji, Reading: row.Reading}
	}
	return readings, nil
}

func toUUID(id uuid.UUID) pgtype.UUID {
	return pgtype.UUID{Bytes: id, Valid: true}
}
