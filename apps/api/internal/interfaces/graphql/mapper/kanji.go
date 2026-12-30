package mapper

import (
	"math"
	"time"

	"github.com/JosePintos/tora/apps/api/internal/interfaces/graphql/model"
	"github.com/JosePintos/tora/apps/api/internal/story/domain"
)

func ToGraphQLKanjiPage(page *domain.KanjiPage) *model.KanjiPage {
	result := &model.KanjiPage{
		Kanji:           page.Kanji,
		Meanings:        texts(page.Meanings),
		OnReadings:      texts(page.On),
		KunReadings:     texts(page.Kun),
		KanjiSourceDate: toGraphQLDate(page.KanjiSourceDate),
		Progress:        toGraphQLKanjiProgress(page.Progress),
		MeaningStory:    ToGraphQLStory(page.MeaningStory),
		Readings:        make([]*model.KanjiPageReading, len(page.Readings)),
		OtherWords:      toGraphQLKanjiWords(page.OtherWords),
		HasMore:         page.HasMore,
	}
	if page.KanjiCardID != nil {
		id := page.KanjiCardID.String()
		result.KanjiCardID = &id
	}
	for i, group := range page.Readings {
		result.Readings[i] = &model.KanjiPageReading{
			Reading: group.Base,
			Story:   ToGraphQLStory(group.Story),
			Words:   toGraphQLKanjiWords(group.Words),
		}
	}
	return result
}

func toGraphQLKanjiWords(words []domain.WordInGroup) []*model.KanjiWord {
	result := make([]*model.KanjiWord, len(words))
	for i, word := range words {
		var reading *string
		if word.Reading != "" {
			reading = &word.Reading
		}
		result[i] = &model.KanjiWord{
			CardID:  word.CardID.String(),
			Front:   word.Front,
			Reading: reading,
			Back:    word.Back,
			Sounds:  texts(word.Sounds),
		}
	}
	return result
}

func ToGraphQLMyKanji(list *domain.KanjiList) *model.MyKanji {
	result := &model.MyKanji{
		KanjiSourceDate: toGraphQLDate(list.KanjiSourceDate),
		Kanji:           make([]*model.MyKanjiItem, len(list.Kanji)),
	}
	for i, kanji := range list.Kanji {
		var meaning *string
		if kanji.Meaning != "" {
			meaning = &kanji.Meaning
		}
		result.Kanji[i] = &model.MyKanjiItem{
			Kanji:     kanji.Literal,
			Meaning:   meaning,
			WordCount: int32(min(kanji.Words, math.MaxInt32)), //nolint:gosec // G115: capped here
			Progress:  toGraphQLKanjiProgress(kanji.Progress),
		}
	}
	return result
}

func toGraphQLKanjiProgress(progress domain.Progress) model.KanjiProgress {
	switch progress {
	case domain.ProgressLearned:
		return model.KanjiProgressLearned
	case domain.ProgressLearning:
		return model.KanjiProgressLearning
	default:
		return model.KanjiProgressNoCard
	}
}

// toGraphQLDate turns "no data is loaded" into null.
func toGraphQLDate(date *time.Time) *string {
	if date == nil {
		return nil
	}
	text := date.Format(time.DateOnly)
	return &text
}
