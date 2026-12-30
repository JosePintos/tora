package mapper

import (
	"time"

	"github.com/JosePintos/tora/apps/api/internal/card/domain"
	"github.com/JosePintos/tora/apps/api/internal/interfaces/graphql/model"
)

func ToGraphQLCard(card *domain.Card) *model.Card {
	// The only place that turns "no reading" and "no sentence" into null.
	var reading, sentence *string
	if card.Reading != "" {
		reading = &card.Reading
	}
	if card.Sentence != "" {
		sentence = &card.Sentence
	}
	var inWord *string
	if card.IsKanjiCard() {
		inWord = &card.KanjiWord
	}
	return &model.Card{
		ID:        card.ID.String(),
		DeckID:    card.DeckID.String(),
		Front:     card.Front,
		Back:      card.Back,
		Reading:   reading,
		Sentence:  sentence,
		InWord:    inWord,
		CreatedAt: card.CreatedAt.Format(time.RFC3339),
	}
}

// ToKanjiInputs turns what the client says about the kanji of a new card into what
// the card service takes. The rules are checked there.
func ToKanjiInputs(inputs []*model.CardKanjiInput) []domain.KanjiInput {
	result := make([]domain.KanjiInput, len(inputs))
	for i, input := range inputs {
		result[i] = domain.KanjiInput{Kanji: input.Kanji, Readings: input.Readings, Choice: toKanjiChoice(input.Choice)}
		if input.Meaning != nil {
			result[i].Meaning = *input.Meaning
		}
	}
	return result
}

// unknownKanjiChoice is no choice of the domain, which refuses it.
const unknownKanjiChoice domain.KanjiChoice = -1

// toKanjiChoice needs no error: gqlgen refuses a value that isn't in the schema, and
// the domain refuses one that is new there and missing here.
func toKanjiChoice(choice *model.KanjiChoice) domain.KanjiChoice {
	switch {
	case choice == nil:
		return domain.KanjiChoiceNone
	case *choice == model.KanjiChoiceLearn:
		return domain.KanjiChoiceLearn
	case *choice == model.KanjiChoiceKnown:
		return domain.KanjiChoiceKnown
	default:
		return unknownKanjiChoice
	}
}

func ToGraphQLCards(cards []*domain.Card) []*model.Card {
	result := make([]*model.Card, 0, len(cards))
	for _, card := range cards {
		result = append(result, ToGraphQLCard(card))
	}
	return result
}
