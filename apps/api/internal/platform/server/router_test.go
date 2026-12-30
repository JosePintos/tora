package server

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	cardports "github.com/JosePintos/tora/apps/api/internal/card/application/ports"
	cardservices "github.com/JosePintos/tora/apps/api/internal/card/application/services"
	carddomain "github.com/JosePintos/tora/apps/api/internal/card/domain"
	"github.com/JosePintos/tora/apps/api/internal/card/infrastructure/deckaccess"
	"github.com/JosePintos/tora/apps/api/internal/card/infrastructure/dictionaryaccess"
	deckservices "github.com/JosePintos/tora/apps/api/internal/deck/application/services"
	deckdomain "github.com/JosePintos/tora/apps/api/internal/deck/domain"
	dictionaryservices "github.com/JosePintos/tora/apps/api/internal/dictionary/application/services"
	"github.com/JosePintos/tora/apps/api/internal/interfaces/graphql/resolvers"
	"github.com/JosePintos/tora/apps/api/internal/platform/bootstrap"
	"github.com/JosePintos/tora/apps/api/internal/platform/clock"
	userports "github.com/JosePintos/tora/apps/api/internal/user/application/ports"
	userservices "github.com/JosePintos/tora/apps/api/internal/user/application/services"
	userdomain "github.com/JosePintos/tora/apps/api/internal/user/domain"
	"github.com/google/uuid"
)

// These tests send real GraphQL requests through NewRouter, so they cover the
// whole error path: domain/service error -> gqlgen -> error presenter -> JSON.

type mockDeckRepository struct {
	CreateFn      func(ctx context.Context, deck *deckdomain.Deck) error
	GetByIDFn     func(ctx context.Context, id uuid.UUID) (*deckdomain.Deck, error)
	ListByIDsFn   func(ctx context.Context, ids []uuid.UUID) ([]*deckdomain.Deck, error)
	ListByOwnerFn func(ctx context.Context, ownerID uuid.UUID) ([]*deckdomain.Deck, error)
	UpdateFn      func(ctx context.Context, deck *deckdomain.Deck) (bool, error)
}

func (m *mockDeckRepository) ListByIDs(ctx context.Context, ids []uuid.UUID) ([]*deckdomain.Deck, error) {
	if m.ListByIDsFn != nil {
		return m.ListByIDsFn(ctx, ids)
	}
	return nil, nil
}

func (m *mockDeckRepository) Create(ctx context.Context, deck *deckdomain.Deck) error {
	if m.CreateFn != nil {
		return m.CreateFn(ctx, deck)
	}
	return nil
}

func (m *mockDeckRepository) GetByID(ctx context.Context, id uuid.UUID) (*deckdomain.Deck, error) {
	if m.GetByIDFn != nil {
		return m.GetByIDFn(ctx, id)
	}
	return nil, nil
}

func (m *mockDeckRepository) ListByOwner(ctx context.Context, ownerID uuid.UUID) ([]*deckdomain.Deck, error) {
	if m.ListByOwnerFn != nil {
		return m.ListByOwnerFn(ctx, ownerID)
	}
	return nil, nil
}

func (m *mockDeckRepository) Update(ctx context.Context, deck *deckdomain.Deck) (bool, error) {
	if m.UpdateFn != nil {
		return m.UpdateFn(ctx, deck)
	}
	return true, nil
}

func (m *mockDeckRepository) Delete(context.Context, uuid.UUID) error { return nil }

type mockUserRepository struct {
	CreateFn        func(ctx context.Context, user *userdomain.User) error
	GetByUsernameFn func(ctx context.Context, username string) (*userdomain.User, error)
}

func (m *mockUserRepository) Create(ctx context.Context, user *userdomain.User) error {
	if m.CreateFn != nil {
		return m.CreateFn(ctx, user)
	}
	return nil
}

func (m *mockUserRepository) GetByID(context.Context, uuid.UUID) (*userdomain.User, error) {
	return nil, nil
}

func (m *mockUserRepository) GetByUsername(ctx context.Context, username string) (*userdomain.User, error) {
	if m.GetByUsernameFn != nil {
		return m.GetByUsernameFn(ctx, username)
	}
	return nil, nil
}

// mockPasswordHasher accepts only the password "correct". Like the bcrypt
// adapter, it refuses passwords over 72 bytes with ports.ErrPasswordTooLong,
// wrapping a raw library error that must never reach clients.
type mockPasswordHasher struct{}

func (mockPasswordHasher) Hash(password string) (string, error) {
	if len(password) > 72 {
		return "", fmt.Errorf("%w: %w", userports.ErrPasswordTooLong, errors.New("bcrypt: password length exceeds 72 bytes"))
	}
	return "hash", nil
}

func (mockPasswordHasher) Compare(hash, password string) error {
	if password != "correct" {
		return errors.New("mismatch")
	}
	return nil
}

// mockTokenProvider accepts the token "valid" for userID.
type mockTokenProvider struct{ userID uuid.UUID }

func (m mockTokenProvider) GenerateToken(uuid.UUID) (string, error) { return "valid", nil }

func (m mockTokenProvider) ParseToken(token string) (uuid.UUID, error) {
	if token != "valid" {
		return uuid.Nil, errors.New("invalid token")
	}
	return m.userID, nil
}

// mockLoginAttempts reports count for every attempt, so the zero value never
// blocks a login. It keeps the limits it was asked to count.
type mockLoginAttempts struct {
	count   int
	counted []userdomain.LoginLimit
}

func (m *mockLoginAttempts) Count(_ context.Context, limit userdomain.LoginLimit, _ time.Time) (int, error) {
	m.counted = append(m.counted, limit)
	return m.count, nil
}

