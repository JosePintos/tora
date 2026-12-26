package services

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/JosePintos/tora/apps/api/internal/deck/application/commands"
	"github.com/JosePintos/tora/apps/api/internal/deck/application/ports"
	"github.com/JosePintos/tora/apps/api/internal/deck/domain"
	"github.com/google/uuid"
)

type MockDeckRepository struct {
	GetByIDFn   func(context.Context, uuid.UUID) (*domain.Deck, error)
	ListByIDsFn func(context.Context, []uuid.UUID) ([]*domain.Deck, error)
	CreateFn    func(context.Context, *domain.Deck) error
	CreatedDeck *domain.Deck
	CreateCalls int
	UpdateFn    func(context.Context, *domain.Deck) (bool, error)
	UpdateCalls int
}

func (m *MockDeckRepository) Create(ctx context.Context, deck *domain.Deck) error {
	m.CreateCalls++
	m.CreatedDeck = deck
	if m.CreateFn != nil {
		return m.CreateFn(ctx, deck)
	}
	return nil
}

func (m *MockDeckRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Deck, error) {
	if m.GetByIDFn != nil {
		return m.GetByIDFn(ctx, id)
	}
	return nil, nil
}

func (m *MockDeckRepository) ListByIDs(ctx context.Context, ids []uuid.UUID) ([]*domain.Deck, error) {
	if m.ListByIDsFn != nil {
		return m.ListByIDsFn(ctx, ids)
	}
	return nil, nil
}

func (m *MockDeckRepository) ListByOwner(ctx context.Context, ownerID uuid.UUID) ([]*domain.Deck, error) {
	panic("not implemented")
}

func (m *MockDeckRepository) Update(ctx context.Context, deck *domain.Deck) (bool, error) {
	m.UpdateCalls++
	if m.UpdateFn != nil {
		return m.UpdateFn(ctx, deck)
	}
	return true, nil
}

func (m *MockDeckRepository) Delete(ctx context.Context, id uuid.UUID) error {
	panic("not implemented")
}

func newTestDeckService(repo ports.DeckRepository) *DeckService {
	return NewDeckService(repo)
}

func TestCreateDeck_Success(t *testing.T) {
	ownerID := uuid.New()
	var savedDeck *domain.Deck

	repo := &MockDeckRepository{
		CreateFn: func(ctx context.Context, deck *domain.Deck) error {
			savedDeck = deck
			return nil
		},
	}

	service := newTestDeckService(repo)

	deck, err := service.Create(context.Background(), commands.CreateDeckCommand{
		OwnerID: ownerID,
		Name:    "Test Deck",
	})

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if deck == nil {
		t.Fatalf("expected deck to be created, got nil")
	}
	if deck.Name != "Test Deck" {
		t.Errorf("expected deck name to be 'Test Deck', got %s", deck.Name)
	}
	if repo.CreateCalls != 1 {
		t.Fatalf("expected Create to be called once, got %d", repo.CreateCalls)
	}
	if repo.CreatedDeck == nil {
		t.Fatal("expected repository to receive deck")
	}
	if savedDeck == nil {
		t.Fatal("expected savedDeck to be set")
	}
	if savedDeck.OwnerID != ownerID {
		t.Fatalf("expected savedDeck owner ID to be %v, got %v", ownerID, savedDeck.OwnerID)
	}
}

func TestCreateDeck_EmptyName(t *testing.T) {
	repo := &MockDeckRepository{
		CreateFn: func(ctx context.Context, deck *domain.Deck) error {
			return nil
		},
	}
	service := newTestDeckService(repo)

	_, err := service.Create(context.Background(), commands.CreateDeckCommand{
		OwnerID: uuid.New(),
		Name:    "",
	})
	if !errors.Is(err, domain.ErrEmptyDeckName) {
		t.Fatalf("expected ErrEmptyDeckName, got %v", err)
	}
	if repo.CreateCalls != 0 {
		t.Fatalf("expected repository not to be called, got %d calls", repo.CreateCalls)
	}
}

