package ports

import (
	"context"

	"github.com/JosePintos/tora/apps/api/internal/story/domain"
)

// DictionaryAccess explains the kanji of a card.
type DictionaryAccess interface {
	// Explain returns the page of a card without any story: its kanji, what they mean,
	// and which of their readings the front uses.
	Explain(ctx context.Context, card domain.Card) (*domain.Page, error)
}
