package loaders

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	cardservices "github.com/JosePintos/tora/apps/api/internal/card/application/services"
	"github.com/JosePintos/tora/apps/api/internal/card/domain"
	"github.com/JosePintos/tora/apps/api/internal/interfaces/graphql/auth"
	"github.com/google/uuid"
	"github.com/vikstrous/dataloadgen"
)

// mockCardLister records every batch it receives.
type mockCardLister struct {
	mu      sync.Mutex
	batches [][]uuid.UUID
	userIDs []uuid.UUID
	cards   map[uuid.UUID][]*domain.Card
	byID    map[uuid.UUID]*domain.Card
	counts  map[uuid.UUID]int
	err     error
}

func (m *mockCardLister) CountByDecks(_ context.Context, userID uuid.UUID, deckIDs []uuid.UUID) (map[uuid.UUID]int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.batches = append(m.batches, deckIDs)
	m.userIDs = append(m.userIDs, userID)
	return m.counts, m.err
}

func (m *mockCardLister) ListByDecks(_ context.Context, userID uuid.UUID, deckIDs []uuid.UUID) (map[uuid.UUID][]*domain.Card, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.batches = append(m.batches, deckIDs)
	m.userIDs = append(m.userIDs, userID)
	return m.cards, m.err
}

func (m *mockCardLister) GetOwnedMany(_ context.Context, userID uuid.UUID, cardIDs []uuid.UUID) (map[uuid.UUID]*domain.Card, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.batches = append(m.batches, cardIDs)
	m.userIDs = append(m.userIDs, userID)
	return m.byID, m.err
}

// created is when the cards of these tests were made.
var created = time.Date(2026, time.December, 28, 9, 0, 0, 0, time.UTC)

func card(t *testing.T, deckID uuid.UUID, front string) *domain.Card {
	t.Helper()
	c, err := domain.NewCard(deckID, front, "back", created)
	if err != nil {
		t.Fatalf("failed to build card: %v", err)
	}
	return c
}

// loadConcurrently calls Load once per deck from separate goroutines, the way
// gqlgen runs the Deck.cards resolvers of a list of decks.
func loadConcurrently(l *Loaders, deckIDs []uuid.UUID) ([][]*domain.Card, []error) {
	results := make([][]*domain.Card, len(deckIDs))
	errs := make([]error, len(deckIDs))
	var wg sync.WaitGroup
	for i, id := range deckIDs {
		wg.Go(func() {
			results[i], errs[i] = l.CardsByDeck.Load(context.Background(), id)
		})
	}
	wg.Wait()
	return results, errs
}

func TestCardsByDeck_BatchesConcurrentLoadsIntoOneCall(t *testing.T) {
	userID := uuid.New()
	deckIDs := make([]uuid.UUID, 50)
	cards := map[uuid.UUID][]*domain.Card{}
	for i := range deckIDs {
		deckIDs[i] = uuid.New()
		cards[deckIDs[i]] = []*domain.Card{card(t, deckIDs[i], deckIDs[i].String())}
	}
	lister := &mockCardLister{cards: cards}

	results, errs := loadConcurrently(New(lister, userID), deckIDs)

	if len(lister.batches) != 1 {
		t.Fatalf("expected 50 loads to become 1 batch call, got %d calls", len(lister.batches))
	}
	if len(lister.batches[0]) != 50 || lister.userIDs[0] != userID {
		t.Fatalf("expected one call with all 50 decks for the request's user, got %d decks for %v", len(lister.batches[0]), lister.userIDs[0])
	}
	for i, id := range deckIDs {
		if errs[i] != nil {
			t.Fatalf("deck %d: unexpected error %v", i, errs[i])
		}
		if len(results[i]) != 1 || results[i][0].DeckID != id {
			t.Fatalf("deck %d received another deck's cards: %v", i, results[i])
		}
	}
}

func TestCardCountByDeck_BatchesConcurrentLoadsIntoOneCall(t *testing.T) {
	userID := uuid.New()
	deckIDs := make([]uuid.UUID, 50)
	counts := map[uuid.UUID]int{}
	for i := range deckIDs {
		deckIDs[i] = uuid.New()
		if i%2 == 0 { // odd decks have no entry, like decks without cards
			counts[deckIDs[i]] = i + 1
		}
	}
	lister := &mockCardLister{counts: counts}
	l := New(lister, userID)

	results := make([]int, len(deckIDs))
	errs := make([]error, len(deckIDs))
	var wg sync.WaitGroup
	for i, id := range deckIDs {
		wg.Go(func() {
			results[i], errs[i] = l.CardCountByDeck.Load(context.Background(), id)
		})
	}
	wg.Wait()

	if len(lister.batches) != 1 || len(lister.batches[0]) != 50 || lister.userIDs[0] != userID {
		t.Fatalf("expected 50 loads to become 1 batch call for the request's user, got %d calls", len(lister.batches))
	}
	for i := range deckIDs {
		want := 0
		if i%2 == 0 {
			want = i + 1
		}
		if errs[i] != nil || results[i] != want {
			t.Fatalf("deck %d: expected %d, got %d (err %v)", i, want, results[i], errs[i])
		}
	}
}

func TestCardsByDeck_DeckWithoutCardsGetsNoCards(t *testing.T) {
	empty := uuid.New()
	lister := &mockCardLister{cards: map[uuid.UUID][]*domain.Card{}}

	got, err := New(lister, uuid.New()).CardsByDeck.Load(context.Background(), empty)
	if err != nil {
		t.Fatalf("a deck without cards must not be an error, got %v", err)
	}
	if len(got) != 0 {
		t.Fatalf("expected no cards, got %v", got)
	}
}

