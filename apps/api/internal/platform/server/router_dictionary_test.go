package server

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	cardservices "github.com/JosePintos/tora/apps/api/internal/card/application/services"
	carddomain "github.com/JosePintos/tora/apps/api/internal/card/domain"
	"github.com/JosePintos/tora/apps/api/internal/card/infrastructure/deckaccess"
	"github.com/JosePintos/tora/apps/api/internal/card/infrastructure/dictionaryaccess"
	"github.com/JosePintos/tora/apps/api/internal/dictionary/application/ports"
	dictionaryservices "github.com/JosePintos/tora/apps/api/internal/dictionary/application/services"
	dictionarydomain "github.com/JosePintos/tora/apps/api/internal/dictionary/domain"
	"github.com/JosePintos/tora/apps/api/internal/interfaces/graphql/resolvers"
	"github.com/JosePintos/tora/apps/api/internal/platform/bootstrap"
	"github.com/JosePintos/tora/apps/api/internal/platform/clock"
	"github.com/google/uuid"
)

const everyDictionaryField = `sourceDate hasMore kanjiSourceDate kanji { literal meanings status } entries { id
	forms { front reading common notes parts { kanji reading } } meanings { wordTypes notes glosses onlyFor } savedInDeckIds }`

// mockDictionaryRepository has no dictionary, unless a test gives it an answer.
type mockDictionaryRepository struct {
	SearchFn func(key string) ports.Found
}

func (m *mockDictionaryRepository) Search(_ context.Context, key string, _ int) (ports.Found, error) {
	if m.SearchFn != nil {
		return m.SearchFn(key), nil
	}
	return ports.Found{}, nil
}

func (m *mockDictionaryRepository) EntryExists(context.Context, int32) (bool, error) {
	return false, nil
}

func (m *mockDictionaryRepository) MissingEntries(context.Context, []int32) ([]int32, error) {
	return nil, nil
}

func (m *mockDictionaryRepository) FindKanji(context.Context, []string) (*time.Time, map[string]dictionarydomain.Kanji, error) {
	return nil, nil, nil
}

func searchQuery(text string) string {
	quoted, _ := json.Marshal(text)
	return `{ searchDictionary(text: ` + string(quoted) + `) { ` + everyDictionaryField + ` } }`
}

// covers: spec 0008 AC-19
func TestRouter_SearchDictionaryErrors(t *testing.T) {
	for _, tt := range []struct{ name, token, text, wantCode, wantMessage string }{
		{"without token", "", "猫", "UNAUTHENTICATED", "unauthenticated"},
		{"without text", "valid", " ", "BAD_USER_INPUT", "type a word to search for"},
		{"text that is too long", "valid", strings.Repeat("あ", 101), "BAD_USER_INPUT", "search text must be up to 100 characters, without control characters"},
		{"a null character", "valid", "\x00", "BAD_USER_INPUT", "search text must be up to 100 characters, without control characters"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			container := newCardTestContainer(uuid.New(), nil, &mockCardRepository{})
			container.DictionaryService = newDictionaryService(func(string) ports.Found {
				t.Error("the dictionary was read")
				return ports.Found{}
			})

			got := doQuery(t, routerFor(container), tt.token, searchQuery(tt.text)).Errors[0]

			if got.Extensions["code"] != tt.wantCode || got.Message != tt.wantMessage {
				t.Errorf("got %v %q, want %s %q", got.Extensions["code"], got.Message, tt.wantCode, tt.wantMessage)
			}
		})
	}
}

var errDatabaseDown = errors.New("connect to 10.0.0.5: connection refused")

// failingDictionary and failingCards stand for a database that is down.
type failingDictionary struct{ mockDictionaryRepository }

func (*failingDictionary) Search(context.Context, string, int) (ports.Found, error) {
	return ports.Found{}, errDatabaseDown
}

type failingCards struct{ mockCardRepository }

