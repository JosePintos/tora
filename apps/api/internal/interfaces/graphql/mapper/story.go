package mapper

import (
	"time"

	carddomain "github.com/JosePintos/tora/apps/api/internal/card/domain"
	"github.com/JosePintos/tora/apps/api/internal/interfaces/graphql/model"
	"github.com/JosePintos/tora/apps/api/internal/story/domain"
)

func ToGraphQLCardStories(card *carddomain.Card, page *domain.Page) *model.CardStories {
	stories := &model.CardStories{
		Card:      ToGraphQLCard(card),
		WordStory: ToGraphQLStory(page.WordStory),
		Kanji:     make([]*model.KanjiStories, len(page.Kanji)),
	}
	if page.KanjiSourceDate != nil {
		date := page.KanjiSourceDate.Format(time.DateOnly)
		stories.KanjiSourceDate = &date
	}
	for i, kanji := range page.Kanji {
		readings := make([]*model.ReadingStory, len(kanji.Readings))
		for j, reading := range kanji.Readings {
			readings[j] = &model.ReadingStory{
				Reading: reading.Base,
				Sounds:  texts(reading.Sounds),
				Story:   ToGraphQLStory(reading.Story),
			}
		}
		stories.Kanji[i] = &model.KanjiStories{
			Kanji:        kanji.Literal,
			Meanings:     texts(kanji.Meanings),
			MeaningStory: ToGraphQLStory(kanji.MeaningStory),
			Readings:     readings,
			Learned:      kanji.Learned,
		}
	}
	return stories
}

// ToGraphQLStory turns "no story" into null.
func ToGraphQLStory(story string) *string {
	if story == "" {
		return nil
	}
	return &story
}
