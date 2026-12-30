package services

import (
	"context"

	"github.com/JosePintos/tora/apps/api/internal/story/domain"
	"github.com/google/uuid"
)

// ReadKanji returns the page of one kanji, with the user's own words, stories and progress.
// It returns domain.ErrNotOneKanji for any other text, before it reads anything.
//
// It reads in several steps and not in one transaction. A card that is deleted in between
// can still be on the page.
func (s *StoryService) ReadKanji(ctx context.Context, userID uuid.UUID, kanji string) (*domain.KanjiPage, error) {
	if err := domain.CheckOneKanji(kanji); err != nil {
		return nil, err
	}
	words, err := s.cardAccess.WordsWithKanji(ctx, userID, kanji)
	if err != nil {
		return nil, err
	}
	facts, err := s.dictionaryAccess.ExplainKanji(ctx, kanji, words.Words)
	if err != nil {
		return nil, err
	}
	stories, err := s.repository.KanjiStories(ctx, userID, []string{kanji})
	if err != nil {
		return nil, err
	}
	owned, err := s.cardAccess.LearnerKanji(ctx, userID, []string{kanji})
	if err != nil {
		return nil, err
	}
	inReview, err := s.inReview(ctx, userID, owned)
	if err != nil {
		return nil, err
	}
	return domain.NewKanjiPage(kanji, words, facts, stories, owned, inReview), nil
}

// ListKanji returns every kanji in the user's words, and those that they have a card for or
// know.
func (s *StoryService) ListKanji(ctx context.Context, userID uuid.UUID) (*domain.KanjiList, error) {
	inUse, err := s.cardAccess.KanjiInUse(ctx, userID)
	if err != nil {
		return nil, err
	}
	inReview, err := s.inReview(ctx, userID, inUse.Owned)
	if err != nil {
		return nil, err
	}
	list := domain.NewKanjiList(inUse, inReview)
	sourceDate, meanings, err := s.dictionaryAccess.KanjiMeanings(ctx, list.Literals())
	if err != nil {
		return nil, err
	}
	list.AddMeanings(sourceDate, meanings)
	return list, nil
}