func (*failingCards) ListForWords(context.Context, []uuid.UUID, []int32, []string) ([]*carddomain.Card, error) {
	return nil, errDatabaseDown
}

// covers: spec 0008 AC-6. The page can offer Try again, and learns nothing about
// the database.
func TestRouter_SearchDictionaryHidesFailures(t *testing.T) {
	caller := uuid.New()
	decks := map[uuid.UUID]uuid.UUID{uuid.New(): caller}

	noWords := newCardTestContainer(caller, decks, &mockCardRepository{})
	noWords.DictionaryService = dictionaryservices.NewDictionaryService(&failingDictionary{})

	noCards := newCardTestContainer(caller, decks, &mockCardRepository{})
	noCards.CardService = cardservices.NewCardService(&failingCards{}, deckaccess.New(noCards.DeckService), dictionaryaccess.New(noCards.DictionaryService), clock.System{})
	noCards.DictionaryService = newDictionaryService(func(string) ports.Found {
		return ports.Found{Entries: []*dictionarydomain.Entry{{ID: 1, Readings: []dictionarydomain.Reading{{Text: "ねこ"}}}}}
	})

	for name, container := range map[string]*bootstrap.Container{
		"the dictionary fails":         noWords,
		"the cards for the words fail": noCards,
	} {
		t.Run(name, func(t *testing.T) {
			got := doQuery(t, routerFor(container), "valid", searchQuery("ねこ")).Errors[0]

			if got.Extensions["code"] != "INTERNAL_SERVER_ERROR" || strings.Contains(got.Message, "10.0.0.5") {
				t.Errorf("got %v %q, want a hidden INTERNAL_SERVER_ERROR", got.Extensions["code"], got.Message)
			}
		})
	}
}

// covers: spec 0008 AC-8
func TestRouter_SearchDictionary(t *testing.T) {
	date := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	container := newCardTestContainer(uuid.New(), nil, &mockCardRepository{})
	container.DictionaryService = newDictionaryService(func(key string) ports.Found {
		if key == "ない" {
			return ports.Found{}
		}
		return ports.Found{SourceDate: &date, Entries: []*dictionarydomain.Entry{{
			ID:       1373970,
			Writings: []dictionarydomain.Writing{{Text: "世間", Common: true}},
			Readings: []dictionarydomain.Reading{{Text: "せけん", Common: true}},
			Meanings: []dictionarydomain.Meaning{{WordTypes: []string{"noun"}, Glosses: []string{"world", "society"}}},
		}}}
	})
	router := routerFor(container)

	for text, want := range map[string]string{
		"せけん": `{"sourceDate":"2026-12-01","hasMore":false,"kanjiSourceDate":null,"kanji":[],"entries":[{"id":"1373970",` +
			`"forms":[{"front":"世間","reading":"せけん","common":true,"notes":[],"parts":null},{"front":"せけん","reading":null,"common":true,"notes":[],"parts":null}],` +
			`"meanings":[{"wordTypes":["noun"],"notes":[],"glosses":["world","society"],"onlyFor":[]}],"savedInDeckIds":[]}]}`,
		"ない": `{"sourceDate":null,"hasMore":false,"kanjiSourceDate":null,"kanji":[],"entries":[]}`,
	} {
		var data struct {
			SearchDictionary json.RawMessage `json:"searchDictionary"`
		}
		postData(t, router, searchQuery(text), &data)
		if got := string(data.SearchDictionary); got != want {
			t.Errorf("%s:\n got %s\nwant %s", text, got, want)
		}
	}
}

