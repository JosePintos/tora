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
	"strings"
	"testing"
	"time"

	carddomain "github.com/JosePintos/tora/apps/api/internal/card/domain"
	"github.com/JosePintos/tora/apps/api/internal/interfaces/graphql/resolvers"
	"github.com/JosePintos/tora/apps/api/internal/review/application/ports"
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
// fail, as a lost optimistic-locking race would. unreviewed is what ListNew
// pages through (the SQL behind it is covered by the integration tests).
// firstReviews are the times of the log's first reviews, and laterReviews of
// its other ones.
type mockReviewRepository struct {
	schedules    map[uuid.UUID]reviewdomain.Schedule
	unreviewed   []reviewdomain.Schedule
	firstReviews []time.Time
	laterReviews []time.Time
	saved        int
	saveErr      error
	statsErr     error
}

func (m *mockReviewRepository) GetSchedule(_ context.Context, _, cardID uuid.UUID) (*reviewdomain.Schedule, error) {
	if schedule, ok := m.schedules[cardID]; ok {
		return &schedule, nil
	}
	return nil, nil
}

func (m *mockReviewRepository) ListStates(context.Context, uuid.UUID, []uuid.UUID) (map[uuid.UUID]reviewdomain.State, error) {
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

func (m *mockReviewRepository) ListDue(_ context.Context, _ uuid.UUID, now time.Time, after *ports.Position, limit int) ([]reviewdomain.Schedule, error) {
	var due []reviewdomain.Schedule
	for _, schedule := range m.schedules {
		if schedule.IsDue(now) {
			due = append(due, schedule)
		}
	}
	return keysetPage(due, after, limit), nil
}

func (m *mockReviewRepository) CountFirstReviewsSince(_ context.Context, _ uuid.UUID, since time.Time) (int, error) {
	count := 0
	for _, reviewedAt := range m.firstReviews {
		if !reviewedAt.Before(since) {
			count++
		}
	}
	return count, nil
}

func (m *mockReviewRepository) ListNew(_ context.Context, _ uuid.UUID, maxTotal int, after *ports.Position, limit int) ([]reviewdomain.Schedule, error) {
	return keysetPage(keysetPage(m.unreviewed, nil, maxTotal), after, limit), nil
}

func (m *mockReviewRepository) GetStats(_ context.Context, _ uuid.UUID, now, startOfDay time.Time) (reviewdomain.StudyStats, error) {
	if m.statsErr != nil {
		return reviewdomain.StudyStats{}, m.statsErr
	}
	stats := reviewdomain.StudyStats{Cards: reviewdomain.CardsByState{New: len(m.unreviewed)}}
	for _, schedule := range m.schedules {
		if schedule.IsDue(now) {
			stats.DueNow++
		}
		switch schedule.State {
		case reviewdomain.StateLearning:
			stats.Cards.Learning++
		case reviewdomain.StateReview:
			stats.Cards.Review++
		case reviewdomain.StateRelearning:
			stats.Cards.Relearning++
		}
	}
	for _, reviewedAt := range m.firstReviews {
		if !reviewedAt.Before(startOfDay) {
			stats.StartedToday++
			stats.ReviewedToday++
		}
	}
	for _, reviewedAt := range m.laterReviews {
		if !reviewedAt.Before(startOfDay) {
			stats.ReviewedToday++
		}
	}
	return stats, nil
}

// keysetPage does in memory what the SQL does: order by (Due, CardID) and
// return up to limit schedules strictly after the position.
func keysetPage(schedules []reviewdomain.Schedule, after *ports.Position, limit int) []reviewdomain.Schedule {
	compare := func(a, b ports.Position) int {
		if c := a.Due.Compare(b.Due); c != 0 {
			return c
		}
		// Postgres compares UUIDs byte by byte.
		return bytes.Compare(a.CardID[:], b.CardID[:])
	}
	position := func(s reviewdomain.Schedule) ports.Position {
		return ports.Position{Due: s.Due, CardID: s.CardID}
	}

	sorted := slices.Clone(schedules)
	slices.SortFunc(sorted, func(a, b reviewdomain.Schedule) int { return compare(position(a), position(b)) })

	var page []reviewdomain.Schedule
	for _, schedule := range sorted {
		if after != nil && compare(position(schedule), *after) <= 0 {
			continue
		}
		if len(page) == limit {
			break
		}
		page = append(page, schedule)
	}
	return page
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
		card, err := carddomain.NewCard(deckID, "猫", "cat", created)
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
	card, err := carddomain.NewCard(deckID, "猫", "cat", created)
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

// postData sends query as the authenticated caller and decodes data into out,
// failing on any GraphQL error.
func postData(t *testing.T, router http.Handler, query string, out any) {
	t.Helper()
	body, _ := json.Marshal(map[string]string{"query": query})
	req := httptest.NewRequest(http.MethodPost, "/query", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer valid")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	var resp struct {
		Data   json.RawMessage `json:"data"`
		Errors []any           `json:"errors"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to decode response %q: %v", rec.Body.String(), err)
	}
	if resp.Errors != nil {
		t.Fatalf("unexpected errors: %s", rec.Body.String())
	}
	if err := json.Unmarshal(resp.Data, out); err != nil {
		t.Fatalf("failed to decode data %s: %v", resp.Data, err)
	}
}

type connectionPage struct {
	Edges []struct {
		Cursor string `json:"cursor"`
		Node   struct {
			Card struct {
				ID    string `json:"id"`
				Front string `json:"front"`
			} `json:"card"`
			Schedule struct {
				CardID string `json:"cardId"`
				State  string `json:"state"`
			} `json:"schedule"`
		} `json:"node"`
	} `json:"edges"`
	PageInfo struct {
		HasNextPage bool    `json:"hasNextPage"`
		EndCursor   *string `json:"endCursor"`
	} `json:"pageInfo"`
}

func listQuery(field string, first int, after *string) string {
	args := fmt.Sprintf("first: %d", first)
	if after != nil {
		args += fmt.Sprintf(", after: %q", *after)
	}
	return `{ ` + field + `(` + args + `) { edges { cursor node { card { id front } schedule { cardId state } } } pageInfo { hasNextPage endCursor } } }`
}

// newReviewedCards stores n cards in deckID with schedules due one hour apart,
// the first one due earliest; due ones are due before reviewNow.
func newReviewedCards(t *testing.T, caller, deckID uuid.UUID, n int, firstDue time.Time) ([]*carddomain.Card, map[uuid.UUID]reviewdomain.Schedule) {
	t.Helper()
	cards := make([]*carddomain.Card, n)
	schedules := map[uuid.UUID]reviewdomain.Schedule{}
	for i := range n {
		card, err := carddomain.NewCard(deckID, fmt.Sprintf("card %d", i), "back", created)
		if err != nil {
			t.Fatalf("failed to build card: %v", err)
		}
		cards[i] = card
		due := firstDue.Add(time.Duration(i) * time.Hour)
		schedules[card.ID] = reviewdomain.Schedule{
			UserID: caller, CardID: card.ID, State: reviewdomain.StateReview,
			Due: due, Stability: 3, Difficulty: 5, Reps: 2, LastReview: due.Add(-72 * time.Hour),
		}
	}
	return cards, schedules
}

// TestRouter_DueCardsPages walks every page with the cursors the API returns:
// each due card once, most overdue first, cards loaded with one batched query
// per page, and nothing that isn't due yet.
func TestRouter_DueCardsPages(t *testing.T) {
	caller, deckID := uuid.New(), uuid.New()
	// 5 cards are due (the last at reviewNow exactly), 2 are due later.
	cards, schedules := newReviewedCards(t, caller, deckID, 7, reviewNow.Add(-4*time.Hour))
	cardRepo := &mockCardRepository{created: cards}
	router := newReviewTestRouter(caller, map[uuid.UUID]uuid.UUID{deckID: caller}, cardRepo,
		&mockReviewRepository{schedules: schedules})

	var fronts []string
	var after *string
	pages := 0
	for {
		var data struct {
			DueCards connectionPage `json:"dueCards"`
		}
		postData(t, router, listQuery("dueCards", 2, after), &data)
		pages++
		for _, edge := range data.DueCards.Edges {
			if edge.Node.Card.ID != edge.Node.Schedule.CardID || edge.Node.Schedule.State != "REVIEW" {
				t.Fatalf("edge with mismatched card and schedule: %+v", edge)
			}
			fronts = append(fronts, edge.Node.Card.Front)
		}
		if !data.DueCards.PageInfo.HasNextPage {
			break
		}
		if pages > 5 {
			t.Fatal("pagination doesn't end")
		}
		after = data.DueCards.PageInfo.EndCursor
	}

	if want := []string{"card 0", "card 1", "card 2", "card 3", "card 4"}; !slices.Equal(fronts, want) {
		t.Fatalf("expected %v, got %v", want, fronts)
	}
	if pages != 3 || cardRepo.listByIDsCalls != 3 {
		t.Fatalf("expected 3 pages with one batched card query each, got %d pages and %d queries", pages, cardRepo.listByIDsCalls)
	}
}

func TestRouter_NewCards(t *testing.T) {
	caller, deckID := uuid.New(), uuid.New()
	card, err := carddomain.NewCard(deckID, "猫", "cat", created)
	if err != nil {
		t.Fatalf("failed to build card: %v", err)
	}
	reviews := &mockReviewRepository{
		schedules:  map[uuid.UUID]reviewdomain.Schedule{},
		unreviewed: []reviewdomain.Schedule{reviewdomain.NewSchedule(caller, card.ID, card.CreatedAt)},
	}
	router := newReviewTestRouter(caller, map[uuid.UUID]uuid.UUID{deckID: caller},
		&mockCardRepository{created: []*carddomain.Card{card}}, reviews)

	var data struct {
		NewCards connectionPage `json:"newCards"`
	}
	postData(t, router, listQuery("newCards", 10, nil), &data)

	edges := data.NewCards.Edges
	if len(edges) != 1 || edges[0].Node.Card.Front != "猫" || edges[0].Node.Schedule.State != "NEW" {
		t.Fatalf("expected the one new card, got %+v", edges)
	}
	if data.NewCards.PageInfo.HasNextPage || *data.NewCards.PageInfo.EndCursor != edges[0].Cursor {
		t.Fatalf("unexpected pageInfo %+v", data.NewCards.PageInfo)
	}
}

// TestRouter_NewCardsDailyLimit pages through more new cards than the user can
// start today. Whatever the page size, all pages together stop at the limit.
func TestRouter_NewCardsDailyLimit(t *testing.T) {
	midnight := reviewdomain.StartOfDay(reviewNow)
	startedToday := func(n int) []time.Time {
		// One review just before midnight never counts towards today.
		times := []time.Time{midnight.Add(-time.Microsecond)}
		for i := range n {
			times = append(times, midnight.Add(time.Duration(i)*time.Minute))
		}
		return times
	}

	tests := []struct {
		name      string
		started   int
		pageSize  int
		wantPages []int
	}{
		{"nothing started today", 0, 50, []int{20}},
		{"3 started, one large page", 3, 50, []int{17}},
		{"3 started, small pages can't pass the limit", 3, 10, []int{10, 7}},
		{"3 started, the last page is exactly full", 3, 17, []int{17}},
		{"limit reached", 20, 50, []int{0}},
		{"over the soft limit", 22, 50, []int{0}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			caller, deckID := uuid.New(), uuid.New()
			cards := make([]*carddomain.Card, 30)
			unreviewed := make([]reviewdomain.Schedule, len(cards))
			for i := range cards {
				card, err := carddomain.NewCard(deckID, fmt.Sprintf("card %d", i), "back", created)
				if err != nil {
					t.Fatalf("failed to build card: %v", err)
				}
				cards[i] = card
				unreviewed[i] = reviewdomain.NewSchedule(caller, card.ID, reviewNow.Add(time.Duration(i-100)*time.Hour))
			}
			router := newReviewTestRouter(caller, map[uuid.UUID]uuid.UUID{deckID: caller},
				&mockCardRepository{created: cards},
				&mockReviewRepository{
					schedules:    map[uuid.UUID]reviewdomain.Schedule{},
					unreviewed:   unreviewed,
					firstReviews: startedToday(tt.started),
				})

			var pages []int
			var after *string
			for {
				var data struct {
					NewCards connectionPage `json:"newCards"`
				}
				postData(t, router, listQuery("newCards", tt.pageSize, after), &data)
				pages = append(pages, len(data.NewCards.Edges))
				if !data.NewCards.PageInfo.HasNextPage {
					break
				}
				if len(pages) > 5 {
					t.Fatal("pagination doesn't end")
				}
				after = data.NewCards.PageInfo.EndCursor
			}
			if !slices.Equal(pages, tt.wantPages) {
				t.Fatalf("expected pages of %v cards, got %v", tt.wantPages, pages)
			}
		})
	}
}

// The daily limit is soft: it only decides what newCards offers. A user at the
// limit who answers a new card anyway, by its ID, keeps that answer
// (docs/adrs/review-scheduling.md).
func TestRouter_AnswerCardIsAcceptedAtTheDailyLimit(t *testing.T) {
	caller, deckID := uuid.New(), uuid.New()
	card, err := carddomain.NewCard(deckID, "猫", "cat", created)
	if err != nil {
		t.Fatalf("failed to build card: %v", err)
	}
	reviews := &mockReviewRepository{
		schedules:    map[uuid.UUID]reviewdomain.Schedule{},
		unreviewed:   []reviewdomain.Schedule{reviewdomain.NewSchedule(caller, card.ID, card.CreatedAt)},
		firstReviews: slices.Repeat([]time.Time{reviewNow}, reviewdomain.NewCardsPerDay),
	}
	router := newReviewTestRouter(caller, map[uuid.UUID]uuid.UUID{deckID: caller},
		&mockCardRepository{created: []*carddomain.Card{card}}, reviews)

	var list struct {
		NewCards connectionPage `json:"newCards"`
	}
	postData(t, router, listQuery("newCards", 50, nil), &list)
	if len(list.NewCards.Edges) != 0 {
		t.Fatalf("expected no new cards at the limit, got %+v", list.NewCards.Edges)
	}

	var answer struct {
		AnswerCard struct {
			Reps int `json:"reps"`
		} `json:"answerCard"`
	}
	postData(t, router, answerCard(card.ID.String(), "GOOD"), &answer)
	if answer.AnswerCard.Reps != 1 || reviews.saved != 1 {
		t.Fatalf("expected the answer to be saved once, got %d reps and %d saves", answer.AnswerCard.Reps, reviews.saved)
	}
}

func TestRouter_StudyStats(t *testing.T) {
	caller, deckID := uuid.New(), uuid.New()
	yesterday := reviewNow.Add(-24 * time.Hour)
	// 3 of these 5 are due, the last of them at reviewNow exactly.
	_, schedules := newReviewedCards(t, caller, deckID, 5, reviewNow.Add(-2*time.Hour))
	unreviewed := make([]reviewdomain.Schedule, 30)
	for i := range unreviewed {
		unreviewed[i] = reviewdomain.NewSchedule(caller, uuid.New(), yesterday)
	}
	router := newReviewTestRouter(caller, map[uuid.UUID]uuid.UUID{deckID: caller}, &mockCardRepository{},
		&mockReviewRepository{
			schedules:    schedules,
			unreviewed:   unreviewed,
			firstReviews: []time.Time{yesterday, reviewNow, reviewNow},
			laterReviews: []time.Time{yesterday, reviewNow},
		})

	const query = `{ studyStats { dueNow newLeftToday reviewedToday cardsByState { new learning review relearning } } }`
	type stats struct {
		DueNow        int
		NewLeftToday  int
		ReviewedToday int
		CardsByState  struct{ New, Learning, Review, Relearning int }
	}
	want := stats{DueNow: 3, NewLeftToday: reviewdomain.NewCardsPerDay - 2, ReviewedToday: 3}
	want.CardsByState.New, want.CardsByState.Review = 30, 5

	var data struct{ StudyStats stats }
	postData(t, router, query, &data)
	if data.StudyStats != want {
		t.Fatalf("got %+v, want %+v", data.StudyStats, want)
	}

	if code := doQuery(t, router, "", query).Errors[0].Extensions["code"]; code != "UNAUTHENTICATED" {
		t.Fatalf("without token: code = %v, want UNAUTHENTICATED", code)
	}
}

// A database failure must reach the client as a generic error, without details.
func TestRouter_StudyStatsHidesInternalErrors(t *testing.T) {
	router := newReviewTestRouter(uuid.New(), map[uuid.UUID]uuid.UUID{}, &mockCardRepository{},
		&mockReviewRepository{statsErr: errors.New("dial tcp 10.0.0.5:5432: connection refused")})

	got := doQuery(t, router, "valid", `{ studyStats { dueNow } }`).Errors[0]
	if got.Extensions["code"] != "INTERNAL_SERVER_ERROR" || got.Message != "internal server error" {
		t.Fatalf("got %v %q, want a generic INTERNAL_SERVER_ERROR", got.Extensions["code"], got.Message)
	}
}

func TestRouter_CardListErrors(t *testing.T) {
	caller := uuid.New()
	garbage := "not-a-cursor"

	tests := []struct {
		name        string
		token       string
		query       string
		wantCode    string
		wantMessage string
	}{
		{"due without token", "", listQuery("dueCards", 10, nil), "UNAUTHENTICATED", "unauthenticated"},
		{"new without token", "", listQuery("newCards", 10, nil), "UNAUTHENTICATED", "unauthenticated"},
		{"invalid cursor", "valid", listQuery("dueCards", 10, &garbage), "BAD_USER_INPUT", "invalid cursor"},
		{"page size 0", "valid", listQuery("dueCards", 0, nil), "BAD_USER_INPUT", reviewservices.ErrInvalidPageSize.Error()},
		{"page size above the maximum", "valid", listQuery("newCards", reviewservices.MaxPageSize+1, nil), "BAD_USER_INPUT", reviewservices.ErrInvalidPageSize.Error()},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			router := newReviewTestRouter(caller, map[uuid.UUID]uuid.UUID{}, &mockCardRepository{},
				&mockReviewRepository{schedules: map[uuid.UUID]reviewdomain.Schedule{}})
			got := doQuery(t, router, tt.token, tt.query).Errors[0]

			if got.Extensions["code"] != tt.wantCode || got.Message != tt.wantMessage {
				t.Errorf("got %v %q, want %s %q", got.Extensions["code"], got.Message, tt.wantCode, tt.wantMessage)
			}
		})
	}
}

// A full page with every field fits the complexity limit; asking for it twice
// in one operation doesn't, so the page size can't be multiplied with aliases.
func TestRouter_PaginatedComplexity(t *testing.T) {
	const fullPage = `dueCards(first: 50) {
		edges { cursor node { card { id deckId front back reading createdAt } schedule { cardId state due reps lapses lastReview } } }
		pageInfo { hasNextPage endCursor } }`
	router := newReviewTestRouter(uuid.New(), map[uuid.UUID]uuid.UUID{}, &mockCardRepository{},
		&mockReviewRepository{schedules: map[uuid.UUID]reviewdomain.Schedule{}})

	var data map[string]any
	postData(t, router, `{ `+fullPage+` }`, &data)

	resp := doQuery(t, router, "valid", `{ a: `+fullPage+` b: `+fullPage+` }`)
	if code := resp.Errors[0].Extensions["code"]; code != "COMPLEXITY_LIMIT_EXCEEDED" {
		t.Fatalf("expected COMPLEXITY_LIMIT_EXCEEDED, got %v (%s)", code, resp.Errors[0].Message)
	}
	if !strings.Contains(resp.Errors[0].Message, "complexity") {
		t.Fatalf("unexpected message %q", resp.Errors[0].Message)
	}
}