func (*mockLoginAttempts) DeleteExpired(context.Context, time.Time) error { return nil }

func (*mockLoginAttempts) GiveBack(context.Context, userdomain.LoginLimit) error { return nil }

func (*mockLoginAttempts) RecordSuccess(context.Context, userdomain.LoginLimit, userdomain.LoginLimit) error {
	return nil
}

type graphqlResponse struct {
	Errors []struct {
		Message    string         `json:"message"`
		Extensions map[string]any `json:"extensions"`
	} `json:"errors"`
}

func newTestRouter(deckRepo *mockDeckRepository, userRepo *mockUserRepository, logs *bytes.Buffer) http.Handler {
	tokens := mockTokenProvider{userID: uuid.New()}

	container := &bootstrap.Container{
		UserService:   userservices.NewUserService(userRepo, mockPasswordHasher{}, tokens, &mockLoginAttempts{}, clock.System{}, true),
		DeckService:   deckservices.NewDeckService(deckRepo),
		TokenProvider: tokens,
	}

	logger := slog.New(slog.NewTextHandler(logs, nil))
	return NewRouter(resolvers.New(container), logger, RouterOptions{})
}

func doQuery(t *testing.T, router http.Handler, token, query string) graphqlResponse {
	t.Helper()

	body, err := json.Marshal(map[string]string{"query": query})
	if err != nil {
		t.Fatalf("failed to encode request: %v", err)
	}

	req := httptest.NewRequest(http.MethodPost, "/query", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	var resp graphqlResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to decode response %q: %v", rec.Body.String(), err)
	}
	if len(resp.Errors) != 1 {
		t.Fatalf("expected exactly one error, got %s", rec.Body.String())
	}
	return resp
}

func TestRouter_ErrorResponses(t *testing.T) {
	const createDeck = `mutation { createDeck(input: { name: "%s" }) { id } }`

	tests := []struct {
		name        string
		token       string
		query       string
		deckRepo    *mockDeckRepository
		userRepo    *mockUserRepository
		wantCode    string
		wantMessage string
		wantLogged  string // substring expected in the server log; "" means nothing logged
	}{
		{
			name:        "missing token",
			query:       strings.Replace(createDeck, "%s", "N5", 1),
			wantCode:    "UNAUTHENTICATED",
			wantMessage: "unauthenticated",
		},
		{
			name:        "domain validation error",
			token:       "valid",
			query:       strings.Replace(createDeck, "%s", "   ", 1),
			wantCode:    "BAD_USER_INPUT",
			wantMessage: "deck name cannot be empty",
		},
		{
			name:  "repository conflict",
			query: `mutation { register(input: { username: "taken", password: "password123" }) { id } }`,
			userRepo: &mockUserRepository{CreateFn: func(context.Context, *userdomain.User) error {
				return userdomain.ErrUsernameTaken
			}},
			wantCode:    "CONFLICT",
			wantMessage: "username is already taken",
		},
		{
			name:  "infrastructure failure is hidden",
			token: "valid",
			query: strings.Replace(createDeck, "%s", "N5", 1),
			deckRepo: &mockDeckRepository{CreateFn: func(context.Context, *deckdomain.Deck) error {
				return errors.New("dial tcp 10.0.0.5:5432: connection refused")
			}},
			wantCode:    "INTERNAL_SERVER_ERROR",
			wantMessage: "internal server error",
			wantLogged:  "connection refused",
		},
		{
			name:  "panic is recovered and hidden",
			token: "valid",
			query: strings.Replace(createDeck, "%s", "N5", 1),
			deckRepo: &mockDeckRepository{CreateFn: func(context.Context, *deckdomain.Deck) error {
				panic("nil map write")
			}},
			wantCode:    "INTERNAL_SERVER_ERROR",
			wantMessage: "internal server error",
			wantLogged:  "nil map write",
		},
		{
			// The hasher's classified error reaches the client as BAD_USER_INPUT
			// with only its own message: the wrapped bcrypt text stays hidden and
			// nothing is logged, because this is the client's mistake.
			name:        "password too long for the hasher",
			query:       `mutation { register(input: { username: "alice", password: "` + strings.Repeat("a", 73) + `" }) { id } }`,
			wantCode:    "BAD_USER_INPUT",
			wantMessage: "user password is too long",
		},
		{
			name:        "login with unknown username",
			query:       `mutation { login(input: { username: "nobody", password: "wrong" }) { token } }`,
			wantCode:    "UNAUTHENTICATED",
			wantMessage: "invalid username or password",
		},
		{
			name:  "login with wrong password looks identical",
			query: `mutation { login(input: { username: "alice", password: "wrong" }) { token } }`,
			userRepo: &mockUserRepository{GetByUsernameFn: func(context.Context, string) (*userdomain.User, error) {
				return &userdomain.User{ID: uuid.New(), Username: "alice", PasswordHash: "hash"}, nil
			}},
			wantCode:    "UNAUTHENTICATED",
			wantMessage: "invalid username or password",
		},
		{
			name:        "gqlgen validation errors keep their own code",
			query:       `{ doesNotExist }`,
			wantCode:    "GRAPHQL_VALIDATION_FAILED",
			wantMessage: `Cannot query field "doesNotExist" on type "Query".`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.deckRepo == nil {
				tt.deckRepo = &mockDeckRepository{}
			}
			if tt.userRepo == nil {
				tt.userRepo = &mockUserRepository{}
			}

			var logs bytes.Buffer
			resp := doQuery(t, newTestRouter(tt.deckRepo, tt.userRepo, &logs), tt.token, tt.query)
			got := resp.Errors[0]

			if got.Extensions["code"] != tt.wantCode {
				t.Errorf("code = %v, want %s", got.Extensions["code"], tt.wantCode)
			}
			if got.Message != tt.wantMessage {
				t.Errorf("message = %q, want %q", got.Message, tt.wantMessage)
			}
			if tt.wantLogged == "" && logs.Len() > 0 {
				t.Errorf("expected nothing logged, got %q", logs.String())
			}
			if tt.wantLogged != "" && !strings.Contains(logs.String(), tt.wantLogged) {
				t.Errorf("expected log to contain %q, got %q", tt.wantLogged, logs.String())
			}
		})
	}
}

