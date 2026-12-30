package services

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/JosePintos/tora/apps/api/internal/card/application/commands"
	"github.com/JosePintos/tora/apps/api/internal/card/application/ports"
	"github.com/JosePintos/tora/apps/api/internal/card/domain"
	"github.com/google/uuid"
)

// created is when the cards of these tests were made.
var created = time.Date(2026, time.December, 28, 9, 0, 0, 0, time.UTC)

type fixedClock struct{}

func (fixedClock) Now() time.Time { return created }

type MockCardRepository struct {
	CreateFn            func(context.Context, *domain.Card, *uuid.UUID) (*domain.Card, error)
	ListByDeckFn        func(context.Context, uuid.UUID) ([]*domain.Card, error)
	GetByIDFn           func(context.Context, uuid.UUID) (*domain.Card, error)
	ListByDecksFn       func(context.Context, []uuid.UUID) ([]*domain.Card, error)
	ListByIDsFn         func(context.Context, []uuid.UUID) ([]*domain.Card, error)
	CountByDecksFn      func(context.Context, []uuid.UUID) (map[uuid.UUID]int, error)
	UpdateFn            func(context.Context, *domain.Card, ports.Keep) (*domain.Card, error)
	DeleteFn            func(context.Context, uuid.UUID) (bool, error)
	ListForWordsFn      func(ctx context.Context, deckIDs []uuid.UUID, entryIDs []int32, fronts []string) ([]*domain.Card, error)
	CountByEntryFn      func(context.Context) (map[int32]int, error)
	ListKanjiStatusesFn func(ctx context.Context, userID uuid.UUID, kanji []string) (map[string]domain.KanjiStatus, error)
	ListLearnerKanjiFn  func(ctx context.Context, userID uuid.UUID, kanji []string) (map[string]domain.LearnerKanji, error)
	ListKanjiReadingsFn func(ctx context.Context, cardID uuid.UUID) ([]domain.KanjiReading, error)

	ListAllLearnerKanjiFn func(userID uuid.UUID) (map[string]domain.LearnerKanji, error)
	ListWithKanjiFn       func(deckIDs []uuid.UUID, kanji string, limit int) ([]*domain.Card, error)
	ListReadingsOfKanjiFn func(cardIDs []uuid.UUID, kanji string) (map[uuid.UUID][]string, error)
	ListWordFrontsFn      func(deckIDs []uuid.UUID) ([]string, error)
	// CreatedKanji is what the last Create got with its card.
	CreatedKanji domain.WordKanji
	CreateCalls  int
	ListCalls    int
	UpdateCalls  int
	DeleteCalls  int
}

func (m *MockCardRepository) Update(ctx context.Context, card *domain.Card, keep ports.Keep) (*domain.Card, error) {
	m.UpdateCalls++
	if m.UpdateFn != nil {
		return m.UpdateFn(ctx, card, keep)
	}
	return card, nil
}

func (m *MockCardRepository) Delete(ctx context.Context, id uuid.UUID) (bool, error) {
	m.DeleteCalls++
	if m.DeleteFn != nil {
		return m.DeleteFn(ctx, id)
	}
	return true, nil
}

func (m *MockCardRepository) Create(ctx context.Context, card *domain.Card, requestID *uuid.UUID, kanji domain.WordKanji) (*domain.Card, error) {
	m.CreateCalls++
	m.CreatedKanji = kanji
	if m.CreateFn != nil {
		return m.CreateFn(ctx, card, requestID)
	}
	return card, nil
}

func (m *MockCardRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Card, error) {
	if m.GetByIDFn != nil {
		return m.GetByIDFn(ctx, id)
	}
	return nil, nil
}

func (m *MockCardRepository) ListByDeck(ctx context.Context, deckID uuid.UUID) ([]*domain.Card, error) {
	m.ListCalls++
	if m.ListByDeckFn != nil {
		return m.ListByDeckFn(ctx, deckID)
	}
	return nil, nil
}

func (m *MockCardRepository) ListByDecks(ctx context.Context, deckIDs []uuid.UUID) ([]*domain.Card, error) {
	m.ListCalls++
	if m.ListByDecksFn != nil {
		return m.ListByDecksFn(ctx, deckIDs)
	}
	return nil, nil
}

func (m *MockCardRepository) CountByDecks(ctx context.Context, deckIDs []uuid.UUID) (map[uuid.UUID]int, error) {
	m.ListCalls++
	if m.CountByDecksFn != nil {
		return m.CountByDecksFn(ctx, deckIDs)
	}
	return nil, nil
}

func (m *MockCardRepository) CountByEntry(ctx context.Context) (map[int32]int, error) {
	if m.CountByEntryFn != nil {
		return m.CountByEntryFn(ctx)
	}
	return nil, nil
}

func (m *MockCardRepository) ListForWords(ctx context.Context, deckIDs []uuid.UUID, entryIDs []int32, fronts []string) ([]*domain.Card, error) {
	m.ListCalls++
	if m.ListForWordsFn != nil {
		return m.ListForWordsFn(ctx, deckIDs, entryIDs, fronts)
	}
	return nil, nil
}

func (m *MockCardRepository) ListByIDs(ctx context.Context, ids []uuid.UUID) ([]*domain.Card, error) {
	m.ListCalls++
	if m.ListByIDsFn != nil {
		return m.ListByIDsFn(ctx, ids)
	}
	return nil, nil
}

func (m *MockCardRepository) ListKanjiStatuses(ctx context.Context, userID uuid.UUID, kanji []string) (map[string]domain.KanjiStatus, error) {
	if m.ListKanjiStatusesFn != nil {
		return m.ListKanjiStatusesFn(ctx, userID, kanji)
	}
	return nil, nil
}

