package server

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	carddomain "github.com/JosePintos/tora/apps/api/internal/card/domain"
	deckservices "github.com/JosePintos/tora/apps/api/internal/deck/application/services"
	"github.com/JosePintos/tora/apps/api/internal/interfaces/graphql/resolvers"
	"github.com/JosePintos/tora/apps/api/internal/platform/bootstrap"
	"github.com/JosePintos/tora/apps/api/internal/platform/clock"
	userservices "github.com/JosePintos/tora/apps/api/internal/user/application/services"
	userdomain "github.com/JosePintos/tora/apps/api/internal/user/domain"
	"github.com/google/uuid"
)

func newHardeningRouter(opts RouterOptions, logs *bytes.Buffer) http.Handler {
	tokens := mockTokenProvider{userID: uuid.New()}
	container := &bootstrap.Container{
		UserService:   userservices.NewUserService(&mockUserRepository{}, mockPasswordHasher{}, tokens, &mockLoginAttempts{}, clock.System{}, true),
		DeckService:   deckservices.NewDeckService(&mockDeckRepository{}),
		TokenProvider: tokens,
	}
	return NewRouter(resolvers.New(container), slog.New(slog.NewTextHandler(logs, nil)), opts)
}

// postQuery sends query and returns the HTTP status and the raw response body.
func postQuery(t *testing.T, router http.Handler, query string) (int, string) {
	t.Helper()
	body, err := json.Marshal(map[string]string{"query": query})
	if err != nil {
		t.Fatalf("failed to encode request: %v", err)
	}
	req := httptest.NewRequest(http.MethodPost, "/query", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec.Code, rec.Body.String()
}

func TestRouter_IntrospectionDisabledByDefault(t *testing.T) {
	queries := map[string]string{
		"__schema":        `{ __schema { queryType { name } } }`,
		"__type":          `{ __type(name: "Deck") { fields { name } } }`,
		"fragment spread": `{ ...Schema } fragment Schema on Query { __schema { types { name } } }`,
		"inline fragment": `{ ... on Query { __type(name: "Card") { name } } }`,
	}
	for name, query := range queries {
		t.Run(name, func(t *testing.T) {
			var logs bytes.Buffer
			router := newHardeningRouter(RouterOptions{}, &logs)

			resp := doQuery(t, router, "", query)

			if got := resp.Errors[0].Extensions["code"]; got != "GRAPHQL_VALIDATION_FAILED" {
				t.Fatalf("expected code GRAPHQL_VALIDATION_FAILED, got %v (%q)", got, resp.Errors[0].Message)
			}
			if resp.Errors[0].Message != "introspection is disabled" {
				t.Fatalf("unexpected message %q", resp.Errors[0].Message)
			}
			if logs.Len() != 0 {
				t.Fatalf("a rejected introspection query is not a server error and must not be logged, got %q", logs.String())
			}
		})
	}
}

func TestRouter_TypenameAllowedWithoutIntrospection(t *testing.T) {
	status, body := postQuery(t, newHardeningRouter(RouterOptions{}, &bytes.Buffer{}), `{ __typename }`)

	if status != http.StatusOK || !strings.Contains(body, `"__typename":"Query"`) || strings.Contains(body, `"errors"`) {
		t.Fatalf("expected __typename to resolve, got %d %s", status, body)
	}
}

func TestRouter_IntrospectionEnabled(t *testing.T) {
	status, body := postQuery(t, newHardeningRouter(RouterOptions{Introspection: true}, &bytes.Buffer{}),
		`{ __type(name: "Deck") { fields { name } } }`)

	if status != http.StatusOK || !strings.Contains(body, `"name":"cards"`) || strings.Contains(body, `"errors"`) {
		t.Fatalf("expected the Deck type to be described, got %d %s", status, body)
	}
}

func TestRouter_ComplexityLimit(t *testing.T) {
	// Each aliased `decks { cards { front } }` costs 10 decks × 10 cards × 1,
	// so this is just over the limit.
	perAlias := UnpaginatedListEstimate * UnpaginatedListEstimate
	aliases := ComplexityLimit/perAlias + 1
	var query strings.Builder
	query.WriteString("{")
	for i := range aliases {
		fmt.Fprintf(&query, " d%d: decks { cards { front } }", i)
	}
	query.WriteString(" }")

	var logs bytes.Buffer
	resp := doQuery(t, newHardeningRouter(RouterOptions{}, &logs), "valid", query.String())

	if got := resp.Errors[0].Extensions["code"]; got != "COMPLEXITY_LIMIT_EXCEEDED" {
		t.Fatalf("expected code COMPLEXITY_LIMIT_EXCEEDED, got %v (%q)", got, resp.Errors[0].Message)
	}
	if logs.Len() != 0 {
		t.Fatalf("a rejected query must not be logged as a server error, got %q", logs.String())
	}
}

func TestRouter_RealisticQueryIsWithinComplexityLimit(t *testing.T) {
	status, body := postQuery(t, newHardeningRouter(RouterOptions{}, &bytes.Buffer{}),
		`{ decks { id ownerId name createdAt cards { id deckId front back createdAt } } }`)

	if strings.Contains(body, "COMPLEXITY_LIMIT_EXCEEDED") {
		t.Fatalf("expected an ordinary query to stay under the limit, got %d %s", status, body)
	}
}

// Lists without pagination are priced by an estimated size, not as one item,
// so a full `decks { cards }` query fits once but not twice in one operation.
func TestRouter_UnpaginatedListComplexity(t *testing.T) {
	const full = `decks { id ownerId name createdAt cards { id deckId front back reading sentence inWord createdAt } }`

	resp := doQuery(t, newHardeningRouter(RouterOptions{}, &bytes.Buffer{}), "valid", `{ a: `+full+` b: `+full+` }`)

	if len(resp.Errors) == 0 {
		t.Fatal("expected the doubled query to be rejected, got no errors")
	}
	if got := resp.Errors[0].Extensions["code"]; got != "COMPLEXITY_LIMIT_EXCEEDED" {
		t.Fatalf("expected code COMPLEXITY_LIMIT_EXCEEDED, got %v (%q)", got, resp.Errors[0].Message)
	}
}

// studyStats returns few fields but counts all of the user's cards, so its fixed
// price must stop one request from repeating it many times under aliases.
func TestRouter_StudyStatsComplexity(t *testing.T) {
	var query strings.Builder
	query.WriteString("{")
	for i := range ComplexityLimit / StudyStatsCost {
		fmt.Fprintf(&query, " s%d: studyStats { dueNow }", i)
	}
	query.WriteString(" }")

	resp := doQuery(t, newHardeningRouter(RouterOptions{}, &bytes.Buffer{}), "valid", query.String())

	if got := resp.Errors[0].Extensions["code"]; got != "COMPLEXITY_LIMIT_EXCEEDED" {
		t.Fatalf("expected code COMPLEXITY_LIMIT_EXCEEDED, got %v (%q)", got, resp.Errors[0].Message)
	}
}

// The number is plain on purpose. One worked out from the constants moves along
// with them, so it can't notice that a higher limit made room for more.
//
// covers: spec 0014 AC-14
func TestRouter_StudyStatsFitsFourTimes(t *testing.T) {
	for copies, refused := range map[int]bool{4: false, 5: true} {
		var query strings.Builder
		query.WriteString("{")
		for i := range copies {
			fmt.Fprintf(&query, " s%d: studyStats { dueNow }", i)
		}
		query.WriteString(" }")
		_, body := postQuery(t, newHardeningRouter(RouterOptions{}, &bytes.Buffer{}), query.String())
		if got := strings.Contains(body, "COMPLEXITY_LIMIT_EXCEEDED"); got != refused {
			t.Errorf("%d copies: refused = %v, want %v: %s", copies, got, refused, body)
		}
	}
}

// A kanji of a new word costs several statements, so its price must stop one request
// from saving many big words under aliases. More kanji than allowed still reach the
// domain, which says what is wrong.
//
// covers: spec 0010 AC-8
func TestRouter_CreateCardComplexity(t *testing.T) {
	mutation := func(cards, kanji int) string {
		inputs := strings.Repeat(`{ kanji: "世", readings: ["せ"], choice: LEARN } `, kanji)
		var query strings.Builder
		query.WriteString("mutation {")
		for i := range cards {
			fmt.Fprintf(&query, ` c%d: createCard(input: { deckId: "%s", front: "世間", back: "x", dictionaryEntryId: "1", kanji: [%s] }) { id }`, i, uuid.New(), inputs)
		}
		query.WriteString(" }")
		return query.String()
	}
	for _, tt := range []struct {
		name         string
		cards, kanji int
		refused      bool
	}{
		{"one word with the most kanji", 1, carddomain.MaxWordKanji, false},
		{"one word with far too many", 1, 1000, false},
		{"five big words", 5, carddomain.MaxWordKanji, false},
		{"six big words", 6, carddomain.MaxWordKanji, true},
		{"many cards without kanji", 100, 0, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			// Without a token, so an accepted request ends at the resolver.
			_, body := postQuery(t, newHardeningRouter(RouterOptions{}, &bytes.Buffer{}), mutation(tt.cards, tt.kanji))
			if got := strings.Contains(body, "COMPLEXITY_LIMIT_EXCEEDED"); got != tt.refused {
				t.Errorf("refused = %v, want %v: %s", got, tt.refused, body)
			}
			if got := strings.Contains(body, "UNAUTHENTICATED"); got == tt.refused {
				t.Errorf("reached the resolver = %v, want %v: %s", got, !tt.refused, body)
			}
		})
	}
}

