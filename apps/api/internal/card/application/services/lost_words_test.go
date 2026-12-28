package services

import (
	"context"
	"errors"
	"slices"
	"testing"
)

// covers: spec 0009 AC-7
func TestCountCardsWithoutEntry(t *testing.T) {
	errDatabase := errors.New("database is down")

	for _, tt := range []struct {
		name            string
		cards           map[int32]int
		missing         []int32
		cardsErr, dicts error
		want            int
	}{
		{name: "two cards on one missing entry", cards: map[int32]int{1: 2, 2: 5}, missing: []int32{1}, want: 2},
		{name: "several missing entries", cards: map[int32]int{1: 2, 2: 5, 3: 1}, missing: []int32{1, 3}, want: 3},
		{name: "every entry is there", cards: map[int32]int{1: 2}},
		{name: "no card has an entry"},
		{name: "reading the cards fails", cardsErr: errDatabase},
		{name: "reading the dictionary fails", cards: map[int32]int{1: 2}, dicts: errDatabase},
	} {
		t.Run(tt.name, func(t *testing.T) {
			repository := &MockCardRepository{CountByEntryFn: func(context.Context) (map[int32]int, error) { return tt.cards, tt.cardsErr }}
			dictionary := &MockDictionaryAccess{MissingEntriesFn: func(_ context.Context, ids []int32) ([]int32, error) {
				slices.Sort(ids)
				if len(ids) != len(tt.cards) {
					t.Errorf("asked for %v, want each entry of %v once", ids, tt.cards)
				}
				return tt.missing, tt.dicts
			}}

			got, err := NewCardService(repository, nil, dictionary, fixedClock{}).CountCardsWithoutEntry(context.Background())

			if want := errors.Join(tt.cardsErr, tt.dicts); (want != nil) != errors.Is(err, errDatabase) || got != tt.want {
				t.Errorf("CountCardsWithoutEntry() = %d, %v, want %d, %v", got, err, tt.want, want)
			}
		})
	}
}
