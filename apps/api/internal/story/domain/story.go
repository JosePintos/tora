// Package domain holds the rules of stories: the short texts that a learner writes to
// remember a word, the meaning of a kanji, or one reading of a kanji. It knows cards
// and the dictionary only as far as a story needs them.
package domain

import (
	"strings"
	"unicode/utf8"

	"github.com/JosePintos/tora/apps/api/internal/apperror"
)

// MaxStoryLength is the most characters (runes, not bytes) of a story, the same as for
// a side of a card.
const MaxStoryLength = 1000

var (
	ErrStoryTooLong   = apperror.New(apperror.Invalid, "a story cannot exceed 1000 characters")
	ErrStoryCharacter = apperror.New(apperror.Invalid, "a story cannot contain a null character")

	ErrWordStoryOnKanjiCard = apperror.New(apperror.Invalid, "a kanji card has no story for the word, write one for the kanji")
	ErrKanjiNotInFront      = apperror.New(apperror.Invalid, "the kanji must be in the front of the card")
	ErrNotOneKanji          = apperror.New(apperror.Invalid, "the text must be exactly one kanji")
	ErrNoReading            = apperror.New(apperror.Invalid, "the reading cannot be empty, leave it out for a story about the meaning")
	ErrReadingCharacter     = apperror.New(apperror.Invalid, "the reading cannot contain a null character")
	ErrNotOnPage            = apperror.New(apperror.Invalid, "this card no longer has a story for that kanji and reading, copy your text before you load the page again")
)

// CleanStory trims a story and checks it. An empty result means that the learner wants
// no story.
func CleanStory(text string) (string, error) {
	text = strings.TrimSpace(text)
	if utf8.RuneCountInString(text) > MaxStoryLength {
		return "", ErrStoryTooLong
	}
	if hasNull(text) {
		return "", ErrStoryCharacter
	}
	return text, nil
}

// hasNull finds the one character that Postgres refuses in a text.
func hasNull(text string) bool { return strings.ContainsRune(text, 0) }

// Subject is what a story about a kanji explains: its meaning, or one of its readings.
type Subject struct {
	Kanji string
	// Reading is the dictionary reading in hiragana, such as かみ. Empty means the
	// meaning.
	Reading string
}

// NewSubject takes no reading, which is nil, for a story about the meaning. An empty
// one is an error, so a client that lost the reading can't replace the meaning.
func NewSubject(kanji string, reading *string) (Subject, error) {
	if reading == nil {
		return Subject{Kanji: kanji}, nil
	}
	if *reading == "" {
		return Subject{}, ErrNoReading
	}
	if hasNull(*reading) {
		return Subject{}, ErrReadingCharacter
	}
	return Subject{Kanji: kanji, Reading: *reading}, nil
}
