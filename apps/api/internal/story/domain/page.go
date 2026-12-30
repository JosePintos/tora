package domain

import (
	"cmp"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/google/uuid"
)

// Card is what a story needs to know about a card.
type Card struct {
	ID    uuid.UUID
	Front string
	// Reading is how the front is read. Empty when the card has none.
	Reading string
	// IsKanjiCard is true for a card that teaches one kanji, and not a word.
	IsKanjiCard bool
	// Sounds are the stored ones, in the order of the front. Most cards have none.
	Sounds []Sound
}

// Sound is how one kanji of a front sounds there.
type Sound struct {
	Kanji string
	Text  string
}

const repeatMark = '々'

// HasKanji tells whether text is exactly one kanji, and the front has it.
func (c Card) HasKanji(text string) bool {
	return isOneKanji(text) && strings.Contains(c.Front, text)
}

// isOneKanji refuses the repeat mark, because it stands for another kanji.
func isOneKanji(text string) bool {
	r, size := utf8.DecodeRuneInString(text)
	return size > 0 && size == len(text) && unicode.Is(unicode.Han, r) && r != repeatMark
}

// Page is what the Stories page of one card has.
type Page struct {
	// WordStory is empty when there is none.
	WordStory string
	// Kanji are the different kanji of the front, in order. Empty when the front has
	// too many.
	Kanji []Kanji
	// KanjiSourceDate is the date of the kanji data. Nil when none is loaded.
	KanjiSourceDate *time.Time
}

// Kanji is one kanji of a front, with the learner's stories.
type Kanji struct {
	Literal      string
	Meanings     []string
	MeaningStory string
	Readings     []Reading
	// Learned is false until AddLearned fills it in.
	Learned bool
}

// Reading is one dictionary reading of a kanji, with its story.
type Reading struct {
	// Base is the dictionary reading in hiragana, which the story belongs to.
	Base string
	// Sounds are how it sounds in this front. Empty for a reading that the front
	// doesn't use.
	Sounds []string
	Story  string
}

// Literals returns the kanji of the page themselves, in order.
func (p *Page) Literals() []string {
	literals := make([]string, len(p.Kanji))
	for i, kanji := range p.Kanji {
		literals[i] = kanji.Literal
	}
	return literals
}

// AddStories puts each story in its place. Kanji cards also get the readings that have
// a story and aren't in the front, after its own and sorted by their kana.
func (p *Page) AddStories(card Card, stories map[Subject]string) {
	for i := range p.Kanji {
		kanji := &p.Kanji[i]
		kanji.MeaningStory = stories[Subject{Kanji: kanji.Literal}]
		for j := range kanji.Readings {
			kanji.Readings[j].Story = stories[Subject{Kanji: kanji.Literal, Reading: kanji.Readings[j].Base}]
		}
		if card.IsKanjiCard {
			kanji.addOtherReadings(stories)
		}
	}
}

// AddLearned marks the kanji that the learner has learned. owned has the kanji that
// aren't new to them, and inReview the kanji cards that are in the Review state.
func (p *Page) AddLearned(owned map[string]OwnedKanji, inReview map[uuid.UUID]bool) {
	for i := range p.Kanji {
		kanji, ok := owned[p.Kanji[i].Literal]
		p.Kanji[i].Learned = ok && kanji.isLearned(inReview)
	}
}

func (k *Kanji) addOtherReadings(stories map[Subject]string) {
	var others []Reading
	for subject, story := range stories {
		if subject.Kanji != k.Literal || subject.Reading == "" || k.hasReading(subject.Reading) {
			continue
		}
		others = append(others, Reading{Base: subject.Reading, Story: story})
	}
	slices.SortFunc(others, func(a, b Reading) int { return cmp.Compare(a.Base, b.Base) })
	k.Readings = append(k.Readings, others...)
}

func (k *Kanji) hasReading(base string) bool {
	return slices.ContainsFunc(k.Readings, func(r Reading) bool { return r.Base == base })
}

// Has tells whether the page has a place for a story about the subject.
func (p *Page) Has(subject Subject) bool {
	return slices.ContainsFunc(p.Kanji, func(k Kanji) bool {
		return k.Literal == subject.Kanji && (subject.Reading == "" || k.hasReading(subject.Reading))
	})
}
