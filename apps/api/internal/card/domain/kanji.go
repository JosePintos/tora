package domain

import (
	"slices"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/JosePintos/tora/apps/api/internal/apperror"
	"github.com/google/uuid"
)

// MaxWordKanji is the most different kanji that one word may bring in.
const MaxWordKanji = 20

var (
	ErrKanjiFront = apperror.New(apperror.Invalid, "the front of a kanji card can't change, delete the card instead")

	ErrKanjiWithoutEntry  = apperror.New(apperror.Invalid, "only a word from the dictionary can bring its kanji")
	ErrTooManyKanji       = apperror.New(apperror.Invalid, "a word can bring at most 20 different kanji")
	ErrNotOneKanji        = apperror.New(apperror.Invalid, "each kanji must be exactly one kanji character")
	ErrKanjiTwice         = apperror.New(apperror.Invalid, "each kanji can be in the list only once")
	ErrKanjiNotInFront    = apperror.New(apperror.Invalid, "each kanji must be in the front of the card")
	ErrKanjiReadingCount  = apperror.New(apperror.Invalid, "a kanji needs one reading for each time it is in the front")
	ErrKanjiIsWholeFront  = apperror.New(apperror.Invalid, "a word that is only one kanji can't bring a card for it")
	ErrUnknownKanjiChoice = apperror.New(apperror.Invalid, "unknown choice for a kanji")
)

// KanjiStatus is what a learner has for a kanji.
type KanjiStatus int

const (
	KanjiNew KanjiStatus = iota
	KanjiHasCard
	// KanjiKnown means that the learner said "I know it". It has no card.
	KanjiKnown
)

// LearnerKanji is what a learner has for a kanji that isn't new to them.
type LearnerKanji struct {
	// CardID is the kanji card. Nil means that the learner said "I know it".
	CardID *uuid.UUID
}

// KanjiChoice is what a learner wants to do with a kanji of a new word.
type KanjiChoice int

const (
	// KanjiChoiceNone changes nothing for the kanji. Only its readings are stored.
	KanjiChoiceNone KanjiChoice = iota
	KanjiChoiceLearn
	KanjiChoiceKnown
)

// KanjiInput is what a learner says about one kanji of a new word.
type KanjiInput struct {
	Kanji string
	// Readings has one for each time the kanji is in the front, in order. An empty
	// text means none.
	Readings []string
	Choice   KanjiChoice
	// Meaning becomes the back of the kanji card. Only KanjiChoiceLearn uses it.
	Meaning string
}

// WordKanji is what a new word brings in with it. The zero value is nothing.
type WordKanji struct {
	// UserID is the learner whose kanji these are.
	UserID   uuid.UUID
	Readings []KanjiReading
	// Chosen are the kanji with a choice, in the order they first appear in the
	// front.
	Chosen []ChosenKanji
}

// KanjiReading is how one kanji of a front sounds there.
type KanjiReading struct {
	// Position counts the kanji of the front, from 0.
	Position int
	// Kanji is the kanji itself. For the repeat mark 々, the one that it repeats.
	Kanji   string
	Reading string
}

// ChosenKanji is a kanji that the learner wants to learn, or knows.
type ChosenKanji struct {
	Kanji string
	// Card is the card to add, unless the learner already has one for this kanji.
	// Nil means "I know it".
	Card *Card
}

// IsKanjiCard tells whether a word brought this card in to teach one of its kanji.
func (c *Card) IsKanjiCard() bool { return c.KanjiWord != "" }