func (m *MockCardRepository) ListLearnerKanji(ctx context.Context, userID uuid.UUID, kanji []string) (map[string]domain.LearnerKanji, error) {
	if m.ListLearnerKanjiFn != nil {
		return m.ListLearnerKanjiFn(ctx, userID, kanji)
	}
	return nil, nil
}

func (m *MockCardRepository) ListAllLearnerKanji(_ context.Context, userID uuid.UUID) (map[string]domain.LearnerKanji, error) {
	return m.ListAllLearnerKanjiFn(userID)
}

func (m *MockCardRepository) ListWithKanji(_ context.Context, deckIDs []uuid.UUID, kanji string, limit int) ([]*domain.Card, error) {
	return m.ListWithKanjiFn(deckIDs, kanji, limit)
}

func (m *MockCardRepository) ListReadingsOfKanji(_ context.Context, cardIDs []uuid.UUID, kanji string) (map[uuid.UUID][]string, error) {
	return m.ListReadingsOfKanjiFn(cardIDs, kanji)
}

func (m *MockCardRepository) ListWordFronts(_ context.Context, deckIDs []uuid.UUID) ([]string, error) {
	return m.ListWordFrontsFn(deckIDs)
}

func (m *MockCardRepository) ListKanjiReadings(ctx context.Context, cardID uuid.UUID) ([]domain.KanjiReading, error) {
	if m.ListKanjiReadingsFn != nil {
		return m.ListKanjiReadingsFn(ctx, cardID)
	}
	return nil, nil
}

// MockDictionaryAccess has every entry, unless a test says otherwise.
type MockDictionaryAccess struct {
	EnsureEntryExistsFn func(ctx context.Context, id int32) error
	MissingEntriesFn    func(ctx context.Context, ids []int32) ([]int32, error)
}

func (m *MockDictionaryAccess) EnsureEntryExists(ctx context.Context, id int32) error {
	if m.EnsureEntryExistsFn != nil {
		return m.EnsureEntryExistsFn(ctx, id)
	}
	return nil
}

func (m *MockDictionaryAccess) MissingEntries(ctx context.Context, ids []int32) ([]int32, error) {
	if m.MissingEntriesFn != nil {
		return m.MissingEntriesFn(ctx, ids)
	}
	return nil, nil
}

// newCardService is for the tests that don't care about the dictionary.
func newCardService(repository ports.CardRepository, decks ports.DeckAccess) *CardService {
	return NewCardService(repository, decks, &MockDictionaryAccess{}, fixedClock{})
}

// MockDeckAccess grants access only to the (owner, deck) pair it was built with.
type MockDeckAccess struct {
	EnsureOwnsDeckFn  func(ctx context.Context, userID, deckID uuid.UUID) error
	EnsureOwnsDecksFn func(ctx context.Context, userID uuid.UUID, deckIDs []uuid.UUID) error
	OwnedDeckIDsFn    func(ctx context.Context, userID uuid.UUID) ([]uuid.UUID, error)
}

func (m *MockDeckAccess) OwnedDeckIDs(ctx context.Context, userID uuid.UUID) ([]uuid.UUID, error) {
	if m.OwnedDeckIDsFn != nil {
		return m.OwnedDeckIDsFn(ctx, userID)
	}
	return nil, nil
}

func (m *MockDeckAccess) EnsureOwnsDecks(ctx context.Context, userID uuid.UUID, deckIDs []uuid.UUID) error {
	if m.EnsureOwnsDecksFn != nil {
		return m.EnsureOwnsDecksFn(ctx, userID, deckIDs)
	}
	return nil
}

func (m *MockDeckAccess) EnsureOwnsDeck(ctx context.Context, userID, deckID uuid.UUID) error {
	if m.EnsureOwnsDeckFn != nil {
		return m.EnsureOwnsDeckFn(ctx, userID, deckID)
	}
	return nil
}

func ownedBy(owner uuid.UUID, decks ...uuid.UUID) *MockDeckAccess {
	owns := func(userID, deckID uuid.UUID) bool {
		if userID != owner {
			return false
		}
		for _, d := range decks {
			if d == deckID {
				return true
			}
		}
		return false
	}
	return &MockDeckAccess{
		EnsureOwnsDeckFn: func(_ context.Context, userID, deckID uuid.UUID) error {
			if !owns(userID, deckID) {
				return ports.ErrDeckNotFound
			}
			return nil
		},
		EnsureOwnsDecksFn: func(_ context.Context, userID uuid.UUID, deckIDs []uuid.UUID) error {
			for _, id := range deckIDs {
				if !owns(userID, id) {
					return ports.ErrDeckNotFound
				}
			}
			return nil
		},
	}
}

