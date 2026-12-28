package e2e

import (
	"io"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/JosePintos/tora/apps/api/internal/dictionary/application/services"
	"github.com/JosePintos/tora/apps/api/internal/dictionary/infrastructure/jmdict"
	"github.com/JosePintos/tora/apps/api/internal/interfaces/graphql/errorpresenter"
	"github.com/JosePintos/tora/apps/api/internal/platform/bootstrap"
	"github.com/JosePintos/tora/apps/api/internal/platform/config"
	"github.com/JosePintos/tora/apps/api/test/database"
	"github.com/JosePintos/tora/apps/api/test/dictionary"
	"github.com/google/uuid"
)

// taberu is the entry for 食べる in the sample.
const taberu = "1358280"

// TestSavedWordOutlivesItsEntry follows a word from the dictionary file to a
// card, and then loads a version of the dictionary without that word. The card
// must keep working.
//
// covers: spec 0008 AC-2, AC-10, AC-13, AC-15, AC-16; spec 0009 AC-7
func TestSavedWordOutlivesItsEntry(t *testing.T) {
	clock := &movableClock{now: time.Date(2026, time.December, 27, 8, 30, 0, 0, time.UTC)}
	url := startAPI(t, clock)
	loader := bootstrap.NewDictionaryLoader(database.New(t), clock)
	load := func(file string) {
		t.Helper()
		source, err := jmdict.New(strings.NewReader(file))
		if err != nil {
			t.Fatalf("read dictionary: %v", err)
		}
		if _, err := loader.Load(t.Context(), source, services.LoadOptions{}); err != nil {
			t.Fatalf("load dictionary: %v", err)
		}
	}
	content, err := io.ReadAll(dictionary.Sample())
	if err != nil {
		t.Fatal(err)
	}
	sample := string(content)
	load(sample)
	assertCardsWithoutEntry := func(want int) {
		t.Helper()
		cards := bootstrap.New(database.New(t), &config.Config{}, clock).CardService
		if got, err := cards.CountCardsWithoutEntry(t.Context()); err != nil || got != want {
			t.Errorf("cards without an entry = %d, %v, want %d", got, err, want)
		}
	}

	alice := signUp(t, url, "alice")
	mallory := signUp(t, url, "mallory")
	var deck struct{ CreateDeck struct{ ID string } }
	alice.do(t, &deck, `mutation { createDeck(input: { name: "Reading list" }) { id } }`, nil)
	deckID := deck.CreateDeck.ID

	// Alice finds the word in katakana, and saves it. The reply is lost, so the
	// same request goes twice.
	if got := search(t, alice, "タベル"); len(got) == 0 || got[0].ID != taberu || len(got[0].SavedInDeckIDs) != 0 {
		t.Fatalf("search = %+v, want %s first, in no deck", got, taberu)
	}
	const createLinked = `mutation ($deckId: ID!, $entryId: ID!, $requestId: ID!) {
		createCard(input: { deckId: $deckId, front: "食べる", back: "to eat", reading: "たべる", dictionaryEntryId: $entryId, requestId: $requestId }) {
			id deckId front back reading
		}
	}`
	input := map[string]any{"deckId": deckID, "entryId": taberu, "requestId": uuid.NewString()}
	var first, second struct{ CreateCard card }
	alice.do(t, &first, createLinked, input)
	alice.do(t, &second, createLinked, input)
	want := card{ID: first.CreateCard.ID, DeckID: deckID, Front: "食べる", Back: "to eat", Reading: "たべる"}
	if first.CreateCard != want || second.CreateCard != want {
		t.Fatalf("createCard = %+v, then %+v, want %+v twice", first.CreateCard, second.CreateCard, want)
	}

	// With another front, only the link can tell that this is the same word.
	want.Front = "食べます"
	updateCard(t, alice, want)
	if got := search(t, alice, "たべる")[0].SavedInDeckIDs; !slices.Equal(got, []string{deckID}) {
		t.Errorf("saved in %v, want Alice's deck %s", got, deckID)
	}
	if got := search(t, mallory, "たべる")[0].SavedInDeckIDs; len(got) != 0 {
		t.Errorf("Mallory sees %v, want no decks", got)
	}

	// The next version of the dictionary doesn't have the word.
	entry := regexp.MustCompile(`(?s)<entry>\s*<ent_seq>` + taberu + `</ent_seq>.*?</entry>`)
	if found := len(entry.FindAllString(sample, -1)); found != 1 {
		t.Fatalf("found the entry %d times in the sample, want 1", found)
	}
	assertCardsWithoutEntry(0)
	load(entry.ReplaceAllString(sample, ""))
	assertCardsWithoutEntry(1)
	for _, found := range search(t, alice, "たべる") {
		if found.ID == taberu {
			t.Error("the search still finds the entry that is gone")
		}
	}

	// A new link to it is refused, and Alice's card works as before.
	input["requestId"] = uuid.NewString()
	alice.expectError(t, errorpresenter.CodeBadUserInput, createLinked, input)
	assertQueue(t, alice, "newCards", want)
	want.Back = "to eat (politely)"
	updateCard(t, alice, want)

	var answered struct{ AnswerCard struct{ Due time.Time } }
	alice.do(t, &answered, `mutation ($id: ID!) { answerCard(input: { cardId: $id, rating: GOOD }) { due } }`,
		map[string]any{"id": want.ID})
	clock.Set(answered.AnswerCard.Due)
	assertQueue(t, alice, "dueCards", want)

	var deleted struct{ DeleteCard string }
	alice.do(t, &deleted, `mutation ($id: ID!) { deleteCard(cardId: $id) }`, map[string]any{"id": want.ID})
	assertQueue(t, alice, "dueCards")
}

type foundWord struct {
	ID             string
	SavedInDeckIDs []string `json:"savedInDeckIds"`
}

func search(t *testing.T, c *client, text string) []foundWord {
	t.Helper()

	var data struct{ SearchDictionary struct{ Entries []foundWord } }
	c.do(t, &data, `query ($text: String!) { searchDictionary(text: $text) { entries { id savedInDeckIds } } }`,
		map[string]any{"text": text})
	return data.SearchDictionary.Entries
}

func updateCard(t *testing.T, c *client, want card) {
	t.Helper()

	var data struct{ UpdateCard card }
	c.do(t, &data, `mutation ($id: ID!, $front: String!, $back: String!) {
		updateCard(input: { cardId: $id, front: $front, back: $back }) { id deckId front back reading }
	}`, map[string]any{"id": want.ID, "front": want.Front, "back": want.Back})
	if data.UpdateCard != want {
		t.Fatalf("updateCard = %+v, want %+v", data.UpdateCard, want)
	}
}
