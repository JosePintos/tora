package postgres

import (
	"cmp"
	"context"
	"fmt"
	"math"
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
		learner[row.Kanji] = toLearnerKanji(row.CardID)
	}
	return learner, nil
}

func (r *Repository) ListAllLearnerKanji(ctx context.Context, userID uuid.UUID) (map[string]domain.LearnerKanji, error) {
	rows, err := r.queries.ListAllLearnerKanji(ctx, toUUID(userID))
	if err != nil {
		return nil, err
	}
	learner := make(map[string]domain.LearnerKanji, len(rows))
	for _, row := range rows {
		learner[row.Kanji] = toLearnerKanji(row.CardID)
	}
	return learner, nil
}

func (r *Repository) ListWithKanji(ctx context.Context, deckIDs []uuid.UUID, kanji string, limit int) ([]*domain.Card, error) {
	rows, err := r.queries.ListCardsWithKanji(ctx, sqlc.ListCardsWithKanjiParams{
		DeckIds: toUUIDs(deckIDs),
		Kanji:   kanji,
		MaxRows: int32(min(limit, math.MaxInt32)), //nolint:gosec // G115: capped here
	})
	if err != nil {
		return nil, err
	}
	cards := make([]*domain.Card, len(rows))
	for i, row := range rows {
		cards[i] = toDomain(row)
	}
	return cards, nil
}

func (r *Repository) ListReadingsOfKanji(ctx context.Context, cardIDs []uuid.UUID, kanji string) (map[uuid.UUID][]string, error) {
	rows, err := r.queries.ListReadingsOfKanji(ctx, sqlc.ListReadingsOfKanjiParams{CardIds: toUUIDs(cardIDs), Kanji: kanji})
	if err != nil {
		return nil, err
	}
	readings := make(map[uuid.UUID][]string)
	for _, row := range rows {
		id := uuid.UUID(row.CardID.Bytes)
		readings[id] = append(readings[id], row.Reading)
	}
	return readings, nil
}

func (r *Repository) ListWordFronts(ctx context.Context, deckIDs []uuid.UUID) ([]string, error) {
	return r.queries.ListWordFronts(ctx, toUUIDs(deckIDs))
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

// toLearnerKanji takes the ID of the kanji card, which is null for "I know it".
func toLearnerKanji(cardID pgtype.UUID) domain.LearnerKanji {
	if !cardID.Valid {
		return domain.LearnerKanji{}
	}
	id := uuid.UUID(cardID.Bytes)
	return domain.LearnerKanji{CardID: &id}
}

func toUUIDs(ids []uuid.UUID) []pgtype.UUID {
	result := make([]pgtype.UUID, len(ids))
	for i, id := range ids {
		result[i] = toUUID(id)
	}
	return result
}

func toUUID(id uuid.UUID) pgtype.UUID {
	return pgtype.UUID{Bytes: id, Valid: true}
}
