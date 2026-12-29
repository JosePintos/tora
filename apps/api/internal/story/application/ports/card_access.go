// Package ports holds what the use cases of stories need from outside.
package ports

import (
	"context"

	"github.com/JosePintos/tora/apps/api/internal/apperror"
	"github.com/JosePintos/tora/apps/api/internal/story/domain"
	"github.com/google/uuid"
)

// ErrCardNotFound is returned when a card doesn't exist or isn't the user's. Both look
// the same, so the card IDs of other users can't be probed.
var ErrCardNotFound = apperror.New(apperror.NotFound, "card not found")

// CardAccess reads the cards that stories are written for.
type CardAccess interface {
	// Card returns one of the user's cards, or ErrCardNotFound.
	Card(ctx context.Context, userID, cardID uuid.UUID) (domain.Card, error)
	// LearnerKanji returns the kanji that the user has a card for or knows. The others
	// are left out.
	LearnerKanji(ctx context.Context, userID uuid.UUID, kanji []string) (map[string]domain.OwnedKanji, error)
}
