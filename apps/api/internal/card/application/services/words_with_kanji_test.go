package services

import (
	"context"
	"errors"
	"reflect"
	"slices"
	"testing"

	"github.com/JosePintos/tora/apps/api/internal/card/domain"
	"github.com/google/uuid"
)

func decksOf(t *testing.T, owner uuid.UUID, decks ...uuid.UUID) *MockDeckAccess {
	return &MockDeckAccess{OwnedDeckIDsFn: func(_ context.Context, userID uuid.UUID) ([]uuid.UUID, error) {
		if userID != owner {
			t.Errorf("asked for the decks of %v, want %v", userID, owner)
		}
		return decks, nil
	}}
}

// covers: spec 0013 AC-2, AC-10, AC-15, AC-18
func TestWordsWithKanji(t *testing.T) {
	owner, deck := uuid.New(), uuid.New()
	for _, tt := range []struct {
		stored, want int
		wantMore     bool
	}{{0, 0, false}, {1, 1, false}, {200, 200, false}, {201, 200, true}} {
		var cards []*domain.Card
		for range tt.stored {
			cards = append(cards, &domain.Card{ID: uuid.New(), DeckID: deck, Front: "世間"})
		}
		readings := 0
		service := newCardService(&MockCardRepository{
			ListWithKanjiFn: func(deckIDs []uuid.UUID, kanji string, limit int) ([]*domain.Card, error) {
				if !slices.Equal(deckIDs, []uuid.UUID{deck}) || kanji != "間" || limit != 201 {
					t.Errorf("asked for %d cards with %s in %v", limit, kanji, deckIDs)
				}
				return cards, nil
			},
			ListReadingsOfKanjiFn: func(cardIDs []uuid.UUID, kanji string) (map[uuid.UUID][]string, error) {
				readings++
				if len(cardIDs) != tt.want || kanji != "間" {
					t.Errorf("asked how %s sounds in %d cards, want %d", kanji, len(cardIDs), tt.want)
				}
				return map[uuid.UUID][]string{cards[0].ID: {"けん"}}, nil
			},
		}, decksOf(t, owner, deck))

		words, hasMore, err := service.WordsWithKanji(context.Background(), owner, "間")
		if err != nil || len(words) != tt.want || hasMore != tt.wantMore {
			t.Fatalf("%d cards: got %d words, more = %v, %v", tt.stored, len(words), hasMore, err)
		}
		if tt.want > 0 && (readings != 1 || words[0].Card != cards[0] || !slices.Equal(words[0].Sounds, []string{"けん"})) {
			t.Errorf("%d cards: got %+v first after %d reads of the sounds", tt.stored, words[0], readings)
		}
	}
}

// covers: spec 0013 AC-11, AC-15
func TestKanjiInUse(t *testing.T) {
	owner, deck := uuid.New(), uuid.New()
	learner := map[string]domain.LearnerKanji{"水": {}}
	repository := &MockCardRepository{
		ListWordFrontsFn: func(deckIDs []uuid.UUID) ([]string, error) {
			if !slices.Equal(deckIDs, []uuid.UUID{deck}) {
				t.Errorf("read the cards of %v, want %v", deckIDs, deck)
			}
			return []string{"世間", "時間"}, nil
		},
		ListAllLearnerKanjiFn: func(userID uuid.UUID) (map[string]domain.LearnerKanji, error) {
			if userID != owner {
				t.Errorf("asked for the kanji of %v, want %v", userID, owner)
			}
			return learner, nil
		},
	}
	counts, got, err := newCardService(repository, decksOf(t, owner, deck)).KanjiInUse(context.Background(), owner)
	want := []domain.KanjiCount{{Kanji: "世", Words: 1}, {Kanji: "間", Words: 2}, {Kanji: "時", Words: 1}}
	if err != nil || !slices.Equal(counts, want) || !reflect.DeepEqual(got, learner) {
		t.Errorf("KanjiInUse() = %v, %v, %v", counts, got, err)
	}

	// A kanji that you know stays after your last deck is gone.
	repository.ListWordFrontsFn = nil
	counts, got, err = newCardService(repository, decksOf(t, owner)).KanjiInUse(context.Background(), owner)
	if err != nil || len(counts) != 0 || !reflect.DeepEqual(got, learner) {
		t.Errorf("without decks: %v, %v, %v, want only %v", counts, got, err, learner)
	}
}

