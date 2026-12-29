package e2e

import (
	"reflect"
	"testing"
	"time"

	"github.com/JosePintos/tora/apps/api/internal/dictionary/application/services"
	"github.com/JosePintos/tora/apps/api/internal/dictionary/infrastructure/kanjidic"
	"github.com/JosePintos/tora/apps/api/internal/interfaces/graphql/errorpresenter"
	"github.com/JosePintos/tora/apps/api/internal/platform/bootstrap"
	"github.com/JosePintos/tora/apps/api/test/database"
	"github.com/JosePintos/tora/apps/api/test/dictionary"
)

type readingStory struct {
	Reading string
	Sounds  []string
	Story   string
}

type kanjiStories struct {
	Kanji        string
	MeaningStory string
	Readings     []readingStory
}

type cardStories struct {
	Card            struct{ ID, Front string }
	WordStory       string
	KanjiSourceDate *string
	Kanji           []kanjiStories
}

func openStories(t *testing.T, c *client, cardID string) cardStories {
	t.Helper()
	var data struct{ CardStories cardStories }
	c.do(t, &data, `query ($id: ID!) { cardStories(cardId: $id) {
		card { id front } wordStory kanjiSourceDate kanji { kanji meaningStory readings { reading sounds story } }
	} }`, map[string]any{"id": cardID})
	if got := data.CardStories.Card.ID; got != cardID {
		t.Errorf("got the page of card %s, want %s", got, cardID)
	}
	return data.CardStories
}

const saveKanjiStory = `mutation ($id: ID!, $kanji: String!, $reading: String, $story: String!) {
	saveKanjiStory(input: { cardId: $id, kanji: $kanji, reading: $reading, story: $story })
}`

// TestStories writes stories on the page of one word, and finds them on others.
//
// covers: spec 0011 AC-1, AC-2, AC-4, AC-15, AC-16, AC-18
func TestStories(t *testing.T) {
	clock := &movableClock{now: time.Date(2026, time.December, 28, 8, 30, 0, 0, time.UTC)}
	url := startAPI(t, clock)
	alice, mallory := signUp(t, url, "alice"), signUp(t, url, "mallory")

	addCard := func(c *client, front, reading string) string {
		t.Helper()
		var deck struct{ CreateDeck struct{ ID string } }
		c.do(t, &deck, `mutation { createDeck(input: { name: "Reading list" }) { id } }`, nil)
		var created struct{ CreateCard card }
		c.do(t, &created, createCardMutation, map[string]any{"deckId": deck.CreateDeck.ID, "front": front, "back": "a word", "reading": reading})
		return created.CreateCard.ID
	}
	// Typed cards: Tora works the readings out by itself.
	seken, jikan, ningen := addCard(alice, "世間", "せけん"), addCard(alice, "時間", "じかん"), addCard(alice, "人間", "にんげん")

	if page := openStories(t, alice, seken); page.KanjiSourceDate != nil || len(page.Kanji) != 2 || len(page.Kanji[1].Readings) != 0 {
		t.Errorf("without kanji data: got %+v, want two kanji without readings", page)
	}
	kanji, err := kanjidic.New(dictionary.KanjiSample())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := bootstrap.NewKanjiLoader(database.New(t), clock).Load(t.Context(), kanji, services.LoadOptions{}); err != nil {
		t.Fatal(err)
	}

	alice.do(t, new(any), `mutation ($id: ID!) { saveWordStory(input: { cardId: $id, story: "society" }) }`, map[string]any{"id": seken})
	alice.do(t, new(any), saveKanjiStory, map[string]any{"id": seken, "kanji": "間", "story": "a gate with the sun"})
	alice.do(t, new(any), saveKanjiStory, map[string]any{"id": seken, "kanji": "間", "reading": "けん", "story": "Ken"})
	alice.do(t, new(any), saveKanjiStory, map[string]any{"id": jikan, "kanji": "間", "reading": "かん", "story": "a can"})
	alice.expectError(t, errorpresenter.CodeBadUserInput, saveKanjiStory, map[string]any{"id": ningen, "kanji": "間", "reading": "げん", "story": "x"})

	assertGap := func(c *client, cardID, wordStory, meaning string, reading readingStory) {
		t.Helper()
		page := openStories(t, c, cardID)
		want := kanjiStories{Kanji: "間", MeaningStory: meaning, Readings: []readingStory{reading}}
		if page.WordStory != wordStory || len(page.Kanji) != 2 || !reflect.DeepEqual(page.Kanji[1], want) {
			t.Errorf("%s: got %+v, want the word story %q and %+v", page.Card.Front, page, wordStory, want)
		}
	}
	assertGap(alice, seken, "society", "a gate with the sun", readingStory{"けん", []string{"けん"}, "Ken"})
	assertGap(alice, jikan, "", "a gate with the sun", readingStory{"かん", []string{"かん"}, "a can"})
	assertGap(alice, ningen, "", "a gate with the sun", readingStory{"けん", []string{"げん"}, "Ken"})

	assertGap(mallory, addCard(mallory, "世間", "せけん"), "", "", readingStory{"けん", []string{"けん"}, ""})
}