// Each operation on stories runs several queries, so one request may hold ten at most.
//
// covers: spec 0011 AC-15
func TestRouter_StoriesComplexity(t *testing.T) {
	for name, field := range map[string]string{
		"cardStories":    `cardStories(cardId: "x") { wordStory }`,
		"saveWordStory":  `saveWordStory(input: { cardId: "x", story: "y" })`,
		"saveKanjiStory": `saveKanjiStory(input: { cardId: "x", kanji: "紙", story: "y" })`,
	} {
		t.Run(name, func(t *testing.T) {
			operation := func(copies int) string {
				var query strings.Builder
				if name != "cardStories" {
					query.WriteString("mutation ")
				}
				query.WriteString("{")
				for i := range copies {
					fmt.Fprintf(&query, " s%d: %s", i, field)
				}
				query.WriteString(" }")
				return query.String()
			}
			for copies, refused := range map[int]bool{10: false, 11: true} {
				_, body := postQuery(t, newHardeningRouter(RouterOptions{}, &bytes.Buffer{}), operation(copies))
				if got := strings.Contains(body, "COMPLEXITY_LIMIT_EXCEEDED"); got != refused {
					t.Errorf("%d copies: refused = %v, want %v: %s", copies, got, refused, body)
				}
			}
			// Without a token, each one stops at the door.
			_, body := postQuery(t, newHardeningRouter(RouterOptions{}, &bytes.Buffer{}), operation(1))
			if !strings.Contains(body, "UNAUTHENTICATED") {
				t.Errorf("without a token: %s", body)
			}
		})
	}
}