// covers: spec 0013 AC-15
func TestWordsWithKanji_WithoutDecks(t *testing.T) {
	owner := uuid.New()
	// The repository has no functions, so any read would panic.
	words, hasMore, err := newCardService(&MockCardRepository{}, decksOf(t, owner)).WordsWithKanji(context.Background(), owner, "間")
	if err != nil || len(words) != 0 || hasMore {
		t.Errorf("WordsWithKanji() = %v, %v, %v, want nothing", words, hasMore, err)
	}
}

// A failed read must not look like a learner without words.
func TestKanjiReads_FailuresArePassedThrough(t *testing.T) {
	owner, errDatabase := uuid.New(), errors.New("connection refused")
	one := []*domain.Card{{ID: uuid.New()}}
	for name, repository := range map[string]*MockCardRepository{
		"words": {
			ListWithKanjiFn:  func([]uuid.UUID, string, int) ([]*domain.Card, error) { return nil, errDatabase },
			ListWordFrontsFn: func([]uuid.UUID) ([]string, error) { return nil, errDatabase },
		},
		"what comes after": {
			ListWithKanjiFn:       func([]uuid.UUID, string, int) ([]*domain.Card, error) { return one, nil },
			ListReadingsOfKanjiFn: func([]uuid.UUID, string) (map[uuid.UUID][]string, error) { return nil, errDatabase },
			ListWordFrontsFn:      func([]uuid.UUID) ([]string, error) { return nil, nil },
			ListAllLearnerKanjiFn: func(uuid.UUID) (map[string]domain.LearnerKanji, error) { return nil, errDatabase },
		},
	} {
		t.Run(name, func(t *testing.T) {
			service := newCardService(repository, decksOf(t, owner, uuid.New()))
			if _, _, err := service.WordsWithKanji(context.Background(), owner, "間"); !errors.Is(err, errDatabase) {
				t.Errorf("WordsWithKanji() error = %v, want %v", err, errDatabase)
			}
			if _, _, err := service.KanjiInUse(context.Background(), owner); !errors.Is(err, errDatabase) {
				t.Errorf("KanjiInUse() error = %v, want %v", err, errDatabase)
			}
		})
	}
}

// covers: spec 0013 AC-3, AC-4
func TestWordsWithKanji_EachWordKeepsItsOwnSounds(t *testing.T) {
	owner := uuid.New()
	saved, typed, twice := &domain.Card{ID: uuid.New()}, &domain.Card{ID: uuid.New()}, &domain.Card{ID: uuid.New()}
	service := newCardService(&MockCardRepository{
		ListWithKanjiFn: func([]uuid.UUID, string, int) ([]*domain.Card, error) {
			return []*domain.Card{saved, typed, twice}, nil
		},
		ListReadingsOfKanjiFn: func([]uuid.UUID, string) (map[uuid.UUID][]string, error) {
			return map[uuid.UUID][]string{twice.ID: {"にち", "び"}, saved.ID: {"ひ"}}, nil
		},
	}, decksOf(t, owner, uuid.New()))

	got, _, err := service.WordsWithKanji(context.Background(), owner, "日")
	want := []WordWithKanji{{Card: saved, Sounds: []string{"ひ"}}, {Card: typed}, {Card: twice, Sounds: []string{"にち", "び"}}}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("WordsWithKanji() = %+v, %v, want %+v", got, err, want)
	}
}
