package services

import (
	"context"
	"errors"
	"maps"
	"reflect"
	"testing"

	"github.com/JosePintos/tora/apps/api/internal/card/application/commands"
	"github.com/JosePintos/tora/apps/api/internal/card/application/ports"
	"github.com/JosePintos/tora/apps/api/internal/card/domain"
	"github.com/google/uuid"
)

// covers: spec 0010 AC-8, AC-10
func TestCreate_WithKanji(t *testing.T) {
	owner, deckID, entryID := uuid.New(), uuid.New(), int32(1)
	learnSe := []domain.KanjiInput{{Kanji: "世", Readings: []string{"せ"}, Choice: domain.KanjiChoiceLearn, Meaning: "world"}}

	for _, tt := range []struct {
		name    string
		user    uuid.UUID
		entryID *int32
		kanji   []domain.KanjiInput
		wantErr error
	}{
		{"saved", owner, &entryID, learnSe, nil},
		{"without an entry", owner, nil, learnSe, domain.ErrKanjiWithoutEntry},
		{"another user's deck", uuid.New(), &entryID, learnSe, ports.ErrDeckNotFound},
	} {
		t.Run(tt.name, func(t *testing.T) {
			repository := &MockCardRepository{}

			card, err := newCardService(repository, ownedBy(owner, deckID)).Create(context.Background(), commands.CreateCardCommand{
				UserID: tt.user, DeckID: deckID, Front: "世間", Back: "society", DictionaryEntryID: tt.entryID, Kanji: tt.kanji,
			})

			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Create() error = %v, want %v", err, tt.wantErr)
			}
			if tt.wantErr != nil {
				if repository.CreateCalls != 0 {
					t.Error("a refused card was saved")
				}
				return
			}
			kanji := repository.CreatedKanji
			if kanji.UserID != owner || len(kanji.Chosen) != 1 || kanji.Chosen[0].Card.DeckID != deckID {
				t.Errorf("got %+v, want one card of the owner", kanji)
			}
			if card.Front != "世間" || !card.CreatedAt.Equal(created) || !kanji.Chosen[0].Card.CreatedAt.Before(created) {
				t.Errorf("got the word %+v and the kanji %+v", card, kanji.Chosen[0].Card)
			}
		})
	}
}

// covers: spec 0010 AC-16
func TestKanjiStatuses(t *testing.T) {
	user := uuid.New()
	calls := 0
	service := newCardService(&MockCardRepository{
		ListKanjiStatusesFn: func(_ context.Context, userID uuid.UUID, _ []string) (map[string]domain.KanjiStatus, error) {
			calls++
			if userID != user {
				t.Errorf("asked for user %v, want %v", userID, user)
			}
			return map[string]domain.KanjiStatus{"世": domain.KanjiHasCard}, nil
		},
	}, nil)

	got, err := service.KanjiStatuses(context.Background(), user, []string{"世", "間"})
	want := map[string]domain.KanjiStatus{"世": domain.KanjiHasCard, "間": domain.KanjiNew}
	if err != nil || !maps.Equal(got, want) {
		t.Errorf("KanjiStatuses() = %v, %v, want %v", got, err, want)
	}

	if got, err := service.KanjiStatuses(context.Background(), user, nil); err != nil || len(got) != 0 || calls != 1 {
		t.Errorf("without kanji: %v, %v after %d calls, want nothing and no call", got, err, calls)
	}
}

// covers: spec 0010 AC-10. Like every other bad input, it is refused before the
// deck is even looked at.
func TestCreate_BadKanjiIsRefusedFirst(t *testing.T) {
	entryID := int32(1)
	access := &MockDeckAccess{EnsureOwnsDeckFn: func(context.Context, uuid.UUID, uuid.UUID) error {
		t.Error("the deck was checked")
		return nil
	}}
	repository := &MockCardRepository{}

	_, err := newCardService(repository, access).Create(context.Background(), commands.CreateCardCommand{
		UserID: uuid.New(), DeckID: uuid.New(), Front: "世間", Back: "society", DictionaryEntryID: &entryID,
		Kanji: []domain.KanjiInput{{Kanji: "世", Readings: []string{"abc"}}},
	})

	if !errors.Is(err, domain.ErrCardReadingNotKana) || repository.CreateCalls != 0 {
		t.Errorf("error = %v after %d saves, want %v and none", err, repository.CreateCalls, domain.ErrCardReadingNotKana)
	}
}

// covers: spec 0010 AC-8
func TestCreate_KanjiOfAMissingEntry(t *testing.T) {
	owner, deckID, entryID := uuid.New(), uuid.New(), int32(1)
	repository := &MockCardRepository{}
	dictionary := &MockDictionaryAccess{EnsureEntryExistsFn: func(context.Context, int32) error { return ports.ErrEntryNotFound }}

	_, err := NewCardService(repository, ownedBy(owner, deckID), dictionary, fixedClock{}).Create(context.Background(), commands.CreateCardCommand{
		UserID: owner, DeckID: deckID, Front: "世間", Back: "society", DictionaryEntryID: &entryID,
		Kanji: []domain.KanjiInput{{Kanji: "世", Readings: []string{"せ"}, Choice: domain.KanjiChoiceKnown}},
	})

	if !errors.Is(err, ports.ErrEntryNotFound) || repository.CreateCalls != 0 {
		t.Errorf("error = %v after %d saves, want %v and none", err, repository.CreateCalls, ports.ErrEntryNotFound)
	}
}

