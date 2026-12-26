package ports

import (
	"context"

	"github.com/JosePintos/tora/apps/api/internal/deck/domain"
	"github.com/google/uuid"
)

type DeckRepository interface {
	Create(ctx context.Context, deck *domain.Deck) error
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Deck, error)
	// ListByIDs returns the decks that exist among ids, in no particular order.
	// Missing IDs are simply absent from the result.
	ListByIDs(ctx context.Context, ids []uuid.UUID) ([]*domain.Deck, error)
	ListByOwner(ctx context.Context, ownerID uuid.UUID) ([]*domain.Deck, error)
	// Update stores the deck's name. It returns false if the deck doesn't exist.
	Update(ctx context.Context, deck *domain.Deck) (bool, error)
	Delete(ctx context.Context, id uuid.UUID) error
}