func TestCardsByDeck_ErrorReachesEveryCallerInTheBatch(t *testing.T) {
	errDatabase := errors.New("connection refused")
	lister := &mockCardLister{err: errDatabase}

	_, errs := loadConcurrently(New(lister, uuid.New()), []uuid.UUID{uuid.New(), uuid.New(), uuid.New()})

	for i, err := range errs {
		if !errors.Is(err, errDatabase) {
			t.Fatalf("caller %d: expected the batch error, got %v", i, err)
		}
	}
}

func TestCardCountByDeck_ErrorReachesEveryCallerInTheBatch(t *testing.T) {
	errDatabase := errors.New("connection refused")
	l := New(&mockCardLister{err: errDatabase}, uuid.New())

	errs := make([]error, 3)
	var wg sync.WaitGroup
	for i := range errs {
		wg.Go(func() {
			_, errs[i] = l.CardCountByDeck.Load(context.Background(), uuid.New())
		})
	}
	wg.Wait()

	for i, err := range errs {
		if !errors.Is(err, errDatabase) {
			t.Fatalf("caller %d: expected the batch error, got %v", i, err)
		}
	}
}

func TestCardsByDeck_CachesWithinOneLoader(t *testing.T) {
	deckID := uuid.New()
	lister := &mockCardLister{cards: map[uuid.UUID][]*domain.Card{deckID: {card(t, deckID, "猫")}}}
	l := New(lister, uuid.New(), dataloadgen.WithWait(time.Millisecond))

	for range 3 {
		if _, err := l.CardsByDeck.Load(context.Background(), deckID); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	}

	if len(lister.batches) != 1 {
		t.Fatalf("expected repeated loads of one key to hit the lister once, got %d calls", len(lister.batches))
	}
}

func TestMiddleware_FreshLoadersPerRequestOnlyWhenAuthenticated(t *testing.T) {
	var seen []*Loaders
	handler := Middleware(&mockCardLister{}, http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		seen = append(seen, For(r.Context()))
	}))

	serve := func(authenticated bool) {
		req := httptest.NewRequest(http.MethodPost, "/query", nil)
		if authenticated {
			req = req.WithContext(auth.WithUserID(req.Context(), uuid.New()))
		}
		handler.ServeHTTP(httptest.NewRecorder(), req)
	}
	serve(true)
	serve(true)
	serve(false)

	if seen[0] == nil || seen[1] == nil {
		t.Fatal("expected authenticated requests to get loaders")
	}
	if seen[0] == seen[1] {
		t.Fatal("expected each request to get its own loaders; a shared cache would leak data between users")
	}
	if seen[2] != nil {
		t.Fatal("expected unauthenticated requests to get no loaders")
	}
}

// loadCardsConcurrently calls CardByID.Load once per ID from separate
// goroutines, the way gqlgen runs the ScheduledCard.card resolvers of a page.
func loadCardsConcurrently(l *Loaders, cardIDs []uuid.UUID) ([]*domain.Card, []error) {
	results := make([]*domain.Card, len(cardIDs))
	errs := make([]error, len(cardIDs))
	var wg sync.WaitGroup
	for i, id := range cardIDs {
		wg.Go(func() {
			results[i], errs[i] = l.CardByID.Load(context.Background(), id)
		})
	}
	wg.Wait()
	return results, errs
}

func TestCardByID_BatchesConcurrentLoadsIntoOneCall(t *testing.T) {
	userID := uuid.New()
	cardIDs := make([]uuid.UUID, 30)
	byID := map[uuid.UUID]*domain.Card{}
	for i := range cardIDs {
		c := card(t, uuid.New(), "front")
		cardIDs[i] = c.ID
		byID[c.ID] = c
	}
	lister := &mockCardLister{byID: byID}

	results, errs := loadCardsConcurrently(New(lister, userID), cardIDs)

	if len(lister.batches) != 1 || len(lister.batches[0]) != 30 || lister.userIDs[0] != userID {
		t.Fatalf("expected one call with all 30 cards for the request's user, got %d calls", len(lister.batches))
	}
	for i, id := range cardIDs {
		if errs[i] != nil || results[i] == nil || results[i].ID != id {
			t.Fatalf("card %d: expected card %v, got %v (err %v)", i, id, results[i], errs[i])
		}
	}
}

func TestCardByID_MissingCardFailsOnlyItsOwnKey(t *testing.T) {
	present := card(t, uuid.New(), "front")
	missing := uuid.New()
	lister := &mockCardLister{byID: map[uuid.UUID]*domain.Card{present.ID: present}}

	results, errs := loadCardsConcurrently(New(lister, uuid.New()), []uuid.UUID{present.ID, missing})

	if errs[0] != nil || results[0] != present {
		t.Fatalf("expected the existing card to load, got %v (err %v)", results[0], errs[0])
	}
	if !errors.Is(errs[1], cardservices.ErrCardNotFound) {
		t.Fatalf("expected ErrCardNotFound for the missing card, got %v", errs[1])
	}
}

func TestCardByID_ServiceErrorFailsTheWholeBatch(t *testing.T) {
	errDatabase := errors.New("connection refused")
	lister := &mockCardLister{err: errDatabase}

	_, errs := loadCardsConcurrently(New(lister, uuid.New()), []uuid.UUID{uuid.New(), uuid.New()})

	for i, err := range errs {
		if !errors.Is(err, errDatabase) {
			t.Fatalf("key %d: expected the service error, got %v", i, err)
		}
	}
}
