package server

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	deckservices "github.com/JosePintos/tora/apps/api/internal/deck/application/services"
	"github.com/JosePintos/tora/apps/api/internal/interfaces/graphql/resolvers"
	"github.com/JosePintos/tora/apps/api/internal/platform/bootstrap"
	userservices "github.com/JosePintos/tora/apps/api/internal/user/application/services"
	"github.com/google/uuid"
)

func newHardeningRouter(opts RouterOptions, logs *bytes.Buffer) http.Handler {
	tokens := mockTokenProvider{userID: uuid.New()}
	container := &bootstrap.Container{
		UserService:   userservices.NewUserService(&mockUserRepository{}, mockPasswordHasher{}, tokens),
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
	// Each aliased `decks { cards { front } }` costs 3, so this is just over the limit.
	aliases := ComplexityLimit/3 + 1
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

func TestRouter_OnlyPOSTIsAccepted(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/query?query={health}", nil)
	rec := httptest.NewRecorder()

	newHardeningRouter(RouterOptions{}, &bytes.Buffer{}).ServeHTTP(rec, req)

	if rec.Code == http.StatusOK {
		t.Fatalf("expected GET to be rejected, got %d %s", rec.Code, rec.Body.String())
	}
}
