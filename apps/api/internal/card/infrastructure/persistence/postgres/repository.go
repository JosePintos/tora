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
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	db      *pgxpool.Pool
	queries *sqlc.Queries
}

// New takes the pool and not only the queries, because saving a word with its
// kanji needs a transaction.
func New(db *pgxpool.Pool) *Repository {
	return &Repository{db: db, queries: sqlc.New(db)}
}

func (r *Repository) Create(ctx context.Context, card *domain.Card, requestID *uuid.UUID, kanji domain.WordKanji) (*domain.Card, error) {
	var created *domain.Card
	err := pgx.BeginFunc(ctx, r.db, func(tx pgx.Tx) error {
		queries := r.queries.WithTx(tx)

		stored, err := queries.CreateCard(ctx, toDB(card, requestID))
		if err != nil {
			return err
		}
		created = toDomain(stored)
		if created.ID != card.ID {
			// A repeat: the first request already stored the kanji too.
			return nil
		}
		return createKanji(ctx, queries, card.ID, kanji)
	})
	if err != nil {
		return nil, err
	}
	return created, nil
}

func (r *Repository) Update(ctx context.Context, card *domain.Card, keep ports.Keep) (*domain.Card, error) {
	id := toUUID(card.ID)
	var updated *domain.Card
	err := pgx.BeginFunc(ctx, r.db, func(tx pgx.Tx) error {
		queries := r.queries.WithTx(tx)

		front, err := queries.LockCardFront(ctx, id)
		if err != nil {
			return err
		}
		stored, err := queries.UpdateCard(ctx, sqlc.UpdateCardParams{
			ID:    id,
			Front: card.Front,
			Back:  card.Back,
			// NULL makes the statement keep the column's own value.
			Reading:  pgtype.Text{String: card.Reading, Valid: !keep.Reading},
			Sentence: pgtype.Text{String: card.Sentence, Valid: !keep.Sentence},
		})
		if err != nil {
			return err
		}
		updated = toDomain(stored)
		if front == card.Front {
			return nil
		}
		return queries.DeleteCardKanji(ctx, id)
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return updated, nil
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
