package server

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	carddomain "github.com/JosePintos/tora/apps/api/internal/card/domain"
	"github.com/JosePintos/tora/apps/api/internal/interfaces/graphql/resolvers"
	reviewservices "github.com/JosePintos/tora/apps/api/internal/review/application/services"
	reviewdomain "github.com/JosePintos/tora/apps/api/internal/review/domain"
	"github.com/JosePintos/tora/apps/api/internal/review/infrastructure/cardaccess"
	"github.com/JosePintos/tora/apps/api/internal/review/infrastructure/fsrs"
	"github.com/google/uuid"
)

var reviewNow = time.Date(2026, time.March, 2, 8, 30, 0, 0, time.UTC)

type fixedClock struct{ now time.Time }

func (c fixedClock) Now() time.Time { return c.now }

// mockReviewRepository keeps schedules in memory. saveErr makes SaveReview
// fail, as a lost optimistic-locking race would.
type mockReviewRepository struct {
	schedules map[uuid.UUID]reviewdomain.Schedule
	saved     int
	saveErr   error
}

func (m *mockReviewRepository) GetSchedule(_ context.Context, _, cardID uuid.UUID) (*reviewdomain.Schedule, error) {
	if schedule, ok := m.schedules[cardID]; ok {
		return &schedule, nil
	}
	return nil, nil
}

func (m *mockReviewRepository) SaveReview(_ context.Context, _ *reviewdomain.Review, after reviewdomain.Schedule) error {
	if m.saveErr != nil {
		return m.saveErr
	}
	m.saved++
	m.schedules[after.CardID] = after
	return nil
}

func (m *mockReviewRepository) ListReviews(context.Context, uuid.UUID, uuid.UUID) ([]*reviewdomain.Review, error) {
	return nil, nil
}

// newReviewTestRouter wires the real deck, card and review services, the real
// adapters between them and the real FSRS scheduler, over in-memory
// repositories and a fixed clock.
func newReviewTestRouter(caller uuid.UUID, decks map[uuid.UUID]uuid.UUID, cards *mockCardRepository, reviews *mockReviewRepository) http.Handler {
	container := newCardTestContainer(caller, decks, cards)
	container.ReviewService = reviewservices.NewReviewService(
		reviews,
		fsrs.New(),
		cardaccess.New(container.CardService),
		fixedClock{now: reviewNow},
	)
	return NewRouter(resolvers.New(container), slog.New(slog.NewTextHandler(&bytes.Buffer{}, nil)), RouterOptions{})
}

func answerCard(cardID, rating string) string {
	return `mutation { answerCard(input: { cardId: "` + cardID + `", rating: ` + rating + ` }) { cardId state due reps lapses lastReview } }`
}

func TestRouter_AnswerCardErrors(t *testing.T) {
	caller, stranger := uuid.New(), uuid.New()
	ownDeck, strangersDeck := uuid.New(), uuid.New()
	decks := map[uuid.UUID]uuid.UUID{ownDeck: caller, strangersDeck: stranger}

	newCard := func(deckID uuid.UUID) *carddomain.Card {
		card, err := carddomain.NewCard(deckID, "猫", "cat")
		if err != nil {
			t.Fatalf("failed to build card: %v", err)
		}
		return card
	}
	ownCard, strangersCard := newCard(ownDeck), newCard(strangersDeck)

	tests := []struct {
		name        string
		token       string
		query       string
		saveErr     error
		wantCode    string
		wantMessage string
	}{
		{"without token", "", answerCard(ownCard.ID.String(), "GOOD"), nil, "UNAUTHENTICATED", "unauthenticated"},
		{"malformed card id", "valid", answerCard("not-a-uuid", "GOOD"), nil, "BAD_USER_INPUT", "invalid id"},
		{"another user's card", "valid", answerCard(strangersCard.ID.String(), "GOOD"), nil, "NOT_FOUND", "card not found"},
		{"a missing card looks the same", "valid", answerCard(uuid.NewString(), "GOOD"), nil, "NOT_FOUND", "card not found"},
		{"answered elsewhere in between", "valid", answerCard(ownCard.ID.String(), "GOOD"), reviewdomain.ErrReviewConflict, "CONFLICT", reviewdomain.ErrReviewConflict.Error()},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cards := &mockCardRepository{created: []*carddomain.Card{ownCard, strangersCard}}
			reviews := &mockReviewRepository{schedules: map[uuid.UUID]reviewdomain.Schedule{}, saveErr: tt.saveErr}

			resp := doQuery(t, newReviewTestRouter(caller, decks, cards, reviews), tt.token, tt.query)
			got := resp.Errors[0]

			if got.Extensions["code"] != tt.wantCode {
				t.Errorf("code = %v, want %s", got.Extensions["code"], tt.wantCode)
			}
			if got.Message != tt.wantMessage {
				t.Errorf("message = %q, want %q", got.Message, tt.wantMessage)
			}
			if reviews.saved != 0 {
				t.Errorf("expected nothing saved, got %d saves", reviews.saved)
			}
		})
	}
}