func TestCreateCard_Success(t *testing.T) {
	owner, deckID := uuid.New(), uuid.New()

	var saved *domain.Card
	repo := &MockCardRepository{CreateFn: func(_ context.Context, card *domain.Card, requestID *uuid.UUID) (*domain.Card, error) {
		if requestID != nil {
			t.Errorf("expected no request ID, got %v", requestID)
		}
		saved = card
		return card, nil
	}}

	card, err := newCardService(repo, ownedBy(owner, deckID)).Create(context.Background(), commands.CreateCardCommand{
		UserID: owner,
		DeckID: deckID,
		Front:  "  猫 ",
		Back:   "cat",
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if saved == nil || saved != card {
		t.Fatal("expected the returned card to be the one saved")
	}
	if card.DeckID != deckID {
		t.Fatalf("expected deck %v, got %v", deckID, card.DeckID)
	}
	if card.Front != "猫" {
		t.Fatalf("expected trimmed front %q, got %q", "猫", card.Front)
	}
}

// covers: spec 0006 AC-6. Returning the card the service built would answer with
// an ID that was never stored.
func TestCreateCard_RepeatReturnsTheStoredCard(t *testing.T) {
	owner, deckID, requestID := uuid.New(), uuid.New(), uuid.New()
	first, err := domain.NewCard(deckID, "猫", "cat", created)
	if err != nil {
		t.Fatalf("failed to build card: %v", err)
	}
	var sent *uuid.UUID
	repo := &MockCardRepository{CreateFn: func(_ context.Context, _ *domain.Card, id *uuid.UUID) (*domain.Card, error) {
		sent = id
		return first, nil
	}}

	card, err := newCardService(repo, ownedBy(owner, deckID)).Create(context.Background(), commands.CreateCardCommand{
		UserID: owner, DeckID: deckID, Front: "猫", Back: "cat", RequestID: &requestID,
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if card != first {
		t.Fatalf("expected the stored card %+v, got %+v", first, card)
	}
	if sent == nil || *sent != requestID {
		t.Fatalf("expected request ID %v to reach the repository, got %v", requestID, sent)
	}
}

func TestCreateCard_DeckNotOwned(t *testing.T) {
	owner, deckID := uuid.New(), uuid.New()
	repo := &MockCardRepository{}

	_, err := newCardService(repo, ownedBy(owner, deckID)).Create(context.Background(), commands.CreateCardCommand{
		UserID: uuid.New(), // someone else
		DeckID: deckID,
		Front:  "猫",
		Back:   "cat",
	})
	if !errors.Is(err, ports.ErrDeckNotFound) {
		t.Fatalf("expected ErrDeckNotFound, got %v", err)
	}
	if repo.CreateCalls != 0 {
		t.Fatalf("expected no card to be saved, got %d Create calls", repo.CreateCalls)
	}
}

func TestCreateCard_InvalidInputIsRejectedBeforeOwnershipCheck(t *testing.T) {
	access := &MockDeckAccess{EnsureOwnsDeckFn: func(context.Context, uuid.UUID, uuid.UUID) error {
		t.Fatal("ownership must not be checked for invalid input")
		return nil
	}}
	repo := &MockCardRepository{}

	_, err := newCardService(repo, access).Create(context.Background(), commands.CreateCardCommand{
		UserID: uuid.New(),
		DeckID: uuid.New(),
		Front:  "   ",
		Back:   "cat",
	})
	if !errors.Is(err, domain.ErrEmptyCardFront) {
		t.Fatalf("expected ErrEmptyCardFront, got %v", err)
	}
	if repo.CreateCalls != 0 {
		t.Fatalf("expected no card to be saved, got %d Create calls", repo.CreateCalls)
	}
}

func TestCreateCard_RepositoryError(t *testing.T) {
	owner, deckID := uuid.New(), uuid.New()
	errDatabase := errors.New("connection refused")
	repo := &MockCardRepository{CreateFn: func(context.Context, *domain.Card, *uuid.UUID) (*domain.Card, error) {
		return nil, errDatabase
	}}

	_, err := newCardService(repo, ownedBy(owner, deckID)).Create(context.Background(), commands.CreateCardCommand{
		UserID: owner, DeckID: deckID, Front: "猫", Back: "cat",
	})
	if !errors.Is(err, errDatabase) {
		t.Fatalf("expected the repository error, got %v", err)
	}
}

func TestListByDeck_Success(t *testing.T) {
	owner, deckID := uuid.New(), uuid.New()
	card, err := domain.NewCard(deckID, "猫", "cat", created)
	if err != nil {
		t.Fatalf("failed to build card: %v", err)
	}

	var queriedDeck uuid.UUID
	repo := &MockCardRepository{ListByDeckFn: func(_ context.Context, id uuid.UUID) ([]*domain.Card, error) {
		queriedDeck = id
		return []*domain.Card{card}, nil
	}}

	cards, err := newCardService(repo, ownedBy(owner, deckID)).ListByDeck(context.Background(), owner, deckID)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(cards) != 1 || cards[0] != card {
		t.Fatalf("expected the repository's cards, got %v", cards)
	}
	if queriedDeck != deckID {
		t.Fatalf("expected cards of deck %v, got %v", deckID, queriedDeck)
	}
}

func TestListByDeck_DeckNotOwned(t *testing.T) {
	owner, deckID := uuid.New(), uuid.New()
	repo := &MockCardRepository{}

	_, err := newCardService(repo, ownedBy(owner, deckID)).ListByDeck(context.Background(), uuid.New(), deckID)
	if !errors.Is(err, ports.ErrDeckNotFound) {
		t.Fatalf("expected ErrDeckNotFound, got %v", err)
	}
	if repo.ListCalls != 0 {
		t.Fatalf("expected the repository not to be queried, got %d calls", repo.ListCalls)
	}
}

func TestListByDecks_GroupsCardsAndIncludesEmptyDecks(t *testing.T) {
	owner, deckA, deckB, emptyDeck := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	newCard := func(deckID uuid.UUID, front string) *domain.Card {
		card, err := domain.NewCard(deckID, front, "back", created)
		if err != nil {
			t.Fatalf("failed to build card: %v", err)
		}
		return card
	}
	a1, b1, a2 := newCard(deckA, "a1"), newCard(deckB, "b1"), newCard(deckA, "a2")

	var queried []uuid.UUID
	repo := &MockCardRepository{ListByDecksFn: func(_ context.Context, ids []uuid.UUID) ([]*domain.Card, error) {
		queried = ids
		return []*domain.Card{a1, a2, b1}, nil
	}}

	got, err := newCardService(repo, ownedBy(owner, deckA, deckB, emptyDeck)).
		ListByDecks(context.Background(), owner, []uuid.UUID{deckA, deckB, emptyDeck})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if repo.ListCalls != 1 || len(queried) != 3 {
		t.Fatalf("expected one repository call with 3 decks, got %d calls with %v", repo.ListCalls, queried)
	}
	if len(got[deckA]) != 2 || got[deckA][0] != a1 || got[deckA][1] != a2 {
		t.Fatalf("expected deck A's cards in repository order, got %v", got[deckA])
	}
	if len(got[deckB]) != 1 || got[deckB][0] != b1 {
		t.Fatalf("expected deck B's card, got %v", got[deckB])
	}
	if cards, ok := got[emptyDeck]; !ok || cards == nil || len(cards) != 0 {
		t.Fatalf("expected an empty, non-nil slice for a deck without cards, got %#v (present: %v)", cards, ok)
	}
}

func TestListByDecks_OneUnownedDeckFailsTheBatch(t *testing.T) {
	owner, mine := uuid.New(), uuid.New()
	repo := &MockCardRepository{}

	_, err := newCardService(repo, ownedBy(owner, mine)).
		ListByDecks(context.Background(), owner, []uuid.UUID{mine, uuid.New()})
	if !errors.Is(err, ports.ErrDeckNotFound) {
		t.Fatalf("expected ErrDeckNotFound, got %v", err)
	}
	if repo.ListCalls != 0 {
		t.Fatalf("expected no cards to be loaded, got %d calls", repo.ListCalls)
	}
}

func TestListByDecks_EmptyInput(t *testing.T) {
	access := &MockDeckAccess{EnsureOwnsDecksFn: func(context.Context, uuid.UUID, []uuid.UUID) error {
		t.Fatal("ownership must not be checked for an empty batch")
		return nil
	}}

	got, err := newCardService(&MockCardRepository{}, access).ListByDecks(context.Background(), uuid.New(), nil)
	if err != nil || got == nil || len(got) != 0 {
		t.Fatalf("expected an empty, non-nil map, got %v, %v", got, err)
	}
}

func TestCountByDecks_IncludesEmptyDecksAsZero(t *testing.T) {
	owner, deckA, emptyDeck := uuid.New(), uuid.New(), uuid.New()

	var queried []uuid.UUID
	repo := &MockCardRepository{CountByDecksFn: func(_ context.Context, ids []uuid.UUID) (map[uuid.UUID]int, error) {
		queried = ids
		return map[uuid.UUID]int{deckA: 3}, nil // the repository leaves out decks without cards
	}}

	got, err := newCardService(repo, ownedBy(owner, deckA, emptyDeck)).
		CountByDecks(context.Background(), owner, []uuid.UUID{deckA, emptyDeck})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if repo.ListCalls != 1 || len(queried) != 2 {
		t.Fatalf("expected one repository call with 2 decks, got %d calls with %v", repo.ListCalls, queried)
	}
	if got[deckA] != 3 {
		t.Fatalf("expected 3 cards in deck A, got %d", got[deckA])
	}
	if count, ok := got[emptyDeck]; !ok || count != 0 {
		t.Fatalf("expected 0 for a deck without cards, got %d (present: %v)", count, ok)
	}
}

func TestCountByDecks_OneUnownedDeckFailsTheBatch(t *testing.T) {
	owner, mine := uuid.New(), uuid.New()
	repo := &MockCardRepository{}

	_, err := newCardService(repo, ownedBy(owner, mine)).
		CountByDecks(context.Background(), owner, []uuid.UUID{mine, uuid.New()})
	if !errors.Is(err, ports.ErrDeckNotFound) {
		t.Fatalf("expected ErrDeckNotFound, got %v", err)
	}
	if repo.ListCalls != 0 {
		t.Fatalf("expected nothing to be counted, got %d calls", repo.ListCalls)
	}
}

func TestCountByDecks_EmptyInput(t *testing.T) {
	access := &MockDeckAccess{EnsureOwnsDecksFn: func(context.Context, uuid.UUID, []uuid.UUID) error {
		t.Fatal("ownership must not be checked for an empty batch")
		return nil
	}}

	got, err := newCardService(&MockCardRepository{}, access).CountByDecks(context.Background(), uuid.New(), nil)
	if err != nil || got == nil || len(got) != 0 {
		t.Fatalf("expected an empty, non-nil map, got %v, %v", got, err)
	}
}

func TestCountByDecks_RepositoryErrorIsPassedThrough(t *testing.T) {
	owner, deckID := uuid.New(), uuid.New()
	errDatabase := errors.New("connection refused")
	repo := &MockCardRepository{CountByDecksFn: func(context.Context, []uuid.UUID) (map[uuid.UUID]int, error) {
		return nil, errDatabase
	}}

	got, err := newCardService(repo, ownedBy(owner, deckID)).
		CountByDecks(context.Background(), owner, []uuid.UUID{deckID})

	if !errors.Is(err, errDatabase) {
		t.Fatalf("expected the repository error, got %v", err)
	}
	if got != nil {
		t.Fatalf("expected no counts on failure, got %v", got)
	}
}

func TestGetOwned(t *testing.T) {
	owner, stranger, deckID := uuid.New(), uuid.New(), uuid.New()
	card, err := domain.NewCard(deckID, "猫", "cat", created)
	if err != nil {
		t.Fatalf("failed to build card: %v", err)
	}
	errDatabase := errors.New("connection refused")

	tests := []struct {
		name    string
		userID  uuid.UUID
		repo    *MockCardRepository
		access  *MockDeckAccess
		wantErr error
	}{
		{
			name:   "card in the user's deck",
			userID: owner,
			repo: &MockCardRepository{GetByIDFn: func(context.Context, uuid.UUID) (*domain.Card, error) {
				return card, nil
			}},
			access: ownedBy(owner, deckID),
		},
		{
			name:   "card in someone else's deck looks missing",
			userID: stranger,
			repo: &MockCardRepository{GetByIDFn: func(context.Context, uuid.UUID) (*domain.Card, error) {
				return card, nil
			}},
			access:  ownedBy(owner, deckID),
			wantErr: ErrCardNotFound,
		},
		{
			name:    "missing card",
			userID:  owner,
			repo:    &MockCardRepository{},
			access:  ownedBy(owner, deckID),
			wantErr: ErrCardNotFound,
		},
		{
			name:   "repository failure is not a missing card",
			userID: owner,
			repo: &MockCardRepository{GetByIDFn: func(context.Context, uuid.UUID) (*domain.Card, error) {
				return nil, errDatabase
			}},
			access:  ownedBy(owner, deckID),
			wantErr: errDatabase,
		},
		{
			name:   "deck access failure is not a missing card",
			userID: owner,
			repo: &MockCardRepository{GetByIDFn: func(context.Context, uuid.UUID) (*domain.Card, error) {
				return card, nil
			}},
			access: &MockDeckAccess{EnsureOwnsDeckFn: func(context.Context, uuid.UUID, uuid.UUID) error {
				return errDatabase
			}},
			wantErr: errDatabase,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := newCardService(tt.repo, tt.access).GetOwned(context.Background(), tt.userID, card.ID)

			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("expected %v, got %v", tt.wantErr, err)
				}
				if got != nil {
					t.Fatalf("expected no card, got %+v", got)
				}
				return
			}
			if err != nil || got != card {
				t.Fatalf("expected the card, got %+v, %v", got, err)
			}
		})
	}
}

func TestGetOwnedMany(t *testing.T) {
	owner := uuid.New()
	deckA, deckB := uuid.New(), uuid.New()
	newCard := func(deckID uuid.UUID) *domain.Card {
		card, err := domain.NewCard(deckID, "猫", "cat", created)
		if err != nil {
			t.Fatalf("failed to build card: %v", err)
		}
		return card
	}
	a1, a2, b1 := newCard(deckA), newCard(deckA), newCard(deckB)
	missing := uuid.New()

	var checkedDecks []uuid.UUID
	access := &MockDeckAccess{EnsureOwnsDecksFn: func(_ context.Context, userID uuid.UUID, deckIDs []uuid.UUID) error {
		checkedDecks = deckIDs
		for _, id := range deckIDs {
			if userID != owner || (id != deckA && id != deckB) {
				return ports.ErrDeckNotFound
			}
		}
		return nil
	}}
	repo := &MockCardRepository{ListByIDsFn: func(context.Context, []uuid.UUID) ([]*domain.Card, error) {
		return []*domain.Card{a1, a2, b1}, nil
	}}

	got, err := newCardService(repo, access).GetOwnedMany(context.Background(), owner, []uuid.UUID{a1.ID, a2.ID, b1.ID, missing})
	if err != nil {
		t.Fatalf("unexpected error %v", err)
	}
	if len(got) != 3 || got[a1.ID] != a1 || got[a2.ID] != a2 || got[b1.ID] != b1 {
		t.Fatalf("expected the 3 existing cards keyed by ID, got %v", got)
	}
	if _, ok := got[missing]; ok {
		t.Fatal("expected a missing card to be left out")
	}
	if len(checkedDecks) != 2 {
		t.Fatalf("expected each deck to be checked once, got %v", checkedDecks)
	}

	_, err = newCardService(repo, access).GetOwnedMany(context.Background(), uuid.New(), []uuid.UUID{a1.ID})
	if !errors.Is(err, ErrCardNotFound) {
		t.Fatalf("expected another user's batch to fail with ErrCardNotFound, got %v", err)
	}
}

func TestGetOwnedMany_EmptyInputAndErrors(t *testing.T) {
	repo := &MockCardRepository{}
	got, err := newCardService(repo, &MockDeckAccess{}).GetOwnedMany(context.Background(), uuid.New(), nil)
	if err != nil || len(got) != 0 || repo.ListCalls != 0 {
		t.Fatalf("expected no query for no IDs, got %v, %v, %d calls", got, err, repo.ListCalls)
	}

	errDatabase := errors.New("connection refused")
	repo = &MockCardRepository{ListByIDsFn: func(context.Context, []uuid.UUID) ([]*domain.Card, error) { return nil, errDatabase }}
	if _, err := newCardService(repo, &MockDeckAccess{}).GetOwnedMany(context.Background(), uuid.New(), []uuid.UUID{uuid.New()}); !errors.Is(err, errDatabase) {
		t.Fatalf("expected the repository error, got %v", err)
	}
}

// storedCard returns a card in deckID and a repository that holds only it.
func storedCard(t *testing.T, deckID uuid.UUID) (*domain.Card, *MockCardRepository) {
	t.Helper()
	card, err := domain.NewCard(deckID, "猫", "cat", created)
	if err != nil {
		t.Fatalf("failed to build card: %v", err)
	}
	return card, &MockCardRepository{GetByIDFn: func(_ context.Context, id uuid.UUID) (*domain.Card, error) {
		if id != card.ID {
			return nil, nil
		}
		return card, nil
	}}
}

func TestUpdateCard_Success(t *testing.T) {
	owner, deckID := uuid.New(), uuid.New()
	stored, repo := storedCard(t, deckID)
	var saved *domain.Card
	repo.UpdateFn = func(_ context.Context, card *domain.Card, _ ports.Keep) (*domain.Card, error) {
		saved = card
		return card, nil
	}

	card, err := newCardService(repo, ownedBy(owner, deckID)).Update(context.Background(), commands.UpdateCardCommand{
		UserID: owner, CardID: stored.ID, Front: " 犬 ", Back: "dog",
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if saved == nil || saved != card {
		t.Fatal("expected the returned card to be the one saved")
	}
	if card.ID != stored.ID || card.DeckID != deckID || card.Front != "犬" || card.Back != "dog" {
		t.Fatalf("unexpected card: %+v", card)
	}
}

func TestUpdateCard_InvalidInputIsRejectedBeforeLoadingTheCard(t *testing.T) {
	repo := &MockCardRepository{GetByIDFn: func(context.Context, uuid.UUID) (*domain.Card, error) {
		t.Fatal("the card must not be loaded for invalid input")
		return nil, nil
	}}

	_, err := newCardService(repo, &MockDeckAccess{}).Update(context.Background(), commands.UpdateCardCommand{
		UserID: uuid.New(), CardID: uuid.New(), Front: "猫", Back: "  ",
	})
	if !errors.Is(err, domain.ErrEmptyCardBack) {
		t.Fatalf("expected ErrEmptyCardBack, got %v", err)
	}
	if repo.UpdateCalls != 0 {
		t.Fatalf("expected nothing to be saved, got %d Update calls", repo.UpdateCalls)
	}
}

// Update and Delete share these failures, and in none of them may the write
// happen for a card the user can't reach.
func TestUpdateAndDeleteCard_Errors(t *testing.T) {
	owner, stranger, deckID := uuid.New(), uuid.New(), uuid.New()
	errDatabase := errors.New("connection refused")

	tests := []struct {
		name       string
		userID     uuid.UUID
		missing    bool // ask for a card that doesn't exist
		found      bool // what the write reports
		writeErr   error
		wantErr    error
		wantWrites int
	}{
		{"another user's card", stranger, false, true, nil, ErrCardNotFound, 0},
		{"missing card", owner, true, true, nil, ErrCardNotFound, 0},
		{"deleted between the check and the write", owner, false, false, nil, ErrCardNotFound, 1},
		{"repository failure", owner, false, false, errDatabase, errDatabase, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			card, repo := storedCard(t, deckID)
			repo.UpdateFn = func(_ context.Context, card *domain.Card, _ ports.Keep) (*domain.Card, error) {
				if !tt.found {
					return nil, tt.writeErr
				}
				return card, tt.writeErr
			}
			repo.DeleteFn = func(context.Context, uuid.UUID) (bool, error) { return tt.found, tt.writeErr }
			service := newCardService(repo, ownedBy(owner, deckID))
			cardID := card.ID
			if tt.missing {
				cardID = uuid.New()
			}

			got, err := service.Update(context.Background(), commands.UpdateCardCommand{
				UserID: tt.userID, CardID: cardID, Front: "犬", Back: "dog",
			})
			if !errors.Is(err, tt.wantErr) || got != nil {
				t.Errorf("update: expected %v and no card, got %v, %+v", tt.wantErr, err, got)
			}
			if err := service.Delete(context.Background(), tt.userID, cardID); !errors.Is(err, tt.wantErr) {
				t.Errorf("delete: expected %v, got %v", tt.wantErr, err)
			}
			if repo.UpdateCalls != tt.wantWrites || repo.DeleteCalls != tt.wantWrites {
				t.Errorf("expected %d writes each, got %d updates and %d deletes", tt.wantWrites, repo.UpdateCalls, repo.DeleteCalls)
			}
		})
	}
}

// covers: spec 0007 AC-2, AC-5
func TestCreateCard_Reading(t *testing.T) {
	owner, deckID := uuid.New(), uuid.New()
	tests := []struct {
		name    string
		reading *string
		want    string
	}{
		{"left out", nil, ""},
		{"empty", new(""), ""},
		{"only spaces", new(" 　"), ""},
		{"kana", new(" ねこ "), "ねこ"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			card, err := newCardService(&MockCardRepository{}, ownedBy(owner, deckID)).Create(context.Background(), commands.CreateCardCommand{
				UserID: owner, DeckID: deckID, Front: "猫", Back: "cat", Reading: tt.reading,
			})
			if err != nil {
				t.Fatalf("expected no error, got %v", err)
			}
			if card.Reading != tt.want {
				t.Fatalf("expected reading %q, got %q", tt.want, card.Reading)
			}
		})
	}
}

// covers: spec 0007 AC-3, AC-10. The repository decides what is kept, so the
// service must say whether the client sent a reading, and answer with the card
// that is stored.
func TestUpdateCard_Reading(t *testing.T) {
	owner, deckID := uuid.New(), uuid.New()
	tests := []struct {
		name     string
		reading  *string
		wantKeep bool
		wantSent string // only when the reading isn't kept
	}{
		{"left out", nil, true, ""},
		{"empty", new(""), false, ""},
		{"only spaces", new(" 　"), false, ""},
		{"kana", new(" いぬ "), false, "いぬ"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			loaded, repo := storedCard(t, deckID)
			if err := loaded.SetReading("ねこ"); err != nil {
				t.Fatalf("failed to set reading: %v", err)
			}
			// Another request changed the reading after the card was loaded.
			inDatabase := *loaded
			inDatabase.Reading = "にゃんこ"

			repo.UpdateFn = func(_ context.Context, card *domain.Card, keep ports.Keep) (*domain.Card, error) {
				if want := (ports.Keep{Reading: tt.wantKeep, Sentence: true}); keep != want {
					t.Errorf("keep = %+v, want %+v", keep, want)
				}
				if !keep.Reading && card.Reading != tt.wantSent {
					t.Errorf("sent reading %q, want %q", card.Reading, tt.wantSent)
				}
				return &inDatabase, nil
			}

			card, err := newCardService(repo, ownedBy(owner, deckID)).Update(context.Background(), commands.UpdateCardCommand{
				UserID: owner, CardID: loaded.ID, Front: "犬", Back: "dog", Reading: tt.reading,
			})
			if err != nil {
				t.Fatalf("expected no error, got %v", err)
			}
			if card != &inDatabase {
				t.Fatalf("expected the stored card, got %+v", card)
			}
		})
	}
}