// covers: spec 0008 AC-10. Both users have a card for the same words, and each
// sees only their own decks.
func TestRouter_SearchDictionarySavedWords(t *testing.T) {
	learner, stranger := uuid.New(), uuid.New()
	learnersDeck, strangersDeck := uuid.New(), uuid.New()
	decks := map[uuid.UUID]uuid.UUID{learnersDeck: learner, strangersDeck: stranger}
	linked := int32(1)
	cards := []*carddomain.Card{
		{DeckID: learnersDeck, Front: "typed by hand 2"},
		{DeckID: strangersDeck, Front: "edited since", DictionaryEntryID: &linked},
		{DeckID: strangersDeck, Front: "typed by hand 3"},
	}
	var entries []*dictionarydomain.Entry
	for id := range int32(dictionaryservices.MaxSearchResults) {
		entries = append(entries, &dictionarydomain.Entry{
			ID:       id + 1,
			Readings: []dictionarydomain.Reading{{Text: fmt.Sprint("typed by hand ", id+1)}},
			Meanings: []dictionarydomain.Meaning{{Glosses: []string{"x"}}},
		})
	}

	for _, tt := range []struct {
		name string
		user uuid.UUID
		want map[string][]string
	}{
		{"learner", learner, map[string][]string{"2": {learnersDeck.String()}}},
		{"stranger", stranger, map[string][]string{"1": {strangersDeck.String()}, "3": {strangersDeck.String()}}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			repo := &mockCardRepository{created: cards}
			container := newCardTestContainer(tt.user, decks, repo)
			container.DictionaryService = newDictionaryService(func(string) ports.Found { return ports.Found{Entries: entries} })

			var data struct {
				SearchDictionary struct {
					Entries []struct {
						ID             string
						SavedInDeckIDs []string `json:"savedInDeckIds"`
					}
				}
			}
			postData(t, routerFor(container), searchQuery("t"), &data)

			if len(data.SearchDictionary.Entries) != len(entries) {
				t.Fatalf("got %d words, want %d", len(data.SearchDictionary.Entries), len(entries))
			}
			for _, entry := range data.SearchDictionary.Entries {
				if !slices.Equal(entry.SavedInDeckIDs, tt.want[entry.ID]) {
					t.Errorf("word %s: got decks %v, want %v", entry.ID, entry.SavedInDeckIDs, tt.want[entry.ID])
				}
			}
			if repo.forWordsCalls != 1 {
				t.Errorf("got %d card queries for %d words, want 1", repo.forWordsCalls, len(entries))
			}
		})
	}
}

// covers: spec 0010 AC-1, AC-4, AC-16. Both users ask for the same word, and each
// sees only what they have.
func TestRouter_SearchDictionaryKanji(t *testing.T) {
	learner, stranger := uuid.New(), uuid.New()
	date := time.Date(2026, 12, 28, 0, 0, 0, 0, time.UTC)
	found := ports.Found{
		SourceDate:      &date,
		KanjiSourceDate: &date,
		Kanji: map[string]dictionarydomain.Kanji{
			"世": {Literal: "世", On: []string{"セイ", "セ"}, Meanings: []string{"generation", "world", "society", "public"}},
			"間": {Literal: "間", On: []string{"カン", "ケン"}},
		},
		Entries: []*dictionarydomain.Entry{
			{ID: 1, Writings: []dictionarydomain.Writing{{Text: "世間"}}, Readings: []dictionarydomain.Reading{{Text: "せけん"}}},
			{ID: 2, Writings: []dictionarydomain.Writing{{Text: "今日"}}, Readings: []dictionarydomain.Reading{{Text: "きょう"}}},
		},
	}
	const query = `{ searchDictionary(text: "x") { kanjiSourceDate kanji { literal meanings status } entries { forms { parts { kanji reading } } } } }`

	for user, statuses := range map[uuid.UUID][2]string{learner: {"HAS_CARD", "KNOWN"}, stranger: {"NEW", "NEW"}} {
		cards := &mockCardRepository{kanjiStatuses: map[uuid.UUID]map[string]carddomain.KanjiStatus{
			learner: {"世": carddomain.KanjiHasCard, "間": carddomain.KanjiKnown},
		}}
		container := newCardTestContainer(user, nil, cards)
		container.DictionaryService = newDictionaryService(func(string) ports.Found { return found })
		var data struct {
			SearchDictionary json.RawMessage `json:"searchDictionary"`
		}
		postData(t, routerFor(container), query, &data)

		want := `{"kanjiSourceDate":"2026-12-28","kanji":[` +
			`{"literal":"世","meanings":["generation","world","society"],"status":"` + statuses[0] + `"},` +
			`{"literal":"間","meanings":[],"status":"` + statuses[1] + `"}],"entries":[` +
			`{"forms":[{"parts":[{"kanji":"世","reading":"せ"},{"kanji":"間","reading":"けん"}]},{"parts":[]}]},` +
			`{"forms":[{"parts":null},{"parts":[]}]}]}`
		if got := string(data.SearchDictionary); got != want {
			t.Errorf("got  %s\nwant %s", got, want)
		}
		if cards.kanjiStatusCalls != 1 {
			t.Errorf("got %d status queries, want 1", cards.kanjiStatusCalls)
		}
	}
}

