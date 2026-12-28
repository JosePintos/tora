package postgres

import (
	"context"
	"errors"

	"github.com/JosePintos/tora/apps/api/internal/card/application/ports"
	"github.com/JosePintos/tora/apps/api/internal/card/domain"
	"github.com/JosePintos/tora/apps/api/internal/platform/database/sqlc"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

type Repository struct {
	queries *sqlc.Queries
}

func New(queries *sqlc.Queries) *Repository {
	return &Repository{
		queries: queries,
	}
}

func (r *Repository) Create(ctx context.Context, card *domain.Card, requestID *uuid.UUID) (*domain.Card, error) {
	stored, err := r.queries.CreateCard(ctx, toDB(card, requestID))
	if err != nil {
		return nil, err
	}
	return toDomain(stored), nil
}

func (r *Repository) Update(ctx context.Context, card *domain.Card, keepReading bool) (*domain.Card, error) {
	stored, err := r.queries.UpdateCard(ctx, sqlc.UpdateCardParams{
		ID:    pgtype.UUID{Bytes: card.ID, Valid: true},
		Front: card.Front,
		Back:  card.Back,
		// NULL makes the statement keep the column's own value.
		Reading: pgtype.Text{String: card.Reading, Valid: !keepReading},
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return toDomain(stored), nil
}

// Delete relies on ON DELETE CASCADE to remove the card's schedules and reviews
// in the same statement, so this package never touches the review context's
// tables.
func (r *Repository) Delete(ctx context.Context, id uuid.UUID) (bool, error) {
	deleted, err := r.queries.DeleteCard(ctx, pgtype.UUID{Bytes: id, Valid: true})
	return deleted > 0, err
}

func (r *Repository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Card, error) {
	card, err := r.queries.GetCardByID(ctx, pgtype.UUID{Bytes: id, Valid: true})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return toDomain(card), nil
}

func (r *Repository) ListByDeck(ctx context.Context, deckID uuid.UUID) ([]*domain.Card, error) {
	cards, err := r.queries.ListCardsByDeck(ctx, pgtype.UUID{Bytes: deckID, Valid: true})
	if err != nil {
		return nil, err
	}

	result := make([]*domain.Card, 0, len(cards))
	for _, card := range cards {
		result = append(result, toDomain(card))
	}

	return result, nil
}

func (r *Repository) ListByDecks(ctx context.Context, deckIDs []uuid.UUID) ([]*domain.Card, error) {
	pgIDs := make([]pgtype.UUID, len(deckIDs))
	for i, id := range deckIDs {
		pgIDs[i] = pgtype.UUID{Bytes: id, Valid: true}
	}

	cards, err := r.queries.ListCardsByDecks(ctx, pgIDs)
	if err != nil {
		return nil, err
	}

	result := make([]*domain.Card, 0, len(cards))
	for _, card := range cards {
		result = append(result, toDomain(card))
	}

	return result, nil
}

func (r *Repository) CountByDecks(ctx context.Context, deckIDs []uuid.UUID) (map[uuid.UUID]int, error) {
	pgIDs := make([]pgtype.UUID, len(deckIDs))
	for i, id := range deckIDs {
		pgIDs[i] = pgtype.UUID{Bytes: id, Valid: true}
	}

	rows, err := r.queries.CountCardsByDecks(ctx, pgIDs)
	if err != nil {
		return nil, err
	}

	result := make(map[uuid.UUID]int, len(rows))
	for _, row := range rows {
		result[row.DeckID.Bytes] = int(row.CardCount)
	}

	return result, nil
}

func (r *Repository) CountByEntry(ctx context.Context) (map[int32]int, error) {
	rows, err := r.queries.CountCardsByEntry(ctx)
	if err != nil {
		return nil, err
	}

	result := make(map[int32]int, len(rows))
	for _, row := range rows {
		result[row.EntryID] = int(row.CardCount)
	}
	return result, nil
}

func (r *Repository) ListForWords(ctx context.Context, deckIDs []uuid.UUID, entryIDs []int32, fronts []string) ([]*domain.Card, error) {
	pgIDs := make([]pgtype.UUID, len(deckIDs))
	for i, id := range deckIDs {
		pgIDs[i] = pgtype.UUID{Bytes: id, Valid: true}
	}

	cards, err := r.queries.ListCardsForWords(ctx, sqlc.ListCardsForWordsParams{
		DeckIds:  pgIDs,
		EntryIds: entryIDs,
		Fronts:   fronts,
	})
	if err != nil {
		return nil, err
	}

	result := make([]*domain.Card, 0, len(cards))
	for _, card := range cards {
		result = append(result, toDomain(card))
	}
	return result, nil
}

var _ ports.CardRepository = (*Repository)(nil)

func (r *Repository) ListByIDs(ctx context.Context, ids []uuid.UUID) ([]*domain.Card, error) {
	pgIDs := make([]pgtype.UUID, len(ids))
	for i, id := range ids {
		pgIDs[i] = pgtype.UUID{Bytes: id, Valid: true}
	}

	cards, err := r.queries.ListCardsByIDs(ctx, pgIDs)
	if err != nil {
		return nil, err
	}

	result := make([]*domain.Card, 0, len(cards))
	for _, card := range cards {
		result = append(result, toDomain(card))
	}
	return result, nil
}
