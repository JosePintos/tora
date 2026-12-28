package mapper

import (
	"testing"

	"github.com/JosePintos/tora/apps/api/internal/card/domain"
	"github.com/JosePintos/tora/apps/api/internal/interfaces/graphql/model"
)

func TestToKanjiChoice(t *testing.T) {
	if got := toKanjiChoice(nil); got != domain.KanjiChoiceNone {
		t.Errorf("no choice = %v, want %v", got, domain.KanjiChoiceNone)
	}
	tests := map[model.KanjiChoice]domain.KanjiChoice{
		model.KanjiChoiceLearn: domain.KanjiChoiceLearn,
		model.KanjiChoiceKnown: domain.KanjiChoiceKnown,
		// Never "I know it", which would hide the kanji from the learner.
		"LATER": unknownKanjiChoice,
	}
	for in, want := range tests {
		if got := toKanjiChoice(&in); got != want {
			t.Errorf("toKanjiChoice(%q) = %v, want %v", in, got, want)
		}
	}
	// Every choice in the schema must map to one of the domain.
	for _, choice := range model.AllKanjiChoice {
		if toKanjiChoice(&choice) == unknownKanjiChoice {
			t.Errorf("GraphQL choice %q has no domain choice", choice)
		}
	}
}
