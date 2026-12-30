// Package e2e tests the whole API as a client sees it: real HTTP requests
// against the production wiring and a real Postgres.
//
// Rules and edge cases belong in the unit, router and repository tests. This
// package only proves that the pieces work together.
package e2e

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"reflect"
	"sync"
	"testing"
	"time"

	"github.com/JosePintos/tora/apps/api/internal/interfaces/graphql/errorpresenter"
	"github.com/JosePintos/tora/apps/api/internal/interfaces/graphql/resolvers"
	"github.com/JosePintos/tora/apps/api/internal/platform/bootstrap"
	"github.com/JosePintos/tora/apps/api/internal/platform/config"
	"github.com/JosePintos/tora/apps/api/internal/platform/server"
	"github.com/JosePintos/tora/apps/api/test/database"
	"github.com/google/uuid"
)

// TestStudyLoop follows one learner from sign up to a card coming due again,
// and checks at each step that a second user can't see or touch any of it.
func TestStudyLoop(t *testing.T) {
	// Mid-morning, so the test never crosses into the next study day.
	clock := &movableClock{now: time.Date(2026, time.March, 2, 8, 30, 0, 0, time.UTC)}
	url := startAPI(t, clock)

	anonymous := &client{url: url}
	alice := signUp(t, url, "alice")
	mallory := signUp(t, url, "mallory")

	anonymous.expectError(t, errorpresenter.CodeUnauthenticated, `{ studyStats { dueNow } }`, nil)

	// Alice creates a deck and a card.
	var deck struct{ CreateDeck struct{ ID string } }
	alice.do(t, &deck, `mutation ($name: String!) { createDeck(input: { name: $name }) { id } }`,
		map[string]any{"name": "JLPT N5"})
	deckID := deck.CreateDeck.ID

	want := card{DeckID: deckID, Front: "猫", Back: "cat", Reading: "ねこ", Sentence: "猫がいる。"}
	var created struct{ CreateCard card }
	alice.do(t, &created, createCardMutation, map[string]any{
		"deckId": deckID, "front": want.Front, "back": want.Back, "reading": want.Reading, "sentence": want.Sentence,
	})
	want.ID = created.CreateCard.ID
	if created.CreateCard != want {
		t.Fatalf("createCard = %+v, want %+v", created.CreateCard, want)
	}

	// The card is new: offered by newCards, not by dueCards.
	assertQueue(t, alice, "newCards", want)
	assertQueue(t, alice, "dueCards")
	assertStats(t, alice, studyStats{NewLeftToday: 1, CardsByState: cardsByState{New: 1}})

	// From 08:30 to midnight UTC, on the server's clock (spec 0005, AC-14).
	var limit struct {
		StudyStats struct{ NewCardsResetInSeconds int }
	}
	alice.do(t, &limit, `{ studyStats { newCardsResetInSeconds } }`, nil)
	if got := limit.StudyStats.NewCardsResetInSeconds; got != 55_800 {
		t.Errorf("newCardsResetInSeconds = %d, want 55800", got)
	}
	assertSeesNothing(t, mallory)

	// Another user's deck and card look exactly like ones that don't exist.
	// This runs before Alice answers, so a leaked answerCard would also show up
	// in her counts below.
	assertHidden(t, mallory, deckID, want.ID)

	// Alice answers the card. It leaves the new queue and waits until it's due.
	var answered struct {
		AnswerCard struct {
			CardID string
			State  string
			Due    time.Time
			Reps   int
		}
	}
	alice.do(t, &answered, `mutation ($cardId: ID!) {
		answerCard(input: { cardId: $cardId, rating: GOOD }) { cardId state due reps }
	}`, map[string]any{"cardId": want.ID})
	schedule := answered.AnswerCard
	if schedule.CardID != want.ID || schedule.State != "LEARNING" || schedule.Reps != 1 {
		t.Fatalf("answerCard = %+v, want card %s in LEARNING with 1 rep", schedule, want.ID)
	}
	if !schedule.Due.After(clock.Now()) {
		t.Fatalf("due = %s, want after the answer at %s", schedule.Due, clock.Now())
	}

	// A new reading or sentence doesn't touch the schedule: the checks below still
	// expect the same due time and counts (spec 0007, AC-11, and spec 0014, AC-11).
	want.Reading, want.Sentence = "ネコ", "猫が寝ている。"
	var updated struct{ UpdateCard card }
	alice.do(t, &updated, `mutation ($cardId: ID!, $reading: String, $sentence: String) {
		updateCard(input: { cardId: $cardId, front: "猫", back: "cat", reading: $reading, sentence: $sentence }) { id deckId front back reading sentence }
	}`, map[string]any{"cardId": want.ID, "reading": want.Reading, "sentence": want.Sentence})
	if updated.UpdateCard != want {
		t.Fatalf("updateCard = %+v, want %+v", updated.UpdateCard, want)
	}

	learning := studyStats{ReviewedToday: 1, CardsByState: cardsByState{Learning: 1}}

	clock.Set(schedule.Due.Add(-time.Microsecond))
	assertQueue(t, alice, "newCards")
	assertQueue(t, alice, "dueCards")
	oneSecond := 1
	learning.NextDueInSeconds = &oneSecond
	assertStats(t, alice, learning)

	// Once it's due, it comes back, unchanged by anything Mallory tried.
	clock.Set(schedule.Due)
	learning.DueNow, learning.NextDueInSeconds = 1, nil
	assertQueue(t, alice, "newCards")
	assertQueue(t, alice, "dueCards", want)
	assertStats(t, alice, learning)
	assertSeesNothing(t, mallory)
}

