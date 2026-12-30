package ports

import (
	"context"
	"time"

	"github.com/JosePintos/tora/apps/api/internal/story/domain"
)

// DictionaryAccess explains the kanji of a card.
type DictionaryAccess interface {
	// Explain returns the page of a card without any story: its kanji, what they mean,
	// and which of their readings the front uses.
	Explain(ctx context.Context, card domain.Card) (*domain.Page, error)
	// ExplainKanji returns what the dictionary knows about one kanji, and the readings
	// that it has in each of the words. They are the same ones that Explain finds.
	ExplainKanji(ctx context.Context, kanji string, words []domain.Word) (domain.KanjiFacts, error)
	// KanjiMeanings returns the date of the kanji data, or nil when none is loaded, and
	// the first meaning of each kanji. Those without one are left out.
	KanjiMeanings(ctx context.Context, kanji []string) (sourceDate *time.Time, meanings map[string]string, err error)
}
