package services

import (
	"context"

	"github.com/JosePintos/tora/apps/api/internal/card/domain"
	"github.com/google/uuid"
)

// MaxWordsWithKanji is the most words that WordsWithKanji returns.
const MaxWordsWithKanji = 200

// WordWithKanji is a card that has a kanji in its front, and how the kanji sounds there.
type WordWithKanji struct {
	Card *domain.Card
	// Sounds are the stored ones, in the order of the front. A card that was typed by
	// hand has none.
	Sounds []string
}

// WordsWithKanji returns the user's newest words that have the kanji in their front, and
// whether they have more than MaxWordsWithKanji. Kanji cards aren't words. It takes one
// list of decks and two queries, whatever the number of words.
func (s *CardService) WordsWithKanji(ctx context.Context, userID uuid.UUID, kanji string) (words []WordWithKanji, hasMore bool, err error) {
	// Only the user's own decks reach the query, so another user's cards can't be in
	// its result.
	deckIDs, err := s.deckAccess.OwnedDeckIDs(ctx, userID)
	if err != nil || len(deckIDs) == 0 {
		return nil, false, err
	}
	// One more than we return tells whether there are more.
	cards, err := s.cardRepository.ListWithKanji(ctx, deckIDs, kanji, MaxWordsWithKanji+1)
	if err != nil || len(cards) == 0 {
		return nil, false, err
	}
	hasMore = len(cards) > MaxWordsWithKanji
	cards = cards[:min(len(cards), MaxWordsWithKanji)]

	cardIDs := make([]uuid.UUID, len(cards))
	for i, card := range cards {
		cardIDs[i] = card.ID
	}
	sounds, err := s.cardRepository.ListReadingsOfKanji(ctx, cardIDs, kanji)
	if err != nil {
		return nil, false, err
	}
	words = make([]WordWithKanji, len(cards))
	for i, card := range cards {
		words[i] = WordWithKanji{Card: card, Sounds: sounds[card.ID]}
	}
	return words, hasMore, nil
}

// KanjiInUse returns how many of the user's words have each kanji, in the order the kanji
// first appeared, and every kanji that the user has a card for or knows.
func (s *CardService) KanjiInUse(ctx context.Context, userID uuid.UUID) ([]domain.KanjiCount, map[string]domain.LearnerKanji, error) {
	deckIDs, err := s.deckAccess.OwnedDeckIDs(ctx, userID)
	if err != nil {
		return nil, nil, err
	}
	var fronts []string
	if len(deckIDs) > 0 {
		fronts, err = s.cardRepository.ListWordFronts(ctx, deckIDs)
		if err != nil {
			return nil, nil, err
		}
	}
	// Also without a deck: "I know it" outlives the word that it was said about.
	learner, err := s.cardRepository.ListAllLearnerKanji(ctx, userID)
	if err != nil {
		return nil, nil, err
	}
	return domain.CountKanji(fronts), learner, nil
}
