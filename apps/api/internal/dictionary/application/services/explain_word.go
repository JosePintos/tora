package services

import (
	"context"
	"slices"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/JosePintos/tora/apps/api/internal/dictionary/domain"
	"golang.org/x/text/unicode/norm"
)

// MaxBaseReadingLength is the most characters of a base reading. No kanji has one
// that long, but the reading of a card may have 1,000, and it can become a sound.
const MaxBaseReadingLength = 50

// WordExplanation is what the dictionary knows about the kanji of a word.
type WordExplanation struct {
	// KanjiSourceDate is the date of the kanji data. Nil when none is loaded.
	KanjiSourceDate *time.Time
	// Kanji are the different kanji of the front, in order. Empty when it has more
	// than domain.MaxSplitKanji.
	Kanji []ExplainedKanji
}

// ExplainedKanji is one kanji of a word.
type ExplainedKanji struct {
	Literal string
	// Meanings are the first ones, at most domain.MaxMeanings.
	Meanings []string
	// Readings is empty when nobody can tell how the kanji sounds in the word.
	Readings []ExplainedReading
}

// ExplainedReading is a reading of the dictionary, and how it sounds in the word.
type ExplainedReading struct {
	// Base is the dictionary reading, as domain.BaseReading returns it.
	Base string
	// Sounds are in hiragana, each one once, in the order of the front.
	Sounds []string
}

// ExplainWord tells what each kanji of a front means, and which of its dictionary
// readings the front uses. known holds the sounds that are already decided, in the
// order of the front. A kanji without one gets its sounds from splitting the reading,
// if that works.
func (s *DictionaryService) ExplainWord(ctx context.Context, front, reading string, known []domain.Part) (*WordExplanation, error) {
	literals := kanjiToExplain(front)
	date, kanji, err := s.repository.FindKanji(ctx, literals)
	if err != nil {
		return nil, err
	}

	explanation := &WordExplanation{KanjiSourceDate: date, Kanji: make([]ExplainedKanji, len(literals))}
	for i, literal := range literals {
		explanation.Kanji[i].Literal = literal
	}
	if date == nil || len(literals) == 0 {
		return explanation, nil
	}

	readingsOf := readingsIn(front, reading, known, kanji)
	for i, literal := range literals {
		explained := &explanation.Kanji[i]
		explained.Meanings = kanji[literal].FirstMeanings()
		explained.Readings = readingsOf(literal)
	}
	return explanation, nil
}

// kanjiToExplain returns the different kanji of a front, in order, or none when there
// are too many. That is more likely a pasted text than a word.
func kanjiToExplain(front string) []string {
	literals := domain.KanjiIn(front)
	if len(literals) > domain.MaxSplitKanji {
		return nil
	}
	return literals
}

// readingsIn returns a function that tells which dictionary readings a kanji has in a
// word. It is the only place that decides this, so the Stories page and the page of a
// kanji can't disagree.
//
// A stored sound wins, and the word is split only for a kanji without one. The split
// needs all kanji of the front in the kanji map.
func readingsIn(front, reading string, known []domain.Part, kanji map[string]domain.Kanji) func(literal string) []ExplainedReading {
	split := sync.OnceValue(func() []domain.Part {
		parts, _ := domain.SplitReading(front, norm.NFKC.String(reading), kanji)
		return parts
	})
	return func(literal string) []ExplainedReading {
		sounds := soundsOf(literal, known)
		if len(sounds) == 0 {
			sounds = soundsOf(literal, split())
		}
		return baseReadings(kanji[literal], sounds)
	}
}

func soundsOf(literal string, parts []domain.Part) []string {
	var sounds []string
	for _, part := range parts {
		if part.Kanji == literal {
			sounds = append(sounds, part.Reading)
		}
	}
	return sounds
}

// baseReadings joins the sounds that come from the same reading, such as ひと and びと
// in 人々. It leaves out a sound that isn't kana.
func baseReadings(kanji domain.Kanji, sounds []string) []ExplainedReading {
	var readings []ExplainedReading
	for _, text := range sounds {
		sound, ok := domain.KanaSound(text)
		if !ok {
			continue
		}
		base := domain.BaseReading(kanji, sound)
		if utf8.RuneCountInString(base) > MaxBaseReadingLength {
			continue
		}
		i := slices.IndexFunc(readings, func(r ExplainedReading) bool { return r.Base == base })
		if i < 0 {
			readings = append(readings, ExplainedReading{Base: base, Sounds: []string{sound}})
		} else if !slices.Contains(readings[i].Sounds, sound) {
			readings[i].Sounds = append(readings[i].Sounds, sound)
		}
	}
	return readings
}
