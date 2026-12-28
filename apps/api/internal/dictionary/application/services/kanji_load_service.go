package services

import (
	"context"
	"errors"
	"io"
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
// kanji are unchanged. The words and the cards never change. No option lets in a file
// whose kanji have no readings.
func (s *KanjiLoadService) Load(ctx context.Context, source ports.KanjiSource, options LoadOptions) (*KanjiLoadResult, error) {
	start := s.clock.Now()
	kanji, err := s.store.ReplaceKanji(ctx, &checkedKanji{KanjiSource: source}, start, options.accept())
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

// checkedKanji counts the kanji that have a reading while the store reads them. If
// there are too few, the file ends with an error and not with io.EOF, so the store
// keeps the old kanji.
type checkedKanji struct {
	ports.KanjiSource
	kanji, withReading int
}

func (s *checkedKanji) Next() (*domain.Kanji, error) {
	kanji, err := s.KanjiSource.Next()
	if errors.Is(err, io.EOF) {
		if err := domain.CheckReadings(s.kanji, s.withReading); err != nil {
			return nil, err
		}
	}
	if err != nil {
		return nil, err
	}
	s.kanji++
	if len(kanji.On)+len(kanji.Kun) > 0 {
		s.withReading++
	}
	return kanji, nil
}