// covers: spec 0007 AC-4
func TestCard_BadReadingIsRejectedBeforeAnythingElse(t *testing.T) {
	access := &MockDeckAccess{EnsureOwnsDeckFn: func(context.Context, uuid.UUID, uuid.UUID) error {
		t.Error("ownership must not be checked for invalid input")
		return nil
	}}
	repo := &MockCardRepository{GetByIDFn: func(context.Context, uuid.UUID) (*domain.Card, error) {
		t.Error("the card must not be loaded for invalid input")
		return nil, nil
	}}
	service := newCardService(repo, access)

	if _, err := service.Create(context.Background(), commands.CreateCardCommand{
		UserID: uuid.New(), DeckID: uuid.New(), Front: "猫", Back: "cat", Reading: new("neko"),
	}); !errors.Is(err, domain.ErrCardReadingNotKana) {
		t.Errorf("create: expected ErrCardReadingNotKana, got %v", err)
	}
	if _, err := service.Update(context.Background(), commands.UpdateCardCommand{
		UserID: uuid.New(), CardID: uuid.New(), Front: "猫", Back: "cat", Reading: new("neko"),
	}); !errors.Is(err, domain.ErrCardReadingNotKana) {
		t.Errorf("update: expected ErrCardReadingNotKana, got %v", err)
	}
	if repo.CreateCalls != 0 || repo.UpdateCalls != 0 {
		t.Errorf("expected nothing to be saved, got %d creates and %d updates", repo.CreateCalls, repo.UpdateCalls)
	}
}