// An unknown rating never reaches the resolver: gqlgen rejects it while
// validating the operation, whether it's written inline or sent as a variable.
func TestRouter_AnswerCardRejectsUnknownRating(t *testing.T) {
	caller, deckID := uuid.New(), uuid.New()
	router := newReviewTestRouter(caller, map[uuid.UUID]uuid.UUID{deckID: caller}, &mockCardRepository{},
		&mockReviewRepository{schedules: map[uuid.UUID]reviewdomain.Schedule{}})

	t.Run("inline", func(t *testing.T) {
		resp := doQuery(t, router, "valid", answerCard(uuid.NewString(), "PERFECT"))
		if code := resp.Errors[0].Extensions["code"]; code != "GRAPHQL_VALIDATION_FAILED" {
			t.Fatalf("code = %v, want GRAPHQL_VALIDATION_FAILED", code)
		}
	})

	t.Run("variable", func(t *testing.T) {
		body, _ := json.Marshal(map[string]any{
			"query":     `mutation($r: Rating!) { answerCard(input: { cardId: "` + uuid.NewString() + `", rating: $r }) { due } }`,
			"variables": map[string]any{"r": "PERFECT"},
		})
		req := httptest.NewRequest(http.MethodPost, "/query", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer valid")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		var resp graphqlResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil || len(resp.Errors) != 1 {
			t.Fatalf("expected exactly one error, got %s", rec.Body.String())
		}
		if code := resp.Errors[0].Extensions["code"]; code != "GRAPHQL_VALIDATION_FAILED" {
			t.Fatalf("code = %v, want GRAPHQL_VALIDATION_FAILED (%s)", code, rec.Body.String())
		}
	})
}

func TestRouter_AnswerCard(t *testing.T) {
	caller, deckID := uuid.New(), uuid.New()
	card, err := carddomain.NewCard(deckID, "猫", "cat")
	if err != nil {
		t.Fatalf("failed to build card: %v", err)
	}
	reviews := &mockReviewRepository{schedules: map[uuid.UUID]reviewdomain.Schedule{}}
	router := newReviewTestRouter(caller, map[uuid.UUID]uuid.UUID{deckID: caller},
		&mockCardRepository{created: []*carddomain.Card{card}}, reviews)

	body, _ := json.Marshal(map[string]string{"query": answerCard(card.ID.String(), "GOOD")})
	req := httptest.NewRequest(http.MethodPost, "/query", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer valid")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	var resp struct {
		Data struct {
			AnswerCard struct {
				CardID     string  `json:"cardId"`
				State      string  `json:"state"`
				Due        string  `json:"due"`
				Reps       int     `json:"reps"`
				Lapses     int     `json:"lapses"`
				LastReview *string `json:"lastReview"`
			} `json:"answerCard"`
		} `json:"data"`
		Errors []any `json:"errors"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to decode response %q: %v", rec.Body.String(), err)
	}
	if resp.Errors != nil {
		t.Fatalf("unexpected errors: %s", rec.Body.String())
	}

	got := resp.Data.AnswerCard
	// A first answer of Good starts the learning steps: FSRS's exact interval
	// isn't asserted, only that the card comes back later.
	if got.CardID != card.ID.String() || got.State != "LEARNING" || got.Reps != 1 || got.Lapses != 0 {
		t.Fatalf("unexpected schedule: %+v", got)
	}
	if got.LastReview == nil || *got.LastReview != reviewNow.Format(time.RFC3339) {
		t.Fatalf("expected lastReview to be the clock's time, got %v", got.LastReview)
	}
	due, err := time.Parse(time.RFC3339, got.Due)
	if err != nil || !due.After(reviewNow) {
		t.Fatalf("expected due after %v, got %q", reviewNow, got.Due)
	}
	if reviews.saved != 1 {
		t.Fatalf("expected the answer to be saved once, got %d", reviews.saved)
	}
}
