package services

import (
	"context"
	"time"

	"github.com/JosePintos/tora/apps/api/internal/dictionary/domain"
)

// WordOfKanji is a word that has the kanji to explain in its front.
type WordOfKanji struct {
	Front   string
	Reading string
	// Sounds are how the kanji sounds in the word, if that is already decided, in the
	// order of the front.
	Sounds []string
}

// KanjiExplanation is what the dictionary knows about one kanji, and about how it sounds
// in some words.
type KanjiExplanation struct {
	// KanjiSourceDate is the date of the kanji data. Nil when none is loaded: then
	// everything else is empty, and InWords has no reading for any word.
	KanjiSourceDate *time.Time
	// Meanings are the first ones, at most domain.MaxMeanings.
	Meanings []string
	// On and Kun are the readings to show, as domain.Kanji writes them.
	On  []string
	Kun []string
	// BaseReadings are the different readings in hiragana, in the order of the file.
	BaseReadings []string
	// InWords has the readings of the kanji in each word, in the order of the words. A
	// word has none when nobody can tell.
	InWords [][]ExplainedReading
}

// ExplainKanji tells what one kanji means, how it is read, and which of its readings each
// of the words uses. The readings in a word are the ones that ExplainWord finds. It reads
// the dictionary once, whatever the number of words.
func (s *DictionaryService) ExplainKanji(ctx context.Context, literal string, words []WordOfKanji) (*KanjiExplanation, error) {
	literals := []string{literal}
	seen := map[string]bool{literal: true}
	for _, word := range words {
		if len(word.Sounds) > 0 {
			continue // Nothing to split.
		}
		for _, other := range kanjiToExplain(word.Front) {
			if !seen[other] {
				seen[other] = true
				literals = append(literals, other)
			}
		}
	}
	date, kanji, err := s.repository.FindKanji(ctx, literals)
	if err != nil {
		return nil, err
	}

	explanation := &KanjiExplanation{KanjiSourceDate: date, InWords: make([][]ExplainedReading, len(words))}
	if date == nil {
		return explanation, nil
	}
	explained := kanji[literal]
	explanation.Meanings = explained.FirstMeanings()
	explanation.On = explained.OnTexts()
	explanation.Kun = explained.KunTexts()
	explanation.BaseReadings = explained.BaseReadings()
	for i, word := range words {
		// Long texts take a while to split, so stop when nobody waits any more.
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if len(kanjiToExplain(word.Front)) == 0 {
			continue
		}
		known := make([]domain.Part, len(word.Sounds))
		for j, sound := range word.Sounds {
			known[j] = domain.Part{Kanji: literal, Reading: sound}
		}
		explanation.InWords[i] = readingsIn(word.Front, word.Reading, known, kanji)(literal)
	}
	return explanation, nil
}

// KanjiMeanings returns the date of the kanji data, or nil when none is loaded, and the
// first meaning of each kanji. Those without a meaning are left out.
func (s *DictionaryService) KanjiMeanings(ctx context.Context, literals []string) (sourceDate *time.Time, meanings map[string]string, err error) {
	sourceDate, kanji, err := s.repository.FindKanji(ctx, literals)
	if err != nil {
		return nil, nil, err
	}
	meanings = make(map[string]string, len(kanji))
	for literal, found := range kanji {
		if len(found.Meanings) > 0 {
			meanings[literal] = found.Meanings[0]
		}
	}
	return sourceDate, meanings, nil
}
