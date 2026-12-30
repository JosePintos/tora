package commands

import (
	"github.com/JosePintos/tora/apps/api/internal/card/domain"
	"github.com/google/uuid"
)

type CreateCardCommand struct {
	// UserID is the authenticated user. It must come from the request context,
	// never from client input.
	UserID uuid.UUID
	DeckID uuid.UUID
	Front  string
	Back   string
	// Reading is optional. Nil and an empty text both mean a card without one.
	Reading *string
	// Sentence is optional. Nil and an empty text both mean a card without one.
	Sentence *string
	// DictionaryEntryID is optional: the dictionary entry the card is made from.
	DictionaryEntryID *int32
	// RequestID is optional. Two commands with the same one, for the same deck,
	// create one card.
	RequestID *uuid.UUID
	// Kanji is optional: what the user says about the kanji of the front. It needs a
	// DictionaryEntryID.
	Kanji []domain.KanjiInput
}