const everyKanjiPageField = `kanji meanings onReadings kunReadings kanjiSourceDate progress kanjiCardId meaningStory hasMore
	readings { reading story words { cardId front reading back sounds } }
	otherWords { cardId front reading back sounds }`

// Both queries read all of the user's cards, so one request may hold four at most.
//
// covers: spec 0013 AC-15, AC-18
func TestRouter_KanjiComplexity(t *testing.T) {
	const (
		page     = `kanjiPage(kanji: "間") { hasMore }`
		fullPage = `kanjiPage(kanji: "間") { ` + everyKanjiPageField + ` }`
		list     = `myKanji { kanjiSourceDate }`
		fullList = `myKanji { kanjiSourceDate kanji { kanji meaning wordCount progress } }`
	)
	for _, tt := range []struct {
		name, field string
		copies      int
		refused     bool
	}{
		{"four small pages", page, 4, false},
		{"five small pages", page, 5, true},
		{"one full page", fullPage, 1, false},
		{"two full pages", fullPage, 2, true},
		{"four small lists", list, 4, false},
		{"five small lists", list, 5, true},
		{"one full list", fullList, 1, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var query strings.Builder
			query.WriteString("{")
			for i := range tt.copies {
				fmt.Fprintf(&query, " k%d: %s", i, tt.field)
			}
			query.WriteString(" }")
			// Without a token, so an accepted request ends at the resolver.
			_, body := postQuery(t, newHardeningRouter(RouterOptions{}, &bytes.Buffer{}), query.String())
			if got := strings.Contains(body, "COMPLEXITY_LIMIT_EXCEEDED"); got != tt.refused {
				t.Errorf("refused = %v, want %v: %s", got, tt.refused, body)
			}
			if got := strings.Contains(body, "UNAUTHENTICATED"); got == tt.refused {
				t.Errorf("reached the resolver = %v, want %v: %s", got, !tt.refused, body)
			}
		})
	}
}

