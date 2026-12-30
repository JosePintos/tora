// Package services holds the use cases of stories.
package services

import (
	"context"

	"github.com/JosePintos/tora/apps/api/internal/story/application/commands"
	"github.com/JosePintos/tora/apps/api/internal/story/application/ports"
	"github.com/JosePintos/tora/apps/api/internal/story/domain"
	"github.com/google/uuid"
)

type StoryService struct {
	repository       ports.StoryRepository
	cardAccess       ports.CardAccess
	dictionaryAccess ports.DictionaryAccess
	reviewAccess     ports.ReviewAccess
	clock            ports.Clock
}

func NewStoryService(
	repository ports.StoryRepository,
	cardAccess ports.CardAccess,
	dictionaryAccess ports.DictionaryAccess,
	reviewAccess ports.ReviewAccess,
	clock ports.Clock,
) *StoryService {
	return &StoryService{
		repository:       repository,
		cardAccess:       cardAccess,
		dictionaryAccess: dictionaryAccess,
		reviewAccess:     reviewAccess,
		clock:            clock,
	}
}

// Page returns the stories that the user can write on the page of a card, with the ones
// that they have, and which of its kanji they have learned. It returns
// ports.ErrCardNotFound if the card is missing or not theirs.
func (s *StoryService) Page(ctx context.Context, userID, cardID uuid.UUID) (*domain.Page, error) {
	card, err := s.cardAccess.Card(ctx, userID, cardID)
	if err != nil {
		return nil, err
	}
	page, err := s.kanjiPage(ctx, userID, card)
	if err != nil {
		return nil, err
	}
	if err := s.addLearned(ctx, userID, page); err != nil {
		return nil, err
	}
	if card.IsKanjiCard {
		return page, nil
	}
	page.WordStory, err = s.repository.WordStory(ctx, cardID)
	if err != nil {
		return nil, err
	}
	return page, nil
}

// addLearned isn't part of kanjiPage, because saving a story doesn't need it.
func (s *StoryService) addLearned(ctx context.Context, userID uuid.UUID, page *domain.Page) error {
	if len(page.Kanji) == 0 {
		return nil
	}
	owned, err := s.cardAccess.LearnerKanji(ctx, userID, page.Literals())
	if err != nil {
		return err
	}
	inReview, err := s.inReview(ctx, userID, owned)
	if err != nil {
		return err
	}
	page.AddLearned(owned, inReview)
	return nil
}

// inReview returns which of the kanji cards are in the Review state. It asks nothing
// when there is no card.
func (s *StoryService) inReview(ctx context.Context, userID uuid.UUID, owned map[string]domain.OwnedKanji) (map[uuid.UUID]bool, error) {
	var cardIDs []uuid.UUID
	for _, kanji := range owned {
		if kanji.CardID != nil {
			cardIDs = append(cardIDs, *kanji.CardID)
		}
	}
	if len(cardIDs) == 0 {
		return nil, nil
	}
	return s.reviewAccess.InReview(ctx, userID, cardIDs)
}

// kanjiPage returns the page without the story of the word.
func (s *StoryService) kanjiPage(ctx context.Context, userID uuid.UUID, card domain.Card) (*domain.Page, error) {
	page, err := s.dictionaryAccess.Explain(ctx, card)
	if err != nil {
		return nil, err
	}
	if len(page.Kanji) == 0 {
		return page, nil
	}
	stories, err := s.repository.KanjiStories(ctx, userID, page.Literals())
	if err != nil {
		return nil, err
	}
	page.AddStories(card, stories)
	return page, nil
}

// SaveWordStory replaces the story of a word, or removes it if the new one is empty. It
// returns the story as it is stored now.
func (s *StoryService) SaveWordStory(ctx context.Context, cmd commands.SaveWordStoryCommand) (string, error) {
	story, err := domain.CleanStory(cmd.Story)
	if err != nil {
		return "", err
	}
	card, err := s.cardAccess.Card(ctx, cmd.UserID, cmd.CardID)
	if err != nil {
		return "", err
	}
	if card.IsKanjiCard {
		return "", domain.ErrWordStoryOnKanjiCard
	}

	if story == "" {
		return "", s.repository.RemoveWordStory(ctx, cmd.CardID)
	}
	if err := s.repository.SaveWordStory(ctx, cmd.CardID, story, s.clock.Now()); err != nil {
		return "", err
	}
	return story, nil
}

// SaveKanjiStory replaces a story of a kanji for all the user's words, or removes it if
// the new one is empty. It returns the story as it is stored now.
//
// It stores a story only where the page of the card has a place for it, so every stored
// reading is one that the dictionary context chose. Removing has no such rule: a repeat
// must work after the place is gone.
func (s *StoryService) SaveKanjiStory(ctx context.Context, cmd commands.SaveKanjiStoryCommand) (string, error) {
	story, err := domain.CleanStory(cmd.Story)
	if err != nil {
		return "", err
	}
	card, err := s.cardAccess.Card(ctx, cmd.UserID, cmd.CardID)
	if err != nil {
		return "", err
	}
	if !card.HasKanji(cmd.Kanji) {
		return "", domain.ErrKanjiNotInFront
	}
	subject, err := domain.NewSubject(cmd.Kanji, cmd.Reading)
	if err != nil {
		return "", err
	}

	if story == "" {
		return "", s.repository.RemoveKanjiStory(ctx, cmd.UserID, subject)
	}
	page, err := s.kanjiPage(ctx, cmd.UserID, card)
	if err != nil {
		return "", err
	}
	if !page.Has(subject) {
		return "", domain.ErrNotOnPage
	}
	if err := s.repository.SaveKanjiStory(ctx, cmd.UserID, subject, story, s.clock.Now()); err != nil {
		return "", err
	}
	return story, nil
}