type mockCardRepository struct {
	created          []*carddomain.Card
	requestIDs       []*uuid.UUID
	listByDeckCalls  int
	listByDecksCalls int
	listByIDsCalls   int
	countCalls       int
	forWordsCalls    int
	kanji            []carddomain.WordKanji
	kanjiStatuses    map[uuid.UUID]map[string]carddomain.KanjiStatus
	kanjiStatusCalls int
}

func (m *mockCardRepository) ListKanjiStatuses(_ context.Context, userID uuid.UUID, _ []string) (map[string]carddomain.KanjiStatus, error) {
	m.kanjiStatusCalls++
	return m.kanjiStatuses[userID], nil
}

func (m *mockCardRepository) ListLearnerKanji(context.Context, uuid.UUID, []string) (map[string]carddomain.LearnerKanji, error) {
	return nil, nil
}

func (m *mockCardRepository) ListAllLearnerKanji(context.Context, uuid.UUID) (map[string]carddomain.LearnerKanji, error) {
	return nil, nil
}

func (m *mockCardRepository) ListWithKanji(context.Context, []uuid.UUID, string, int) ([]*carddomain.Card, error) {
	return nil, nil
}

func (m *mockCardRepository) ListReadingsOfKanji(context.Context, []uuid.UUID, string) (map[uuid.UUID][]string, error) {
	return nil, nil
}

func (m *mockCardRepository) ListWordFronts(context.Context, []uuid.UUID) ([]string, error) {
	return nil, nil
}

func (m *mockCardRepository) ListKanjiReadings(context.Context, uuid.UUID) ([]carddomain.KanjiReading, error) {
	return nil, nil
}

func (m *mockCardRepository) CountByEntry(context.Context) (map[int32]int, error) { return nil, nil }

func (m *mockCardRepository) ListForWords(_ context.Context, deckIDs []uuid.UUID, entryIDs []int32, fronts []string) ([]*carddomain.Card, error) {
	m.forWordsCalls++
	var result []*carddomain.Card
	for _, card := range m.created {
		linked := card.DictionaryEntryID != nil && slices.Contains(entryIDs, *card.DictionaryEntryID)
		if slices.Contains(deckIDs, card.DeckID) && (linked || slices.Contains(fronts, card.Front)) {
			result = append(result, card)
		}
	}
	return result, nil
}

func (m *mockCardRepository) CountByDecks(_ context.Context, deckIDs []uuid.UUID) (map[uuid.UUID]int, error) {
	m.countCalls++
	result := map[uuid.UUID]int{}
	for _, card := range m.created {
		for _, id := range deckIDs {
			if card.DeckID == id {
				result[id]++
			}
		}
	}
	return result, nil
}

func (m *mockCardRepository) ListByDecks(_ context.Context, deckIDs []uuid.UUID) ([]*carddomain.Card, error) {
	m.listByDecksCalls++
	var result []*carddomain.Card
	for _, card := range m.created {
		for _, id := range deckIDs {
			if card.DeckID == id {
				result = append(result, card)
			}
		}
	}
	return result, nil
}

func (m *mockCardRepository) GetByID(_ context.Context, id uuid.UUID) (*carddomain.Card, error) {
	for _, card := range m.created {
		if card.ID == id {
			return card, nil
		}
	}
	return nil, nil
}

func (m *mockCardRepository) ListByIDs(_ context.Context, ids []uuid.UUID) ([]*carddomain.Card, error) {
	m.listByIDsCalls++
	var result []*carddomain.Card
	for _, card := range m.created {
		for _, id := range ids {
			if card.ID == id {
				result = append(result, card)
			}
		}
	}
	return result, nil
}

func (m *mockCardRepository) Create(_ context.Context, card *carddomain.Card, requestID *uuid.UUID, kanji carddomain.WordKanji) (*carddomain.Card, error) {
	m.kanji = append(m.kanji, kanji)
	m.created = append(m.created, card)
	m.requestIDs = append(m.requestIDs, requestID)
	return card, nil
}

// Update ignores what to keep: the card here is the one GetByID returned, so it
// already holds the stored texts.
func (m *mockCardRepository) Update(_ context.Context, card *carddomain.Card, _ cardports.Keep) (*carddomain.Card, error) {
	for i := range m.created {
		if m.created[i].ID == card.ID {
			m.created[i] = card
			return card, nil
		}
	}
	return nil, nil
}

func (m *mockCardRepository) Delete(_ context.Context, id uuid.UUID) (bool, error) {
	for i := range m.created {
		if m.created[i].ID == id {
			m.created = append(m.created[:i], m.created[i+1:]...)
			return true, nil
		}
	}
	return false, nil
}

func (m *mockCardRepository) ListByDeck(_ context.Context, deckID uuid.UUID) ([]*carddomain.Card, error) {
	m.listByDeckCalls++
	var result []*carddomain.Card
	for _, card := range m.created {
		if card.DeckID == deckID {
			result = append(result, card)
		}
	}
	return result, nil
}