func TestDeleteCard_Success(t *testing.T) {
	owner, deckID := uuid.New(), uuid.New()
	card, repo := storedCard(t, deckID)
	var deleted uuid.UUID
	repo.DeleteFn = func(_ context.Context, id uuid.UUID) (bool, error) {
		deleted = id
		return true, nil
	}

	if err := newCardService(repo, ownedBy(owner, deckID)).Delete(context.Background(), owner, card.ID); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if deleted != card.ID {
		t.Fatalf("expected card %v to be deleted, got %v", card.ID, deleted)
	}
}

// covers: spec 0008 AC-13, AC-15
func TestCreateCard_DictionaryEntry(t *testing.T) {
	owner, deckID := uuid.New(), uuid.New()
	const known = int32(1373970)
	errDatabase := errors.New("connection refused")

	for _, tt := range []struct {
		name    string
		userID  uuid.UUID
		front   string
		entry   int32
		wantErr error
		// Whether the dictionary is asked at all.
		wantAsked bool
	}{
		{"a known entry", owner, "世間", known, nil, true},
		{"an unknown entry", owner, "世間", 5, ports.ErrEntryNotFound, true},
		{"the dictionary fails", owner, "世間", 6, errDatabase, true},
		{"another user's deck", uuid.New(), "世間", known, ports.ErrDeckNotFound, false},
		{"no front", owner, " ", known, domain.ErrEmptyCardFront, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			asked, saved := false, false
			repository := &MockCardRepository{CreateFn: func(_ context.Context, card *domain.Card, _ *uuid.UUID) (*domain.Card, error) {
				saved = true
				return card, nil
			}}
			dictionary := &MockDictionaryAccess{EnsureEntryExistsFn: func(_ context.Context, id int32) error {
				asked = true
				switch id {
				case known:
					return nil
				case 6:
					return errDatabase
				}
				return ports.ErrEntryNotFound
			}}

			card, err := NewCardService(repository, ownedBy(owner, deckID), dictionary, fixedClock{}).Create(context.Background(), commands.CreateCardCommand{
				UserID: tt.userID, DeckID: deckID, Front: tt.front, Back: "world", DictionaryEntryID: &tt.entry,
			})

			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Create() error = %v, want %v", err, tt.wantErr)
			}
			if asked != tt.wantAsked {
				t.Errorf("asked the dictionary = %v, want %v", asked, tt.wantAsked)
			}
			if saved != (tt.wantErr == nil) {
				t.Errorf("saved = %v", saved)
			}
			if err == nil && (card.DictionaryEntryID == nil || *card.DictionaryEntryID != tt.entry) {
				t.Errorf("DictionaryEntryID = %v, want %d", card.DictionaryEntryID, tt.entry)
			}
		})
	}
}

