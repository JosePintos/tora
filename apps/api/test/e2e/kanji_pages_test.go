package e2e

import (
	"fmt"
	"reflect"
	"strings"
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

type kanjiWord struct {
	CardID string
	Front  string
	Sounds []string
}

type kanjiPage struct {
	Meanings        []string
	KanjiSourceDate *string
	Progress        string
	KanjiCardID     *string
	MeaningStory    string
	Readings        []struct {
		Reading, Story string
		Words          []kanjiWord
	}
	OtherWords []kanjiWord
}

const (
	kanjiPageQuery = `query ($kanji: String!) { kanjiPage(kanji: $kanji) {
		meanings kanjiSourceDate progress kanjiCardId meaningStory
		readings { reading story words { cardId front sounds } } otherWords { cardId front sounds }
	} }`
	myKanjiQuery = `{ myKanji { kanjiSourceDate kanji { kanji meaning wordCount progress } } }`
)

func openKanji(t *testing.T, c *client, kanji string) kanjiPage {
	t.Helper()
	var data struct{ KanjiPage kanjiPage }
	c.do(t, &data, kanjiPageQuery, map[string]any{"kanji": kanji})
	return data.KanjiPage
}

// describe writes a page as LEARNING, けん(Ken): 人間=げん 世間=けん, other: 今間.
func (p kanjiPage) describe() string {
	words := func(words []kanjiWord) string {
		var text strings.Builder
		for _, word := range words {
			text.WriteString(" " + word.Front)
			if len(word.Sounds) > 0 {
				text.WriteString("=" + strings.Join(word.Sounds, "+"))
			}
		}
		return text.String()
	}
	parts := []string{p.Progress}
	for _, group := range p.Readings {
		parts = append(parts, fmt.Sprintf("%s(%s):%s", group.Reading, group.Story, words(group.Words)))
	}
	return strings.Join(append(parts, "other:"+words(p.OtherWords)), ", ")
}

func listKanji(t *testing.T, c *client) (withData bool, kanji []string) {
	t.Helper()
	var data struct {
		MyKanji struct {
			KanjiSourceDate *string
			Kanji           []struct {
				Kanji, Progress string
				Meaning         *string
				WordCount       int
			}
		}
	}
	c.do(t, &data, myKanjiQuery, nil)
	for _, item := range data.MyKanji.Kanji {
		if withData := data.MyKanji.KanjiSourceDate != nil; withData != (item.Meaning != nil) {
			t.Errorf("%s has the meaning %v, with kanji data = %v", item.Kanji, item.Meaning, withData)
		}
		kanji = append(kanji, fmt.Sprintf("%s %d %s", item.Kanji, item.WordCount, item.Progress))
	}
	return data.MyKanji.KanjiSourceDate != nil, kanji
}

// TestKanjiPages follows 間 while its words, story and progress change.
//
// covers: spec 0013 AC-2, AC-3, AC-7, AC-8, AC-9, AC-11, AC-12, AC-15, AC-16
func TestKanjiPages(t *testing.T) {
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

	newDeck := func(c *client) string {
		t.Helper()
		var deck struct{ CreateDeck struct{ ID string } }
		c.do(t, &deck, `mutation { createDeck(input: { name: "Reading list" }) { id } }`, nil)
		return deck.CreateDeck.ID
	}
	add := func(c *client, deckID, front, reading string) string {
		t.Helper()
		clock.Set(clock.Now().Add(time.Minute)) // So that each word is newer than the last.
		var created struct{ CreateCard card }
		c.do(t, &created, createCardMutation, map[string]any{"deckId": deckID, "front": front, "back": "a word", "reading": reading})
		return created.CreateCard.ID
	}
	deck := newDeck(alice)
	// The sample dictionary has only this one, so the others are typed.
	alice.do(t, new(any), `mutation ($id: ID!) { createCard(input: {
		deckId: $id, front: "世間", reading: "せけん", back: "society", dictionaryEntryId: "1373970", kanji: [
			{ kanji: "世", readings: ["せ"], choice: KNOWN }
			{ kanji: "間", readings: ["けん"], choice: LEARN, meaning: "interval" }
		]
	}) { id } }`, map[string]any{"id": deck})
	jikan := add(alice, deck, "時間", "じかん")
	add(alice, deck, "人間", "にんげん")
	malloryWord := add(mallory, newDeck(mallory), "世間", "せけん")

	assertPage := func(when string, c *client, want string) kanjiPage {
		t.Helper()
		page := openKanji(t, c, "間")
		if got := page.describe(); got != want {
			t.Errorf("%s:\ngot  %s\nwant %s", when, got, want)
		}
		return page
	}
	assertList := func(when string, c *client, wantData bool, want ...string) {
		t.Helper()
		if withData, got := listKanji(t, c); withData != wantData || !reflect.DeepEqual(got, want) {
			t.Errorf("%s: got %v with data = %v, want %v", when, got, withData, want)
		}
	}

	if page := assertPage("without kanji data", alice, "LEARNING, other: 人間 時間 世間"); page.KanjiSourceDate != nil || len(page.Meanings) != 0 {
		t.Errorf("without kanji data: got %+v", page)
	}
	assertList("without kanji data", alice, false, "間 3 LEARNING", "世 1 LEARNED", "時 1 NO_CARD", "人 1 NO_CARD")

	kanji, err := kanjidic.New(dictionary.KanjiSample())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := bootstrap.NewKanjiLoader(db, clock).Load(t.Context(), kanji, services.LoadOptions{}); err != nil {
		t.Fatal(err)
	}

	page := assertPage("three words", alice, "LEARNING, けん(): 人間=げん 世間=けん, かん(): 時間=かん, other:")
	if page.KanjiSourceDate == nil || len(page.Meanings) == 0 || page.KanjiCardID == nil {
		t.Fatalf("with kanji data: got %+v, want a date, meanings and a kanji card", page)
	}

	alice.do(t, new(any), saveKanjiStory, map[string]any{"id": *page.KanjiCardID, "kanji": "間", "story": "a gate with the sun"})
	alice.do(t, new(any), saveKanjiStory, map[string]any{"id": jikan, "kanji": "間", "reading": "かん", "story": "a can"})
	alice.do(t, new(any), `mutation ($id: ID!) { answerCard(input: { cardId: $id, rating: EASY }) { due } }`, map[string]any{"id": *page.KanjiCardID})
	alice.do(t, new(any), `mutation ($id: ID!) { deleteCard(cardId: $id) }`, map[string]any{"id": jikan})
	if page := assertPage("after a story, a rating and a deleted card", alice,
		"LEARNED, けん(): 人間=げん 世間=けん, かん(a can):, other:"); page.MeaningStory != "a gate with the sun" {
		t.Errorf("the meaning has the story %q", page.MeaningStory)
	}
	assertList("after them", alice, true, "間 2 LEARNED", "世 1 LEARNED", "人 1 NO_CARD")

	page = assertPage("another learner", mallory, "NO_CARD, けん(): 世間=けん, other:")
	if page.MeaningStory != "" || page.KanjiCardID != nil || page.Readings[0].Words[0].CardID != malloryWord {
		t.Errorf("another learner: got %+v, want only their own word", page)
	}
	assertList("another learner", mallory, true, "世 1 NO_CARD", "間 1 NO_CARD")

	if got := openKanji(t, mallory, "人").describe(); got != "NO_CARD, other:" {
		t.Errorf("a kanji that no word uses: got %s", got)
	}
	for _, text := range []string{"abc", "々", "時間", ""} {
		alice.expectError(t, errorpresenter.CodeBadUserInput, kanjiPageQuery, map[string]any{"kanji": text})
	}
	stranger := &client{url: url}
	stranger.expectError(t, errorpresenter.CodeUnauthenticated, kanjiPageQuery, map[string]any{"kanji": "間"})
	stranger.expectError(t, errorpresenter.CodeUnauthenticated, myKanjiQuery, nil)
}
