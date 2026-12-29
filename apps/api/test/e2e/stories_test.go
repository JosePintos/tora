package e2e

import (
	"encoding/json"
	"reflect"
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

// TestLearnedKanji follows one kanji until it is learned, and then forgotten.
//
// covers: spec 0012 AC-6, AC-8, AC-9, AC-15, AC-16
func TestLearnedKanji(t *testing.T) {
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
	alice, mallory := signUp(t, url, "alice"), signUp(t, url, "mallory")

	save := func(c *client) (word, kanji string) {
		t.Helper()
		var deck struct{ CreateDeck struct{ ID string } }
		c.do(t, &deck, `mutation { createDeck(input: { name: "Reading list" }) { id } }`, nil)
		var created struct{ CreateCard card }
		c.do(t, &created, `mutation ($id: ID!) { createCard(input: {
			deckId: $id, front: "世間", back: "society", dictionaryEntryId: "1373970", kanji: [
				{ kanji: "世", readings: ["せ"], choice: LEARN, meaning: "world" }
				{ kanji: "間", readings: ["けん"], choice: KNOWN }
			]
		}) { id } }`, map[string]any{"id": deck.CreateDeck.ID})
		var cards struct{ Cards []card }
		c.do(t, &cards, `query ($id: ID!) { cards(deckId: $id) { id front } }`, map[string]any{"id": deck.CreateDeck.ID})
		for _, card := range cards.Cards {
			if card.Front == "世" {
				return created.CreateCard.ID, card.ID
			}
		}
		t.Fatalf("no card for 世 in %+v", cards.Cards)
		return "", ""
	}
	seken, se := save(alice)
	mallorysSeken, _ := save(mallory)

	// Everything that studying changes, as text.
	studied := func(c *client) string {
		t.Helper()
		var data json.RawMessage
		c.do(t, &data, `{
			studyStats { dueNow newLeftToday reviewedToday cardsByState { new learning review relearning } }
			dueCards { edges { node { card { id } schedule { state due reps lastReview } } } }
			newCards { edges { node { card { id } schedule { state due reps lastReview } } } }
		}`, nil)
		return string(data)
	}
	assertLearned := func(c *client, when, cardID string, want map[string]bool) {
		t.Helper()
		before := studied(c)
		var data struct {
			CardStories struct {
				Kanji []struct {
					Kanji   string
					Learned bool
				}
			}
		}
		c.do(t, &data, `query ($id: ID!) { cardStories(cardId: $id) { kanji { kanji learned } } }`, map[string]any{"id": cardID})
		got := map[string]bool{}
		for _, kanji := range data.CardStories.Kanji {
			got[kanji.Kanji] = kanji.Learned
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s: learned = %v, want %v", when, got, want)
		}
		if after := studied(c); after != before {
			t.Errorf("%s: reading stories changed\n%s\nto\n%s", when, before, after)
		}
	}
	rate := func(rating string) time.Time {
		t.Helper()
		var data struct{ AnswerCard struct{ Due time.Time } }
		alice.do(t, &data, `mutation ($id: ID!, $rating: Rating!) { answerCard(input: { cardId: $id, rating: $rating }) { due } }`,
			map[string]any{"id": se, "rating": rating})
		return data.AnswerCard.Due
	}

	assertLearned(alice, "a new kanji card", seken, map[string]bool{"世": false, "間": true})
	assertLearned(alice, "a new kanji card, on itself", se, map[string]bool{"世": false})

	due := rate("EASY")
	assertLearned(alice, "rated Easy", seken, map[string]bool{"世": true, "間": true})
	assertLearned(alice, "rated Easy, on itself", se, map[string]bool{"世": true})
	assertLearned(mallory, "another learner", mallorysSeken, map[string]bool{"世": false, "間": true})

	clock.Set(due)
	assertLearned(alice, "due again", seken, map[string]bool{"世": true, "間": true})
	rate("AGAIN")
	assertLearned(alice, "forgotten", seken, map[string]bool{"世": false, "間": true})
}