func TestCreateCard_WithoutAnEntryNeverAsksTheDictionary(t *testing.T) {
	owner, deckID := uuid.New(), uuid.New()
	dictionary := &MockDictionaryAccess{EnsureEntryExistsFn: func(context.Context, int32) error {
		t.Error("the dictionary was asked for a card typed by hand")
		return nil
	}}

	card, err := NewCardService(&MockCardRepository{}, ownedBy(owner, deckID), dictionary, fixedClock{}).Create(context.Background(), commands.CreateCardCommand{
		UserID: owner, DeckID: deckID, Front: "猫", Back: "cat",
	})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if card.DictionaryEntryID != nil {
		t.Errorf("DictionaryEntryID = %d, want nil", *card.DictionaryEntryID)
	}
}

// covers: spec 0014 AC-2, AC-11
func TestCreateCard_Sentence(t *testing.T) {
	owner, deckID := uuid.New(), uuid.New()
	tests := []struct {
		name     string
		sentence *string
		want     string
	}{
		{"left out", nil, ""},
		{"empty", new(""), ""},
		{"only spaces", new(" 　"), ""},
		{"a sentence", new(" 猫がいる。 "), "猫がいる。"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			card, err := newCardService(&MockCardRepository{}, ownedBy(owner, deckID)).Create(context.Background(), commands.CreateCardCommand{
				UserID: owner, DeckID: deckID, Front: "猫", Back: "cat", Sentence: tt.sentence,
			})
			if err != nil {
				t.Fatalf("expected no error, got %v", err)
			}
			if card.Sentence != tt.want {
				t.Fatalf("expected sentence %q, got %q", tt.want, card.Sentence)
			}
		})
	}
}

