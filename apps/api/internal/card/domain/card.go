package domain

import (
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/JosePintos/tora/apps/api/internal/apperror"
	"github.com/google/uuid"
)

var (
	ErrEmptyCardFront   = apperror.New(apperror.Invalid, "card front cannot be empty")
	ErrEmptyCardBack    = apperror.New(apperror.Invalid, "card back cannot be empty")
	ErrCardFrontTooLong = apperror.New(apperror.Invalid, "card front cannot exceed 1000 characters")
	ErrCardBackTooLong  = apperror.New(apperror.Invalid, "card back cannot exceed 1000 characters")

	ErrCardFrontCharacter = apperror.New(apperror.Invalid, "card front cannot contain a null character")
	ErrCardBackCharacter  = apperror.New(apperror.Invalid, "card back cannot contain a null character")

	ErrCardReadingNotKana = apperror.New(apperror.Invalid, "card reading must be in kana, with spaces and punctuation if you need them")
	ErrCardReadingTooLong = apperror.New(apperror.Invalid, "card reading cannot exceed 1000 characters")

	ErrCardSentenceTooLong   = apperror.New(apperror.Invalid, "card sentence cannot exceed 1000 characters")
	ErrCardSentenceCharacter = apperror.New(apperror.Invalid, "card sentence cannot contain a null character")
	ErrKanjiSentence         = apperror.New(apperror.Invalid, "a kanji card can't have a sentence, add it to a word")
)

// MaxCardSideLength is the most characters (runes, not bytes) a card side, its
// reading or its sentence may hold. It is far above any real flashcard and stops one
// request from storing an unbounded amount of text.
const MaxCardSideLength = 1000

type Card struct {
	ID     uuid.UUID
	DeckID uuid.UUID
	Front  string
	Back   string
	// Reading is how the front is read, in kana. Empty means that the card has
	// none. Change it with SetReading.
	Reading string
	// Sentence is where the learner met the word. Empty means that the card has
	// none, as on every kanji card. Change it with SetSentence.
	Sentence string
	// DictionaryEntryID is the number of the dictionary entry that the card was
	// made from. Nil means that it was typed by hand. The entry can be gone from
	// a later version of the dictionary, and the card works the same without it.
	DictionaryEntryID *int32
	// KanjiWord is the word that brought a kanji card in. Empty on every other card.
	KanjiWord string
	CreatedAt time.Time
}

func NewCard(deckID uuid.UUID, front, back string, now time.Time) (*Card, error) {
	front, back, err := cleanSides(front, back)
	if err != nil {
		return nil, err
	}
	return &Card{
		ID:        uuid.New(),
		DeckID:    deckID,
		Front:     front,
		Back:      back,
		CreatedAt: now,
	}, nil
}

// Edit replaces both sides, under the same rules as NewCard. If it returns an
// error, the card is unchanged. The front of a kanji card can't change: the learner
// has one card for each kanji, and this one would no longer be it.
func (c *Card) Edit(front, back string) error {
	front, back, err := cleanSides(front, back)
	if err != nil {
		return err
	}
	if c.IsKanjiCard() && front != c.Front {
		return ErrKanjiFront
	}
	c.Front = front
	c.Back = back
	return nil
}

// SetReading replaces the reading. An empty text, or one of only spaces, removes
// it. If it returns an error, the card is unchanged.
func (c *Card) SetReading(reading string) error {
	reading, err := cleanReading(reading)
	if err != nil {
		return err
	}
	c.Reading = reading
	return nil
}

// ValidateReading reports whether reading could be the reading of a card. Like
// ValidateSides, it lets a service reject bad input before it loads the card.
func ValidateReading(reading string) error {
	_, err := cleanReading(reading)
	return err
}

// SetSentence replaces the sentence. An empty text, or one of only spaces, removes
// it. A kanji card can't have one: the sentence belongs to the word. If it returns
// an error, the card is unchanged.
func (c *Card) SetSentence(sentence string) error {
	sentence, err := cleanSentence(sentence)
	if err != nil {
		return err
	}
	if c.IsKanjiCard() && sentence != "" {
		return ErrKanjiSentence
	}
	c.Sentence = sentence
	return nil
}