// created is when the cards of these tests were made.
var created = time.Date(2026, time.December, 28, 9, 0, 0, 0, time.UTC)

// newCardTestRouter wires the real deck and card services (and the real
// deckaccess adapter between them) over in-memory repositories. The token
// "valid" authenticates as caller; decks maps each existing deck to its owner.
func newCardTestRouter(caller uuid.UUID, decks map[uuid.UUID]uuid.UUID, cards *mockCardRepository) http.Handler {
	container := newCardTestContainer(caller, decks, cards)
	return NewRouter(resolvers.New(container), slog.New(slog.NewTextHandler(&bytes.Buffer{}, nil)), RouterOptions{})
}

func newCardTestContainer(caller uuid.UUID, decks map[uuid.UUID]uuid.UUID, cards *mockCardRepository) *bootstrap.Container {
	deckRepo := &mockDeckRepository{
		GetByIDFn: func(_ context.Context, id uuid.UUID) (*deckdomain.Deck, error) {
			owner, ok := decks[id]
			if !ok {
				return nil, nil
			}
			return &deckdomain.Deck{ID: id, OwnerID: owner, Name: "deck"}, nil
		},
		ListByIDsFn: func(_ context.Context, ids []uuid.UUID) ([]*deckdomain.Deck, error) {
			var result []*deckdomain.Deck
			for _, id := range ids {
				if owner, ok := decks[id]; ok {
					result = append(result, &deckdomain.Deck{ID: id, OwnerID: owner, Name: "deck"})
				}
			}
			return result, nil
		},
		ListByOwnerFn: func(_ context.Context, ownerID uuid.UUID) ([]*deckdomain.Deck, error) {
			var result []*deckdomain.Deck
			for id, owner := range decks {
				if owner == ownerID {
					result = append(result, &deckdomain.Deck{ID: id, OwnerID: owner, Name: "deck"})
				}
			}
			return result, nil
		},
	}
	tokens := mockTokenProvider{userID: caller}

	deckService := deckservices.NewDeckService(deckRepo)
	dictionaryService := dictionaryservices.NewDictionaryService(&mockDictionaryRepository{})
	return &bootstrap.Container{
		UserService:       userservices.NewUserService(&mockUserRepository{}, mockPasswordHasher{}, tokens, &mockLoginAttempts{}, clock.System{}, true),
		DeckService:       deckService,
		CardService:       cardservices.NewCardService(cards, deckaccess.New(deckService), dictionaryaccess.New(dictionaryService), clock.System{}),
		DictionaryService: dictionaryService,
		TokenProvider:     tokens,
	}
}