// covers: spec 0008 AC-20, spec 0014 AC-14. One search can read thousands of rows, so its fixed
// price must stop a request from repeating it under many aliases.
func TestRouter_SearchDictionaryComplexity(t *testing.T) {
	aliased := func(count int, fields string) string {
		var query strings.Builder
		query.WriteString("{")
		for i := range count {
			fmt.Fprintf(&query, ` s%d: searchDictionary(text: "a") { %s }`, i, fields)
		}
		return query.String() + " }"
	}
	for _, tt := range []struct {
		name    string
		query   string
		refused bool
	}{
		{"two full searches", aliased(2, everyDictionaryField), false},
		{"three full searches", aliased(3, everyDictionaryField), true},
		// Plain numbers: one worked out from the constants moves along with them.
		{"nine small searches", aliased(9, "hasMore"), false},
		{"ten small searches", aliased(10, "hasMore"), true},
		{"many small searches", aliased(ComplexityLimit/DictionarySearchCost, "hasMore"), true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			_, body := postQuery(t, newHardeningRouter(RouterOptions{}, &bytes.Buffer{}), tt.query)
			if got := strings.Contains(body, "COMPLEXITY_LIMIT_EXCEEDED"); got != tt.refused {
				t.Errorf("refused = %v, want %v: %s", got, tt.refused, body)
			}
		})
	}
}

func newDictionaryService(search func(key string) ports.Found) *dictionaryservices.DictionaryService {
	return dictionaryservices.NewDictionaryService(&mockDictionaryRepository{SearchFn: search})
}

func routerFor(container *bootstrap.Container) http.Handler {
	return NewRouter(resolvers.New(container), slog.New(slog.NewTextHandler(&bytes.Buffer{}, nil)), RouterOptions{})
}

// failingKanji is a database that goes down after the cards were read.
type failingKanji struct{ mockCardRepository }

func (*failingKanji) ListKanjiStatuses(context.Context, uuid.UUID, []string) (map[string]carddomain.KanjiStatus, error) {
	return nil, errDatabaseDown
}

// covers: spec 0010 AC-16. A failure must not make every kanji look new.
func TestRouter_SearchDictionaryHidesAKanjiFailure(t *testing.T) {
	date := time.Date(2026, 12, 28, 0, 0, 0, 0, time.UTC)
	container := newCardTestContainer(uuid.New(), nil, &mockCardRepository{})
	container.CardService = cardservices.NewCardService(&failingKanji{}, deckaccess.New(container.DeckService), dictionaryaccess.New(container.DictionaryService), clock.System{})
	container.DictionaryService = newDictionaryService(func(string) ports.Found {
		return ports.Found{KanjiSourceDate: &date, Entries: []*dictionarydomain.Entry{
			{ID: 1, Writings: []dictionarydomain.Writing{{Text: "水"}}, Readings: []dictionarydomain.Reading{{Text: "みず"}}},
		}}
	})

	got := doQuery(t, routerFor(container), "valid", searchQuery("みず")).Errors[0]

	if got.Extensions["code"] != "INTERNAL_SERVER_ERROR" || strings.Contains(got.Message, "10.0.0.5") {
		t.Errorf("got %v %q, want a hidden INTERNAL_SERVER_ERROR", got.Extensions["code"], got.Message)
	}
}