// A page of 50 due cards with every field costs exactly the limit, so the next
// field needs a decision.
//
// covers: spec 0010 AC-12, spec 0014 AC-14
func TestRouter_FullPageOfCardsIsExactlyTheLimit(t *testing.T) {
	const page = `dueCards(first: 50) { edges { cursor node { card { id deckId front back reading sentence inWord createdAt }
		schedule { cardId state due reps lapses lastReview } } } pageInfo { hasNextPage endCursor } }`
	for query, refused := range map[string]bool{"{ " + page + " }": false, "{ " + page + " health }": true} {
		_, body := postQuery(t, newHardeningRouter(RouterOptions{}, &bytes.Buffer{}), query)
		if got := strings.Contains(body, "COMPLEXITY_LIMIT_EXCEEDED"); got != refused {
			t.Errorf("refused = %v, want %v: %s", got, refused, body)
		}
	}
}

// The web client's own queries must keep fitting the limit.
func TestRouter_WebClientQueriesAreWithinComplexityLimit(t *testing.T) {
	const studyCards = `card { id front back reading sentence inWord } schedule { state }`
	for _, query := range []string{
		`{ decks { id name cardCount } }`,
		`{ cards(deckId: "00000000-0000-0000-0000-000000000000") { id front back reading sentence inWord } }`,
		`{ dueCards(first: 20) { edges { node { ` + studyCards + ` } } pageInfo { hasNextPage } }
			newCards(first: 20) { edges { node { ` + studyCards + ` } } } }`,
		`{ searchDictionary(text: "a") { ` + everyDictionaryField + ` } }`,
		`{ studyStats { dueNow newLeftToday reviewedToday cardsByState { new learning review relearning } } }`,
		`{ cardStories(cardId: "00000000-0000-0000-0000-000000000000") {
			card { id deckId front back reading inWord } wordStory kanjiSourceDate
			kanji { kanji meanings meaningStory readings { reading sounds story } } } }`,
		`{ cardStories(cardId: "00000000-0000-0000-0000-000000000000") {
			wordStory kanji { kanji learned meaningStory readings { reading sounds story } } } }`,
		`{ kanjiPage(kanji: "間") { ` + everyKanjiPageField + ` } }`,
		`{ myKanji { kanjiSourceDate kanji { kanji meaning wordCount progress } } }`,
	} {
		_, body := postQuery(t, newHardeningRouter(RouterOptions{}, &bytes.Buffer{}), query)
		if strings.Contains(body, "COMPLEXITY_LIMIT_EXCEEDED") {
			t.Fatalf("expected %s to stay under the limit, got %s", query, body)
		}
	}
}

func TestRouter_OnlyPOSTIsAccepted(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/query?query={health}", nil)
	rec := httptest.NewRecorder()

	newHardeningRouter(RouterOptions{}, &bytes.Buffer{}).ServeHTTP(rec, req)

	if rec.Code == http.StatusOK {
		t.Fatalf("expected GET to be rejected, got %d %s", rec.Code, rec.Body.String())
	}
}

func TestRouter_HealthQuery(t *testing.T) {
	var logs bytes.Buffer
	status, body := postQuery(t, newHardeningRouter(RouterOptions{}, &logs), `{ health }`)

	if status != http.StatusOK || body != `{"data":{"health":"ok"}}` {
		t.Fatalf("expected health to answer ok, got %d %s", status, body)
	}
	if logs.Len() != 0 {
		t.Fatalf("a health check must not log anything, got %q", logs.String())
	}
}