func TestRouter_CardErrors(t *testing.T) {
	caller, stranger := uuid.New(), uuid.New()
	ownDeck, strangersDeck, missingDeck := uuid.New(), uuid.New(), uuid.New()
	decks := map[uuid.UUID]uuid.UUID{ownDeck: caller, strangersDeck: stranger}

	createCard := func(deckID string) string {
		return `mutation { createCard(input: { deckId: "` + deckID + `", front: "猫", back: "cat" }) { id } }`
	}

	createFromEntry := func(deckID uuid.UUID, entryID string) string {
		return `mutation { createCard(input: { deckId: "` + deckID.String() + `", front: "猫", back: "cat", dictionaryEntryId: ` + entryID + ` }) { id } }`
	}

	createWithRequestID := func(deckID uuid.UUID, requestID string) string {
		return `mutation { createCard(input: { deckId: "` + deckID.String() + `", front: "猫", back: "cat", requestId: "` + requestID + `" }) { id } }`
	}

	tests := []struct {
		name        string
		token       string
		query       string
		wantCode    string
		wantMessage string
	}{
		{"create with malformed request id", "valid", createWithRequestID(ownDeck, "not-a-uuid"), "BAD_USER_INPUT", "invalid id"},
		{"create in another user's deck with a request id", "valid", createWithRequestID(strangersDeck, uuid.NewString()), "NOT_FOUND", "deck not found"},
		{"create without token", "", createCard(ownDeck.String()), "UNAUTHENTICATED", "unauthenticated"},
		{"create in another user's deck", "valid", createCard(strangersDeck.String()), "NOT_FOUND", "deck not found"},
		{"create in a missing deck looks the same", "valid", createCard(missingDeck.String()), "NOT_FOUND", "deck not found"},
		{"create with malformed deck id", "valid", createCard("not-a-uuid"), "BAD_USER_INPUT", "invalid id"},
		{"create with empty front", "valid", `mutation { createCard(input: { deckId: "` + ownDeck.String() + `", front: " ", back: "cat" }) { id } }`, "BAD_USER_INPUT", "card front cannot be empty"},
		{"create with front over the length limit", "valid", `mutation { createCard(input: { deckId: "` + ownDeck.String() + `", front: "` + strings.Repeat("語", carddomain.MaxCardSideLength+1) + `", back: "cat" }) { id } }`, "BAD_USER_INPUT", "card front cannot exceed 1000 characters"},
		{"create with a reading in romaji", "valid", `mutation { createCard(input: { deckId: "` + ownDeck.String() + `", front: "猫", back: "cat", reading: "neko" }) { id } }`, "BAD_USER_INPUT", "card reading must be in kana, with spaces and punctuation if you need them"},
		{"create with a reading over the length limit", "valid", `mutation { createCard(input: { deckId: "` + ownDeck.String() + `", front: "猫", back: "cat", reading: "` + strings.Repeat("ね", carddomain.MaxCardSideLength+1) + `" }) { id } }`, "BAD_USER_INPUT", "card reading cannot exceed 1000 characters"},
		{"create from an unknown entry", "valid", createFromEntry(ownDeck, `"5"`), "BAD_USER_INPUT", "this word is no longer in the dictionary, search for it again or remove the link"},
		{"create from entry 0", "valid", createFromEntry(ownDeck, `"0"`), "BAD_USER_INPUT", "invalid id"},
		{"create from an entry that isn't a number", "valid", createFromEntry(ownDeck, `"abc"`), "BAD_USER_INPUT", "invalid id"},
		{"create from an entry number that is too large", "valid", createFromEntry(ownDeck, "2147483648"), "BAD_USER_INPUT", "invalid id"},
		{"create in another user's deck from an unknown entry", "valid", createFromEntry(strangersDeck, `"5"`), "NOT_FOUND", "deck not found"},
		{"create with a sentence over the length limit", "valid", `mutation { createCard(input: { deckId: "` + ownDeck.String() + `", front: "猫", back: "cat", sentence: "` + strings.Repeat("猫", carddomain.MaxCardSideLength+1) + `" }) { id } }`, "BAD_USER_INPUT", "card sentence cannot exceed 1000 characters"},
		{"create with a null character in the front", "valid", `mutation { createCard(input: { deckId: "` + ownDeck.String() + `", front: "猫\u0000", back: "cat" }) { id } }`, "BAD_USER_INPUT", "card front cannot contain a null character"},
		{"create with a null character in the back", "valid", `mutation { createCard(input: { deckId: "` + ownDeck.String() + `", front: "猫", back: "cat\u0000" }) { id } }`, "BAD_USER_INPUT", "card back cannot contain a null character"},
		{"create with a null character in the sentence", "valid", `mutation { createCard(input: { deckId: "` + ownDeck.String() + `", front: "猫", back: "cat", sentence: "\u0000" }) { id } }`, "BAD_USER_INPUT", "card sentence cannot contain a null character"},
		{"create with a sentence in another user's deck", "valid", `mutation { createCard(input: { deckId: "` + strangersDeck.String() + `", front: "猫", back: "cat", sentence: "猫がいる。" }) { id } }`, "NOT_FOUND", "deck not found"},
		{"kanji without an entry", "valid", `mutation { createCard(input: { deckId: "` + ownDeck.String() + `", front: "猫", back: "cat", kanji: [{ kanji: "猫", readings: ["ねこ"] }] }) { id } }`, "BAD_USER_INPUT", "only a word from the dictionary can bring its kanji"},
		{"list another user's deck", "valid", `{ cards(deckId: "` + strangersDeck.String() + `") { id } }`, "NOT_FOUND", "deck not found"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cards := &mockCardRepository{}
			resp := doQuery(t, newCardTestRouter(caller, decks, cards), tt.token, tt.query)
			got := resp.Errors[0]

			if got.Extensions["code"] != tt.wantCode {
				t.Errorf("code = %v, want %s", got.Extensions["code"], tt.wantCode)
			}
			if got.Message != tt.wantMessage {
				t.Errorf("message = %q, want %q", got.Message, tt.wantMessage)
			}
			if len(cards.created) != 0 {
				t.Errorf("expected no card to be created, got %d", len(cards.created))
			}
		})
	}
}

func TestRouter_CreateAndListCards(t *testing.T) {
	caller, deckID := uuid.New(), uuid.New()
	cards := &mockCardRepository{}
	router := newCardTestRouter(caller, map[uuid.UUID]uuid.UUID{deckID: caller}, cards)

	post := func(query string) map[string]any {
		t.Helper()
		body, _ := json.Marshal(map[string]string{"query": query})
		req := httptest.NewRequest(http.MethodPost, "/query", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer valid")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		var resp map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
			t.Fatalf("failed to decode response %q: %v", rec.Body.String(), err)
		}
		if resp["errors"] != nil {
			t.Fatalf("unexpected errors: %s", rec.Body.String())
		}
		return resp["data"].(map[string]any)
	}

	created := post(`mutation { createCard(input: { deckId: "` + deckID.String() + `", front: " 猫 ", back: "cat" }) { id deckId front back } }`)["createCard"].(map[string]any)
	if created["deckId"] != deckID.String() || created["front"] != "猫" || created["back"] != "cat" {
		t.Fatalf("unexpected created card: %v", created)
	}

	listed := post(`{ cards(deckId: "` + deckID.String() + `") { id front } }`)["cards"].([]any)
	if len(listed) != 1 || listed[0].(map[string]any)["id"] != created["id"] {
		t.Fatalf("expected the created card to be listed, got %v", listed)
	}
}

// covers: spec 0006 AC-6
func TestRouter_CreateCardPassesTheRequestID(t *testing.T) {
	caller, deckID, requestID := uuid.New(), uuid.New(), uuid.New()
	cards := &mockCardRepository{}
	router := newCardTestRouter(caller, map[uuid.UUID]uuid.UUID{deckID: caller}, cards)
	create := func(extra string) string {
		return `mutation { createCard(input: { deckId: "` + deckID.String() + `", front: "猫", back: "cat"` + extra + ` }) { id } }`
	}

	var out any
	postData(t, router, create(`, requestId: "`+requestID.String()+`"`), &out)
	postData(t, router, create(`, requestId: null`), &out)
	postData(t, router, create(""), &out)

	if got := cards.requestIDs; len(got) != 3 || got[0] == nil || *got[0] != requestID || got[1] != nil || got[2] != nil {
		t.Fatalf("expected request IDs [%v nil nil], got %v", requestID, got)
	}
}

