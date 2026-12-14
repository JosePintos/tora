package domain

import (
	"strings"
	"time"
	"unicode/utf8"

	"github.com/JosePintos/tora/apps/api/internal/apperror"
	"github.com/google/uuid"
)

var (
	ErrEmptyCardFront   = apperror.New(apperror.Invalid, "card front cannot be empty")
	ErrEmptyCardBack    = apperror.New(apperror.Invalid, "card back cannot be empty")
	ErrCardFrontTooLong = apperror.New(apperror.Invalid, "card front cannot exceed 1000 characters")
	ErrCardBackTooLong  = apperror.New(apperror.Invalid, "card back cannot exceed 1000 characters")
)

// MaxCardSideLength is the most characters (runes, not bytes) a card side may
// hold. It is far above any real flashcard and stops one request from storing
// an unbounded amount of text.
const MaxCardSideLength = 1000

type Card struct {
	ID        uuid.UUID
	DeckID    uuid.UUID
	Front     string
	Back      string
	CreatedAt time.Time
}

func NewCard(deckID uuid.UUID, front, back string) (*Card, error) {
	front = strings.TrimSpace(front)
	back = strings.TrimSpace(back)

	if front == "" {
		return nil, ErrEmptyCardFront
	}
	if back == "" {
		return nil, ErrEmptyCardBack
	}
	// Count characters, not bytes: a Japanese character is 3 bytes in UTF-8.
	if utf8.RuneCountInString(front) > MaxCardSideLength {
		return nil, ErrCardFrontTooLong
	}
	if utf8.RuneCountInString(back) > MaxCardSideLength {
		return nil, ErrCardBackTooLong
	}
	return &Card{
		ID:        uuid.New(),
		DeckID:    deckID,
		Front:     front,
		Back:      back,
		CreatedAt: time.Now(),
	}, nil
}