func TestCreateDeck_InvalidName(t *testing.T) {
	repo := &MockDeckRepository{
		CreateFn: func(ctx context.Context, deck *domain.Deck) error {
			return nil
		},
	}
	service := newTestDeckService(repo)
	longName := "This is a very long deck name that exceeds the maximum allowed length of one hundred characters. It should trigger an error."
	_, err := service.Create(context.Background(), commands.CreateDeckCommand{
		OwnerID: uuid.New(),
		Name:    longName,
	})
	if err == nil {
		t.Fatalf("expected error for long deck name, got nil")
	}
	if repo.CreateCalls != 0 {
		t.Fatalf("expected repository not to be called, got %d calls", repo.CreateCalls)
	}
}

func TestCreateDeck_RepositoryError(t *testing.T) {
	repo := &MockDeckRepository{
		CreateFn: func(ctx context.Context, deck *domain.Deck) error {
			return errors.New("repository error")
		},
	}

	service := newTestDeckService(repo)

	deck, err := service.Create(context.Background(), commands.CreateDeckCommand{
		OwnerID: uuid.New(),
		Name:    "Test Deck",
	})
	if err == nil {
		t.Fatalf("expected error from repository, got nil")
	}
	if deck != nil {
		t.Fatal("expected nil deck on repository error")
	}
}

func TestRenameDeck_Success(t *testing.T) {
	stored, err := domain.NewDeck(uuid.New(), "JLTP N5")
	if err != nil {
		t.Fatalf("failed to build deck: %v", err)
	}
	var saved *domain.Deck
	repo := &MockDeckRepository{
		GetByIDFn: func(context.Context, uuid.UUID) (*domain.Deck, error) { return stored, nil },
		UpdateFn: func(_ context.Context, deck *domain.Deck) (bool, error) {
			saved = deck
			return true, nil
		},
	}

	deck, err := newTestDeckService(repo).Rename(context.Background(), commands.RenameDeckCommand{
		UserID: stored.OwnerID, DeckID: stored.ID, Name: "JLPT N5",
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if saved == nil || saved != deck {
		t.Fatal("expected the returned deck to be the one saved")
	}
	if deck.ID != stored.ID || deck.Name != "JLPT N5" {
		t.Fatalf("unexpected deck: %+v", deck)
	}
}

func TestRenameDeck_InvalidNameIsRejectedBeforeLoadingTheDeck(t *testing.T) {
	for name, wantErr := range map[string]error{
		"  ":                     domain.ErrEmptyDeckName,
		strings.Repeat("漢", 101): domain.ErrDeckNameTooLong,
	} {
		repo := &MockDeckRepository{GetByIDFn: func(context.Context, uuid.UUID) (*domain.Deck, error) {
			t.Fatal("the deck must not be loaded for an invalid name")
			return nil, nil
		}}

		_, err := newTestDeckService(repo).Rename(context.Background(), commands.RenameDeckCommand{
			UserID: uuid.New(), DeckID: uuid.New(), Name: name,
		})
		if !errors.Is(err, wantErr) {
			t.Errorf("%q: expected %v, got %v", name, wantErr, err)
		}
		if repo.UpdateCalls != 0 {
			t.Errorf("%q: expected nothing to be saved, got %d Update calls", name, repo.UpdateCalls)
		}
	}
}

func TestRenameDeck_Errors(t *testing.T) {
	owner := uuid.New()
	errDatabase := errors.New("connection refused")

	tests := []struct {
		name       string
		userID     uuid.UUID
		missing    bool
		found      bool // what the write reports
		writeErr   error
		wantErr    error
		wantWrites int
	}{
		{"another user's deck", uuid.New(), false, true, nil, ErrDeckNotFound, 0},
		{"missing deck", owner, true, true, nil, ErrDeckNotFound, 0},
		{"gone between the check and the write", owner, false, false, nil, ErrDeckNotFound, 1},
		{"repository failure", owner, false, false, errDatabase, errDatabase, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stored, err := domain.NewDeck(owner, "JLPT N5")
			if err != nil {
				t.Fatalf("failed to build deck: %v", err)
			}
			repo := &MockDeckRepository{
				GetByIDFn: func(context.Context, uuid.UUID) (*domain.Deck, error) {
					if tt.missing {
						return nil, nil
					}
					return stored, nil
				},
				UpdateFn: func(context.Context, *domain.Deck) (bool, error) { return tt.found, tt.writeErr },
			}

			got, err := newTestDeckService(repo).Rename(context.Background(), commands.RenameDeckCommand{
				UserID: tt.userID, DeckID: stored.ID, Name: "Verbs",
			})
			if !errors.Is(err, tt.wantErr) || got != nil {
				t.Errorf("expected %v and no deck, got %v, %+v", tt.wantErr, err, got)
			}
			if repo.UpdateCalls != tt.wantWrites {
				t.Errorf("expected %d writes, got %d", tt.wantWrites, repo.UpdateCalls)
			}
		})
	}
}

func TestGetOwned(t *testing.T) {
	owner := uuid.New()
	deck, err := domain.NewDeck(owner, "JLPT N5")
	if err != nil {
		t.Fatalf("failed to build deck: %v", err)
	}
	errDatabase := errors.New("connection refused")

	tests := []struct {
		name     string
		userID   uuid.UUID
		repoDeck *domain.Deck
		repoErr  error
		wantDeck bool
		wantErr  error
	}{
		{name: "owner gets the deck", userID: owner, repoDeck: deck, wantDeck: true},
		{name: "another user's deck looks missing", userID: uuid.New(), repoDeck: deck, wantErr: ErrDeckNotFound},
		{name: "missing deck", userID: owner, repoDeck: nil, wantErr: ErrDeckNotFound},
		{name: "repository failure passes through", userID: owner, repoErr: errDatabase, wantErr: errDatabase},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &MockDeckRepository{
				GetByIDFn: func(context.Context, uuid.UUID) (*domain.Deck, error) {
					return tt.repoDeck, tt.repoErr
				},
			}

			got, err := newTestDeckService(repo).GetOwned(context.Background(), tt.userID, deck.ID)

			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("expected error %v, got %v", tt.wantErr, err)
			}
			if (got != nil) != tt.wantDeck {
				t.Fatalf("expected deck returned = %v, got %v", tt.wantDeck, got)
			}
		})
	}
}