// ValidateSentence reports whether sentence could be the sentence of a word. Like
// ValidateSides, it lets a service reject bad input before it loads the card.
func ValidateSentence(sentence string) error {
	_, err := cleanSentence(sentence)
	return err
}

// ValidateSides reports whether front and back could be the sides of a card. It
// lets a service reject bad input before it loads the card to edit.
func ValidateSides(front, back string) error {
	_, _, err := cleanSides(front, back)
	return err
}

// cleanSides trims both sides and checks them. It is the one place that holds
// the rules for the sides of a card.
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
	// Postgres can't store a null character.
	if strings.ContainsRune(front, 0) {
		return "", "", ErrCardFrontCharacter
	}
	if strings.ContainsRune(back, 0) {
		return "", "", ErrCardBackCharacter
	}
	return front, back, nil
}

// cleanReading trims the reading and checks it. It keeps the text as it was
// typed: the search already treats katakana, hiragana and half width as equal.
func cleanReading(reading string) (string, error) {
	reading = strings.TrimSpace(reading) // also removes the wide Japanese space
	if reading == "" {
		return "", nil
	}
	if utf8.RuneCountInString(reading) > MaxCardSideLength {
		return "", ErrCardReadingTooLong
	}
	hasKana := false
	for _, r := range reading {
		switch {
		case unicode.Is(kana, r):
			hasKana = true
		case unicode.Is(kanaMarks, r), unicode.IsSpace(r), unicode.IsPunct(r), r == fullwidthTilde:
			// Allowed, but not enough on its own.
		default:
			return "", ErrCardReadingNotKana
		}
	}
	if !hasKana {
		return "", ErrCardReadingNotKana
	}
	return reading, nil
}

// cleanSentence trims the sentence and checks it. It may hold any text that
// Postgres can store.
func cleanSentence(sentence string) (string, error) {
	sentence = strings.TrimSpace(sentence) // also removes the wide Japanese space
	if utf8.RuneCountInString(sentence) > MaxCardSideLength {
		return "", ErrCardSentenceTooLong
	}
	if strings.ContainsRune(sentence, 0) {
		return "", ErrCardSentenceCharacter
	}
	return sentence, nil
}

// Our own tables, because unicode.Hiragana and unicode.Katakana leave out the
// long vowel mark, which would refuse コーヒー.
var (
	// kana can be read on its own. A reading needs at least one.
	kana = &unicode.RangeTable{R16: []unicode.Range16{
		{Lo: 0x3041, Hi: 0x3096, Stride: 1}, // hiragana
		{Lo: 0x309D, Hi: 0x309F, Stride: 1}, // ゝ ゞ ゟ
		{Lo: 0x30A1, Hi: 0x30FA, Stride: 1}, // katakana
		{Lo: 0x30FD, Hi: 0x30FF, Stride: 1}, // ヽ ヾ ヿ
		{Lo: 0x31F0, Hi: 0x31FF, Stride: 1}, // small katakana for Ainu
		{Lo: 0xFF66, Hi: 0xFF6F, Stride: 1}, // half width, up to its long vowel mark
		{Lo: 0xFF71, Hi: 0xFF9D, Stride: 1}, // half width, after it
	}}
	// kanaMarks only change the kana before them.
	kanaMarks = &unicode.RangeTable{R16: []unicode.Range16{
		{Lo: 0x3099, Hi: 0x309C, Stride: 1}, // the marks that make が out of か, and ぱ out of は
		{Lo: 0x30FC, Hi: 0x30FC, Stride: 1}, // long vowel mark
		{Lo: 0xFF70, Hi: 0xFF70, Stride: 1}, // the same, half width
		{Lo: 0xFF9E, Hi: 0xFF9F, Stride: 1}, // が and ぱ marks, half width
	}}
)

// fullwidthTilde is ～. Japanese keyboards on Windows type it for 〜, but Unicode
// calls it a symbol and not punctuation.
const fullwidthTilde = '\uFF5E'