// covers: spec 0014 AC-3, AC-10. The repository decides what is kept, so the
// service must say which texts the client sent, and answer with the stored card.
func TestUpdateCard_Sentence(t *testing.T) {
	owner, deckID := uuid.New(), uuid.New()
	tests := []struct {
		name     string
		sentence *string
		wantKeep bool
		wantSent string // only when the sentence isn't kept
	}{
		{"left out", nil, true, ""},
		{"empty", new(""), false, ""},
		{"only spaces", new(" 　"), false, ""},
		{"a sentence", new(" 犬がいる。 "), false, "犬がいる。"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			loaded, repo := storedCard(t, deckID)
			loaded.Sentence = "猫がいる。"
			// Another request changed the sentence after the card was loaded.
			inDatabase := *loaded
			inDatabase.Sentence = "猫が寝ている。"

			repo.UpdateFn = func(_ context.Context, card *domain.Card, keep ports.Keep) (*domain.Card, error) {
				if want := (ports.Keep{Reading: true, Sentence: tt.wantKeep}); keep != want {
					t.Errorf("keep = %+v, want %+v", keep, want)
				}
				if !keep.Sentence && card.Sentence != tt.wantSent {
					t.Errorf("sent sentence %q, want %q", card.Sentence, tt.wantSent)
				}
				return &inDatabase, nil
			}

			card, err := newCardService(repo, ownedBy(owner, deckID)).Update(context.Background(), commands.UpdateCardCommand{
				UserID: owner, CardID: loaded.ID, Front: "犬", Back: "dog", Sentence: tt.sentence,
			})
			if err != nil {
				t.Fatalf("expected no error, got %v", err)
			}
			if card != &inDatabase {
				t.Fatalf("expected the stored card, got %+v", card)
			}
		})
	}
}

