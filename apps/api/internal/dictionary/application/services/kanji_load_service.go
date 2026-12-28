package services

import (
	"context"
	"errors"
	"time"

	"github.com/JosePintos/tora/apps/api/internal/dictionary/application/ports"
	"github.com/JosePintos/tora/apps/api/internal/dictionary/domain"
)

// KanjiLoadService replaces the kanji dictionary with a new version. Like
// LoadService, only the owner's private commands use it.
type KanjiLoadService struct {
	store ports.KanjiStore
	clock ports.Clock
}

func NewKanjiLoadService(store ports.KanjiStore, clock ports.Clock) *KanjiLoadService {
	return &KanjiLoadService{store: store, clock: clock}
}

// KanjiLoadResult says what a load did.
type KanjiLoadResult struct {
	SourceDate time.Time
	// Unchanged is true when SkipUnchanged ended the load. Nothing was replaced.
	Unchanged bool
	Kanji     int
	Duration  time.Duration
}

// Load follows the same rules as LoadService.Load. If it returns an error, the old
// kanji are unchanged. The words and the cards never change.
func (s *KanjiLoadService) Load(ctx context.Context, source ports.KanjiSource, options LoadOptions) (*KanjiLoadResult, error) {
	start := s.clock.Now()
	kanji, err := s.store.ReplaceKanji(ctx, source, start, options.accept())
	if errors.Is(err, domain.ErrUnchanged) {
		return &KanjiLoadResult{SourceDate: source.Date(), Unchanged: true}, nil
	}
	if err != nil {
		return nil, err
	}
	return &KanjiLoadResult{
		SourceDate: source.Date(),
		Kanji:      kanji,
		Duration:   s.clock.Now().Sub(start),
	}, nil
}