// NewWordKanji checks what a learner says about the kanji of a new word, and makes
// the cards for the ones to learn. It doesn't check that the readings add up to
// the reading of the word: for an odd word, the learner knows best.
//
// The kanji cards are a little older than the word, one microsecond each, because
// Study offers new cards in the order of their age. That is the smallest step that
// Postgres stores.
func NewWordKanji(userID uuid.UUID, word *Card, inputs []KanjiInput) (WordKanji, error) {
	result := WordKanji{UserID: userID}
	if len(inputs) == 0 {
		return result, nil
	}
	if word.DictionaryEntryID == nil {
		return WordKanji{}, ErrKanjiWithoutEntry
	}
	if len(inputs) > MaxWordKanji {
		return WordKanji{}, ErrTooManyKanji
	}

	places := kanjiPlaces(word.Front)
	// Checked in the order of the front, which is also the order to learn them in.
	first := make(map[string]int, len(places))
	for i, kanji := range places {
		if _, known := first[kanji]; !known {
			first[kanji] = i
		}
	}
	seen := make(map[string]bool, len(inputs))
	for _, input := range inputs {
		if !isKanji(input.Kanji) {
			return WordKanji{}, ErrNotOneKanji
		}
		if seen[input.Kanji] {
			return WordKanji{}, ErrKanjiTwice
		}
		seen[input.Kanji] = true
		if _, ok := first[input.Kanji]; !ok {
			return WordKanji{}, ErrKanjiNotInFront
		}
	}
	inputs = slices.SortedFunc(slices.Values(inputs), func(a, b KanjiInput) int {
		return first[a.Kanji] - first[b.Kanji]
	})

	for _, input := range inputs {
		readings, err := input.readingsAt(places)
		if err != nil {
			return WordKanji{}, err
		}
		result.Readings = append(result.Readings, readings...)

		switch input.Choice {
		case KanjiChoiceNone:
		case KanjiChoiceKnown:
			result.Chosen = append(result.Chosen, ChosenKanji{Kanji: input.Kanji})
		case KanjiChoiceLearn:
			card, err := newKanjiCard(word, input, readings)
			if err != nil {
				return WordKanji{}, err
			}
			result.Chosen = append(result.Chosen, ChosenKanji{Kanji: input.Kanji, Card: card})
		default:
			return WordKanji{}, ErrUnknownKanjiChoice
		}
	}

	age := time.Duration(0)
	for _, chosen := range slices.Backward(result.Chosen) {
		if chosen.Card != nil {
			age += time.Microsecond
			chosen.Card.CreatedAt = word.CreatedAt.Add(-age)
		}
	}
	return result, nil
}

// readingsAt gives each reading its place in the front, and leaves out the empty
// ones.
func (input KanjiInput) readingsAt(places []string) ([]KanjiReading, error) {
	var positions []int
	for i, kanji := range places {
		if kanji == input.Kanji {
			positions = append(positions, i)
		}
	}
	if len(positions) != len(input.Readings) {
		return nil, ErrKanjiReadingCount
	}
	var readings []KanjiReading
	for i, text := range input.Readings {
		reading, err := cleanReading(text)
		if err != nil {
			return nil, err
		}
		if reading != "" {
			readings = append(readings, KanjiReading{Position: positions[i], Kanji: input.Kanji, Reading: reading})
		}
	}
	return readings, nil
}

func newKanjiCard(word *Card, input KanjiInput, readings []KanjiReading) (*Card, error) {
	if word.Front == input.Kanji {
		return nil, ErrKanjiIsWholeFront
	}
	card, err := NewCard(word.DeckID, input.Kanji, input.Meaning, word.CreatedAt)
	if err != nil {
		return nil, err
	}
	card.KanjiWord = word.Front
	if len(readings) > 0 {
		card.Reading = readings[0].Reading
	}
	return card, nil
}

// KanjiCount is how many words have a kanji.
type KanjiCount struct {
	Kanji string
	Words int
}

// CountKanji counts the words that have each kanji, given the front of every word. It
// returns the kanji in the order they first appear. A word that has a kanji twice counts
// once, and the repeat mark isn't a kanji.
func CountKanji(fronts []string) []KanjiCount {
	var counts []KanjiCount
	places := map[string]int{}
	for _, front := range fronts {
		inWord := map[string]bool{}
		for _, r := range front {
			kanji := string(r)
			if !isKanji(kanji) || inWord[kanji] {
				continue
			}
			inWord[kanji] = true
			place, known := places[kanji]
			if !known {
				place = len(counts)
				places[kanji] = place
				counts = append(counts, KanjiCount{Kanji: kanji})
			}
			counts[place].Words++
		}
	}
	return counts
}

const repeatMark = '々'

// kanjiPlaces returns the kanji of a text in order, with repeats. The repeat mark
// counts as the kanji before it, and as nothing if there is none.
func kanjiPlaces(text string) []string {
	var places []string
	before := ""
	for _, r := range text {
		switch {
		case r == repeatMark:
			// before stays, so 々々 repeats the same kanji twice.
		case unicode.Is(unicode.Han, r):
			before = string(r)
		default:
			before = ""
		}
		if before != "" {
			places = append(places, before)
		}
	}
	return places
}

// isKanji reports whether the text is exactly one kanji. The dictionary has a rule
// like it, but the contexts don't share code.
func isKanji(text string) bool {
	r, size := utf8.DecodeRuneInString(text)
	return size == len(text) && r != repeatMark && unicode.Is(unicode.Han, r)
}
