package domain_test

import (
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/JosePintos/tora/apps/api/internal/card/domain"
	"github.com/google/uuid"
)

func newWord(t *testing.T, front string) *domain.Card {
	t.Helper()
	word, err := domain.NewCard(uuid.New(), front, "a word", created)
	if err != nil {
		t.Fatal(err)
	}
	entryID := int32(1)
	word.DictionaryEntryID = &entryID
	return word
}

func learn(kanji, meaning string, readings ...string) domain.KanjiInput {
	return domain.KanjiInput{Kanji: kanji, Readings: readings, Choice: domain.KanjiChoiceLearn, Meaning: meaning}
}

// covers: spec 0010 AC-8, AC-10. The input comes in another order than the front.
func TestNewWordKanji(t *testing.T) {
	word, userID := newWord(t, "日曜日の人々"), uuid.New()

	got, err := domain.NewWordKanji(userID, word, []domain.KanjiInput{
		learn("人", " person ", "ひと", "びと"),
		{Kanji: "曜", Readings: []string{"よう"}, Choice: domain.KanjiChoiceKnown},
		learn("日", "day; sun", "", " び "),
	})

	if err != nil {
		t.Fatal(err)
	}
	wantReadings := []domain.KanjiReading{
		{Position: 2, Kanji: "日", Reading: "び"},
		{Position: 1, Kanji: "曜", Reading: "よう"},
		{Position: 3, Kanji: "人", Reading: "ひと"},
		{Position: 4, Kanji: "人", Reading: "びと"},
	}
	if got.UserID != userID || !reflect.DeepEqual(got.Readings, wantReadings) {
		t.Errorf("got %+v, want the readings %+v", got, wantReadings)
	}
	if len(got.Chosen) != 3 || got.Chosen[1].Kanji != "曜" || got.Chosen[1].Card != nil {
		t.Fatalf("got %+v, want 日, 曜 without a card, and 人", got.Chosen)
	}
	for i, want := range map[int]domain.Card{
		0: {Front: "日", Back: "day; sun", Reading: "び", CreatedAt: created.Add(-2 * time.Microsecond)},
		2: {Front: "人", Back: "person", Reading: "ひと", CreatedAt: created.Add(-time.Microsecond)},
	} {
		card := *got.Chosen[i].Card
		want.ID, want.DeckID, want.KanjiWord = card.ID, word.DeckID, word.Front
		if card != want || card.ID == uuid.Nil || !card.IsKanjiCard() {
			t.Errorf("got %+v, want %+v", card, want)
		}
	}
}

// covers: spec 0010 AC-10. The card then asks only for the meaning.
func TestNewWordKanji_WithoutReading(t *testing.T) {
	got, err := domain.NewWordKanji(uuid.New(), newWord(t, "世間"), []domain.KanjiInput{learn("世", "world", " ")})
	if err != nil || len(got.Readings) != 0 || got.Chosen[0].Card.Reading != "" {
		t.Errorf("got %+v, %v, want a card without a reading", got, err)
	}
}

