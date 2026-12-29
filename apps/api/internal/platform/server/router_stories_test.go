package server

import (
	"testing"

	"github.com/google/uuid"
)

// The container of these tests has no story service, so a request that got past the
// check of the ID would fail with another code.
//
// covers: spec 0011 AC-15
func TestRouter_StoriesOfAMalformedCardID(t *testing.T) {
	router := newCardTestRouter(uuid.New(), nil, &mockCardRepository{})
	for name, query := range map[string]string{
		"cardStories":    `{ cardStories(cardId: "not-a-uuid") { wordStory } }`,
		"saveWordStory":  `mutation { saveWordStory(input: { cardId: "not-a-uuid", story: "x" }) }`,
		"saveKanjiStory": `mutation { saveKanjiStory(input: { cardId: "not-a-uuid", kanji: "紙", story: "x" }) }`,
	} {
		t.Run(name, func(t *testing.T) {
			got := doQuery(t, router, "valid", query).Errors[0]
			if got.Extensions["code"] != "BAD_USER_INPUT" || got.Message != "invalid id" {
				t.Errorf("got %v %q, want BAD_USER_INPUT \"invalid id\"", got.Extensions["code"], got.Message)
			}
		})
	}
}
