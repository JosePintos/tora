package services

import (
	"context"
	"errors"
	"time"

	"github.com/JosePintos/tora/apps/api/internal/dictionary/application/ports"
	"github.com/JosePintos/tora/apps/api/internal/dictionary/domain"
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

// LoadOptions changes the rules for one load, on purpose.
type LoadOptions struct {
	// AllowSmaller accepts a file with fewer than 90% of the entries there are
	// now. A file without any is still refused.
	AllowSmaller bool
	// AllowOlder accepts a file from before the data there is now.
	AllowOlder bool
	// SkipUnchanged ends the load early, as a success, if the file has the same
	// date as the data there is now.
	SkipUnchanged bool
}

// accept applies the rules for a new version, for words and kanji alike.
func (options LoadOptions) accept() ports.Accept {
	return ports.Accept{
		Date: func(before, after time.Time) error {
			if options.SkipUnchanged && after.Equal(before) {
				return domain.ErrUnchanged
			}
			if options.AllowOlder {
				return nil
			}
			return domain.CheckDate(before, after)
		},
		Size: func(before, after int) error {
			err := domain.CheckSize(before, after)
			if options.AllowSmaller && errors.Is(err, domain.ErrTooSmall) {
				return nil
			}
			return err
		},
	}
}

// LoadResult says what a load did.
type LoadResult struct {
	SourceDate time.Time
	// Unchanged is true when SkipUnchanged ended the load. Nothing was replaced.
	Unchanged bool
	ports.Replaced
	Duration time.Duration
}

// Load replaces the whole dictionary with the one in source. If it returns an
// error, the old data is unchanged. Cards never change.
func (s *LoadService) Load(ctx context.Context, source ports.EntrySource, options LoadOptions) (*LoadResult, error) {
	start := s.clock.Now()
	replaced, err := s.store.Replace(ctx, source, start, options.accept())
	if errors.Is(err, domain.ErrUnchanged) {
		return &LoadResult{SourceDate: source.Date(), Unchanged: true}, nil
	}
	if err != nil {
		return nil, err
	}
	return &LoadResult{
		SourceDate: source.Date(),
		Replaced:   replaced,
		Duration:   s.clock.Now().Sub(start),
	}, nil
}