// covers: spec 0010 AC-8, AC-10
func TestNewWordKanji_Refuses(t *testing.T) {
	byHand := newWord(t, "世間")
	byHand.DictionaryEntryID = nil
	var many strings.Builder
	var tooMany []domain.KanjiInput
	for i := range domain.MaxWordKanji + 1 {
		kanji := string(rune('一' + i))
		many.WriteString(kanji)
		tooMany = append(tooMany, learn(kanji, "x", "か"))
	}

	for _, tt := range []struct {
		name   string
		word   *domain.Card
		inputs []domain.KanjiInput
		want   error
	}{
		{"typed by hand", byHand, []domain.KanjiInput{learn("世", "world", "せ")}, domain.ErrKanjiWithoutEntry},
		{"21 kanji", newWord(t, many.String()), tooMany, domain.ErrTooManyKanji},
		{"kana", newWord(t, "食べる"), []domain.KanjiInput{learn("べ", "x", "べ")}, domain.ErrNotOneKanji},
		{"two kanji", newWord(t, "世間"), []domain.KanjiInput{learn("世間", "x", "せけん")}, domain.ErrNotOneKanji},
		{"nothing", newWord(t, "世間"), []domain.KanjiInput{learn("", "x", "せ")}, domain.ErrNotOneKanji},
		{"the repeat mark", newWord(t, "人々"), []domain.KanjiInput{learn("々", "x", "びと")}, domain.ErrNotOneKanji},
		{"twice", newWord(t, "世間"), []domain.KanjiInput{learn("世", "x", "せ"), learn("世", "x", "せ")}, domain.ErrKanjiTwice},
		{"not in the front", newWord(t, "世間"), []domain.KanjiInput{learn("界", "x", "かい")}, domain.ErrKanjiNotInFront},
		{"too few readings", newWord(t, "人々"), []domain.KanjiInput{learn("人", "x", "ひと")}, domain.ErrKanjiReadingCount},
		{"too many readings", newWord(t, "世間"), []domain.KanjiInput{learn("世", "x", "せ", "せ")}, domain.ErrKanjiReadingCount},
		{"a reading in romaji", newWord(t, "世間"), []domain.KanjiInput{learn("世", "x", "se")}, domain.ErrCardReadingNotKana},
		{"no meaning", newWord(t, "世間"), []domain.KanjiInput{learn("世", " ", "せ")}, domain.ErrEmptyCardBack},
		{"the whole front", newWord(t, "水"), []domain.KanjiInput{learn("水", "water", "みず")}, domain.ErrKanjiIsWholeFront},
		{"an unknown choice", newWord(t, "世間"), []domain.KanjiInput{{Kanji: "世", Readings: []string{"せ"}, Choice: 9}}, domain.ErrUnknownKanjiChoice},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, err := domain.NewWordKanji(uuid.New(), tt.word, tt.inputs)
			if !errors.Is(err, tt.want) || !reflect.DeepEqual(got, domain.WordKanji{}) {
				t.Errorf("got %+v, %v, want %v", got, err, tt.want)
			}
		})
	}
}

// covers: spec 0010 AC-5, AC-6. A word of one kanji can still store its reading, and
// say that you know the kanji.
func TestNewWordKanji_WholeFrontWithoutCard(t *testing.T) {
	for _, choice := range []domain.KanjiChoice{domain.KanjiChoiceNone, domain.KanjiChoiceKnown} {
		t.Run(fmt.Sprint(choice), func(t *testing.T) {
			got, err := domain.NewWordKanji(uuid.New(), newWord(t, "水"),
				[]domain.KanjiInput{{Kanji: "水", Readings: []string{"みず"}, Choice: choice}})
			if err != nil || len(got.Readings) != 1 {
				t.Errorf("got %+v, %v, want one reading", got, err)
			}
		})
	}
}

// covers: spec 0010 AC-14
func TestEdit_KanjiCard(t *testing.T) {
	kanji, err := domain.NewWordKanji(uuid.New(), newWord(t, "世間"), []domain.KanjiInput{learn("世", "world", "せ")})
	if err != nil {
		t.Fatal(err)
	}
	card := kanji.Chosen[0].Card

	if err := card.Edit("界", "changed"); !errors.Is(err, domain.ErrKanjiFront) || card.Front != "世" || card.Back != "world" {
		t.Errorf("a new front: %v, card %+v", err, card)
	}
	if err := card.Edit(" 世 ", "generation"); err != nil || card.Back != "generation" {
		t.Errorf("a new back: %v, card %+v", err, card)
	}
}

// covers: spec 0010 AC-3, AC-10. Without a choice only the reading is stored.
func TestNewWordKanji_OnlyAChoiceChangesTheKanji(t *testing.T) {
	got, err := domain.NewWordKanji(uuid.New(), newWord(t, "世間"), []domain.KanjiInput{
		{Kanji: "世", Readings: []string{"せ"}, Meaning: "not used"},
		{Kanji: "間", Readings: []string{"けん"}, Choice: domain.KanjiChoiceKnown, Meaning: "not used"},
	})

	if err != nil || len(got.Readings) != 2 {
		t.Fatalf("got %+v, %v, want two readings", got, err)
	}
	if want := []domain.ChosenKanji{{Kanji: "間"}}; !reflect.DeepEqual(got.Chosen, want) {
		t.Errorf("chosen = %+v, want %+v", got.Chosen, want)
	}
}

