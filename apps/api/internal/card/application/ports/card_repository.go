package ports

import (
	"context"

	"github.com/JosePintos/tora/apps/api/internal/card/domain"
	"github.com/google/uuid"
)

// Keep says which texts Update leaves as they are stored at that moment.
type Keep struct{ Reading, Sentence bool }

type CardRepository interface {
	// Create stores the card and returns it as stored. If a card in the same deck
	// was already created with this requestID, it stores nothing and returns that
	// card, as it is now. A nil requestID always creates a card.
	//
	// What the card's kanji bring is stored with it, or nothing is. A kanji that
	// the user already has a card for gets no second one, also when two calls run
	// at the same moment.
	Create(ctx context.Context, card *domain.Card, requestID *uuid.UUID, kanji domain.WordKanji) (*domain.Card, error)
	// Update stores the card's front, back, reading and sentence, and returns the
	// card as stored, or (nil, nil) if it doesn't exist. A new front also removes the
	// readings of its kanji, because they describe the old one. It ignores the texts
	// of card that keep names: the stored ones can be newer.
	Update(ctx context.Context, card *domain.Card, keep Keep) (*domain.Card, error)
	// Delete removes the card for good, along with everything stored about it:
	// every user's schedule and reviews. It returns false if the card doesn't
	// exist.
	Delete(ctx context.Context, id uuid.UUID) (bool, error)
	// GetByID returns the card, or (nil, nil) if it doesn't exist.
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Card, error)
	ListByDeck(ctx context.Context, deckID uuid.UUID) ([]*domain.Card, error)
	// ListByDecks returns the cards of all the given decks in one query,
	// ordered like ListByDeck within each deck.
	ListByDecks(ctx context.Context, deckIDs []uuid.UUID) ([]*domain.Card, error)
	// CountByDecks returns how many cards each of the given decks has, in one
	// query. Decks without cards are left out.
	CountByDecks(ctx context.Context, deckIDs []uuid.UUID) (map[uuid.UUID]int, error)
	// CountByEntry returns how many cards point to each dictionary entry, over all
	// users. Cards without an entry don't count.
	CountByEntry(ctx context.Context) (map[int32]int, error)
	// ListForWords returns the cards in the given decks that are linked to one of
	// the dictionary entries, or have exactly one of the fronts, in no particular
	// order. Kanji cards are left out: 水 the kanji isn't 水 the word.
	ListForWords(ctx context.Context, deckIDs []uuid.UUID, entryIDs []int32, fronts []string) ([]*domain.Card, error)
	// ListByIDs returns the cards with the given IDs that exist, in no particular
	// order. Missing IDs are left out, not reported as errors.
	ListByIDs(ctx context.Context, ids []uuid.UUID) ([]*domain.Card, error)
	// ListKanjiStatuses returns what the user has for each of the kanji. New ones
	// are left out.
	ListKanjiStatuses(ctx context.Context, userID uuid.UUID, kanji []string) (map[string]domain.KanjiStatus, error)
	// ListLearnerKanji returns the same with the ID of each kanji card. New kanji are
	// left out.
	ListLearnerKanji(ctx context.Context, userID uuid.UUID, kanji []string) (map[string]domain.LearnerKanji, error)
	// ListAllLearnerKanji returns the same for every kanji that isn't new to the user.
	ListAllLearnerKanji(ctx context.Context, userID uuid.UUID) (map[string]domain.LearnerKanji, error)
	// ListWithKanji returns up to limit words in the given decks that have the kanji in
	// their front, newest first. Kanji cards are left out.
	ListWithKanji(ctx context.Context, deckIDs []uuid.UUID, kanji string, limit int) ([]*domain.Card, error)
	// ListReadingsOfKanji returns how one kanji sounds in each of the cards, in the
	// order of the front. Cards without a stored reading for it are left out.
	ListReadingsOfKanji(ctx context.Context, cardIDs []uuid.UUID, kanji string) (map[uuid.UUID][]string, error)
	// ListWordFronts returns the fronts of all words in the given decks, oldest first.
	// Kanji cards are left out.
	ListWordFronts(ctx context.Context, deckIDs []uuid.UUID) ([]string, error)
	// ListKanjiReadings returns how the kanji of a card sound in it, in the order of
	// the front. A card that was typed by hand has none.
	ListKanjiReadings(ctx context.Context, cardID uuid.UUID) ([]domain.KanjiReading, error)
}