// covers: spec 0010 AC-14
func TestUpdate_KanjiCard(t *testing.T) {
	owner, deckID, reading := uuid.New(), uuid.New(), "よ"
	for _, tt := range []struct {
		name, front string
		wantErr     error
		wantUpdates int
	}{
		{"the same front", "世", nil, 1},
		{"another front", "界", domain.ErrKanjiFront, 0},
	} {
		t.Run(tt.name, func(t *testing.T) {
			stored, repository := storedCard(t, deckID)
			stored.Front, stored.Reading, stored.KanjiWord = "世", "せ", "世間"
			repository.UpdateFn = func(_ context.Context, card *domain.Card, _ ports.Keep) (*domain.Card, error) { return card, nil }

			card, err := newCardService(repository, ownedBy(owner, deckID)).Update(context.Background(), commands.UpdateCardCommand{
				UserID: owner, CardID: stored.ID, Front: tt.front, Back: "generation", Reading: &reading,
			})

			if !errors.Is(err, tt.wantErr) || repository.UpdateCalls != tt.wantUpdates {
				t.Fatalf("error = %v after %d updates, want %v after %d", err, repository.UpdateCalls, tt.wantErr, tt.wantUpdates)
			}
			if err == nil && (card.Back != "generation" || card.Reading != "よ" || card.KanjiWord != "世間") {
				t.Errorf("got %+v, want the new back and reading, still in 世間", card)
			}
		})
	}
}

func TestKanjiStatuses_FailureIsPassedThrough(t *testing.T) {
	errDatabase := errors.New("connection refused")
	service := newCardService(&MockCardRepository{
		ListKanjiStatusesFn: func(context.Context, uuid.UUID, []string) (map[string]domain.KanjiStatus, error) {
			return nil, errDatabase
		},
	}, nil)
	// Without the error, every kanji would look new.
	if got, err := service.KanjiStatuses(context.Background(), uuid.New(), []string{"世"}); got != nil || !errors.Is(err, errDatabase) {
		t.Errorf("KanjiStatuses() = %v, %v, want %v", got, err, errDatabase)
	}
}

// covers: spec 0012 AC-6, AC-15
func TestLearnerKanji(t *testing.T) {
	user, cardID, calls := uuid.New(), uuid.New(), 0
	errDatabase := errors.New("connection refused")
	var fail error
	service := newCardService(&MockCardRepository{
		ListLearnerKanjiFn: func(_ context.Context, userID uuid.UUID, _ []string) (map[string]domain.LearnerKanji, error) {
			calls++
			if userID != user {
				t.Errorf("asked for user %v, want %v", userID, user)
			}
			if fail != nil {
				return nil, fail
			}
			return map[string]domain.LearnerKanji{"世": {CardID: &cardID}, "間": {}}, nil
		},
	}, nil)

	if got, err := service.LearnerKanji(context.Background(), user, nil); err != nil || len(got) != 0 || calls != 0 {
		t.Errorf("without kanji: %v, %v after %d calls, want nothing and no call", got, err, calls)
	}
	want := map[string]domain.LearnerKanji{"世": {CardID: &cardID}, "間": {}}
	if got, err := service.LearnerKanji(context.Background(), user, []string{"世", "間", "界"}); err != nil || !maps.Equal(got, want) {
		t.Errorf("LearnerKanji() = %v, %v, want %v", got, err, want)
	}
	fail = errDatabase
	if _, err := service.LearnerKanji(context.Background(), user, []string{"世"}); !errors.Is(err, errDatabase) {
		t.Errorf("LearnerKanji() = %v, want %v", err, errDatabase)
	}
}

// covers: spec 0011 AC-4, AC-15
func TestGetOwnedWithKanji(t *testing.T) {
	owner, deckID, cardID := uuid.New(), uuid.New(), uuid.New()
	want := []domain.KanjiReading{{Position: 0, Kanji: "世", Reading: "せ"}}
	calls := 0
	service := newCardService(&MockCardRepository{
		GetByIDFn: func(context.Context, uuid.UUID) (*domain.Card, error) {
			return &domain.Card{ID: cardID, DeckID: deckID, Front: "世"}, nil
		},
		ListKanjiReadingsFn: func(_ context.Context, id uuid.UUID) ([]domain.KanjiReading, error) {
			calls++
			if id != cardID {
				t.Errorf("asked for card %v, want %v", id, cardID)
			}
			return want, nil
		},
	}, ownedBy(owner, deckID))

	if _, _, err := service.GetOwnedWithKanji(context.Background(), uuid.New(), cardID); !errors.Is(err, ErrCardNotFound) || calls != 0 {
		t.Errorf("another user: %v after %d reads, want %v before any", err, calls, ErrCardNotFound)
	}
	card, got, err := service.GetOwnedWithKanji(context.Background(), owner, cardID)
	if err != nil || card.ID != cardID || !reflect.DeepEqual(got, want) {
		t.Errorf("GetOwnedWithKanji() = %+v, %v, %v", card, got, err)
	}
}

func TestGetOwnedWithKanji_Failure(t *testing.T) {
	owner, deckID, errDatabase := uuid.New(), uuid.New(), errors.New("connection refused")
	service := newCardService(&MockCardRepository{
		GetByIDFn: func(context.Context, uuid.UUID) (*domain.Card, error) {
			return &domain.Card{DeckID: deckID, Front: "世"}, nil
		},
		ListKanjiReadingsFn: func(context.Context, uuid.UUID) ([]domain.KanjiReading, error) { return nil, errDatabase },
	}, ownedBy(owner, deckID))

	card, readings, err := service.GetOwnedWithKanji(context.Background(), owner, uuid.New())
	if card != nil || readings != nil || !errors.Is(err, errDatabase) {
		t.Errorf("GetOwnedWithKanji() = %+v, %v, %v, want only %v", card, readings, err, errDatabase)
	}
}