// covers: spec 0010 AC-8. The limit itself is allowed, and the order holds.
func TestNewWordKanji_AsManyAsAllowed(t *testing.T) {
	var front strings.Builder
	var inputs []domain.KanjiInput
	for i := range domain.MaxWordKanji {
		kanji := string(rune('一' + i))
		front.WriteString(kanji)
		inputs = append(inputs, learn(kanji, "x", "か"))
	}
	word := newWord(t, front.String())

	got, err := domain.NewWordKanji(uuid.New(), word, inputs)

	if err != nil || len(got.Chosen) != domain.MaxWordKanji {
		t.Fatalf("got %d kanji, %v, want %d", len(got.Chosen), err, domain.MaxWordKanji)
	}
	before := time.Time{}
	for _, chosen := range got.Chosen {
		if !chosen.Card.CreatedAt.After(before) || !chosen.Card.CreatedAt.Before(word.CreatedAt) {
			t.Errorf("%s was made at %v, want after %v and before the word", chosen.Kanji, chosen.Card.CreatedAt, before)
		}
		before = chosen.Card.CreatedAt
	}
}

// covers: spec 0010 AC-8. A mark with no kanji before it stands for nothing.
func TestNewWordKanji_RepeatMarks(t *testing.T) {
	got, err := domain.NewWordKanji(uuid.New(), newWord(t, "々人々々か々"), []domain.KanjiInput{learn("人", "person", "ひと", "", "びと")})
	want := []domain.KanjiReading{{Position: 0, Kanji: "人", Reading: "ひと"}, {Position: 2, Kanji: "人", Reading: "びと"}}
	if err != nil || !reflect.DeepEqual(got.Readings, want) {
		t.Errorf("got %+v, %v, want %+v", got.Readings, err, want)
	}
}

// covers: spec 0010 AC-8. 𠮟 takes four bytes, and is still one kanji.
func TestNewWordKanji_RareKanji(t *testing.T) {
	word := newWord(t, "𠮟責")

	got, err := domain.NewWordKanji(uuid.New(), word, []domain.KanjiInput{learn("責", "blame", "せき"), learn("𠮟", "scold", "しっ")})

	want := []domain.KanjiReading{{Position: 0, Kanji: "𠮟", Reading: "しっ"}, {Position: 1, Kanji: "責", Reading: "せき"}}
	if err != nil || !reflect.DeepEqual(got.Readings, want) {
		t.Fatalf("got %+v, %v, want %+v", got.Readings, err, want)
	}
	if card := got.Chosen[0].Card; card.Front != "𠮟" || card.KanjiWord != "𠮟責" {
		t.Errorf("got the card %+v, want 𠮟 in 𠮟責", card)
	}
	if _, err := domain.NewWordKanji(uuid.New(), newWord(t, "𠮟"), []domain.KanjiInput{learn("𠮟", "scold", "しつ")}); !errors.Is(err, domain.ErrKanjiIsWholeFront) {
		t.Errorf("a word that is only 𠮟: error = %v, want %v", err, domain.ErrKanjiIsWholeFront)
	}
}

// covers: spec 0010 AC-8. A meaning follows the rule for the back of a card.
func TestNewWordKanji_MeaningTooLong(t *testing.T) {
	meaning := strings.Repeat("x", domain.MaxCardSideLength+1)
	if _, err := domain.NewWordKanji(uuid.New(), newWord(t, "世間"), []domain.KanjiInput{learn("世", meaning, "せ")}); !errors.Is(err, domain.ErrCardBackTooLong) {
		t.Errorf("error = %v, want %v", err, domain.ErrCardBackTooLong)
	}
}

// covers: spec 0013 AC-12
func TestCountKanji(t *testing.T) {
	got := domain.CountKanji([]string{"世間", "日曜日", "カップ", "時間", "人々", "々", "世界の日 ABC"})
	want := []domain.KanjiCount{{"世", 2}, {"間", 2}, {"日", 2}, {"曜", 1}, {"時", 1}, {"人", 1}, {"界", 1}}
	if !slices.Equal(got, want) {
		t.Errorf("CountKanji() = %v, want %v", got, want)
	}
	if got := domain.CountKanji(nil); len(got) != 0 {
		t.Errorf("without words: %v, want none", got)
	}
}