const createCardMutation = `mutation ($deckId: ID!, $front: String!, $back: String!, $reading: String, $sentence: String) {
	createCard(input: { deckId: $deckId, front: $front, back: $back, reading: $reading, sentence: $sentence }) { id deckId front back reading sentence }
}`

type card struct{ ID, DeckID, Front, Back, Reading, Sentence string }

type cardsByState struct{ New, Learning, Review, Relearning int }

type studyStats struct {
	DueNow, NewLeftToday, ReviewedToday int
	CardsByState                        cardsByState
	NextDueInSeconds                    *int
}

// assertQueue checks that a study queue ("newCards" or "dueCards") holds
// exactly the given cards.
func assertQueue(t *testing.T, c *client, queue string, want ...card) {
	t.Helper()

	var data map[string]struct {
		Edges []struct{ Node struct{ Card card } }
	}
	c.do(t, &data, `{ `+queue+` { edges { node { card { id deckId front back reading sentence } } } } }`, nil)

	var got []card
	for _, edge := range data[queue].Edges {
		got = append(got, edge.Node.Card)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("%s = %+v, want %+v", queue, got, want)
	}
}

func assertStats(t *testing.T, c *client, want studyStats) {
	t.Helper()

	var data struct{ StudyStats studyStats }
	c.do(t, &data, `{ studyStats {
		dueNow newLeftToday reviewedToday cardsByState { new learning review relearning } nextDueInSeconds
	} }`, nil)
	if got := data.StudyStats; !reflect.DeepEqual(got, want) {
		// As JSON, because %+v prints the address of a pointer.
		gotJSON, _ := json.Marshal(got)
		wantJSON, _ := json.Marshal(want)
		t.Errorf("studyStats = %s, want %s", gotJSON, wantJSON)
	}
}

// assertSeesNothing checks that no list or count includes other users' data.
func assertSeesNothing(t *testing.T, c *client) {
	t.Helper()

	var data struct{ Decks []struct{ ID string } }
	c.do(t, &data, `{ decks { id } }`, nil)
	if len(data.Decks) != 0 {
		t.Errorf("decks = %+v, want none", data.Decks)
	}
	assertQueue(t, c, "newCards")
	assertQueue(t, c, "dueCards")
	assertStats(t, c, studyStats{})
}

// assertHidden tries every operation that takes a deck or card ID (IDOR). Each
// must fail for the other user's ID exactly as it does for a random one, or
// the difference would reveal which IDs exist.
func assertHidden(t *testing.T, c *client, deckID, cardID string) {
	t.Helper()

	for _, tt := range []struct{ name, id, query string }{
		{"cards", deckID, `query ($id: ID!) { cards(deckId: $id) { id } }`},
		{"createCard", deckID, `mutation ($id: ID!) { createCard(input: { deckId: $id, front: "x", back: "x" }) { id } }`},
		{"renameDeck", deckID, `mutation ($id: ID!) { renameDeck(input: { deckId: $id, name: "x" }) { id } }`},
		{"updateCard", cardID, `mutation ($id: ID!) { updateCard(input: { cardId: $id, front: "x", back: "x" }) { id } }`},
		{"answerCard", cardID, `mutation ($id: ID!) { answerCard(input: { cardId: $id, rating: EASY }) { cardId } }`},
		{"cardStories", cardID, `query ($id: ID!) { cardStories(cardId: $id) { wordStory } }`},
		{"saveWordStory", cardID, `mutation ($id: ID!) { saveWordStory(input: { cardId: $id, story: "x" }) }`},
		{"saveKanjiStory", cardID, `mutation ($id: ID!) { saveKanjiStory(input: { cardId: $id, kanji: "猫", story: "x" }) }`},
		// Last: if it wrongly succeeded, the cases after it would find no card and pass.
		{"deleteCard", cardID, `mutation ($id: ID!) { deleteCard(cardId: $id) }`},
	} {
		t.Run("other user's ID/"+tt.name, func(t *testing.T) {
			foreign := c.expectError(t, errorpresenter.CodeNotFound, tt.query, map[string]any{"id": tt.id})
			missing := c.expectError(t, errorpresenter.CodeNotFound, tt.query, map[string]any{"id": uuid.NewString()})
			if foreign != missing {
				t.Errorf("message = %q for another user's ID but %q for a missing one", foreign, missing)
			}
		})
	}
}