// covers: spec 0007 AC-2, AC-3, AC-10, AC-11
func TestRouter_CardReading(t *testing.T) {
	caller, deckID := uuid.New(), uuid.New()
	router := newCardTestRouter(caller, map[uuid.UUID]uuid.UUID{deckID: caller}, &mockCardRepository{})
	type reply struct {
		ID      string
		Reading *string
	}
	expect := func(t *testing.T, got reply, want string) {
		t.Helper()
		if want == "" && got.Reading != nil {
			t.Fatalf("expected a null reading, got %q", *got.Reading)
		}
		if want != "" && (got.Reading == nil || *got.Reading != want) {
			t.Fatalf("expected reading %q, got %v", want, got.Reading)
		}
	}
	create := func(t *testing.T, extra string) reply {
		t.Helper()
		var out struct{ CreateCard reply }
		postData(t, router, `mutation { createCard(input: { deckId: "`+deckID.String()+`", front: "猫", back: "cat"`+extra+` }) { id reading } }`, &out)
		return out.CreateCard
	}

	for _, tt := range []struct{ name, input, created, updated string }{
		{"left out", "", "", "ねこ"},
		{"null", ", reading: null", "", "ねこ"},
		{"empty", `, reading: ""`, "", ""},
		{"kana", `, reading: " いぬ "`, "いぬ", "いぬ"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			expect(t, create(t, tt.input), tt.created)

			card := create(t, `, reading: "ねこ"`)
			var out struct{ UpdateCard reply }
			postData(t, router, `mutation { updateCard(input: { cardId: "`+card.ID+`", front: "猫", back: "cat"`+tt.input+` }) { id reading } }`, &out)
			expect(t, out.UpdateCard, tt.updated)
		})
	}
}

// covers: spec 0014 AC-2, AC-3, AC-6, AC-10, AC-11
func TestRouter_CardSentence(t *testing.T) {
	caller, deckID := uuid.New(), uuid.New()
	cards := &mockCardRepository{}
	router := newCardTestRouter(caller, map[uuid.UUID]uuid.UUID{deckID: caller}, cards)
	type reply struct {
		ID       string
		Sentence *string
	}
	// text tells null and an empty text apart.
	text := func(sentence *string) string {
		if sentence == nil {
			return "null"
		}
		return strconv.Quote(*sentence)
	}
	create := func(t *testing.T, extra string) reply {
		t.Helper()
		var out struct{ CreateCard reply }
		postData(t, router, `mutation { createCard(input: { deckId: "`+deckID.String()+`", front: "猫", back: "cat"`+extra+` }) { id sentence } }`, &out)
		return out.CreateCard
	}
	update := func(cardID, extra string) string {
		return `mutation { updateCard(input: { cardId: "` + cardID + `", front: "猫", back: "cat"` + extra + ` }) { id sentence } }`
	}

	for _, tt := range []struct{ name, input, created, updated string }{
		{"left out", "", "null", `"猫がいる。"`},
		{"null", ", sentence: null", "null", `"猫がいる。"`},
		{"empty", `, sentence: ""`, "null", "null"},
		{"a sentence", `, sentence: " 猫が寝ている。 "`, `"猫が寝ている。"`, `"猫が寝ている。"`},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := text(create(t, tt.input).Sentence); got != tt.created {
				t.Errorf("createCard: got %s, want %s", got, tt.created)
			}

			card := create(t, `, sentence: "猫がいる。"`)
			var out struct{ UpdateCard reply }
			postData(t, router, update(card.ID, tt.input), &out)
			if got := text(out.UpdateCard.Sentence); got != tt.updated {
				t.Errorf("updateCard: got %s, want %s", got, tt.updated)
			}
		})
	}

	t.Run("refused on a kanji card", func(t *testing.T) {
		card, err := carddomain.NewCard(deckID, "猫", "cat", created)
		if err != nil {
			t.Fatal(err)
		}
		card.KanjiWord = "子猫"
		cards.created = append(cards.created, card)

		got := doQuery(t, router, "valid", update(card.ID.String(), `, sentence: "子猫がいる。"`)).Errors[0]

		if got.Extensions["code"] != "BAD_USER_INPUT" || got.Message != "a kanji card can't have a sentence, add it to a word" || card.Sentence != "" {
			t.Errorf("got %v %q and the sentence %q", got.Extensions["code"], got.Message, card.Sentence)
		}
	})
}

