// Package cardaccess implements the story context's CardAccess port by asking the card
// context. It is the only place where the story context touches card code, and it
// translates the card context's errors into the story context's own.
package cardaccess

import (
	"context"
	"errors"

	cardservices "github.com/JosePintos/tora/apps/api/internal/card/application/services"
	carddomain "github.com/JosePintos/tora/apps/api/internal/card/domain"
	"github.com/JosePintos/tora/apps/api/internal/story/application/ports"
	"github.com/JosePintos/tora/apps/api/internal/story/domain"
	"github.com/google/uuid"
)

// Cards is the part of the card service this adapter uses.
type Cards interface {
	GetOwnedWithKanji(ctx context.Context, userID, cardID uuid.UUID) (*carddomain.Card, []carddomain.KanjiReading, error)
	LearnerKanji(ctx context.Context, userID uuid.UUID, kanji []string) (map[string]carddomain.LearnerKanji, error)
	WordsWithKanji(ctx context.Context, userID uuid.UUID, kanji string) (words []cardservices.WordWithKanji, hasMore bool, err error)
	KanjiInUse(ctx context.Context, userID uuid.UUID) ([]carddomain.KanjiCount, map[string]carddomain.LearnerKanji, error)
}

type Adapter struct {
	cards Cards
}

func New(cards Cards) *Adapter {
	return &Adapter{cards: cards}
}

func (a *Adapter) Card(ctx context.Context, userID, cardID uuid.UUID) (domain.Card, error) {
	card, readings, err := a.cards.GetOwnedWithKanji(ctx, userID, cardID)
	if errors.Is(err, cardservices.ErrCardNotFound) {
		return domain.Card{}, ports.ErrCardNotFound
	}
	if err != nil {
		return domain.Card{}, err
	}
	sounds := make([]domain.Sound, len(readings))
	for i, reading := range readings {
		sounds[i] = domain.Sound{Kanji: reading.Kanji, Text: reading.Reading}
	}
	return domain.Card{
		ID:          card.ID,
		Front:       card.Front,
		Reading:     card.Reading,
		IsKanjiCard: card.IsKanjiCard(),
		Sounds:      sounds,
	}, nil
}

func (a *Adapter) LearnerKanji(ctx context.Context, userID uuid.UUID, kanji []string) (map[string]domain.OwnedKanji, error) {
	learner, err := a.cards.LearnerKanji(ctx, userID, kanji)
	if err != nil {
		return nil, err
	}
	return toOwned(learner), nil
}

func (a *Adapter) WordsWithKanji(ctx context.Context, userID uuid.UUID, kanji string) (domain.WordsWithKanji, error) {
	found, hasMore, err := a.cards.WordsWithKanji(ctx, userID, kanji)
	if err != nil {
		return domain.WordsWithKanji{}, err
	}
	words := make([]domain.Word, len(found))
	for i, word := range found {
		words[i] = domain.Word{
			CardID:       word.Card.ID,
			Front:        word.Card.Front,
			Reading:      word.Card.Reading,
			Back:         word.Card.Back,
			StoredSounds: word.Sounds,
		}
	}
	return domain.WordsWithKanji{Words: words, HasMore: hasMore}, nil
}

func (a *Adapter) KanjiInUse(ctx context.Context, userID uuid.UUID) (domain.KanjiInUse, error) {
	counts, learner, err := a.cards.KanjiInUse(ctx, userID)
	if err != nil {
		return domain.KanjiInUse{}, err
	}
	inUse := domain.KanjiInUse{Counts: make([]domain.KanjiCount, len(counts)), Owned: toOwned(learner)}
	for i, count := range counts {
		inUse.Counts[i] = domain.KanjiCount{Kanji: count.Kanji, Words: count.Words}
	}
	return inUse, nil
}

func toOwned(learner map[string]carddomain.LearnerKanji) map[string]domain.OwnedKanji {
	owned := make(map[string]domain.OwnedKanji, len(learner))
	for literal, own := range learner {
		owned[literal] = domain.OwnedKanji{CardID: own.CardID}
	}
	return owned
}

var _ ports.CardAccess = (*Adapter)(nil)
