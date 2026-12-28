package services

import (
	"context"
	"time"

	"github.com/JosePintos/tora/apps/api/internal/dictionary/application/ports"
	"github.com/JosePintos/tora/apps/api/internal/dictionary/domain"
)

// AgeService tells how old the dictionary is. Like LoadService, only the owner's
// private commands use it.
type AgeService struct {
	dictionary ports.DictionaryDate
	clock      ports.Clock
}

func NewAgeService(dictionary ports.DictionaryDate, clock ports.Clock) *AgeService {
	return &AgeService{dictionary: dictionary, clock: clock}
}

// Age is the age of the dictionary that is loaded now.
type Age struct {
	SourceDate time.Time
	// Days counts whole days in UTC. It can be -1, because the file is made in a
	// time zone where the next day starts sooner.
	Days int
}

// Age returns ErrNoDictionary when there is none.
func (s *AgeService) Age(ctx context.Context) (*Age, error) {
	date, err := s.dictionary.SourceDate(ctx)
	if err != nil {
		return nil, err
	}
	if date == nil {
		return nil, ErrNoDictionary
	}
	return &Age{SourceDate: *date, Days: domain.AgeInDays(*date, s.clock.Now())}, nil
}