// covers: spec 0014 AC-5
func TestCard_BadSentenceIsRejectedBeforeAnythingElse(t *testing.T) {
	access := &MockDeckAccess{EnsureOwnsDeckFn: func(context.Context, uuid.UUID, uuid.UUID) error {
		t.Error("ownership must not be checked for invalid input")
		return nil
	}}
	repo := &MockCardRepository{GetByIDFn: func(context.Context, uuid.UUID) (*domain.Card, error) {
		t.Error("the card must not be loaded for invalid input")
		return nil, nil
	}}
	service := newCardService(repo, access)

	if _, err := service.Create(context.Background(), commands.CreateCardCommand{
		UserID: uuid.New(), DeckID: uuid.New(), Front: "猫", Back: "cat", Sentence: new("\x00"),
	}); !errors.Is(err, domain.ErrCardSentenceCharacter) {
		t.Errorf("create: expected ErrCardSentenceCharacter, got %v", err)
	}
	if _, err := service.Update(context.Background(), commands.UpdateCardCommand{
		UserID: uuid.New(), CardID: uuid.New(), Front: "猫", Back: "cat", Sentence: new("\x00"),
	}); !errors.Is(err, domain.ErrCardSentenceCharacter) {
		t.Errorf("update: expected ErrCardSentenceCharacter, got %v", err)
	}
	if repo.CreateCalls != 0 || repo.UpdateCalls != 0 {
		t.Errorf("expected nothing to be saved, got %d creates and %d updates", repo.CreateCalls, repo.UpdateCalls)
	}
}

// covers: spec 0014 AC-6. An empty sentence changes nothing, so it is no error.
func TestUpdateCard_KanjiCardHasNoSentence(t *testing.T) {
	owner, deckID := uuid.New(), uuid.New()
	for sentence, want := range map[string]struct {
		err     error
		updates int
	}{
		"世間は狭い。": {domain.ErrKanjiSentence, 0},
		"":       {nil, 1},
	} {
		stored, repo := storedCard(t, deckID)
		stored.Front, stored.KanjiWord = "世", "世間"

		_, err := newCardService(repo, ownedBy(owner, deckID)).Update(context.Background(), commands.UpdateCardCommand{
			UserID: owner, CardID: stored.ID, Front: "世", Back: "generation", Sentence: &sentence,
		})

		if !errors.Is(err, want.err) || repo.UpdateCalls != want.updates {
			t.Errorf("sentence %q: error %v after %d updates, want %v after %d", sentence, err, repo.UpdateCalls, want.err, want.updates)
		}
	}
}

// covers: spec 0014 AC-6, AC-13. The answer that a kanji card can't have a sentence
// would tell a stranger that the card exists, and what kind it is.
func TestUpdateCard_SentenceOfAStrangersKanjiCardIsNotFound(t *testing.T) {
	stranger, deckID := uuid.New(), uuid.New()
	stored, repo := storedCard(t, deckID)
	stored.Front, stored.KanjiWord = "世", "世間"

	_, err := newCardService(repo, ownedBy(uuid.New(), deckID)).Update(context.Background(), commands.UpdateCardCommand{
		UserID: stranger, CardID: stored.ID, Front: "世", Back: "generation", Sentence: new("世間は狭い。"),
	})

	if !errors.Is(err, ErrCardNotFound) || repo.UpdateCalls != 0 {
		t.Errorf("error = %v after %d updates, want %v and none", err, repo.UpdateCalls, ErrCardNotFound)
	}
}
