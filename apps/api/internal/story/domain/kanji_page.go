package domain

import (
	"cmp"
	"slices"
	"time"

	"github.com/google/uuid"
)

// Progress is where the learner is with a kanji.
type Progress int

const (
	// ProgressNoCard means that they have no kanji card, and never said "I know it".
	ProgressNoCard Progress = iota
	ProgressLearning
	ProgressLearned
)

func progressOf(kanji string, owned map[string]OwnedKanji, inReview map[uuid.UUID]bool) Progress {
	own, ok := owned[kanji]
	switch {
	case !ok:
		return ProgressNoCard
	case own.isLearned(inReview):
		return ProgressLearned
	default:
		return ProgressLearning
	}
}

// CheckOneKanji returns ErrNotOneKanji unless the text is exactly one kanji. The repeat
// mark isn't one.
func CheckOneKanji(text string) error {
	if !isOneKanji(text) {
		return ErrNotOneKanji
	}
	return nil
}

// Word is a card of the learner that has a certain kanji in its front.
type Word struct {
	CardID uuid.UUID
	Front  string
	// Reading is how the front is read. Empty when the card has none.
	Reading string
	Back    string
	// StoredSounds are how the kanji sounds here, in the order of the front, if the word
	// was saved with them.
	StoredSounds []string
}

// WordsWithKanji are the learner's newest words with a kanji, newest first.
type WordsWithKanji struct {
	Words []Word
	// HasMore is true when they have older ones too.
	HasMore bool
}

// KanjiFacts is what the dictionary says about one kanji.
type KanjiFacts struct {
	// SourceDate is the date of the kanji data. Nil when none is loaded.
	SourceDate *time.Time
	Meanings   []string
	// On and Kun are the readings to show.
	On  []string
	Kun []string
	// BaseReadings are the different readings in hiragana, in the order of the
	// dictionary.
	BaseReadings []string
	// InWords has the readings that the kanji has in each word, in the order of the
	// words. Empty for a word where nobody can tell.
	InWords [][]Reading
}

// KanjiPage is the page of one kanji.
type KanjiPage struct {
	Kanji           string
	Meanings        []string
	On              []string
	Kun             []string
	KanjiSourceDate *time.Time
	Progress        Progress
	// KanjiCardID is nil when the learner has no kanji card, also when they know it.
	KanjiCardID  *uuid.UUID
	MeaningStory string
	Readings     []ReadingGroup
	// OtherWords are those where nobody can tell how the kanji sounds.
	OtherWords []WordInGroup
	HasMore    bool
}

// ReadingGroup is a dictionary reading with the words that use it.
type ReadingGroup struct {
	// Base is the dictionary reading in hiragana, which the story belongs to.
	Base  string
	Story string
	// Words is empty for a reading that only has a story.
	Words []WordInGroup
}

// WordInGroup is a word under one reading.
type WordInGroup struct {
	Word
	// Sounds are how the kanji sounds here for this reading. Empty when nobody can tell.
	Sounds []string
}

// NewKanjiPage puts the page of a kanji together. A word with two readings of the kanji is
// under both. The reading with the most words comes first, then the order of the
// dictionary decides, and then the kana. Inside a group, the words keep their order.
func NewKanjiPage(
	kanji string,
	words WordsWithKanji,
	facts KanjiFacts,
	stories map[Subject]string,
	owned map[string]OwnedKanji,
	inReview map[uuid.UUID]bool,
) *KanjiPage {
	page := &KanjiPage{
		Kanji:           kanji,
		Meanings:        facts.Meanings,
		On:              facts.On,
		Kun:             facts.Kun,
		KanjiSourceDate: facts.SourceDate,
		Progress:        progressOf(kanji, owned, inReview),
		KanjiCardID:     owned[kanji].CardID,
		MeaningStory:    stories[Subject{Kanji: kanji}],
		HasMore:         words.HasMore,
	}

	for i, word := range words.Words {
		if len(facts.InWords[i]) == 0 {
			page.OtherWords = append(page.OtherWords, WordInGroup{Word: word})
			continue
		}
		for _, reading := range facts.InWords[i] {
			group := page.group(reading.Base)
			group.Words = append(group.Words, WordInGroup{Word: word, Sounds: reading.Sounds})
		}
	}
	for subject, story := range stories {
		if subject.Kanji == kanji && subject.Reading != "" {
			page.group(subject.Reading).Story = story
		}
	}

	place := func(base string) int {
		if i := slices.Index(facts.BaseReadings, base); i >= 0 {
			return i
		}
		return len(facts.BaseReadings)
	}
	slices.SortFunc(page.Readings, func(a, b ReadingGroup) int {
		return cmp.Or(
			cmp.Compare(len(b.Words), len(a.Words)),
			cmp.Compare(place(a.Base), place(b.Base)),
			cmp.Compare(a.Base, b.Base),
		)
	})
	return page
}

// group returns the group of a reading, and adds it if it is new. The pointer is good only
// until the next call.
func (p *KanjiPage) group(base string) *ReadingGroup {
	i := slices.IndexFunc(p.Readings, func(g ReadingGroup) bool { return g.Base == base })
	if i < 0 {
		i = len(p.Readings)
		p.Readings = append(p.Readings, ReadingGroup{Base: base})
	}
	return &p.Readings[i]
}
