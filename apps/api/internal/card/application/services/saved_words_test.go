package services

import (
	"context"
	"errors"
	"maps"
	"slices"
	"testing"

	"github.com/JosePintos/tora/apps/api/internal/card/domain"
	"github.com/google/uuid"
)

// covers: spec 0008 AC-10
func TestFindSavedWords(t *testing.T) {
	owner, first, second := uuid.New(), uuid.New(), uuid.New()
	entry := func(id int32) *int32 { return &id }
	words := []DictionaryWord{
		{EntryID: 1, Fronts: []string{"世間"}},
		{EntryID: 2, Fronts: []string{"今日", "きょう"}},
		{EntryID: 3, Fronts: []string{"今日"}},
		{EntryID: 4, Fronts: []string{"猫"}},
	}
	decks := &MockDeckAccess{OwnedDeckIDsFn: func(_ context.Context, userID uuid.UUID) ([]uuid.UUID, error) {
		if userID != owner {
			t.Errorf("asked for the decks of %v, want %v", userID, owner)
		}
		return []uuid.UUID{first, second}, nil
	}}

	for _, tt := range []struct {
		name  string
		cards []*domain.Card
		want  map[int32][]uuid.UUID
	}{
		{"no cards", nil, map[int32][]uuid.UUID{}},
		{
			"linked, whatever its front, in the order of the deck list",
			[]*domain.Card{
				{DeckID: second, Front: "せけん", DictionaryEntryID: entry(1)},
				{DeckID: first, Front: "x", DictionaryEntryID: entry(1)},
			},
			map[int32][]uuid.UUID{1: {first, second}},
		},
		{
			"typed by hand, each deck once",
			[]*domain.Card{
				{DeckID: first, Front: "世間"},
				{DeckID: first, Front: "世間", DictionaryEntryID: entry(1)},
			},
			map[int32][]uuid.UUID{1: {first}},
		},
		{
			"a writing that two words share",
			[]*domain.Card{{DeckID: first, Front: "今日"}},
			map[int32][]uuid.UUID{2: {first}, 3: {first}},
		},
		{
			"linked to a word that isn't in the results, with the front of one that is",
			[]*domain.Card{{DeckID: first, Front: "猫", DictionaryEntryID: entry(99)}},
			map[int32][]uuid.UUID{4: {first}},
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			repo := &MockCardRepository{ListForWordsFn: func(_ context.Context, deckIDs []uuid.UUID, entryIDs []int32, fronts []string) ([]*domain.Card, error) {
				if !slices.Equal(deckIDs, []uuid.UUID{first, second}) ||
					!slices.Equal(entryIDs, []int32{1, 2, 3, 4}) ||
					!slices.Equal(fronts, []string{"世間", "今日", "きょう", "猫"}) {
					t.Errorf("looked in %v for %v and %v", deckIDs, entryIDs, fronts)
				}
				return tt.cards, nil
			}}

			got, err := newCardService(repo, decks).FindSavedWords(context.Background(), owner, words)

			if err != nil || !maps.EqualFunc(got, tt.want, slices.Equal[[]uuid.UUID]) {
				t.Errorf("got %v, %v, want %v", got, err, tt.want)
			}
			if repo.ListCalls != 1 {
				t.Errorf("got %d queries, want 1", repo.ListCalls)
			}
		})
	}
}

// covers: spec 0008 AC-10
func TestFindSavedWords_SkipsQueries(t *testing.T) {
	errDatabase := errors.New("connection refused")
	word := []DictionaryWord{{EntryID: 1}}

	for _, tt := range []struct {
		name          string
		words         []DictionaryWord
		decksErr      error
		wantDeckCalls int
	}{
		{"without words", nil, nil, 0},
		{"without decks", word, nil, 1},
		{"when the decks fail", word, errDatabase, 1},
	} {
		t.Run(tt.name, func(t *testing.T) {
			deckCalls := 0
			decks := &MockDeckAccess{OwnedDeckIDsFn: func(context.Context, uuid.UUID) ([]uuid.UUID, error) {
				deckCalls++
				return nil, tt.decksErr
			}}
			repo := &MockCardRepository{}

			got, err := newCardService(repo, decks).FindSavedWords(context.Background(), uuid.New(), tt.words)

			if len(got) != 0 || !errors.Is(err, tt.decksErr) {
				t.Errorf("got %v, %v, want nothing and %v", got, err, tt.decksErr)
			}
			if deckCalls != tt.wantDeckCalls || repo.ListCalls != 0 {
				t.Errorf("got %d deck and %d card queries, want %d and 0", deckCalls, repo.ListCalls, tt.wantDeckCalls)
			}
		})
	}
}

// covers: spec 0008 AC-10. "You don't have this word" would be a wrong answer.
func TestFindSavedWords_CardFailureIsPassedThrough(t *testing.T) {
	errDatabase := errors.New("connection refused")
	decks := &MockDeckAccess{OwnedDeckIDsFn: func(context.Context, uuid.UUID) ([]uuid.UUID, error) {
		return []uuid.UUID{uuid.New()}, nil
	}}
	repo := &MockCardRepository{ListForWordsFn: func(context.Context, []uuid.UUID, []int32, []string) ([]*domain.Card, error) {
		return nil, errDatabase
	}}

	got, err := newCardService(repo, decks).FindSavedWords(context.Background(), uuid.New(), []DictionaryWord{{EntryID: 1}})

	if got != nil || !errors.Is(err, errDatabase) {
		t.Errorf("got %v, %v, want nothing and %v", got, err, errDatabase)
	}
}
