package services

import (
	"context"
	"time"

	"github.com/JosePintos/tora/apps/api/internal/dictionary/application/ports"
)

// LoadService replaces the dictionary with a new version. It isn't part of the
// API: only the owner's private commands use it.
type LoadService struct {
	store ports.DictionaryStore
	clock ports.Clock
}

func NewLoadService(store ports.DictionaryStore, clock ports.Clock) *LoadService {
	return &LoadService{store: store, clock: clock}
}

// LoadResult says what a load did.
type LoadResult struct {
	SourceDate time.Time
	ports.Replaced
	Duration time.Duration
}

// Load replaces the whole dictionary with the one in source. If it returns an
// error, the old data is unchanged. Cards never change.
func (s *LoadService) Load(ctx context.Context, source ports.EntrySource) (*LoadResult, error) {
	start := s.clock.Now()
	replaced, err := s.store.Replace(ctx, source, start)
	if err != nil {
		return nil, err
	}
	return &LoadResult{
		SourceDate: source.Date(),
		Replaced:   replaced,
		Duration:   s.clock.Now().Sub(start),
	}, nil
}