// knownEntries is a dictionary that has every entry.
type knownEntries struct{ mockDictionaryRepository }

func (*knownEntries) EntryExists(context.Context, int32) (bool, error) { return true, nil }

// covers: spec 0010 AC-2, AC-3, AC-10, AC-12. Each choice reaches the card service,
// with the user of the token.
func TestRouter_CreateCardWithKanji(t *testing.T) {
	caller, deckID := uuid.New(), uuid.New()
	cards := &mockCardRepository{}
	container := newCardTestContainer(caller, map[uuid.UUID]uuid.UUID{deckID: caller}, cards)
	container.CardService = cardservices.NewCardService(cards, deckaccess.New(container.DeckService),
		dictionaryaccess.New(dictionaryservices.NewDictionaryService(&knownEntries{})), clock.System{})
	router := routerFor(container)
	create := func(kanji string) string {
		return `mutation { createCard(input: { deckId: "` + deckID.String() + `", front: "日曜日の人々", back: "x", dictionaryEntryId: "1", kanji: [` + kanji + `] }) { front inWord } }`
	}

	var data struct {
		CreateCard struct {
			Front  string
			InWord *string
		}
	}
	postData(t, router, create(`{ kanji: "日", readings: ["にち", "び"], choice: LEARN, meaning: "day" },
		{ kanji: "曜", readings: ["よう"], choice: KNOWN }, { kanji: "人", readings: ["ひと", ""], choice: null }`), &data)

	if data.CreateCard.Front != "日曜日の人々" || data.CreateCard.InWord != nil {
		t.Errorf("got %+v, want the word itself, without inWord", data.CreateCard)
	}
	if len(cards.kanji) != 1 {
		t.Fatalf("got %d saves, want 1", len(cards.kanji))
	}
	got := cards.kanji[0]
	if got.UserID != caller || len(got.Readings) != 4 {
		t.Errorf("got %+v, want four readings of the caller", got)
	}
	if len(got.Chosen) != 2 || got.Chosen[0].Card == nil || got.Chosen[0].Card.Back != "day" || got.Chosen[1].Kanji != "曜" || got.Chosen[1].Card != nil {
		t.Errorf("chosen = %+v, want a card for 日, and 曜 known", got.Chosen)
	}

	refused := doQuery(t, router, "valid", create(`{ kanji: "日", readings: ["にち", "び"], choice: LEARN }`)).Errors[0]
	if refused.Extensions["code"] != "BAD_USER_INPUT" || len(cards.kanji) != 1 {
		t.Errorf("without a meaning: got %v and %d saves, want BAD_USER_INPUT and no other save", refused.Extensions["code"], len(cards.kanji))
	}
}

// covers: spec 0010 AC-12
func TestRouter_CardInWord(t *testing.T) {
	caller, deckID := uuid.New(), uuid.New()
	card, err := carddomain.NewCard(deckID, "間", "interval", created)
	if err != nil {
		t.Fatal(err)
	}
	card.KanjiWord = "世間"
	router := newCardTestRouter(caller, map[uuid.UUID]uuid.UUID{deckID: caller}, &mockCardRepository{created: []*carddomain.Card{card}})

	var data struct{ Cards []struct{ InWord string } }
	postData(t, router, `{ cards(deckId: "`+deckID.String()+`") { inWord } }`, &data)

	if len(data.Cards) != 1 || data.Cards[0].InWord != "世間" {
		t.Errorf("got %+v, want one card in 世間", data.Cards)
	}
}
