package e2e

import (
	"slices"
	"testing"
	"time"

	"github.com/JosePintos/tora/apps/api/internal/dictionary/application/services"
	"github.com/JosePintos/tora/apps/api/internal/dictionary/infrastructure/jmdict"
	"github.com/JosePintos/tora/apps/api/internal/dictionary/infrastructure/kanjidic"
	"github.com/JosePintos/tora/apps/api/internal/interfaces/graphql/errorpresenter"
	"github.com/JosePintos/tora/apps/api/internal/platform/bootstrap"
	"github.com/JosePintos/tora/apps/api/test/database"
	"github.com/JosePintos/tora/apps/api/test/dictionary"
)

// TestKanjiBeforeWords saves two words that share a kanji, from the files to the
// study queue.
//
// covers: spec 0010 AC-1, AC-8, AC-9, AC-12, AC-14, AC-16
func TestKanjiBeforeWords(t *testing.T) {
	clock := &movableClock{now: time.Date(2026, time.December, 28, 8, 30, 0, 0, time.UTC)}
	url := startAPI(t, clock)
	db := database.New(t)
	words, err := jmdict.New(dictionary.Sample())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := bootstrap.NewDictionaryLoader(db, clock).Load(t.Context(), words, services.LoadOptions{}); err != nil {
		t.Fatal(err)
	}
	kanji, err := kanjidic.New(dictionary.KanjiSample())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := bootstrap.NewKanjiLoader(db, clock).Load(t.Context(), kanji, services.LoadOptions{}); err != nil {
		t.Fatal(err)
	}

	alice, mallory := signUp(t, url, "alice"), signUp(t, url, "mallory")
	var deck struct{ CreateDeck struct{ ID string } }
	alice.do(t, &deck, `mutation { createDeck(input: { name: "Reading list" }) { id } }`, nil)

	type part struct{ Kanji, Reading string }
	type foundKanji struct{ Literal, Status string }
	find := func(c *client, text string) ([]part, []foundKanji) {
		t.Helper()
		var data struct {
			SearchDictionary struct {
				Kanji   []foundKanji
				Entries []struct{ Forms []struct{ Parts []part } }
			}
		}
		c.do(t, &data, `query ($text: String!) { searchDictionary(text: $text) {
			kanji { literal status } entries { forms { parts { kanji reading } } }
		} }`, map[string]any{"text": text})
		return data.SearchDictionary.Entries[0].Forms[0].Parts, data.SearchDictionary.Kanji
	}
	parts, statuses := find(alice, "世間")
	if want := []part{{"世", "せ"}, {"間", "けん"}}; !slices.Equal(parts, want) {
		t.Errorf("parts = %v, want %v", parts, want)
	}
	if want := []foundKanji{{"世", "NEW"}, {"間", "NEW"}}; !slices.Equal(statuses, want) {
		t.Errorf("kanji = %v, want %v", statuses, want)
	}

	const save = `mutation ($id: ID!, $front: String!, $entryId: ID!, $kanji: [CardKanjiInput!]) {
		createCard(input: { deckId: $id, front: $front, back: "a word", dictionaryEntryId: $entryId, kanji: $kanji }) { id }
	}`
	learn := func(kanji, reading string) map[string]any {
		return map[string]any{"kanji": kanji, "readings": []string{reading}, "choice": "LEARN", "meaning": "a kanji"}
	}
	seken := map[string]any{"id": deck.CreateDeck.ID, "front": "世間", "entryId": "1373970", "kanji": []any{learn("世", "せ"), learn("間", "けん")}}
	mallory.expectError(t, errorpresenter.CodeNotFound, save, seken)
	alice.do(t, new(any), save, seken)
	clock.Set(clock.Now().Add(time.Minute))
	alice.do(t, new(any), save, map[string]any{"id": deck.CreateDeck.ID, "front": "世界", "entryId": "1373860", "kanji": []any{learn("世", "せ"), learn("界", "かい")}})

	type newCard struct{ ID, Front, InWord string }
	var queue struct {
		NewCards struct {
			Edges []struct{ Node struct{ Card newCard } }
		}
	}
	alice.do(t, &queue, `{ newCards { edges { node { card { id front inWord } } } } }`, nil)
	var got []newCard
	for _, edge := range queue.NewCards.Edges {
		card := edge.Node.Card
		card.ID = ""
		got = append(got, card)
	}
	want := []newCard{{"", "世", "世間"}, {"", "間", "世間"}, {"", "世間", ""}, {"", "界", "世界"}, {"", "世界", ""}}
	if !slices.Equal(got, want) {
		t.Errorf("new cards = %v, want %v", got, want)
	}

	alice.expectError(t, errorpresenter.CodeBadUserInput,
		`mutation ($id: ID!) { updateCard(input: { cardId: $id, front: "界", back: "x" }) { id } }`,
		map[string]any{"id": queue.NewCards.Edges[0].Node.Card.ID})

	if _, statuses := find(alice, "世間"); statuses[0].Status != "HAS_CARD" {
		t.Errorf("Alice's kanji = %v, want cards", statuses)
	}
	if _, statuses := find(mallory, "世間"); statuses[0].Status != "NEW" {
		t.Errorf("Mallory sees %v, want only new kanji", statuses)
	}
}
