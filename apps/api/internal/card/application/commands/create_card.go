package commands

import "github.com/google/uuid"

type CreateCardCommand struct {
	// UserID is the authenticated user. It must come from the request context,
	// never from client input.
	UserID uuid.UUID
	DeckID uuid.UUID
	Front  string
	Back   string
	// Reading is optional. Nil and an empty text both mean a card without one.
	Reading *string
	// RequestID is optional. Two commands with the same one, for the same deck,
	// create one card.
	RequestID *uuid.UUID
}
