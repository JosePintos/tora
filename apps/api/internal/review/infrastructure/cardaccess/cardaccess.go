// Package cardaccess implements the review context's CardAccess port by asking
// the card context. It is the only place where the review context touches card
// code, and it translates the card context's errors into the review context's
// own (an anti-corruption layer).
package cardaccess

import (
	"context"
	"errors"

	cardservices "github.com/JosePintos/tora/apps/api/internal/card/application/services"
	"github.com/JosePintos/tora/apps/api/internal/card/domain"
	"github.com/JosePintos/tora/apps/api/internal/review/application/ports"
	"github.com/google/uuid"
)

// CardOwnership is the part of the card service this adapter uses.
type CardOwnership interface {
	GetOwned(ctx context.Context, userID, cardID uuid.UUID) (*domain.Card, error)
}

type Adapter struct {
	cards CardOwnership
}

func New(cards CardOwnership) *Adapter {
	return &Adapter{cards: cards}
}

// EnsureCanReview lets a user review the cards in their own decks. When decks
// can be shared, this is where "may review" and "owns" will part ways.
func (a *Adapter) EnsureCanReview(ctx context.Context, userID, cardID uuid.UUID) error {
	_, err := a.cards.GetOwned(ctx, userID, cardID)
	if errors.Is(err, cardservices.ErrCardNotFound) {
		return ports.ErrCardNotFound
	}
	return err
}

var _ ports.CardAccess = (*Adapter)(nil)
