package domain

import (
	"cmp"
	"slices"
	"time"

	"github.com/google/uuid"
)

// KanjiCount is how many of the learner's words have a kanji.
type KanjiCount struct {
	Kanji string
	Words int
}

// KanjiInUse is every kanji that the learner has met.
type KanjiInUse struct {
	// Counts has the kanji of the words, in the order they first appeared.
	Counts []KanjiCount
	// Owned has the kanji with a card, and those that the learner knows.
	Owned map[string]OwnedKanji
}

// KanjiList is all the learner's kanji.
type KanjiList struct {
	// KanjiSourceDate is the date of the kanji data. Nil when none is loaded.
	KanjiSourceDate *time.Time
	Kanji           []ListedKanji
}

// ListedKanji is one kanji of the list.
type ListedKanji struct {
	Literal string
	// Meaning is the first one of the dictionary. Empty when it has none.
	Meaning  string
	Words    int
	Progress Progress
}

// NewKanjiList puts the kanji with the most words first, and then the one that appeared
// first. Kanji without words come last, in the order of their characters.
func NewKanjiList(inUse KanjiInUse, inReview map[uuid.UUID]bool) *KanjiList {
	list := &KanjiList{Kanji: make([]ListedKanji, 0, len(inUse.Counts)+len(inUse.Owned))}
	add := func(kanji string, words int) {
		list.Kanji = append(list.Kanji, ListedKanji{
			Literal:  kanji,
			Words:    words,
			Progress: progressOf(kanji, inUse.Owned, inReview),
		})
	}

	inWords := make(map[string]bool, len(inUse.Counts))
	for _, count := range inUse.Counts {
		inWords[count.Kanji] = true
		add(count.Kanji, count.Words)
	}
	slices.SortStableFunc(list.Kanji, func(a, b ListedKanji) int { return cmp.Compare(b.Words, a.Words) })

	var withoutWords []string
	for kanji := range inUse.Owned {
		if !inWords[kanji] {
			withoutWords = append(withoutWords, kanji)
		}
	}
	slices.Sort(withoutWords)
	for _, kanji := range withoutWords {
		add(kanji, 0)
	}
	return list
}

// Literals returns the kanji of the list themselves, in order.
func (l *KanjiList) Literals() []string {
	literals := make([]string, len(l.Kanji))
	for i, kanji := range l.Kanji {
		literals[i] = kanji.Literal
	}
	return literals
}

// AddMeanings fills in the first meaning of each kanji. Those without one keep none.
func (l *KanjiList) AddMeanings(sourceDate *time.Time, meanings map[string]string) {
	l.KanjiSourceDate = sourceDate
	for i := range l.Kanji {
		l.Kanji[i].Meaning = meanings[l.Kanji[i].Literal]
	}
}