func TestRouter_UpdateAndDeleteCardErrors(t *testing.T) {
	caller := uuid.New()
	ownDeck, strangersDeck := uuid.New(), uuid.New()
	decks := map[uuid.UUID]uuid.UUID{ownDeck: caller, strangersDeck: uuid.New()}

	update := func(cardID, front string) string {
		return `mutation { updateCard(input: { cardId: "` + cardID + `", front: "` + front + `", back: "dog" }) { id } }`
	}
	updateSentence := func(cardID uuid.UUID, sentence string) string {
		return `mutation { updateCard(input: { cardId: "` + cardID.String() + `", front: "犬", back: "dog", sentence: "` + sentence + `" }) { id } }`
	}
	remove := func(cardID string) string { return `mutation { deleteCard(cardId: "` + cardID + `") }` }

	own, err := carddomain.NewCard(ownDeck, "猫", "cat", created)
	if err != nil {
		t.Fatalf("failed to build card: %v", err)
	}
	strangers, err := carddomain.NewCard(strangersDeck, "猫", "cat", created)
	if err != nil {
		t.Fatalf("failed to build card: %v", err)
	}

	tests := []struct {
		name        string
		token       string
		query       string
		wantCode    string
		wantMessage string
	}{
		{"update without token", "", update(own.ID.String(), "犬"), "UNAUTHENTICATED", "unauthenticated"},
		{"update with malformed id", "valid", update("not-a-uuid", "犬"), "BAD_USER_INPUT", "invalid id"},
		{"update with blank front", "valid", update(own.ID.String(), " "), "BAD_USER_INPUT", "card front cannot be empty"},
		{"update with a reading in kanji", "valid", `mutation { updateCard(input: { cardId: "` + own.ID.String() + `", front: "犬", back: "dog", reading: "犬" }) { id } }`, "BAD_USER_INPUT", "card reading must be in kana, with spaces and punctuation if you need them"},
		{"update another user's card", "valid", update(strangers.ID.String(), "犬"), "NOT_FOUND", "card not found"},
		{"update the reading of another user's card", "valid", `mutation { updateCard(input: { cardId: "` + strangers.ID.String() + `", front: "犬", back: "dog", reading: "いぬ" }) { id } }`, "NOT_FOUND", "card not found"},
		{"update with a sentence over the length limit", "valid", updateSentence(own.ID, strings.Repeat("猫", carddomain.MaxCardSideLength+1)), "BAD_USER_INPUT", "card sentence cannot exceed 1000 characters"},
		{"update the sentence of another user's card", "valid", updateSentence(strangers.ID, "犬がいる。"), "NOT_FOUND", "card not found"},
		{"update a missing card looks the same", "valid", update(uuid.NewString(), "犬"), "NOT_FOUND", "card not found"},
		{"delete without token", "", remove(own.ID.String()), "UNAUTHENTICATED", "unauthenticated"},
		{"delete with malformed id", "valid", remove("not-a-uuid"), "BAD_USER_INPUT", "invalid id"},
		{"delete another user's card", "valid", remove(strangers.ID.String()), "NOT_FOUND", "card not found"},
		{"delete a missing card looks the same", "valid", remove(uuid.NewString()), "NOT_FOUND", "card not found"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cards := &mockCardRepository{created: []*carddomain.Card{own, strangers}}
			got := doQuery(t, newCardTestRouter(caller, decks, cards), tt.token, tt.query).Errors[0]

			if got.Extensions["code"] != tt.wantCode || got.Message != tt.wantMessage {
				t.Errorf("got %v %q, want %s %q", got.Extensions["code"], got.Message, tt.wantCode, tt.wantMessage)
			}
			if len(cards.created) != 2 || own.Front != "猫" || strangers.Front != "猫" {
				t.Errorf("expected both cards to stay the same, got %+v", cards.created)
			}
		})
	}
}

func TestRouter_UpdateThenDeleteCard(t *testing.T) {
	caller, deckID := uuid.New(), uuid.New()
	card, err := carddomain.NewCard(deckID, "猫", "cat", created)
	if err != nil {
		t.Fatalf("failed to build card: %v", err)
	}
	router := newCardTestRouter(caller, map[uuid.UUID]uuid.UUID{deckID: caller},
		&mockCardRepository{created: []*carddomain.Card{card}})
	id := card.ID.String()

	var updated struct {
		UpdateCard struct{ ID, DeckID, Front, Back string }
	}
	postData(t, router, `mutation { updateCard(input: { cardId: "`+id+`", front: " 犬 ", back: "dog" }) { id deckId front back } }`, &updated)
	if got := updated.UpdateCard; got.ID != id || got.DeckID != deckID.String() || got.Front != "犬" || got.Back != "dog" {
		t.Fatalf("unexpected updated card: %+v", got)
	}

	remove := `mutation { deleteCard(cardId: "` + id + `") }`
	var deleted struct{ DeleteCard string }
	postData(t, router, remove, &deleted)
	if deleted.DeleteCard != id {
		t.Fatalf("expected the deleted card's ID, got %q", deleted.DeleteCard)
	}

	if code := doQuery(t, router, "valid", remove).Errors[0].Extensions["code"]; code != "NOT_FOUND" {
		t.Fatalf("second delete: code = %v, want NOT_FOUND", code)
	}
}

func TestRouter_RenameDeck(t *testing.T) {
	caller := uuid.New()
	own := deckdomain.Deck{ID: uuid.New(), OwnerID: caller, Name: "JLTP N5"}
	strangers := deckdomain.Deck{ID: uuid.New(), OwnerID: uuid.New(), Name: "Private"}
	var saved []string
	container := newCardTestContainer(caller, nil, &mockCardRepository{})
	container.DeckService = deckservices.NewDeckService(&mockDeckRepository{
		GetByIDFn: func(_ context.Context, id uuid.UUID) (*deckdomain.Deck, error) {
			for _, deck := range []deckdomain.Deck{own, strangers} {
				if deck.ID == id {
					return &deck, nil
				}
			}
			return nil, nil
		},
		UpdateFn: func(_ context.Context, deck *deckdomain.Deck) (bool, error) {
			saved = append(saved, deck.ID.String()+" "+deck.Name)
			return true, nil
		},
	})
	router := NewRouter(resolvers.New(container), slog.New(slog.NewTextHandler(&bytes.Buffer{}, nil)), RouterOptions{})
	rename := func(deckID, name string) string {
		return `mutation { renameDeck(input: { deckId: "` + deckID + `", name: "` + name + `" }) { id name } }`
	}

	for _, tt := range []struct{ name, token, query, wantCode, wantMessage string }{
		{"without token", "", rename(own.ID.String(), "x"), "UNAUTHENTICATED", "unauthenticated"},
		{"malformed id", "valid", rename("not-a-uuid", "x"), "BAD_USER_INPUT", "invalid id"},
		{"blank name", "valid", rename(own.ID.String(), " "), "BAD_USER_INPUT", "deck name cannot be empty"},
		{"name too long", "valid", rename(own.ID.String(), strings.Repeat("漢", 101)), "BAD_USER_INPUT", "deck name cannot exceed 100 characters"},
		{"another user's deck", "valid", rename(strangers.ID.String(), "x"), "NOT_FOUND", "deck not found"},
		{"a missing deck looks the same", "valid", rename(uuid.NewString(), "x"), "NOT_FOUND", "deck not found"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got := doQuery(t, router, tt.token, tt.query).Errors[0]
			if got.Extensions["code"] != tt.wantCode || got.Message != tt.wantMessage {
				t.Errorf("got %v %q, want %s %q", got.Extensions["code"], got.Message, tt.wantCode, tt.wantMessage)
			}
			if len(saved) != 0 {
				t.Errorf("expected nothing to be saved, got %v", saved)
			}
		})
	}

	var renamed struct{ RenameDeck struct{ ID, Name string } }
	postData(t, router, rename(own.ID.String(), "JLPT N5"), &renamed)
	if got := renamed.RenameDeck; got.ID != own.ID.String() || got.Name != "JLPT N5" {
		t.Errorf("unexpected renamed deck: %+v", got)
	}
	if want := own.ID.String() + " JLPT N5"; len(saved) != 1 || saved[0] != want {
		t.Errorf("saved = %v, want [%s]", saved, want)
	}
}