func TestGetOwnedMany(t *testing.T) {
	owner := uuid.New()
	newDeck := func(ownerID uuid.UUID) *domain.Deck {
		deck, err := domain.NewDeck(ownerID, "deck")
		if err != nil {
			t.Fatalf("failed to build deck: %v", err)
		}
		return deck
	}
	mine1, mine2, strangers := newDeck(owner), newDeck(owner), newDeck(uuid.New())
	errDatabase := errors.New("connection refused")

	tests := []struct {
		name      string
		ids       []uuid.UUID
		stored    []*domain.Deck
		repoErr   error
		wantCount int
		wantErr   error
	}{
		{name: "all owned", ids: []uuid.UUID{mine1.ID, mine2.ID}, stored: []*domain.Deck{mine1, mine2}, wantCount: 2},
		{name: "duplicate ids are fine", ids: []uuid.UUID{mine1.ID, mine1.ID}, stored: []*domain.Deck{mine1}, wantCount: 1},
		{name: "one deck owned by someone else fails the batch", ids: []uuid.UUID{mine1.ID, strangers.ID}, stored: []*domain.Deck{mine1, strangers}, wantErr: ErrDeckNotFound},
		{name: "one missing deck fails the batch", ids: []uuid.UUID{mine1.ID, uuid.New()}, stored: []*domain.Deck{mine1}, wantErr: ErrDeckNotFound},
		{name: "repository failure passes through", ids: []uuid.UUID{mine1.ID}, repoErr: errDatabase, wantErr: errDatabase},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &MockDeckRepository{ListByIDsFn: func(context.Context, []uuid.UUID) ([]*domain.Deck, error) {
				return tt.stored, tt.repoErr
			}}

			decks, err := newTestDeckService(repo).GetOwnedMany(context.Background(), owner, tt.ids)

			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("expected error %v, got %v", tt.wantErr, err)
			}
			if err == nil && len(decks) != tt.wantCount {
				t.Fatalf("expected %d decks, got %d", tt.wantCount, len(decks))
			}
		})
	}
}

func TestGetOwnedMany_EmptyInputSkipsRepository(t *testing.T) {
	repo := &MockDeckRepository{ListByIDsFn: func(context.Context, []uuid.UUID) ([]*domain.Deck, error) {
		t.Fatal("repository must not be called for an empty batch")
		return nil, nil
	}}

	decks, err := newTestDeckService(repo).GetOwnedMany(context.Background(), uuid.New(), nil)
	if err != nil || decks == nil || len(decks) != 0 {
		t.Fatalf("expected an empty, non-nil result, got %v, %v", decks, err)
	}
}
