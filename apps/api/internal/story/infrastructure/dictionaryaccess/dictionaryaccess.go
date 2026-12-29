// Package dictionaryaccess implements the story context's DictionaryAccess port by
// asking the dictionary context. It is the only place where the story context touches
// dictionary code.
package dictionaryaccess

import (
	"context"

	dictionaryservices "github.com/JosePintos/tora/apps/api/internal/dictionary/application/services"
	dictionarydomain "github.com/JosePintos/tora/apps/api/internal/dictionary/domain"
	"github.com/JosePintos/tora/apps/api/internal/story/application/ports"
	"github.com/JosePintos/tora/apps/api/internal/story/domain"
)

// Dictionary is the part of the dictionary service this adapter uses.
type Dictionary interface {
	ExplainWord(ctx context.Context, front, reading string, known []dictionarydomain.Part) (*dictionaryservices.WordExplanation, error)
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
			Readings: make([]domain.Reading, len(kanji.Readings)),
		}
		for j, reading := range kanji.Readings {
			page.Kanji[i].Readings[j] = domain.Reading{Base: reading.Base, Sounds: reading.Sounds}
		}
	}
	return page, nil
}

var _ ports.DictionaryAccess = (*Adapter)(nil)
