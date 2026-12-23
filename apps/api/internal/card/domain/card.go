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
	front, back, err := cleanSides(front, back)
	if err != nil {
		return nil, err
	}
	return &Card{
		ID:        uuid.New(),
		DeckID:    deckID,
		Front:     front,
		Back:      back,
		CreatedAt: time.Now(),
	}, nil
}

// Edit replaces both sides, under the same rules as NewCard. If it returns an
// error, the card is unchanged.
func (c *Card) Edit(front, back string) error {
	front, back, err := cleanSides(front, back)
	if err != nil {
		return err
	}
	c.Front = front
	c.Back = back
	return nil
}

// ValidateSides reports whether front and back could be the sides of a card. It
// lets a service reject bad input before it loads the card to edit.
func ValidateSides(front, back string) error {
	_, _, err := cleanSides(front, back)
	return err
}

// cleanSides trims both sides and checks them. It is the one place that holds
// the rules for card text.
func cleanSides(front, back string) (cleanFront, cleanBack string, err error) {
	front = strings.TrimSpace(front)
	back = strings.TrimSpace(back)

	if front == "" {
		return "", "", ErrEmptyCardFront
	}
	if back == "" {
		return "", "", ErrEmptyCardBack
	}
	// Count characters, not bytes: a Japanese character is 3 bytes in UTF-8.
	if utf8.RuneCountInString(front) > MaxCardSideLength {
		return "", "", ErrCardFrontTooLong
	}
	if utf8.RuneCountInString(back) > MaxCardSideLength {
		return "", "", ErrCardBackTooLong
	}
	return front, back, nil
}
