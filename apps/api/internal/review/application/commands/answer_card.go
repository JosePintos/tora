package commands

import (
	"github.com/JosePintos/tora/apps/api/internal/review/domain"
	"github.com/google/uuid"
)

// AnswerCardCommand records how well a user recalled a card.
type AnswerCardCommand struct {
	// UserID comes from the authenticated request, never from client input.
	UserID uuid.UUID
	CardID uuid.UUID
	Rating domain.Rating
}
