package services

import (
	"context"

	"github.com/google/uuid"
)

// DictionaryWord is what tells whether a card is for a word: the number of its
// dictionary entry, and the fronts that such a card usually has.
type DictionaryWord struct {
	EntryID int32
	Fronts  []string
}

// FindSavedWords returns the user's decks that already have a card for each
// word, keyed by entry number, each deck once and in the order of the deck list.
// A card is for a word if it is linked to the entry, or has one of its fronts.
// Words without a card are left out. It takes one list of decks and one query,
// whatever the number of words.
func (s *CardService) FindSavedWords(ctx context.Context, userID uuid.UUID, words []DictionaryWord) (map[int32][]uuid.UUID, error) {
	saved := make(map[int32][]uuid.UUID)
	if len(words) == 0 {
		return saved, nil
	}

	// Only the user's own decks reach the query, so another user's cards can't
	// be in its result.
	deckIDs, err := s.deckAccess.OwnedDeckIDs(ctx, userID)
	if err != nil || len(deckIDs) == 0 {
		return saved, err
	}

	entryIDs := make([]int32, len(words))
	var fronts []string
	// Two words can share a writing.
	entriesByFront := make(map[string][]int32)
	for i, word := range words {
		entryIDs[i] = word.EntryID
		for _, front := range word.Fronts {
			if _, known := entriesByFront[front]; !known {
				fronts = append(fronts, front)
			}
			entriesByFront[front] = append(entriesByFront[front], word.EntryID)
		}
	}

	cards, err := s.cardRepository.ListForWords(ctx, deckIDs, entryIDs, fronts)
	if err != nil {
		return nil, err
	}

	type place struct {
		entryID int32
		deckID  uuid.UUID
	}
	found := make(map[place]bool)
	for _, card := range cards {
		// Also an entry that you didn't ask for, when only the front matched. The
		// loop below never looks at it.
		if card.DictionaryEntryID != nil {
			found[place{*card.DictionaryEntryID, card.DeckID}] = true
		}
		for _, entryID := range entriesByFront[card.Front] {
			found[place{entryID, card.DeckID}] = true
		}
	}
	for _, entryID := range entryIDs {
		for _, deckID := range deckIDs {
			if found[place{entryID, deckID}] {
				saved[entryID] = append(saved[entryID], deckID)
			}
		}
	}
	return saved, nil
}