func TestRouter_RequestBodyLimit(t *testing.T) {
	// A valid query padded with whitespace just past the limit: the server must
	// stop reading instead of parsing it.
	padding := strings.Repeat(" ", MaxRequestBodyBytes)
	var logs bytes.Buffer
	status, body := postQuery(t, newHardeningRouter(RouterOptions{}, &logs), "{ health }"+padding)

	// gqlgen reports the read failure as a GraphQL error (HTTP 200, no
	// extensions.code); what matters is that nothing was executed.
	if !strings.Contains(body, "request body too large") || !strings.Contains(body, `"data":null`) {
		t.Fatalf("expected an oversized body to be rejected, got %d %s", status, body)
	}
	if logs.Len() != 0 {
		t.Fatalf("a rejected body is the client's fault and must not be logged, got %q", logs.String())
	}
}

func TestRouter_RequestBodyUnderLimitIsAccepted(t *testing.T) {
	padding := strings.Repeat(" ", MaxRequestBodyBytes/2)
	status, body := postQuery(t, newHardeningRouter(RouterOptions{}, &bytes.Buffer{}), "{ health }"+padding)

	if status != http.StatusOK || !strings.Contains(body, `"health":"ok"`) {
		t.Fatalf("expected a body under the limit to be served, got %d %s", status, body)
	}
}

// API Gateway has its own public address, so /query must refuse requests that
// didn't come through CloudFront. /health stays open for the Lambda adapter.
func TestRouter_OriginSecret(t *testing.T) {
	const secret = "0123456789abcdef0123456789abcdef"
	router := newHardeningRouter(RouterOptions{OriginSecret: secret}, &bytes.Buffer{})

	send := func(method, path string, headers map[string]string) int {
		req := httptest.NewRequest(method, path, strings.NewReader(`{"query":"{ __typename }"}`))
		req.Header.Set("Content-Type", "application/json")
		for name, value := range headers {
			req.Header.Set(name, value)
		}
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		return rec.Code
	}

	if got := send(http.MethodPost, "/query", nil); got != http.StatusForbidden {
		t.Errorf("/query without the secret = %d, want 403", got)
	}
	viaCloudFront := map[string]string{"X-Origin-Secret": secret, "X-Viewer-IP": "203.0.113.7"}
	if got := send(http.MethodPost, "/query", viaCloudFront); got != http.StatusOK {
		t.Errorf("/query through CloudFront = %d, want 200", got)
	}
	if got := send(http.MethodGet, "/health", nil); got != http.StatusOK {
		t.Errorf("/health = %d, want 200", got)
	}
}

