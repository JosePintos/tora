package ports

import (
	"context"
	"time"

	"github.com/JosePintos/tora/apps/api/internal/story/domain"
	"github.com/google/uuid"
)

// StoryRepository stores stories. It checks no access: the service does that first.
type StoryRepository interface {
	// WordStory returns the story of a card, or an empty text when it has none.
	WordStory(ctx context.Context, cardID uuid.UUID) (string, error)
	// SaveWordStory replaces the story of a card. It returns ErrCardNotFound if the
	// card doesn't exist any more.
	SaveWordStory(ctx context.Context, cardID uuid.UUID, story string, now time.Time) error
	// RemoveWordStory also succeeds when there is none.
	RemoveWordStory(ctx context.Context, cardID uuid.UUID) error
	// KanjiStories returns all the user's stories for these kanji.
	KanjiStories(ctx context.Context, userID uuid.UUID, kanji []string) (map[domain.Subject]string, error)
	SaveKanjiStory(ctx context.Context, userID uuid.UUID, subject domain.Subject, story string, now time.Time) error
	// RemoveKanjiStory also succeeds when there is none.
	RemoveKanjiStory(ctx context.Context, userID uuid.UUID, subject domain.Subject) error
}
