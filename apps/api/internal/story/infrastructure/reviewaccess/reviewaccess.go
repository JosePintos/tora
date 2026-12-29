// Package reviewaccess implements the story context's ReviewAccess port by asking the
// review context. It is the only place where the story context touches review code.
package reviewaccess

import (
	"context"

	reviewdomain "github.com/JosePintos/tora/apps/api/internal/review/domain"
	"github.com/JosePintos/tora/apps/api/internal/story/application/ports"
	"github.com/google/uuid"
)

// Reviews is the part of the review service this adapter uses.
type Reviews interface {
	CardStates(ctx context.Context, userID uuid.UUID, cardIDs []uuid.UUID) (map[uuid.UUID]reviewdomain.State, error)
}

type Adapter struct {
	reviews Reviews
}

func New(reviews Reviews) *Adapter {
	return &Adapter{reviews: reviews}
}

func (a *Adapter) InReview(ctx context.Context, userID uuid.UUID, cardIDs []uuid.UUID) (map[uuid.UUID]bool, error) {
	states, err := a.reviews.CardStates(ctx, userID, cardIDs)
	if err != nil {
		return nil, err
	}
	inReview := make(map[uuid.UUID]bool, len(states))
	for id, state := range states {
		if state == reviewdomain.StateReview {
			inReview[id] = true
		}
	}
	return inReview, nil
}

var _ ports.ReviewAccess = (*Adapter)(nil)
