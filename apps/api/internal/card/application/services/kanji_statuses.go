package services

import (
	"context"

	"github.com/JosePintos/tora/apps/api/internal/card/domain"
	"github.com/google/uuid"
)

// KanjiStatuses returns what the user has for each of the kanji, in one query.
// Every kanji asked for is in the result.
func (s *CardService) KanjiStatuses(ctx context.Context, userID uuid.UUID, kanji []string) (map[string]domain.KanjiStatus, error) {
	statuses := make(map[string]domain.KanjiStatus, len(kanji))
	if len(kanji) == 0 {
		return statuses, nil
	}
	stored, err := s.cardRepository.ListKanjiStatuses(ctx, userID, kanji)
	if err != nil {
		return nil, err
	}
	for _, literal := range kanji {
		statuses[literal] = stored[literal] // KanjiNew when it isn't there
	}
	return statuses, nil
}

// LearnerKanji returns the card that the user has for each of the kanji, or that they
// know it, in one query. Kanji that are new to them are left out.
func (s *CardService) LearnerKanji(ctx context.Context, userID uuid.UUID, kanji []string) (map[string]domain.LearnerKanji, error) {
	if len(kanji) == 0 {
		return map[string]domain.LearnerKanji{}, nil
	}
	return s.cardRepository.ListLearnerKanji(ctx, userID, kanji)
}