// startAPI serves the API the way cmd/server wires it, on a random local port,
// and returns the URL of its GraphQL endpoint. Only the clock is replaced.
func startAPI(t *testing.T, clock *movableClock) string {
	t.Helper()

	cfg := &config.Config{
		JWT:                 config.JWTConfig{Secret: "e2e-" + uuid.NewString()},
		RegistrationEnabled: true,
	}
	container := bootstrap.New(database.New(t), cfg, clock)
	logger := slog.New(slog.NewTextHandler(t.Output(), nil))

	api := httptest.NewUnstartedServer(nil)
	api.Config = server.New(cfg, resolvers.New(container), logger).Server
	api.Start()
	// Cleanups run last in, first out: the server stops before the database
	// helper truncates the tables and closes the pool.
	t.Cleanup(api.Close)

	return api.URL + "/query"
}

// signUp registers a user and logs in through the API.
func signUp(t *testing.T, url, username string) *client {
	t.Helper()

	c := &client{url: url}
	credentials := map[string]any{"username": username, "password": "password-of-" + username}

	var registered struct{ Register struct{ Username string } }
	c.do(t, &registered, `mutation ($username: String!, $password: String!) {
		register(input: { username: $username, password: $password }) { username }
	}`, credentials)
	if registered.Register.Username != username {
		t.Fatalf("register username = %q, want %q", registered.Register.Username, username)
	}

	var loggedIn struct{ Login struct{ Token string } }
	c.do(t, &loggedIn, `mutation ($username: String!, $password: String!) {
		login(input: { username: $username, password: $password }) { token }
	}`, credentials)
	if loggedIn.Login.Token == "" {
		t.Fatal("login returned an empty token")
	}
	c.token = loggedIn.Login.Token
	return c
}

// client is one API user. An empty token means signed out.
type client struct{ url, token string }

type response struct {
	Data   json.RawMessage
	Errors []struct {
		Message    string
		Extensions struct{ Code string }
	}
}

// do runs an operation that must succeed and decodes its data into out.
func (c *client) do(t *testing.T, out any, query string, variables map[string]any) {
	t.Helper()

	res := c.post(t, query, variables)
	if len(res.Errors) > 0 {
		t.Fatalf("unexpected errors %+v for %s", res.Errors, query)
	}
	if err := json.Unmarshal(res.Data, out); err != nil {
		t.Fatalf("decode data %s: %v", res.Data, err)
	}
}

// expectError runs an operation that must fail with one error of the given
// code, and returns the error's message.
func (c *client) expectError(t *testing.T, code, query string, variables map[string]any) string {
	t.Helper()

	res := c.post(t, query, variables)
	if len(res.Errors) != 1 || res.Errors[0].Extensions.Code != code {
		t.Fatalf("errors = %+v (data %s), want one with code %s for %s", res.Errors, res.Data, code, query)
	}
	return res.Errors[0].Message
}

func (c *client) post(t *testing.T, query string, variables map[string]any) response {
	t.Helper()

	body, err := json.Marshal(map[string]any{"query": query, "variables": variables})
	if err != nil {
		t.Fatalf("encode request: %v", err)
	}
	req, err := http.NewRequestWithContext(t.Context(), http.MethodPost, c.url, bytes.NewReader(body))
	if err != nil {
		t.Fatalf("create request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}

	httpRes, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("send request: %v", err)
	}
	defer func() { _ = httpRes.Body.Close() }()

	if httpRes.StatusCode != http.StatusOK {
		t.Fatalf("status = %s for %s", httpRes.Status, query)
	}
	var res response
	if err := json.NewDecoder(httpRes.Body).Decode(&res); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	return res
}

// movableClock is a Clock the test moves by hand. The server reads it from its
// own goroutines, hence the mutex.
type movableClock struct {
	mu  sync.Mutex
	now time.Time
}

func (c *movableClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *movableClock) Set(now time.Time) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = now
}
