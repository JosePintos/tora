package commands

import "github.com/google/uuid"

type UpdateCardCommand struct {
	// UserID is the authenticated user. It must come from the request context,
	// never from client input.
	UserID uuid.UUID
	CardID uuid.UUID
	Front  string
	Back   string
	// Reading is nil when the client didn't send one, which keeps the stored
	// reading. An empty text removes it.
	Reading *string
	// Sentence is nil when the client didn't send one, which keeps the stored
	// sentence. An empty text removes it.
	Sentence *string
}
