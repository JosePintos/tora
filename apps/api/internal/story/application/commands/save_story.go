package commands

import "github.com/google/uuid"

// SaveWordStoryCommand replaces the story of a word. An empty story removes it.
type SaveWordStoryCommand struct {
	UserID uuid.UUID
	CardID uuid.UUID
	Story  string
}

// SaveKanjiStoryCommand replaces one story of a kanji, for all the user's words. An
// empty story removes it.
type SaveKanjiStoryCommand struct {
	UserID uuid.UUID
	// CardID is the card whose page the user writes on.
	CardID uuid.UUID
	Kanji  string
	// Reading is nil for a story about the meaning.
	Reading *string
	Story   string
}
