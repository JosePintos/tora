package ports

import (
	"context"

	"github.com/JosePintos/tora/apps/api/internal/card/domain"
	"github.com/google/uuid"
)

type CardRepository interface {
	Create(ctx context.Context, card *domain.Card) error
	// GetByID returns the card, or (nil, nil) if it doesn't exist.
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Card, error)
	ListByDeck(ctx context.Context, deckID uuid.UUID) ([]*domain.Card, error)
	// ListByDecks returns the cards of all the given decks in one query,
	// ordered like ListByDeck within each deck.
	ListByDecks(ctx context.Context, deckIDs []uuid.UUID) ([]*domain.Card, error)
	// ListByIDs returns the cards with the given IDs that exist, in no particular
	// order. Missing IDs are left out, not reported as errors.
	ListByIDs(ctx context.Context, ids []uuid.UUID) ([]*domain.Card, error)
}
