// Package dictionaryaccess implements the story context's DictionaryAccess port by
// asking the dictionary context. It is the only place where the story context touches
// dictionary code.
package dictionaryaccess

import (
	"context"
	"time"

	dictionaryservices "github.com/JosePintos/tora/apps/api/internal/dictionary/application/services"
	dictionarydomain "github.com/JosePintos/tora/apps/api/internal/dictionary/domain"
	"github.com/JosePintos/tora/apps/api/internal/story/application/ports"
	"github.com/JosePintos/tora/apps/api/internal/story/domain"
)

// Dictionary is the part of the dictionary service this adapter uses.
type Dictionary interface {
	ExplainWord(ctx context.Context, front, reading string, known []dictionarydomain.Part) (*dictionaryservices.WordExplanation, error)
	ExplainKanji(ctx context.Context, literal string, words []dictionaryservices.WordOfKanji) (*dictionaryservices.KanjiExplanation, error)
	KanjiMeanings(ctx context.Context, literals []string) (sourceDate *time.Time, meanings map[string]string, err error)
}

type Adapter struct {
	dictionary Dictionary
}

func New(dictionary Dictionary) *Adapter {
	return &Adapter{dictionary: dictionary}
}

func (a *Adapter) Explain(ctx context.Context, card domain.Card) (*domain.Page, error) {
	known := make([]dictionarydomain.Part, len(card.Sounds))
	for i, sound := range card.Sounds {
		known[i] = dictionarydomain.Part{Kanji: sound.Kanji, Reading: sound.Text}
	}
	explanation, err := a.dictionary.ExplainWord(ctx, card.Front, card.Reading, known)
	if err != nil {
		return nil, err
	}
	page := &domain.Page{
		KanjiSourceDate: explanation.KanjiSourceDate,
		Kanji:           make([]domain.Kanji, len(explanation.Kanji)),
	}
	for i, kanji := range explanation.Kanji {
		page.Kanji[i] = domain.Kanji{
			Literal:  kanji.Literal,
			Meanings: kanji.Meanings,
			Readings: toReadings(kanji.Readings),
		}
	}
	return page, nil
}

func (a *Adapter) ExplainKanji(ctx context.Context, kanji string, words []domain.Word) (domain.KanjiFacts, error) {
	asked := make([]dictionaryservices.WordOfKanji, len(words))
	for i, word := range words {
		asked[i] = dictionaryservices.WordOfKanji{Front: word.Front, Reading: word.Reading, Sounds: word.StoredSounds}
	}
	explanation, err := a.dictionary.ExplainKanji(ctx, kanji, asked)
	if err != nil {
		return domain.KanjiFacts{}, err
	}
	facts := domain.KanjiFacts{
		SourceDate:   explanation.KanjiSourceDate,
		Meanings:     explanation.Meanings,
		On:           explanation.On,
		Kun:          explanation.Kun,
		BaseReadings: explanation.BaseReadings,
		InWords:      make([][]domain.Reading, len(explanation.InWords)),
	}
	for i, readings := range explanation.InWords {
		facts.InWords[i] = toReadings(readings)
	}
	return facts, nil
}

func (a *Adapter) KanjiMeanings(ctx context.Context, kanji []string) (*time.Time, map[string]string, error) {
	return a.dictionary.KanjiMeanings(ctx, kanji)
}

// toReadings returns them without any story.
func toReadings(explained []dictionaryservices.ExplainedReading) []domain.Reading {
	readings := make([]domain.Reading, len(explained))
	for i, reading := range explained {
		readings[i] = domain.Reading{Base: reading.Base, Sounds: reading.Sounds}
	}
	return readings
}

var _ ports.DictionaryAccess = (*Adapter)(nil)
