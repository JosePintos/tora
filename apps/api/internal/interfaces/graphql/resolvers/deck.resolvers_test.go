package resolvers

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	carddomain "github.com/JosePintos/tora/apps/api/internal/card/domain"
	deckservices "github.com/JosePintos/tora/apps/api/internal/deck/application/services"
	"github.com/JosePintos/tora/apps/api/internal/deck/domain"
	"github.com/JosePintos/tora/apps/api/internal/interfaces/graphql/auth"
	"github.com/JosePintos/tora/apps/api/internal/interfaces/graphql/loaders"
	"github.com/JosePintos/tora/apps/api/internal/interfaces/graphql/mapper"
	"github.com/JosePintos/tora/apps/api/internal/interfaces/graphql/model"
	"github.com/JosePintos/tora/apps/api/internal/platform/bootstrap"
	"github.com/google/uuid"
)

type MockDeckRepository struct {
	CreateFunc    func(ctx context.Context, deck *domain.Deck) error
	CreatedCalled bool
}

func (m *MockDeckRepository) Create(
	ctx context.Context,
	deck *domain.Deck,
) error {
	if m.CreateFunc != nil {
		m.CreatedCalled = true
		return m.CreateFunc(ctx, deck)
	}
	return nil
}

func (m *MockDeckRepository) GetByID(
	ctx context.Context,
	id uuid.UUID,
) (*domain.Deck, error) {
	return nil, nil
}

func (m *MockDeckRepository) ListByIDs(
	ctx context.Context,
	ids []uuid.UUID,
) ([]*domain.Deck, error) {
	return nil, nil
}

func (m *MockDeckRepository) ListByOwner(
	ctx context.Context,
	ownerID uuid.UUID,
) ([]*domain.Deck, error) {
	return nil, nil
}

func (m *MockDeckRepository) Update(
	ctx context.Context,
	deck *domain.Deck,
) (bool, error) {
	return true, nil
}

func (m *MockDeckRepository) Delete(
	ctx context.Context,
	id uuid.UUID,
) error {
	return nil
}

func TestCreateDeck_Authenticated(t *testing.T) {
	userID := uuid.New()

	var receivedDeck *domain.Deck

	repo := &MockDeckRepository{
		CreateFunc: func(ctx context.Context, deck *domain.Deck) error {
			receivedDeck = deck
			return nil
		},
	}

	deckService := deckservices.NewDeckService(repo)

	container := &bootstrap.Container{
		DeckService: deckService,
	}

	resolver := &mutationResolver{Resolver: &Resolver{Container: container}}

	ctx := auth.WithUserID(context.Background(), userID)

	input := model.CreateDeckInput{
		Name: "JLPT N5",
	}

	result, err := resolver.CreateDeck(ctx, input)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if result == nil {
		t.Fatal("expected deck, got nil")
	}

	if receivedDeck == nil {
		t.Fatal("expected repository Create to be called")
	}

	if receivedDeck.OwnerID != userID {
		t.Fatalf(
			"expected owner ID %v, got %v",
			userID,
			receivedDeck.OwnerID,
		)
	}

	if receivedDeck.Name != "JLPT N5" {
		t.Fatalf(
			"expected name %q, got %q",
			"JLPT N5",
			receivedDeck.Name,
		)
	}
}

func TestCreateDeck_Unauthenticated(t *testing.T) {
	repo := &MockDeckRepository{}

	deckService := deckservices.NewDeckService(repo)

	container := &bootstrap.Container{
		DeckService: deckService,
	}

	resolver := &mutationResolver{Resolver: &Resolver{Container: container}}

	ctx := context.Background() // No user ID in context

	input := model.CreateDeckInput{
		Name: "JLPT N5",
	}

	result, err := resolver.CreateDeck(ctx, input)

	if err == nil {
		t.Fatal("expected unauthenticated error, got nil")
	}

	if !errors.Is(err, auth.ErrUnauthenticated) {
		t.Fatalf("expected ErrUnauthenticated, got %v", err)
	}

	if result != nil {
		t.Fatal("expected nil deck, got a result")
	}

	if repo.CreatedCalled {
		t.Fatal("repository Create should not have been called")
	}
}

// MockCardLister answers CountByDecks from a fixed map and counts the calls.
type MockCardLister struct {
	Counts     map[uuid.UUID]int
	CountCalls int
}

func (m *MockCardLister) CountByDecks(_ context.Context, _ uuid.UUID, _ []uuid.UUID) (map[uuid.UUID]int, error) {
	m.CountCalls++
	return m.Counts, nil
}

func (m *MockCardLister) ListByDecks(context.Context, uuid.UUID, []uuid.UUID) (map[uuid.UUID][]*carddomain.Card, error) {
	return nil, nil
}

func (m *MockCardLister) GetOwnedMany(context.Context, uuid.UUID, []uuid.UUID) (map[uuid.UUID]*carddomain.Card, error) {
	return nil, nil
}

// authenticatedCtxWithLoaders returns a request context for userID with the
// loaders installed by the real loaders.Middleware.
func authenticatedCtxWithLoaders(t *testing.T, userID uuid.UUID, lister loaders.CardLister) context.Context {
	t.Helper()
	var ctx context.Context
	capture := http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) { ctx = r.Context() })

	req := httptest.NewRequest(http.MethodPost, "/query", nil)
	req = req.WithContext(auth.WithUserID(req.Context(), userID))
	loaders.Middleware(lister, capture).ServeHTTP(httptest.NewRecorder(), req)

	if loaders.For(ctx) == nil {
		t.Fatal("expected the middleware to install loaders")
	}
	return ctx
}

func TestCardCount_ReturnsTheDeckCount(t *testing.T) {
	deckID := uuid.New()
	lister := &MockCardLister{Counts: map[uuid.UUID]int{deckID: 7}}
	ctx := authenticatedCtxWithLoaders(t, uuid.New(), lister)

	got, err := (&deckResolver{}).CardCount(ctx, &model.Deck{ID: deckID.String()})

	if err != nil || got != 7 {
		t.Fatalf("expected 7 cards, got %d (err %v)", got, err)
	}
}

func TestCardCount_Unauthenticated(t *testing.T) {
	got, err := (&deckResolver{}).CardCount(context.Background(), &model.Deck{ID: uuid.New().String()})

	if !errors.Is(err, auth.ErrUnauthenticated) {
		t.Fatalf("expected ErrUnauthenticated, got %v", err)
	}
	if got != 0 {
		t.Fatalf("expected no count, got %d", got)
	}
}

func TestCardCount_InvalidDeckIDIsRejectedBeforeLoading(t *testing.T) {
	lister := &MockCardLister{}
	ctx := authenticatedCtxWithLoaders(t, uuid.New(), lister)

	_, err := (&deckResolver{}).CardCount(ctx, &model.Deck{ID: "not-a-uuid"})

	if !errors.Is(err, mapper.ErrInvalidID) {
		t.Fatalf("expected ErrInvalidID, got %v", err)
	}
	if lister.CountCalls != 0 {
		t.Fatalf("expected no count query, got %d", lister.CountCalls)
	}
}

func TestCardCount_MissingLoaderIsAnInternalError(t *testing.T) {
	ctx := auth.WithUserID(context.Background(), uuid.New()) // loaders.Middleware never ran

	_, err := (&deckResolver{}).CardCount(ctx, &model.Deck{ID: uuid.New().String()})

	if err == nil {
		t.Fatal("expected an error when the loaders are missing")
	}
	if errors.Is(err, auth.ErrUnauthenticated) {
		t.Fatalf("expected an internal error, not unauthenticated: %v", err)
	}
}