// TestRouter_DeckCardsAreBatched is the N+1 regression test: listing 50 decks
// with their cards must load all cards with ONE repository query, not 50.
func TestRouter_DeckCardsAreBatched(t *testing.T) {
	caller := uuid.New()
	decks := map[uuid.UUID]uuid.UUID{}
	cards := &mockCardRepository{}
	for i := range 50 {
		deckID := uuid.New()
		decks[deckID] = caller
		if i%2 == 0 { // half the decks have a card, half are empty
			card, err := carddomain.NewCard(deckID, "front-"+deckID.String(), "back", created)
			if err != nil {
				t.Fatalf("failed to build card: %v", err)
			}
			cards.created = append(cards.created, card)
		}
	}
	router := newCardTestRouter(caller, decks, cards)

	body, _ := json.Marshal(map[string]string{"query": `{ decks { id cards { deckId front } } }`})
	req := httptest.NewRequest(http.MethodPost, "/query", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer valid")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	var resp struct {
		Data struct {
			Decks []struct {
				ID    string `json:"id"`
				Cards []struct {
					DeckID string `json:"deckId"`
					Front  string `json:"front"`
				} `json:"cards"`
			} `json:"decks"`
		} `json:"data"`
		Errors []any `json:"errors"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to decode response %q: %v", rec.Body.String(), err)
	}
	if resp.Errors != nil {
		t.Fatalf("unexpected errors: %s", rec.Body.String())
	}

	if cards.listByDecksCalls != 1 || cards.listByDeckCalls != 0 {
		t.Fatalf("expected 1 batched cards query for 50 decks, got %d batched and %d per-deck queries",
			cards.listByDecksCalls, cards.listByDeckCalls)
	}

	if len(resp.Data.Decks) != 50 {
		t.Fatalf("expected 50 decks, got %d", len(resp.Data.Decks))
	}
	withCards := 0
	for _, deck := range resp.Data.Decks {
		if deck.Cards == nil {
			t.Fatalf("deck %s: cards must be [] not null", deck.ID)
		}
		for _, card := range deck.Cards {
			if card.DeckID != deck.ID || card.Front != "front-"+deck.ID {
				t.Fatalf("deck %s received another deck's card: %+v", deck.ID, card)
			}
		}
		if len(deck.Cards) > 0 {
			withCards++
		}
	}
	if withCards != 25 {
		t.Fatalf("expected 25 decks with a card, got %d", withCards)
	}
}

// TestRouter_DeckCardCountsAreBatched is the N+1 regression test for
// Deck.cardCount: counting the cards of 50 decks is ONE repository query, and
// it never loads the cards themselves.
func TestRouter_DeckCardCountsAreBatched(t *testing.T) {
	caller := uuid.New()
	decks := map[uuid.UUID]uuid.UUID{}
	cards := &mockCardRepository{}
	for i := range 50 {
		deckID := uuid.New()
		decks[deckID] = caller
		for range i % 3 { // 0, 1 or 2 cards per deck
			card, err := carddomain.NewCard(deckID, "front", "back", created)
			if err != nil {
				t.Fatalf("failed to build card: %v", err)
			}
			cards.created = append(cards.created, card)
		}
	}
	router := newCardTestRouter(caller, decks, cards)

	var data struct {
		Decks []struct {
			ID        string `json:"id"`
			CardCount int    `json:"cardCount"`
		} `json:"decks"`
	}
	postData(t, router, `{ decks { id cardCount } }`, &data)

	if cards.countCalls != 1 || cards.listByDecksCalls != 0 || cards.listByDeckCalls != 0 {
		t.Fatalf("expected 1 count query and no card loads, got %d counts, %d batched and %d per-deck loads",
			cards.countCalls, cards.listByDecksCalls, cards.listByDeckCalls)
	}
	if len(data.Decks) != 50 {
		t.Fatalf("expected 50 decks, got %d", len(data.Decks))
	}
	want := map[string]int{}
	for _, card := range cards.created {
		want[card.DeckID.String()]++
	}
	for _, deck := range data.Decks {
		if deck.CardCount != want[deck.ID] {
			t.Fatalf("deck %s: expected %d cards, got %d", deck.ID, want[deck.ID], deck.CardCount)
		}
	}
}