// The address a login is counted under comes from CloudFront's header, after the
// secret matched, and a block reaches the client with its own code.
func TestRouter_LoginRateLimited(t *testing.T) {
	const secret = "0123456789abcdef0123456789abcdef"
	attempts := &mockLoginAttempts{count: userdomain.MaxFailuresPerIP + 1}
	container := &bootstrap.Container{
		UserService:   userservices.NewUserService(&mockUserRepository{}, mockPasswordHasher{}, mockTokenProvider{}, attempts, clock.System{}, false),
		TokenProvider: mockTokenProvider{},
	}
	var logs bytes.Buffer
	router := NewRouter(resolvers.New(container), slog.New(slog.NewTextHandler(&logs, nil)), RouterOptions{OriginSecret: secret})

	req := httptest.NewRequest(http.MethodPost, "/query",
		strings.NewReader(`{"query":"mutation { login(input: { username: \"alice\", password: \"x\" }) { token } }"}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Origin-Secret", secret)
	req.Header.Set("X-Viewer-IP", "203.0.113.7")
	req.Header.Set("X-Forwarded-For", "198.51.100.1")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	var resp graphqlResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil || len(resp.Errors) != 1 {
		t.Fatalf("body = %s, want one GraphQL error (%v)", rec.Body, err)
	}
	if got := resp.Errors[0]; got.Extensions["code"] != "RATE_LIMITED" || got.Message != "too many sign in attempts, try again in a few minutes" {
		t.Errorf("error = %+v, want RATE_LIMITED", got)
	}
	if want := userdomain.IPLoginLimit("203.0.113.7"); len(attempts.counted) != 1 || attempts.counted[0] != want {
		t.Errorf("counted %+v, want only %+v", attempts.counted, want)
	}
	if logs.Len() != 0 {
		t.Errorf("a blocked login is not a server error and must not be logged, got %q", logs.String())
	}
}

func TestRouter_RegistrationClosed(t *testing.T) {
	created := false
	container := &bootstrap.Container{
		UserService: userservices.NewUserService(&mockUserRepository{
			CreateFn: func(context.Context, *userdomain.User) error { created = true; return nil },
		}, mockPasswordHasher{}, mockTokenProvider{}, &mockLoginAttempts{}, clock.System{}, false),
		TokenProvider: mockTokenProvider{},
	}
	router := NewRouter(resolvers.New(container), slog.New(slog.DiscardHandler), RouterOptions{})

	resp := doQuery(t, router, "", `mutation { register(input: { username: "new", password: "password123" }) { id } }`)

	if got := resp.Errors[0]; got.Extensions["code"] != "FORBIDDEN" || got.Message != "registration is closed" {
		t.Errorf("error = %+v, want FORBIDDEN and \"registration is closed\"", got)
	}
	if created {
		t.Error("a user was created while registration is closed")
	}
}

// Every login and register costs several queries, and register also hashes a
// password. The limiter refuses extra guesses but still pays for counting them,
// so one request may hold only two.
func TestRouter_AliasedCredentialMutationsAreExpensive(t *testing.T) {
	mutations := map[string]string{
		"login":    `login(input: { username: "alice", password: "guess" }) { token }`,
		"register": `register(input: { username: "alice", password: "password123" }) { id username }`,
	}
	for name, mutation := range mutations {
		t.Run(name, func(t *testing.T) {
			attempts := &mockLoginAttempts{count: 1}
			created := 0
			container := &bootstrap.Container{
				UserService: userservices.NewUserService(&mockUserRepository{
					CreateFn: func(context.Context, *userdomain.User) error { created++; return nil },
				}, mockPasswordHasher{}, mockTokenProvider{}, attempts, clock.System{}, true),
				TokenProvider: mockTokenProvider{},
			}
			router := NewRouter(resolvers.New(container), slog.New(slog.DiscardHandler), RouterOptions{})

			_, body := postQuery(t, router, "mutation { a: "+mutation+" b: "+mutation+" }")
			if strings.Contains(body, "COMPLEXITY_LIMIT_EXCEEDED") {
				t.Fatalf("two in one request were refused: %s", body)
			}

			attempts.counted, created = nil, 0
			_, body = postQuery(t, router, "mutation { a: "+mutation+" b: "+mutation+" c: "+mutation+" }")
			if !strings.Contains(body, "COMPLEXITY_LIMIT_EXCEEDED") {
				t.Errorf("three in one request were accepted: %s", body)
			}
			if len(attempts.counted) != 0 || created != 0 {
				t.Errorf("a refused request still counted %d attempts and created %d users", len(attempts.counted), created)
			}
		})
	}
}

// One request can hold more than one login under different aliases. Each must
// count as its own attempt, or aliases would get around the limit (AC-6).
func TestRouter_AliasedLoginsAreCountedSeparately(t *testing.T) {
	attempts := &mockLoginAttempts{count: 1}
	container := &bootstrap.Container{
		UserService:   userservices.NewUserService(&mockUserRepository{}, mockPasswordHasher{}, mockTokenProvider{}, attempts, clock.System{}, false),
		TokenProvider: mockTokenProvider{},
	}
	router := NewRouter(resolvers.New(container), slog.New(slog.DiscardHandler), RouterOptions{})

	_, body := postQuery(t, router, `mutation {
		a: login(input: { username: "alice", password: "guess-1" }) { token }
		b: login(input: { username: "alice", password: "guess-2" }) { token }
	}`)

	if got := strings.Count(body, `"UNAUTHENTICATED"`); got != 2 {
		t.Errorf("got %d refused logins, want 2: %s", got, body)
	}
	byUsername := 0
	for _, limit := range attempts.counted {
		if limit == userdomain.UsernameLoginLimit("alice") {
			byUsername++
		}
	}
	if byUsername != 2 {
		t.Errorf("2 aliased logins were counted %d times for the username", byUsername)
	}
}
